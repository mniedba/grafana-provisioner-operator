# License audit — historical 2026-10-22 snapshot

> This report records its original assessment, versions and validation only.
> For the current selected graph and Go 1.27.3 build, use the
> [current inventory](LICENSE_INVENTORY.md) and [refreshed notices](../THIRD_PARTY_NOTICES.md).
> Historical notice identifiers may have changed when the build-specific bundle was refreshed.

Audit date: 2026-10-22. Repository: `mniedba/grafana-provisioner`.
Source baseline: `5ce941b62c32c984d476b62272fdeec166827496` (before this licensing change).

## Release assessment and distribution scope

**No unresolved licensing blocker was identified for publishing the inspected source code and Helm chart under Apache License 2.0.** The inspected Go dependency licenses are permissive, and no incorporated Grafana library or source was identified. Kubernetes material actually reproduced in generated CRDs retains its attribution and license in both the repository and the packaged chart.

The project distributes **source code and a Helm chart**. The maintainer does **not publish or distribute prebuilt operator container images**. End users build their own images. The provided Dockerfile is an example/default build configuration, with no promise that a particular container image will be maintained or distributed. Users may modify it, including replacing the builder and runtime base images with alternatives appropriate for their environments.

The project must preserve the Apache license and applicable third-party notices for material included in its source and chart. Referencing a Go module or a Docker base image does not mean that its source or image layers are included in those distributions. The root Go notices bundle is retained as a conservative attribution inventory and aid for downstream builds; it is not a representation that dependencies are vendored or that a prebuilt image is supplied.

Downstream users building, modifying or redistributing images are responsible for evaluating their actual base images, installed packages, toolchain and linked dependencies and satisfying the applicable terms. Redistribution can require retaining notices and making corresponding source available in the form required by a component's license. Those duties depend on the actual material and use/distribution; a private build alone does not automatically require publishing source. Replacing a base image or toolchain can change the applicable obligations and the required notice inventory.

The base-image GPL/MPL/ad-hoc findings below remain **REVIEW for downstream image redistribution**. They are optional guidance for the observed default-image snapshot, not blockers to publishing the project's source or chart. The project does not redistribute those OS/data packages through its source or chart. CI-only images/tool payloads are also not distributed with either artifact, and incomplete inventories of those payloads do not establish a source/Helm publication obstacle.

Classifications used throughout:

- **PASS**: no identified licensing obstacle for the specific inspected component and usage, subject to the cited obligations. This does not waive those obligations.
- **REVIEW**: an uncertainty or interpretation issue in the stated scope. Downstream/optional REVIEW items do not gate the project's source/Helm release, and unverified components are not labeled PASS.
- **BLOCKER**: a confirmed incompatibility or demonstrated unmet licensing requirement for the distribution being assessed. No unresolved BLOCKER was identified for the source code or Helm chart.

No dependency version, application/reconciliation behavior, Helm behavior, CI workflow, existing Git history, repository visibility, or merge state is changed. The default Dockerfile carries legal documents into a locally built image; the chart has its own LICENSE and Kubernetes notice because repository-root documents are otherwise outside a Helm package.

## Methodology and reproducibility

1. Inspected every tracked manifest/dependency source: `go.mod`, the original `go.sum`, Dockerfile, Makefile, the sole GitHub workflow, install/e2e scripts, chart metadata/templates/CRDs/examples, local source, generation boilerplate, and documentation. Searched for copyright, license, SPDX, copied/generated markers, image references, external URLs, vendor trees, submodules, bundled binaries/assets and additional language manifests.
2. Used Go 1.22.12, matching the final Go 1.22 patch series, with `GOTOOLCHAIN=local`. Enumerated `go list -m -json all`; enumerated `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go list -deps -json ./cmd` separately from `go list -deps -test -json ./...`. Classified 153 selected dependency modules as 57 linked, 1 additional test-only, and 95 graph-only. Graph-only means selected by the module graph but not imported in these configurations; it is not evidence of binary incorporation. Five dependencies are direct in go.mod.
3. Downloaded exact selected module versions and examined their actual license files, not only package-site/SPDX metadata. Separately examined all 46 original go.sum-only historical module/version pairs, distinct from the selected graph. The original go.sum contains 123 unique module/version pairs; sums of `/go.mod` alone are not evidence that source is linked or shipped. No `replace` directive or vendored module tree was found. Exact-version Go proxy archives linked in the inventory are the authoritative source snapshots used; the archive paths in the table identify the reviewed legal files.
4. Ran Google's `go-licenses` v1.6.0 on the operator and cross-checked classifications against module-cache license texts, nested legal files, upstream NOTICE files, and linked-source copyright headers. The separate inventory extends beyond that tool's reachable package coverage. License text is preserved in `THIRD_PARTY_NOTICES.md`; the report describes exceptions and limitations rather than treating classifier output as legal certainty.
5. Cross-checked CI tools against their exact upstream revision/release license files. Inspected the runtime base image by fetching OCI manifests and all digest-verified amd64 layers, reading actual Debian package records and shipped copyright/license texts without executing the image. Builder/CI environments are distinguished from files that would be included in a downstream-built image.

Representative reproduction commands (use a temporary worktree/module cache; `go mod download all` can add checksum entries even with readonly build flags, so compare and retain the original dependency files):

```sh
go version
go list -m -json all
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go list -deps -json ./cmd
go list -deps -test -json ./...
go mod download -json all
go mod verify
# Install audit tooling outside the project module:
GOBIN=/tmp/license-tools go install github.com/google/go-licenses@v1.6.0
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 /tmp/license-tools/go-licenses report ./cmd
```

## First-party license, provenance, and copied/generated material

