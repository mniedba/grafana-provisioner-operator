package controller

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const driftInterval = 5 * time.Minute
const lastDriftSyncAnnotation = "grafana.provisioner.io/last-successful-sync"

var errNumericTargetMissing = errors.New("bound Grafana target is missing; detach and redeclare before recreating it")

// checkDriftTarget checks the original physical target before every mutation.
// A lookup error never means absent. A same-UID/different-ID replacement is not adopted.
func checkDriftTarget(ctx context.Context, g *grafana.Client, obj client.Object, b managementBinding) (bool, error) {
	id, uid := managedIdentifiers(obj)
	check := func(remoteID int64, remoteUID string) (bool, error) {
		if (id != 0 && remoteID != id) || (uid != "" && remoteUID != uid) {
			return false, fmt.Errorf("remote resource identity differs from bound target; refusing drift repair")
		}
		return false, nil
	}
	switch obj.(type) {
	case *api.GrafanaOrganization:
		if id == 0 {
			return false, nil
		}
		v, err := g.GetOrganizationByID(ctx, id)
		if err != nil {
			return false, err
		}
		if v == nil {
			return false, errNumericTargetMissing
		}
		return check(v.ID, "")
	case *api.GrafanaUser:
		if id == 0 {
			return false, nil
		}
		v, err := g.GetGlobalUserByID(ctx, id)
		if err != nil {
			return false, err
		}
		if v == nil {
			return false, errNumericTargetMissing
		}
		return check(v.ID, "")
	case *api.GrafanaTeam:
		if id == 0 {
			return false, nil
		}
		v, err := g.GetTeamByID(ctx, b.OrgID, id)
		if err != nil {
			return false, err
		}
		if v == nil {
			return false, errNumericTargetMissing
		}
		return check(v.ID, "")
	case *api.GrafanaDatasource:
		if uid == "" {
			return false, nil
		}
		v, err := g.GetDatasourceByUID(ctx, b.OrgID, uid)
		if err != nil {
			return false, err
		}
		if v == nil {
			return true, nil
		}
		return check(v.ID, v.UID)
	case *api.GrafanaDashboardFolder:
		if uid == "" {
			return false, nil
		}
		v, err := g.GetFolderByUID(ctx, b.OrgID, uid)
		if err != nil {
			return false, err
		}
		if v == nil {
			return true, nil
		}
		return check(v.ID, v.UID)
	case *api.GrafanaDashboard:
		if uid == "" {
			return false, nil
		}
		v, err := g.GetDashboardByUID(ctx, b.OrgID, uid)
		if err != nil {
			return false, err
		}
		if v == nil {
			return true, nil
		}
		remoteID, ok := v.Dashboard["id"].(float64)
		remoteUID, uidOK := v.Dashboard["uid"].(string)
		if !ok || !uidOK {
			return false, fmt.Errorf("invalid dashboard identity response")
		}
		return check(int64(remoteID), remoteUID)
	case *api.GrafanaAlertRule:
		if uid == "" {
			return false, nil
		}
		v, err := g.GetAlertRuleByUID(ctx, b.OrgID, uid)
		if err != nil {
			return false, err
		}
		if v == nil {
			rule := obj.(*api.GrafanaAlertRule)
			replacement, err := g.FindAlertRule(ctx, b.OrgID, rule.Spec.Title, b.FolderUID, rule.Spec.RuleGroup)
			if err != nil {
				return false, err
			}
			if replacement != "" {
				return false, fmt.Errorf("alert rule identity now matches another target; refusing recreation")
			}
			return true, nil
		}
		return check(0, v.UID)
	case *api.GrafanaContactPoint:
		if uid == "" {
			return false, nil
		}
		values, err := g.GetContactPoints(ctx, b.OrgID)
		if err != nil {
			return false, err
		}
		for _, v := range values {
			if v.UID == uid {
				return false, nil
			}
		}
		cp := obj.(*api.GrafanaContactPoint)
		for _, v := range values {
			if v.Name == cp.Spec.Name {
				return false, fmt.Errorf("contact point name now matches another target; refusing recreation")
			}
		}
		return true, nil
	}
	return false, nil
}

