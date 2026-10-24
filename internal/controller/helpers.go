package controller

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

// GenerateRandomPassword returns a cryptographically random, URL-safe password.
// It is used when a GrafanaUser specifies no password: the value is applied once
// at user creation and never logged, stored, or surfaced, so SSO-only users get
// an unguessable local password that nobody needs to know.
func GenerateRandomPassword() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate random password: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

const (
	// FinalizerName is the finalizer used by all grafana-provisioner CRDs
	FinalizerName = "grafana.provisioner.io/finalizer"

	// OwnershipLabel is the marker key used to mark Grafana resources as managed
	OwnershipLabel = "managed-by"
	// OwnershipValue is the marker value used to mark Grafana resources as managed
	OwnershipValue = "grafana-provisioner"
	// OwnershipCRNameKey records the originating Kubernetes CR name
	OwnershipCRNameKey = "cr-name"
	// OwnershipCRNamespaceKey records the originating Kubernetes CR namespace
	OwnershipCRNamespaceKey = "cr-namespace"

	// PhasePending indicates the resource has not yet been synced
	PhasePending = "Pending"
	// PhaseSynced indicates the resource is in sync with Grafana
	PhaseSynced = "Synced"
	// PhaseFailed indicates the resource failed to sync
	PhaseFailed = "Failed"
)

// ApplyDatasourceOwnership injects the operator's ownership markers into a
// datasource jsonData map (creating it if nil) and returns the map. Datasources
// are one of the few Grafana resource types that expose a free-form metadata
// slot (jsonData), so we can durably mark and later verify ownership.
func ApplyDatasourceOwnership(jsonData map[string]interface{}, crName, crNamespace string) map[string]interface{} {
	if jsonData == nil {
		jsonData = map[string]interface{}{}
	}
	jsonData[OwnershipLabel] = OwnershipValue
	jsonData[OwnershipCRNameKey] = crName
	jsonData[OwnershipCRNamespaceKey] = crNamespace
	return jsonData
}

// IsDatasourceOwned inspects descriptive legacy markers. Durable management
// claims, rather than these markers, authorize adoption and deletion.
func IsDatasourceOwned(ds *grafana.Datasource, crName, crNamespace string) bool {
	if ds == nil || ds.JSONData == nil {
		return false
	}
	if v, ok := ds.JSONData[OwnershipLabel].(string); !ok || v != OwnershipValue {
		return false
	}
	if v, ok := ds.JSONData[OwnershipCRNameKey].(string); !ok || v != crName {
		return false
	}
	if v, ok := ds.JSONData[OwnershipCRNamespaceKey].(string); !ok || v != crNamespace {
		return false
	}
	return true
}

// ownedUIDPrefix prefixes Grafana UIDs that this operator assigns to resources
// which have no free-form metadata slot for ownership markers.
const ownedUIDPrefix = "gp-"

// OwnedResourceUID derives a deterministic UID for newly created resources.
// Existing resources may be adopted under their original UID after claiming.
// Grafana UIDs must be <=40 chars and URL-safe; this returns 19 chars.
func OwnedResourceUID(crNamespace, crName string) string {
	sum := sha256.Sum256([]byte(crNamespace + "/" + crName))
	return ownedUIDPrefix + hex.EncodeToString(sum[:])[:16]
}

// IsOwnedUID reports whether a Grafana UID was assigned by this operator via
// OwnedResourceUID.
func IsOwnedUID(uid string) bool {
	return strings.HasPrefix(uid, ownedUIDPrefix)
}

// ApplyDashboardOwnership adds the operator's ownership tag to a dashboard JSON
// model's "tags" array (creating it if necessary), so managed dashboards are
// distinguishable in Grafana. Existing tags are preserved and the tag is not
// duplicated.
func ApplyDashboardOwnership(model map[string]interface{}, crName, crNamespace string) {
	if model == nil {
		return
	}
	tag := OwnershipLabel + ":" + OwnershipValue
	var tags []interface{}
	if existing, ok := model["tags"].([]interface{}); ok {
		for _, t := range existing {
			if s, ok := t.(string); ok && s == tag {
				return // already tagged
			}
		}
		tags = existing
	}
	model["tags"] = append(tags, tag)
}

// ComputeHash computes a SHA256 hash of the given spec for drift detection
func ComputeHash(spec interface{}) (string, error) {
	data, err := json.Marshal(spec)
	if err != nil {
		return "", fmt.Errorf("failed to marshal spec for hashing: %w", err)
	}
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash[:8]), nil
}

// ContainsFinalizer checks whether a list of finalizers contains the given finalizer
func ContainsFinalizer(finalizers []string, finalizer string) bool {
	for _, f := range finalizers {
		if f == finalizer {
			return true
		}
	}
	return false
}

// AddFinalizer adds a finalizer to the list if not already present
func AddFinalizer(finalizers []string, finalizer string) []string {
	if ContainsFinalizer(finalizers, finalizer) {
		return finalizers
	}
	return append(finalizers, finalizer)
}

// RemoveFinalizer removes a finalizer from the list
func RemoveFinalizer(finalizers []string, finalizer string) []string {
	var result []string
	for _, f := range finalizers {
		if f != finalizer {
			result = append(result, f)
		}
	}
	return result
}

// SetCondition sets or updates a condition on the given conditions slice
func SetCondition(conditions *[]metav1.Condition, conditionType string, status metav1.ConditionStatus, reason, message string) {
	now := metav1.Now()
	for i, c := range *conditions {
		if c.Type == conditionType {
			if c.Status != status {
				(*conditions)[i].LastTransitionTime = now
			}
			(*conditions)[i].Status = status
			(*conditions)[i].Reason = reason
			(*conditions)[i].Message = message
			return
		}
	}
	*conditions = append(*conditions, metav1.Condition{
		Type:               conditionType,
		Status:             status,
		Reason:             reason,
		Message:            message,
		LastTransitionTime: now,
	})
}

func unionRefs(a, b []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range append(append([]string{}, a...), b...) {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
