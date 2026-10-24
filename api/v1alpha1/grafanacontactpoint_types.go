package v1alpha1

import (
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SecretKeyRef references a key within a Secret
type SecretKeyRef struct {
	// Name of the Secret
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Key within the Secret
	// +kubebuilder:validation:MinLength=1
	Key string `json:"key"`
}

// ContactPointSettingFromSecret injects a single settings field from a Secret,
// so sensitive values (webhook URLs, API tokens) never appear in the spec.
type ContactPointSettingFromSecret struct {
	// TargetField is the top-level settings field to set (e.g. "url").
	// It overrides the same field in .spec.settings if both are present.
	// +kubebuilder:validation:MinLength=1
	TargetField string `json:"targetField"`
	// SecretKeyRef references the Secret key holding the value. The Secret
	// must be in the same namespace as this CR.
	SecretKeyRef SecretKeyRef `json:"secretKeyRef"`
}

// GrafanaContactPointSpec defines the desired state of a Grafana Contact Point
type GrafanaContactPointSpec struct {
	// DeletionPolicy controls deletion after management ends. Retain must be acknowledged before removing the CR.
	// +kubebuilder:validation:Enum=Delete;Retain
	// +kubebuilder:default=Delete
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// Name is the contact point name
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Type is the contact point type (e.g., slack, email, pagerduty, webhook)
	// +kubebuilder:validation:MinLength=1
	Type string `json:"type"`
	// Settings contains the non-sensitive contact point type-specific settings
	// +kubebuilder:pruning:PreserveUnknownFields
	Settings *apiextensionsv1.JSON `json:"settings,omitempty"`
	// SettingsFrom injects sensitive settings fields from Secret keys. Entries
	// are merged over Settings, so a field defined in both places takes its
	// value from the Secret.
	SettingsFrom []ContactPointSettingFromSecret `json:"settingsFrom,omitempty"`
	// DisableResolveMessage disables the resolve message
	DisableResolveMessage bool `json:"disableResolveMessage,omitempty"`
	// OrganizationRef is the name of the GrafanaOrganization CR this contact point belongs to
	// +kubebuilder:validation:MinLength=1
	OrganizationRef string `json:"organizationRef"`
}

// GrafanaContactPointStatus defines the observed state of a Grafana Contact Point
type GrafanaContactPointStatus struct {
	// GrafanaUID is the UID of the contact point in Grafana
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

// GrafanaContactPoint is the Schema for the grafanacontactpoints API
type GrafanaContactPoint struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrafanaContactPointSpec   `json:"spec,omitempty"`
	Status GrafanaContactPointStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrafanaContactPointList contains a list of GrafanaContactPoint
type GrafanaContactPointList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GrafanaContactPoint `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GrafanaContactPoint{}, &GrafanaContactPointList{})
}
