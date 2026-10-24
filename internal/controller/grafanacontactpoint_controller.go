package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

// GrafanaContactPointReconciler reconciles a GrafanaContactPoint object
type GrafanaContactPointReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanacontactpoints,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanacontactpoints/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanacontactpoints/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *GrafanaContactPointReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var cp grafanav1alpha1.GrafanaContactPoint
	if err := r.Get(ctx, req.NamespacedName, &cp); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	managed, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &cp, "GrafanaContactPoint")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if managed.done {
		return ctrl.Result{}, nil
	}

	// Handle deletion
	if !cp.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(cp.Finalizers, FinalizerName) {
			if cp.Status.GrafanaUID != "" {
				if managed.orgID > 0 {
					if err := r.GrafanaClient.DeleteContactPoint(ctx, managed.orgID, cp.Status.GrafanaUID); err != nil {
						logger.Error(err, "failed to delete contact point from Grafana")
						return ctrl.Result{RequeueAfter: 10 * time.Second}, err
					}
				}
			}
			cp.Finalizers = RemoveFinalizer(cp.Finalizers, FinalizerName)
			if err := r.Update(ctx, &cp); err != nil {
				return ctrl.Result{}, err
			}
			if err := managed.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Ensure finalizer
	if !ContainsFinalizer(cp.Finalizers, FinalizerName) {
		cp.Finalizers = AddFinalizer(cp.Finalizers, FinalizerName)
		if err := r.Update(ctx, &cp); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Check dependency: organization
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: cp.Spec.OrganizationRef, Namespace: cp.Namespace}, &orgCR); err != nil {
		logger.Info("waiting for organization", "orgRef", cp.Spec.OrganizationRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if orgCR.Status.GrafanaID == 0 || orgCR.Status.Phase != PhaseSynced {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	orgID := managed.orgID

	// Resolve settings (inline settings merged with Secret-sourced fields)
	settings, err := r.resolveSettings(ctx, &cp)
	if err != nil {
		logger.Info("waiting for contact point settings secret", "error", err.Error())
		SetCondition(&cp.Status.Conditions, "Ready", metav1.ConditionFalse, "SecretNotReady", err.Error())
		cp.Status.Phase = PhasePending
		_ = updateManagedStatus(ctx, r.Client, &cp)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	// Compute hash over the spec plus the resolved settings, so rotating a
	// referenced Secret value changes the hash and triggers a Grafana update
	// even though the spec itself is unchanged.
	hash, err := ComputeHash(struct {
		Spec     grafanav1alpha1.GrafanaContactPointSpec `json:"spec"`
		Settings map[string]interface{}                  `json:"settings"`
	}{cp.Spec, settings})
	if err != nil {
		return ctrl.Result{}, err
	}
	if cp.Status.LastSyncedHash == hash && cp.Status.Phase == PhaseSynced && !driftDue(&cp) {
		return driftResult(&cp), nil
	}
	repairMissing, driftErr := checkDriftTarget(ctx, r.GrafanaClient, &cp, managed.binding)
	if driftErr == errNumericTargetMissing {
		return missingNumericTarget(ctx, r.Client, &cp)
	}
	if driftErr != nil {
		return ctrl.Result{RequeueAfter: driftInterval}, driftErr
	}
	if repairMissing {
		if err := resetMissingManagedTarget(ctx, r.Client, &cp); err != nil {
			return ctrl.Result{}, err
		}
	}

	grafanaCP := grafana.ContactPoint{
		Name:                  cp.Spec.Name,
		Type:                  cp.Spec.Type,
		Settings:              settings,
		DisableResolveMessage: cp.Spec.DisableResolveMessage,
	}

	// Adopt a unique contact-point integration by name, or create a new one.
	if repairMissing {
		grafanaCP.UID = cp.Status.GrafanaUID
		uid, err := r.GrafanaClient.CreateContactPoint(ctx, orgID, grafanaCP)
		if err != nil {
			return ctrl.Result{}, err
		}
		if uid != cp.Status.GrafanaUID {
			return ctrl.Result{}, fmt.Errorf("recreated contact point UID differs from reserved target")
		}
	} else if cp.Status.GrafanaUID == "" {
		ownedUID := OwnedResourceUID(cp.Namespace, string(cp.UID))
		existingCPs, err := r.GrafanaClient.GetContactPoints(ctx, orgID)
		if err != nil {
			return ctrl.Result{RequeueAfter: 10 * time.Second}, err
		}
		owned := false
		for _, existing := range existingCPs {
			if existing.Name == cp.Spec.Name {
				if owned {
					return ctrl.Result{}, fmt.Errorf("contact point name matches multiple integrations; select a unique name before onboarding")
				}
				owned = true
				ownedUID = existing.UID
			}
		}

		grafanaCP.UID = ownedUID
		if owned {
			cp.Status.GrafanaUID = ownedUID
			if err := checkpointManagedTarget(ctx, r.Client, &cp); err != nil {
				return ctrl.Result{}, err
			}
			if err := r.GrafanaClient.UpdateContactPoint(ctx, orgID, ownedUID, grafanaCP); err != nil {
				logger.Error(err, "failed to update adopted contact point")
				cp.Status.Phase = PhaseFailed
				SetCondition(&cp.Status.Conditions, "Ready", metav1.ConditionFalse, "UpdateFailed", err.Error())
				_ = updateManagedStatus(ctx, r.Client, &cp)
				return ctrl.Result{RequeueAfter: 30 * time.Second}, err
			}
			cp.Status.GrafanaUID = ownedUID
			logger.Info("adopted operator-owned contact point", "name", cp.Spec.Name, "uid", ownedUID)
		} else {
			if err := reserveManagedUID(ctx, r.Client, &cp, ownedUID); err != nil {
				return ctrl.Result{}, err
			}
			uid, err := r.GrafanaClient.CreateContactPoint(ctx, orgID, grafanaCP)
			if err != nil {
				logger.Error(err, "failed to create contact point")
				cp.Status.Phase = PhaseFailed
				SetCondition(&cp.Status.Conditions, "Ready", metav1.ConditionFalse, "CreateFailed", err.Error())
				_ = updateManagedStatus(ctx, r.Client, &cp)
				return ctrl.Result{RequeueAfter: 30 * time.Second}, err
			}
			cp.Status.GrafanaUID = uid
			logger.Info("created contact point", "name", cp.Spec.Name, "uid", uid)
		}
	} else {
		grafanaCP.UID = cp.Status.GrafanaUID
		if err := r.GrafanaClient.UpdateContactPoint(ctx, orgID, cp.Status.GrafanaUID, grafanaCP); err != nil {
			logger.Error(err, "failed to update contact point")
			cp.Status.Phase = PhaseFailed
			SetCondition(&cp.Status.Conditions, "Ready", metav1.ConditionFalse, "UpdateFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &cp)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
	}

	// Update status
	cp.Status.LastSyncedHash = hash
	cp.Status.Phase = PhaseSynced
	SetCondition(&cp.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("ContactPoint %q synced", cp.Spec.Name))
	if err := updateManagedStatus(ctx, r.Client, &cp); err != nil {
		return ctrl.Result{}, err
	}

	return recordDriftSync(ctx, r.Client, &cp)
}

// resolveSettings builds the contact point settings map by unmarshalling the
// inline spec.settings and then overlaying each spec.settingsFrom entry with
// the value read from its referenced Secret. Secret values are returned only
// inside the map (sent to Grafana and hashed) and are never logged.
func (r *GrafanaContactPointReconciler) resolveSettings(ctx context.Context, cp *grafanav1alpha1.GrafanaContactPoint) (map[string]interface{}, error) {
	settings := map[string]interface{}{}
	if cp.Spec.Settings != nil {
		if err := json.Unmarshal(cp.Spec.Settings.Raw, &settings); err != nil {
			return nil, fmt.Errorf("failed to unmarshal settings: %w", err)
		}
	}

	if settings == nil {
		return nil, fmt.Errorf("settings must be a JSON object")
	}
	for _, sf := range cp.Spec.SettingsFrom {
		var secret corev1.Secret
		if err := r.Get(ctx, types.NamespacedName{Name: sf.SecretKeyRef.Name, Namespace: cp.Namespace}, &secret); err != nil {
			return nil, fmt.Errorf("failed to get secret %q for settings field %q: %w", sf.SecretKeyRef.Name, sf.TargetField, err)
		}
		value, ok := secret.Data[sf.SecretKeyRef.Key]
		if !ok {
			return nil, fmt.Errorf("key %q not found in secret %q for settings field %q", sf.SecretKeyRef.Key, sf.SecretKeyRef.Name, sf.TargetField)
		}
		settings[sf.TargetField] = string(value)
	}

	return settings, nil
}

// contactPointsReferencingSecret maps a Secret event to reconcile requests for
// every GrafanaContactPoint in the same namespace that references it via
// settingsFrom, so rotating a webhook URL in the Secret is applied promptly.
func (r *GrafanaContactPointReconciler) contactPointsReferencingSecret(ctx context.Context, obj client.Object) []reconcile.Request {
	var list grafanav1alpha1.GrafanaContactPointList
	if err := r.List(ctx, &list, client.InNamespace(obj.GetNamespace())); err != nil {
		return nil
	}
	var requests []reconcile.Request
	for _, cp := range list.Items {
		for _, sf := range cp.Spec.SettingsFrom {
			if sf.SecretKeyRef.Name == obj.GetName() {
				requests = append(requests, reconcile.Request{
					NamespacedName: types.NamespacedName{Name: cp.Name, Namespace: cp.Namespace},
				})
				break
			}
		}
	}
	return requests
}

func (r *GrafanaContactPointReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaContactPoint{}).
		Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.contactPointsReferencingSecret)).
		Complete(r)
}
