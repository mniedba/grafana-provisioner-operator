package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const managementAnnotation = "grafana.provisioner.io/management"
const policyAnnotation = "grafana.provisioner.io/applied-deletion-policy"
const policyGenerationAnnotation = "grafana.provisioner.io/policy-generation"

type managementBinding struct {
	UserOrigin          string           `json:"userOrigin,omitempty"`
	ResourceParentUID   string           `json:"resourceParentUID,omitempty"`
	ParentRecorded      bool             `json:"parentRecorded,omitempty"`
	RecreatePending     bool             `json:"recreatePending,omitempty"`
	MembershipsRecorded bool             `json:"membershipsRecorded,omitempty"`
	MemberRefs          []string         `json:"memberRefs,omitempty"`
	MemberIDs           map[string]int64 `json:"memberIDs,omitempty"`
	FolderUID           string           `json:"folderUID,omitempty"`
	ResourceID          int64            `json:"resourceID,omitempty"`
	ResourceUID         string           `json:"resourceUID,omitempty"`
	Server              string           `json:"server"`
	Identity            string           `json:"identity"`
	OrgID               int64            `json:"orgID"`
	Policy              string           `json:"policy"`
	ClaimNamespace      string           `json:"claimNamespace"`
	ClaimName           string           `json:"claimName"`
	ResourceClaimName   string           `json:"resourceClaimName,omitempty"`
	Owner               string           `json:"owner"`
}
type managementState struct {
	done    bool
	orgID   int64
	binding managementBinding
}

// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch

