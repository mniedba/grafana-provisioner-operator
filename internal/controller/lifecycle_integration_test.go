//go:build integration

package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-logr/logr"
	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	ext "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// Run only with hack/e2e/real-grafana.sh, which creates a disposable container.
// Kubernetes uses a fake API here; hack/e2e/run.sh separately checks real CRD admission.
func TestDisposableGrafanaLifecycle(t *testing.T) {
	endpoint := os.Getenv("GRAFANA_DISPOSABLE_URL")
	if os.Getenv("GRAFANA_DISPOSABLE_TEST") != "1" || !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
		t.Skip("requires explicitly disposable loopback Grafana")
	}
	ctrl.SetLogger(logr.Discard())
	ctx := context.Background()
	g := grafana.NewClient(endpoint, "admin", "ci-only-password")
	scheme := newContactPointTestScheme(t)
	c := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(&api.GrafanaOrganization{}, &api.GrafanaUser{}, &api.GrafanaTeam{}, &api.GrafanaDashboardFolder{}, &api.GrafanaContactPoint{}, &api.GrafanaNotificationPolicy{}, &api.GrafanaAlertRule{}, &api.GrafanaDatasource{}, &api.GrafanaDashboard{}).Build()
	meta := func(name string) metav1.ObjectMeta {
		return metav1.ObjectMeta{Name: name, Namespace: "default", UID: types.UID(name + "-uid"), Generation: 1}
	}
	create := func(o client.Object) {
		t.Helper()
		if e := c.Create(ctx, o); e != nil {
			t.Fatal(e)
		}
	}
	type reconcileFn func(context.Context, ctrl.Request) (ctrl.Result, error)
	sync := func(o client.Object, fn reconcileFn) {
		t.Helper()
		_, e := fn(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(o)})
		if e != nil {
			t.Fatal(e)
		}
		if e = c.Get(ctx, client.ObjectKeyFromObject(o), o); e != nil {
			t.Fatal(e)
		}
	}
	remove := func(o client.Object, fn reconcileFn) {
		t.Helper()
		if e := c.Delete(ctx, o); e != nil {
			t.Fatal(e)
		}
		if _, e := fn(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(o)}); e != nil {
			t.Fatal(e)
		}
		if e := c.Get(ctx, client.ObjectKeyFromObject(o), o); e == nil {
			t.Fatal("finalizer did not finish")
		}
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// Discover the fixture's initial default organization rather than assuming ID/name.
	var initialAdminOrgs []struct {
		OrgID int64  `json:"orgId"`
		Name  string `json:"name"`
		Role  string `json:"role"`
	}
	readDisposableJSON(t, endpoint, "/api/user/orgs", &initialAdminOrgs)
	if len(initialAdminOrgs) != 1 {
		t.Fatal("fresh fixture should have exactly one initial admin organization")
	}
	defaultOrgID := initialAdminOrgs[0].OrgID
	defaultOrgName := initialAdminOrgs[0].Name
	// Pre-existing organization is adopted, then deliberately deleted at the end.
	orgID, e := g.CreateOrganization(ctx, "Lifecycle integration")
	must(e)
	org := &api.GrafanaOrganization{ObjectMeta: meta("org"), Spec: api.GrafanaOrganizationSpec{Name: "Lifecycle integration", AllowCascadeDelete: true}}
	or := &GrafanaOrganizationReconciler{Client: c, GrafanaClient: g}
	create(org)
	sync(org, or.Reconcile)
	if org.Status.GrafanaID != orgID {
		t.Fatal("organization not adopted")
	}
	bootstrapMembers, e := g.GetOrgUsers(ctx, orgID)
	must(e)
	if len(bootstrapMembers) == 0 {
		t.Fatal("new organization has no expected bootstrap membership")
	}
	for _, member := range bootstrapMembers {
		if member.Login != "admin" || member.Role != "Admin" {
			t.Fatalf("unexpected bootstrap membership: %+v", member)
		}
	}
	ur := &GrafanaUserReconciler{Client: c, GrafanaClient: g}
	// The disposable fixture uses a None bootstrap role so empty declarations
	// never receive transient Viewer access before the default association is removed.
	initialEmptyUser := &api.GrafanaUser{ObjectMeta: meta("new-empty-user"), Spec: api.GrafanaUserSpec{Email: "new-empty@example.invalid"}}
	create(initialEmptyUser)
	sync(initialEmptyUser, ur.Reconcile)
	if !initialEmptyUser.Status.CreatedByOperator || initialEmptyUser.Status.GrafanaID == 0 {
		t.Fatal("empty-membership user creation was not recorded")
	}
	assertDisposableUserOrgs(t, endpoint, initialEmptyUser.Status.GrafanaID, map[int64]string{})
	initialEmptyAccount, e := g.GetUserByEmail(ctx, initialEmptyUser.Spec.Email)
	must(e)
	if initialEmptyAccount == nil || initialEmptyAccount.ID != initialEmptyUser.Status.GrafanaID {
		t.Fatal("empty initial memberships removed the global identity")
	}
	remove(initialEmptyUser, ur.Reconcile)
	// New identities with an explicit organization list receive exactly that list.
	secondOrg := &api.GrafanaOrganization{ObjectMeta: meta("explicit-second-org"), Spec: api.GrafanaOrganizationSpec{Name: "Explicit second organization", AllowCascadeDelete: true}}
	create(secondOrg)
	sync(secondOrg, or.Reconcile)
	defaultOrg := &api.GrafanaOrganization{ObjectMeta: meta("discovered-default-org"), Spec: api.GrafanaOrganizationSpec{Name: defaultOrgName, DeletionPolicy: "Retain"}}
	create(defaultOrg)
	sync(defaultOrg, or.Reconcile)
	if defaultOrg.Status.GrafanaID != defaultOrgID {
		t.Fatal("default organization resolved to wrong identity")
	}
	pendingUser := &api.GrafanaUser{ObjectMeta: meta("pending-new-user"), Spec: api.GrafanaUserSpec{Email: "pending-new@example.invalid", Orgs: []api.UserOrgMembership{{OrganizationRef: "not-yet-declared", Role: "Viewer"}}}}
	create(pendingUser)
	sync(pendingUser, ur.Reconcile)
	if pendingUser.Status.Phase != PhasePending {
		t.Fatal("missing desired organization should keep new user pending")
	}
	unexpectedUser, e := g.GetUserByEmail(ctx, pendingUser.Spec.Email)
	must(e)
	if unexpectedUser != nil {
		t.Fatal("user created before every desired organization was ready")
	}
	pendingUser.Spec.DeletionPolicy = "Retain"
	must(c.Update(ctx, pendingUser))
	sync(pendingUser, ur.Reconcile)
	remove(pendingUser, ur.Reconcile)
	exactUser := &api.GrafanaUser{ObjectMeta: meta("new-exact-user"), Spec: api.GrafanaUserSpec{Email: "new-exact@example.invalid", Orgs: []api.UserOrgMembership{{OrganizationRef: org.Name, Role: "Editor"}, {OrganizationRef: secondOrg.Name, Role: "Viewer"}}}}
	create(exactUser)
	sync(exactUser, ur.Reconcile)
	if !exactUser.Status.CreatedByOperator || exactUser.Status.GrafanaID == 0 {
		t.Fatal("new managed user creation was not recorded")
	}
	assertDisposableUserOrgs(t, endpoint, exactUser.Status.GrafanaID, map[int64]string{orgID: "Editor", secondOrg.Status.GrafanaID: "Viewer"})
	// A manually added third membership is removed on a due reconciliation.
	must(g.AddUserToOrg(ctx, defaultOrgID, exactUser.Spec.Email, "Viewer"))
	exactUser.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	must(c.Update(ctx, exactUser))
	sync(exactUser, ur.Reconcile)
	assertDisposableUserOrgs(t, endpoint, exactUser.Status.GrafanaID, map[int64]string{orgID: "Editor", secondOrg.Status.GrafanaID: "Viewer"})
	// The default org is retained when the engineer explicitly declares it.
	exactUser.Spec.Orgs = append(exactUser.Spec.Orgs, api.UserOrgMembership{OrganizationRef: defaultOrg.Name, Role: "Viewer"})
	must(c.Update(ctx, exactUser))
	sync(exactUser, ur.Reconcile)
	assertDisposableUserOrgs(t, endpoint, exactUser.Status.GrafanaID, map[int64]string{orgID: "Editor", secondOrg.Status.GrafanaID: "Viewer", defaultOrgID: "Viewer"})
	// An explicit empty list revokes all memberships while preserving the account.
	// Grafana refuses removing its final org Admin; bookkeeping must remain retryable.
	declaredOrgs := append([]api.UserOrgMembership(nil), exactUser.Spec.Orgs...)
	secondMembers, e := g.GetOrgUsers(ctx, secondOrg.Status.GrafanaID)
	must(e)
	must(g.UpdateOrgUserRole(ctx, secondOrg.Status.GrafanaID, exactUser.Status.GrafanaID, "Admin"))
	for _, member := range secondMembers {
		if member.Login == "admin" {
			must(g.RemoveUserFromOrg(ctx, secondOrg.Status.GrafanaID, member.UserID))
		}
	}
	exactUser.Spec.Orgs = nil
	must(c.Update(ctx, exactUser))
	_, revokeErr := ur.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(exactUser)})
	if revokeErr == nil {
		t.Fatal("last organization Admin revocation unexpectedly succeeded")
	}
	must(c.Get(ctx, client.ObjectKeyFromObject(exactUser), exactUser))
	if exactUser.Status.ManagedOrgIDs[secondOrg.Name] != secondOrg.Status.GrafanaID {
		t.Fatal("failed membership revocation lost durable retry identity")
	}
	must(g.AddUserToOrg(ctx, secondOrg.Status.GrafanaID, "admin", "Admin"))
	sync(exactUser, ur.Reconcile)
	assertDisposableUserOrgs(t, endpoint, exactUser.Status.GrafanaID, map[int64]string{})
	emptyUser, e := g.GetUserByEmail(ctx, exactUser.Spec.Email)
	must(e)
	if emptyUser == nil || emptyUser.ID != exactUser.Status.GrafanaID {
		t.Fatal("zero membership transition deleted the global account")
	}
	exactUser.Spec.Orgs = declaredOrgs
	must(c.Update(ctx, exactUser))
	sync(exactUser, ur.Reconcile)
	assertDisposableUserOrgs(t, endpoint, exactUser.Status.GrafanaID, map[int64]string{orgID: "Editor", secondOrg.Status.GrafanaID: "Viewer", defaultOrgID: "Viewer"})
	oldExactID := exactUser.Status.GrafanaID
	must(g.DeleteGlobalUser(ctx, oldExactID))
	exactUser.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	must(c.Update(ctx, exactUser))
	sync(exactUser, ur.Reconcile)
	if exactUser.Status.Phase != PhaseFailed {
		t.Fatal("manually deleted user must stop with MissingTarget")
	}
	missingReady := false
	for _, condition := range exactUser.Status.Conditions {
		if condition.Type == "Ready" && condition.Reason == "MissingTarget" {
			missingReady = true
		}
	}
	if !missingReady {
		t.Fatal("manually deleted user did not report MissingTarget")
	}
	unexpectedUser, e = g.GetUserByEmail(ctx, exactUser.Spec.Email)
	must(e)
	if unexpectedUser != nil {
		t.Fatal("manually deleted user was silently recreated")
	}
	// Explicit retain/remove/redeclare is a reviewed handoff to a fresh identity.
	exactUser.Spec.DeletionPolicy = "Retain"
	must(c.Update(ctx, exactUser))
	sync(exactUser, ur.Reconcile)
	if exactUser.Annotations[policyAnnotation] != "Retain" {
		t.Fatal("missing identity cannot acknowledge Retain")
	}
	remove(exactUser, ur.Reconcile)
	redeclaredUser := &api.GrafanaUser{ObjectMeta: meta("new-exact-user-redeclared"), Spec: exactUser.Spec}
	redeclaredUser.Spec.DeletionPolicy = "Delete"
	create(redeclaredUser)
	sync(redeclaredUser, ur.Reconcile)
	if redeclaredUser.Status.GrafanaID == 0 || redeclaredUser.Status.GrafanaID == oldExactID {
		t.Fatal("explicit user redeclaration did not create a fresh identity")
	}
	assertDisposableUserOrgs(t, endpoint, redeclaredUser.Status.GrafanaID, map[int64]string{orgID: "Editor", secondOrg.Status.GrafanaID: "Viewer", defaultOrgID: "Viewer"})
	remove(redeclaredUser, ur.Reconcile)
	remove(secondOrg, or.Reconcile)
	remove(defaultOrg, or.Reconcile)
	// Missing numeric organization targets stop; explicit retirement releases claims.
	missingOrg := &api.GrafanaOrganization{ObjectMeta: meta("missing-org"), Spec: api.GrafanaOrganizationSpec{Name: "Missing organization lifecycle", AllowCascadeDelete: true}}
	create(missingOrg)
	sync(missingOrg, or.Reconcile)
	missingParentTeam := &api.GrafanaTeam{ObjectMeta: meta("missing-parent-team"), Spec: api.GrafanaTeamSpec{Name: "Child of missing organization", OrganizationRef: missingOrg.Name}}
	missingParentTeamReconciler := &GrafanaTeamReconciler{Client: c, GrafanaClient: g}
	create(missingParentTeam)
	sync(missingParentTeam, missingParentTeamReconciler.Reconcile)
	oldMissingOrgID := missingOrg.Status.GrafanaID
	must(g.DeleteOrganization(ctx, oldMissingOrgID))
	missingOrg.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	must(c.Update(ctx, missingOrg))
	sync(missingOrg, or.Reconcile)
	if missingOrg.Status.Phase != PhaseFailed {
		t.Fatal("manually deleted organization was not reported missing")
	}
	noReplacementOrg, e := g.GetOrganizationByName(ctx, missingOrg.Spec.Name)
	must(e)
	if noReplacementOrg != nil {
		t.Fatal("manually deleted organization was silently recreated")
	}
	// Global parent absence permits child retirement without scoped API calls.
	remove(missingParentTeam, missingParentTeamReconciler.Reconcile)
	remove(missingOrg, or.Reconcile)
	redeclaredOrg := &api.GrafanaOrganization{ObjectMeta: meta("missing-org-redeclared"), Spec: missingOrg.Spec}
	create(redeclaredOrg)
	sync(redeclaredOrg, or.Reconcile)
	if redeclaredOrg.Status.GrafanaID == 0 || redeclaredOrg.Status.GrafanaID == oldMissingOrgID {
		t.Fatal("explicit organization redeclaration did not create a fresh identity")
	}
	remove(redeclaredOrg, or.Reconcile)
	// Adoption, membership addition/update/revocation, and deletion of a global identity.
	uid, e := g.CreateGlobalUser(ctx, grafana.CreateUserRequest{Name: "Synthetic", Email: "lifecycle@example.invalid", Login: "lifecycle@example.invalid", Password: "synthetic-only-password"})
	must(e)
	defaultMembers, e := g.GetOrgUsers(ctx, defaultOrgID)
	must(e)
	bootstrapRole := ""
	for _, member := range defaultMembers {
		if member.UserID == uid {
			bootstrapRole = member.Role
		}
	}
	if bootstrapRole == "" {
		t.Fatal("fixture user lacks expected automatic default-org membership")
	}
	user := &api.GrafanaUser{ObjectMeta: meta("user"), Spec: api.GrafanaUserSpec{Email: "lifecycle@example.invalid", Orgs: []api.UserOrgMembership{{OrganizationRef: "org", Role: "Viewer"}}}}
	create(user)
	sync(user, ur.Reconcile)
	if user.Status.GrafanaID != uid {
		t.Fatal("user not adopted")
	}
	user.Spec.Orgs[0].Role = "Editor"
	must(c.Update(ctx, user))
	sync(user, ur.Reconcile)
	users, e := g.GetOrgUsers(ctx, orgID)
	must(e)
	found := false
	for _, u := range users {
		if u.UserID == uid && u.Role == "Editor" {
			found = true
		}
	}
	if !found {
		t.Fatal("membership role not updated")
	}
	teamID, e := g.CreateTeam(ctx, orgID, "Lifecycle team", "")
	must(e)
	team := &api.GrafanaTeam{ObjectMeta: meta("team"), Spec: api.GrafanaTeamSpec{Name: "Lifecycle team", Email: "team@example.invalid", OrganizationRef: "org", Members: []api.TeamMember{{Email: user.Spec.Email}}}}
	tr := &GrafanaTeamReconciler{Client: c, GrafanaClient: g}
	create(team)
	sync(team, tr.Reconcile)
	if team.Status.GrafanaID != teamID {
		t.Fatal("team not adopted")
	}
	adoptedTeam, e := g.GetTeamByName(ctx, orgID, team.Spec.Name)
	must(e)
	if adoptedTeam == nil || adoptedTeam.Email != team.Spec.Email {
		t.Fatal("adopted team configuration not applied")
	}
	members, e := g.GetTeamMembers(ctx, orgID, teamID)
	must(e)
	if len(members) != 1 || members[0].UserID != uid {
		t.Fatal("member not added")
	}
	team.Spec.Members = nil
	must(c.Update(ctx, team))
	sync(team, tr.Reconcile)
	members, e = g.GetTeamMembers(ctx, orgID, teamID)
	must(e)
	if len(members) != 0 {
		t.Fatal("member not removed")
	}
	// Numeric-only identities are not silently recreated after deletion.
	must(g.DeleteTeam(ctx, orgID, teamID))
	team.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	must(c.Update(ctx, team))
	sync(team, tr.Reconcile)
	if team.Status.Phase != PhaseFailed {
		t.Fatal("missing numeric team target was not reported failed")
	}
	missingTeam, e := g.GetTeamByName(ctx, orgID, team.Spec.Name)
	must(e)
	if missingTeam != nil {
		t.Fatal("missing numeric team target was recreated without a handoff")
	}
	remove(team, tr.Reconcile)
	existingTeam, e := g.GetTeamByName(ctx, orgID, "Lifecycle team")
	must(e)
	if existingTeam != nil {
		t.Fatal("adopted team not deleted")
	}
	// The confirmed-absent Delete path permits an intentional new team identity.
	redeclaredTeam := &api.GrafanaTeam{ObjectMeta: meta("team-redeclared"), Spec: team.Spec}
	create(redeclaredTeam)
	sync(redeclaredTeam, tr.Reconcile)
	if redeclaredTeam.Status.GrafanaID == 0 || redeclaredTeam.Status.GrafanaID == teamID {
		t.Fatal("explicit team redeclaration did not create a fresh identity")
	}
	remove(redeclaredTeam, tr.Reconcile)
	user.Spec.Orgs = nil
	must(c.Update(ctx, user))
	sync(user, ur.Reconcile)
	users, e = g.GetOrgUsers(ctx, orgID)
	must(e)
	for _, u := range users {
		if u.UserID == uid {
			t.Fatal("org membership not revoked")
		}
	}
	defaultMembers, e = g.GetOrgUsers(ctx, defaultOrgID)
	must(e)
	preservedDefault := false
	for _, member := range defaultMembers {
		if member.UserID == uid && member.Role == bootstrapRole {
			preservedDefault = true
		}
	}
	if !preservedDefault {
		t.Fatal("revoking a declared membership changed unmanaged default-org access")
	}
	remove(user, ur.Reconcile)
	existingUser, e := g.GetUserByEmail(ctx, "lifecycle@example.invalid")
	must(e)
	if existingUser != nil {
		t.Fatal("adopted user not deleted")
	}
	// A separately declared identity is created, then retained through the two-step workflow.
	retained := &api.GrafanaUser{ObjectMeta: meta("retained"), Spec: api.GrafanaUserSpec{Email: "retained@example.invalid"}}
	create(retained)
	sync(retained, ur.Reconcile)
	retained.Spec.DeletionPolicy = "Retain"
	retained.Generation++
	must(c.Update(ctx, retained))
	sync(retained, ur.Reconcile)
	if retained.Annotations[policyAnnotation] != "Retain" {
		t.Fatal("retain not acknowledged")
	}
	remove(retained, ur.Reconcile)
	existingUser, e = g.GetUserByEmail(ctx, "retained@example.invalid")
	must(e)
	if existingUser == nil {
		t.Fatal("retained user deleted")
	}
	assertDisposableUserOrgs(t, endpoint, existingUser.ID, map[int64]string{})
	must(g.DeleteGlobalUser(ctx, existingUser.ID))
	// Existing folder, contact point and alert rule are adopted and updated.
	existingFolder, e := g.CreateFolder(ctx, orgID, "Lifecycle alerts", "fixture-folder")
	must(e)
	folder := &api.GrafanaDashboardFolder{ObjectMeta: meta("folder"), Spec: api.GrafanaDashboardFolderSpec{Title: "Lifecycle alerts", OrganizationRef: "org"}}
	fr := &GrafanaDashboardFolderReconciler{Client: c, GrafanaClient: g}
	create(folder)
	sync(folder, fr.Reconcile)
	if folder.Status.GrafanaUID != existingFolder.UID {
		t.Fatal("folder not adopted")
	}
	beforeFolderRepairID := folder.Status.GrafanaID
	must(g.DeleteFolder(ctx, orgID, folder.Status.GrafanaUID, false))
	folder.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	must(c.Update(ctx, folder))
	sync(folder, fr.Reconcile)
	if folder.Status.GrafanaUID != existingFolder.UID || folder.Status.GrafanaID == beforeFolderRepairID {
		t.Fatal("folder deletion repair did not preserve UID while checkpointing the new numeric ID")
	}
	// Grafana initializes a new organization's Alertmanager asynchronously.
	deadline := time.Now().Add(60 * time.Second)
	for {
		_, readyErr := g.GetNotificationPolicy(ctx, orgID)
		if readyErr == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Alertmanager did not initialize: %v", readyErr)
		}
		time.Sleep(time.Second)
	}
	// Adopt and retain a datasource, then explicitly hand it to a new CR and delete it.
	dsExisting, e := g.CreateDatasource(ctx, orgID, grafana.CreateDatasourceRequest{Name: "Lifecycle datasource", Type: "prometheus", URL: "http://initial.invalid", Access: "proxy"})
	must(e)
	ds := &api.GrafanaDatasource{ObjectMeta: meta("datasource"), Spec: api.GrafanaDatasourceSpec{Name: "Lifecycle datasource", Type: "prometheus", URL: "http://updated.invalid", Access: "proxy", OrganizationRef: "org", DeletionPolicy: "Retain"}}
	dr := &GrafanaDatasourceReconciler{Client: c, GrafanaClient: g}
	create(ds)
	sync(ds, dr.Reconcile)
	if ds.Status.GrafanaUID != dsExisting.UID {
		t.Fatal("datasource not adopted")
	}
	remove(ds, dr.Reconcile)
	existingDS, e := g.GetDatasourceByUID(ctx, orgID, dsExisting.UID)
	must(e)
	if existingDS == nil || existingDS.URL != "http://updated.invalid" {
		t.Fatal("adopted datasource not retained/updated")
	}
	ds2 := &api.GrafanaDatasource{ObjectMeta: meta("datasource-again"), Spec: ds.Spec}
	ds2.Spec.DeletionPolicy = "Delete"
	create(ds2)
	sync(ds2, dr.Reconcile)
	beforeRepairID := ds2.Status.GrafanaID
	must(g.DeleteDatasourceByUID(ctx, orgID, ds2.Status.GrafanaUID))
	ds2.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	must(c.Update(ctx, ds2))
	sync(ds2, dr.Reconcile)
	if ds2.Status.GrafanaUID != dsExisting.UID || ds2.Status.GrafanaID == beforeRepairID {
		t.Fatal("datasource deletion repair did not preserve UID while checkpointing the new numeric ID")
	}
	remove(ds2, dr.Reconcile)
	existingDS, e = g.GetDatasourceByUID(ctx, orgID, dsExisting.UID)
	must(e)
	if existingDS != nil {
		t.Fatal("adopted datasource not deleted")
	}
	dashboardExisting, e := g.CreateDashboard(ctx, orgID, grafana.CreateDashboardRequest{Dashboard: map[string]interface{}{"title": "Lifecycle dashboard", "panels": []interface{}{}, "schemaVersion": 39}, FolderUID: folder.Status.GrafanaUID})
	must(e)
	dashboard := &api.GrafanaDashboard{ObjectMeta: meta("dashboard"), Spec: api.GrafanaDashboardSpec{Title: "Lifecycle dashboard", OrganizationRef: "org", FolderRef: "folder", JSONModel: &ext.JSON{Raw: []byte(`{"panels":[],"schemaVersion":39,"description":"adopted"}`)}}}
	dbr := &GrafanaDashboardReconciler{Client: c, GrafanaClient: g}
	dashboard.Spec.JSONModel = &ext.JSON{Raw: []byte(`{"uid":"wrong-adoption-target","panels":[],"schemaVersion":39}`)}
	create(dashboard)
	if _, e := dbr.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(dashboard)}); e == nil {
		t.Fatal("mismatched supplied dashboard UID accepted")
	}
	must(c.Get(ctx, client.ObjectKeyFromObject(dashboard), dashboard))
	dashboardModel, e := json.Marshal(map[string]interface{}{"uid": dashboardExisting.UID, "panels": []interface{}{}, "schemaVersion": 39, "description": "adopted"})
	must(e)
	dashboard.Spec.JSONModel = &ext.JSON{Raw: dashboardModel}
	must(c.Update(ctx, dashboard))
	sync(dashboard, dbr.Reconcile)
	if dashboard.Status.GrafanaUID != dashboardExisting.UID {
		t.Fatal("dashboard not adopted")
	}
	remove(dashboard, dbr.Reconcile)
	existingDashboard, e := g.GetDashboardByUID(ctx, orgID, dashboardExisting.UID)
	must(e)
	if existingDashboard != nil {
		t.Fatal("adopted dashboard not deleted")
	}
	// A generated UID collision must not overwrite a differently named object.
	newDashboard := &api.GrafanaDashboard{ObjectMeta: meta("new-dashboard"), Spec: api.GrafanaDashboardSpec{Title: "New dashboard", OrganizationRef: "org", FolderRef: "folder", JSONModel: &ext.JSON{Raw: []byte(`{"panels":[],"schemaVersion":39}`)}}}
	collisionUID := OwnedResourceUID(newDashboard.Namespace, string(newDashboard.UID))
	_, e = g.CreateDashboard(ctx, orgID, grafana.CreateDashboardRequest{Dashboard: map[string]interface{}{"uid": collisionUID, "title": "Unrelated collision", "panels": []interface{}{}, "schemaVersion": 39}, FolderUID: folder.Status.GrafanaUID})
	must(e)
	create(newDashboard)
	if _, e = dbr.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(newDashboard)}); e == nil {
		t.Fatal("generated UID collision overwritten")
	}
	must(g.DeleteDashboardByUID(ctx, orgID, collisionUID))
	must(c.Get(ctx, client.ObjectKeyFromObject(newDashboard), newDashboard))
	sync(newDashboard, dbr.Reconcile)
	if newDashboard.Status.GrafanaUID != collisionUID {
		t.Fatal("new dashboard UID not reserved")
	}
	dashboardCM := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "dashboard-model", Namespace: "default"}, Data: map[string]string{"model.json": `{"panels":[],"schemaVersion":39,"description":"first configmap"}`}}
	create(dashboardCM)
	newDashboard.Spec.JSONModel = nil
	newDashboard.Spec.ConfigMapRef = &api.ConfigMapKeyRef{Name: dashboardCM.Name, Key: "model.json"}
	must(c.Update(ctx, newDashboard))
	sync(newDashboard, dbr.Reconcile)
	previousHash := newDashboard.Status.LastSyncedHash
	dashboardCM.Data["model.json"] = `{"panels":[],"schemaVersion":39,"description":"configmap changed only"}`
	must(c.Update(ctx, dashboardCM))
	sync(newDashboard, dbr.Reconcile)
	actualDashboard, e := g.GetDashboardByUID(ctx, orgID, newDashboard.Status.GrafanaUID)
	must(e)
	if actualDashboard == nil || actualDashboard.Dashboard["description"] != "configmap changed only" || newDashboard.Status.LastSyncedHash == previousHash {
		t.Fatal("ConfigMap-only dashboard update was not applied")
	}
	actualDashboard.Dashboard["description"] = "manual drift"
	_, e = g.CreateDashboard(ctx, orgID, grafana.CreateDashboardRequest{Dashboard: actualDashboard.Dashboard, FolderUID: folder.Status.GrafanaUID, Overwrite: true})
	must(e)
	newDashboard.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	must(c.Update(ctx, newDashboard))
	sync(newDashboard, dbr.Reconcile)
	actualDashboard, e = g.GetDashboardByUID(ctx, orgID, newDashboard.Status.GrafanaUID)
	must(e)
	if actualDashboard == nil || actualDashboard.Dashboard["description"] != "configmap changed only" {
		t.Fatal("periodic reconciliation did not repair dashboard drift")
	}
	remove(newDashboard, dbr.Reconcile)
	cpUID, e := g.CreateContactPoint(ctx, orgID, grafana.ContactPoint{UID: "fixture-contact", Name: "Lifecycle contact", Type: "webhook", Settings: map[string]interface{}{"url": "http://127.0.0.1:18080/webhook"}})
	must(e)
	cp := &api.GrafanaContactPoint{ObjectMeta: meta("contact"), Spec: api.GrafanaContactPointSpec{Name: "Lifecycle contact", Type: "webhook", OrganizationRef: "org", Settings: &ext.JSON{Raw: []byte(`{"url":"http://127.0.0.1:18080/webhook"}`)}, DisableResolveMessage: false}}
	cr := &GrafanaContactPointReconciler{Client: c, GrafanaClient: g}
	create(cp)
	sync(cp, cr.Reconcile)
	if cp.Status.GrafanaUID != cpUID {
		t.Fatal("contact point not adopted")
	}
	np := &api.GrafanaNotificationPolicy{ObjectMeta: meta("policy"), Spec: api.GrafanaNotificationPolicySpec{OrganizationRef: "org", Receiver: cp.Spec.Name, GroupWait: "1s", GroupInterval: "1s", RepeatInterval: "1h"}}
	nr := &GrafanaNotificationPolicyReconciler{Client: c, GrafanaClient: g}
	create(np)
	sync(np, nr.Reconcile)
	policy, e := g.GetNotificationPolicy(ctx, orgID)
	must(e)
	if policy.Receiver != cp.Spec.Name {
		t.Fatal("policy not applied")
	}
	evalDS := &api.GrafanaDatasource{ObjectMeta: meta("evaluation-datasource"), Spec: api.GrafanaDatasourceSpec{Name: "Synthetic evaluation", Type: "prometheus", URL: "http://127.0.0.1:18080", Access: "proxy", OrganizationRef: "org", JSONData: &ext.JSON{Raw: []byte(`{"httpMethod":"POST","prometheusType":"Prometheus","prometheusVersion":"2.50.0"}`)}}}
	create(evalDS)
	sync(evalDS, dr.Reconcile)
	model := map[string]interface{}{"expr": "synthetic_lifecycle_value", "refId": "A", "instant": true, "range": false, "editorMode": "code"}
	modelRaw, _ := json.Marshal(model)
	ruleUID, e := g.CreateAlertRule(ctx, orgID, grafana.AlertRule{UID: "fixture-rule", Title: "Lifecycle rule", FolderUID: folder.Status.GrafanaUID, RuleGroup: "lifecycle", Condition: "A", For: "0s", NoDataState: "NoData", ExecErrState: "Alerting", OrgID: orgID, Data: []grafana.AlertRuleQuery{{RefID: "A", DatasourceUID: evalDS.Status.GrafanaUID, Model: model, RelativeTimeRange: &grafana.RelativeTimeRange{From: 600, To: 0}}}})
	must(e)
	rule := &api.GrafanaAlertRule{ObjectMeta: meta("rule"), Spec: api.GrafanaAlertRuleSpec{Title: "Lifecycle rule", FolderRef: "folder", OrganizationRef: "org", RuleGroup: "lifecycle", Condition: "A", For: "0s", NoDataState: "NoData", ExecErrState: "Alerting", Data: []api.AlertRuleQuery{{RefID: "A", DatasourceUID: evalDS.Status.GrafanaUID, Model: &ext.JSON{Raw: modelRaw}, RelativeTimeRange: &api.RelativeTimeRange{From: 600, To: 0}}}}}
	ar := &GrafanaAlertRuleReconciler{Client: c, GrafanaClient: g}
	create(rule)
	sync(rule, ar.Reconcile)
	if rule.Status.GrafanaUID != ruleUID {
		t.Fatal("alert rule not adopted")
	}
	rule.Spec.Labels = map[string]string{"lifecycle": "updated"}
	must(c.Update(ctx, rule))
	sync(rule, ar.Reconcile)
	rules, e := g.GetAlertRules(ctx, orgID)
	must(e)
	if len(rules) != 1 || rules[0].Labels["lifecycle"] != "updated" {
		t.Fatal("rule update missing")
	}
	// A real evaluation must reach the selected receiver, not merely provision.
	waitForDisposableWebhook(t, cp.Spec.Name, "Lifecycle rule", "firing", 1)
	setDisposableMetric(t, "0")
	waitForDisposableWebhook(t, cp.Spec.Name, "Lifecycle rule", "resolved", 0)
	assertDisposableRuleHealthyAndResolved(t, endpoint, orgID, ruleUID)
	// A missing UID-backed target is recreated at its originally bound UID.
	must(g.DeleteAlertRule(ctx, orgID, ruleUID))
	rule.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	must(c.Update(ctx, rule))
	sync(rule, ar.Reconcile)
	rules, e = g.GetAlertRules(ctx, orgID)
	must(e)
	if len(rules) != 1 || rules[0].UID != ruleUID {
		t.Fatal("deleted alert rule was not repaired at its bound UID")
	}
	if e = g.RequireEmptyFolder(ctx, orgID, folder.Status.GrafanaUID); e == nil {
		t.Fatal("folder cascade guard ignored alert")
	}
	remove(rule, ar.Reconcile)
	rules, e = g.GetAlertRules(ctx, orgID)
	must(e)
	if len(rules) != 0 {
		t.Fatal("adopted rule not deleted")
	}
	np.Spec.DeletionPolicy = "Retain"
	must(c.Update(ctx, np))
	sync(np, nr.Reconcile)
	remove(np, nr.Reconcile)
	policy, e = g.GetNotificationPolicy(ctx, orgID)
	must(e)
	if policy.Receiver != cp.Spec.Name {
		t.Fatal("retained policy was reset")
	}
	// Hand the retained singleton back to another CR and exercise default deletion/reset.
	np2 := &api.GrafanaNotificationPolicy{ObjectMeta: meta("policy-again"), Spec: api.GrafanaNotificationPolicySpec{OrganizationRef: "org", Receiver: cp.Spec.Name}}
	create(np2)
	sync(np2, nr.Reconcile)
	remove(np2, nr.Reconcile)
	policy, e = g.GetNotificationPolicy(ctx, orgID)
	must(e)
	if policy.Receiver == cp.Spec.Name {
		t.Fatal("default deletion did not reset policy")
	}
	remove(cp, cr.Reconcile)
	cps, e := g.GetContactPoints(ctx, orgID)
	must(e)
	for _, v := range cps {
		if v.UID == cpUID {
			t.Fatal("adopted contact point not deleted")
		}
	}
	remove(folder, fr.Reconcile)
	f, e := g.GetFolderByUID(ctx, orgID, existingFolder.UID)
	must(e)
	if f != nil {
		t.Fatal("adopted folder not deleted")
	}
	// A unique nested title is adopted by name without looking up its UID.
	unmanagedParent, e := g.CreateFolder(ctx, orgID, "Unmanaged parent", "nested-fixture-parent")
	must(e)
	nested := createDisposableNestedFolder(t, endpoint, orgID, "Nested fixture", "nested-fixture-child", unmanagedParent.UID)
	nestedCR := &api.GrafanaDashboardFolder{ObjectMeta: meta("nested-retain"), Spec: api.GrafanaDashboardFolderSpec{Title: nested.Title, OrganizationRef: "org", DeletionPolicy: "Retain"}}
	create(nestedCR)
	sync(nestedCR, fr.Reconcile)
	if nestedCR.Status.GrafanaUID != nested.UID {
		t.Fatal("unique nested name was not adopted")
	}
	remove(nestedCR, fr.Reconcile)
	retainedNested, e := g.GetFolderByUID(ctx, orgID, nested.UID)
	must(e)
	if retainedNested == nil || retainedNested.ParentUID != unmanagedParent.UID {
		t.Fatal("retained nested folder or its parent binding changed")
	}
	// Duplicate titles require readable parent ancestry, never a guessed UID.
	otherParent, e := g.CreateFolder(ctx, orgID, "Other parent", "nested-other-parent")
	must(e)
	otherNested := createDisposableNestedFolder(t, endpoint, orgID, nested.Title, "nested-other-child", otherParent.UID)
	if found, lookupErr := g.ResolveFolder(ctx, orgID, nested.Title, nil, ""); lookupErr == nil {
		t.Fatalf("ambiguous nested title resolved without parent path: %+v", found)
	}
	rootSameTitle, e := g.CreateFolder(ctx, orgID, nested.Title, "nested-same-title-root")
	must(e)
	rootCR := &api.GrafanaDashboardFolder{ObjectMeta: meta("explicit-root-name"), Spec: api.GrafanaDashboardFolderSpec{Title: nested.Title, ParentPath: []string{}, OrganizationRef: "org"}}
	create(rootCR)
	sync(rootCR, fr.Reconcile)
	if rootCR.Status.GrafanaUID != rootSameTitle.UID || rootCR.Spec.ParentPath == nil {
		t.Fatal("explicit empty root selector was lost or selected nested folder")
	}
	remove(rootCR, fr.Reconcile)
	nestedCR.Spec.ParentPath = []string{unmanagedParent.Title}
	nestedDelete := &api.GrafanaDashboardFolder{ObjectMeta: meta("nested-delete"), Spec: nestedCR.Spec}
	nestedDelete.Spec.DeletionPolicy = "Delete"
	create(nestedDelete)
	sync(nestedDelete, fr.Reconcile)
	remove(nestedDelete, fr.Reconcile)
	deletedNested, e := g.GetFolderByUID(ctx, orgID, nested.UID)
	must(e)
	if deletedNested != nil {
		t.Fatal("adopted nested child was not deleted")
	}
	stillParent, e := g.GetFolderByUID(ctx, orgID, unmanagedParent.UID)
	must(e)
	if stillParent == nil {
		t.Fatal("nested child lifecycle deleted unmanaged parent")
	}
	otherStill, e := g.GetFolderByUID(ctx, orgID, otherNested.UID)
	must(e)
	if otherStill == nil || otherStill.ParentUID != otherParent.UID {
		t.Fatal("path-selected adoption affected same-title sibling")
	}
	must(g.DeleteFolder(ctx, orgID, otherNested.UID, false))
	must(g.DeleteFolder(ctx, orgID, otherParent.UID, false))
	must(g.DeleteFolder(ctx, orgID, unmanagedParent.UID, false))
	// An explicitly reviewed cascade may remove an otherwise unmanaged alert rule.
	cascadeFolder, e := g.CreateFolder(ctx, orgID, "Cascade fixture", "cascade-fixture")
	must(e)
	_, e = g.CreateAlertRule(ctx, orgID, grafana.AlertRule{UID: "cascade-rule", Title: "Cascade rule", FolderUID: cascadeFolder.UID, RuleGroup: "cascade", Condition: "A", For: "0s", NoDataState: "NoData", ExecErrState: "Alerting", OrgID: orgID, Data: []grafana.AlertRuleQuery{{RefID: "A", DatasourceUID: evalDS.Status.GrafanaUID, Model: model, RelativeTimeRange: &grafana.RelativeTimeRange{From: 600, To: 0}}}})
	must(e)
	cascadeCR := &api.GrafanaDashboardFolder{ObjectMeta: meta("cascade-folder"), Spec: api.GrafanaDashboardFolderSpec{Title: "Cascade fixture", OrganizationRef: "org", AllowCascadeDelete: true}}
	create(cascadeCR)
	sync(cascadeCR, fr.Reconcile)
	remove(cascadeCR, fr.Reconcile)
	rules, e = g.GetAlertRules(ctx, orgID)
	must(e)
	if len(rules) != 0 {
		t.Fatal("approved folder cascade left alert rules")
	}
	remove(evalDS, dr.Reconcile)
	if e = g.RequireEmptyOrganization(ctx, orgID); e == nil {
		t.Fatal("bootstrap/default resources should require cascade approval")
	}
	remove(org, or.Reconcile)
	o, e := g.GetOrganizationByID(ctx, orgID)
	must(e)
	if o != nil {
		t.Fatal("adopted org not deleted")
	}
}

