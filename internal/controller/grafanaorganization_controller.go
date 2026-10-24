package controller

import (
	"context"
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

// GrafanaOrganizationReconciler reconciles a GrafanaOrganization object
type GrafanaOrganizationReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanaorganizations,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanaorganizations/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanaorganizations/finalizers,verbs=update

func (r *GrafanaOrganizationReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// 1. Fetch the CR
	var org grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, req.NamespacedName, &org); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	managed, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &org, "GrafanaOrganization")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if managed.done {
		return ctrl.Result{}, nil
	}

	// 2. Check if being deleted
	if !org.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(org.Finalizers, FinalizerName) {
			// Both adopted and created organizations are managed. Cascade requires explicit approval.
			if org.Status.GrafanaID > 0 {
				logger.Info("deleting organization from Grafana", "name", org.Spec.Name, "id", org.Status.GrafanaID)
				if !org.Spec.AllowCascadeDelete {
					if err := r.GrafanaClient.RequireEmptyOrganization(ctx, org.Status.GrafanaID); err != nil {
						return ctrl.Result{RequeueAfter: 10 * time.Second}, err
					}
				}
				if err := r.GrafanaClient.DeleteOrganization(ctx, org.Status.GrafanaID); err != nil {
					logger.Error(err, "failed to delete organization from Grafana")
					return ctrl.Result{RequeueAfter: 10 * time.Second}, err
				}
			}
			// Remove finalizer
			org.Finalizers = RemoveFinalizer(org.Finalizers, FinalizerName)
			if err := r.Update(ctx, &org); err != nil {
				return ctrl.Result{}, err
			}
			if err := managed.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// 3. Ensure finalizer is present
	if !ContainsFinalizer(org.Finalizers, FinalizerName) {
		org.Finalizers = AddFinalizer(org.Finalizers, FinalizerName)
		if err := r.Update(ctx, &org); err != nil {
			return ctrl.Result{}, err
		}
	}

	// 4. Compute desired state hash
	hash, err := ComputeHash(org.Spec)
	if err != nil {
		return ctrl.Result{}, err
	}

	// 5. Check if already in sync
	if org.Status.LastSyncedHash == hash && org.Status.Phase == PhaseSynced && !driftDue(&org) {
		return driftResult(&org), nil
	}
	_, driftErr := checkDriftTarget(ctx, r.GrafanaClient, &org, managed.binding)
	if driftErr == errNumericTargetMissing {
		return missingNumericTarget(ctx, r.Client, &org)
	}
	if driftErr != nil {
		return ctrl.Result{RequeueAfter: driftInterval}, driftErr
	}

	// 6. Create or update in Grafana
	if org.Status.GrafanaID == 0 {
		// Check if org already exists by name
		existingOrg, err := r.GrafanaClient.GetOrganizationByName(ctx, org.Spec.Name)
		if err != nil {
			logger.Error(err, "failed to check for existing organization")
			return ctrl.Result{RequeueAfter: 10 * time.Second}, err
		}

		if existingOrg != nil {
			// Record provenance; the acknowledged deletion policy controls deletion.
			org.Status.GrafanaID = existingOrg.ID
			org.Status.CreatedByOperator = false
			if err := checkpointManagedTarget(ctx, r.Client, &org); err != nil {
				return ctrl.Result{}, err
			}
			logger.Info("adopted existing organization", "name", org.Spec.Name, "id", existingOrg.ID)
		} else {
			// Create new org
			id, err := r.GrafanaClient.CreateOrganization(ctx, org.Spec.Name)
			if err != nil {
				logger.Error(err, "failed to create organization")
				org.Status.Phase = PhaseFailed
				SetCondition(&org.Status.Conditions, "Ready", metav1.ConditionFalse, "CreateFailed", err.Error())
				_ = updateManagedStatus(ctx, r.Client, &org)
				return ctrl.Result{RequeueAfter: 30 * time.Second}, err
			}
			org.Status.GrafanaID = id
			org.Status.CreatedByOperator = true
			logger.Info("created organization", "name", org.Spec.Name, "id", id)
		}
	} else {
		// Update existing org
		if err := r.GrafanaClient.UpdateOrganization(ctx, org.Status.GrafanaID, org.Spec.Name); err != nil {
			logger.Error(err, "failed to update organization")
			org.Status.Phase = PhaseFailed
			SetCondition(&org.Status.Conditions, "Ready", metav1.ConditionFalse, "UpdateFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &org)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
		logger.Info("updated organization", "name", org.Spec.Name, "id", org.Status.GrafanaID)
	}

	// 7. Update CR status
	org.Status.LastSyncedHash = hash
	org.Status.Phase = PhaseSynced
	SetCondition(&org.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("Organization %q synced with ID %d", org.Spec.Name, org.Status.GrafanaID))
	if err := updateManagedStatus(ctx, r.Client, &org); err != nil {
		return ctrl.Result{}, err
	}

	return recordDriftSync(ctx, r.Client, &org)
}

func (r *GrafanaOrganizationReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaOrganization{}).
		Complete(r)
}
