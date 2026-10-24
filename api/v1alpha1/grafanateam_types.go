package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TeamMember defines a member of a Grafana team
type TeamMember struct {
	// Email is the email of the user to add to the team
	Email string `json:"email"`
}

// GrafanaTeamSpec defines the desired state of a Grafana Team
type GrafanaTeamSpec struct {
	// DeletionPolicy controls deletion after management ends. Retain must be acknowledged before removing the CR.
	// +kubebuilder:validation:Enum=Delete;Retain
	// +kubebuilder:default=Delete
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// Name is the display name of the team
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Email is the team's email address
	Email string `json:"email,omitempty"`
	// OrganizationRef is the name of the GrafanaOrganization CR this team belongs to
	// +kubebuilder:validation:MinLength=1
	OrganizationRef string `json:"organizationRef"`
	// Members is the list of users to add to this team
	Members []TeamMember `json:"members,omitempty"`
}

// GrafanaTeamStatus defines the observed state of a Grafana Team
type GrafanaTeamStatus struct {
	// GrafanaID is the ID of the team in Grafana
	GrafanaID int64 `json:"grafanaID,omitempty"`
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

// GrafanaTeam is the Schema for the grafanateams API
type GrafanaTeam struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrafanaTeamSpec   `json:"spec,omitempty"`
	Status GrafanaTeamStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrafanaTeamList contains a list of GrafanaTeam
type GrafanaTeamList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GrafanaTeam `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GrafanaTeam{}, &GrafanaTeamList{})
}
