package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// NotificationPolicyMatcher defines a label matcher for routing
type NotificationPolicyMatcher struct {
	// Label is the label name to match
	Label string `json:"label"`
	// Match is the match operator (=, !=, =~, !~)
	// +kubebuilder:validation:Enum="=";"!=";"=~";"!~"
	Match string `json:"match"`
	// Value is the value to match against
	Value string `json:"value"`
}

// NotificationPolicyRoute defines a nested routing rule
type NotificationPolicyRoute struct {
	// Receiver is the contact point name to route to
	Receiver string `json:"receiver,omitempty"`
	// Matchers define which alerts match this route
	Matchers []NotificationPolicyMatcher `json:"matchers,omitempty"`
	// Continue whether to continue matching subsequent routes
	Continue bool `json:"continue,omitempty"`
	// GroupBy is the list of labels to group alerts by
	GroupBy []string `json:"groupBy,omitempty"`
	// GroupWait is the time to wait before sending a group of alerts
	GroupWait string `json:"groupWait,omitempty"`
	// GroupInterval is the time to wait before sending updated alerts
	GroupInterval string `json:"groupInterval,omitempty"`
	// RepeatInterval is the time to wait before re-sending an alert
	RepeatInterval string `json:"repeatInterval,omitempty"`
}

// GrafanaNotificationPolicySpec defines the desired state of a Grafana Notification Policy
type GrafanaNotificationPolicySpec struct {
	// DeletionPolicy controls deletion after management ends. Retain must be acknowledged before removing the CR.
	// +kubebuilder:validation:Enum=Delete;Retain
	// +kubebuilder:default=Delete
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// Receiver is the default contact point name
	// +kubebuilder:validation:MinLength=1
	Receiver string `json:"receiver"`
	// GroupBy is the list of labels to group alerts by
	GroupBy []string `json:"groupBy,omitempty"`
	// GroupWait is the time to wait before sending a group of alerts
	GroupWait string `json:"groupWait,omitempty"`
	// GroupInterval is the time to wait before sending updated alerts
	GroupInterval string `json:"groupInterval,omitempty"`
	// RepeatInterval is the time to wait before re-sending an alert
	RepeatInterval string `json:"repeatInterval,omitempty"`
	// Routes are the child routing rules
	Routes []NotificationPolicyRoute `json:"routes,omitempty"`
	// Matchers define which alerts match this policy
	Matchers []NotificationPolicyMatcher `json:"matchers,omitempty"`
	// OrganizationRef is the name of the GrafanaOrganization CR this policy belongs to
	// +kubebuilder:validation:MinLength=1
	OrganizationRef string `json:"organizationRef"`
}

// GrafanaNotificationPolicyStatus defines the observed state of a Grafana Notification Policy
type GrafanaNotificationPolicyStatus struct {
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
// +kubebuilder:printcolumn:name="Receiver",type=string,JSONPath=`.spec.receiver`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// GrafanaNotificationPolicy is the Schema for the grafananotificationpolicies API
type GrafanaNotificationPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrafanaNotificationPolicySpec   `json:"spec,omitempty"`
	Status GrafanaNotificationPolicyStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrafanaNotificationPolicyList contains a list of GrafanaNotificationPolicy
type GrafanaNotificationPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GrafanaNotificationPolicy `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GrafanaNotificationPolicy{}, &GrafanaNotificationPolicyList{})
}
