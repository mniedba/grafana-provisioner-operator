package controller

import (
	"context"
	"encoding/json"
	"errors"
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

// errDatasourceNotReady signals that a referenced GrafanaDatasource CR does not
// yet have a resolvable Grafana UID. Reconciliation should requeue rather than
// fail permanently.
var errDatasourceNotReady = errors.New("datasource reference not ready")

// GrafanaAlertRuleReconciler reconciles a GrafanaAlertRule object
type GrafanaAlertRuleReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanaalertrules,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanaalertrules/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanaalertrules/finalizers,verbs=update
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadatasources,verbs=get;list;watch

func (r *GrafanaAlertRuleReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var rule grafanav1alpha1.GrafanaAlertRule
	if err := r.Get(ctx, req.NamespacedName, &rule); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	managed, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &rule, "GrafanaAlertRule")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if managed.done {
		return ctrl.Result{}, nil
	}

	// Handle deletion
	if !rule.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(rule.Finalizers, FinalizerName) {
			if rule.Status.GrafanaUID != "" {
				if managed.orgID > 0 {
					if err := r.GrafanaClient.DeleteAlertRule(ctx, managed.orgID, rule.Status.GrafanaUID); err != nil {
						logger.Error(err, "failed to delete alert rule from Grafana")
						return ctrl.Result{RequeueAfter: 10 * time.Second}, err
					}
				}
			}
			rule.Finalizers = RemoveFinalizer(rule.Finalizers, FinalizerName)
			if err := r.Update(ctx, &rule); err != nil {
				return ctrl.Result{}, err
			}
			if err := managed.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Ensure finalizer
	if !ContainsFinalizer(rule.Finalizers, FinalizerName) {
		rule.Finalizers = AddFinalizer(rule.Finalizers, FinalizerName)
		if err := r.Update(ctx, &rule); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Check dependency: organization
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: rule.Spec.OrganizationRef, Namespace: rule.Namespace}, &orgCR); err != nil {
		logger.Info("waiting for organization", "orgRef", rule.Spec.OrganizationRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if orgCR.Status.GrafanaID == 0 || orgCR.Status.Phase != PhaseSynced {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	orgID := managed.orgID

	// Check dependency: folder
	var folderCR grafanav1alpha1.GrafanaDashboardFolder
	if err := r.Get(ctx, types.NamespacedName{Name: rule.Spec.FolderRef, Namespace: rule.Namespace}, &folderCR); err != nil {
		logger.Info("waiting for folder", "folderRef", rule.Spec.FolderRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if folderCR.Status.GrafanaUID == "" || folderCR.Status.Phase != PhaseSynced {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	// Resolve alert rule (inline spec fields take precedence over configMapRef)
	alertRule, err := r.resolveAlertRule(ctx, &rule, managed.binding.FolderUID, orgID)
	if errors.Is(err, errDatasourceNotReady) {
		logger.Info("waiting for referenced datasource", "reason", err.Error())
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if err != nil {
		logger.Error(err, "failed to resolve alert rule")
		rule.Status.Phase = PhaseFailed
		SetCondition(&rule.Status.Conditions, "Ready", metav1.ConditionFalse, "ResolveFailed", err.Error())
		_ = updateManagedStatus(ctx, r.Client, &rule)
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Compute hash
	hash, err := ComputeHash(struct {
		Spec     grafanav1alpha1.GrafanaAlertRuleSpec
		Resolved grafana.AlertRule
	}{rule.Spec, alertRule})
	if err != nil {
		return ctrl.Result{}, err
	}
	if rule.Status.LastSyncedHash == hash && rule.Status.Phase == PhaseSynced && !driftDue(&rule) {
		return driftResult(&rule), nil
	}
	repairMissing, driftErr := checkDriftTarget(ctx, r.GrafanaClient, &rule, managed.binding)
	if driftErr == errNumericTargetMissing {
		return missingNumericTarget(ctx, r.Client, &rule)
	}
	if driftErr != nil {
		return ctrl.Result{RequeueAfter: driftInterval}, driftErr
	}
	if repairMissing {
		if err := resetMissingManagedTarget(ctx, r.Client, &rule); err != nil {
			return ctrl.Result{}, err
		}
	}

	if rule.Status.GrafanaUID == "" {
		uid, err := r.GrafanaClient.FindAlertRule(ctx, orgID, rule.Spec.Title, managed.binding.FolderUID, rule.Spec.RuleGroup)
		if err != nil {
			return ctrl.Result{}, err
		}
		rule.Status.GrafanaUID = uid
		if uid == "" {
			alertRule.UID = OwnedResourceUID(rule.Namespace, string(rule.UID))
		}
	}
	if rule.Status.GrafanaUID != "" {
		if err := checkpointManagedTarget(ctx, r.Client, &rule); err != nil {
			return ctrl.Result{}, err
		}
	} else if err := reserveManagedUID(ctx, r.Client, &rule, alertRule.UID); err != nil {
		return ctrl.Result{}, err
	}
	// Create or update
	if rule.Status.GrafanaUID == "" || repairMissing {
		if repairMissing {
			alertRule.UID = rule.Status.GrafanaUID
		}
		uid, err := r.GrafanaClient.CreateAlertRule(ctx, orgID, alertRule)
		if err != nil {
			logger.Error(err, "failed to create alert rule")
			rule.Status.Phase = PhaseFailed
			SetCondition(&rule.Status.Conditions, "Ready", metav1.ConditionFalse, "CreateFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &rule)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
		rule.Status.GrafanaUID = uid
		logger.Info("created alert rule", "title", rule.Spec.Title, "uid", uid)
	} else {
		alertRule.UID = rule.Status.GrafanaUID
		if err := r.GrafanaClient.UpdateAlertRule(ctx, orgID, rule.Status.GrafanaUID, alertRule); err != nil {
			logger.Error(err, "failed to update alert rule")
			rule.Status.Phase = PhaseFailed
			SetCondition(&rule.Status.Conditions, "Ready", metav1.ConditionFalse, "UpdateFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &rule)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
	}

	// Update status
	rule.Status.LastSyncedHash = hash
	rule.Status.Phase = PhaseSynced
	SetCondition(&rule.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("AlertRule %q synced", rule.Spec.Title))
	if err := updateManagedStatus(ctx, r.Client, &rule); err != nil {
		return ctrl.Result{}, err
	}

	return recordDriftSync(ctx, r.Client, &rule)
}

// resolveAlertRule builds a grafana.AlertRule from the spec, optionally loading
// base configuration from a ConfigMap. Inline spec fields always take precedence.
func (r *GrafanaAlertRuleReconciler) resolveAlertRule(ctx context.Context, rule *grafanav1alpha1.GrafanaAlertRule, folderUID string, orgID int64) (grafana.AlertRule, error) {
	alertRule := grafana.AlertRule{
		Title:        rule.Spec.Title,
		RuleGroup:    rule.Spec.RuleGroup,
		FolderUID:    folderUID,
		Condition:    rule.Spec.Condition,
		For:          rule.Spec.For,
		NoDataState:  rule.Spec.NoDataState,
		ExecErrState: rule.Spec.ExecErrState,
		Labels:       rule.Spec.Labels,
		Annotations:  rule.Spec.Annotations,
		OrgID:        orgID,
	}

	// If configMapRef is set and no inline data, load data from ConfigMap
	if rule.Spec.ConfigMapRef != nil && len(rule.Spec.Data) == 0 {
		data, err := r.resolveAlertRuleDataFromConfigMap(ctx, rule)
		if err != nil {
			return grafana.AlertRule{}, err
		}
		alertRule.Data = data
	} else {
		// Convert inline queries
		for _, q := range rule.Spec.Data {
			// Resolve the datasource UID. An explicit DatasourceUID always wins;
			// otherwise resolve DatasourceRef (a GrafanaDatasource CR name) to the
			// Grafana-generated UID so authors don't have to look it up by hand.
			dsUID := q.DatasourceUID
			if dsUID == "" && q.DatasourceRef != "" {
				resolved, err := r.resolveDatasourceUID(ctx, rule.Namespace, q.DatasourceRef, orgID)
				if err != nil {
					return grafana.AlertRule{}, err
				}
				dsUID = resolved
			}
			query := grafana.AlertRuleQuery{
				RefID:         q.RefID,
				DatasourceUID: dsUID,
				QueryType:     q.QueryType,
			}
			if q.RelativeTimeRange != nil {
				query.RelativeTimeRange = &grafana.RelativeTimeRange{
					From: q.RelativeTimeRange.From,
					To:   q.RelativeTimeRange.To,
				}
			}
			if q.Model != nil {
				var model map[string]interface{}
				if err := json.Unmarshal(q.Model.Raw, &model); err != nil {
					return grafana.AlertRule{}, fmt.Errorf("invalid model for query %q (must be a JSON object): %w", q.RefID, err)
				}
				query.Model = model
			}
			alertRule.Data = append(alertRule.Data, query)
		}
	}

	return alertRule, nil
}

// resolveDatasourceUID only accepts a synced datasource in the alert's organization.
// A same-named remote datasource is not evidence that the referenced CR owns it.
func (r *GrafanaAlertRuleReconciler) resolveDatasourceUID(ctx context.Context, namespace, ref string, orgID int64) (string, error) {
	var dsCR grafanav1alpha1.GrafanaDatasource
	if err := r.Get(ctx, types.NamespacedName{Name: ref, Namespace: namespace}, &dsCR); err != nil {
		return "", fmt.Errorf("%w: GrafanaDatasource %q not found", errDatasourceNotReady, ref)
	}
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: dsCR.Spec.OrganizationRef, Namespace: namespace}, &orgCR); err != nil {
		return "", fmt.Errorf("%w: datasource organization not found", errDatasourceNotReady)
	}
	if orgID <= 0 || orgCR.Status.GrafanaID != orgID {
		return "", fmt.Errorf("datasource reference %q belongs to a different organization", ref)
	}
	if orgCR.Status.Phase != PhaseSynced || dsCR.Status.Phase != PhaseSynced || dsCR.Status.GrafanaUID == "" {
		return "", fmt.Errorf("%w: GrafanaDatasource %q not synced yet", errDatasourceNotReady, ref)
	}
	if encoded := dsCR.Annotations[managementAnnotation]; encoded != "" {
		var binding managementBinding
		if err := json.Unmarshal([]byte(encoded), &binding); err != nil || binding.OrgID != orgID || binding.Server != r.GrafanaClient.Target() || binding.ResourceUID != dsCR.Status.GrafanaUID {
			return "", fmt.Errorf("datasource reference %q does not match its bound target", ref)
		}
	}
	return dsCR.Status.GrafanaUID, nil
}

// resolveAlertRuleDataFromConfigMap reads alert rule query data from a ConfigMap.
// The ConfigMap value should be a JSON array of alert rule query objects.
func (r *GrafanaAlertRuleReconciler) resolveAlertRuleDataFromConfigMap(ctx context.Context, rule *grafanav1alpha1.GrafanaAlertRule) ([]grafana.AlertRuleQuery, error) {
	var cm corev1.ConfigMap
	if err := r.Get(ctx, types.NamespacedName{Name: rule.Spec.ConfigMapRef.Name, Namespace: rule.Namespace}, &cm); err != nil {
		return nil, fmt.Errorf("failed to get configmap %q: %w", rule.Spec.ConfigMapRef.Name, err)
	}
	jsonStr, ok := cm.Data[rule.Spec.ConfigMapRef.Key]
	if !ok {
		return nil, fmt.Errorf("key %q not found in configmap %q", rule.Spec.ConfigMapRef.Key, rule.Spec.ConfigMapRef.Name)
	}

	var queries []grafana.AlertRuleQuery
	if err := json.Unmarshal([]byte(jsonStr), &queries); err != nil {
		return nil, fmt.Errorf("failed to unmarshal alert rule data from configmap: %w", err)
	}
	return queries, nil
}

func (r *GrafanaAlertRuleReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaAlertRule{}).
		Watches(&corev1.ConfigMap{}, handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, obj client.Object) []reconcile.Request {
			return configMapReferences(ctx, r.Client, obj, false)
		})).
		Complete(r)
}