func missingNumericTarget(ctx context.Context, c client.Client, obj client.Object) (ctrl.Result, error) {
	before := obj.DeepCopyObject()
	setMissing := func(conditions *[]metav1.Condition) {
		for _, condition := range *conditions {
			if condition.Type == "Ready" && condition.Status == metav1.ConditionFalse && condition.Reason == "MissingTarget" && condition.Message == errNumericTargetMissing.Error() {
				return
			}
		}
		SetCondition(conditions, "Ready", metav1.ConditionFalse, "MissingTarget", errNumericTargetMissing.Error())
	}
	switch v := obj.(type) {
	case *api.GrafanaOrganization:
		v.Status.Phase = PhaseFailed
		setMissing(&v.Status.Conditions)
	case *api.GrafanaUser:
		v.Status.Phase = PhaseFailed
		setMissing(&v.Status.Conditions)
	case *api.GrafanaTeam:
		v.Status.Phase = PhaseFailed
		setMissing(&v.Status.Conditions)
	case *api.GrafanaDashboardFolder:
		v.Status.Phase = PhaseFailed
		setMissing(&v.Status.Conditions)
	}
	if reflect.DeepEqual(before, obj) {
		return ctrl.Result{RequeueAfter: driftInterval}, nil
	}
	if err := updateManagedStatus(ctx, c, obj); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: driftInterval}, nil
}

func driftDue(obj client.Object) bool {
	t, err := time.Parse(time.RFC3339Nano, obj.GetAnnotations()[lastDriftSyncAnnotation])
	return err != nil || time.Since(t) >= driftInterval || time.Until(t) > driftInterval
}

func driftResult(obj client.Object) ctrl.Result {
	t, err := time.Parse(time.RFC3339Nano, obj.GetAnnotations()[lastDriftSyncAnnotation])
	if err != nil {
		return ctrl.Result{RequeueAfter: driftInterval}
	}
	wait := time.Until(t.Add(driftInterval))
	if wait <= 0 || wait > driftInterval {
		wait = driftInterval
	}
	return ctrl.Result{RequeueAfter: wait}
}

func recordDriftSync(ctx context.Context, c client.Client, obj client.Object) (ctrl.Result, error) {
	before := obj.DeepCopyObject().(client.Object)
	a := obj.GetAnnotations()
	if a == nil {
		a = map[string]string{}
	}
	a[lastDriftSyncAnnotation] = time.Now().UTC().Format(time.RFC3339Nano)
	obj.SetAnnotations(a)
	if err := c.Patch(ctx, obj, client.MergeFrom(before)); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: driftInterval}, nil
}

func configMapReferences(ctx context.Context, c client.Client, obj client.Object, dashboards bool) []reconcile.Request {
	if _, ok := obj.(*corev1.ConfigMap); !ok {
		return nil
	}
	var requests []reconcile.Request
	if dashboards {
		var list api.GrafanaDashboardList
		if err := c.List(ctx, &list, client.InNamespace(obj.GetNamespace())); err != nil {
			return nil
		}
		for i := range list.Items {
			item := &list.Items[i]
			if item.Spec.ConfigMapRef != nil && item.Spec.JSONModel == nil && item.Spec.ConfigMapRef.Name == obj.GetName() {
				requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(item)})
			}
		}
	} else {
		var list api.GrafanaAlertRuleList
		if err := c.List(ctx, &list, client.InNamespace(obj.GetNamespace())); err != nil {
			return nil
		}
		for i := range list.Items {
			item := &list.Items[i]
			if item.Spec.ConfigMapRef != nil && len(item.Spec.Data) == 0 && item.Spec.ConfigMapRef.Name == obj.GetName() {
				requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(item)})
			}
		}
	}
	return requests
}
