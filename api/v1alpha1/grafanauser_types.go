package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// UserOrgMembership defines a user's membership and role within an organization.
type UserOrgMembership struct {
	// OrganizationRef is the name of the GrafanaOrganization CR the user belongs to.
	// +kubebuilder:validation:MinLength=1
	OrganizationRef string `json:"organizationRef"`
	// Role is the user's role within the organization.
	// +kubebuilder:validation:Enum=Admin;Editor;Viewer
	// +kubebuilder:default=Viewer
	Role string `json:"role,omitempty"`
}

// GrafanaUserSpec defines the desired state of a Grafana User. A GrafanaUser
// represents a single global Grafana identity that may belong to multiple
// organizations, each with its own role.
type GrafanaUserSpec struct {
	// DeletionPolicy controls deletion after management ends. Retain must be acknowledged before removing the CR.
	// +kubebuilder:validation:Enum=Delete;Retain
	// +kubebuilder:default=Delete
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// Email is the user's email address (used as the unique identifier)
	// +kubebuilder:validation:MinLength=1
	Email string `json:"email"`
	// Name is the user's display name
	Name string `json:"name,omitempty"`
	// Login is the user's login name (defaults to email if not set)
	Login string `json:"login,omitempty"`
	// Password is the user's password, applied only when the operator first
	// creates the user. If empty, the operator generates a random password that is
	// never logged, stored, or exposed — ideal for users who authenticate via SSO
	// and never need to know a local password.
	Password string `json:"password,omitempty"`
	// IsGrafanaAdmin grants the user Grafana server administrator privileges.
	IsGrafanaAdmin bool `json:"isGrafanaAdmin,omitempty"`
	// Orgs is the set of organizations the user belongs to, with a role in each.
	Orgs []UserOrgMembership `json:"orgs,omitempty"`
}

// GrafanaUserStatus defines the observed state of a Grafana User
type GrafanaUserStatus struct {
	// ManagedOrgIDs pins membership cleanup to the original Grafana organization.
	ManagedOrgIDs map[string]int64 `json:"managedOrgIDs,omitempty"`
	// GrafanaID is the ID of the user in Grafana
	GrafanaID int64 `json:"grafanaID,omitempty"`
	// CreatedByOperator reports positively checkpointed operator creation.
	// Exact membership enforcement, including an empty list, requires durable creation
	// provenance in management metadata; this status field alone grants no authority.
	// DeletionPolicy governs deletion for both created and adopted resources.
	CreatedByOperator bool `json:"createdByOperator,omitempty"`
	// ManagedOrgRefs records declared organization memberships for retryable revocation.
	// Adopted users preserve unrelated memberships. Positively created users with
	// an explicit org list also remove undeclared memberships after desired grants succeed.
	ManagedOrgRefs []string `json:"managedOrgRefs,omitempty"`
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
// +kubebuilder:printcolumn:name="Email",type=string,JSONPath=`.spec.email`
// +kubebuilder:printcolumn:name="Admin",type=boolean,JSONPath=`.spec.isGrafanaAdmin`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// GrafanaUser is the Schema for the grafanausers API
type GrafanaUser struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrafanaUserSpec   `json:"spec,omitempty"`
	Status GrafanaUserStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrafanaUserList contains a list of GrafanaUser
type GrafanaUserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GrafanaUser `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GrafanaUser{}, &GrafanaUserList{})
}
