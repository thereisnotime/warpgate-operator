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
	"net/http"
	"net/http/httptest"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	warpgatev1alpha1 "github.com/thereisnotime/warpgate-operator/api/v1alpha1"
)

type userRoleCalls struct {
	mu          sync.Mutex
	posts, puts int
	postExpiry  []*string
}

func (c *userRoleCalls) counts() (int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.posts, c.puts
}

var _ = Describe("WarpgateUserRole drift policy", func() {
	const (
		secretName = "userrole-drift-token"
		connName   = "userrole-drift-conn"
		crName     = "userrole-drift-binding"
		firstExp   = "2030-01-01T10:00:00Z"
		secondExp  = "2030-01-01T12:00:00Z"
	)

	var (
		reconciler *WarpgateUserRoleReconciler
		mockServer *httptest.Server
		calls      *userRoleCalls
		nn         = types.NamespacedName{Name: crName, Namespace: testNamespace}
	)

	reconcileTimes := func(n int) {
		for range n {
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: nn})
			Expect(err).NotTo(HaveOccurred())
		}
	}

	createCR := func(policy warpgatev1alpha1.DriftPolicy) {
		Expect(k8sClient.Create(ctx, &warpgatev1alpha1.WarpgateUserRole{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: testNamespace},
			Spec: warpgatev1alpha1.WarpgateUserRoleSpec{
				ConnectionRef: connName,
				Username:      "testuser",
				RoleName:      "testrole",
				ExpiresAt:     firstExp,
				DriftPolicy:   policy,
			},
		})).To(Succeed())
	}

	BeforeEach(func() {
		reconciler = &WarpgateUserRoleReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		calls = &userRoleCalls{}

		mux := http.NewServeMux()
		mockLogin(mux)
		mux.HandleFunc("/@warpgate/admin/api/users", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "user-uuid-1", "username": "testuser"}})
		})
		mux.HandleFunc("/@warpgate/admin/api/roles", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "role-uuid-1", "name": "testrole"}})
		})
		mux.HandleFunc("/@warpgate/admin/api/users/user-uuid-1/roles/role-uuid-1", func(w http.ResponseWriter, r *http.Request) {
			calls.mu.Lock()
			defer calls.mu.Unlock()
			switch r.Method {
			case http.MethodPost:
				var body struct {
					ExpiresAt *string `json:"expires_at"`
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				calls.posts++
				calls.postExpiry = append(calls.postExpiry, body.ExpiresAt)
				w.WriteHeader(http.StatusCreated)
			case http.MethodPut:
				calls.puts++
				w.WriteHeader(http.StatusOK)
			case http.MethodDelete:
				w.WriteHeader(http.StatusNoContent)
			default:
				http.NotFound(w, r)
			}
		})
		mockServer = httptest.NewServer(mux)

		Expect(k8sClient.Create(ctx, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: testNamespace},
			Data:       map[string][]byte{"username": []byte("admin"), "password": []byte("test-pass")},
		})).To(Succeed())
		Expect(k8sClient.Create(ctx, &warpgatev1alpha1.WarpgateConnection{
			ObjectMeta: metav1.ObjectMeta{Name: connName, Namespace: testNamespace},
			Spec: warpgatev1alpha1.WarpgateConnectionSpec{
				Host:               mockServer.URL,
				AuthSecretRef:      warpgatev1alpha1.AuthSecretRef{Name: secretName},
				InsecureSkipVerify: true,
			},
		})).To(Succeed())
	})

	AfterEach(func() {
		mockServer.Close()

		cr := &warpgatev1alpha1.WarpgateUserRole{}
		if err := k8sClient.Get(ctx, nn, cr); err == nil {
			controllerutil.RemoveFinalizer(cr, warpgateUserRoleFinalizer)
			_ = k8sClient.Update(ctx, cr)
			_ = k8sClient.Delete(ctx, cr)
		}
		conn := &warpgatev1alpha1.WarpgateConnection{}
		if err := k8sClient.Get(ctx, types.NamespacedName{Name: connName, Namespace: testNamespace}, conn); err == nil {
			controllerutil.RemoveFinalizer(conn, warpgateFinalizer)
			_ = k8sClient.Update(ctx, conn)
			_ = k8sClient.Delete(ctx, conn)
		}
		_ = k8sClient.Delete(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: testNamespace}})
	})

	It("sends the expiry with the create call", func() {
		createCR(warpgatev1alpha1.DriftPolicyIgnore)
		reconcileTimes(2)

		Expect(calls.postExpiry).To(HaveLen(1))
		Expect(calls.postExpiry[0]).NotTo(BeNil())
		Expect(*calls.postExpiry[0]).To(Equal(firstExp))
	})

	It("defaults to Revert and re-applies the binding on every reconcile", func() {
		createCR("")
		var cr warpgatev1alpha1.WarpgateUserRole
		Expect(k8sClient.Get(ctx, nn, &cr)).To(Succeed())
		Expect(cr.Spec.DriftPolicy).To(Equal(warpgatev1alpha1.DriftPolicyRevert))

		reconcileTimes(4)
		posts, puts := calls.counts()
		Expect(posts).To(Equal(4))
		Expect(puts).To(Equal(4))
	})

	It("with Ignore, applies once per generation and leaves later passes alone", func() {
		createCR(warpgatev1alpha1.DriftPolicyIgnore)
		reconcileTimes(4)

		posts, puts := calls.counts()
		Expect(posts).To(Equal(1))
		Expect(puts).To(Equal(1))

		var cr warpgatev1alpha1.WarpgateUserRole
		Expect(k8sClient.Get(ctx, nn, &cr)).To(Succeed())
		Expect(cr.Status.AppliedGeneration).To(Equal(cr.Generation))
		readyCond := findReadyCondition(cr.Status.Conditions)
		Expect(readyCond).NotTo(BeNil())
		Expect(readyCond.Status).To(Equal(metav1.ConditionTrue))
	})

	It("with Ignore, re-applies when the spec changes", func() {
		createCR(warpgatev1alpha1.DriftPolicyIgnore)
		reconcileTimes(2)

		var cr warpgatev1alpha1.WarpgateUserRole
		Expect(k8sClient.Get(ctx, nn, &cr)).To(Succeed())
		cr.Spec.ExpiresAt = secondExp
		Expect(k8sClient.Update(ctx, &cr)).To(Succeed())
		reconcileTimes(2)

		posts, puts := calls.counts()
		Expect(posts).To(Equal(2))
		Expect(puts).To(Equal(2))
		Expect(*calls.postExpiry[1]).To(Equal(secondExp))
	})
})
