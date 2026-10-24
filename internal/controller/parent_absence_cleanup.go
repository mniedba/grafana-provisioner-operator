package controller

import (
	"context"
	"fmt"

	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// finalizeIfOriginalOrganizationAbsent handles children whose original parent
// was removed outside the operator. An authenticated global lookup must confirm
// absence; failed org-scoped requests alone cannot establish that fact.
func finalizeIfOriginalOrganizationAbsent(ctx context.Context, c client.Client, g *grafana.Client, obj client.Object, managed managementState) (bool, error) {
	if obj.GetDeletionTimestamp().IsZero() || managed.orgID <= 0 {
		return false, nil
	}
	parent, err := g.GetOrganizationByID(ctx, managed.orgID)
	if err != nil {
		return false, fmt.Errorf("confirm original organization before finalization: %w", err)
	}
	if parent != nil {
		if parent.ID != managed.orgID {
			return false, fmt.Errorf("organization lookup returned a different identity")
		}
		return false, nil
	}
	obj.SetFinalizers(RemoveFinalizer(obj.GetFinalizers(), FinalizerName))
	if err := c.Update(ctx, obj); err != nil {
		return false, err
	}
	if err := managed.release(ctx, c); err != nil {
		return false, err
	}
	return true, nil
}