// The host endpoint is published only on loopback; Grafana reaches the receiver
// over loopback inside its disposable container's network namespace.
func waitForDisposableWebhook(t *testing.T, receiver, alertName, status string, value float64) {
	t.Helper()
	endpoint := os.Getenv("GRAFANA_DISPOSABLE_WEBHOOK_EVENTS")
	if !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
		t.Fatal("disposable webhook receiver endpoint is required")
	}
	client := &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	deadline := time.Now().Add(100 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(endpoint)
		if err != nil {
			t.Fatalf("read disposable webhook receiver: %v", err)
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("read disposable webhook events: status=%d error=%v", resp.StatusCode, err)
		}
		var events []struct {
			Receiver string `json:"receiver"`
			Alerts   []struct {
				Status string             `json:"status"`
				Labels map[string]string  `json:"labels"`
				Values map[string]float64 `json:"values"`
			} `json:"alerts"`
		}
		if err := json.Unmarshal(body, &events); err != nil {
			t.Fatal(err)
		}
		for _, event := range events {
			for _, alert := range event.Alerts {
				if event.Receiver == receiver && alert.Status == status && alert.Labels["alertname"] == alertName && alert.Labels["lifecycle"] == "updated" {
					actual, present := alert.Values["A"]
					if (status == "firing" && !present) || (present && actual != value) {
						t.Fatalf("webhook %s did not contain evaluated result A=%v: %#v", status, value, alert.Values)
					}
					t.Logf("verified %s receiver delivery for evaluated rule %q (value supplied=%v, A=%v)", status, alertName, present, actual)
					return
				}
			}
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("no %s webhook for evaluated rule %q reached receiver %q", status, alertName, receiver)
}

func setDisposableMetric(t *testing.T, value string) {
	t.Helper()
	events := os.Getenv("GRAFANA_DISPOSABLE_WEBHOOK_EVENTS")
	if !strings.HasPrefix(events, "http://127.0.0.1:") || !strings.HasSuffix(events, "/events") {
		t.Fatal("disposable receiver endpoint required")
	}
	endpoint := strings.TrimSuffix(events, "/events") + "/value"
	client := &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Post(endpoint, "text/plain", strings.NewReader(value))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("set synthetic metric: HTTP %d", resp.StatusCode)
	}
}