// prepareManagement acknowledges policy in CR metadata before remote mutations.
// Claims are durable and are never stolen from another CR, including stale claims.
func prepareManagement(ctx context.Context, c client.Client, gc *grafana.Client, obj client.Object, kind string) (managementState, error) {
	var out managementState
	raw, err := json.Marshal(obj)
	if err != nil {
		return out, err
	}
	var data struct {
		Spec map[string]interface{} `json:"spec"`
	}
	if err = json.Unmarshal(raw, &data); err != nil {
		return out, err
	}
	str := func(k string) string { s, _ := data.Spec[k].(string); return s }
	policy := str("deletionPolicy")
	if policy == "" {
		policy = "Delete"
	}
	if policy != "Delete" && policy != "Retain" {
		return out, fmt.Errorf("invalid deletionPolicy")
	}
	a := obj.GetAnnotations()
	if a == nil {
		a = map[string]string{}
	}
	var b managementBinding
	if encoded := a[managementAnnotation]; encoded != "" {
		if err = json.Unmarshal([]byte(encoded), &b); err != nil {
			return out, fmt.Errorf("invalid management binding; refusing mutation")
		}
	}
	if b.Owner != "" && b.Owner != string(obj.GetUID()) {
		return out, fmt.Errorf("management binding belongs to a different CR incarnation")
	}
	out.binding = b
	out.orgID = b.OrgID
	if !obj.GetDeletionTimestamp().IsZero() && b.Policy == "Retain" {

		obj.SetFinalizers(RemoveFinalizer(obj.GetFinalizers(), FinalizerName))
		if err = c.Update(ctx, obj); err != nil {
			return out, err
		}
		if err = out.release(ctx, c); err != nil {
			return out, err
		}
		out.done = true
		return out, nil
	}
	if !obj.GetDeletionTimestamp().IsZero() && policy == "Retain" && b.Policy != "Retain" {
		return out, fmt.Errorf("Retain was not acknowledged before deletion; refusing destructive cleanup")
	}
	// Retain only removes destructive authority. A bound CR must be able to
	// acknowledge it even when its former server or dependencies are unavailable.
	if obj.GetDeletionTimestamp().IsZero() && policy == "Retain" && b.ClaimName != "" {
		b.Policy = "Retain"
		encoded, _ := json.Marshal(b)
		generation := strconv.FormatInt(obj.GetGeneration(), 10)
		if a[managementAnnotation] != string(encoded) || a[policyAnnotation] != "Retain" || a[policyGenerationAnnotation] != generation {
			a[managementAnnotation] = string(encoded)
			a[policyAnnotation] = "Retain"
			a[policyGenerationAnnotation] = generation
			obj.SetAnnotations(a)
			if err = c.Update(ctx, obj); err != nil {
				return out, err
			}
			if err = restoreManagedIdentifiers(obj, b); err != nil {
				return out, err
			}
		}
		out.binding = b
	}
	if err = restoreManagedIdentifiers(obj, b); err != nil {
		return out, err
	}
	// Identity fields cannot be changed after binding. Detach and create a new CR to retarget.
	identityFields := []string{kind, str("name"), str("title"), str("email"), str("organizationRef"), str("folderRef"), str("ruleGroup"), str("uid")}
	var folderParentPath []string
	if folder, ok := obj.(*grafanav1alpha1.GrafanaDashboardFolder); ok && folder.Spec.ParentPath != nil {
		folderParentPath = folder.Spec.ParentPath
		pathJSON, _ := json.Marshal(folderParentPath)
		identityFields = append(identityFields, string(pathJSON))
	}
	identityBytes, _ := json.Marshal(identityFields)
	identity := string(identityBytes)
	if b.Identity != "" && (b.Identity != identity || b.Server != gc.Target()) {
		return out, fmt.Errorf("managed target is immutable; detach before retargeting")
	}
	orgID := b.OrgID
	if str("organizationRef") != "" && orgID == 0 {
		var org grafanav1alpha1.GrafanaOrganization
		if err = c.Get(ctx, types.NamespacedName{Namespace: obj.GetNamespace(), Name: str("organizationRef")}, &org); err != nil {
			return out, fmt.Errorf("resolve management organization: %w", err)
		}
		if org.Status.GrafanaID <= 0 || org.Status.Phase != PhaseSynced {
			return out, fmt.Errorf("management organization not ready")
		}
		orgID = org.Status.GrafanaID
	}
	if b.OrgID > 0 && obj.GetDeletionTimestamp().IsZero() {
		var org grafanav1alpha1.GrafanaOrganization
		if err = c.Get(ctx, types.NamespacedName{Namespace: obj.GetNamespace(), Name: str("organizationRef")}, &org); err != nil {
			return out, err
		}
		if org.Status.GrafanaID != b.OrgID {
			return out, fmt.Errorf("organization identity changed; refusing retarget")
		}
	}
	logical := str("name")
	if logical == "" {
		logical = str("title")
	}
	if kind == "GrafanaUser" {
		logical = strings.ToLower(str("email"))
	}
	if kind == "GrafanaDashboardFolder" && str("uid") != "" {
		logical = "uid:" + str("uid")
	}
	if folderParentPath != nil {
		logicalJSON, _ := json.Marshal([]interface{}{logical, folderParentPath})
		logical = string(logicalJSON)
	}
	if kind == "GrafanaNotificationPolicy" {
		logical = "singleton"
	}
	folderUID := b.FolderUID
	// Folder names are part of dashboard/rule identity; resolve the actual UID, not an alias CR name.
	if str("folderRef") != "" && (b.ClaimName == "" || obj.GetDeletionTimestamp().IsZero()) {
		var folder grafanav1alpha1.GrafanaDashboardFolder
		if err = c.Get(ctx, types.NamespacedName{Namespace: obj.GetNamespace(), Name: str("folderRef")}, &folder); err != nil {
			return out, err
		}
		if folder.Status.GrafanaUID == "" || folder.Status.Phase != PhaseSynced {
			return out, fmt.Errorf("management folder not ready")
		}
		var folderOrg grafanav1alpha1.GrafanaOrganization
		if err = c.Get(ctx, types.NamespacedName{Namespace: obj.GetNamespace(), Name: folder.Spec.OrganizationRef}, &folderOrg); err != nil {
			return out, err
		}
		if folderOrg.Status.GrafanaID != orgID {
			return out, fmt.Errorf("folder belongs to another organization")
		}
		if b.FolderUID != "" && b.FolderUID != folder.Status.GrafanaUID {
			return out, fmt.Errorf("folder identity changed; refusing retarget")
		}
		folderUID = folder.Status.GrafanaUID
		logical = folder.Status.GrafanaUID + "/" + str("ruleGroup") + "/" + logical
	}
	if b.ClaimName == "" {
		ns := os.Getenv("POD_NAMESPACE")
		if ns == "" {
			ns = "default"
		}
		sum := sha256.Sum256([]byte(gc.Target() + "\x00" + kind + "\x00" + strconv.FormatInt(orgID, 10) + "\x00" + logical))
		b = managementBinding{FolderUID: folderUID, Server: gc.Target(), Identity: identity, OrgID: orgID, Policy: policy, ClaimNamespace: ns, ClaimName: "grafana-claim-" + hex.EncodeToString(sum[:20]), Owner: string(obj.GetUID())}
		if b.Owner == "" {
			return out, fmt.Errorf("CR UID is required for management")
		}
	}
	var claim corev1.ConfigMap
	key := types.NamespacedName{Namespace: b.ClaimNamespace, Name: b.ClaimName}
	err = c.Get(ctx, key, &claim)
	if apierrors.IsNotFound(err) {
		claim = corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: key.Namespace, Name: key.Name}, Data: map[string]string{"owner": b.Owner, "kind": kind, "namespace": obj.GetNamespace(), "name": obj.GetName()}}
		if err = c.Create(ctx, &claim); err != nil {
			return out, fmt.Errorf("claim target: %w", err)
		}
	} else if err != nil {
		return out, err
	}
	if claim.Data["owner"] != b.Owner {
		return out, fmt.Errorf("Grafana target is already claimed by another CR; explicit handoff required")
	}
	// Legacy status is not proof that an identifier belongs to this target.
	// Verify the declared identity before recording it in the new binding.
	var migrationErr error
	id, uid := managedIdentifiers(obj)
	if b.ResourceID == 0 && b.ResourceUID == "" && (id != 0 || uid != "") {
		probe := obj.DeepCopyObject().(client.Object)
		setManagedIdentifiers(probe, 0, "")
		migrationErr = recoverForDeletion(ctx, gc, probe, b)
		if migrationErr == nil {
			foundID, foundUID := managedIdentifiers(probe)
			if (uid != "" && foundUID != uid) || (uid == "" && id != foundID) || (id != 0 && foundID != 0 && id != foundID) {
				migrationErr = fmt.Errorf("legacy status does not match the declared Grafana target; refusing migration")
			}
		}
		if migrationErr != nil && policy != "Retain" {
			return out, migrationErr
		}
		if migrationErr == nil {
			b.ResourceID, b.ResourceUID = id, uid
		}
	}
	if migrationErr == nil {
		if err = claimPhysicalTarget(ctx, c, obj, &b, b.ResourceID, b.ResourceUID); err != nil {
			return out, err
		}
	}
	if obj.GetDeletionTimestamp().IsZero() {
		b.Policy = policy
	}
	encoded, _ := json.Marshal(b)
	if a[managementAnnotation] != string(encoded) || a[policyGenerationAnnotation] != strconv.FormatInt(obj.GetGeneration(), 10) || !ContainsFinalizer(obj.GetFinalizers(), FinalizerName) {
		a[managementAnnotation] = string(encoded)
		a[policyAnnotation] = b.Policy
		a[policyGenerationAnnotation] = strconv.FormatInt(obj.GetGeneration(), 10)
		obj.SetAnnotations(a)
		obj.SetFinalizers(AddFinalizer(obj.GetFinalizers(), FinalizerName))
		if err = c.Update(ctx, obj); err != nil {
			return out, err
		}
		// A real status-subresource API returns the persisted status on a metadata
		// update. Restore the durable checkpoint again before controllers use it.
		if err = restoreManagedIdentifiers(obj, b); err != nil {
			return out, err
		}
	}
	out.binding = b
	out.orgID = orgID
	if b.UserOrigin == userOriginPending {
		return out, fmt.Errorf("user creation outcome is ambiguous; explicit recovery or acknowledged Retain/detach is required")
	}
	if migrationErr != nil {
		return out, fmt.Errorf("Retain acknowledged, but management stopped until identity is verified: %w", migrationErr)
	}
	if !obj.GetDeletionTimestamp().IsZero() {
		done, parentErr := finalizeIfOriginalOrganizationAbsent(ctx, c, gc, obj, out)
		if parentErr != nil {
			return out, parentErr
		}
		if done {
			out.done = true
			return out, nil
		}
		if err = recoverForDeletion(ctx, gc, obj, b); err != nil {
			return out, err
		}
		// Revalidate physical identity before a destructive operation. Confirmed
		// absence is idempotent cleanup, never authority to delete a replacement.
		if _, checkErr := checkDriftTarget(ctx, gc, obj, b); checkErr != nil && checkErr != errNumericTargetMissing {
			return out, checkErr
		}
		if err = checkpointManagedTarget(ctx, c, obj); err != nil {
			return out, err
		}
		if err = json.Unmarshal([]byte(obj.GetAnnotations()[managementAnnotation]), &out.binding); err != nil {
			return out, err
		}
	}
	return out, nil
}
func (m managementState) release(ctx context.Context, c client.Client) error {
	for _, name := range []string{m.binding.ResourceClaimName, m.binding.ClaimName} {
		if name == "" {
			continue
		}
		var cm corev1.ConfigMap
		if err := c.Get(ctx, types.NamespacedName{Namespace: m.binding.ClaimNamespace, Name: name}, &cm); err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			return err
		}
		if cm.Data["owner"] != m.binding.Owner {
			return fmt.Errorf("claim owner changed; refusing release")
		}
		uid, rv := cm.UID, cm.ResourceVersion
		if err := client.IgnoreNotFound(c.Delete(ctx, &cm, &client.DeleteOptions{Preconditions: &metav1.Preconditions{UID: &uid, ResourceVersion: &rv}})); err != nil {
			return err
		}
	}
	return nil
}