The root `LICENSE` is the complete, unmodified [ASF Apache License 2.0 text](https://www.apache.org/licenses/LICENSE-2.0.txt). The README links it. Existing **`Copyright 2024.`** lines remain unchanged in `hack/boilerplate.go.txt` and `api/v1alpha1/zz_generated.deepcopy.go`; no author, organization, holder or replacement year has been invented. The official license appendix remains an unmodified template. No conflicting existing licensing statement was found, and no blanket SPDX-header change was made.

**REVIEW — incomplete copyright metadata, not an identified source/Helm blocker:** the original lines name no holder. They first appeared in implementation commit `94e3308` in the original repository (historical reference, not part of this repository's history), before this PR. The commit date does not establish the copyright year, and the history supplies no reliable basis to declare the lines erroneous. They are therefore preserved. The duplicate added to the README by the first PR revision is removed; it established no additional ownership information. Adding a holder, changing the year or removing an original notice requires maintainer input confirming the intended correction. No such change is needed to fix an identified Apache incompatibility in the current source/chart.

Source/header inspection cannot establish ownership of every contribution or unmarked copied snippet. That is a general audit limitation, not evidence of a rights dispute or a mandatory new approval gate. Any later evidence of unauthorized copied material would need investigation; none was identified here.

The original tree has 89 tracked files and no vendor directory, submodules, bundled binaries, image/font assets, or third-party dashboard catalog. `pkg/grafana` uses Go standard-library HTTP/JSON packages and local request/response structs. No Grafana module imports, generated Grafana SDK markers, or attributed copied Grafana source were identified; this is an inspection result, not proof of independent authorship. User-supplied inline JSON/ConfigMaps can have their own rights and are not covered by licensing this repository; the tracked examples are minimal synthetic configuration.

Generated CRDs reproduce Kubernetes type descriptions (for example APIVersion and Kind) from [apimachinery v0.30.1 `pkg/apis/meta/v1/types.go`](https://github.com/kubernetes/apimachinery/blob/v0.30.1/pkg/apis/meta/v1/types.go), with `Copyright 2015 The Kubernetes Authors.` and Apache-2.0 terms. All nine chart CRDs match their `config/crd/bases` counterparts. Kubernetes attribution is included in root and chart notices, and the chart carries its own complete Apache license. The deepcopy file already retains its generated-code marker and original notice. The generator's license does not automatically establish the license of every possible generated input/output.

## Direct dependencies

All five direct modules are linked into the operator. **PASS** applies to their inspected permissive licenses, subject to preserving the applicable license/copyright/NOTICE material included in the notices bundle.

| Module | Version | License | Primary source | Finding |
| --- | --- | --- | --- | --- |
| `k8s.io/api` | `v0.30.1` | Apache-2.0 | [upstream LICENSE](https://github.com/kubernetes/api/blob/v0.30.1/LICENSE) | PASS |
| `k8s.io/apiextensions-apiserver` | `v0.30.1` | Apache-2.0 | [upstream LICENSE](https://github.com/kubernetes/apiextensions-apiserver/blob/v0.30.1/LICENSE) | PASS |
| `k8s.io/apimachinery` | `v0.30.1` | Apache-2.0 AND BSD-3-Clause | [upstream LICENSE](https://github.com/kubernetes/apimachinery/blob/v0.30.1/LICENSE) | PASS |
| `k8s.io/client-go` | `v0.30.1` | Apache-2.0 AND BSD-3-Clause | [upstream LICENSE](https://github.com/kubernetes/client-go/blob/v0.30.1/LICENSE) | PASS |
| `sigs.k8s.io/controller-runtime` | `v0.18.4` | Apache-2.0 | [upstream LICENSE](https://github.com/kubernetes-sigs/controller-runtime/blob/v0.18.4/LICENSE) | PASS |

## Transitive dependencies and noteworthy licenses

The selected module inventory below includes both the direct dependencies above and all indirect/graph-only modules. Their inspected terms comprise Apache-2.0, MIT, BSD-2-Clause, BSD-3-Clause and ISC, with mixed-license source exceptions detailed below. No unknown/missing root license or identified GPL/AGPL/LGPL/MPL/SSPL/BUSL license was found in the inspected selected Go module legal files or the 46 historical checksum-only versions. This conclusion is limited to those inspected snapshots and configurations, not every possible future build or upstream source fragment.

Noteworthy nested terms require keeping more than a module-level SPDX label:

- `gopkg.in/yaml.v2` and `gopkg.in/yaml.v3` include the MIT libyaml port alongside Apache-2.0 material; retain `LICENSE.libyaml` and/or the combined `NOTICE` as present at that version.
- `sigs.k8s.io/yaml` includes both MIT and Go Authors BSD-3-Clause terms. Prometheus common includes a BSD-3-Clause goautoneg component; graph-only CEL also includes a BSD-3-Clause exception in its combined LICENSE. `sigs.k8s.io/json` and Kubernetes forked Go code include BSD-3-Clause sections alongside Apache-2.0. Exact nested legal files are listed below and preserved where linked.
- Apache modules may supply a `NOTICE` independently of `LICENSE`. The bundle preserves relevant upstream NOTICE texts, including Prometheus and YAML material, and source copyright notices rather than inventing a single owner.
- Go's standard library/runtime and its vendored packages contribute code to the static binary. Their Go BSD license, supplemental patent grant and relevant source-specific notices are included separately in the notices. Go source includes additional notices such as fiat-crypto; the top-level Go license alone does not summarize every source exception.
- `github.com/evanphx/json-patch` v4.12.0+incompatible is test-only through the fake Kubernetes client; the `/v5` module is linked. Module graph membership alone does not establish redistribution of all etcd/CEL/OpenTelemetry/gRPC dependencies.

A supplemental phrase search read approximately 214 MB of selected module source/documentation files for named GPL/LGPL/AGPL/MPL/SSPL/BUSL/Commons Clause markers and found none. It is an additional detection heuristic, not proof that all source provenance or legal terms have been captured.

## Go selected-module inventory

Inspected 153 selected dependency module archives. `linked` means a package is reachable by the linux/amd64 CGO-disabled `./cmd` build; it does not imply every file in the module is shipped. `test-only` means reachable only with repository tests; `graph-only` means selected by the module graph but absent from both package traversals. The standard library is separate. Status concerns identified license compatibility of the inspected license texts, with attribution obligations retained; authorship/provenance and artifact obligations are discussed separately.

Each source link is the exact upstream-published Go module archive, fetched through the official Go module proxy. `go mod verify` cross-checks the module cache; license files inside the archive are listed. Nested license files were inspected as well. This inventory is not a claim that every source fragment has independently proven provenance.

| Module | Version | License(s) | Scope | Status | Source evidence |
| --- | --- | --- | --- | --- | --- |
| `cloud.google.com/go/compute` | `v1.20.1` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/cloud.google.com/go/compute/@v/v1.20.1.zip) |
| `cloud.google.com/go/compute/metadata` | `v0.2.3` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/cloud.google.com/go/compute/metadata/@v/v0.2.3.zip) |
| `github.com/NYTimes/gziphandler` | `v1.1.1` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/!n!y!times/gziphandler/@v/v1.1.1.zip) |
| `github.com/alecthomas/kingpin/v2` | `v2.3.2` | MIT | graph-only | PASS | [`COPYING`](https://proxy.golang.org/github.com/alecthomas/kingpin/v2/@v/v2.3.2.zip) |
| `github.com/alecthomas/units` | `v0.0.0-20211218093645-b94a6e3cc137` | MIT | graph-only | PASS | [`COPYING`](https://proxy.golang.org/github.com/alecthomas/units/@v/v0.0.0-20211218093645-b94a6e3cc137.zip) |
| `github.com/antlr/antlr4/runtime/Go/antlr/v4` | `v4.0.0-20230305170008-8188dc5388df` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/antlr/antlr4/runtime/!go/antlr/v4/@v/v4.0.0-20230305170008-8188dc5388df.zip) |
| `github.com/armon/go-socks5` | `v0.0.0-20160902184237-e75332964ef5` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/armon/go-socks5/@v/v0.0.0-20160902184237-e75332964ef5.zip) |
| `github.com/asaskevich/govalidator` | `v0.0.0-20190424111038-f61b66f89f4a` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/asaskevich/govalidator/@v/v0.0.0-20190424111038-f61b66f89f4a.zip) |
| `github.com/beorn7/perks` | `v1.0.1` | MIT | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/beorn7/perks/@v/v1.0.1.zip) |
| `github.com/blang/semver/v4` | `v4.0.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/blang/semver/v4/@v/v4.0.0.zip) |
| `github.com/cenkalti/backoff/v4` | `v4.2.1` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/cenkalti/backoff/v4/@v/v4.2.1.zip) |
| `github.com/cespare/xxhash/v2` | `v2.2.0` | MIT | linked | PASS | [`LICENSE.txt`](https://proxy.golang.org/github.com/cespare/xxhash/v2/@v/v2.2.0.zip) |
| `github.com/coreos/go-semver` | `v0.3.1` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/coreos/go-semver/@v/v0.3.1.zip) |
| `github.com/coreos/go-systemd/v22` | `v22.5.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/coreos/go-systemd/v22/@v/v22.5.0.zip) |
| `github.com/creack/pty` | `v1.1.9` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/creack/pty/@v/v1.1.9.zip) |
| `github.com/davecgh/go-spew` | `v1.1.1` | ISC | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/davecgh/go-spew/@v/v1.1.1.zip) |
| `github.com/dustin/go-humanize` | `v1.0.1` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/dustin/go-humanize/@v/v1.0.1.zip) |
| `github.com/emicklei/go-restful/v3` | `v3.11.0` | MIT | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/emicklei/go-restful/v3/@v/v3.11.0.zip) |
| `github.com/evanphx/json-patch` | `v4.12.0+incompatible` | BSD-3-Clause | test-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/evanphx/json-patch/@v/v4.12.0+incompatible.zip) |
| `github.com/evanphx/json-patch/v5` | `v5.9.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/evanphx/json-patch/v5/@v/v5.9.0.zip) |
| `github.com/felixge/httpsnoop` | `v1.0.3` | MIT | graph-only | PASS | [`LICENSE.txt`](https://proxy.golang.org/github.com/felixge/httpsnoop/@v/v1.0.3.zip) |
| `github.com/fsnotify/fsnotify` | `v1.7.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/fsnotify/fsnotify/@v/v1.7.0.zip) |
| `github.com/fxamacker/cbor/v2` | `v2.6.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/fxamacker/cbor/v2/@v/v2.6.0.zip) |
| `github.com/go-kit/log` | `v0.2.1` | MIT | graph-only | PASS | [`LICENSE`, `term/LICENSE`](https://proxy.golang.org/github.com/go-kit/log/@v/v0.2.1.zip) |
| `github.com/go-logfmt/logfmt` | `v0.5.1` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/go-logfmt/logfmt/@v/v0.5.1.zip) |
| `github.com/go-logr/logr` | `v1.4.1` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/go-logr/logr/@v/v1.4.1.zip) |
| `github.com/go-logr/stdr` | `v1.2.2` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/go-logr/stdr/@v/v1.2.2.zip) |
| `github.com/go-logr/zapr` | `v1.3.0` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/go-logr/zapr/@v/v1.3.0.zip) |
| `github.com/go-openapi/jsonpointer` | `v0.19.6` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/go-openapi/jsonpointer/@v/v0.19.6.zip) |
| `github.com/go-openapi/jsonreference` | `v0.20.2` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/go-openapi/jsonreference/@v/v0.20.2.zip) |
| `github.com/go-openapi/swag` | `v0.22.3` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/go-openapi/swag/@v/v0.22.3.zip) |
| `github.com/go-task/slim-sprig` | `v0.0.0-20230315185526-52ccab3ef572` | MIT | graph-only | PASS | [`LICENSE.txt`](https://proxy.golang.org/github.com/go-task/slim-sprig/@v/v0.0.0-20230315185526-52ccab3ef572.zip) |
| `github.com/gogo/protobuf` | `v1.3.2` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/gogo/protobuf/@v/v1.3.2.zip) |
| `github.com/golang-jwt/jwt/v4` | `v4.5.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/golang-jwt/jwt/v4/@v/v4.5.0.zip) |
| `github.com/golang/groupcache` | `v0.0.0-20210331224755-41bb18bfe9da` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/golang/groupcache/@v/v0.0.0-20210331224755-41bb18bfe9da.zip) |
| `github.com/golang/protobuf` | `v1.5.4` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/golang/protobuf/@v/v1.5.4.zip) |
| `github.com/google/btree` | `v1.0.1` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/google/btree/@v/v1.0.1.zip) |
| `github.com/google/cel-go` | `v0.17.8` | Apache-2.0 AND BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/google/cel-go/@v/v0.17.8.zip) |
| `github.com/google/gnostic-models` | `v0.6.8` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/google/gnostic-models/@v/v0.6.8.zip) |
| `github.com/google/go-cmp` | `v0.6.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/google/go-cmp/@v/v0.6.0.zip) |
| `github.com/google/gofuzz` | `v1.2.0` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/google/gofuzz/@v/v1.2.0.zip) |
| `github.com/google/pprof` | `v0.0.0-20210720184732-4bb14d4b1be1` | Apache-2.0 AND BSD-3-Clause | graph-only | PASS | [`LICENSE`, `third_party/d3/LICENSE`, `third_party/svgpan/LICENSE`, `third_party/d3flamegraph/LICENSE`](https://proxy.golang.org/github.com/google/pprof/@v/v0.0.0-20210720184732-4bb14d4b1be1.zip) |
| `github.com/google/uuid` | `v1.3.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/google/uuid/@v/v1.3.0.zip) |
| `github.com/gorilla/websocket` | `v1.5.0` | BSD-2-Clause AND MIT | graph-only | PASS | [`LICENSE`, `examples/autobahn/server.go`](https://proxy.golang.org/github.com/gorilla/websocket/@v/v1.5.0.zip) |
| `github.com/gregjones/httpcache` | `v0.0.0-20180305231024-9cad4c3443a7` | MIT | graph-only | PASS | [`LICENSE.txt`](https://proxy.golang.org/github.com/gregjones/httpcache/@v/v0.0.0-20180305231024-9cad4c3443a7.zip) |
| `github.com/grpc-ecosystem/go-grpc-middleware` | `v1.3.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/grpc-ecosystem/go-grpc-middleware/@v/v1.3.0.zip) |
| `github.com/grpc-ecosystem/go-grpc-prometheus` | `v1.2.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/grpc-ecosystem/go-grpc-prometheus/@v/v1.2.0.zip) |
| `github.com/grpc-ecosystem/grpc-gateway` | `v1.16.0` | Apache-2.0 AND BSD-3-Clause | graph-only | PASS | [`LICENSE.txt`, `third_party/googleapis/LICENSE`, `internal/casing/LICENSE.md`](https://proxy.golang.org/github.com/grpc-ecosystem/grpc-gateway/@v/v1.16.0.zip) |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | `v2.16.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE.txt`, `internal/casing/LICENSE.md`](https://proxy.golang.org/github.com/grpc-ecosystem/grpc-gateway/v2/@v/v2.16.0.zip) |
| `github.com/imdario/mergo` | `v0.3.6` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/imdario/mergo/@v/v0.3.6.zip) |
| `github.com/inconshreveable/mousetrap` | `v1.1.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/inconshreveable/mousetrap/@v/v1.1.0.zip) |
| `github.com/jessevdk/go-flags` | `v1.4.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/jessevdk/go-flags/@v/v1.4.0.zip) |
| `github.com/jonboulle/clockwork` | `v0.2.2` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/jonboulle/clockwork/@v/v0.2.2.zip) |
| `github.com/josharian/intern` | `v1.0.0` | MIT | linked | PASS | [`license.md`](https://proxy.golang.org/github.com/josharian/intern/@v/v1.0.0.zip) |
| `github.com/jpillora/backoff` | `v1.0.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/jpillora/backoff/@v/v1.0.0.zip) |
| `github.com/json-iterator/go` | `v1.1.12` | MIT | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/json-iterator/go/@v/v1.1.12.zip) |
| `github.com/julienschmidt/httprouter` | `v1.3.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/julienschmidt/httprouter/@v/v1.3.0.zip) |
| `github.com/kisielk/errcheck` | `v1.5.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/kisielk/errcheck/@v/v1.5.0.zip) |
| `github.com/kisielk/gotool` | `v1.0.0` | BSD-3-Clause AND MIT | graph-only | PASS | [`LICENSE`, `LEGAL`](https://proxy.golang.org/github.com/kisielk/gotool/@v/v1.0.0.zip) |
| `github.com/kr/pretty` | `v0.3.1` | MIT | graph-only | PASS | [`License`](https://proxy.golang.org/github.com/kr/pretty/@v/v0.3.1.zip) |
| `github.com/kr/pty` | `v1.1.1` | MIT | graph-only | PASS | [`License`](https://proxy.golang.org/github.com/kr/pty/@v/v1.1.1.zip) |
| `github.com/kr/text` | `v0.2.0` | MIT | graph-only | PASS | [`License`](https://proxy.golang.org/github.com/kr/text/@v/v0.2.0.zip) |
| `github.com/mailru/easyjson` | `v0.7.7` | BSD-3-Clause AND MIT | linked | PASS | [`LICENSE`, `parser/modulepath.go`](https://proxy.golang.org/github.com/mailru/easyjson/@v/v0.7.7.zip) |
| `github.com/matttproud/golang_protobuf_extensions` | `v1.0.4` | Apache-2.0 AND BSD-3-Clause | linked | PASS | [`LICENSE`, `testdata/test.proto`](https://proxy.golang.org/github.com/matttproud/golang_protobuf_extensions/@v/v1.0.4.zip) |
| `github.com/moby/spdystream` | `v0.2.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/moby/spdystream/@v/v0.2.0.zip) |
| `github.com/modern-go/concurrent` | `v0.0.0-20180306012644-bacd9c7ef1dd` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/modern-go/concurrent/@v/v0.0.0-20180306012644-bacd9c7ef1dd.zip) |
| `github.com/modern-go/reflect2` | `v1.0.2` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/modern-go/reflect2/@v/v1.0.2.zip) |
| `github.com/munnerz/goautoneg` | `v0.0.0-20191010083416-a7dc8b61c822` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/munnerz/goautoneg/@v/v0.0.0-20191010083416-a7dc8b61c822.zip) |
| `github.com/mwitkow/go-conntrack` | `v0.0.0-20190716064945-2f068394615f` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/mwitkow/go-conntrack/@v/v0.0.0-20190716064945-2f068394615f.zip) |
| `github.com/mxk/go-flowrate` | `v0.0.0-20140419014527-cca7078d478f` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/mxk/go-flowrate/@v/v0.0.0-20140419014527-cca7078d478f.zip) |
| `github.com/onsi/ginkgo/v2` | `v2.17.1` | BSD-2-Clause AND MIT | graph-only | PASS | [`LICENSE`, `ginkgo/internal/gocovmerge.go`](https://proxy.golang.org/github.com/onsi/ginkgo/v2/@v/v2.17.1.zip) |
| `github.com/onsi/gomega` | `v1.32.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/onsi/gomega/@v/v1.32.0.zip) |
| `github.com/peterbourgon/diskv` | `v2.0.1+incompatible` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/peterbourgon/diskv/@v/v2.0.1+incompatible.zip) |
| `github.com/pkg/errors` | `v0.9.1` | BSD-2-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/pkg/errors/@v/v0.9.1.zip) |
| `github.com/pmezard/go-difflib` | `v1.0.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/pmezard/go-difflib/@v/v1.0.0.zip) |
| `github.com/prometheus/client_golang` | `v1.16.0` | Apache-2.0 AND MIT | linked | PASS | [`LICENSE`, `prometheus/internal/almost_equal.go`](https://proxy.golang.org/github.com/prometheus/client_golang/@v/v1.16.0.zip) |
| `github.com/prometheus/client_model` | `v0.4.0` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/prometheus/client_model/@v/v0.4.0.zip) |
| `github.com/prometheus/common` | `v0.44.0` | Apache-2.0 AND BSD-3-Clause | linked | PASS | [`LICENSE`, `internal/bitbucket.org/ww/goautoneg/README.txt`](https://proxy.golang.org/github.com/prometheus/common/@v/v0.44.0.zip) |
| `github.com/prometheus/procfs` | `v0.12.0` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/prometheus/procfs/@v/v0.12.0.zip) |
| `github.com/rogpeppe/go-internal` | `v1.10.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/rogpeppe/go-internal/@v/v1.10.0.zip) |
| `github.com/sirupsen/logrus` | `v1.9.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/sirupsen/logrus/@v/v1.9.0.zip) |
| `github.com/soheilhy/cmux` | `v0.1.5` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/soheilhy/cmux/@v/v0.1.5.zip) |
| `github.com/spf13/cobra` | `v1.7.0` | Apache-2.0 | graph-only | PASS | [`LICENSE.txt`](https://proxy.golang.org/github.com/spf13/cobra/@v/v1.7.0.zip) |
| `github.com/spf13/pflag` | `v1.0.5` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/github.com/spf13/pflag/@v/v1.0.5.zip) |
| `github.com/stoewer/go-strcase` | `v1.2.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/stoewer/go-strcase/@v/v1.2.0.zip) |
| `github.com/stretchr/objx` | `v0.5.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/stretchr/objx/@v/v0.5.0.zip) |
| `github.com/stretchr/testify` | `v1.8.4` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/stretchr/testify/@v/v1.8.4.zip) |
| `github.com/tmc/grpc-websocket-proxy` | `v0.0.0-20220101234140-673ab2c3ae75` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/tmc/grpc-websocket-proxy/@v/v0.0.0-20220101234140-673ab2c3ae75.zip) |
| `github.com/x448/float16` | `v0.8.4` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/x448/float16/@v/v0.8.4.zip) |
| `github.com/xhit/go-str2duration/v2` | `v2.1.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/xhit/go-str2duration/v2/@v/v2.1.0.zip) |
| `github.com/xiang90/probing` | `v0.0.0-20190116061207-43a291ad63a2` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/xiang90/probing/@v/v0.0.0-20190116061207-43a291ad63a2.zip) |
| `github.com/yuin/goldmark` | `v1.2.1` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/github.com/yuin/goldmark/@v/v1.2.1.zip) |
| `go.etcd.io/bbolt` | `v1.3.8` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.etcd.io/bbolt/@v/v1.3.8.zip) |
| `go.etcd.io/etcd/api/v3` | `v3.5.10` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/api/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/client/pkg/v3` | `v3.5.10` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/client/pkg/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/client/v2` | `v2.305.10` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/client/v2/@v/v2.305.10.zip) |
| `go.etcd.io/etcd/client/v3` | `v3.5.10` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/client/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/pkg/v3` | `v3.5.10` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/pkg/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/raft/v3` | `v3.5.10` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/raft/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/server/v3` | `v3.5.10` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/server/v3/@v/v3.5.10.zip) |
| `go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc` | `v0.42.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc/@v/v0.42.0.zip) |
| `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` | `v0.44.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp/@v/v0.44.0.zip) |
| `go.opentelemetry.io/otel` | `v1.19.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/exporters/otlp/otlptrace` | `v1.19.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/exporters/otlp/otlptrace/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc` | `v1.19.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/metric` | `v1.19.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/metric/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/sdk` | `v1.19.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/sdk/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/trace` | `v1.19.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/trace/@v/v1.19.0.zip) |
| `go.opentelemetry.io/proto/otlp` | `v1.0.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/proto/otlp/@v/v1.0.0.zip) |
| `go.uber.org/goleak` | `v1.3.0` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/go.uber.org/goleak/@v/v1.3.0.zip) |
| `go.uber.org/multierr` | `v1.11.0` | MIT | linked | PASS | [`LICENSE.txt`](https://proxy.golang.org/go.uber.org/multierr/@v/v1.11.0.zip) |
| `go.uber.org/zap` | `v1.26.0` | MIT | linked | PASS | [`LICENSE.txt`](https://proxy.golang.org/go.uber.org/zap/@v/v1.26.0.zip) |
| `golang.org/x/crypto` | `v0.21.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/crypto/@v/v0.21.0.zip) |
| `golang.org/x/exp` | `v0.0.0-20220722155223-a9213eeb770e` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/exp/@v/v0.0.0-20220722155223-a9213eeb770e.zip) |
| `golang.org/x/mod` | `v0.15.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/mod/@v/v0.15.0.zip) |
| `golang.org/x/net` | `v0.23.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/net/@v/v0.23.0.zip) |
| `golang.org/x/oauth2` | `v0.12.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/oauth2/@v/v0.12.0.zip) |
| `golang.org/x/sync` | `v0.6.0` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/sync/@v/v0.6.0.zip) |
| `golang.org/x/sys` | `v0.18.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/sys/@v/v0.18.0.zip) |
| `golang.org/x/term` | `v0.18.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/term/@v/v0.18.0.zip) |
| `golang.org/x/text` | `v0.14.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/text/@v/v0.14.0.zip) |
| `golang.org/x/time` | `v0.3.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/time/@v/v0.3.0.zip) |
| `golang.org/x/tools` | `v0.18.0` | BSD-3-Clause AND MIT | graph-only | PASS | [`LICENSE`, `cmd/getgo/LICENSE`](https://proxy.golang.org/golang.org/x/tools/@v/v0.18.0.zip) |
| `golang.org/x/xerrors` | `v0.0.0-20220907171357-04be3eba64a2` | BSD-3-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/golang.org/x/xerrors/@v/v0.0.0-20220907171357-04be3eba64a2.zip) |
| `gomodules.xyz/jsonpatch/v2` | `v2.4.0` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/gomodules.xyz/jsonpatch/v2/@v/v2.4.0.zip) |
| `google.golang.org/appengine` | `v1.6.7` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/google.golang.org/appengine/@v/v1.6.7.zip) |
| `google.golang.org/genproto` | `v0.0.0-20230803162519-f966b187b2e5` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/google.golang.org/genproto/@v/v0.0.0-20230803162519-f966b187b2e5.zip) |
| `google.golang.org/genproto/googleapis/api` | `v0.0.0-20230726155614-23370e0ffb3e` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/google.golang.org/genproto/googleapis/api/@v/v0.0.0-20230726155614-23370e0ffb3e.zip) |
| `google.golang.org/genproto/googleapis/rpc` | `v0.0.0-20230822172742-b8732ec3820d` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/google.golang.org/genproto/googleapis/rpc/@v/v0.0.0-20230822172742-b8732ec3820d.zip) |
| `google.golang.org/grpc` | `v1.58.3` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/google.golang.org/grpc/@v/v1.58.3.zip) |
| `google.golang.org/protobuf` | `v1.33.0` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/google.golang.org/protobuf/@v/v1.33.0.zip) |
| `gopkg.in/check.v1` | `v1.0.0-20201130134442-10cb98267c6c` | BSD-2-Clause | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/gopkg.in/check.v1/@v/v1.0.0-20201130134442-10cb98267c6c.zip) |
| `gopkg.in/inf.v0` | `v0.9.1` | BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/gopkg.in/inf.v0/@v/v0.9.1.zip) |
| `gopkg.in/natefinch/lumberjack.v2` | `v2.2.1` | MIT | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/gopkg.in/natefinch/lumberjack.v2/@v/v2.2.1.zip) |
| `gopkg.in/yaml.v2` | `v2.4.0` | Apache-2.0 AND MIT | linked | PASS | [`LICENSE.libyaml`, `LICENSE`](https://proxy.golang.org/gopkg.in/yaml.v2/@v/v2.4.0.zip) |
| `gopkg.in/yaml.v3` | `v3.0.1` | Apache-2.0 AND MIT | linked | PASS | [`LICENSE`](https://proxy.golang.org/gopkg.in/yaml.v3/@v/v3.0.1.zip) |
| `k8s.io/api` | `v0.30.1` | Apache-2.0 | direct; linked | PASS | [`LICENSE`](https://proxy.golang.org/k8s.io/api/@v/v0.30.1.zip) |
| `k8s.io/apiextensions-apiserver` | `v0.30.1` | Apache-2.0 | direct; linked | PASS | [`LICENSE`](https://proxy.golang.org/k8s.io/apiextensions-apiserver/@v/v0.30.1.zip) |
| `k8s.io/apimachinery` | `v0.30.1` | Apache-2.0 AND BSD-3-Clause | direct; linked | PASS | [`LICENSE`, `third_party/forked/golang/LICENSE`](https://proxy.golang.org/k8s.io/apimachinery/@v/v0.30.1.zip) |
| `k8s.io/apiserver` | `v0.30.1` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/k8s.io/apiserver/@v/v0.30.1.zip) |
| `k8s.io/client-go` | `v0.30.1` | Apache-2.0 AND BSD-3-Clause | direct; linked | PASS | [`LICENSE`, `third_party/forked/golang/LICENSE`](https://proxy.golang.org/k8s.io/client-go/@v/v0.30.1.zip) |
| `k8s.io/code-generator` | `v0.30.1` | Apache-2.0 AND BSD-3-Clause | graph-only | PASS | [`LICENSE`, `third_party/forked/golang/LICENSE`](https://proxy.golang.org/k8s.io/code-generator/@v/v0.30.1.zip) |
| `k8s.io/component-base` | `v0.30.1` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/k8s.io/component-base/@v/v0.30.1.zip) |
| `k8s.io/gengo/v2` | `v2.0.0-20240228010128-51d4e06bde70` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/k8s.io/gengo/v2/@v/v2.0.0-20240228010128-51d4e06bde70.zip) |
| `k8s.io/klog/v2` | `v2.120.1` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/k8s.io/klog/v2/@v/v2.120.1.zip) |
| `k8s.io/kms` | `v0.30.1` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/k8s.io/kms/@v/v0.30.1.zip) |
| `k8s.io/kube-openapi` | `v0.0.0-20240228011516-70dd3763d340` | Apache-2.0 AND BSD-3-Clause | linked | PASS | [`LICENSE`, `pkg/validation/validate/LICENSE`, `pkg/validation/spec/LICENSE`, `pkg/validation/errors/LICENSE`, `pkg/validation/strfmt/LICENSE`, `pkg/internal/third_party/go-json-experiment/json/LICENSE`](https://proxy.golang.org/k8s.io/kube-openapi/@v/v0.0.0-20240228011516-70dd3763d340.zip) |
| `k8s.io/utils` | `v0.0.0-20230726121419-3b25d923346b` | Apache-2.0 AND BSD-3-Clause | linked | PASS | [`LICENSE`, `inotify/LICENSE`, `third_party/forked/golang/LICENSE`, `internal/third_party/forked/golang/LICENSE`](https://proxy.golang.org/k8s.io/utils/@v/v0.0.0-20230726121419-3b25d923346b.zip) |
| `sigs.k8s.io/apiserver-network-proxy/konnectivity-client` | `v0.29.0` | Apache-2.0 | graph-only | PASS | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/apiserver-network-proxy/konnectivity-client/@v/v0.29.0.zip) |
| `sigs.k8s.io/controller-runtime` | `v0.18.4` | Apache-2.0 | direct; linked | PASS | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/controller-runtime/@v/v0.18.4.zip) |
| `sigs.k8s.io/json` | `v0.0.0-20221116044647-bc3834ca7abd` | Apache-2.0 AND BSD-3-Clause | linked | PASS | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/json/@v/v0.0.0-20221116044647-bc3834ca7abd.zip) |
| `sigs.k8s.io/structured-merge-diff/v4` | `v4.4.1` | Apache-2.0 | linked | PASS | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/structured-merge-diff/v4/@v/v4.4.1.zip) |
| `sigs.k8s.io/yaml` | `v1.3.0` | BSD-3-Clause AND MIT | linked | PASS | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/yaml/@v/v1.3.0.zip) |

