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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DefaultWarpgateVersion is the Warpgate image tag deployed when a
// WarpgateInstance pins neither spec.version nor spec.image. Kept current so new
// instances land on a maintained, distroless Warpgate release by default.
const DefaultWarpgateVersion = "0.32.0"

// DefaultSeedImage is the utility image used by the config-seed init container on
// shell-less (distroless, Warpgate >= 0.27) deployments. It must ship a POSIX
// shell plus cp/sed/awk; busybox does. Pinned by multi-arch manifest digest so
// the seed step is reproducible and independent of the Warpgate image.
const DefaultSeedImage = "docker.io/library/busybox:1.38.0@sha256:850f8d5ddea5167d5818f023fbbf809d9dcffc9d3c844e597e26b27b401ab7d5"

// WarpgateInstanceSpec defines the desired state of a Warpgate deployment.
// +kubebuilder:validation:XValidation:rule="!has(self.recordings) || !has(self.createConnection) || self.createConnection",message="recordings requires createConnection, the operator applies it through the auto-created WarpgateConnection"
type WarpgateInstanceSpec struct {
	// version is the Warpgate image tag to deploy (e.g. "0.21.1", "latest").
	// Defaults to the operator's current default when omitted.
	// +optional
	// +kubebuilder:default="0.32.0"
	Version string `json:"version,omitempty"`

	// image overrides the full image reference. Defaults to ghcr.io/warp-tech/warpgate:<version>.
	// +optional
	Image string `json:"image,omitempty"`

	// seedImage overrides the utility image used by the config-seed init container
	// on shell-less (distroless, Warpgate >= 0.27) deployments. It must contain a
	// POSIX shell plus cp/sed/awk (busybox does). Defaults to a pinned busybox.
	// Ignored for shell-bearing Warpgate images (<= 0.26), which seed in-image.
	// +optional
	SeedImage string `json:"seedImage,omitempty"`

	// replicas is the number of Warpgate pods. Defaults to 1.
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	Replicas *int32 `json:"replicas,omitempty"`

	// adminPasswordSecretRef references a Secret containing the initial admin password.
	// +required
	AdminPasswordSecretRef SecretKeyRef `json:"adminPasswordSecretRef"`

	// http configures the HTTP/HTTPS protocol listener.
	// +optional
	HTTP *HTTPListenerSpec `json:"http,omitempty"`

	// ssh configures the SSH protocol listener.
	// +optional
	SSH *SSHListenerSpec `json:"ssh,omitempty"`

	// kubernetes configures the Kubernetes protocol proxy listener.
	// +optional
	Kubernetes *ProtocolListenerSpec `json:"kubernetes,omitempty"`

	// mysql configures the MySQL protocol proxy listener.
	// +optional
	MySQL *ProtocolListenerSpec `json:"mysql,omitempty"`

	// postgresql configures the PostgreSQL protocol proxy listener.
	// +optional
	PostgreSQL *ProtocolListenerSpec `json:"postgresql,omitempty"`

	// storage configures persistent storage for Warpgate data.
	// +optional
	Storage *StorageSpec `json:"storage,omitempty"`

	// tls configures TLS certificate provisioning.
	// +optional
	TLS *InstanceTLSSpec `json:"tls,omitempty"`

	// sshKeysSecretName references a Secret containing SSH host/client keys.
	// Expected keys: client-ed25519, client-rsa, host-ed25519, host-rsa.
	// If not set, Warpgate generates its own keys on first boot.
	// +optional
	SSHKeysSecretName string `json:"sshKeysSecretName,omitempty"`

	// configOverride allows providing a complete warpgate.yaml config that replaces
	// the auto-generated one. Mounted as a ConfigMap.
	// +optional
	ConfigOverride string `json:"configOverride,omitempty"`

	// databaseURL overrides the default SQLite database with a PostgreSQL connection string.
	// Example: "postgres://user:pass@host:5432/warpgate"
	// This field is deprecated because the value (including any password) is stored in
	// plain text in this resource and in the generated Deployment. Use databaseURLSecretRef.
	// +optional
	DatabaseURL string `json:"databaseURL,omitempty"`

	// databaseURLSecretRef references a Secret key holding the database connection string.
	// Takes precedence over databaseURL. The key defaults to "url".
	// +optional
	DatabaseURLSecretRef *SecretKeyRef `json:"databaseURLSecretRef,omitempty"`

	// recordSessions enables session recording at initial setup only. Defaults to false.
	// Use recordings to keep the setting reconciled; it takes precedence once Warpgate is running.
	// +optional
	RecordSessions *bool `json:"recordSessions,omitempty"`

	// recordings configures session recording through Warpgate's admin API and keeps
	// it reconciled, on new and existing instances. When omitted, the operator leaves
	// Warpgate's recording settings alone. Requires createConnection and Warpgate 0.27+.
	// +optional
	Recordings *RecordingsSpec `json:"recordings,omitempty"`

	// strategy overrides the default deployment update strategy.
	// Use "Recreate" when using RWO persistent volumes (default).
	// +optional
	// +kubebuilder:default="Recreate"
	// +kubebuilder:validation:Enum=Recreate;RollingUpdate
	Strategy string `json:"strategy,omitempty"`

	// ingress configures an Ingress resource for the HTTP listener.
	// +optional
	Ingress *IngressSpec `json:"ingress,omitempty"`

	// resources defines CPU/memory requests and limits for the Warpgate container.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// nodeSelector constrains which nodes the pod can be scheduled on.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// tolerations for scheduling.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// createConnection when true (default) auto-creates a WarpgateConnection CR
	// pointing to this instance, so other CRDs can reference it.
	// +optional
	// +kubebuilder:default=true
	CreateConnection *bool `json:"createConnection,omitempty"`

	// externalHost sets the external hostname for Warpgate cookie domain and URL generation.
	// +optional
	ExternalHost string `json:"externalHost,omitempty"`

	// secretBackends configures external secret backends (e.g. HashiCorp Vault / OpenBao).
	// Requires Warpgate v0.30.0+.
	// +optional
	SecretBackends *SecretBackendsSpec `json:"secretBackends,omitempty"`

	// sso configures OpenID Connect single sign-on providers. Each provider's
	// client secret is read from a referenced Secret and injected at runtime, so
	// it never lands in the generated ConfigMap. Ignored when configOverride is
	// set (the override owns the whole config).
	// +optional
	SSO *SSOSpec `json:"sso,omitempty"`

	// podSecurityContext sets the pod-level security context. When unset, the
	// operator defaults fsGroup (with fsGroupChangePolicy OnRootMismatch) so
	// Warpgate, which runs non-root, can write its data directory on CSI volumes
	// that provision root-owned filesystems. Set it explicitly to override the
	// default; set an empty fsGroup-less context to opt out.
	// +optional
	PodSecurityContext *corev1.PodSecurityContext `json:"podSecurityContext,omitempty"`
}

