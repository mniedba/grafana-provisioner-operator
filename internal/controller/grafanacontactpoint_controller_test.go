package controller

import (
	"context"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
)

func newContactPointTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add client-go scheme: %v", err)
	}
	if err := grafanav1alpha1.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add grafana scheme: %v", err)
	}
	return scheme
}

func TestResolveSettingsMergesSecretOverInline(t *testing.T) {
	scheme := newContactPointTestScheme(t)
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "webhook-secret", Namespace: "default"},
		Data: map[string][]byte{
			"url": []byte("https://hooks.example.com/sensitive"),
		},
	}
	cp := &grafanav1alpha1.GrafanaContactPoint{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "oncall", Namespace: "default"},
		Spec: grafanav1alpha1.GrafanaContactPointSpec{
			Name: "oncall",
			Type: "webhook",
			Settings: &apiextensionsv1.JSON{
				Raw: []byte(`{"httpMethod":"POST","url":"https://placeholder"}`),
			},
			SettingsFrom: []grafanav1alpha1.ContactPointSettingFromSecret{
				{
					TargetField:  "url",
					SecretKeyRef: grafanav1alpha1.SecretKeyRef{Name: "webhook-secret", Key: "url"},
				},
			},
		},
	}

	r := &GrafanaContactPointReconciler{
		Client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(secret).Build(),
		Scheme: scheme,
	}

	settings, err := r.resolveSettings(context.Background(), cp)
	if err != nil {
		t.Fatalf("resolveSettings failed: %v", err)
	}
	if settings["url"] != "https://hooks.example.com/sensitive" {
		t.Errorf("expected secret value to override inline url, got %v", settings["url"])
	}
	if settings["httpMethod"] != "POST" {
		t.Errorf("expected inline httpMethod preserved, got %v", settings["httpMethod"])
	}
}

func TestResolveSettingsNoInlineSettings(t *testing.T) {
	scheme := newContactPointTestScheme(t)
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "webhook-secret", Namespace: "default"},
		Data:       map[string][]byte{"url": []byte("https://hooks.example.com/x")},
	}
	cp := &grafanav1alpha1.GrafanaContactPoint{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "oncall", Namespace: "default"},
		Spec: grafanav1alpha1.GrafanaContactPointSpec{
			Name: "oncall",
			Type: "webhook",
			SettingsFrom: []grafanav1alpha1.ContactPointSettingFromSecret{
				{
					TargetField:  "url",
					SecretKeyRef: grafanav1alpha1.SecretKeyRef{Name: "webhook-secret", Key: "url"},
				},
			},
		},
	}

	r := &GrafanaContactPointReconciler{
		Client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(secret).Build(),
		Scheme: scheme,
	}

	settings, err := r.resolveSettings(context.Background(), cp)
	if err != nil {
		t.Fatalf("resolveSettings failed: %v", err)
	}
	if settings["url"] != "https://hooks.example.com/x" {
		t.Errorf("expected url from secret, got %v", settings["url"])
	}
}

func TestResolveSettingsMissingSecret(t *testing.T) {
	scheme := newContactPointTestScheme(t)
	cp := &grafanav1alpha1.GrafanaContactPoint{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "oncall", Namespace: "default"},
		Spec: grafanav1alpha1.GrafanaContactPointSpec{
			Name: "oncall",
			Type: "webhook",
			SettingsFrom: []grafanav1alpha1.ContactPointSettingFromSecret{
				{
					TargetField:  "url",
					SecretKeyRef: grafanav1alpha1.SecretKeyRef{Name: "missing", Key: "url"},
				},
			},
		},
	}

	r := &GrafanaContactPointReconciler{
		Client: fake.NewClientBuilder().WithScheme(scheme).Build(),
		Scheme: scheme,
	}

	if _, err := r.resolveSettings(context.Background(), cp); err == nil {
		t.Fatal("expected error for missing secret, got nil")
	}
}

func TestResolveSettingsMissingKey(t *testing.T) {
	scheme := newContactPointTestScheme(t)
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "webhook-secret", Namespace: "default"},
		Data:       map[string][]byte{"other": []byte("x")},
	}
	cp := &grafanav1alpha1.GrafanaContactPoint{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "oncall", Namespace: "default"},
		Spec: grafanav1alpha1.GrafanaContactPointSpec{
			Name: "oncall",
			Type: "webhook",
			SettingsFrom: []grafanav1alpha1.ContactPointSettingFromSecret{
				{
					TargetField:  "url",
					SecretKeyRef: grafanav1alpha1.SecretKeyRef{Name: "webhook-secret", Key: "url"},
				},
			},
		},
	}

	r := &GrafanaContactPointReconciler{
		Client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(secret).Build(),
		Scheme: scheme,
	}

	_, err := r.resolveSettings(context.Background(), cp)
	if err == nil {
		t.Fatal("expected error for missing key, got nil")
	}
	if !strings.Contains(err.Error(), `key "url" not found`) {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestContactPointsReferencingSecret(t *testing.T) {
	scheme := newContactPointTestScheme(t)
	referencing := &grafanav1alpha1.GrafanaContactPoint{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "oncall", Namespace: "default"},
		Spec: grafanav1alpha1.GrafanaContactPointSpec{
			Name: "oncall",
			Type: "webhook",
			SettingsFrom: []grafanav1alpha1.ContactPointSettingFromSecret{
				{
					TargetField:  "url",
					SecretKeyRef: grafanav1alpha1.SecretKeyRef{Name: "webhook-secret", Key: "url"},
				},
			},
		},
	}
	unrelated := &grafanav1alpha1.GrafanaContactPoint{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "slack", Namespace: "default"},
		Spec: grafanav1alpha1.GrafanaContactPointSpec{
			Name:     "slack",
			Type:     "slack",
			Settings: &apiextensionsv1.JSON{Raw: []byte(`{"url":"https://hooks.slack.com/x"}`)},
		},
	}
	otherNamespace := &grafanav1alpha1.GrafanaContactPoint{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "oncall", Namespace: "other"},
		Spec: grafanav1alpha1.GrafanaContactPointSpec{
			Name: "oncall",
			Type: "webhook",
			SettingsFrom: []grafanav1alpha1.ContactPointSettingFromSecret{
				{
					TargetField:  "url",
					SecretKeyRef: grafanav1alpha1.SecretKeyRef{Name: "webhook-secret", Key: "url"},
				},
			},
		},
	}

	r := &GrafanaContactPointReconciler{
		Client: fake.NewClientBuilder().WithScheme(scheme).
			WithObjects(referencing, unrelated, otherNamespace).Build(),
		Scheme: scheme,
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "webhook-secret", Namespace: "default"},
	}
	requests := r.contactPointsReferencingSecret(context.Background(), secret)
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d: %v", len(requests), requests)
	}
	if requests[0].Name != "oncall" || requests[0].Namespace != "default" {
		t.Errorf("unexpected request: %+v", requests[0])
	}
}
