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
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	warpgatev1alpha1 "github.com/thereisnotime/warpgate-operator/api/v1alpha1"
	"github.com/thereisnotime/warpgate-operator/internal/warpgate"
)

// fakeRecordingsAPI mimics Warpgate's parameters API: it stores what it knows,
// ignores the storage fields listed in unknown, and never returns the secret key.
type fakeRecordingsAPI struct {
	params      map[string]any
	unknown     []string
	puts        []map[string]any
	tests       int
	testFailure string
	putStatus   int
	putBody     string
}

func (f *fakeRecordingsAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if r.Method != http.MethodGet {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	switch {
	case r.Method == http.MethodGet:
		_ = json.NewEncoder(w).Encode(f.params)
	case r.Method == http.MethodPut && f.putStatus != 0:
		w.WriteHeader(f.putStatus)
		_, _ = io.WriteString(w, f.putBody)
	case r.Method == http.MethodPut:
		raw, _ := json.Marshal(body)
		var sent map[string]any
		_ = json.Unmarshal(raw, &sent)
		f.puts = append(f.puts, sent)
		if storage, ok := body["recordings_storage"].(map[string]any); ok {
			for _, k := range f.unknown {
				delete(storage, k)
			}
			storage["credentials"].(map[string]any)["secret_access_key"] = ""
		}
		maps.Copy(f.params, body)
		w.WriteHeader(http.StatusCreated)
	default:
		f.tests++
		_ = json.NewEncoder(w).Encode(map[string]any{"success": f.testFailure == "", "error": f.testFailure})
	}
}

var _ = Describe("WarpgateInstance recordings", func() {
	const (
		instName   = "rec-inst"
		pwSecret   = "rec-inst-pw"
		s3Secret   = "rec-inst-s3"
		connName   = instName + "-connection"
		authSecret = instName + "-admin-auth"
	)
	nn := types.NamespacedName{Name: instName, Namespace: testNamespace}

	var (
		api        *fakeRecordingsAPI
		srv        *httptest.Server
		reconciler *WarpgateInstanceReconciler
	)

	newInstance := func(rec *warpgatev1alpha1.RecordingsSpec) *warpgatev1alpha1.WarpgateInstance {
		return &warpgatev1alpha1.WarpgateInstance{
			ObjectMeta: metav1.ObjectMeta{Name: instName, Namespace: testNamespace},
			Spec: warpgatev1alpha1.WarpgateInstanceSpec{
				AdminPasswordSecretRef: warpgatev1alpha1.SecretKeyRef{Name: pwSecret},
				TLS:                    &warpgatev1alpha1.InstanceTLSSpec{CertManager: new(false)},
				Recordings:             rec,
			},
		}
	}
	s3Recordings := func() *warpgatev1alpha1.RecordingsSpec {
		return &warpgatev1alpha1.RecordingsSpec{
			Enabled: true,
			Storage: &warpgatev1alpha1.RecordingsStorageSpec{
				ScratchPath:          "/data/scratch",
				ServeThroughWarpgate: true,
				S3: warpgatev1alpha1.S3RecordingsSpec{
					Endpoint: "https://s3.example.com", Bucket: "rec", Region: "us-east-1",
					Prefix: "production/", PathStyle: true,
					CredentialsSecretRef: warpgatev1alpha1.S3CredentialsSecretRef{Name: s3Secret},
				},
			},
		}
	}
	createS3Secret := func() {
		Expect(k8sClient.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: s3Secret, Namespace: testNamespace},
			Data:       map[string][]byte{"accessKeyId": []byte("AKIDEXAMPLE"), "secretAccessKey": []byte("first-secret")},
		})).To(Succeed())
	}
	get := func() *warpgatev1alpha1.WarpgateInstance {
		var inst warpgatev1alpha1.WarpgateInstance
		Expect(k8sClient.Get(ctx, nn, &inst)).To(Succeed())
		return &inst
	}
	condition := func() *metav1.Condition {
		return meta.FindStatusCondition(get().Status.Conditions, recordingsCondition)
	}
	reconcileOnce := func() error {
		_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: nn})
		return err
	}
	// start creates the instance, marks its Deployment ready and points the
	// cached client of the auto-created connection at the fake API.
	start := func(rec *warpgatev1alpha1.RecordingsSpec) {
		Expect(k8sClient.Create(ctx, newInstance(rec))).To(Succeed())
		Expect(reconcileOnce()).To(Succeed())

		var deploy appsv1.Deployment
		Expect(k8sClient.Get(ctx, nn, &deploy)).To(Succeed())
		deploy.Status.Replicas, deploy.Status.ReadyReplicas = 1, 1
		Expect(k8sClient.Status().Update(ctx, &deploy)).To(Succeed())

		var conn warpgatev1alpha1.WarpgateConnection
		connKey := types.NamespacedName{Name: connName, Namespace: testNamespace}
		Expect(k8sClient.Get(ctx, connKey, &conn)).To(Succeed())
		cfg, err := connectionConfig(ctx, k8sClient, &conn)
		Expect(err).NotTo(HaveOccurred())
		warpgateClients.mu.Lock()
		warpgateClients.entries[connKey] = clientCacheEntry{cfg: cfg, client: warpgate.NewTestClient(srv.URL)}
		warpgateClients.mu.Unlock()
	}

	BeforeEach(func() {
		api = &fakeRecordingsAPI{params: map[string]any{
			"recordings_enable":  false,
			"recordings_storage": map[string]any{"kind": "Disk", "path": "/data/recordings"},
		}}
		srv = httptest.NewServer(api)
		reconciler = &WarpgateInstanceReconciler{Client: k8sClient, Scheme: scheme.Scheme}
		Expect(k8sClient.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: pwSecret, Namespace: testNamespace},
			Data:       map[string][]byte{"password": []byte("pw")},
		})).To(Succeed())
	})

	AfterEach(func() {
		srv.Close()
		warpgateClients.evict(types.NamespacedName{Name: connName, Namespace: testNamespace})
		om := func(name string) metav1.ObjectMeta {
			return metav1.ObjectMeta{Name: name, Namespace: testNamespace}
		}
		deleteIgnoringFinalizers(
			&warpgatev1alpha1.WarpgateInstance{ObjectMeta: om(instName)},
			&warpgatev1alpha1.WarpgateConnection{ObjectMeta: om(connName)},
			&appsv1.Deployment{ObjectMeta: om(instName)},
			&corev1.Secret{ObjectMeta: om(pwSecret)},
			&corev1.Secret{ObjectMeta: om(s3Secret)},
			&corev1.Secret{ObjectMeta: om(authSecret)},
		)
	})

	It("leaves Warpgate alone and sets no condition when recordings is omitted", func() {
		start(nil)
		Expect(reconcileOnce()).To(Succeed())
		Expect(condition()).To(BeNil())
		Expect(api.puts).To(BeEmpty())
	})

	It("waits for a ready pod", func() {
		createS3Secret()
		Expect(k8sClient.Create(ctx, newInstance(s3Recordings()))).To(Succeed())
		Expect(reconcileOnce()).To(Succeed())
		Expect(condition().Reason).To(Equal("InstanceNotReady"))
	})

	It("applies and tests the S3 storage once, then stays quiet", func() {
		createS3Secret()
		start(s3Recordings())
		Expect(reconcileOnce()).To(Succeed())

		Expect(api.puts).To(HaveLen(1))
		Expect(api.puts[0]).To(Equal(map[string]any{
			"recordings_enable": true,
			"recordings_storage": map[string]any{
				"kind": "S3", "bucket": "rec", "region": "us-east-1",
				"endpoint": "https://s3.example.com", "path_style": true, "prefix": "production/",
				"scratch_path": "/data/scratch", "serve_through_warpgate": true,
				"credentials": map[string]any{
					"mode": "Static", "access_key_id": "AKIDEXAMPLE", "secret_access_key": "first-secret",
				},
			},
		}))
		Expect(condition().Status).To(Equal(metav1.ConditionTrue))

		Expect(reconcileOnce()).To(Succeed())
		Expect(api.puts).To(HaveLen(1))
		Expect(api.tests).To(Equal(1))
	})

	It("reverts drift", func() {
		createS3Secret()
		start(s3Recordings())
		Expect(reconcileOnce()).To(Succeed())
		api.params["recordings_enable"] = false
		Expect(reconcileOnce()).To(Succeed())
		Expect(api.puts).To(HaveLen(2))
		Expect(api.params["recordings_enable"]).To(BeTrue())
	})

	It("applies a rotated secret key and maps the Secret to the instance", func() {
		createS3Secret()
		start(s3Recordings())
		Expect(reconcileOnce()).To(Succeed())

		var secret corev1.Secret
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: s3Secret, Namespace: testNamespace}, &secret)).To(Succeed())
		secret.Data["secretAccessKey"] = []byte("second-secret")
		Expect(k8sClient.Update(ctx, &secret)).To(Succeed())
		Expect(reconciler.instancesForSecret(ctx, &secret)).To(ContainElement(reconcile.Request{NamespacedName: nn}))

		Expect(reconcileOnce()).To(Succeed())
		Expect(api.puts).To(HaveLen(2))
		creds := api.puts[1]["recordings_storage"].(map[string]any)["credentials"].(map[string]any)
		Expect(creds["secret_access_key"]).To(Equal("second-secret"))
	})

	It("only toggles recording when storage is omitted", func() {
		start(&warpgatev1alpha1.RecordingsSpec{Enabled: true})
		Expect(reconcileOnce()).To(Succeed())
		Expect(api.puts).To(Equal([]map[string]any{{"recordings_enable": true}}))
		Expect(api.tests).To(BeZero())
	})

	It("clears the condition when recordings is removed", func() {
		createS3Secret()
		start(s3Recordings())
		Expect(reconcileOnce()).To(Succeed())
		inst := get()
		inst.Spec.Recordings = nil
		Expect(k8sClient.Update(ctx, inst)).To(Succeed())
		Expect(reconcileOnce()).To(Succeed())
		Expect(condition()).To(BeNil())
		Expect(get().Status.RecordingsCredentialsVersion).To(BeEmpty())
		Expect(api.puts).To(HaveLen(1))
	})

	It("reports a missing credentials Secret without affecting Ready", func() {
		createS3Secret()
		start(s3Recordings())
		Expect(k8sClient.Delete(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: s3Secret, Namespace: testNamespace}})).To(Succeed())
		Expect(reconcileOnce()).To(MatchError(ContainSubstring(s3Secret)))
		Expect(condition().Reason).To(Equal("CredentialsUnavailable"))
		Expect(meta.IsStatusConditionTrue(get().Status.Conditions, "Ready")).To(BeTrue())
	})

	It("reports a failing storage test with the credentials redacted, and retries it", func() {
		createS3Secret()
		api.testFailure = "key AKIDEXAMPLE with first-secret was rejected"
		start(s3Recordings())
		err := reconcileOnce()
		Expect(err).To(HaveOccurred())
		Expect(condition().Reason).To(Equal("StorageTestFailed"))
		for _, msg := range []string{err.Error(), condition().Message} {
			Expect(msg).To(ContainSubstring("was rejected"))
			Expect(msg).NotTo(Or(ContainSubstring("AKIDEXAMPLE"), ContainSubstring("first-secret")))
		}

		api.testFailure = ""
		Expect(reconcileOnce()).To(Succeed())
		Expect(condition().Status).To(Equal(metav1.ConditionTrue))
	})

	It("reports a rejected update with the credentials redacted", func() {
		createS3Secret()
		api.putStatus, api.putBody = http.StatusBadRequest, "bad value first-secret"
		start(s3Recordings())
		Expect(reconcileOnce()).To(HaveOccurred())
		Expect(condition().Reason).To(Equal("APIError"))
		Expect(condition().Message).To(ContainSubstring("status 400"))
		Expect(condition().Message).NotTo(ContainSubstring("first-secret"))
	})

	It("reports fields an older Warpgate ignores", func() {
		createS3Secret()
		api.unknown = []string{"scratch_path", "serve_through_warpgate"}
		start(s3Recordings())
		Expect(reconcileOnce()).To(HaveOccurred())
		Expect(condition().Reason).To(Equal("Unsupported"))
		Expect(condition().Message).To(ContainSubstring("storage.scratchPath, storage.serveThroughWarpgate"))
	})

	It("reports a Warpgate without recording parameters and writes nothing", func() {
		createS3Secret()
		api.params = map[string]any{"record_scp": true}
		start(s3Recordings())
		Expect(reconcileOnce()).To(HaveOccurred())
		Expect(condition().Reason).To(Equal("Unsupported"))
		Expect(api.puts).To(BeEmpty())
	})

	It("is rejected by the API server together with createConnection=false", func() {
		inst := newInstance(s3Recordings())
		inst.Spec.CreateConnection = new(false)
		Expect(k8sClient.Create(ctx, inst)).To(MatchError(ContainSubstring("recordings requires createConnection")))
	})
})