// Physical claims prevent two logical names from adopting the same remote object,
// including after an external rename or move. Claim creation is atomic.
func claimPhysicalTarget(ctx context.Context, c client.Client, obj client.Object, b *managementBinding, id int64, uid string) error {
	if id == 0 && uid == "" {
		return nil
	}
	var identity []string
	if err := json.Unmarshal([]byte(b.Identity), &identity); err != nil || len(identity) == 0 {
		return fmt.Errorf("invalid bound identity")
	}
	key := "id:" + strconv.FormatInt(id, 10)
	if uid != "" {
		key = "uid:" + uid
	}
	sum := sha256.Sum256([]byte(b.Server + "\x00" + identity[0] + "\x00" + strconv.FormatInt(b.OrgID, 10) + "\x00" + key))
	name := "grafana-target-" + hex.EncodeToString(sum[:20])
	if b.ResourceClaimName != "" && b.ResourceClaimName != name {
		return fmt.Errorf("physical Grafana target changed")
	}
	var cm corev1.ConfigMap
	err := c.Get(ctx, types.NamespacedName{Namespace: b.ClaimNamespace, Name: name}, &cm)
	if apierrors.IsNotFound(err) {
		cm = corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: b.ClaimNamespace, Name: name}, Data: map[string]string{"owner": b.Owner, "kind": identity[0], "namespace": obj.GetNamespace(), "name": obj.GetName()}}
		if err = c.Create(ctx, &cm); err != nil {
			return fmt.Errorf("claim physical target: %w", err)
		}
	} else if err != nil {
		return err
	}
	if cm.Data["owner"] != b.Owner {
		return fmt.Errorf("physical Grafana target is already claimed by another CR")
	}
	b.ResourceClaimName = name
	return nil
}

