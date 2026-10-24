package v1alpha1

import (
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ConfigMapKeyRef references a key within a ConfigMap
type ConfigMapKeyRef struct {
	// Name of the ConfigMap
	Name string `json:"name"`
	// Key within the ConfigMap
	Key string `json:"key"`
}

// GrafanaDashboardSpec defines the desired state of a Grafana Dashboard
type GrafanaDashboardSpec struct {
	// DeletionPolicy controls deletion after management ends. Retain must be acknowledged before removing the CR.
	// +kubebuilder:validation:Enum=Delete;Retain
	// +kubebuilder:default=Delete
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// Title is the dashboard title (used if not set in jsonModel)
	// +kubebuilder:validation:MinLength=1
	Title string `json:"title"`
	// FolderRef is the name of the GrafanaDashboardFolder CR to place this dashboard in
	FolderRef string `json:"folderRef,omitempty"`
	// OrganizationRef is the name of the GrafanaOrganization CR this dashboard belongs to
	// +kubebuilder:validation:MinLength=1
	OrganizationRef string `json:"organizationRef"`
	// JSONModel is the raw Grafana dashboard JSON model
	// +kubebuilder:pruning:PreserveUnknownFields
	JSONModel *apiextensionsv1.JSON `json:"jsonModel,omitempty"`
	// JSONUrl is a URL to fetch the dashboard JSON from
	JSONUrl string `json:"jsonUrl,omitempty"`
	// ConfigMapRef is a reference to a ConfigMap containing the dashboard JSON
	ConfigMapRef *ConfigMapKeyRef `json:"configMapRef,omitempty"`
}

// GrafanaDashboardStatus defines the observed state of a Grafana Dashboard
type GrafanaDashboardStatus struct {
	// GrafanaID is the numeric ID of the dashboard in Grafana
	GrafanaID int64 `json:"grafanaID,omitempty"`
	// GrafanaUID is the UID of the dashboard in Grafana
	GrafanaUID string `json:"grafanaUID,omitempty"`
	// GrafanaURL is the URL to access this dashboard in Grafana
	GrafanaURL string `json:"grafanaURL,omitempty"`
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
// +kubebuilder:printcolumn:name="Title",type=string,JSONPath=`.spec.title`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// GrafanaDashboard is the Schema for the grafanadashboards API
type GrafanaDashboard struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrafanaDashboardSpec   `json:"spec,omitempty"`
	Status GrafanaDashboardStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrafanaDashboardList contains a list of GrafanaDashboard
type GrafanaDashboardList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GrafanaDashboard `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GrafanaDashboard{}, &GrafanaDashboardList{})
}
