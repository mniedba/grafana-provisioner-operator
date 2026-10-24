package controller

import (
	"context"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

// GrafanaDashboardFolderReconciler reconciles a GrafanaDashboardFolder object
type GrafanaDashboardFolderReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *grafana.Client
}

// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadashboardfolders,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadashboardfolders/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanadashboardfolders/finalizers,verbs=update
// +kubebuilder:rbac:groups=grafana.provisioner.io,resources=grafanateams,verbs=get;list;watch

func (r *GrafanaDashboardFolderReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var folder grafanav1alpha1.GrafanaDashboardFolder
	if err := r.Get(ctx, req.NamespacedName, &folder); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	managed, err := prepareManagement(ctx, r.Client, r.GrafanaClient, &folder, "GrafanaDashboardFolder")
	if err != nil {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, err
	}
	if managed.done {
		return ctrl.Result{}, nil
	}

	// Preserve the original parent even when adopting an existing nested folder.
	// Retain has already completed above and does not need a reachable Grafana.
	if folder.Status.GrafanaUID != "" {
		current, err := r.GrafanaClient.GetFolderByUID(ctx, managed.orgID, folder.Status.GrafanaUID)
		if err != nil {
			return ctrl.Result{RequeueAfter: driftInterval}, err
		}
		if current != nil {
			if current.UID != folder.Status.GrafanaUID || (folder.Status.GrafanaID != 0 && current.ID != folder.Status.GrafanaID) {
				return ctrl.Result{}, fmt.Errorf("folder identity differs from bound target")
			}
			if managed.binding.ParentRecorded && current.ParentUID != managed.binding.ResourceParentUID {
				return ctrl.Result{}, fmt.Errorf("folder parent changed; detach before moving management")
			}
			if !managed.binding.ParentRecorded {
				if err := checkpointManagedFolderParent(ctx, r.Client, &folder, current.ParentUID); err != nil {
					return ctrl.Result{}, err
				}
				managed.binding.ParentRecorded = true
				managed.binding.ResourceParentUID = current.ParentUID
			}
		} else if folder.DeletionTimestamp.IsZero() && (folder.Spec.UID != "" || !managed.binding.ParentRecorded || managed.binding.ResourceParentUID != "") {
			return missingNumericTarget(ctx, r.Client, &folder)
		}
	}

	// Handle deletion
	if !folder.DeletionTimestamp.IsZero() {
		if ContainsFinalizer(folder.Finalizers, FinalizerName) {
			if folder.Status.GrafanaUID != "" {
				if managed.orgID > 0 {
					if !folder.Spec.AllowCascadeDelete {
						if err := r.GrafanaClient.RequireEmptyFolder(ctx, managed.orgID, folder.Status.GrafanaUID); err != nil {
							return ctrl.Result{RequeueAfter: 10 * time.Second}, err
						}
					}
					if err := r.GrafanaClient.DeleteFolder(ctx, managed.orgID, folder.Status.GrafanaUID, folder.Spec.AllowCascadeDelete); err != nil {
						logger.Error(err, "failed to delete folder from Grafana")
						return ctrl.Result{RequeueAfter: 10 * time.Second}, err
					}
				}
			}
			folder.Finalizers = RemoveFinalizer(folder.Finalizers, FinalizerName)
			if err := r.Update(ctx, &folder); err != nil {
				return ctrl.Result{}, err
			}
			if err := managed.release(ctx, r.Client); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Ensure finalizer
	if !ContainsFinalizer(folder.Finalizers, FinalizerName) {
		folder.Finalizers = AddFinalizer(folder.Finalizers, FinalizerName)
		if err := r.Update(ctx, &folder); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Check dependency: organization must exist
	var orgCR grafanav1alpha1.GrafanaOrganization
	if err := r.Get(ctx, types.NamespacedName{Name: folder.Spec.OrganizationRef, Namespace: folder.Namespace}, &orgCR); err != nil {
		logger.Info("waiting for organization", "orgRef", folder.Spec.OrganizationRef)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if orgCR.Status.GrafanaID == 0 || orgCR.Status.Phase != PhaseSynced {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	orgID := managed.orgID

	// Compute hash
	hash, err := ComputeHash(folder.Spec)
	if err != nil {
		return ctrl.Result{}, err
	}
	if folder.Status.LastSyncedHash == hash && folder.Status.Phase == PhaseSynced && !driftDue(&folder) {
		return driftResult(&folder), nil
	}
	repairMissing, driftErr := checkDriftTarget(ctx, r.GrafanaClient, &folder, managed.binding)
	if driftErr == errNumericTargetMissing {
		return missingNumericTarget(ctx, r.Client, &folder)
	}
	if driftErr != nil {
		return ctrl.Result{RequeueAfter: driftInterval}, driftErr
	}
	if repairMissing {
		if folder.Spec.UID != "" || !managed.binding.ParentRecorded || managed.binding.ResourceParentUID != "" {
			return missingNumericTarget(ctx, r.Client, &folder)
		}
		if err := resetMissingManagedTarget(ctx, r.Client, &folder); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Adopt an unambiguous title match; assign a deterministic UID when creating.
	if repairMissing {
		created, err := r.GrafanaClient.CreateFolder(ctx, orgID, folder.Spec.Title, folder.Status.GrafanaUID)
		if err != nil {
			return ctrl.Result{}, err
		}
		if created.UID != folder.Status.GrafanaUID {
			return ctrl.Result{}, fmt.Errorf("recreated folder UID differs from reserved target")
		}
		folder.Status.GrafanaID = created.ID
	} else if folder.Status.GrafanaUID == "" {
		ownedUID := OwnedResourceUID(folder.Namespace, string(folder.UID))
		existing, err := r.GrafanaClient.ResolveFolder(ctx, orgID, folder.Spec.Title, folder.Spec.ParentPath, folder.Spec.UID)
		if err != nil {
			return ctrl.Result{RequeueAfter: 10 * time.Second}, err
		}
		if len(folder.Spec.ParentPath) > 0 && existing == nil {
			return ctrl.Result{RequeueAfter: 10 * time.Second}, fmt.Errorf("folder does not exist at parentPath; create the nested folder in Grafana before declaring it")
		}
		if (folder.Spec.UID != "" || len(folder.Spec.ParentPath) > 0) && existing == nil {
			return missingNumericTarget(ctx, r.Client, &folder)
		}
		if existing != nil {
			if folder.Spec.UID != "" && (existing.UID != folder.Spec.UID || existing.Title != folder.Spec.Title) {
				return ctrl.Result{}, fmt.Errorf("explicit folder UID does not match the declared title")
			}
			folder.Status.GrafanaID = existing.ID
			folder.Status.GrafanaUID = existing.UID
			if err := checkpointManagedFolderParent(ctx, r.Client, &folder, existing.ParentUID); err != nil {
				return ctrl.Result{}, err
			}
			if err := checkpointManagedTarget(ctx, r.Client, &folder); err != nil {
				return ctrl.Result{}, err
			}
			logger.Info("adopted existing folder", "title", folder.Spec.Title, "uid", existing.UID)
		} else {
			if err := checkpointManagedFolderParent(ctx, r.Client, &folder, ""); err != nil {
				return ctrl.Result{}, err
			}
			if err := reserveManagedUID(ctx, r.Client, &folder, ownedUID); err != nil {
				return ctrl.Result{}, err
			}
			created, err := r.GrafanaClient.CreateFolder(ctx, orgID, folder.Spec.Title, ownedUID)
			if err != nil {
				logger.Error(err, "failed to create folder")
				folder.Status.Phase = PhaseFailed
				SetCondition(&folder.Status.Conditions, "Ready", metav1.ConditionFalse, "CreateFailed", err.Error())
				_ = updateManagedStatus(ctx, r.Client, &folder)
				return ctrl.Result{RequeueAfter: 30 * time.Second}, err
			}
			folder.Status.GrafanaID = created.ID
			folder.Status.GrafanaUID = created.UID
			logger.Info("created folder", "title", folder.Spec.Title, "uid", created.UID)
		}
	} else {
		if err := r.GrafanaClient.UpdateFolder(ctx, orgID, folder.Status.GrafanaUID, folder.Spec.Title); err != nil {
			logger.Error(err, "failed to update folder")
			folder.Status.Phase = PhaseFailed
			SetCondition(&folder.Status.Conditions, "Ready", metav1.ConditionFalse, "UpdateFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &folder)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
	}

	// Apply the folder permission list, but only when the spec actually declares
	// one. The three cases are distinct:
	//
	//   spec.permissions unset      → leave Grafana's permissions alone. A folder
	//                                 the operator just created still carries the
	//                                 default Viewer/Editor role permissions, and a
	//                                 folder the operator never managed keeps
	//                                 whatever was set for it in the Grafana UI.
	//   spec.permissions: []        → clear every entry (admins only).
	//   spec.permissions: [entries] → replace the list with those entries, which
	//                                 also cascades to dashboards in the folder.
	//
	// Writing an empty list unconditionally would silently strip the defaults off
	// every folder that declares no permissions at all, so the unset case skips the
	// API call entirely. When permissions were previously managed and have since
	// been removed from the spec, the defaults are written back explicitly —
	// posting an empty list would not restore them.
	permissionsManaged := folder.Status.PermissionsManaged
	switch {
	case folder.Spec.Permissions != nil:
		// Grantees (teams, users) must already be synced in Grafana, so a
		// not-yet-ready grantee requeues.
		items, pending, err := r.resolveFolderPermissions(ctx, &folder)
		if err != nil {
			logger.Error(err, "failed to resolve folder permissions")
			folder.Status.Phase = PhaseFailed
			SetCondition(&folder.Status.Conditions, "Ready", metav1.ConditionFalse, "PermissionsFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &folder)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
		if pending != "" {
			logger.Info("waiting for permission grantee to be ready", "folder", folder.Spec.Title, "grantee", pending)
			SetCondition(&folder.Status.Conditions, "Ready", metav1.ConditionFalse, "PermissionsPending", fmt.Sprintf("waiting for permission grantee %s", pending))
			_ = updateManagedStatus(ctx, r.Client, &folder)
			return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
		}
		logger.Info("applying folder permissions", "folder", folder.Spec.Title, "uid", folder.Status.GrafanaUID, "entries", len(items))
		if err := r.GrafanaClient.SetFolderPermissions(ctx, orgID, folder.Status.GrafanaUID, items); err != nil {
			logger.Error(err, "failed to set folder permissions")
			folder.Status.Phase = PhaseFailed
			SetCondition(&folder.Status.Conditions, "Ready", metav1.ConditionFalse, "PermissionsFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &folder)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
		permissionsManaged = true
	case folder.Status.PermissionsManaged:
		logger.Info("restoring default folder permissions", "folder", folder.Spec.Title, "uid", folder.Status.GrafanaUID)
		if err := r.GrafanaClient.SetFolderPermissions(ctx, orgID, folder.Status.GrafanaUID, grafana.DefaultFolderPermissions()); err != nil {
			logger.Error(err, "failed to restore default folder permissions")
			folder.Status.Phase = PhaseFailed
			SetCondition(&folder.Status.Conditions, "Ready", metav1.ConditionFalse, "PermissionsFailed", err.Error())
			_ = updateManagedStatus(ctx, r.Client, &folder)
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
		permissionsManaged = false
	}

	// Update status
	folder.Status.PermissionsManaged = permissionsManaged
	folder.Status.LastSyncedHash = hash
	folder.Status.Phase = PhaseSynced
	SetCondition(&folder.Status.Conditions, "Ready", metav1.ConditionTrue, "Synced", fmt.Sprintf("Folder %q synced", folder.Spec.Title))
	if err := updateManagedStatus(ctx, r.Client, &folder); err != nil {
		return ctrl.Result{}, err
	}

	return recordDriftSync(ctx, r.Client, &folder)
}

// folderPermissionLevels maps the spec's access-level names to the numeric
// permission levels used by the Grafana folder permissions API.
var folderPermissionLevels = map[string]int{
	"View":  grafana.FolderPermissionView,
	"Edit":  grafana.FolderPermissionEdit,
	"Admin": grafana.FolderPermissionAdmin,
}

// resolveFolderPermissions converts the folder's declarative permission entries
// into Grafana permission items, resolving team references to Grafana team IDs
// and user emails to Grafana user IDs. When a referenced grantee is not yet
// provisioned it returns a non-empty pending description (without error) naming
// the grantee the caller is waiting on, so the requeue is visible in the logs.
// The returned slice is non-nil (possibly empty) so callers can post it to
// restore default permissions when no entries are declared.
func (r *GrafanaDashboardFolderReconciler) resolveFolderPermissions(ctx context.Context, folder *grafanav1alpha1.GrafanaDashboardFolder) ([]grafana.FolderPermissionItem, string, error) {
	items := make([]grafana.FolderPermissionItem, 0, len(folder.Spec.Permissions))
	for _, p := range folder.Spec.Permissions {
		principals := 0
		for _, principal := range []string{p.TeamRef, p.UserEmail, p.Role} {
			if principal != "" {
				principals++
			}
		}
		if principals != 1 {
			return nil, "", fmt.Errorf("permission entry must set exactly one of teamRef, userEmail, or role")
		}
		level, ok := folderPermissionLevels[p.Level]
		if !ok {
			return nil, "", fmt.Errorf("invalid permission level %q", p.Level)
		}
		item := grafana.FolderPermissionItem{Permission: level}
		switch {
		case p.TeamRef != "":
			var team grafanav1alpha1.GrafanaTeam
			if err := r.Get(ctx, types.NamespacedName{Name: p.TeamRef, Namespace: folder.Namespace}, &team); err != nil {
				if !apierrors.IsNotFound(err) {
					return nil, "", fmt.Errorf("failed to get team %q: %w", p.TeamRef, err)
				}
				return nil, "team CR " + p.TeamRef + " (not found)", nil
			}
			if team.Status.GrafanaID == 0 || team.Status.Phase != PhaseSynced {
				return nil, "team CR " + p.TeamRef + " (not synced)", nil
			}
			item.TeamID = team.Status.GrafanaID
		case p.UserEmail != "":
			user, err := r.GrafanaClient.GetUserByEmail(ctx, p.UserEmail)
			if err != nil {
				return nil, "", err
			}
			if user == nil {
				return nil, "user " + p.UserEmail + " (not created)", nil
			}
			item.UserID = user.ID
		case p.Role != "":
			item.Role = p.Role
		default:
			return nil, "", fmt.Errorf("permission entry must set one of teamRef, userEmail, or role")
		}
		items = append(items, item)
	}
	return items, "", nil
}

func (r *GrafanaDashboardFolderReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&grafanav1alpha1.GrafanaDashboardFolder{}).
		Complete(r)
}