func managedIdentifiers(obj client.Object) (int64, string) {
	s := reflect.ValueOf(obj).Elem().FieldByName("Status")
	var id int64
	var uid string
	if f := s.FieldByName("GrafanaID"); f.IsValid() {
		id = f.Int()
	}
	if f := s.FieldByName("GrafanaUID"); f.IsValid() {
		uid = f.String()
	}
	return id, uid
}
func setManagedIdentifiers(obj client.Object, id int64, uid string) {
	s := reflect.ValueOf(obj).Elem().FieldByName("Status")
	if f := s.FieldByName("GrafanaID"); f.IsValid() {
		f.SetInt(id)
	}
	if f := s.FieldByName("GrafanaUID"); f.IsValid() {
		f.SetString(uid)
	}
}

// reserveManagedUID reserves a deterministic creation UID without claiming that
// the remote create succeeded. Persist it before sending a create/upsert request.
func reserveManagedUID(ctx context.Context, c client.Client, obj client.Object, uid string) error {
	var b managementBinding
	if err := json.Unmarshal([]byte(obj.GetAnnotations()[managementAnnotation]), &b); err != nil {
		return err
	}
	if err := claimPhysicalTarget(ctx, c, obj, &b, 0, uid); err != nil {
		return err
	}
	return persistTargetBinding(ctx, c, obj, b)
}

