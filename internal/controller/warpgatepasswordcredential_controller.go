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
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	warpgatev1alpha1 "github.com/thereisnotime/warpgate-operator/api/v1alpha1"
	"github.com/thereisnotime/warpgate-operator/internal/warpgate"
)

const passwordCredentialFinalizer = "warpgate.warp.tech/finalizer" // #nosec G101 -- finalizer name, not a credential

// WarpgatePasswordCredentialReconciler reconciles a WarpgatePasswordCredential object.
type WarpgatePasswordCredentialReconciler struct {
	client.Client
	Scheme            *runtime.Scheme
	ReconcileInterval time.Duration
}

// +kubebuilder:rbac:groups=warpgate.warpgate.warp.tech,resources=warpgatepasswordcredentials,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=warpgate.warpgate.warp.tech,resources=warpgatepasswordcredentials/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=warpgate.warpgate.warp.tech,resources=warpgatepasswordcredentials/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile handles the reconciliation loop for WarpgatePasswordCredential resources.
func (r *WarpgatePasswordCredentialReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the CR.
	var cred warpgatev1alpha1.WarpgatePasswordCredential
	if err := r.Get(ctx, req.NamespacedName, &cred); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Get the Warpgate API client from the referenced connection.
	wgClient, err := getWarpgateClient(ctx, r.Client, cred.Namespace, cred.Spec.ConnectionRef)
	if err != nil {
		log.Error(err, "failed to get warpgate client")
		meta.SetStatusCondition(&cred.Status.Conditions, metav1.Condition{
			Type:               readyCondition,
			Status:             metav1.ConditionFalse,
			Reason:             secretErrorReason(err, "ClientError"),
			Message:            fmt.Sprintf("Failed to get Warpgate client: %v", err),
			ObservedGeneration: cred.Generation,
		})
		_ = r.Status().Update(ctx, &cred)
		return ctrl.Result{}, err
	}

	// Handle deletion.
	if !cred.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(&cred, passwordCredentialFinalizer) {
			if cred.Status.UserID != "" && cred.Status.CredentialID != "" {
				if err := wgClient.DeletePasswordCredential(cred.Status.UserID, cred.Status.CredentialID); err != nil && !warpgate.IsNotFound(err) {
					log.Error(err, "failed to delete password credential in Warpgate")
					return ctrl.Result{}, err
				}
				log.Info("deleted password credential in Warpgate", "credentialID", cred.Status.CredentialID)
			}
			controllerutil.RemoveFinalizer(&cred, passwordCredentialFinalizer)
			if err := r.Update(ctx, &cred); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Add finalizer if missing.
	if !controllerutil.ContainsFinalizer(&cred, passwordCredentialFinalizer) {
		controllerutil.AddFinalizer(&cred, passwordCredentialFinalizer)
		if err := r.Update(ctx, &cred); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Resolve the Warpgate user by username.
	wgUser, err := wgClient.GetUserByUsername(cred.Spec.Username)
	if err != nil {
		log.Error(err, "failed to resolve user by username", "username", cred.Spec.Username)
		meta.SetStatusCondition(&cred.Status.Conditions, metav1.Condition{
			Type:               readyCondition,
			Status:             metav1.ConditionFalse,
			Reason:             "UserNotFound",
			Message:            fmt.Sprintf("Failed to resolve user %q: %v", cred.Spec.Username, err),
			ObservedGeneration: cred.Generation,
		})
		_ = r.Status().Update(ctx, &cred)
		return ctrl.Result{}, err
	}
	prevUserID := cred.Status.UserID
	cred.Status.UserID = wgUser.ID

	// Read the password from the referenced Secret.
	var secret corev1.Secret
	if err := r.Get(ctx, types.NamespacedName{
		Name:      cred.Spec.PasswordSecretRef.Name,
		Namespace: cred.Namespace,
	}, &secret); err != nil {
		log.Error(err, "failed to get password secret", "secret", cred.Spec.PasswordSecretRef.Name)
		meta.SetStatusCondition(&cred.Status.Conditions, metav1.Condition{
			Type:               readyCondition,
			Status:             metav1.ConditionFalse,
			Reason:             secretErrorReason(err, "SecretNotFound"),
			Message:            fmt.Sprintf("Failed to get password secret %q: %v", cred.Spec.PasswordSecretRef.Name, err),
			ObservedGeneration: cred.Generation,
		})
		_ = r.Status().Update(ctx, &cred)
		return ctrl.Result{}, err
	}

	key := cred.Spec.PasswordSecretRef.Key
	if key == "" {
		key = "password"
	}
	password, ok := secret.Data[key]
	if !ok {
		err := fmt.Errorf("key %q not found in secret %q", key, cred.Spec.PasswordSecretRef.Name)
		log.Error(err, "password key missing from secret")
		meta.SetStatusCondition(&cred.Status.Conditions, metav1.Condition{
			Type:               readyCondition,
			Status:             metav1.ConditionFalse,
			Reason:             "SecretKeyMissing",
			Message:            err.Error(),
			ObservedGeneration: cred.Generation,
		})
		_ = r.Status().Update(ctx, &cred)
		return ctrl.Result{}, err
	}

	// Warpgate can't update a password credential in place, so a rotated Secret
	// (or a credential that now belongs to a different user) means replacing it.
	// The old credential is removed first so the previous password never
	// outlives the rotation.
	version := passwordSecretVersion(&secret, key)
	userChanged := prevUserID != "" && prevUserID != wgUser.ID
	if cred.Status.CredentialID != "" && (cred.Status.AppliedSecretVersion != version || userChanged) {
		owner := prevUserID
		if owner == "" {
			owner = wgUser.ID
		}
		if err := wgClient.DeletePasswordCredential(owner, cred.Status.CredentialID); err != nil && !warpgate.IsNotFound(err) {
			log.Error(err, "Failed to delete outdated password credential", "credentialID", cred.Status.CredentialID)
			meta.SetStatusCondition(&cred.Status.Conditions, metav1.Condition{
				Type:               readyCondition,
				Status:             metav1.ConditionFalse,
				Reason:             "RotateFailed",
				Message:            fmt.Sprintf("Failed to remove outdated password credential: %v", err),
				ObservedGeneration: cred.Generation,
			})
			_ = r.Status().Update(ctx, &cred)
			return ctrl.Result{}, err
		}
		log.Info("Deleted outdated password credential", "credentialID", cred.Status.CredentialID)
		cred.Status.CredentialID = ""
		cred.Status.AppliedSecretVersion = ""
	}

	// Create the credential if it doesn't exist yet.
	if cred.Status.CredentialID == "" {
		created, err := wgClient.CreatePasswordCredential(wgUser.ID, string(password))
		if err != nil {
			log.Error(err, "failed to create password credential in Warpgate")
			meta.SetStatusCondition(&cred.Status.Conditions, metav1.Condition{
				Type:               readyCondition,
				Status:             metav1.ConditionFalse,
				Reason:             "CreateFailed",
				Message:            fmt.Sprintf("Failed to create password credential: %v", err),
				ObservedGeneration: cred.Generation,
			})
			_ = r.Status().Update(ctx, &cred)
			return ctrl.Result{}, err
		}
		cred.Status.CredentialID = created.ID
		cred.Status.AppliedSecretVersion = version
		log.Info("created password credential in Warpgate", "credentialID", created.ID)
	}

	// Mark as ready.
	meta.SetStatusCondition(&cred.Status.Conditions, metav1.Condition{
		Type:               readyCondition,
		Status:             metav1.ConditionTrue,
		Reason:             "Reconciled",
		Message:            "Password credential is in sync with Warpgate",
		ObservedGeneration: cred.Generation,
	})
	if err := r.Status().Update(ctx, &cred); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: r.ReconcileInterval}, nil
}

// passwordSecretVersion identifies the Secret revision a password was read from.
func passwordSecretVersion(secret *corev1.Secret, key string) string {
	return fmt.Sprintf("%s/%s@%s", secret.Name, key, secret.ResourceVersion)
}

// credentialsForSecret maps a Secret to the password credentials in its
// namespace that read their password from it.
func (r *WarpgatePasswordCredentialReconciler) credentialsForSecret(ctx context.Context, obj client.Object) []reconcile.Request {
	var list warpgatev1alpha1.WarpgatePasswordCredentialList
	if err := r.List(ctx, &list, client.InNamespace(obj.GetNamespace())); err != nil {
		logf.FromContext(ctx).Error(err, "Failed to list password credentials for Secret", "secret", obj.GetName())
		return nil
	}
	var reqs []reconcile.Request
	for _, cred := range list.Items {
		if cred.Spec.PasswordSecretRef.Name == obj.GetName() {
			reqs = append(reqs, reconcile.Request{NamespacedName: types.NamespacedName{
				Name: cred.Name, Namespace: cred.Namespace,
			}})
		}
	}
	return reqs
}

// SetupWithManager sets up the controller with the Manager. It also watches
// Secrets so a rotated password reaches Warpgate without waiting for a resync.
func (r *WarpgatePasswordCredentialReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&warpgatev1alpha1.WarpgatePasswordCredential{}).
		Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.credentialsForSecret)).
		Named("warpgatepasswordcredential").
		Complete(r)
}
