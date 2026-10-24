package controller

import (
	"testing"

	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

func TestApplyDatasourceOwnership(t *testing.T) {
	// nil map is created and stamped
	jd := ApplyDatasourceOwnership(nil, "my-ds", "monitoring")
	if jd[OwnershipLabel] != OwnershipValue {
		t.Errorf("expected managed-by marker, got %v", jd[OwnershipLabel])
	}
	if jd[OwnershipCRNameKey] != "my-ds" || jd[OwnershipCRNamespaceKey] != "monitoring" {
		t.Errorf("unexpected ownership markers: %+v", jd)
	}

	// existing keys are preserved
	jd = ApplyDatasourceOwnership(map[string]interface{}{"httpMethod": "POST"}, "my-ds", "monitoring")
	if jd["httpMethod"] != "POST" {
		t.Errorf("expected existing jsonData to be preserved, got %+v", jd)
	}
}

func TestIsDatasourceOwned(t *testing.T) {
	owned := &grafana.Datasource{JSONData: map[string]interface{}{
		OwnershipLabel:          OwnershipValue,
		OwnershipCRNameKey:      "my-ds",
		OwnershipCRNamespaceKey: "monitoring",
	}}
	if !IsDatasourceOwned(owned, "my-ds", "monitoring") {
		t.Error("expected datasource to be recognised as owned")
	}

	// different CR name -> not owned by this CR
	if IsDatasourceOwned(owned, "other-ds", "monitoring") {
		t.Error("did not expect ownership for a different CR name")
	}

	// no markers (user-created) -> not owned
	user := &grafana.Datasource{JSONData: map[string]interface{}{"httpMethod": "POST"}}
	if IsDatasourceOwned(user, "my-ds", "monitoring") {
		t.Error("did not expect ownership for an unmarked datasource")
	}

	// nil datasource / nil jsonData -> not owned
	if IsDatasourceOwned(nil, "my-ds", "monitoring") {
		t.Error("did not expect ownership for nil datasource")
	}
	if IsDatasourceOwned(&grafana.Datasource{}, "my-ds", "monitoring") {
		t.Error("did not expect ownership for datasource with nil jsonData")
	}
}

func TestGenerateRandomPassword(t *testing.T) {
	a, err := GenerateRandomPassword()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b, err := GenerateRandomPassword()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a == "" {
		t.Error("expected a non-empty password")
	}
	if a == b {
		t.Error("expected two generated passwords to differ")
	}
	if len(a) < 16 {
		t.Errorf("expected a reasonably long password, got %d chars", len(a))
	}
}

func TestOwnedResourceUID(t *testing.T) {
	uid := OwnedResourceUID("monitoring", "slack-alerts")

	// Deterministic: same inputs -> same UID.
	if uid != OwnedResourceUID("monitoring", "slack-alerts") {
		t.Error("expected OwnedResourceUID to be deterministic")
	}

	// Carries the owned prefix and is recognised as owned.
	if !IsOwnedUID(uid) {
		t.Errorf("expected %q to be recognised as operator-owned", uid)
	}

	// Within Grafana's 40-char UID limit.
	if len(uid) > 40 {
		t.Errorf("UID %q exceeds Grafana's 40-char limit", uid)
	}

	// Distinct CRs (including namespace) produce distinct UIDs.
	if uid == OwnedResourceUID("monitoring", "other") {
		t.Error("expected different CR names to produce different UIDs")
	}
	if uid == OwnedResourceUID("other-ns", "slack-alerts") {
		t.Error("expected different namespaces to produce different UIDs")
	}

	// A user-assigned (Grafana-generated) UID is not recognised as owned.
	if IsOwnedUID("abc123def456") {
		t.Error("did not expect an unprefixed UID to be recognised as owned")
	}
}

func TestApplyDashboardOwnership(t *testing.T) {
	model := map[string]interface{}{}
	ApplyDashboardOwnership(model, "api-dash", "monitoring")
	tags, ok := model["tags"].([]interface{})
	if !ok || len(tags) != 1 || tags[0] != OwnershipLabel+":"+OwnershipValue {
		t.Errorf("expected ownership tag to be added, got %+v", model["tags"])
	}

	// idempotent: re-applying does not duplicate the tag
	ApplyDashboardOwnership(model, "api-dash", "monitoring")
	tags = model["tags"].([]interface{})
	if len(tags) != 1 {
		t.Errorf("expected ownership tag not to be duplicated, got %+v", tags)
	}

	// existing tags preserved
	model = map[string]interface{}{"tags": []interface{}{"team-a"}}
	ApplyDashboardOwnership(model, "api-dash", "monitoring")
	tags = model["tags"].([]interface{})
	if len(tags) != 2 || tags[0] != "team-a" {
		t.Errorf("expected existing tags preserved, got %+v", tags)
	}
}