// checkpointManagedTarget must run after discovery and before adoption mutations.
func checkpointManagedTarget(ctx context.Context, c client.Client, obj client.Object) error {
	var b managementBinding
	if err := json.Unmarshal([]byte(obj.GetAnnotations()[managementAnnotation]), &b); err != nil {
		return err
	}
	id, uid := managedIdentifiers(obj)
	if b.ResourceID != 0 && id != b.ResourceID || b.ResourceUID != "" && uid != b.ResourceUID {
		return fmt.Errorf("refusing resource identity change")
	}
	if err := claimPhysicalTarget(ctx, c, obj, &b, id, uid); err != nil {
		return err
	}
	b.ResourceID, b.ResourceUID = id, uid
	if id != 0 {
		b.RecreatePending = false
	}
	return persistTargetBinding(ctx, c, obj, b)
}
func persistTargetBinding(ctx context.Context, c client.Client, obj client.Object, b managementBinding) error {
	a := obj.GetAnnotations()
	encoded, err := json.Marshal(b)
	if err != nil {
		return err
	}
	if a[managementAnnotation] == string(encoded) {
		return nil
	}
	status := reflect.ValueOf(obj).Elem().FieldByName("Status")
	saved := reflect.New(status.Type()).Elem()
	saved.Set(status)
	a[managementAnnotation] = string(encoded)
	obj.SetAnnotations(a)
	if err = c.Update(ctx, obj); err != nil {
		return err
	}
	status.Set(saved)
	return nil
}

