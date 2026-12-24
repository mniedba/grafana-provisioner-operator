# grafana-provisioner

A Kubernetes operator that declaratively provisions and manages resources on an
**already-running** Grafana instance. You describe the Grafana objects you want
(organizations, teams, users, datasources, folders, dashboards, contact points,
notification policies, alert rules) as Kubernetes Custom Resources, and the
operator reconciles them into Grafana over its HTTP API — with full create /
update / delete lifecycle support.

It targets **Grafana OSS 12.3 and newer** (see
[Grafana version compatibility](#grafana-version-compatibility)).

---

[**Try the quickstart**](#quickstart-try-it-in-a-disposable-cluster) ·
[Install against existing Grafana](#start-here-build-and-install-your-own-image) ·
[Compare operators](#how-this-differs-from-the-grafana-operator)

## How this differs from the Grafana Operator

**Choose this project when you already run Grafana OSS and want to manage
organization-level access and observability configuration together through
Kubernetes and Helm.** It is an independent project, not a fork of or an
official Grafana Labs product.

Both projects reconcile Grafana resources from Kubernetes. Their focus differs:

| Area | Grafana Provisioner (this repository) | [Grafana Operator](https://github.com/grafana/grafana-operator) |
| --- | --- | --- |
| Grafana installation | Connects to an existing instance; does not install, upgrade, or configure the Grafana server. | Can deploy and configure Grafana instances and also connect to external instances. |
| Organizations and identities | Dedicated CRDs for organizations, global users, organization memberships and roles, teams, and team memberships. | The documented API does not expose dedicated organization, user, or team CRDs. |
| Configuration workflow | One organization-oriented Helm values file generates resource CRs; direct CRs are also supported. Dependencies and Grafana-generated identities are resolved by the provisioner. | Resource CRs select Grafana instances by labels; supports targeting multiple instances and advanced dashboard sources. |
| Observability resources | Datasources, folders with permission lists, dashboards, contact points, notification policies, and individual alert rules. | Supports overlapping observability resources, including folder permissions, datasource secret references and alert rule groups, plus resources such as service accounts, library panels, mute timings and notification templates. |
| Ownership | Matching existing resources can be adopted by name (accounting for organization and folder context); durable claims guard against competing owners within this operator's authority. Explicit retention workflow is available. | Has its own reconciliation and resource lifecycle model. Its CRs are not interchangeable with this project's CRs. |
| Authentication | Server-admin Basic Auth to support organization and global-user operations; Secret-backed credentials reload before requests. | External instances support Basic Auth and service account tokens, depending on the required operations. |
| Distribution | Source and Helm chart; build your own operator image. | Published installation artifacts and established documentation. |

Sources for the upstream side: [upstream API reference](https://grafana.github.io/grafana-operator/docs/api/),
[external instance configuration](https://grafana.github.io/grafana-operator/docs/examples/grafana/external_grafana/readme/),
and [upstream README](https://github.com/grafana/grafana-operator).
Comparison checked December 2026 against the published documentation, not a
complete feature or performance benchmark. Upstream also supports
[generic Grafana manifests](https://grafana.github.io/grafana-operator/docs/examples/manifests/);
absence of a dedicated CRD does not imply that no other workflow is possible.

For example, a platform team could define organizations for different business
units, their users' organization roles and team memberships, and organization-local
dashboards, datasources and folder access in one reviewed configuration. See
[Custom Resources](#custom-resources) and [the example Helm values](kubernetes/helm/values.yaml).
This automates access-management workflows using Grafana OSS APIs without
requiring an Enterprise license for those supported operations. It does not add
Enterprise RBAC or datasource permissions, and it does not configure SSO.
Grafana organizations are not a substitute for a security boundary between
mutually untrusted tenants.

**Important:** use one management authority per resource, especially when
adopting existing objects. Declared objects default to deletion when their CRs
are removed. Review the [ownership model](#ownership-model) and
[Retain detach procedure](#detach-without-deleting-two-separate-upgrades) before
using this operator on an existing environment.

## Quickstart: try it in a disposable cluster

The shortest end-to-end evaluation path is the included integration harness.
It runs a real Grafana instance and exercises the operator with synthetic
configuration; no existing Grafana credentials or registry are needed.

**Prerequisites:** a Linux/amd64 environment (or compatible Docker setup), Bash,
Git, Docker with a running daemon, kind, kubectl, Helm, curl and jq. Ensure
localhost port 13000 is available. The first run pulls images and builds the
operator, so allow extra time rather than expecting an instant install.

Review the [test script](hack/e2e/run.sh) and
[synthetic values](hack/e2e/values.yaml) before running it:

```bash
git clone https://github.com/mniedba/grafana-provisioner-operator.git
cd grafana-provisioner-operator
E2E_ALLOW_LOCAL=1 bash hack/e2e/run.sh
```

The harness uses a temporary kubeconfig, creates a fresh kind cluster, builds
and loads the operator image, and verifies organization, datasource, folder and
dashboard reconciliation against Grafana. It also checks Secret rotation,
updates, invalid CR admission and deletion. The expected success message is:

```text
Real Grafana creation, update, General/folder placement, CRD admission, and finalizer deletion passed
```

The temporary cluster is deleted when the harness exits. This is an evaluation
test, not a persistent installation or a connection to a production Grafana.
Read [Testing](#testing) for other verification options.

**Ready to install against your existing Grafana?** Follow the
[installation guide below](#start-here-build-and-install-your-own-image).
Use a reviewed image tag, an existing admin-credential Secret and initially
empty resource lists; then add a reviewed declaration and verify both its
`Synced` status and the Grafana-side result before managing real resources.

---

## Start here: build and install your own image

This repository supplies source and a Helm chart, **not an official prebuilt
operator image**. Build the checked-out revision, then either push your image to
a registry your cluster can read or load it into a disposable local kind cluster.
The chart connects to your **existing Grafana**; it does not install Grafana.

### Prerequisites and tested versions

- Git, Docker with a running daemon, Helm 3, and kubectl configured for your
  intended Kubernetes cluster. Review `kubectl config current-context` first.
- Permission to install cluster-scoped CRDs and RBAC, plus resources in the chosen
  namespace. The operator reads CRs, Secrets and ConfigMaps through cluster RBAC;
  do not assume namespace placement limits that read access. Restrict who can
  write its CRs, chart values and referenced Secrets/ConfigMaps to trusted admins.
- An accessible Grafana OSS instance with server-admin Basic Auth credentials in
  a Kubernetes Secret in the **operator's namespace**. Keep Grafana auth/SSO
  configuration under your existing Grafana deployment's management.
- Tested: Grafana OSS **12.3.6**, Kubernetes **1.34.11** in kind **0.33.0**, Helm
  **3.19.0**, and Linux/amd64 operator builds with Go **1.27.3**. The source-build
  minimum is Go **1.26**; host Go is unnecessary for Docker builds. These tested
  versions are not a claim that every newer combination has been validated.

The Dockerfile currently builds **linux/amd64**. Use amd64 cluster nodes; changing
only Docker's `--platform` does not change the hard-coded Go target. Other
architectures require a reviewed Dockerfile change and testing.

### 1. Check out and build

```bash
git clone https://github.com/mniedba/grafana-provisioner-operator.git
cd grafana-provisioner-operator
# Select the revision your team reviewed before building.
IMAGE_TAG="$(git rev-parse --short=12 HEAD)"
docker build --platform linux/amd64 -t "grafana-provisioner:$IMAGE_TAG" .
```

The image includes `LICENSE` and `THIRD_PARTY_NOTICES.md`. Downstream image
builders retain responsibility for their chosen base images and notices; see
[License](#license).

### 2. Make the image available to Kubernetes

**Registry route:** replace the example registry/project with your own. Authenticate
using your registry's normal login workflow, then:

```bash
IMAGE_REPOSITORY=registry.example.com/your-project/grafana-provisioner
docker tag "grafana-provisioner:$IMAGE_TAG" "$IMAGE_REPOSITORY:$IMAGE_TAG"
docker push "$IMAGE_REPOSITORY:$IMAGE_TAG"
```

For a private registry, provision image-pull credentials through the namespace's
ServiceAccount or your cluster's normal mechanism. This chart has no
`imagePullSecrets` values field. You can reference a preconfigured ServiceAccount
with `serviceAccount.create: false` and `serviceAccount.name: <existing-name>`.
Grafana admin credentials and registry credentials are separate Secrets.

**Local kind route:** for a disposable cluster, skip registry tagging/pushing:

```bash
kind create cluster --name provisioner-demo --image kindest/node:v1.34.11
kind load docker-image "grafana-provisioner:$IMAGE_TAG" --name provisioner-demo
IMAGE_REPOSITORY=grafana-provisioner
```

This creates only Kubernetes. Supply an accessible Grafana separately, or use the
[disposable demo harness](#disposable-demo-versus-your-existing-grafana) below.
Never use a production Grafana URL for the demo harness.

### 3. Configure image, namespace and Grafana credentials

Create `my-values.yaml` outside version control if it contains environment-specific
configuration. Replace the example image tag/repository with the exact values
above. Set **both** Helm's `--namespace` and the chart's `namespace` value to the
same namespace (here `monitoring`). Ensure that namespace and the existing Secret
already exist before installation.

```yaml
# newcomer-values
namespace: monitoring
image:
  repository: registry.example.com/your-project/grafana-provisioner
  tag: replace-with-reviewed-commit-tag
  pullPolicy: IfNotPresent
grafana:
  url: http://grafana.monitoring.svc:3000
  adminCredentialsSecret:
    name: grafana-admin-creds
    usernameKey: username
    passwordKey: password
users: []
organizations: []
```

For kind, use `repository: grafana-provisioner`, your loaded tag and
`pullPolicy: Never`. The Secret name and keys above are examples: point them at
your real existing Secret, including different key names if your Grafana Helm
release uses them. Do not copy passwords into shell arguments, this README, or
Git. This chart does not create the namespace or an existing-Secret reference.
The chart can create a Secret from inline credentials, but that also stores the
values in Helm release data; prefer the existing-Secret route.

In-cluster **HTTP is supported**, including service DNS in the same namespace.
It is not encrypted merely because it stays inside Kubernetes: use it only on a
trusted network with suitable access controls. **HTTPS** is also supported with
normal certificate verification; ensure the image trusts your server's CA.
See [HTTP and HTTPS](#http-and-https). The operator reloads Secret credentials
before each Grafana request and fails closed if they cannot be read.

### 4. Render, install and verify

```bash
helm lint --strict kubernetes/helm -f my-values.yaml
helm template grafana-provisioner kubernetes/helm \
  --namespace monitoring -f my-values.yaml > /tmp/grafana-provisioner-rendered.yaml
# Review the rendered image, Secret references, RBAC and resource declarations.
helm install grafana-provisioner kubernetes/helm \
  --namespace monitoring -f my-values.yaml --wait --timeout 3m
kubectl -n monitoring rollout status deployment/grafana-provisioner-grafana-provisioner --timeout=180s
kubectl -n monitoring logs deployment/grafana-provisioner-grafana-provisioner --tail=100
```

Empty resource lists let you check installation before declaring management.
Pod readiness checks the operator process, **not Grafana authentication or a
successful reconciliation**. Next add a reviewed resource declaration and run
`helm upgrade grafana-provisioner kubernetes/helm --namespace monitoring -f my-values.yaml`.
Inspect its generated CR name in the render, then its `status.conditions` and
`status.phase` with `kubectl -n monitoring get <kind> <name> -o yaml`; confirm
`Synced` and the intended resource in Grafana. Do not treat a ready pod alone as
proof of working Grafana credentials.

Adding configuration **adopts matching existing resources** or creates new ones.
Readable names/references are resolved by the operator; ordinary onboarding does
not require CLI API calls to discover UIDs. Nested folders can use readable
`parentPath`; ambiguous matches stop rather than choose arbitrarily. See
[Ownership model](#ownership-model) for identity, duplicate-name and singleton
notification-policy rules. Adoption applies your configuration and default
`Delete` ownership: removing it later deletes the adopted resource too.

Before removing values or uninstalling, review the [two-upgrade Retain detach
workflow](#detach-without-deleting-two-separate-upgrades) and [parent deletion
rules](#parent-deletion-and-cascade-approval). Keep the operator running until
finalizers complete; do not blindly remove finalizers. For manual remote deletion,
follow [MissingTarget retirement/recovery](#recovering-a-manually-deleted-user-team-or-organization).
See [Installation maintenance](#installation-maintenance) before CRD upgrades.

Leave `users: []` and `usersConfigMapRef.name` unset to leave undeclared SSO/JIT
identities under Grafana's normal control. Existing or hand-created user CRs still
represent management authority. Inline users and the optional user ConfigMap are
combined during Helm rendering; ConfigMap edits require another Helm upgrade,
not just a ConfigMap update. See [Loading users from a ConfigMap](#loading-users-from-a-configmap)
and the [membership semantics](#refresh-and-remote-drift) before enabling them.

### Disposable demo versus your existing Grafana

For a self-contained **test**, `hack/e2e/run.sh` creates a fresh kind cluster,
builds/loads an operator image, installs its own temporary Grafana 12.3.6 and
synthetic configuration, verifies create/update/delete, then deletes the cluster.
It sets its own temporary kubeconfig. It is not an installer for your Grafana or
a persistent demo environment. It requires Docker, kind, kubectl, Helm, curl and jq.

```bash
E2E_ALLOW_LOCAL=1 bash hack/e2e/run.sh
```

This harness covers the disposable deployment route using inline synthetic
credentials. The existing-Secret example above is separately render-validated;
registry authentication/push and your particular Grafana/network are
operator-supplied integration points. See [Testing](#testing) for the separate
real-Grafana HTTP and Kubernetes API lifecycle harnesses.

---

## Datasource credentials from Kubernetes Secrets

Reference an existing Secret in the **same namespace** as the datasource CR.
For Helm, this example belongs under an entry in `organizations[].datasources`:

```yaml
- name: Prometheus
  type: prometheus
  url: https://prometheus.example.invalid
  basicAuth: true
  basicAuthUserFrom:
    secretKeyRef:
      name: prometheus-auth
      key: username
  secureJsonDataFrom:
    - targetField: basicAuthPassword
      secretKeyRef:
        name: prometheus-auth
        key: password
```

For a direct `GrafanaDatasource` CR, use the same fields under `spec` and set
`organizationRef`. A reference overrides the matching inline value; unrelated
inline settings remain unchanged. To reference a token or header value, use its
Grafana plugin's secure key (e.g. `httpHeaderValue1` alongside
`jsonData.httpHeaderName1`). Values are sent as UTF-8 strings. Grafana encrypts
secure fields; `basicAuthUser` itself remains visible in Grafana.

Secret changes are reconciled without editing the datasource. If a required
Secret or key is missing, reconciliation reports `SecretNotReady` and does not
send a partial update. Existing Grafana credentials are not revoked by deleting
the Secret reference: rotate or explicitly revoke the credential at its source
when decommissioning it. Do not grant untrusted writers access to datasource CRs.

For an existing Helm installation, run `make helm-crds-apply` against the intended
cluster before applying values that use these fields; Helm upgrades do not update
the installed CRDs. Then deploy an operator image built from the updated source.

---

## Why this exists

Grafana's [built-in file provisioning](https://grafana.com/docs/grafana/latest/administration/provisioning/)
supports updates and deletion for some resources, including dashboards and
datasources. This operator instead treats the supported Grafana resources,
including organizations and identities, as Kubernetes objects that can be
version-controlled, reviewed, and continuously reconciled through Grafana's API.

### Core principles

- **Declarative reconciliation** — spec changes are applied and CR deletion is
  handled by finalizers using the acknowledged deletion policy.
- **Drift detection** — each CR stores a hash of its last-synced spec
  (`status.lastSyncedHash`) so reconciles are idempotent and cheap.
- **Dependency ordering** — resources reconcile only once their dependencies are
  ready (e.g. a dashboard waits for its organization and folder).
- **Declared management** — adding configuration adopts matching Grafana objects;
  persistent claims prevent competing CRs from sharing a managed target. See [Ownership model](#ownership-model).

---

## Architecture

```
cmd/main.go                  Operator entrypoint; wires up the manager + reconcilers
api/v1alpha1/                CRD type definitions (Spec/Status) for the 9 kinds
internal/controller/         One reconciler per CRD + shared helpers.go
pkg/grafana/                 Thin Grafana HTTP API client (net/http + Basic Auth)
config/                      Generated CRDs, RBAC, manager manifests, samples
kubernetes/helm/             Helm chart: operator deployment + CR generation from values.yaml
```

Request flow: a reconciler (in `internal/controller/`) reads a CR, resolves the
target organization, and calls the Grafana client (`pkg/grafana/`), which issues
authenticated HTTP requests. The client returns typed Go structs, never raw
JSON. The reconciler then writes the observed result back to the CR's status.

The API group for all CRDs is `grafana.provisioner.io/v1alpha1`.

---

## Custom Resources

| Kind | Manages | Key references |
|------|---------|----------------|
| `GrafanaOrganization` | Organizations | — |
| `GrafanaUser` | Global users + org membership/role | organization |
| `GrafanaTeam` | Teams + team membership | organization, users |
| `GrafanaDatasource` | Datasources | organization |
| `GrafanaDashboardFolder` | Dashboard folders | organization |
| `GrafanaDashboard` | Dashboards (inline JSON or ConfigMap) | organization, folder |
| `GrafanaContactPoint` | Alerting contact points | organization |
| `GrafanaNotificationPolicy` | The org's notification policy tree | organization, contact point |
| `GrafanaAlertRule` | Alert rules | organization, folder, datasource |

Each CR's `spec` mirrors the relevant Grafana API fields; its `status` records
`grafanaID`/`grafanaUID`, `lastSyncedHash`, `phase` (`Pending`/`Synced`/`Failed`),
and `conditions`.

### Reconcile-order dependency graph

```
GrafanaOrganization
 ├─ GrafanaUser
 ├─ GrafanaTeam              (uses Users)
 ├─ GrafanaDatasource
 ├─ GrafanaDashboardFolder
 │   ├─ GrafanaDashboard     (uses Datasources)
 │   └─ GrafanaAlertRule     (uses Datasources)
 ├─ GrafanaContactPoint
 └─ GrafanaNotificationPolicy (uses ContactPoints)
```

Dependencies are enforced at runtime: a dependent CR requeues (every ~10s) until
the resource it references reports `phase: Synced`. Ordering is not enforced at
admission time, so applying everything at once is safe — things settle as their
prerequisites become ready.

A complete, working set of every CR is in
[`config/samples/organization.yaml`](config/samples/organization.yaml).

### Folder permissions

`GrafanaDashboardFolder` can carry an explicit access-control list, which
replaces the folder's inherited role permissions and cascades to every dashboard
inside it. In `values.yaml` each entry names exactly one grantee — a `team` (as
spelled under the same org's `teams`; the chart appends the org itself, so don't),
a `user` email, or a built-in `role` — plus a `level` of `View`, `Edit`, or
`Admin`:

```yaml
folders:
  - name: "Services"
    permissions:
      - team: "Backend"
        level: "Edit"
```

Three states are distinct, because Grafana's permissions endpoint treats an
empty list as "remove everything" rather than "restore the defaults":

| `permissions` in `values.yaml` | Result |
|---|---|
| key omitted | The folder's permissions are left untouched. A newly created folder keeps Grafana's defaults (Viewer → View, Editor → Edit). |
| `permissions: []` | Every entry is cleared; the folder is reachable by organization admins only. |
| one or more entries | The list is replaced with exactly those entries (plus organization admins, who always have access). |

Removing the key from a folder whose permissions the operator previously managed
writes Grafana's defaults back — tracked by `status.permissionsManaged` on the CR.

A permission entry whose team or user has not been provisioned yet is not
partially applied: the folder requeues (logging `waiting for permission grantee
to be ready`) until every grantee resolves, then writes the list in one call.

---

## Ownership model

Chart/values authors are trusted Grafana administrators. Declaring a resource
means **manage it**: the operator creates it or adopts a matching existing
resource, applies the declared configuration, and deletes it when its CR is
removed. This includes objects originally created in the Grafana UI.
`deletionPolicy: Delete` is the default for every resource. Git review is the
human approval step for additions, changes, and removals.

Matching is explicit: organization/team/datasource/contact-point/folder names,
user email, dashboard title within a folder, and alert-rule title within a
folder and rule group. A notification policy owns the organization's **entire
policy tree**, so only one policy CR may manage an organization. Removing that
CR with `Delete` resets the tree to Grafana's default; it does not remove the
organization. Multiple integrations with the same contact-point name, duplicate
folder titles without a disambiguating parent path, and other ambiguous matches are rejected rather than guessed.
Dashboard model UIDs must match the named existing target; omit the UID for a
new dashboard. Folder titles are searched throughout the organization, including
nested folders: a unique match is adopted without requiring a UID lookup.
Duplicate titles require `parentPath`, an array of ancestor titles from root to
immediate parent. Each component must resolve uniquely. A supplied path selects
an existing folder only; missing ancestors or a missing target stop rather than
creating a folder at the root. With omitted/null `parentPath`, an absent title creates a root
folder. Explicit `parentPath: []` selects only the root, disambiguating a root
folder from identically named nested folders, and can create a missing root folder. New nested-folder creation is not supported.

In Helm values, folder `name` is the stable chart reference. Optional `title`
sets the Grafana display title and defaults to `name`. This permits two existing
folders with the same display title to have distinct chart references:

```yaml
organizations:
  - name: MyOrg
    folders:
      - name: prod-logs
        title: Logs
        parentPath: [Services, Production]
      - name: dev-logs
        title: Logs
        parentPath: [Services, Development]
```

Dashboards nested in each entry use that entry's reference automatically; alert
rules use `folder: prod-logs` or `folder: dev-logs`. Direct CRs use `spec.title`
and `spec.parentPath`, with references pointing to the CR's metadata name.
Optional folder `uid` remains an advanced existing-target selector; it must
match the title and any supplied parent path. Ordinary onboarding needs no UID.
The operator binds the discovered folder and its parent and never moves it.
Changing a bound selection requires detach/redeclare. A missing explicitly
selected or nested folder stops with `MissingTarget` rather than being recreated
at the root. Datasources adopt by exact name and preserve the discovered UID;
there is no datasource UID input.

Management uses `grafana-claim-*` and `grafana-target-*` ConfigMaps in the operator's `POD_NAMESPACE`
(`default` for local runs), plus a checkpoint on the CR's metadata. The claim
records the owning Kubernetes UID and prevents a second CR from managing the
same logical target. A second claim binds the resolved remote ID/UID, so a
manual rename does not let another active CR adopt the same object. Creation
UIDs are reserved before upserts; failed operations can leave claims requiring
reviewed cleanup. The checkpoint binds the Grafana URL, organization ID,
folder UID, and resolved resource ID/UID, independently of status updates.
Keep these metadata annotations and claim ConfigMaps intact. A CR recreated
with the same name has a different UID and cannot steal a claim.

Use one operator authority and one canonical Grafana URL per Grafana instance.
Claims are Kubernetes-local: independent clusters/deployments using different
claim namespaces or different URL aliases do not coordinate automatically.
Do not point such independent authorities at overlapping Grafana resources.
If a crash leaves a claim after finalization, management stops safely. An admin
must verify that the recorded owner UID is no longer active, confirm the remote
resource's intended disposition, and explicitly remove the stale claim before
handing it to a new CR. Do not delete claims to resolve a live ownership conflict.

Identity fields (resource name/title/email, organization reference, folder
reference and rule group) are immutable once bound in this version. Other
configuration remains updateable. For a rename or retarget, detach first,
perform the deliberate remote change if needed, then declare the new identity.
This restriction prevents an existing CR from silently moving its deletion
authority to another resource.

### Detach without deleting: two separate upgrades

1. Leave the resource in values and set `deletionPolicy: Retain` on that entry.
   Upgrade the chart. Apply the updated bundled CRDs **before** upgrading an
   existing installation, because Helm does not upgrade CRDs automatically.
2. Confirm that the operator has durably acknowledged the policy for the current
   generation. For example:

   ```bash
   kubectl -n monitoring get grafanadatasource prometheus-myorg -o json | jq -e '
     .spec.deletionPolicy == "Retain" and
     .metadata.annotations["grafana.provisioner.io/applied-deletion-policy"] == "Retain" and
     .metadata.annotations["grafana.provisioner.io/policy-generation"] == (.metadata.generation | tostring)'
   ```

3. In a **later** reviewed change, remove the entry from values and upgrade again.
   The finalizer releases management without changing the Grafana resource.

The acknowledgement is a metadata write, so it survives restarts and a failed
status write. It confirms the deletion policy, not that every other spec field
has synced. Setting Retain and removing the resource in the same upgrade is not
a detach workflow. An unacknowledged Retain encountered during deletion blocks
cleanup instead of deleting. Likewise, wait for acknowledgement when switching
back to Delete. Do not remove finalizers manually as a substitute.

To detach a hierarchy, set and confirm Retain on **every** resource that must
survive, then remove leaves before parents. Retaining a folder or organization
does not automatically retain its children. Detaching a user retains the global
identity and its current memberships/admin flag; the operator stops enforcing
them after the CR disappears. Adopting an existing user manages the declared
server-admin flag and memberships; a supplied password is used only for creation.

### Parent deletion and cascade approval

Organizations and folders default to `allowCascadeDelete: false`. Deletion waits
while descendants remain, including managed children still terminating. Remove
children first. Organization deletion always requires explicit cascade approval:
Grafana/plugin resource types cannot be exhaustively enumerated. An organization with memberships (including a bootstrap admin),
built-in contact points, or other remaining resources requires explicit review.
Set `allowCascadeDelete: true` on that parent in a reviewed upgrade before
removing it if deleting those descendants is intentional. This can destroy
resources that are not listed in values, including a previously retained child.
Discovery/API failures block deletion; they are not treated as evidence of an
empty parent. Grafana and Kubernetes do not share a transaction, so avoid
concurrent manual mutations while deleting or transferring management.

### HTTP and HTTPS

HTTP service DNS inside the same Kubernetes namespace remains supported without
an opt-in. This assumes a trusted cluster/network; HTTP does **not** encrypt
Basic Auth credentials or payloads. HTTPS is also supported with normal
certificate validation. Use the platform's trusted CA mechanism for a private
CA; certificate verification is not disabled. URLs with embedded credentials,
queries or fragments are rejected, redirects are not followed, response sizes
are bounded, and upstream response bodies are not copied into status/errors.
Secret-backed credentials are read directly before each Grafana request.
Rotate the Secret in place; no restart is required. A missing, unreadable, or
incomplete Secret blocks requests without reusing old credentials. A complete
but invalid rotation returns authentication errors until corrected. Standalone
environment-variable credentials remain startup-only and require a restart.
Both Helm credential modes use reloadable Secrets.

### Refresh and remote drift

Dashboard and alert-query ConfigMap changes enqueue their referencing CRs and
participate in the resolved-input hash. User-list ConfigMaps are different:
Helm reads those during rendering, so they still require `helm upgrade`.
Successful reconciliation schedules a five-minute resync; periodic checks
reassert declared configuration and memberships without an unbounded tight loop.
Lookup failures stop writes. Missing UID-backed resources can be recreated under
the original claimed UID after confirmed absence; a different numeric ID already
occupying that UID is rejected. Explicitly selected/nested folders and numeric-only
organization/user/team identities stop with `MissingTarget` for reviewed recovery.
Detaching with acknowledged Retain remains available. Do not manually modify or
reuse claimed identities while reconciliation is in progress.

For users newly created by this operator, `orgs` is the exact desired membership
set, including an empty list for an account with no organization memberships.
Declare the configured default organization explicitly if access to it is wanted;
its name and ID are not assumed. All referenced organizations must be ready
before creation. Grafana permits zero-membership accounts. Server-admin
privileges remain separate and are not restricted by the membership list.

The operator reads Grafana's user-creation settings before creating an account.
For a nonempty list, this requires `auto_assign_org=true` and a readable,
compatible `auto_assign_org_role`. The first declared organization is the
bootstrap target, so its desired role must be at least as privileged as the
configured bootstrap role. Reorder the reviewed list if another declared
organization is the compatible bootstrap target. For an empty list, creation
requires `auto_assign_org=true` and `auto_assign_org_role=None`: Grafana briefly
associates the new user with its default organization at role None, then the
operator removes that membership. This is not atomic zero-membership creation.
The configured default organization persists; it is not a temporary organization
and this cleanup never deletes it. If cleanup is interrupted after the returned
user ID and creation provenance were durably recorded, the None membership may
remain until reconciliation retries successfully. If creation itself could not
be durably confirmed, the operator stops for the ambiguous-creation recovery
workflow below instead of guessing ownership or automatically retrying creation.
Changing an already operator-created user's list to empty does not require
another creation-settings check; membership removals must still succeed.

These creation guards are a compatibility change: configurations with
`auto_assign_org=false` previously could create a personal organization with an
Admin membership. Such new-account creation now stops for review. The operator
does not change Grafana's settings. Keep creation settings consistent across
Grafana replicas and stable during reconciliation; the API cannot atomically
combine a settings check, creation, and all membership updates.

Existing/adopted users retain memberships outside the declared or previously
managed set, including unrelated SSO-managed access. Declaring an existing
membership brings it under management even if the operator did not originally
grant it. Older users without durable creation provenance also retain this
conservative behavior, including with an empty `orgs` list. Declaring an existing
SSO identity also brings its declared server-admin flag and memberships under
management; passwords are only used during account creation.

Grafana's normal SSO/JIT behavior remains in control for identities without a
user CR managed by this operator. A new release with an empty chart `users` list
and no user ConfigMap creates no such CRs. The actual CRs are authoritative:
hand-created or outstanding user CRs remain managed even if absent from values.
Emptying a previously populated values list removes its user CRs through normal
Helm/GitOps pruning and follows their acknowledged deletion policies, defaulting
to Delete. It is not a way to preserve those accounts automatically.

Membership removals retry on failure. Grafana rejects removing or demoting an
organization's last Admin; resolve that condition before retrying. A manually
deleted managed user stops with `MissingTarget` and is not recreated. Global
removal with `Delete` deletes the identity and all its memberships. New
organizations may also contain Grafana's bootstrap administrator membership.

### Recovering a manually deleted user, team, or organization

A confirmed missing original numeric ID sets `Ready=False` with reason
`MissingTarget`. The operator stops recreating that identity, retains its CR and
claims, and retries observation periodically. A timeout, 401/403, or 5xx response
is not confirmation of deletion: fix connectivity or authentication first and
leave the declaration in place. A same-named resource with a different Grafana
ID is a different identity and is not automatically substituted.

**If the deletion was intentional:**

1. Remove the resource from its authoritative values or user ConfigMap, and
   remove references that are no longer wanted (for example team members or
   folder permissions). Review and apply the change with the normal Helm upgrade
   or GitOps synchronization, including its normal resource-pruning behavior.
2. Do not additionally delete a Helm/GitOps-managed CR by hand. For directly
   applied CR manifests, remove the CR using that installation's normal manifest
   removal workflow.
3. Wait until the CR is absent. With `Delete`, the finalizer checks the original
   target and treats confirmed absence as successful cleanup; an acknowledged
   `Retain` also completes without a Grafana mutation. Normal completion releases
   the claims, so the deleted CR no longer produces reconciliation warnings.
   If it remains terminating, inspect its condition and the operator error;
   transient errors intentionally keep the finalizer.

An organization deletion may already have destroyed its children. Remove or
update their declarations too. During child finalization, the operator checks
the original organization through Grafana's global organization API. A confirmed
404 permits local cleanup without requests scoped to that deleted organization;
a 401/403, timeout, 5xx, or mismatched identity keeps the finalizer. Acknowledged
Retain also remains available. Neither cleanup nor detachment restores destroyed
data. Prefer completing child cleanup before removing the parent declaration.

**If the deletion was accidental, choose a reviewed recovery path:**

- **Restore the original identity and data:** use a valid Grafana backup and its
  supported restoration procedure to recover the original database identities
  and related data. Coordinate reconciliation during restoration so the operator
  does not act on a partially restored database. Keep the original declarations
  and target configuration; after the original IDs are restored, reconciliation
  can resume. Creating a same-named object through the UI does not restore its
  former ID.
- **Accept new identities:** keep the affected CRs present while setting and
  confirming `deletionPolicy: Retain`, as in the two-upgrade workflow above.
  Include dependent resources or memberships that must be detached from the old
  IDs. Remove those declarations, wait for the old CRs and their claims to be
  released, then reintroduce the reviewed configuration in a later sync. Helm or
  Kubernetes creates new CR UIDs even if their names are reused. Recreate or
  adopt the parent organization first, then its dependents. The new CR can bind
  a new Grafana ID; the old CR cannot be retargeted by editing its status or
  management annotations.

Values reconstruct only configuration that was actually declared. Passwords,
SSO associations, undeclared dashboards, historical data, memberships, and
external references may require separate restoration or review. In particular,
an organization replacement does not automatically migrate old user-membership
bindings, team IDs, or child resources. Do not assume a successful recreation
recovers everything that manual deletion removed.

Finalizer removal and claim release are separate Kubernetes writes. A crash or
API failure between them can leave an orphan claim after the CR disappears.
Do not remove finalizers or claims indiscriminately. An administrator must
verify that the claim's exact former CR UID is absent, no active CR owns that
Grafana target, and the recorded server/organization/resource identity matches
the intended recovery before approving removal of that specific orphan claim.
A missing CR name alone is insufficient because a replacement may reuse it.
An uncertain user-creation attempt also requires review; do not infer ownership
from a matching email or erase its pending-creation checkpoint to force a retry.

Before a user-creation request, the operator durably records `creation-pending`.
An API error or a crash before the returned ID and creation provenance are saved
can leave that state even when the user was created successfully. Automatic
creation and destructive cleanup stop because the outcome is uncertain. Review
the actual account and intended ownership. If proceeding with fresh management
is appropriate, acknowledge `Retain` while the CR remains present, remove the
old declaration and wait for claim release, then redeclare it in a later sync.
If a matching account exists, the new CR intentionally adopts it and preserves
memberships outside the declared/previously managed set; it does not pretend the
account has proven operator-created provenance. If none exists, creation uses
the normal checked creation path. Do not manually edit origin, status, or claim
metadata to label an uncertain account as newly created.

### Upgrade notes

This release changes adopted organization/user deletion from retention to
Delete by default. Before upgrading, keep every existing declaration present and stop the old
operator so it cannot process deletions under the previous lifecycle rules.
Keep the original Grafana URL/database configuration throughout migration;
legacy status cannot prove which server originally issued an identifier.
Apply the new CRDs, then install the new operator/chart with Retain set on any
declarations that must survive removal. Confirm that only the new operator is
running and verify policy acknowledgements before removing any declarations.
Legacy status IDs are checked against their declared remote identity before
management resumes; mismatches block writes. Retain can still be acknowledged
for a mismatched legacy resource to permit a reviewed detach.
It adds a namespaced Role/RoleBinding for ConfigMap claim creation and deletion
in the operator pod namespace. Keep that namespace aligned when adapting the
plain manifests. The existing ClusterRole retains ConfigMap read and Secret
read/watch access because the operator can reconcile CRs across namespaces.
Kubernetes RBAC cannot restrict ConfigMap creation by a name prefix, so the
claim Role grants these operations on all ConfigMaps in its namespace.
No live permissions are changed by editing these manifests. Unsupported
`jsonUrl` dashboard inputs are now rejected explicitly; use `jsonModel` or
`configMapRef`. Name collisions and multiple policy entries for one organization
now fail chart rendering. Review these behavior changes before rollout.

Preload `grafana/grafana:12.3.6` in an environment where image downloads are
permitted, then run `bash hack/e2e/real-grafana.sh` with Docker and Go. The harness
never pulls images. It checks user/team lifecycle, nested-folder onboarding,
ConfigMap refresh, drift repair, and actual firing/resolved alert delivery to
an isolated receiver with synthetic query data (fake Kubernetes API). Optional
plugin/key downloads are disabled only in the fixture; signature verification
remains enabled. The separate
`hack/e2e/run.sh` suite uses disposable kind for CRD admission and the baseline
operator lifecycle. Neither script uses the caller's real Grafana data.
For standalone Kubernetes API/RBAC tests, install compatible `kube-apiserver`
and `etcd` binaries separately and run
`KUBEBUILDER_ASSETS=/path/to/bin bash hack/e2e/envtest.sh`.
This test does not download binaries, run kubelet, or use an existing kubeconfig.

---

## Grafana version compatibility

Targets **Grafana OSS 12.3+**. Notable choices made for forward compatibility:

- **Datasources use UID-based endpoints** (`/api/datasources/uid/{uid}`) for
  get/update/delete. The older numeric-ID endpoints were deprecated in Grafana
  v9 and are **disabled by default in v13**, so they are avoided.
- **Alerting uses the provisioning API** (`/api/v1/provisioning/*`) and sends
  `X-Disable-Provenance: true` on writes so provisioned resources don't become
  read-only.
- **Dashboards use `folderUid`** (not the deprecated `folderId`).

---

## Authentication

The operator authenticates to Grafana with an **admin username + password**
(HTTP Basic Auth). Org/user/datasource provisioning requires Grafana admin
privileges. Credentials are supplied through `values.yaml` in one of two ways:

```yaml
grafana:
  url: "http://grafana.monitoring.svc:3000"
  # Option 1 (preferred): reference an existing Secret
  adminCredentialsSecret:
    name: "grafana-admin-creds"
    usernameKey: "username"
    passwordKey: "password"
  # Option 2: inline (the chart creates the Secret for you)
  adminUsername: "admin"
  adminPassword: "admin"
```

Credentials are read from the Secret before each Grafana request and are never
logged. Rotate the Secret in place. Environment-variable credentials used by
standalone runs require a process restart.

---

## Installation maintenance

> **Upgrading after a CRD change.** Helm installs `kubernetes/helm/crds/` on
> `helm install` but **never upgrades or deletes those CRDs** — not on
> `helm upgrade`, and not on `helm uninstall` followed by a fresh `helm install`
> (the old CRD object survives the uninstall, so the install skips it). Until
> the CRDs are updated by hand, the API server silently prunes any newly added
> `spec` field from your CRs, and the operator reconciles the pruned spec
> without logging anything. Whenever a chart bump adds a CRD field, run:
>
> ```bash
> make helm-crds-apply    # kubectl apply -f kubernetes/helm/crds/
> ```
>
> To confirm a field survived, read it back off the live CR — if
> `kubectl get grafanadashboardfolder <name> -o yaml` does not show what you put
> in `values.yaml`, the CRD is stale.

Users are configured at the top-level `users` list; other resources are nested
under `organizations`. See the commented [values reference](kubernetes/helm/values.yaml).

### Loading users from a ConfigMap

The chart can append users from an existing ConfigMap to the users listed
directly in `values.yaml`. Configure the reference like this:

```yaml
usersConfigMapRef:
  name: grafana-users
  namespace: grafana-provisioner # optional; defaults to .Values.namespace
  key: users.yaml                # optional; defaults to users.yaml
```

The selected ConfigMap key must contain a YAML array with the same fields as
`users`:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: grafana-users
  namespace: grafana-provisioner
data:
  users.yaml: |
    - email: dev@example.com
      name: Developer
      login: dev
      orgs:
        - name: MyOrg
          role: Editor
```

Create the ConfigMap before installing or upgrading the chart. Helm reads it
with `lookup` while rendering, so the identity running Helm needs permission to
read ConfigMaps in that namespace. Use `--dry-run=server` when testing this
configuration because client-side `helm template` does not query the cluster.
ConfigMap changes take effect on the next `helm upgrade`; they do not trigger a
release update by themselves. User emails must be unique across the inline and
ConfigMap lists.

Alternatively, apply CRs directly with `kubectl apply -f` (see
`config/samples/`).

---

## Development

### Prerequisites

- Go 1.26+ (module compatibility minimum; use a current patched release for builds)
- Docker, `kubectl`, and a cluster (kind/minikube for local work)
- A running Grafana instance to point at
- `controller-gen` for codegen:
  `go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest`

### Common commands

```bash
make manifests        # Regenerate CRD YAML from kubebuilder markers
make generate         # Regenerate zz_generated.deepcopy.go
make build            # Build the manager binary
make test             # go fmt + go vet + run tests

# Run locally against your kubeconfig
make run GRAFANA_URL=http://localhost:3000 GRAFANA_ADMIN_USER=admin GRAFANA_ADMIN_PASS=admin

# Container image + deploy
make docker-build IMG=grafana-provisioner:latest
make deploy IMG=grafana-provisioner:latest
```

> If you change any `+kubebuilder:` marker in `api/v1alpha1/`, rerun
> `make manifests generate` and commit the regenerated files.

### Layout for contributors

- **Add a field to a CRD** → edit the type in `api/v1alpha1/*_types.go`, run
  `make manifests generate`, then handle it in the matching controller.
- **Add/adjust a Grafana API call** → put it in the right `pkg/grafana/*.go`
  file (return typed structs, wrap errors with `%w`) and unit-test it against an
  `httptest` server (see `pkg/grafana/*_test.go`).
- **Reconciler conventions** live in every `internal/controller/*_controller.go`:
  fetch → handle finalizer/deletion → ensure finalizer → check dependencies →
  hash/compare → create-or-update → update status. Shared helpers (hashing,
  finalizers, conditions, ownership markers) are in
  `internal/controller/helpers.go`.

### Testing

```bash
go vet ./...
go test -race -count=1 -timeout=10m ./...
bash kubernetes/helm/tests/test-general-folder-dashboards.sh
# Requires Helm 3 and PyYAML (pip install PyYAML==6.0.2).
python3 hack/verify-chart.py
python3 hack/verify-chart-inputs.py
# Standalone API server/etcd, installed separately:
KUBEBUILDER_ASSETS=/path/to/bin bash hack/e2e/envtest.sh
# Requires preloaded grafana/grafana:12.3.6 image:
bash hack/e2e/real-grafana.sh
```

- **Unit** — Grafana client methods are tested with `httptest` mock servers;
  reconciler tests use the controller-runtime fake Kubernetes client. CI runs
  `go vet`, race detection, coverage, dependency verification, and an operator
  build with both the minimum Go version declared in `go.mod` and current stable
  Go. These tests do not start a real Kubernetes API server.
- **Go vulnerability scan** — CI runs pinned govulncheck against production
  packages using the Go version from the Dockerfile, Linux/amd64 and CGO disabled.
  Reachable findings and scan errors fail the job; details remain in Actions logs.
  The module requires Go 1.26 because its networking and text dependencies do.
- **Helm** — CI lints the default chart and populated fixtures, checks General
  and named-folder dashboards, the omitted/empty/populated folder permission
  cases, inline/existing credentials, external ServiceAccounts, resource names,
  references, and equality of the nine source and chart CRD copies.
- **End-to-end** — the manual lifecycle test starts a fresh kind cluster and
  Grafana OSS 12.3.6, builds the operator's Dockerfile, installs the Helm chart,
  and checks organization, datasource, folder, and dashboard creation against
  Grafana's HTTP API. It checks General/folder placement, ownership markers,
  datasource and dashboard updates, invalid CRD field rejection, and Grafana
  deletion after Kubernetes finalizers finish.
- **Standalone Kubernetes API** — envtest exercises real CRD admission/defaults,
  namespaced claim RBAC, status-subresource behavior and Retain/finalizers. It
  uses preinstalled API-server/etcd binaries and no existing kubeconfig.
- **Disposable Grafana HTTP lifecycle** — the separate container harness tests
  all resource kinds, adoption/delete and detach/retain, nested existing folders,
  ConfigMap refresh, drift/recreation, and actual alert firing/resolution with
  delivery to a synthetic receiver. Its Kubernetes client is fake; the envtest
  and kind suites cover different boundaries.

#### GitHub Actions

The **CI** workflow runs Go, govulncheck and Helm checks on pull requests and pushes to
`main`. After this workflow is merged into the default branch, open **Actions →
CI → Run workflow** to run it manually. Leave the **Run the disposable kind and
Grafana lifecycle test** checkbox enabled to include the end-to-end test.

All jobs use standard `ubuntu-24.04` runners. There are no scheduled runs or
uploaded artifacts or dependency caches; coverage is written to the run summary.
The workflow uses GitHub's official `actions/checkout` and `actions/setup-go`,
pinned to full commit SHAs. In **Settings → Actions → General**, enter the single
comma-separated allowlist `actions/checkout@*, actions/setup-go@*` and require
full-length commit SHA pinning. Checkout does not persist credentials. Helm uses a fixed
official download verified against its published SHA-256 checksum, so no Helm
Action needs to be allowed.
Each Go job has a 20-minute timeout, Helm has 10 minutes, and the optional
end-to-end job has 25 minutes. New runs cancel older runs for the same pull
request or branch and event. Private-repository runs consume the repository
owner's included allowance, so configure an Actions spending budget if you want
to cap paid usage.

The workflow needs only `contents: read`, no repository secrets, and publishes
no images or deployments. For a public repository, **Settings → Actions →
General → Require approval for all external contributors** lets maintainers
control fork pull-request test runs. Changes to that repository setting are
separate from the workflow files.

To run the lifecycle test on a local Linux machine with Docker, kind, kubectl,
Helm 3, curl, and jq installed:

```bash
E2E_ALLOW_LOCAL=1 bash hack/e2e/run.sh
```

The script uses a separate temporary kubeconfig and removes its kind cluster on
exit. It does not use your active Kubernetes context. The credentials in
`hack/e2e/` are synthetic and intended only for this disposable test instance.

---

## Repository conventions

- Errors are wrapped with context: `fmt.Errorf("failed to create org: %w", err)`.
- Logging is structured via `logr`: `log.Info("created datasource", "name", n)`.
- Every I/O function takes `context.Context` first.
- Finalizer for all CRDs: `grafana.provisioner.io/finalizer`.
- Transient (5xx/network) errors requeue with backoff; permanent (4xx) errors
  set a `Failed` condition; unmet dependencies requeue after ~10s.

## License

This project's source code and Helm chart are distributed under the
[Apache License 2.0](LICENSE). Third-party material retains its own licenses; see
[third-party notices](THIRD_PARTY_NOTICES.md) and the
[current module inventory](docs/LICENSE_INVENTORY.md). The
[older license report](docs/LICENSE_AUDIT.md) is explicitly historical.

The maintainer does not publish or distribute prebuilt operator container images.
Build your own image using the provided Dockerfile and configure the chart to use
it. The Dockerfile is an example/default build configuration, with no promise
that a particular image will be maintained or distributed. You may modify it,
including choosing alternative builder and runtime base images for your environment.

Downstream image builders and distributors are responsible for evaluating and
satisfying the applicable licenses of their chosen base images, packages, Go
toolchain and dependencies. Preserve required notices and meet any applicable
source-availability obligations when redistributing images. The historical report's optional base-image guidance does not certify the
images you build today.