### Notes from manual license-text inspection

- All 153 selected dependency modules have root license texts in their exact-version module archives. No GPL/AGPL/LGPL/MPL/SSPL/BUSL license was found in those root or named nested license files. A named-license scan does not guarantee that every source file or fixture follows its module’s root license.
- `gopkg.in/yaml.v2` has Apache-2.0 plus MIT for libyaml-ported files in `LICENSE.libyaml`; `gopkg.in/yaml.v3` embeds both licenses in its root `LICENSE`. These are cumulative file-specific obligations, not a blanket choice of either license.
- `sigs.k8s.io/json` explicitly licenses `internal/golang/*` under BSD-3-Clause and other files under Apache-2.0, within the root `LICENSE`.
- Kubernetes modules preserve BSD-3-Clause licenses for forked Go code under `third_party/forked/golang`, `internal/third_party/forked/golang`, and kube-openapi’s `pkg/internal/third_party/go-json-experiment/json`; retain these with Apache notices.
- `github.com/google/pprof` (graph-only) carries d3 and svgpan BSD-3-Clause licenses and d3flamegraph Apache-2.0; `go-kit/log/term` has a distinct MIT copyright.
- Root NOTICE files found: CoreOS go-semver and go-systemd, matttproud/golang_protobuf_extensions, moby/spdystream, four Prometheus modules, google.golang.org/grpc, and YAML v2/v3. Only include required notices for components actually redistributed; preserving extra applicable notices is acceptable.