// Identifiers are checkpointed in metadata before status. Metadata survives a
// failed status write and is restored on the next reconcile, including deletion.
func restoreManagedIdentifiers(obj client.Object, b managementBinding) error {
	if u, ok := obj.(*grafanav1alpha1.GrafanaUser); ok && b.UserOrigin != "" {
		u.Status.CreatedByOperator = b.UserOrigin == userOriginCreated
	}
	if b.RecreatePending {
		s := reflect.ValueOf(obj).Elem().FieldByName("Status").FieldByName("GrafanaID")
		if s.IsValid() {
			s.SetInt(0)
		}
	}
	if u, ok := obj.(*grafanav1alpha1.GrafanaUser); ok && b.MembershipsRecorded {
		u.Status.ManagedOrgRefs = b.MemberRefs
		u.Status.ManagedOrgIDs = b.MemberIDs
	}
	s := reflect.ValueOf(obj).Elem().FieldByName("Status")
	for name, value := range map[string]interface{}{"GrafanaID": b.ResourceID, "GrafanaUID": b.ResourceUID} {
		f := s.FieldByName(name)
		if !f.IsValid() {
			continue
		}
		v := reflect.ValueOf(value)
		if v.IsZero() {
			continue
		}
		if !f.IsZero() && f.Interface() != value {
			return fmt.Errorf("resource identity differs from durable binding")
		}
		f.Set(v)
	}
	return nil
}
func updateManagedStatus(ctx context.Context, c client.Client, obj client.Object) error {
	a := obj.GetAnnotations()
	if a == nil || a[managementAnnotation] == "" {
		return fmt.Errorf("missing management binding")
	}
	var b managementBinding
	if err := json.Unmarshal([]byte(a[managementAnnotation]), &b); err != nil {
		return err
	}
	status := reflect.ValueOf(obj).Elem().FieldByName("Status")
	saved := reflect.New(status.Type()).Elem()
	saved.Set(status)
	if f := status.FieldByName("GrafanaID"); f.IsValid() && !f.IsZero() {
		if b.ResourceID != 0 && b.ResourceID != f.Int() {
			return fmt.Errorf("refusing resource ID change")
		}
		b.ResourceID = f.Int()
		b.RecreatePending = false
	}
	if f := status.FieldByName("GrafanaUID"); f.IsValid() && !f.IsZero() {
		if b.ResourceUID != "" && b.ResourceUID != f.String() {
			return fmt.Errorf("refusing resource UID change")
		}
		b.ResourceUID = f.String()
	}
	if err := claimPhysicalTarget(ctx, c, obj, &b, b.ResourceID, b.ResourceUID); err != nil {
		return err
	}
	if u, ok := obj.(*grafanav1alpha1.GrafanaUser); ok {
		b.MembershipsRecorded = true
		b.MemberRefs = u.Status.ManagedOrgRefs
		b.MemberIDs = u.Status.ManagedOrgIDs
	}
	encoded, _ := json.Marshal(b)
	if a[managementAnnotation] != string(encoded) {
		a[managementAnnotation] = string(encoded)
		obj.SetAnnotations(a)
		if err := c.Update(ctx, obj); err != nil {
			return err
		}
		status.Set(saved)
	}
	// Avoid status-only watch loops when a retry reports the same failure.
	current := obj.DeepCopyObject().(client.Object)
	if err := c.Get(ctx, client.ObjectKeyFromObject(obj), current); err != nil {
		return err
	}
	if reflect.DeepEqual(reflect.ValueOf(current).Elem().FieldByName("Status").Interface(), status.Interface()) {
		return nil
	}
	return c.Status().Update(ctx, obj)
}

