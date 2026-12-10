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

// GrafanaDatasourceReconciler reconciles a GrafanaDatasource object
type GrafanaDatasourceReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadatasources,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadatasources/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadatasources/finalizers,verbs=update

func (r *GrafanaDatasourceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var ds grafanav1alpha1.GrafanaDatasource
	if err := r.Get(ctx, req.NamespacedName, &ds); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	managed, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &ds, "GrafanaDatasource")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if managed.done {
		return ctrl.Result{}, nil
	}

	// Handle deletion
	if !ds.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(ds.Finalizers, FinalizerName) {
			if ds.Status.GrafanaUID != "" {
				if managed.orgID > 0 {
					if err := r.GrafanaClient.DeleteDatasourceByUID(ctx, managed.orgID, ds.Status.GrafanaUID); err != nil {
						logger.Error(err, "failed to delete datasource from Grafana")
						return ctrl.Result{RequeueAfter: 10 * time.Second}, err
					}
				}
			}
			ds.Finalizers = RemoveFinalizer(ds.Finalizers, FinalizerName)
			if err := r.Update(ctx, &ds); err != nil {
				return ctrl.Result{}, err
			}
			if err := managed.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Ensure finalizer
	if !ContainsFinalizer(ds.Finalizers, FinalizerName) {
		ds.Finalizers = AddFinalizer(ds.Finalizers, FinalizerName)
		if err := r.Update(ctx, &ds); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Check dependency: organization must exist
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: ds.Spec.OrganizationRef, Namespace: ds.Namespace}, &orgCR); err != nil {
		logger.Info("waiting for organization", "orgRef", ds.Spec.OrganizationRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if orgCR.Status.GrafanaID == 0 || orgCR.Status.Phase != PhaseSynced {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	orgID := managed.orgID

	// Build request
	createReq := grafana.CreateDatasourceRequest{
		Name:          ds.Spec.Name,
		Type:          ds.Spec.Type,
		URL:           ds.Spec.URL,
		Access:        ds.Spec.Access,
		IsDefault:     ds.Spec.IsDefault,
		BasicAuth:     ds.Spec.BasicAuth,
		BasicAuthUser: ds.Spec.BasicAuthUser,
		Database:      ds.Spec.Database,
	}

	if ds.Spec.JSONData != nil {
		var jsonData map[string]interface{}
		if err := json.Unmarshal(ds.Spec.JSONData.Raw, &jsonData); err != nil {
			err = fmt.Errorf("invalid jsonData (must be a JSON object): %w", err)
			logger.Error(err, "rejecting datasource spec")
			ds.Status.Phase = PhaseFailed
			SetCondition(&ds.Status.Conditions, "Ready", metav1.ConditionFalse, "InvalidSpec", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &ds)
			return ctrl.Result{}, nil
		}
		createReq.JSONData = jsonData
	}
	// Stamp descriptive ownership markers after the durable management claim.
	createReq.JSONData = ApplyDatasourceOwnership(createReq.JSONData, ds.Name, ds.Namespace)
	if ds.Spec.SecureJSONData != nil {
		var secureData map[string]interface{}
		if err := json.Unmarshal(ds.Spec.SecureJSONData.Raw, &secureData); err != nil {
			err = fmt.Errorf("invalid secureJsonData (must be a JSON object): %w", err)
			logger.Error(err, "rejecting datasource spec")
			ds.Status.Phase = PhaseFailed
			SetCondition(&ds.Status.Conditions, "Ready", metav1.ConditionFalse, "InvalidSpec", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &ds)
			return ctrl.Result{}, nil
		}
		createReq.SecureJSONData = secureData
	}

	revisions, err := r.resolveDatasourceSecrets(ctx, &ds, &createReq)
	if err != nil {
		ds.Status.Phase = PhaseFailed
		SetCondition(&ds.Status.Conditions, "Ready", metav1.ConditionFalse, "SecretNotReady", err.Error())
		if err := updateManagedStatus(ctx, r.Client, &ds); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
	}

	hash, err := datasourceSyncHash(ds.Spec, revisions)
	if err != nil {
		return ctrl.Result{}, err
	}
	if ds.Status.LastSyncedHash == hash && ds.Status.Phase == PhaseSynced && !driftDue(&ds) {
		return driftResult(&ds), nil
	}
	repairMissing, driftErr := checkDriftTarget(ctx, r.GrafanaClient, &ds, managed.binding)
	if driftErr == errNumericTargetMissing {
		return missingNumericTarget(ctx, r.Client, &ds)
	}
	if driftErr != nil {
		return ctrl.Result{RequeueAfter: driftInterval}, driftErr
	}
	if repairMissing {
		if err := resetMissingManagedTarget(ctx, r.Client, &ds); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Create or update
	if repairMissing {
		createReq.UID = ds.Status.GrafanaUID
		result, err := r.GrafanaClient.CreateDatasource(ctx, orgID, createReq)
		if err != nil {
			return ctrl.Result{}, err
		}
		if result.UID != createReq.UID {
			return ctrl.Result{}, fmt.Errorf("recreated datasource UID differs from reserved target")
		}
		ds.Status.GrafanaID = result.ID
	} else if ds.Status.GrafanaUID == "" {
		existing, err := r.GrafanaClient.GetDatasourceByName(ctx, orgID, ds.Spec.Name)
		if err != nil {
			return ctrl.Result{RequeueAfter: 10 * time.Second}, err
		}
		if existing != nil {
			// The durable claim authorizes intentional adoption by exact name.

			ds.Status.GrafanaID = existing.ID
			ds.Status.GrafanaUID = existing.UID
			if err := checkpointManagedTarget(ctx, r.Client, &ds); err != nil {
				return ctrl.Result{}, err
			}
			if err := r.GrafanaClient.UpdateDatasourceByUID(ctx, orgID, existing.UID, createReq); err != nil {
				logger.Error(err, "failed to update adopted datasource")
				ds.Status.Phase = PhaseFailed
				SetCondition(&ds.Status.Conditions, "Ready", metav1.ConditionFalse, "UpdateFailed", err.Error())
				_ = updateManagedStatus(ctx, r.Client, &ds)
				return ctrl.Result{RequeueAfter: 30 * time.Second}, err
			}
			logger.Info("adopted existing datasource", "name", ds.Spec.Name, "uid", existing.UID)
		} else {
			result, err := r.GrafanaClient.CreateDatasource(ctx, orgID, createReq)
			if err != nil {
				logger.Error(err, "failed to create datasource")
				ds.Status.Phase = PhaseFailed
				SetCondition(&ds.Status.Conditions, "Ready", metav1.ConditionFalse, "CreateFailed", err.Error())
				_ = updateManagedStatus(ctx, r.Client, &ds)
				return ctrl.Result{RequeueAfter: 30 * time.Second}, err
			}
			ds.Status.GrafanaID = result.ID
			ds.Status.GrafanaUID = result.UID
			logger.Info("created datasource", "name", ds.Spec.Name, "id", result.ID)
		}
	} else {
		if err := r.GrafanaClient.UpdateDatasourceByUID(ctx, orgID, ds.Status.GrafanaUID, createReq); err != nil {
			logger.Error(err, "failed to update datasource")
			ds.Status.Phase = PhaseFailed
			SetCondition(&ds.Status.Conditions, "Ready", metav1.ConditionFalse, "UpdateFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &ds)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
	}

	// Update status
	ds.Status.LastSyncedHash = hash
	ds.Status.Phase = PhaseSynced
	SetCondition(&ds.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("Datasource %q synced", ds.Spec.Name))
	if err := updateManagedStatus(ctx, r.Client, &ds); err != nil {
		return ctrl.Result{}, err
	}

	return recordDriftSync(ctx, r.Client, &ds)
}

func (r *GrafanaDatasourceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), &grafanav1alpha1.GrafanaDatasource{}, datasourceSecretIndex, datasourceSecretNames); err != nil {
		return err
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaDatasource{}).
		Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, obj client.Object) []reconcile.Request {
			// Field indexes are local to the cache. Reconciliation itself
			// still uses the uncached client for authoritative reads.
			return datasourcesReferencingSecret(ctx, mgr.GetCache(), obj)
		})).
		Complete(r)
}
