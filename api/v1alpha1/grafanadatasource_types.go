package v1alpha1

import (
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DatasourceBasicAuthUserSource references a basic auth username.
type DatasourceBasicAuthUserSource struct {
	// SecretKeyRef points to a key in a Secret in the datasource namespace.
	SecretKeyRef SecretKeyRef `json:"secretKeyRef"`
}

// DatasourceSecureFieldSource supplies one top-level secureJsonData field.
type DatasourceSecureFieldSource struct {
	// TargetField is the Grafana field name (for example, basicAuthPassword).
	// +kubebuilder:validation:MinLength=1
	TargetField string `json:"targetField"`
	// SecretKeyRef points to a key in a Secret in the datasource namespace.
	SecretKeyRef SecretKeyRef `json:"secretKeyRef"`
}

// GrafanaDatasourceSpec defines the desired state of a Grafana Datasource
type GrafanaDatasourceSpec struct {
	// DeletionPolicy controls deletion after management ends. Retain must be acknowledged before removing the CR.
	// +kubebuilder:validation:Enum=Delete;Retain
	// +kubebuilder:default=Delete
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// Name is the display name of the datasource
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Type is the datasource type (e.g., prometheus, loki, elasticsearch)
	// +kubebuilder:validation:MinLength=1
	Type string `json:"type"`
	// URL is the datasource connection URL
	URL string `json:"url,omitempty"`
	// Access is the access mode (proxy or direct)
	// +kubebuilder:validation:Enum=proxy;direct
	// +kubebuilder:default=proxy
	Access string `json:"access,omitempty"`
	// IsDefault marks this datasource as the default
	IsDefault bool `json:"isDefault,omitempty"`
	// BasicAuth enables basic auth for this datasource
	BasicAuth bool `json:"basicAuth,omitempty"`
	// BasicAuthUser is the basic auth username
	BasicAuthUser string `json:"basicAuthUser,omitempty"`
	// BasicAuthUserFrom overrides BasicAuthUser with a same-namespace Secret value.
	BasicAuthUserFrom *DatasourceBasicAuthUserSource `json:"basicAuthUserFrom,omitempty"`
	// Database is the database name (used by some datasource types)
	Database string `json:"database,omitempty"`
	// JSONData contains the datasource-specific configuration
	// +kubebuilder:pruning:PreserveUnknownFields
	JSONData *apiextensionsv1.JSON `json:"jsonData,omitempty"`
	// SecureJSONData contains sensitive datasource configuration
	// +kubebuilder:pruning:PreserveUnknownFields
	SecureJSONData *apiextensionsv1.JSON `json:"secureJsonData,omitempty"`
	// SecureJSONDataFrom overrides matching inline SecureJSONData keys.
	// +listType=map
	// +listMapKey=targetField
	SecureJSONDataFrom []DatasourceSecureFieldSource `json:"secureJsonDataFrom,omitempty"`
	// OrganizationRef is the name of the GrafanaOrganization CR this datasource belongs to
	// +kubebuilder:validation:MinLength=1
	OrganizationRef string `json:"organizationRef"`
}

// GrafanaDatasourceStatus defines the observed state of a Grafana Datasource
type GrafanaDatasourceStatus struct {
	// GrafanaID is the ID of the datasource in Grafana
	GrafanaID int64 `json:"grafanaID,omitempty"`
	// GrafanaUID is the UID of the datasource in Grafana
	GrafanaUID string `json:"grafanaUID,omitempty"`
	// LastSyncedHash is the hash of the spec that was last synced
	LastSyncedHash string `json:"lastSyncedHash,omitempty"`
	// Phase indicates the current phase of the resource
	// +kubebuilder:validation:Enum=Pending;Synced;Failed
	Phase string `json:"phase,omitempty"`
	// Conditions represent the latest available observations
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=`.spec.type`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// GrafanaDatasource is the Schema for the grafanadatasources API
type GrafanaDatasource struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrafanaDatasourceSpec   `json:"spec,omitempty"`
	Status GrafanaDatasourceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrafanaDatasourceList contains a list of GrafanaDatasource
type GrafanaDatasourceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GrafanaDatasource `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GrafanaDatasource{}, &GrafanaDatasourceList{})
}