// If Grafana succeeded immediately before a process/status failure, rediscover
// the exact claimed identity. Ambiguous discovery is an error, never a guess.
func recoverForDeletion(ctx context.Context, g *grafana.Client, obj client.Object, b managementBinding) error {
	switch x := obj.(type) {
	case *grafanav1alpha1.GrafanaOrganization:
		if x.Status.GrafanaID == 0 {
			v, e := g.GetOrganizationByName(ctx, x.Spec.Name)
			if e != nil {
				return e
			}
			if v != nil {
				x.Status.GrafanaID = v.ID
			}
		}
	case *grafanav1alpha1.GrafanaUser:
		if x.Status.GrafanaID == 0 {
			v, e := g.GetUserByEmail(ctx, x.Spec.Email)
			if e != nil {
				return e
			}
			if v != nil {
				x.Status.GrafanaID = v.ID
			}
		}
	case *grafanav1alpha1.GrafanaTeam:
		if x.Status.GrafanaID == 0 {
			v, e := g.GetTeamByName(ctx, b.OrgID, x.Spec.Name)
			if e != nil {
				return e
			}
			if v != nil {
				x.Status.GrafanaID = v.ID
			}
		}
	case *grafanav1alpha1.GrafanaDatasource:
		if x.Status.GrafanaUID == "" {
			v, e := g.GetDatasourceByName(ctx, b.OrgID, x.Spec.Name)
			if e != nil {
				return e
			}
			if v != nil {
				x.Status.GrafanaUID = v.UID
				x.Status.GrafanaID = v.ID
			}
		}
	case *grafanav1alpha1.GrafanaDashboardFolder:
		if x.Status.GrafanaUID == "" {
			v, e := g.ResolveFolder(ctx, b.OrgID, x.Spec.Title, x.Spec.ParentPath, x.Spec.UID)
			if e != nil {
				return e
			}
			if v != nil {
				x.Status.GrafanaUID = v.UID
				x.Status.GrafanaID = v.ID
			}
		}
	case *grafanav1alpha1.GrafanaDashboard:
		if x.Status.GrafanaUID == "" {
			v, e := g.FindDashboard(ctx, b.OrgID, x.Spec.Title, b.FolderUID)
			if e != nil {
				return e
			}
			x.Status.GrafanaUID = v
		}
	case *grafanav1alpha1.GrafanaAlertRule:
		if x.Status.GrafanaUID == "" {
			v, e := g.FindAlertRule(ctx, b.OrgID, x.Spec.Title, b.FolderUID, x.Spec.RuleGroup)
			if e != nil {
				return e
			}
			x.Status.GrafanaUID = v
		}
	case *grafanav1alpha1.GrafanaContactPoint:
		if x.Status.GrafanaUID == "" {
			vs, e := g.GetContactPoints(ctx, b.OrgID)
			if e != nil {
				return e
			}
			for _, v := range vs {
				if v.Name == x.Spec.Name {
					if x.Status.GrafanaUID != "" {
						return fmt.Errorf("ambiguous contact point name")
					}
					x.Status.GrafanaUID = v.UID
				}
			}
		}
	}
	return nil
}

// resetMissingManagedTarget is only called after a successful exact-UID lookup
// confirms absence. Keep the physical UID claim, but allow Grafana to assign a
// new numeric row ID when recreating that same UID.
func resetMissingManagedTarget(ctx context.Context, c client.Client, obj client.Object) error {
	var b managementBinding
	if err := json.Unmarshal([]byte(obj.GetAnnotations()[managementAnnotation]), &b); err != nil {
		return err
	}
	_, uid := managedIdentifiers(obj)
	if b.ResourceUID == "" || uid != b.ResourceUID || b.ResourceClaimName == "" {
		return fmt.Errorf("cannot recreate an unbound UID target")
	}
	if err := claimPhysicalTarget(ctx, c, obj, &b, b.ResourceID, b.ResourceUID); err != nil {
		return err
	}
	b.ResourceID = 0
	b.RecreatePending = true
	setManagedIdentifiers(obj, 0, b.ResourceUID)
	return persistTargetBinding(ctx, c, obj, b)
}

// checkpointManagedFolderParent binds the existing placement, without granting
// authority to move a folder or recreate a nested folder at the root.
func checkpointManagedFolderParent(ctx context.Context, c client.Client, obj *grafanav1alpha1.GrafanaDashboardFolder, parentUID string) error {
	var b managementBinding
	if err := json.Unmarshal([]byte(obj.GetAnnotations()[managementAnnotation]), &b); err != nil {
		return err
	}
	if b.ParentRecorded && b.ResourceParentUID != parentUID {
		return fmt.Errorf("folder parent changed; refusing retarget")
	}
	b.ParentRecorded = true
	b.ResourceParentUID = parentUID
	return persistTargetBinding(ctx, c, obj, b)
}
