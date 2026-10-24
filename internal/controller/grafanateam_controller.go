package controller

import (
	"context"
	"errors"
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

// GrafanaTeamReconciler reconciles a GrafanaTeam object
type GrafanaTeamReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanateams,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanateams/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanateams/finalizers,verbs=update

func (r *GrafanaTeamReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var team grafanav1alpha1.GrafanaTeam
	if err := r.Get(ctx, req.NamespacedName, &team); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	managed, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &team, "GrafanaTeam")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if managed.done {
		return ctrl.Result{}, nil
	}

	// Handle deletion
	if !team.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(team.Finalizers, FinalizerName) {
			if team.Status.GrafanaID > 0 {
				if managed.orgID > 0 {
					if err := r.GrafanaClient.DeleteTeam(ctx, managed.orgID, team.Status.GrafanaID); err != nil {
						logger.Error(err, "failed to delete team from Grafana")
						return ctrl.Result{RequeueAfter: 10 * time.Second}, err
					}
				}
			}
			team.Finalizers = RemoveFinalizer(team.Finalizers, FinalizerName)
			if err := r.Update(ctx, &team); err != nil {
				return ctrl.Result{}, err
			}
			if err := managed.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Ensure finalizer
	if !ContainsFinalizer(team.Finalizers, FinalizerName) {
		team.Finalizers = AddFinalizer(team.Finalizers, FinalizerName)
		if err := r.Update(ctx, &team); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Check dependency: organization must exist
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: team.Spec.OrganizationRef, Namespace: team.Namespace}, &orgCR); err != nil {
		logger.Info("waiting for organization", "orgRef", team.Spec.OrganizationRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if orgCR.Status.GrafanaID == 0 || orgCR.Status.Phase != PhaseSynced {
		logger.Info("organization not ready yet", "orgRef", team.Spec.OrganizationRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	orgID := managed.orgID

	// Compute hash
	hash, err := ComputeHash(team.Spec)
	if err != nil {
		return ctrl.Result{}, err
	}
	if team.Status.LastSyncedHash == hash && team.Status.Phase == PhaseSynced && !driftDue(&team) {
		return driftResult(&team), nil
	}
	_, driftErr := checkDriftTarget(ctx, r.GrafanaClient, &team, managed.binding)
	if driftErr == errNumericTargetMissing {
		return missingNumericTarget(ctx, r.Client, &team)
	}
	if driftErr != nil {
		return ctrl.Result{RequeueAfter: driftInterval}, driftErr
	}

	// Create or update team
	if team.Status.GrafanaID == 0 {
		existing, err := r.GrafanaClient.GetTeamByName(ctx, orgID, team.Spec.Name)
		if err != nil {
			return ctrl.Result{RequeueAfter: 10 * time.Second}, err
		}
		if existing != nil {
			team.Status.GrafanaID = existing.ID
			logger.Info("adopted existing team", "name", team.Spec.Name, "id", existing.ID)
		} else {
			teamID, err := r.GrafanaClient.CreateTeam(ctx, orgID, team.Spec.Name, team.Spec.Email)
			if err != nil {
				logger.Error(err, "failed to create team")
				team.Status.Phase = PhaseFailed
				SetCondition(&team.Status.Conditions, "Ready", metav1.ConditionFalse, "CreateFailed", err.Error())
				_ = updateManagedStatus(ctx, r.Client, &team)
				return ctrl.Result{RequeueAfter: 30 * time.Second}, err
			}
			team.Status.GrafanaID = teamID
			logger.Info("created team", "name", team.Spec.Name, "id", teamID)
		}
	}
	if err := checkpointManagedTarget(ctx, r.Client, &team); err != nil {
		return ctrl.Result{}, err
	}

	if err := r.GrafanaClient.UpdateTeam(ctx, orgID, team.Status.GrafanaID, team.Spec.Name, team.Spec.Email); err != nil {
		logger.Error(err, "failed to update team")
		team.Status.Phase = PhaseFailed
		SetCondition(&team.Status.Conditions, "Ready", metav1.ConditionFalse, "UpdateFailed", err.Error())
		_ = updateManagedStatus(ctx, r.Client, &team)
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Sync team members
	if err := r.syncTeamMembers(ctx, orgID, team.Status.GrafanaID, team.Spec.Members); err != nil {
		logger.Error(err, "failed to sync team members")
		team.Status.Phase = PhaseFailed
		SetCondition(&team.Status.Conditions, "Ready", metav1.ConditionFalse, "MembersSyncFailed", err.Error())
		_ = updateManagedStatus(ctx, r.Client, &team)
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Update status
	team.Status.LastSyncedHash = hash
	team.Status.Phase = PhaseSynced
	SetCondition(&team.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("Team %q synced with ID %d", team.Spec.Name, team.Status.GrafanaID))
	if err := updateManagedStatus(ctx, r.Client, &team); err != nil {
		return ctrl.Result{}, err
	}

	return recordDriftSync(ctx, r.Client, &team)
}

func (r *GrafanaTeamReconciler) syncTeamMembers(ctx context.Context, orgID, teamID int64, desiredMembers []grafanav1alpha1.TeamMember) error {
	currentMembers, err := r.GrafanaClient.GetTeamMembers(ctx, orgID, teamID)
	if err != nil {
		return fmt.Errorf("failed to get current team members: %w", err)
	}

	// Build desired email set
	desired := make(map[string]bool)
	for _, m := range desiredMembers {
		desired[m.Email] = true
	}

	// Build current email -> userID map
	current := make(map[string]int64)
	for _, m := range currentMembers {
		current[m.Email] = m.UserID
	}

	var errs []error

	// Add missing members
	for _, m := range desiredMembers {
		if _, exists := current[m.Email]; !exists {
			user, err := r.GrafanaClient.GetUserByEmail(ctx, m.Email)
			if err != nil {
				errs = append(errs, fmt.Errorf("lookup user %q: %w", m.Email, err))
				continue
			}
			if user == nil {
				errs = append(errs, fmt.Errorf("user %q not found in Grafana", m.Email))
				continue
			}
			if err := r.GrafanaClient.AddTeamMember(ctx, orgID, teamID, user.ID); err != nil {
				errs = append(errs, fmt.Errorf("add member %q: %w", m.Email, err))
			}
		}
	}

	// Remove extra members
	for email, userID := range current {
		if !desired[email] {
			if err := r.GrafanaClient.RemoveTeamMember(ctx, orgID, teamID, userID); err != nil {
				errs = append(errs, fmt.Errorf("remove member %q: %w", email, err))
			}
		}
	}

	return errors.Join(errs...)
}

func (r *GrafanaTeamReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaTeam{}).
		Complete(r)
}
