package controller

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestComputeHash(t *testing.T) {
	spec1 := map[string]string{"name": "test"}
	spec2 := map[string]string{"name": "test"}
	spec3 := map[string]string{"name": "different"}

	hash1, err := ComputeHash(spec1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	hash2, err := ComputeHash(spec2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	hash3, err := ComputeHash(spec3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("expected same hash for same input, got %s and %s", hash1, hash2)
	}
	if hash1 == hash3 {
		t.Errorf("expected different hash for different input, got same: %s", hash1)
	}
	if len(hash1) != 16 {
		t.Errorf("expected 16 char hex hash, got %d chars: %s", len(hash1), hash1)
	}
}

func TestContainsFinalizer(t *testing.T) {
	finalizers := []string{"a", "b", "c"}
	if !ContainsFinalizer(finalizers, "b") {
		t.Error("expected to find 'b'")
	}
	if ContainsFinalizer(finalizers, "d") {
		t.Error("did not expect to find 'd'")
	}
	if ContainsFinalizer(nil, "a") {
		t.Error("did not expect to find in nil slice")
	}
}

func TestAddFinalizer(t *testing.T) {
	finalizers := []string{"a"}
	result := AddFinalizer(finalizers, "b")
	if len(result) != 2 {
		t.Errorf("expected 2 finalizers, got %d", len(result))
	}

	// Should not duplicate
	result = AddFinalizer(result, "b")
	if len(result) != 2 {
		t.Errorf("expected 2 finalizers (no duplicate), got %d", len(result))
	}
}

func TestRemoveFinalizer(t *testing.T) {
	finalizers := []string{"a", "b", "c"}
	result := RemoveFinalizer(finalizers, "b")
	if len(result) != 2 {
		t.Errorf("expected 2 finalizers, got %d", len(result))
	}
	if ContainsFinalizer(result, "b") {
		t.Error("expected 'b' to be removed")
	}

	// Remove non-existent
	result = RemoveFinalizer(result, "d")
	if len(result) != 2 {
		t.Errorf("expected 2 finalizers, got %d", len(result))
	}
}

func TestSetCondition(t *testing.T) {
	var conditions []metav1.Condition

	// Add new condition
	SetCondition(&conditions, "Ready", metav1.ConditionTrue, "Synced", "All good")
	if len(conditions) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(conditions))
	}
	if conditions[0].Type != "Ready" || conditions[0].Status != metav1.ConditionTrue {
		t.Errorf("unexpected condition: %+v", conditions[0])
	}

	// Update existing condition
	SetCondition(&conditions, "Ready", metav1.ConditionFalse, "Failed", "Something broke")
	if len(conditions) != 1 {
		t.Fatalf("expected 1 condition after update, got %d", len(conditions))
	}
	if conditions[0].Status != metav1.ConditionFalse || conditions[0].Reason != "Failed" {
		t.Errorf("unexpected condition after update: %+v", conditions[0])
	}

	// Add different condition
	SetCondition(&conditions, "Progressing", metav1.ConditionTrue, "Reconciling", "Working")
	if len(conditions) != 2 {
		t.Fatalf("expected 2 conditions, got %d", len(conditions))
	}
}