- Additional file-specific license exceptions retained: `sigs.k8s.io/yaml` root LICENSE includes MIT and Go Authors BSD-3-Clause; `prometheus/common/internal/bitbucket.org/ww/goautoneg` is BSD-3-Clause under its README/source header; `google/cel-go` root LICENSE adds Go Authors BSD-3-Clause for `common/types/pb/equal.go`.

- Additional nonproduction exceptions: `kisielk/gotool/LEGAL` documents BSD-3-Clause copied Go matcher code; `easyjson/parser/modulepath.go` embeds BSD-3-Clause; `golang_protobuf_extensions/testdata/test.proto` embeds BSD-3-Clause; Ginkgo CLI `ginkgo/internal/gocovmerge.go` embeds BSD-2-Clause. These packages/files are not linked into the production operator.

- `prometheus/client_golang/prometheus/internal/almost_equal.go` preserves Björn Rabenstein’s MIT license for copied beorn7/floats code in a package compiled for the operator; retain its header in notices. Unlinked Gorilla Autobahn example and x/tools goyacc command also carry MIT text alongside their BSD module roots.

### Versions present only in the original go.sum

The original `go.sum` at audit commit has **123 distinct module/version pairs**; **46 are not selected** by `go list -m all`. These are historical checksum entries, not evidence that their code is linked, shipped, or even used in the selected build graph. Every one of these 46 exact-version module archives was downloaded independently outside the repository and its actual root license text inspected. The versioned Go module proxy archive links below identify the inspected license files. Downloading these archives did not add them to the application's dependency graph. `go.sum` is not itself a dependency manifest.

