package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GrafanaOrganizationSpec defines the desired state of a Grafana Organization
type GrafanaOrganizationSpec struct {
	// DeletionPolicy controls deletion after management ends. Retain must be acknowledged before removing the CR.
	// +kubebuilder:validation:Enum=Delete;Retain
	// +kubebuilder:default=Delete
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// AllowCascadeDelete explicitly approves deletion of remaining descendants.
	AllowCascadeDelete bool `json:"allowCascadeDelete,omitempty"`
	// Name is the display name of the organization in Grafana
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// GrafanaOrganizationStatus defines the observed state of a Grafana Organization
type GrafanaOrganizationStatus struct {
	// GrafanaID is the ID of the organization in Grafana
	GrafanaID int64 `json:"grafanaID,omitempty"`
	// CreatedByOperator records whether the operator created the organization (as
	// opposed to adopting a pre-existing one). It is informational; deletionPolicy
	// governs deletion for both created and adopted resources.
	CreatedByOperator bool `json:"createdByOperator,omitempty"`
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
// +kubebuilder:printcolumn:name="Grafana ID",type=integer,JSONPath=`.status.grafanaID`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// GrafanaOrganization is the Schema for the grafanaorganizations API
type GrafanaOrganization struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrafanaOrganizationSpec   `json:"spec,omitempty"`
	Status GrafanaOrganizationStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrafanaOrganizationList contains a list of GrafanaOrganization
type GrafanaOrganizationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GrafanaOrganization `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GrafanaOrganization{}, &GrafanaOrganizationList{})
}
