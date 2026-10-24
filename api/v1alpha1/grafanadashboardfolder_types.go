package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// FolderPermission defines a single access-control entry on a folder. Exactly one
// of TeamRef, UserEmail, or Role must be set to identify the grantee.
type FolderPermission struct {
	// TeamRef is the name of the GrafanaTeam CR (in this folder's namespace) whose
	// members are granted access.
	TeamRef string `json:"teamRef,omitempty"`
	// UserEmail grants access to a single user identified by email.
	UserEmail string `json:"userEmail,omitempty"`
	// Role grants access to every user holding a built-in organization role.
	// +kubebuilder:validation:Enum=Viewer;Editor
	Role string `json:"role,omitempty"`
	// Level is the access level to grant.
	// +kubebuilder:validation:Enum=View;Edit;Admin
	Level string `json:"level"`
}

// GrafanaDashboardFolderSpec defines the desired state of a Grafana Dashboard Folder
type GrafanaDashboardFolderSpec struct {
	// DeletionPolicy controls deletion after management ends. Retain must be acknowledged before removing the CR.
	// +kubebuilder:validation:Enum=Delete;Retain
	// +kubebuilder:default=Delete
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// AllowCascadeDelete explicitly approves deletion of remaining descendants.
	AllowCascadeDelete bool `json:"allowCascadeDelete,omitempty"`
	// ParentPath selects an existing folder beneath these ancestor titles, from root to parent.
	// Omit/null searches the organization; an explicit empty array selects root. Nonempty paths are existing-only.
	// +optional
	// +nullable
	// +kubebuilder:validation:MaxItems=64
	// +kubebuilder:validation:items:MinLength=1
	ParentPath []string `json:"parentPath"`
	// UID is an optional advanced selector for an existing folder. It must match Title.
	// A missing explicit UID is never created automatically; changing it requires detachment.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=40
	// +kubebuilder:validation:Pattern=`^[a-zA-Z0-9_-]+$`
	UID string `json:"uid,omitempty"`
	// Title is the display title of the folder in Grafana
	// +kubebuilder:validation:MinLength=1
	Title string `json:"title"`
	// OrganizationRef is the name of the GrafanaOrganization CR this folder belongs to
	// +kubebuilder:validation:MinLength=1
	OrganizationRef string `json:"organizationRef"`
	// Permissions replaces the folder's default (inherited) role permissions with an
	// explicit access-control list. Dashboards inside the folder inherit these
	// permissions, so listing only a team restricts the folder and its dashboards to
	// that team (plus organization admins).
	//
	// Omitting the field entirely leaves the folder's permissions untouched, so a
	// new folder keeps Grafana's default org-role permissions. Setting it to an
	// explicitly empty list ([]) clears every entry, leaving the folder accessible
	// to organization admins only.
	// +optional
	// +nullable
	Permissions []FolderPermission `json:"permissions"`

	// Note: Permissions deliberately carries no "omitempty" in its JSON tag. An
	// unset field and an empty list mean different things above, and both the spec
	// hash and the reconciler depend on telling a nil slice from a zero-length one.
}

// GrafanaDashboardFolderStatus defines the observed state of a Grafana Dashboard Folder
type GrafanaDashboardFolderStatus struct {
	// GrafanaID is the numeric ID of the folder in Grafana
	GrafanaID int64 `json:"grafanaID,omitempty"`
	// GrafanaUID is the UID of the folder in Grafana
	GrafanaUID string `json:"grafanaUID,omitempty"`
	// LastSyncedHash is the hash of the spec that was last synced
	LastSyncedHash string `json:"lastSyncedHash,omitempty"`
	// PermissionsManaged records whether the operator last wrote an explicit
	// permission list for this folder. It lets the reconciler restore Grafana's
	// default folder permissions when the spec's permissions are removed, while
	// never touching the permissions of a folder it has not managed.
	PermissionsManaged bool `json:"permissionsManaged,omitempty"`
	// Phase indicates the current phase of the resource
	// +kubebuilder:validation:Enum=Pending;Synced;Failed
	Phase string `json:"phase,omitempty"`
	// Conditions represent the latest available observations
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Title",type=string,JSONPath=`.spec.title`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// GrafanaDashboardFolder is the Schema for the grafanadashboardfolders API
type GrafanaDashboardFolder struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrafanaDashboardFolderSpec   `json:"spec,omitempty"`
	Status GrafanaDashboardFolderStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrafanaDashboardFolderList contains a list of GrafanaDashboardFolder
type GrafanaDashboardFolderList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GrafanaDashboardFolder `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GrafanaDashboardFolder{}, &GrafanaDashboardFolderList{})
}
