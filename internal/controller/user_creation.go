package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const userOriginPending = "creation-pending"
const userOriginCreated = "created"
const userOriginAdopted = "adopted"

var errUserOrganizationsNotReady = errors.New("all declared organizations must be ready before creating a user")

// persistUserOrigin checkpoints positive creation provenance and the returned
// identity atomically. Pending outcomes never authorize adoption or exact cleanup.
func persistUserOrigin(ctx context.Context, c client.Client, user *api.GrafanaUser, origin string) error {
	var b managementBinding
	if err := json.Unmarshal([]byte(user.Annotations[managementAnnotation]), &b); err != nil {
		return err
	}
	if origin == userOriginCreated && (b.UserOrigin != userOriginPending || user.Status.GrafanaID <= 0) {
		return fmt.Errorf("missing positive user creation outcome")
	}
	if origin == userOriginPending && (b.UserOrigin != "" || b.ResourceID != 0) {
		return fmt.Errorf("user creation already attempted or target already bound")
	}
	if origin == userOriginAdopted && b.UserOrigin == userOriginPending {
		return fmt.Errorf("ambiguous creation cannot become adoption")
	}
	if b.ResourceID != 0 && b.ResourceID != user.Status.GrafanaID {
		return fmt.Errorf("user identity differs from bound target")
	}
	if user.Status.GrafanaID > 0 {
		if err := claimPhysicalTarget(ctx, c, user, &b, user.Status.GrafanaID, ""); err != nil {
			return err
		}
		b.ResourceID = user.Status.GrafanaID
	}
	b.UserOrigin = origin
	user.Status.CreatedByOperator = origin == userOriginCreated
	return persistTargetBinding(ctx, c, user, b)
}

func (r *GrafanaUserReconciler) resolveCreationOrganizations(ctx context.Context, user *api.GrafanaUser) (int64, string, error) {
	var firstID int64
	firstRole := "None"
	seen := map[int64]string{}
	for _, membership := range user.Spec.Orgs {
		role := membership.Role
		if role == "" {
			role = "Viewer"
		}
		if role != "Viewer" && role != "Editor" && role != "Admin" {
			return 0, "", fmt.Errorf("invalid declared organization role")
		}
		id, ready, err := r.resolveOrgID(ctx, membership.OrganizationRef, user.Namespace)
		if err != nil {
			return 0, "", err
		}
		if !ready {
			return 0, "", errUserOrganizationsNotReady
		}
		if previous, ok := seen[id]; ok && previous != role {
			return 0, "", fmt.Errorf("declared organization aliases have conflicting roles")
		}
		seen[id] = role
		if firstID == 0 {
			firstID, firstRole = id, role
		}
	}
	return firstID, firstRole, nil
}

func (r *GrafanaUserReconciler) restrictCreatedUserMemberships(ctx context.Context, user *api.GrafanaUser) error {
	var binding managementBinding
	if err := json.Unmarshal([]byte(user.Annotations[managementAnnotation]), &binding); err != nil {
		return err
	}
	if binding.UserOrigin != userOriginCreated {
		return nil
	}
	allowed := map[int64]bool{}
	for _, membership := range user.Spec.Orgs {
		id := user.Status.ManagedOrgIDs[membership.OrganizationRef]
		if id <= 0 {
			return fmt.Errorf("declared organization membership is not confirmed")
		}
		allowed[id] = true
	}
	orgs, err := r.GrafanaClient.GetUserOrganizations(ctx, user.Status.GrafanaID)
	if err != nil {
		return err
	}
	for _, org := range orgs {
		if !allowed[org.OrgID] {
			if err := r.GrafanaClient.RemoveUserFromOrg(ctx, org.OrgID, user.Status.GrafanaID); err != nil {
				return err
			}
		}
	}
	return nil
}

func initializeUserOrigin(ctx context.Context, c client.Client, user *api.GrafanaUser) error {
	var b managementBinding
	if err := json.Unmarshal([]byte(user.Annotations[managementAnnotation]), &b); err != nil {
		return err
	}
	if b.UserOrigin == "" {
		return persistUserOrigin(ctx, c, user, userOriginAdopted)
	}
	user.Status.CreatedByOperator = b.UserOrigin == userOriginCreated
	return nil
}
