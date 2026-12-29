/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"errors"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	warpgatev1alpha1 "github.com/thereisnotime/warpgate-operator/api/v1alpha1"
	"github.com/thereisnotime/warpgate-operator/internal/warpgate"
)

// recordingsCondition reports whether spec.recordings is applied to Warpgate.
const recordingsCondition = "RecordingsConfigured"

// recordingsSecret returns the Secret holding the S3 credentials for recordings,
// or "" when none is referenced.
func recordingsSecret(inst *warpgatev1alpha1.WarpgateInstance) string {
	if inst.Spec.Recordings == nil || inst.Spec.Recordings.Storage == nil {
		return ""
	}
	return inst.Spec.Recordings.Storage.S3.CredentialsSecretRef.Name
}

// reconcileRecordings applies spec.recordings through the admin API and records
// the outcome in inst.Status; the caller persists it. The returned error carries
// no credentials.
func (r *WarpgateInstanceReconciler) reconcileRecordings(ctx context.Context, inst *warpgatev1alpha1.WarpgateInstance) error {
	if inst.Spec.Recordings == nil {
		meta.RemoveStatusCondition(&inst.Status.Conditions, recordingsCondition)
		inst.Status.RecordingsCredentialsVersion = ""
		return nil
	}
	setCondition := func(status metav1.ConditionStatus, reason, message string) {
		meta.SetStatusCondition(&inst.Status.Conditions, metav1.Condition{
			Type:               recordingsCondition,
			Status:             status,
			ObservedGeneration: inst.Generation,
			Reason:             reason,
			Message:            message,
		})
	}

	desired, credentialsVersion, err := r.desiredRecordings(ctx, inst)
	if err != nil {
		setCondition(metav1.ConditionFalse, secretErrorReason(err, "CredentialsUnavailable"), err.Error())
		return err
	}
	if inst.Status.ReadyReplicas == 0 {
		// The Deployment watch requeues once a pod is ready.
		setCondition(metav1.ConditionFalse, "InstanceNotReady", "Waiting for Warpgate to be ready")
		return nil
	}

	wg, err := getWarpgateClient(ctx, r.Client, inst.Namespace, inst.Status.ConnectionRef)
	if err != nil {
		setCondition(metav1.ConditionFalse, secretErrorReason(err, "ConnectionFailed"), err.Error())
		return err
	}

	// Warpgate never returns the secret key, so matching parameters only mean
	// there is nothing to do if this spec and Secret revision were applied before.
	cond := meta.FindStatusCondition(inst.Status.Conditions, recordingsCondition)
	applied := cond != nil && cond.Status == metav1.ConditionTrue &&
		cond.ObservedGeneration == inst.Generation &&
		inst.Status.RecordingsCredentialsVersion == credentialsVersion

	if reason, err := applyRecordings(wg, desired, applied); err != nil {
		// Warpgate and the storage service may echo parts of the request.
		if desired.Storage != nil {
			err = redactError(err, desired.Storage.Credentials.SecretAccessKey)
			err = redactError(err, desired.Storage.Credentials.AccessKeyID)
		}
		setCondition(metav1.ConditionFalse, reason, err.Error())
		return err
	}
	inst.Status.RecordingsCredentialsVersion = credentialsVersion
	setCondition(metav1.ConditionTrue, "Applied", "Session recording settings are applied")
	return nil
}