// RecordingsSpec configures session recording.
type RecordingsSpec struct {
	// enabled turns session recording on or off.
	// +required
	Enabled bool `json:"enabled"`

	// storage configures where recordings are stored. When omitted, Warpgate keeps
	// the storage it is currently set up with (local disk on a new instance).
	// +optional
	Storage *RecordingsStorageSpec `json:"storage,omitempty"`
}

// RecordingsStorageSpec configures where session recordings are stored.
type RecordingsStorageSpec struct {
	// backend is the storage backend. Only "s3" (S3 and S3-compatible object
	// storage) is supported and it is the default.
	// +optional
	// +kubebuilder:default=s3
	// +kubebuilder:validation:Enum=s3
	Backend string `json:"backend,omitempty"`

	// scratchPath is the directory in the Warpgate container that buffers recordings
	// until they are uploaded. Defaults to Warpgate's own default under /data.
	// Requires Warpgate 0.30+.
	// +optional
	ScratchPath string `json:"scratchPath,omitempty"`

	// serveThroughWarpgate streams recordings through Warpgate on playback instead of
	// redirecting the browser to a presigned URL. Enable it when browsers can't reach
	// the endpoint. Requires Warpgate 0.31+.
	// +optional
	ServeThroughWarpgate bool `json:"serveThroughWarpgate,omitempty"`

	// s3 configures the bucket.
	// +required
	S3 S3RecordingsSpec `json:"s3"`
}

