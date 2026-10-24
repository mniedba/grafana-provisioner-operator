package controller

import (
	"context"
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

// GrafanaNotificationPolicyReconciler reconciles a GrafanaNotificationPolicy object
type GrafanaNotificationPolicyReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafananotificationpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafananotificationpolicies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafananotificationpolicies/finalizers,verbs=update

func (r *GrafanaNotificationPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var np grafanav1alpha1.GrafanaNotificationPolicy
	if err := r.Get(ctx, req.NamespacedName, &np); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	managed, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &np, "GrafanaNotificationPolicy")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if managed.done {
		return ctrl.Result{}, nil
	}

	// Handle deletion — reset notification policy to defaults
	if !np.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(np.Finalizers, FinalizerName) {
			if managed.orgID > 0 {
				if err := r.GrafanaClient.ResetNotificationPolicy(ctx, managed.orgID); err != nil {
					logger.Error(err, "failed to reset notification policy")
					return ctrl.Result{RequeueAfter: 10 * time.Second}, err
				}
			}
			np.Finalizers = RemoveFinalizer(np.Finalizers, FinalizerName)
			if err := r.Update(ctx, &np); err != nil {
				return ctrl.Result{}, err
			}
			if err := managed.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Ensure finalizer
	if !ContainsFinalizer(np.Finalizers, FinalizerName) {
		np.Finalizers = AddFinalizer(np.Finalizers, FinalizerName)
		if err := r.Update(ctx, &np); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Check dependency: organization
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: np.Spec.OrganizationRef, Namespace: np.Namespace}, &orgCR); err != nil {
		logger.Info("waiting for organization", "orgRef", np.Spec.OrganizationRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if orgCR.Status.GrafanaID == 0 || orgCR.Status.Phase != PhaseSynced {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	orgID := managed.orgID

	// Compute hash
	hash, err := ComputeHash(np.Spec)
	if err != nil {
		return ctrl.Result{}, err
	}
	if np.Status.LastSyncedHash == hash && np.Status.Phase == PhaseSynced && !driftDue(&np) {
		return driftResult(&np), nil
	}

	policy := buildNotificationPolicy(np.Spec)

	// Update the policy tree
	if err := r.GrafanaClient.UpdateNotificationPolicy(ctx, orgID, policy); err != nil {
		logger.Error(err, "failed to update notification policy")
		np.Status.Phase = PhaseFailed
		SetCondition(&np.Status.Conditions, "Ready", metav1.ConditionFalse, "SyncFailed", err.Error())
		_ = updateManagedStatus(ctx, r.Client, &np)
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Update status
	np.Status.LastSyncedHash = hash
	np.Status.Phase = PhaseSynced
	SetCondition(&np.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("NotificationPolicy with receiver %q synced", np.Spec.Receiver))
	if err := updateManagedStatus(ctx, r.Client, &np); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("synced notification policy", "receiver", np.Spec.Receiver)
	return recordDriftSync(ctx, r.Client, &np)
}

// buildNotificationPolicy converts the CR spec into the Grafana policy tree.
// Root-level matchers cannot live on the root route (Grafana rejects them),
// so they are expressed as the first child route targeting the same receiver.
func buildNotificationPolicy(spec grafanav1alpha1.GrafanaNotificationPolicySpec) grafana.NotificationPolicy {
	policy := grafana.NotificationPolicy{
		Receiver:       spec.Receiver,
		GroupBy:        spec.GroupBy,
		GroupWait:      spec.GroupWait,
		GroupInterval:  spec.GroupInterval,
		RepeatInterval: spec.RepeatInterval,
	}

	if len(spec.Matchers) > 0 {
		rootRoute := grafana.NotificationRoute{Receiver: spec.Receiver}
		for _, m := range spec.Matchers {
			rootRoute.Matchers = append(rootRoute.Matchers, grafana.NotificationRouteMatcher{m.Label, m.Match, m.Value})
		}
		policy.Routes = append(policy.Routes, rootRoute)
	}

	for _, route := range spec.Routes {
		nr := grafana.NotificationRoute{
			Receiver:       route.Receiver,
			Continue:       route.Continue,
			GroupBy:        route.GroupBy,
			GroupWait:      route.GroupWait,
			GroupInterval:  route.GroupInterval,
			RepeatInterval: route.RepeatInterval,
		}
		for _, m := range route.Matchers {
			nr.Matchers = append(nr.Matchers, grafana.NotificationRouteMatcher{m.Label, m.Match, m.Value})
		}
		policy.Routes = append(policy.Routes, nr)
	}

	return policy
}

func (r *GrafanaNotificationPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaNotificationPolicy{}).
		Complete(r)
}