// desiredRecordings turns spec.recordings into Warpgate parameters. The second
// result identifies the revision of the credentials Secret that was read.
func (r *WarpgateInstanceReconciler) desiredRecordings(
	ctx context.Context, inst *warpgatev1alpha1.WarpgateInstance,
) (warpgate.RecordingsParameters, string, error) {
	params := warpgate.RecordingsParameters{Enable: &inst.Spec.Recordings.Enabled}
	storage := inst.Spec.Recordings.Storage
	if storage == nil {
		return params, "", nil
	}

	ref := storage.S3.CredentialsSecretRef
	var secret corev1.Secret
	if err := r.Get(ctx, types.NamespacedName{Name: ref.Name, Namespace: inst.Namespace}, &secret); err != nil {
		return params, "", fmt.Errorf("getting S3 credentials secret %q: %w", ref.Name, err)
	}
	for _, key := range []string{ref.AccessKeyIDKey, ref.SecretAccessKeyKey} {
		if len(secret.Data[key]) == 0 {
			return params, "", fmt.Errorf("key %q is missing or empty in S3 credentials secret %q", key, ref.Name)
		}
	}

	params.Storage = &warpgate.RecordingsStorage{
		Kind:      warpgate.RecordingsStorageKindS3,
		Bucket:    storage.S3.Bucket,
		Region:    storage.S3.Region,
		Endpoint:  storage.S3.Endpoint,
		PathStyle: storage.S3.PathStyle,
		Prefix:    storage.S3.Prefix,
		Credentials: warpgate.S3Credentials{
			Mode:            warpgate.S3CredentialsModeStatic,
			AccessKeyID:     string(secret.Data[ref.AccessKeyIDKey]),
			SecretAccessKey: string(secret.Data[ref.SecretAccessKeyKey]),
		},
		ScratchPath:          storage.ScratchPath,
		ServeThroughWarpgate: storage.ServeThroughWarpgate,
	}
	return params, string(secret.UID) + "/" + secret.ResourceVersion, nil
}

// applyRecordings converges Warpgate to desired and checks that the storage
// works. It writes nothing when applied is set and Warpgate reports no drift.
// On failure it also returns the condition reason.
func applyRecordings(wg *warpgate.Client, desired warpgate.RecordingsParameters, applied bool) (string, error) {
	current, err := wg.GetRecordings()
	if err != nil {
		return "APIError", fmt.Errorf("reading Warpgate parameters: %w", err)
	}
	if current.Enable == nil {
		return "Unsupported", errors.New("this Warpgate version has no recording parameters, 0.27 or newer is required")
	}
	if applied && len(recordingsDrift(desired, *current)) == 0 {
		return "", nil
	}

	if err := wg.UpdateRecordings(desired); err != nil {
		return "APIError", fmt.Errorf("updating Warpgate parameters: %w", err)
	}
	// Warpgate ignores fields it doesn't know, so read the result back.
	current, err = wg.GetRecordings()
	if err != nil {
		return "APIError", fmt.Errorf("reading Warpgate parameters: %w", err)
	}
	if drift := recordingsDrift(desired, *current); len(drift) > 0 {
		return "Unsupported", fmt.Errorf(
			"not accepted by this Warpgate version: %s; scratchPath needs Warpgate 0.30 and serveThroughWarpgate 0.31",
			strings.Join(drift, ", "))
	}

	if *desired.Enable && desired.Storage != nil {
		failure, err := wg.TestRecordingsStorage(*desired.Storage)
		if err != nil {
			return "APIError", fmt.Errorf("testing the recording storage: %w", err)
		}
		if failure != "" {
			return "StorageTestFailed", fmt.Errorf("write test on the recording storage failed: %s", failure)
		}
	}
	return "", nil
}

// recordingsDrift lists the spec.recordings fields whose value in Warpgate
// differs from desired. The secret key can't be compared.
func recordingsDrift(desired, current warpgate.RecordingsParameters) []string {
	var drift []string
	check := func(field string, same bool) {
		if !same {
			drift = append(drift, field)
		}
	}
	check("enabled", current.Enable != nil && *current.Enable == *desired.Enable)
	if desired.Storage == nil {
		return drift
	}
	want, have := desired.Storage, current.Storage
	if have == nil || have.Kind != want.Kind {
		return append(drift, "storage.backend")
	}
	check("storage.scratchPath", have.ScratchPath == want.ScratchPath)
	check("storage.serveThroughWarpgate", have.ServeThroughWarpgate == want.ServeThroughWarpgate)
	check("storage.s3.endpoint", have.Endpoint == want.Endpoint)
	check("storage.s3.bucket", have.Bucket == want.Bucket)
	check("storage.s3.region", have.Region == want.Region)
	check("storage.s3.prefix", have.Prefix == want.Prefix)
	check("storage.s3.pathStyle", have.PathStyle == want.PathStyle)
	check("storage.s3.credentialsSecretRef", have.Credentials.Mode == want.Credentials.Mode &&
		have.Credentials.AccessKeyID == want.Credentials.AccessKeyID)
	return drift
}