// S3RecordingsSpec configures an S3 or S3-compatible bucket.
type S3RecordingsSpec struct {
	// endpoint is the URL of an S3-compatible service. Omit it for AWS S3.
	// +optional
	// +kubebuilder:validation:Pattern=`^https?://`
	Endpoint string `json:"endpoint,omitempty"`

	// bucket is the bucket name. The bucket must already exist.
	// +required
	// +kubebuilder:validation:MinLength=1
	Bucket string `json:"bucket"`

	// region is the bucket's region. S3-compatible services usually accept "us-east-1".
	// +required
	// +kubebuilder:validation:MinLength=1
	Region string `json:"region"`

	// prefix is prepended to the key of every recording.
	// +optional
	Prefix string `json:"prefix,omitempty"`

	// pathStyle uses path-style addressing (host/bucket/key), which most
	// S3-compatible services need.
	// +optional
	PathStyle bool `json:"pathStyle,omitempty"`

	// credentialsSecretRef references the Secret holding the S3 credentials. A change
	// to the Secret is applied to Warpgate without a restart.
	// +required
	CredentialsSecretRef S3CredentialsSecretRef `json:"credentialsSecretRef"`
}

// S3CredentialsSecretRef references S3 credentials in a Secret in the same namespace.
type S3CredentialsSecretRef struct {
	// name is the name of the Secret.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// accessKeyIdKey is the key holding the access key ID. Defaults to "accessKeyId".
	// +optional
	// +kubebuilder:default=accessKeyId
	AccessKeyIDKey string `json:"accessKeyIdKey,omitempty"`

	// secretAccessKeyKey is the key holding the secret access key. Defaults to "secretAccessKey".
	// +optional
	// +kubebuilder:default=secretAccessKey
	SecretAccessKeyKey string `json:"secretAccessKeyKey,omitempty"`
}

// SSOSpec configures Warpgate's OpenID Connect single sign-on providers.
type SSOSpec struct {
	// providers is the list of SSO providers to configure.
	// +required
	// +kubebuilder:validation:MinItems=1
	Providers []SSOProviderSpec `json:"providers"`
}

// SSOProviderSpec is a single OpenID Connect provider (the generic "custom"
// Warpgate provider type). Role syncing requires the provider to emit a
// warpgate_roles claim, so include the scope that carries it in scopes.
type SSOProviderSpec struct {
	// name is the provider's unique id, used in the login URL and as the key for
	// its injected client-secret environment variable.
	// +required
	Name string `json:"name"`

	// label is the human-friendly name shown on the login page. Defaults to name.
	// +optional
	Label string `json:"label,omitempty"`

	// type is the Warpgate provider type. Only "custom" (generic OIDC) is
	// supported and it is the default.
	// +optional
	// +kubebuilder:default=custom
	// +kubebuilder:validation:Enum=custom
	Type string `json:"type,omitempty"`

	// autoCreateUsers creates a Warpgate user on first successful login.
	// +optional
	AutoCreateUsers bool `json:"autoCreateUsers,omitempty"`

	// clientID is the OIDC client id.
	// +required
	ClientID string `json:"clientID"`

	// clientSecretSecretRef references a Secret key holding the OIDC client
	// secret. It is injected as an environment variable and written into the
	// config at runtime, so it is never stored in the ConfigMap.
	// +required
	ClientSecretSecretRef SecretKeyRef `json:"clientSecretSecretRef"`

	// issuerURL is the OIDC issuer URL; its /.well-known/openid-configuration
	// must be reachable from the Warpgate pod.
	// +required
	IssuerURL string `json:"issuerURL"`

	// scopes are the OAuth scopes to request. Include the scope that carries the
	// warpgate_roles claim when using role sync.
	// +required
	// +kubebuilder:validation:MinItems=1
	Scopes []string `json:"scopes"`

	// roleMappings maps a value from the provider's warpgate_roles claim to a
	// Warpgate role name. When set, only the mapped roles are synced.
	// +optional
	RoleMappings map[string]string `json:"roleMappings,omitempty"`

	// additionalTrustedAudiences accepts ID tokens whose audience is one of these
	// values in addition to the client id.
	// +optional
	AdditionalTrustedAudiences []string `json:"additionalTrustedAudiences,omitempty"`

	// trustUnknownAudiences disables audience validation on the ID token.
	// +optional
	TrustUnknownAudiences bool `json:"trustUnknownAudiences,omitempty"`
}