These root license determinations identify no licensing obstacle for the historical entries. They are not blanket declarations covering every nested test fixture or all vendored files in those upstream repositories. In particular, historical `golang.org/x/tools` archives include named third-party licenses: the 2018 revision has `third_party/webcomponents/LICENSE` (BSD-3-Clause), `third_party/typescript/LICENSE` (Apache-2.0), and `third_party/moduleloader/LICENSE` (MIT); all four historical revisions have `cmd/getgo/LICENSE` (BSD-3-Clause). These named nested license texts were also inspected and no copyleft text was found among them. Reaudit their used files and preserve those notices if any of these versions is subsequently selected or redistributed. Historical `yaml.v2 v2.2.8` has an Apache root license plus MIT `LICENSE.libyaml`; the old `yaml.v3` revision explicitly assigns MIT to the libyaml port and Apache-2.0 to the remaining files. The Go project's `PATENTS` grants are supplemental to BSD licensing.

| Module | Version | Observed license | Exact-version license source | Finding |
| --- | --- | --- | --- | --- |
| `github.com/davecgh/go-spew` | `v1.1.0` | ISC | [archive](https://proxy.golang.org/github.com/davecgh/go-spew/@v/v1.1.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/golang/protobuf` | `v1.2.0` | BSD-3-Clause | [archive](https://proxy.golang.org/github.com/golang/protobuf/@v/v1.2.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/golang/protobuf` | `v1.3.1` | BSD-3-Clause | [archive](https://proxy.golang.org/github.com/golang/protobuf/@v/v1.3.1.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/google/go-cmp` | `v0.5.9` | BSD-3-Clause | [archive](https://proxy.golang.org/github.com/google/go-cmp/@v/v0.5.9.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/google/gofuzz` | `v1.0.0` | Apache-2.0 | [archive](https://proxy.golang.org/github.com/google/gofuzz/@v/v1.0.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/kr/pretty` | `v0.2.1` | MIT | [archive](https://proxy.golang.org/github.com/kr/pretty/@v/v0.2.1.zip) — `License` | PASS (historical checksum only) |
| `github.com/kr/text` | `v0.1.0` | MIT | [archive](https://proxy.golang.org/github.com/kr/text/@v/v0.1.0.zip) — `License` | PASS (historical checksum only) |
| `github.com/modern-go/concurrent` | `v0.0.0-20180228061459-e0a39a4cb421` | Apache-2.0 | [archive](https://proxy.golang.org/github.com/modern-go/concurrent/@v/v0.0.0-20180228061459-e0a39a4cb421.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/stretchr/objx` | `v0.1.0` | MIT | [archive](https://proxy.golang.org/github.com/stretchr/objx/@v/v0.1.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/stretchr/objx` | `v0.4.0` | MIT | [archive](https://proxy.golang.org/github.com/stretchr/objx/@v/v0.4.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/stretchr/testify` | `v1.3.0` | MIT | [archive](https://proxy.golang.org/github.com/stretchr/testify/@v/v1.3.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/stretchr/testify` | `v1.7.1` | MIT | [archive](https://proxy.golang.org/github.com/stretchr/testify/@v/v1.7.1.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/stretchr/testify` | `v1.8.0` | MIT | [archive](https://proxy.golang.org/github.com/stretchr/testify/@v/v1.8.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/stretchr/testify` | `v1.8.1` | MIT | [archive](https://proxy.golang.org/github.com/stretchr/testify/@v/v1.8.1.zip) — `LICENSE` | PASS (historical checksum only) |
| `github.com/yuin/goldmark` | `v1.1.27` | MIT | [archive](https://proxy.golang.org/github.com/yuin/goldmark/@v/v1.1.27.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/crypto` | `v0.0.0-20190308221718-c2843e01d9a2` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/crypto/@v/v0.0.0-20190308221718-c2843e01d9a2.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/crypto` | `v0.0.0-20191011191535-87dc89f01550` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/crypto/@v/v0.0.0-20191011191535-87dc89f01550.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/crypto` | `v0.0.0-20200622213623-75b288015ac9` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/crypto/@v/v0.0.0-20200622213623-75b288015ac9.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/mod` | `v0.2.0` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/mod/@v/v0.2.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/mod` | `v0.3.0` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/mod/@v/v0.3.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/net` | `v0.0.0-20190404232315-eb5bcb51f2a3` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/net/@v/v0.0.0-20190404232315-eb5bcb51f2a3.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/net` | `v0.0.0-20190603091049-60506f45cf65` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/net/@v/v0.0.0-20190603091049-60506f45cf65.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/net` | `v0.0.0-20190620200207-3b0461eec859` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/net/@v/v0.0.0-20190620200207-3b0461eec859.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/net` | `v0.0.0-20200226121028-0de0cce0169b` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/net/@v/v0.0.0-20200226121028-0de0cce0169b.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/net` | `v0.0.0-20201021035429-f5854403a974` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/net/@v/v0.0.0-20201021035429-f5854403a974.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/sync` | `v0.0.0-20181221193216-37e7f081c4d4` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/sync/@v/v0.0.0-20181221193216-37e7f081c4d4.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/sync` | `v0.0.0-20190423024810-112230192c58` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/sync/@v/v0.0.0-20190423024810-112230192c58.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/sync` | `v0.0.0-20190911185100-cd5d95a43a6e` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/sync/@v/v0.0.0-20190911185100-cd5d95a43a6e.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/sync` | `v0.0.0-20201020160332-67f06af15bc9` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/sync/@v/v0.0.0-20201020160332-67f06af15bc9.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/sys` | `v0.0.0-20190215142949-d0b11bdaac8a` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/sys/@v/v0.0.0-20190215142949-d0b11bdaac8a.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/sys` | `v0.0.0-20190412213103-97732733099d` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/sys/@v/v0.0.0-20190412213103-97732733099d.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/sys` | `v0.0.0-20200930185726-fdedc70b468f` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/sys/@v/v0.0.0-20200930185726-fdedc70b468f.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/text` | `v0.3.0` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/text/@v/v0.3.0.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/text` | `v0.3.2` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/text/@v/v0.3.2.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/text` | `v0.3.3` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/text/@v/v0.3.3.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/tools` | `v0.0.0-20180917221912-90fa682c2a6e` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/tools/@v/v0.0.0-20180917221912-90fa682c2a6e.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/tools` | `v0.0.0-20191119224855-298f0cb1881e` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/tools/@v/v0.0.0-20191119224855-298f0cb1881e.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/tools` | `v0.0.0-20200619180055-7c47624df98f` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/tools/@v/v0.0.0-20200619180055-7c47624df98f.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/tools` | `v0.0.0-20210106214847-113979e3529a` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/tools/@v/v0.0.0-20210106214847-113979e3529a.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/xerrors` | `v0.0.0-20190717185122-a985d3407aa7` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/xerrors/@v/v0.0.0-20190717185122-a985d3407aa7.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/xerrors` | `v0.0.0-20191011141410-1b5146add898` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/xerrors/@v/v0.0.0-20191011141410-1b5146add898.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/xerrors` | `v0.0.0-20191204190536-9bdfabe68543` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/xerrors/@v/v0.0.0-20191204190536-9bdfabe68543.zip) — `LICENSE` | PASS (historical checksum only) |
| `golang.org/x/xerrors` | `v0.0.0-20200804184101-5ec99f83aff1` | BSD-3-Clause | [archive](https://proxy.golang.org/golang.org/x/xerrors/@v/v0.0.0-20200804184101-5ec99f83aff1.zip) — `LICENSE` | PASS (historical checksum only) |
| `gopkg.in/check.v1` | `v0.0.0-20161208181325-20d25e280405` | BSD-2-Clause | [archive](https://proxy.golang.org/gopkg.in/check.v1/@v/v0.0.0-20161208181325-20d25e280405.zip) — `LICENSE` | PASS (historical checksum only) |
| `gopkg.in/yaml.v2` | `v2.2.8` | Apache-2.0 AND MIT | [archive](https://proxy.golang.org/gopkg.in/yaml.v2/@v/v2.2.8.zip) — `LICENSE.libyaml, NOTICE, LICENSE` | PASS (historical checksum only) |
| `gopkg.in/yaml.v3` | `v3.0.0-20200313102051-9f266ea9e77c` | Apache-2.0 AND MIT | [archive](https://proxy.golang.org/gopkg.in/yaml.v3/@v/v3.0.0-20200313102051-9f266ea9e77c.zip) — `NOTICE, LICENSE` | PASS (historical checksum only) |

All 46 archives supplied a root license; no unknown or missing root license was encountered in this historical subset. Their full source trees were not exhaustively subjected to legal provenance review.

## Optional downstream guidance: example Dockerfile and base-image snapshot

This section records the base-image snapshot inspected on the audit date as optional guidance for downstream builders/distributors. The project supplies the Dockerfile as source, not the referenced images or their OS/data packages. The table's REVIEW findings concern a downstream choice to redistribute an image containing those packages, and do not prevent source/Helm publication. A user may replace either base image; this snapshot does not assess replacement images.

The Dockerfile builds with `golang:1.22`, `CGO_ENABLED=0`, and copies only `/workspace/manager` from the builder into `gcr.io/distroless/static:nonroot`. This change also copies the project LICENSE and THIRD_PARTY_NOTICES.md from the build context into `/usr/share/doc/grafana-provisioner/`; it preserves the base image legal files. There are no `apt`, `apk`, `pip`, or other package installation commands in either stage. Builder OS packages are not copied into the final image. Go runtime/standard-library code does enter the binary and needs Go attribution (BSD-3-Clause; [Go 1.22.12 LICENSE](https://github.com/golang/go/blob/go1.22.12/LICENSE)); compiler/toolchain use alone does not transfer every builder OS license to the output. The builder tag is mutable. The original package-layer audit did not inventory its OS packages. The build verification below observed Go 1.22.12 and builder index `sha256:1cf6c45ba39db9fd6db16922041d074a63c935556a05c5ccb62d181034df7f02`; this is an observation, not a pinned FROM reference. Its full OS/dependency inventory remains unverified, and redistribution of the builder itself would need separate review. The project does not distribute that builder image.

`gcr.io/distroless/static:nonroot` is a mutable tag and resolved on this audit date to:

- Multi-platform index: `sha256:d62067879de890a1def9da0e7766b7d20810a5e5555cef8506b752437d7a3e88` ([registry index](https://gcr.io/v2/distroless/static/manifests/sha256:d62067879de890a1def9da0e7766b7d20810a5e5555cef8506b752437d7a3e88)).
- Linux/amd64 manifest: `sha256:d4df213e27178b79e05ee2bdf8a23d8c54baab3b5a0dc083b039ad9929fa4219` ([registry manifest](https://gcr.io/v2/distroless/static/manifests/sha256:d4df213e27178b79e05ee2bdf8a23d8c54baab3b5a0dc083b039ad9929fa4219)).
- Config: `sha256:25ed42daeaa44e1970e4afe6819ea10e2d91d0219e97d3ca4203e83111609818` ([registry blob](https://gcr.io/v2/distroless/static/blobs/sha256:25ed42daeaa44e1970e4afe6819ea10e2d91d0219e97d3ca4203e83111609818)). Config history identifies Debian trixie/13 package layers and separate Distroless rootfs/passwd/home/group/tmp/nsswitch/os-release/cacerts layers; there is no upstream source commit label.

The following are the **actual package records in the observed image**, not inferred `Depends:` packages. The status records retain Debian dependencies such as openssl/debconf that are not present in this filtered image. No libc, libssl, shell, package manager or BusyBox executable was found in the layer file listing. The upstream Distroless [image contents documentation](https://github.com/GoogleContainerTools/distroless/blob/main/base/README.md), [static assembly code](https://github.com/GoogleContainerTools/distroless/blob/main/static/static.bzl), and [Apache-2.0 project license](https://github.com/GoogleContainerTools/distroless/blob/main/LICENSE) describe the image project; they do not replace the package licenses below.

| Package in observed example base | Recorded version | Shipped copyright determination | Downstream finding and obligation |
| --- | --- | --- | --- |
| `base-files` | `13.8+deb13u7` | `GPL-2+` for package files; common GNU license documents have a verbatim-copy permission | **REVIEW** for GPL coverage/source form of shipped data and documentation; preserve package copyright and GPL-2 text. License documents named AGPL/LGPL/GFDL are text copies, not evidence that a program under each license is installed. |
| `netbase` | `6.5` | `GPL-2` (version 2 only in shipped copyright) | **REVIEW**: `/etc/ethertypes`, `/etc/protocols`, `/etc/rpc`, `/etc/services` are separate OS data, not linked operator code. Determine whether shipped editable files are complete preferred source; preserve copyright/GPL-2 and meet any applicable source requirement. A separate GPL source offer is not automatically required just because the package metadata says GPL when source-form data may already be shipped. |
| `ca-certificates` | `20250419+deb13u1` | `MPL-2.0` for Mozilla `certdata.txt`/`nssckbi.h`; `GPL-2+` for package build/install scripts and packaging | **REVIEW**: observed image ships the compiled/concatenated certificate bundle and package copyright, but not `usr/sbin/update-ca-certificates` or those GPL scripts. Determine MPL scope/source-form availability for the actual Mozilla certificate data used; provide exact matching source retrieval information where required. Do not attribute the GPL packaging scripts to the binary or claim they are shipped merely from package metadata. |
| `tzdata` | `2026c-0+deb13u1` | IANA, public domain | **PASS** for observed data, with package notices retained. |
| `tzdata-legacy` | `2026c-0+deb13u1` | IANA, public domain | **PASS** for observed data, with package notices retained. |
| `media-types` | `13.0.0` | `Copyright: public-domain`; `License: ad-hoc`, text: "This package contains public information compiled from around the 'net and many people." | **REVIEW**: authoritative package text is present, but the nonstandard declaration and provenance should not silently be normalized into a verified standard SPDX license. |

The image already retains `/usr/share/doc/{base-files,netbase,tzdata,tzdata-legacy,media-types,ca-certificates}/copyright` and `/usr/share/common-licenses/GPL-2`, `/usr/share/common-licenses/MPL-2.0` (among other common license texts). These are carried into the operator image by the unchanged base layers. Keeping these files is necessary; root project notices must not relicense the OS components as Apache-2.0.

Primary package evidence is in these exact digest-addressed layer tar blobs. Each contains the named package's `usr/share/doc/<package>/copyright` and `var/lib/dpkg/status.d/<package>` records:

| Package | Registry layer source |
| --- | --- |
| `base-files` | [sha256:2cc7ee286bf3a9e6af5f71756d7fc8e22e23ce65fec9047d774511ffcef79fa8](https://gcr.io/v2/distroless/static/blobs/sha256:2cc7ee286bf3a9e6af5f71756d7fc8e22e23ce65fec9047d774511ffcef79fa8) |
| `netbase` | [sha256:c172f21841dff4c8cf45cde46589c1c2616cefe7e819965e92e6d3475c428aa0](https://gcr.io/v2/distroless/static/blobs/sha256:c172f21841dff4c8cf45cde46589c1c2616cefe7e819965e92e6d3475c428aa0) |
| `tzdata` | [sha256:218cf840d0d95a86231eb9d33d26ac8a520a4299c6096cb70a0c2fb2a87c9e0a](https://gcr.io/v2/distroless/static/blobs/sha256:218cf840d0d95a86231eb9d33d26ac8a520a4299c6096cb70a0c2fb2a87c9e0a) |
| `tzdata-legacy` | [sha256:f6069939f718601b38d25ec5ed5631ed047e4da24acec2e252f8f29d251be718](https://gcr.io/v2/distroless/static/blobs/sha256:f6069939f718601b38d25ec5ed5631ed047e4da24acec2e252f8f29d251be718) |
| `media-types` | [sha256:d6b1b89eccacc15c2420b2776d72c1dae334a00805ed9af54bf2f71e4d536f28](https://gcr.io/v2/distroless/static/blobs/sha256:d6b1b89eccacc15c2420b2776d72c1dae334a00805ed9af54bf2f71e4d536f28) |
| `ca-certificates` | [sha256:ec1b04bf2eb2122e86781f791b03ea0cf6588694e0f4a88245250224c186cdf0](https://gcr.io/v2/distroless/static/blobs/sha256:ec1b04bf2eb2122e86781f791b03ea0cf6588694e0f4a88245250224c186cdf0) |

The GPL/MPL components above are separable OS/data components in a downstream-built image. This inventory establishes no GPL/MPL code linked into the Go operator and no confirmed requirement to license the operator under those licenses. A downstream distributor choosing to include those components must determine and satisfy their applicable redistribution/source/notice conditions for the actual image, including any matching-source instructions required. No unmet source obligation is inferred merely from package license labels. These investigations are not prerequisites to publishing the source repository or Helm chart. Mutable tags make this a snapshot rather than verification of every build; users can select alternatives, and no base reference/version/tag was changed for this task.

## Helm, generated files and Grafana

`kubernetes/helm/Chart.yaml` has no `dependencies:` entries; no `Chart.lock`, `charts/` bundle or vendored subchart is tracked. Its deployment template deploys only the configured operator image; it does not deploy/bundle Grafana. Templates render the repository's CRs and generation copies the repository's CRDs. Helm/Sprig template functions are executed by Helm; their implementations are not embedded in the chart. Kubernetes schema descriptions are generated from Apache-2.0 Kubernetes Go types: keep applicable Kubernetes attributions and the project LICENSE when packaging a chart independently of the source repository. A root LICENSE alone will not automatically be present in a `helm package kubernetes/helm` archive; include the license/notices with chart packaging.

The generated `api/v1alpha1/zz_generated.deepcopy.go` explicitly retains the repository's `Copyright 2024.`/Apache header; `Makefile` uses Apache-2.0 controller-tools `v0.15.0` to produce it. Kubernetes generation metadata and CRD descriptions are consistent with the declared generation path. No tracked `vendor/`, copied Grafana SDK, third-party dashboard JSON collection, embedded Grafana binaries or license-labelled Grafana source was identified. This file inspection does not prove original authorship of every local file; any unmarked copied material discovered later needs a provenance review. No such licensing issue was identified in the inspected source/chart.

`pkg/grafana/` uses the Go standard `net/http` client and local DTOs. Grafana is an external HTTP service; no Grafana Go module is declared. The e2e fixture alone runs `grafana/grafana:12.3.6`, whose [exact Grafana upstream license](https://github.com/grafana/grafana/blob/v12.3.6/LICENSE) is **AGPL-3.0**. **PASS for the identified API-only separation**: this is not an AGPL library linked into the operator. **REVIEW for any future Grafana modification/repackaging/redistribution**: preserve its license/notices and satisfy corresponding-source/network-use requirements where they apply. The image's full OS/plugin dependency inventory was not audited; it is a CI-only external service and is neither copied into the final operator image nor bundled by the Helm chart. Do not claim that using a Grafana API relicenses the operator, or that publishing the operator fulfills the license obligations of a Grafana distribution. Configured external dashboard URLs, ConfigMaps and user-supplied JSON can have independent licenses and require review before bundling/sharing; tracked examples use minimal synthetic dashboard data.

## CI/build/development inventory

The following exact configured tools were cross-checked against upstream license text. They are used for development/CI and are not copied into source, the operator binary, chart, or final image as executable tools. PASS here means no identified licensing obstacle to that usage, not verification of every bundled transitive dependency inside the tool binary/action:

| Component and configured revision | License and authoritative source | Finding |
| --- | --- | --- |
| `actions/checkout` `3d3c42e5aac5ba805825da76410c181273ba90b1` (comment v7.0.1) | [MIT](https://github.com/actions/checkout/blob/3d3c42e5aac5ba805825da76410c181273ba90b1/LICENSE), GitHub, Inc. and contributors | **PASS**, executed CI action, not redistributed by repo |
| `actions/setup-go` `b7ad1dad31e06c5925ef5d2fc7ad053ef454303e` (comment v7.0.0) | [MIT](https://github.com/actions/setup-go/blob/b7ad1dad31e06c5925ef5d2fc7ad053ef454303e/LICENSE), GitHub, Inc. and contributors | **PASS**, executed CI action |
| Helm `v3.19.0` downloaded/checksummed by `hack/ci/setup-helm.sh` | [Apache-2.0](https://github.com/helm/helm/blob/v3.19.0/LICENSE) | **PASS**, chart rendering/lint tool |
| kind `v0.33.0`, downloaded/checksummed in CI | [Apache-2.0](https://github.com/kubernetes-sigs/kind/blob/v0.33.0/LICENSE) | **PASS**, disposable cluster tool |
| PyYAML `6.0.2`, installed in CI venv | [MIT](https://github.com/yaml/pyyaml/blob/6.0.2/LICENSE) | **PASS** for inspected PyYAML source terms and CI use; **REVIEW** for unverified optional compiled libyaml/wheel payload, no redistribution here |
| `sigs.k8s.io/controller-tools/cmd/controller-gen@v0.15.0` in Makefile | [Apache-2.0](https://github.com/kubernetes-sigs/controller-tools/blob/v0.15.0/LICENSE) | **PASS**, generated-code tool; actual existing local `controller-gen` can vary because Makefile reuses it |
| Go `1.22.0` minimum / `stable` in CI, `golang:1.22` builder | [BSD-3-Clause Go license](https://github.com/golang/go/blob/go1.22.12/LICENSE); version-specific source exceptions need Go audit | **REVIEW** for mutable toolchain identities; Go runtime attribution required in binary notices |
| `kindest/node:v1.34.11@sha256:44e222ee2132dab25ff87301682f89eb82c7880ea3a1bf543bfe9708fd08d67d` | kind project [Apache-2.0](https://github.com/kubernetes-sigs/kind/blob/v0.33.0/LICENSE); Kubernetes `v1.34.11` [Apache-2.0](https://github.com/kubernetes/kubernetes/blob/v1.34.11/LICENSE); node image also contains OS/runtime components with their own licenses | **REVIEW**, nested image not fully inventoried; CI-only, no operator redistribution |
| Ubuntu GitHub-hosted runner `ubuntu-24.04` and preinstalled Docker/kubectl/git/bash/curl/jq/python/pip/venv/coreutils/tar/make/awk | Multi-component environment; exact package versions not fixed by repo or verified. Representative upstream licenses: [Docker CLI Apache-2.0](https://github.com/docker/cli/blob/v27.5.1/LICENSE), [kubectl Apache-2.0](https://github.com/kubernetes/kubernetes/blob/v1.34.11/LICENSE), [curl curl license](https://github.com/curl/curl/blob/curl-8_11_1/COPYING), [jq COPYING](https://github.com/jqlang/jq/blob/jq-1.7.1/COPYING) (MIT code plus bundled/auxiliary notices). Git/Bash/GNU coreutils/Make include GPL licenses; Python is under PSF terms. | **REVIEW** for exact versions/full host inventory, development use only. Their GPL programs are not linked/copied into operator output. Do not call the whole runner or Docker environment Apache-2.0. |

The only tracked workflow is `.github/workflows/ci.yml`; the project does not distribute its CI/tool binaries, runner images, builder images, kind nodes or Grafana through the source or chart. Their incomplete nested inventories are scope limitations, not source/Helm publication blockers. A downstream party redistributing any of those artifacts must separately assess its complete version-specific inventory and attribution/source obligations.


## Attribution and redistribution responsibilities

The project retains `THIRD_PARTY_NOTICES.md`, including exact upstream legal texts, source-specific notices and attribution for the observed linked Go packages and Go 1.22.12 runtime, to support builds and downstream compliance. Identical texts may be referenced once within that bundle. Dependencies remain separately licensed, and the inventory does not imply that their full source/binaries are included in the repository. MIT/BSD/ISC copyright/license/disclaimer requirements and Apache license/NOTICE requirements apply when the relevant material is redistributed. The chart's smaller notices file covers Kubernetes descriptions actually reproduced in its CRDs.

- **Project source distribution:** include the root LICENSE, notices and existing applicable source headers. Preserve relevant upstream attribution and mark modifications where required. The Apache license covers project material without replacing third-party terms.
- **Project Helm distribution:** include `kubernetes/helm/LICENSE` and `kubernetes/helm/THIRD_PARTY_NOTICES.md` in the chart archive. The chart references a user-configured image; it contains no operator image layers or Grafana distribution. Its Kubernetes attribution is independent of a downstream image's compliance obligations.
- **Downstream binaries and images:** the maintainer supplies no prebuilt operator images. A downstream distributor must retain the applicable project/third-party legal documents, assess the exact incorporated components and meet any applicable source-availability obligations. The default Dockerfile includes LICENSE and THIRD_PARTY_NOTICES.md at `/usr/share/doc/grafana-provisioner/`; users changing the build remain responsible for preserving applicable legal material, including required notices from their chosen bases. Reassess the notice inventory when changing Go, modules, architecture, CGO, build tags, packages or bases; the current bundle does not certify every alternative build.
- **CI/build tools and external services:** the project references or executes these without distributing their executable code in the source or chart. Execution of a GPL tool or Grafana HTTP API use does not establish that its license governs the operator. Anyone repackaging those tools/services must separately satisfy their terms.

Apache-2.0 includes an express contributor patent grant and patent-litigation termination terms; a permissive license is not a non-infringement warranty. Preserve BSD non-endorsement clauses. These licenses do not grant Grafana or other upstream trademark rights. No SSPL/BUSL/commercial-use restriction was identified in the inspected Go legal texts; this statement does not extend to unreviewed plugins, Enterprise components or future downstream images.

## Remaining uncertainties by distribution scope

| Scope and finding | Classification | Responsibility and next action |
| --- | --- | --- |
| Project source/chart: no identified incompatible included material or unfulfilled attribution requirement | PASS; no unresolved BLOCKER identified | Keep the Apache LICENSE, source notices and chart legal documents with the respective distributions. |
| Original incomplete `Copyright 2024.` metadata | REVIEW — maintainer metadata input | Original notices are preserved. A verified holder/year correction or authorization to remove the original lines needs maintainer input. The incomplete line itself is not an identified Apache source/chart blocker. |
| General source provenance | REVIEW — audit limitation | No unauthorized copied material or rights dispute was identified. Inspection cannot prove every fragment's authorship; investigate any concrete new evidence. This is not a new publication approval requirement. |
| Downstream image: GPL `base-files 13.8+deb13u7` and `netbase 6.5` data/source form | REVIEW — optional downstream guidance | A distributor choosing this base determines whether shipped data is complete source and supplies any source/offer/instructions required by the actual material and distribution. Not a project source/chart release condition. |
| Downstream image: MPL `ca-certificates 20250419+deb13u1` certificate-data source and `media-types 13.0.0` ad-hoc terms | REVIEW — optional downstream guidance | The downstream distributor evaluates exact matching source, preserves required notices and resolves nonstandard terms for their chosen components. No PASS is asserted for these unresolved terms. |
| Mutable default image/toolchain identities and alternative builds | REVIEW — downstream inventory scope | Users may replace builder/runtime images. Record the actual identities and reassess applicable terms for a chosen build/distribution. Pinning or replacing a base is not required to publish the source/chart, and no base reference is changed here. |
| Unverified nested payloads of CI-only Grafana/kind/builder/runner images, Actions/tool binaries and PyYAML wheel/libyaml selection | REVIEW — not project-distributed artifacts | Root license checks do not verify every nested component. No full clearance is claimed; complete that inventory if a downstream party redistributes those artifacts. Their ordinary CI use does not establish a source/chart licensing blocker. |
| Downstream standalone binaries, different architectures/CGO/build tags or modified dependencies | REVIEW — downstream build scope | Recompute actual dependencies and carry all applicable legal material if distributing such outputs. The project distributes source and the chart. |

No dependency removal, upgrade, replacement or base-image pinning is required by the identified source/chart findings. Optional image guidance is retained without making downstream redistribution obligations prerequisites for project publication.

## Automated scanning limitations

`go-licenses` classifies reachable Go libraries, not the full module graph, historical go.sum entries, Docker OS packages, Helm archive contents, action payloads, or external services. Its classifications are cross-checked above with exact source legal files. A module root license is not conclusive for nested exceptions or unattributed copied code. The independent inventory inspects named nested license files and the notices bundle includes applicable linked-source notices; neither process proves provenance of every source fragment.

The report produced 63 classified library roots, including the project itself (29 Apache-2.0, 22 BSD-3-Clause, 10 MIT, 1 ISC, 1 BSD-2-Clause), with no UNKNOWN license label. These are library-root rows, not 63 independent modules. Its labels simplify mixed files: yaml.v2 is labeled Apache and yaml.v3 MIT, but each contains Apache and MIT material. `sigs.k8s.io/yaml` is labeled MIT but its LICENSE also includes BSD-3-Clause material; Prometheus common also has a nested BSD goautoneg component. The manual inventory retains those distinctions. Of 70 scanner-saved files, 69 complete texts appear in the legal bundle/project LICENSE; the remaining goautoneg README has its complete copyright/BSD terms preserved through the equivalent bundled source header.

The scanner warns that it cannot inspect non-Go assembly for further dependencies in `github.com/modern-go/reflect2`, `github.com/cespare/xxhash/v2`, and `golang.org/x/sys/unix`. The linux/amd64 CGO-disabled package inventory and module legal/source notices were inspected separately. The selected reflect2 assembly files are empty; inspected xxhash/x/sys assembly references Go assembly headers/runtime/syscalls, with no additional native library identified. These warnings limit dependency detection; they are not missing-license PASS results. No assumption is made that an unknown tool classification is permissive.

The scanner also warns that the main module has no version and its generated HEAD license URL may be wrong. The newly added local LICENSE was checked directly against the official ASF text; the report does not rely on that guessed URL.

Registry manifest links require OCI content negotiation; for example:

```sh
curl -fSL -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json' \
  https://gcr.io/v2/distroless/static/manifests/sha256:d4df213e27178b79e05ee2bdf8a23d8c54baab3b5a0dc083b039ad9929fa4219
```

Registry/package inventory also has limits: distro metadata can describe packaging scripts/dependencies absent from filtered Distroless layers, and source-vs-object interpretation of data files requires review. Conversely, a Distroless project Apache license does not establish the licenses of its OS/data contents. The digest snapshot does not cover past/future tags. License-file searches and phrase scanning can miss unusual terms, generated fragments, or unmarked third-party code. Automated output alone is not legal clearance.

## Validation results

The following checks were recorded during the initial PR audit. This distribution-model revision changes documentation only; the application, dependencies, original headers, LICENSE files and Dockerfile remain unchanged. Additional chart/document checks and the Docker build verification are recorded below.

- **PASS:** root LICENSE downloaded directly from the ASF URL, complete and unchanged (SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`); chart LICENSE is byte-identical. Existing copyright/header text is preserved.
- **PASS:** `go mod verify`; `go test -p 2 ./...`; `go vet -p 2 ./...`; `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -p 2 -o <temporary-path> ./cmd`, using Go 1.22.12. Build/test outputs remained outside the repository.
- **PASS with documented limitations:** `go-licenses report ./cmd` and `go-licenses save ./cmd` exited successfully. Manual cross-check retained mixed-license and nested source terms beyond the tool's single-label classifications; the warnings and exact scope are documented above.
- **PASS:** Helm v3.19.0 (official download/checksum verified), `helm lint --strict kubernetes/helm`, the existing General-folder regression script, and `python3 hack/verify-chart.py`. Rendered fixtures/references/permissions/credentials and all nine CRD copies validated.
- **PASS:** created a temporary `helm package` archive, confirmed its LICENSE and chart notices are included and byte-identical to the source copies; checked all 345 internal notices links; shell syntax checks and `git diff --check` passed.
- **PASS:** `go.mod` and `go.sum` remain byte-identical to the audited baseline. Their SHA-256 values are respectively `5f4f9ec58fe55f647c7afd3bfc57097aebd57929ff05eb1cd65b5105da9db982` and `b7b839ccff66600e3a358c2e58b8a34747c97318439ee93fc67e8d1e2663614e`. No application Go file or dependency version changed.

### Distribution-model revision checks

**PASS:** reran Helm strict lint, the existing General-folder regression script and `hack/verify-chart.py`; repackaged the chart and compared its LICENSE and chart notices byte-for-byte with the source. All notice anchors and `git diff --check` pass. Both complete Apache LICENSE files, the root notices from its component index onward, the chart's quoted Kubernetes notice, and both original incomplete copyright lines remain unchanged. Application code, dependencies, chart behavior, CI workflows and the Dockerfile/base references are unchanged.

### Docker build and generated-image verification

The managed local Docker runtime is available (Docker 28.4.0, linux/amd64). The **unchanged repository Dockerfile attempt did not succeed**: it pulled both configured bases, then `go mod download` failed with `x509: certificate signed by unknown authority`. The managed network's TLS-intercepting proxy CA was not trusted by the upstream builder. This is a documented environment trust limitation; no successful unmodified-Dockerfile build is claimed.

**PASS for a temporary trust-adapted build and artifact inspection:** a temporary Dockerfile outside the repository changed only the two RUN steps to mount the session CA bundle as a BuildKit secret and set `SSL_CERT_FILE=/run/secrets/proxy_ca` for those commands. The download/compiler commands, stages, bases, CGO/OS/architecture, final COPY instructions, user and entrypoint were unchanged. TLS verification stayed enabled; no certificate, package, base reference or trust configuration was added to the repository Dockerfile. The temporary RUN forms were:

```dockerfile
RUN --mount=type=secret,id=proxy_ca,required=true SSL_CERT_FILE=/run/secrets/proxy_ca go mod download
RUN --mount=type=secret,id=proxy_ca,required=true SSL_CERT_FILE=/run/secrets/proxy_ca CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -o manager cmd/main.go
```

The adapted build used `docker build --secret id=proxy_ca,src=/etc/ssl/certs/ca-certificates.crt -f <temporary-Dockerfile> ...`. Its final local image ID was `sha256:b7fd2c5f1029664f3f2cee51e869e9a9e6b4030eca5d2d2243dc7060ff66080a`. Binary build metadata confirmed Go 1.22.12 with CGO disabled on linux/amd64. The configured user remained `65532:65532`, with entrypoint `/manager`. The observed runtime index matched the snapshot documented above; neither base was pinned or replaced.

Files extracted from a stopped inspection container matched the final source byte-for-byte. Their filesystem metadata was root-owned mode `0644`, readable by the configured nonroot user, using normal checkout permissions:

| Image path | Verified SHA-256 |
| --- | --- |
| `/usr/share/doc/grafana-provisioner/LICENSE` | `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30` |
| `/usr/share/doc/grafana-provisioner/THIRD_PARTY_NOTICES.md` | `823955099ecebb98e9f4b0b9efbb740ef497ea62af2efeb4f3f0e711126e0ce7` |

The final image contained no `/run/secrets/proxy_ca` file or environment setting pointing to it. Its certificate bundle was byte-identical to the original audited Distroless bundle; the session CA did not persist. Existing base copyright and GPL-2/MPL-2.0 license documents remained present. Inspection containers were removed. No image was pushed, and this local check creates no image maintenance/distribution commitment or licensing clearance for other downstream builds.

The disposable Kubernetes/Grafana e2e deployment was not run. No source/chart publication or merge was performed. CI results for this pull request are separate from these local checks.

**Answer to the release question:** no identified unresolved licensing blocker to publishing the inspected source code and Helm chart under Apache License 2.0 remains. Incomplete copyright metadata is preserved and requires maintainer input only for a verified correction; general provenance limitations remain documented. Base-image GPL/MPL/ad-hoc terms, mutable identities and unverified CI/tool payload inventories remain scoped REVIEW items for optional/downstream distributions. They are not source/chart publication blockers, and their licenses are not declared cleared by this audit.
