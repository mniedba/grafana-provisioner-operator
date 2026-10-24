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

// GrafanaUserReconciler reconciles a GrafanaUser object. A GrafanaUser is a
// single global Grafana identity that may belong to multiple organizations.
type GrafanaUserReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanausers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanausers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanausers/finalizers,verbs=update

func (r *GrafanaUserReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var user grafanav1alpha1.GrafanaUser
	if err := r.Get(ctx, req.NamespacedName, &user); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	management, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &user, "GrafanaUser")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if management.done {
		return ctrl.Result{}, nil
	}

	// Handle deletion
	if !user.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(user.Finalizers, FinalizerName) {
			if err := r.finalize(ctx, &user); err != nil {
				logger.Error(err, "failed to clean up user in Grafana")
				return ctrl.Result{RequeueAfter: 10 * time.Second}, err
			}
			user.Finalizers = RemoveFinalizer(user.Finalizers, FinalizerName)
			if err := r.Update(ctx, &user); err != nil {
				return ctrl.Result{}, err
			}
			if err := management.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Ensure finalizer
	if !ContainsFinalizer(user.Finalizers, FinalizerName) {
		user.Finalizers = AddFinalizer(user.Finalizers, FinalizerName)
		if err := r.Update(ctx, &user); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Compute hash
	hash, err := ComputeHash(user.Spec)
	if err != nil {
		return ctrl.Result{}, err
	}
	if user.Status.LastSyncedHash == hash && user.Status.Phase == PhaseSynced && !driftDue(&user) {
		return driftResult(&user), nil
	}
	_, driftErr := checkDriftTarget(ctx, r.GrafanaClient, &user, management.binding)
	if driftErr == errNumericTargetMissing {
		return missingNumericTarget(ctx, r.Client, &user)
	}
	if driftErr != nil {
		return ctrl.Result{RequeueAfter: driftInterval}, driftErr
	}

	// 1. Ensure the global user exists (create, or adopt a pre-existing one).
	if user.Status.GrafanaID == 0 {
		existing, err := r.GrafanaClient.GetUserByEmail(ctx, user.Spec.Email)
		if err != nil {
			logger.Error(err, "failed to look up user")
			return ctrl.Result{RequeueAfter: 10 * time.Second}, err
		}
		if existing != nil {
			// Record creation provenance; deletionPolicy controls eventual deletion.
			user.Status.GrafanaID = existing.ID
			user.Status.CreatedByOperator = false
			if err := persistUserOrigin(ctx, r.Client, &user, userOriginAdopted); err != nil {
				return ctrl.Result{}, err
			}
			logger.Info("adopted existing global user", "email", user.Spec.Email, "id", existing.ID)
		} else {
			bootstrapID, bootstrapRole, err := r.resolveCreationOrganizations(ctx, &user)
			if err == errUserOrganizationsNotReady {
				for _, condition := range user.Status.Conditions {
					if user.Status.Phase == PhasePending && condition.Type == "Ready" && condition.Reason == "OrgsNotReady" && condition.Message == err.Error() {
						return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
					}
				}
				user.Status.Phase = PhasePending
				SetCondition(&user.Status.Conditions, "Ready", metav1.ConditionFalse, "OrgsNotReady", err.Error())
				if err := updateManagedStatus(ctx, r.Client, &user); err != nil {
					return ctrl.Result{}, err
				}
				return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
			}
			if err != nil {
				return ctrl.Result{}, err
			}
			if err := r.GrafanaClient.ValidateUserCreationSettings(ctx, bootstrapRole); err != nil {
				return ctrl.Result{}, err
			}
			login := user.Spec.Login
			if login == "" {
				login = user.Spec.Email
			}
			// Use the supplied password, or generate a random, undisclosed one. The
			// generated value is never logged or persisted; it stays empty in the
			// spec so it does not affect the drift hash.
			password := user.Spec.Password
			if password == "" {
				password, err = GenerateRandomPassword()
				if err != nil {
					return ctrl.Result{}, err
				}
			}
			if err := persistUserOrigin(ctx, r.Client, &user, userOriginPending); err != nil {
				return ctrl.Result{}, err
			}
			userID, err := r.GrafanaClient.CreateGlobalUser(ctx, grafana.CreateUserRequest{
				OrgID:    bootstrapID,
				Name:     user.Spec.Name,
				Email:    user.Spec.Email,
				Login:    login,
				Password: password,
			})
			if err != nil {
				logger.Error(err, "failed to create user")
				user.Status.Phase = PhaseFailed
				SetCondition(&user.Status.Conditions, "Ready", metav1.ConditionFalse, "CreateFailed", err.Error())
				_ = updateManagedStatus(ctx, r.Client, &user)
				return ctrl.Result{RequeueAfter: 30 * time.Second}, err
			}
			if userID <= 0 {
				return ctrl.Result{}, fmt.Errorf("creation returned no positive user ID; outcome requires explicit recovery")
			}
			user.Status.GrafanaID = userID
			user.Status.CreatedByOperator = true
			if err := persistUserOrigin(ctx, r.Client, &user, userOriginCreated); err != nil {
				return ctrl.Result{}, err
			}
			logger.Info("created global user", "email", user.Spec.Email, "id", userID)
		}
	}
	userID := user.Status.GrafanaID
	if err := initializeUserOrigin(ctx, r.Client, &user); err != nil {
		return ctrl.Result{}, err
	}

	if user.Status.CreatedByOperator && len(user.Spec.Orgs) > 0 {
		if _, _, err := r.resolveCreationOrganizations(ctx, &user); err != nil {
			if err == errUserOrganizationsNotReady {
				return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
			}
			return ctrl.Result{}, err
		}
	}
	if err := checkpointManagedTarget(ctx, r.Client, &user); err != nil {
		return ctrl.Result{}, err
	}

	if !user.Spec.IsGrafanaAdmin {
		// Revoke an undesired server-admin flag before membership changes.
		if err := r.GrafanaClient.SetUserGrafanaAdmin(ctx, userID, user.Spec.IsGrafanaAdmin); err != nil {
			logger.Error(err, "failed to set grafana admin flag")
			user.Status.Phase = PhaseFailed
			SetCondition(&user.Status.Conditions, "Ready", metav1.ConditionFalse, "AdminFlagFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &user)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}

	}

	// 3. Sync organization memberships.
	managed, allReady, err := r.syncMemberships(ctx, &user, userID)
	if err != nil {
		logger.Error(err, "failed to sync org memberships")
		user.Status.ManagedOrgRefs = unionRefs(user.Status.ManagedOrgRefs, managed)
		user.Status.Phase = PhaseFailed
		SetCondition(&user.Status.Conditions, "Ready", metav1.ConditionFalse, "MembershipSyncFailed", err.Error())
		_ = updateManagedStatus(ctx, r.Client, &user)
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}
	user.Status.ManagedOrgRefs = managed

	if !allReady {
		// Some referenced organizations are not synced yet; the ready ones have
		// been applied. Requeue to finish once the rest are available.
		user.Status.Phase = PhasePending
		SetCondition(&user.Status.Conditions, "Ready", metav1.ConditionFalse, "OrgsNotReady", "waiting for referenced organizations to be ready")
		if err := updateManagedStatus(ctx, r.Client, &user); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	if err := r.restrictCreatedUserMemberships(ctx, &user); err != nil {
		user.Status.Phase = PhaseFailed
		SetCondition(&user.Status.Conditions, "Ready", metav1.ConditionFalse, "MembershipRestrictionFailed", err.Error())
		_ = updateManagedStatus(ctx, r.Client, &user)
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}
	// Only grant server-administrator privilege after membership reconciliation.
	if user.Spec.IsGrafanaAdmin {
		if err := r.GrafanaClient.SetUserGrafanaAdmin(ctx, userID, true); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Update status
	user.Status.LastSyncedHash = hash
	user.Status.Phase = PhaseSynced
	SetCondition(&user.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("User %q synced", user.Spec.Email))
	if err := updateManagedStatus(ctx, r.Client, &user); err != nil {
		return ctrl.Result{}, err
	}

	return recordDriftSync(ctx, r.Client, &user)
}

// finalize deletes the declared global identity, whether adopted or created.
// Acknowledged Retain is handled before this method is reached.
func (r *GrafanaUserReconciler) finalize(ctx context.Context, user *grafanav1alpha1.GrafanaUser) error {
	if user.Status.GrafanaID == 0 {
		return nil
	}
	return r.GrafanaClient.DeleteGlobalUser(ctx, user.Status.GrafanaID)
}

// syncMemberships brings the user's org memberships in line with the spec. It
// returns the set of org refs the operator now manages, and whether every
// desired org was ready (resolvable and synced). Not-ready orgs are skipped and
// reported via allReady=false so the caller can requeue.
func (r *GrafanaUserReconciler) syncMemberships(ctx context.Context, user *grafanav1alpha1.GrafanaUser, userID int64) (managed []string, allReady bool, err error) {
	logger := log.FromContext(ctx)
	allReady = true
	if user.Status.ManagedOrgIDs == nil {
		user.Status.ManagedOrgIDs = map[string]int64{}
	}

	desired := make(map[string]string, len(user.Spec.Orgs)) // orgRef -> role
	for _, m := range user.Spec.Orgs {
		role := m.Role
		if role == "" {
			role = "Viewer"
		}
		desired[m.OrganizationRef] = role
	}

	// Add or update memberships for each desired org.
	for ref, role := range desired {
		orgID, ready, err := r.resolveOrgID(ctx, ref, user.Namespace)
		if err != nil {
			return managed, false, err
		}
		if !ready {
			logger.Info("waiting for organization", "orgRef", ref)
			allReady = false
			if user.Status.ManagedOrgIDs[ref] > 0 {
				managed = append(managed, ref)
			}
			continue
		}
		if previous := user.Status.ManagedOrgIDs[ref]; previous > 0 && previous != orgID {
			return managed, false, fmt.Errorf("organization %q changed identity; revoke the previous membership before re-adding it", ref)
		}

		user.Status.ManagedOrgIDs[ref] = orgID
		managed = append(managed, ref)
		user.Status.ManagedOrgRefs = unionRefs(user.Status.ManagedOrgRefs, []string{ref})
		if err := updateManagedStatus(ctx, r.Client, user); err != nil {
			return managed, false, err
		}
		if err := r.ensureMembership(ctx, orgID, userID, user.Spec.Email, role); err != nil {
			return managed, false, err
		}
	}

	// Remove the user from orgs the operator previously managed but that are no
	// longer desired. Memberships added elsewhere (default org, SSO) are untouched
	// because they were never recorded in ManagedOrgRefs.
	for _, ref := range user.Status.ManagedOrgRefs {
		if _, stillDesired := desired[ref]; stillDesired {
			continue
		}
		orgID := user.Status.ManagedOrgIDs[ref]
		ready := orgID > 0
		var err error
		if !ready {
			orgID, ready, err = r.resolveOrgID(ctx, ref, user.Namespace)
		}
		if err != nil {
			return managed, false, err
		}
		if !ready {
			return managed, false, fmt.Errorf("cannot confirm removal from organization %q", ref)
		}
		if err := r.GrafanaClient.RemoveUserFromOrg(ctx, orgID, userID); err != nil {
			return managed, false, err
		}
		delete(user.Status.ManagedOrgIDs, ref)
		remaining := []string{}
		for _, old := range user.Status.ManagedOrgRefs {
			if old != ref {
				remaining = append(remaining, old)
			}
		}
		user.Status.ManagedOrgRefs = remaining
		if err := updateManagedStatus(ctx, r.Client, user); err != nil {
			return managed, false, err
		}
		logger.Info("removed user from org", "email", user.Spec.Email, "orgRef", ref)
	}

	return managed, allReady, nil
}

// ensureMembership makes the user a member of the org with the given role,
// adding them or correcting their role as needed.
func (r *GrafanaUserReconciler) ensureMembership(ctx context.Context, orgID, userID int64, email, role string) error {
	orgUsers, err := r.GrafanaClient.GetOrgUsers(ctx, orgID)
	if err != nil {
		return err
	}
	for _, ou := range orgUsers {
		if ou.UserID == userID {
			if ou.Role != role {
				return r.GrafanaClient.UpdateOrgUserRole(ctx, orgID, userID, role)
			}
			return nil
		}
	}
	return r.GrafanaClient.AddUserToOrg(ctx, orgID, email, role)
}

// resolveOrgID looks up a GrafanaOrganization CR by ref and returns its Grafana
// org ID. ready is false when the org CR is missing or not yet synced.
func (r *GrafanaUserReconciler) resolveOrgID(ctx context.Context, ref, namespace string) (orgID int64, ready bool, err error) {
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: ref, Namespace: namespace}, &orgCR); err != nil {
		if client.IgnoreNotFound(err) != nil {
			return 0, false, err
		}
		return 0, false, nil
	}
	if orgCR.Status.GrafanaID == 0 || orgCR.Status.Phase != PhaseSynced {
		return 0, false, nil
	}
	return orgCR.Status.GrafanaID, true, nil
}

func (r *GrafanaUserReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaUser{}).
		Complete(r)
}