// SecretBackendsSpec configures external secret backends for Warpgate.
type SecretBackendsSpec struct {
	// vault configures a HashiCorp Vault or OpenBao secret backend.
	// +optional
	Vault *VaultSecretBackendSpec `json:"vault,omitempty"`
}

// VaultSecretBackendSpec configures a HashiCorp Vault / OpenBao backend for storing
// Warpgate passwords and SSH private keys.
type VaultSecretBackendSpec struct {
	// url is the Vault/OpenBao server address (e.g. "https://vault.example.com").
	// +required
	URL string `json:"url"`

	// path is the KV mount path in Vault. Defaults to "secret".
	// +optional
	// +kubebuilder:default="secret"
	Path string `json:"path,omitempty"`

	// tokenSecretRef references a Secret whose key holds the Vault token.
	// Mutually exclusive with appRole.
	// +optional
	TokenSecretRef *SecretKeyRef `json:"tokenSecretRef,omitempty"`

	// appRole configures AppRole authentication.
	// Mutually exclusive with tokenSecretRef.
	// +optional
	AppRole *VaultAppRoleSpec `json:"appRole,omitempty"`

	// tlsSkipVerify disables TLS verification for the Vault connection.
	// Not recommended for production.
	// +optional
	TLSSkipVerify bool `json:"tlsSkipVerify,omitempty"`

	// caBundleSecretRef references a Secret containing a PEM CA bundle for the Vault TLS connection.
	// +optional
	CABundleSecretRef *SecretKeyRef `json:"caBundleSecretRef,omitempty"`
}

// VaultAppRoleSpec configures AppRole authentication for a Vault backend.
type VaultAppRoleSpec struct {
	// roleID is the AppRole role ID.
	// +required
	RoleID string `json:"roleID"`

	// secretIDSecretRef references a Secret whose key holds the AppRole secret ID.
	// +required
	SecretIDSecretRef SecretKeyRef `json:"secretIDSecretRef"`
}

// HTTPListenerSpec configures the HTTP/HTTPS protocol listener.
type HTTPListenerSpec struct {
	// enabled enables the HTTP listener. Defaults to true.
	// +optional
	// +kubebuilder:default=true
	Enabled *bool `json:"enabled,omitempty"`
	// port is the container port. Defaults to 8888.
	// +optional
	// +kubebuilder:default=8888
	Port *int32 `json:"port,omitempty"`
	// externalPort is the public port advertised in external URLs and the SSO
	// redirect_uri (the port clients actually reach Warpgate on, e.g. 443 behind
	// an ingress or TLS passthrough), independent of the in-cluster listener
	// port. When unset and externalHost is set, it defaults to 443 so the
	// redirect_uri omits the port; when both are unset, Warpgate falls back to
	// the listener port.
	// +optional
	ExternalPort *int32 `json:"externalPort,omitempty"`
	// serviceType is the Kubernetes Service type (ClusterIP, NodePort, LoadBalancer). Defaults to ClusterIP.
	// +optional
	// +kubebuilder:default="ClusterIP"
	// +kubebuilder:validation:Enum=ClusterIP;NodePort;LoadBalancer
	ServiceType string `json:"serviceType,omitempty"`
}

