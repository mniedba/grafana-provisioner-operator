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

// GrafanaDashboardReconciler reconciles a GrafanaDashboard object
type GrafanaDashboardReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadashboards,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadashboards/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadashboards/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch

func (r *GrafanaDashboardReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var dashboard grafanav1alpha1.GrafanaDashboard
	if err := r.Get(ctx, req.NamespacedName, &dashboard); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	managed, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &dashboard, "GrafanaDashboard")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if managed.done {
		return ctrl.Result{}, nil
	}

	// Handle deletion
	if !dashboard.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(dashboard.Finalizers, FinalizerName) {
			if dashboard.Status.GrafanaUID != "" {
				if managed.orgID > 0 {
					if err := r.GrafanaClient.DeleteDashboardByUID(ctx, managed.orgID, dashboard.Status.GrafanaUID); err != nil {
						logger.Error(err, "failed to delete dashboard from Grafana")
						return ctrl.Result{RequeueAfter: 10 * time.Second}, err
					}
				}
			}
			dashboard.Finalizers = RemoveFinalizer(dashboard.Finalizers, FinalizerName)
			if err := r.Update(ctx, &dashboard); err != nil {
				return ctrl.Result{}, err
			}
			if err := managed.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Ensure finalizer
	if !ContainsFinalizer(dashboard.Finalizers, FinalizerName) {
		dashboard.Finalizers = AddFinalizer(dashboard.Finalizers, FinalizerName)
		if err := r.Update(ctx, &dashboard); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Check dependency: organization must exist
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: dashboard.Spec.OrganizationRef, Namespace: dashboard.Namespace}, &orgCR); err != nil {
		logger.Info("waiting for organization", "orgRef", dashboard.Spec.OrganizationRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if orgCR.Status.GrafanaID == 0 || orgCR.Status.Phase != PhaseSynced {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	orgID := managed.orgID

	// Resolve folder UID if folderRef is set
	var folderUID string
	if dashboard.Spec.FolderRef != "" {
		var folderCR grafanav1alpha1.GrafanaDashboardFolder
		if err := r.Get(ctx, types.NamespacedName{Name: dashboard.Spec.FolderRef, Namespace: dashboard.Namespace}, &folderCR); err != nil {
			logger.Info("waiting for folder", "folderRef", dashboard.Spec.FolderRef)
			return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
		}
		if folderCR.Status.GrafanaUID == "" || folderCR.Status.Phase != PhaseSynced {
			return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
		}
		folderUID = managed.binding.FolderUID
	}

	// Resolve dashboard JSON model
	dashModel, err := r.resolveDashboardModel(ctx, &dashboard)
	if err != nil {
		logger.Error(err, "failed to resolve dashboard model")
		dashboard.Status.Phase = PhaseFailed
		SetCondition(&dashboard.Status.Conditions, "Ready", metav1.ConditionFalse, "ModelResolveFailed", err.Error())
		_ = updateManagedStatus(ctx, r.Client, &dashboard)
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	if dashModel == nil {
		return ctrl.Result{}, fmt.Errorf("dashboard model must be a JSON object")
	}
	// Compute hash
	hash, err := ComputeHash(struct {
		Spec  grafanav1alpha1.GrafanaDashboardSpec
		Model map[string]interface{}
	}{dashboard.Spec, dashModel})
	if err != nil {
		return ctrl.Result{}, err
	}
	if dashboard.Status.LastSyncedHash == hash && dashboard.Status.Phase == PhaseSynced && !driftDue(&dashboard) {
		return driftResult(&dashboard), nil
	}
	repairMissing, driftErr := checkDriftTarget(ctx, r.GrafanaClient, &dashboard, managed.binding)
	if driftErr == errNumericTargetMissing {
		return missingNumericTarget(ctx, r.Client, &dashboard)
	}
	if driftErr != nil {
		return ctrl.Result{RequeueAfter: driftInterval}, driftErr
	}
	if repairMissing {
		if err := resetMissingManagedTarget(ctx, r.Client, &dashboard); err != nil {
			return ctrl.Result{}, err
		}
	}

	if requested, exists := dashModel["uid"]; exists && requested != nil {
		uid, ok := requested.(string)
		if !ok {
			return ctrl.Result{}, fmt.Errorf("dashboard model UID must be a string")
		}
		if uid != "" && dashboard.Status.GrafanaUID != "" && uid != dashboard.Status.GrafanaUID {
			return ctrl.Result{}, fmt.Errorf("dashboard model UID differs from bound target")
		}
	}
	if dashboard.Status.GrafanaUID == "" {
		uid, err := r.GrafanaClient.FindDashboard(ctx, orgID, dashboard.Spec.Title, folderUID)
		if err != nil {
			return ctrl.Result{}, err
		}
		if requested, ok := dashModel["uid"].(string); ok && requested != "" && requested != uid {
			return ctrl.Result{}, fmt.Errorf("dashboard model UID does not match the named adoption target; omit uid to create")
		}
		if uid != "" {
			dashboard.Status.GrafanaUID = uid
		} else {
			dashModel["uid"] = OwnedResourceUID(dashboard.Namespace, string(dashboard.UID))
		}
	}
	if dashboard.Status.GrafanaUID != "" {
		if err := checkpointManagedTarget(ctx, r.Client, &dashboard); err != nil {
			return ctrl.Result{}, err
		}
	} else {
		if err := reserveManagedUID(ctx, r.Client, &dashboard, dashModel["uid"].(string)); err != nil {
			return ctrl.Result{}, err
		}
	}
	// Set title in model
	dashModel["title"] = dashboard.Spec.Title

	// Tag the dashboard so it is identifiable as operator-managed in Grafana.
	ApplyDashboardOwnership(dashModel, dashboard.Name, dashboard.Namespace)

	// Preserve existing UID if we have one
	if dashboard.Status.GrafanaUID != "" {
		dashModel["uid"] = dashboard.Status.GrafanaUID
	}

	// Always set id to null for upsert via the API
	dashModel["id"] = nil

	createReq := grafana.CreateDashboardRequest{
		Dashboard: dashModel,
		FolderUID: folderUID,
		Overwrite: dashboard.Status.GrafanaUID != "" && !repairMissing,
		Message:   "Updated by grafana-provisioner operator",
	}

	resp, err := r.GrafanaClient.CreateDashboard(ctx, orgID, createReq)
	if err != nil {
		logger.Error(err, "failed to create/update dashboard")
		dashboard.Status.Phase = PhaseFailed
		SetCondition(&dashboard.Status.Conditions, "Ready", metav1.ConditionFalse, "SyncFailed", err.Error())
		_ = updateManagedStatus(ctx, r.Client, &dashboard)
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Update status
	dashboard.Status.GrafanaID = resp.ID
	dashboard.Status.GrafanaUID = resp.UID
	dashboard.Status.GrafanaURL = resp.URL
	dashboard.Status.LastSyncedHash = hash
	dashboard.Status.Phase = PhaseSynced
	SetCondition(&dashboard.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("Dashboard %q synced", dashboard.Spec.Title))
	if err := updateManagedStatus(ctx, r.Client, &dashboard); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("synced dashboard", "title", dashboard.Spec.Title, "uid", resp.UID)
	return recordDriftSync(ctx, r.Client, &dashboard)
}

// resolveDashboardModel resolves the dashboard JSON model from one of the three sources
func (r *GrafanaDashboardReconciler) resolveDashboardModel(ctx context.Context, dashboard *grafanav1alpha1.GrafanaDashboard) (map[string]interface{}, error) {
	// Priority: jsonModel > configMapRef > jsonUrl
	if dashboard.Spec.JSONModel != nil {
		var model map[string]interface{}
		if err := json.Unmarshal(dashboard.Spec.JSONModel.Raw, &model); err != nil {
			return nil, fmt.Errorf("failed to unmarshal jsonModel: %w", err)
		}
		return model, nil
	}

	if dashboard.Spec.ConfigMapRef != nil {
		var cm corev1.ConfigMap
		if err := r.Get(ctx, types.NamespacedName{Name: dashboard.Spec.ConfigMapRef.Name, Namespace: dashboard.Namespace}, &cm); err != nil {
			return nil, fmt.Errorf("failed to get configmap %q: %w", dashboard.Spec.ConfigMapRef.Name, err)
		}
		jsonStr, ok := cm.Data[dashboard.Spec.ConfigMapRef.Key]
		if !ok {
			return nil, fmt.Errorf("key %q not found in configmap %q", dashboard.Spec.ConfigMapRef.Key, dashboard.Spec.ConfigMapRef.Name)
		}
		var model map[string]interface{}
		if err := json.Unmarshal([]byte(jsonStr), &model); err != nil {
			return nil, fmt.Errorf("failed to unmarshal configmap data: %w", err)
		}
		return model, nil
	}

	if dashboard.Spec.JSONUrl != "" {
		return nil, fmt.Errorf("jsonUrl is not supported; use jsonModel or configMapRef")
	}
	// Default empty dashboard
	return map[string]interface{}{
		"panels":        []interface{}{},
		"schemaVersion": 39,
	}, nil
}

func (r *GrafanaDashboardReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaDashboard{}).
		Watches(&corev1.ConfigMap{}, handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, obj client.Object) []reconcile.Request {
			return configMapReferences(ctx, r.Client, obj, true)
		})).
		Complete(r)
}