func createDisposableNestedFolder(t *testing.T, endpoint string, orgID int64, title, uid, parentUID string) *grafana.Folder {
	t.Helper()
	if os.Getenv("GRAFANA_DISPOSABLE_TEST") != "1" || !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
		t.Fatal("disposable Grafana endpoint required")
	}
	body, err := json.Marshal(map[string]string{"title": title, "uid": uid, "parentUid": parentUID})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodPost, endpoint+"/api/folders", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.SetBasicAuth("admin", "ci-only-password")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Grafana-Org-Id", fmt.Sprint(orgID))
	httpClient := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := httpClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create synthetic nested folder: HTTP %d", resp.StatusCode)
	}
	var result grafana.Folder
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.UID != uid {
		t.Fatal("unexpected nested folder identity")
	}
	return &result
}

func assertDisposableRuleHealthyAndResolved(t *testing.T, endpoint string, orgID int64, uid string) {
	t.Helper()
	if !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
		t.Fatal("disposable Grafana endpoint required")
	}
	req, err := http.NewRequest(http.MethodGet, endpoint+"/api/prometheus/grafana/api/v1/rules", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.SetBasicAuth("admin", "ci-only-password")
	req.Header.Set("X-Grafana-Org-Id", fmt.Sprint(orgID))
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("read evaluated rule state: HTTP %d", resp.StatusCode)
	}
	var result struct {
		Data struct {
			Groups []struct {
				Rules []struct {
					UID            string    `json:"uid"`
					State          string    `json:"state"`
					Health         string    `json:"health"`
					LastEvaluation time.Time `json:"lastEvaluation"`
				} `json:"rules"`
			} `json:"groups"`
		} `json:"data"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		t.Fatal(err)
	}
	for _, group := range result.Data.Groups {
		for _, rule := range group.Rules {
			if rule.UID == uid {
				if rule.State != "inactive" || rule.Health != "ok" || rule.LastEvaluation.IsZero() {
					t.Fatalf("resolved webhook lacked healthy evaluation: state=%s health=%s evaluated=%v", rule.State, rule.Health, rule.LastEvaluation)
				}
				return
			}
		}
	}
	t.Fatal("evaluated rule missing")
}

func readDisposableJSON(t *testing.T, endpoint, path string, target interface{}) {
	t.Helper()
	if os.Getenv("GRAFANA_DISPOSABLE_TEST") != "1" || !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
		t.Fatal("disposable Grafana endpoint required")
	}
	request, err := http.NewRequest(http.MethodGet, endpoint+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.SetBasicAuth("admin", "ci-only-password")
	httpClient := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := httpClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("read synthetic fixture %s: HTTP %d", path, response.StatusCode)
	}
	if err = json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(target); err != nil {
		t.Fatal(err)
	}
}

func assertDisposableUserOrgs(t *testing.T, endpoint string, userID int64, expected map[int64]string) {
	t.Helper()
	var actual []struct {
		OrgID int64  `json:"orgId"`
		Role  string `json:"role"`
	}
	readDisposableJSON(t, endpoint, fmt.Sprintf("/api/users/%d/orgs", userID), &actual)
	if len(actual) != len(expected) {
		t.Fatalf("unexpected membership count: got %v, expected %v", actual, expected)
	}
	for _, membership := range actual {
		if expected[membership.OrgID] != membership.Role {
			t.Fatalf("unexpected membership: got %v, expected %v", actual, expected)
		}
	}
}