// SSHListenerSpec configures the SSH protocol listener.
type SSHListenerSpec struct {
	// enabled enables the SSH listener.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
	// port is the container port. Defaults to 2222.
	// +optional
	// +kubebuilder:default=2222
	Port *int32 `json:"port,omitempty"`
	// serviceType for the SSH service. Defaults to ClusterIP.
	// +optional
	// +kubebuilder:default="ClusterIP"
	// +kubebuilder:validation:Enum=ClusterIP;NodePort;LoadBalancer
	ServiceType string `json:"serviceType,omitempty"`
}

// ProtocolListenerSpec configures a generic protocol proxy listener
// (Kubernetes, MySQL, PostgreSQL).
type ProtocolListenerSpec struct {
	// enabled enables this protocol listener.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
	// port is the container port.
	// +optional
	Port *int32 `json:"port,omitempty"`
	// externalHost is the public hostname this protocol is reached on, advertised
	// in generated client configs (for a Kubernetes listener, the kubeconfig
	// server URL). Use it when the proxy is fronted on a different hostname than
	// the gate's HTTP host (e.g. a dedicated SNI name for TLS passthrough). When
	// unset, Warpgate falls back to the instance externalHost.
	// +optional
	ExternalHost string `json:"externalHost,omitempty"`
	// externalPort is the public port advertised in generated client configs (the
	// port clients actually reach this listener on, e.g. 443 behind TLS
	// passthrough), independent of the in-cluster listener port. When unset and
	// externalHost is set, it defaults to 443; when both are unset, Warpgate falls
	// back to the listener port.
	// +optional
	ExternalPort *int32 `json:"externalPort,omitempty"`
	// proxyProtocol makes the listener expect a HAProxy PROXY protocol (v1/v2)
	// header on every connection, so Warpgate records the real client address
	// instead of the address of the TCP proxy in front of it (e.g. an ingress
	// doing TLS passthrough). Enable it only when everything that connects to
	// this listener sends the header: connections without one are rejected.
	// Needs Warpgate 0.27 or newer. Defaults to false.
	// +optional
	ProxyProtocol *bool `json:"proxyProtocol,omitempty"`
	// serviceType is the Kubernetes Service type (ClusterIP, NodePort, LoadBalancer). Defaults to ClusterIP.
	// +optional
	// +kubebuilder:default="ClusterIP"
	// +kubebuilder:validation:Enum=ClusterIP;NodePort;LoadBalancer
	ServiceType string `json:"serviceType,omitempty"`
}

// StorageSpec configures persistent storage for Warpgate data.
type StorageSpec struct {
	// enabled enables persistent storage via PVC. When false, uses emptyDir.
	// +optional
	// +kubebuilder:default=true
	Enabled *bool `json:"enabled,omitempty"`
	// size is the PVC size. Defaults to 1Gi.
	// +optional
	// +kubebuilder:default="1Gi"
	Size string `json:"size,omitempty"`
	// storageClassName overrides the default StorageClass.
	// +optional
	StorageClassName *string `json:"storageClassName,omitempty"`
	// existingClaimName uses an existing PVC instead of creating one.
	// +optional
	ExistingClaimName string `json:"existingClaimName,omitempty"`
}

// InstanceTLSSpec configures TLS certificate provisioning.
type InstanceTLSSpec struct {
	// certManager enables automatic TLS cert provisioning via cert-manager.
	// The operator creates a Certificate whose Secret (<name>-tls) is mounted
	// into the pod and served by Warpgate. The Deployment is created once
	// cert-manager has issued that Secret.
	// +optional
	CertManager *bool `json:"certManager,omitempty"`
	// issuerRef references a custom cert-manager issuer.
	// +optional
	IssuerRef *CertIssuerRef `json:"issuerRef,omitempty"`
	// secretName references an existing TLS Secret (with tls.crt and tls.key).
	// If set, this Secret is mounted and served instead of the cert-manager one.
	// +optional
	SecretName string `json:"secretName,omitempty"`

	// verifyConnection controls TLS verification on the auto-created WarpgateConnection.
	// Unset: verify against the served TLS Secret (secretName, or the cert-manager Secret
	// when certManager is enabled) using its ca.crt, or tls.crt when there is no ca.crt.
	// Skip verification for the self-signed certificate generated inside the pod when
	// neither is configured, since the operator has no copy of it.
	// true: always verify; reconciliation fails if the operator has no CA to verify against.
	// false: never verify.
	// +optional
	VerifyConnection *bool `json:"verifyConnection,omitempty"`
}

// CertIssuerRef references a cert-manager Issuer or ClusterIssuer.
type CertIssuerRef struct {
	// name is the name of the issuer.
	// +required
	Name string `json:"name"`
	// kind is the issuer kind — Issuer or ClusterIssuer.
	// +optional
	Kind string `json:"kind,omitempty"`
}

// IngressSpec configures an Ingress resource for the HTTP listener.
type IngressSpec struct {
	Enabled     bool              `json:"enabled,omitempty"`
	ClassName   string            `json:"className,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Hosts       []IngressHost     `json:"hosts,omitempty"`
	TLS         []IngressTLS      `json:"tls,omitempty"`
}

// IngressHost defines a host entry for an Ingress resource.
type IngressHost struct {
	Host  string        `json:"host"`
	Paths []IngressPath `json:"paths,omitempty"`
}

// IngressPath defines a path entry for an Ingress host.
type IngressPath struct {
	Path     string `json:"path"`
	PathType string `json:"pathType,omitempty"`
}

// IngressTLS defines a TLS entry for an Ingress resource.
type IngressTLS struct {
	SecretName string   `json:"secretName,omitempty"`
	Hosts      []string `json:"hosts,omitempty"`
}

// WarpgateInstanceStatus defines the observed state of WarpgateInstance.
type WarpgateInstanceStatus struct {
	// readyReplicas is the number of ready pods.
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`
	// version is the currently deployed version.
	Version string `json:"version,omitempty"`
	// connectionRef is the name of the auto-created WarpgateConnection CR.
	ConnectionRef string `json:"connectionRef,omitempty"`
	// endpoint is the internal service URL for the Warpgate API.
	Endpoint string `json:"endpoint,omitempty"`
	// recordingsCredentialsVersion identifies the revision of the S3 credentials Secret
	// last applied to Warpgate. Warpgate never returns the stored secret key, so this is
	// how the operator notices a rotation.
	// +optional
	RecordingsCredentialsVersion string `json:"recordingsCredentialsVersion,omitempty"`
	// conditions represent the current state of the WarpgateInstance resource.
	// "Ready" covers the deployment, "RecordingsConfigured" the recordings settings
	// (only present when spec.recordings is set).
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.readyReplicas
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.spec.version`
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Endpoint",type=string,JSONPath=`.status.endpoint`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// WarpgateInstance is the Schema for the warpgateinstances API
type WarpgateInstance struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of WarpgateInstance
	// +required
	Spec WarpgateInstanceSpec `json:"spec"`

	// status defines the observed state of WarpgateInstance
	// +optional
	Status WarpgateInstanceStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// WarpgateInstanceList contains a list of WarpgateInstance
type WarpgateInstanceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []WarpgateInstance `json:"items"`
}

func init() {
	SchemeBuilder.Register(&WarpgateInstance{}, &WarpgateInstanceList{})
}
