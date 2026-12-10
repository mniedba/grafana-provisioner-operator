# Third-party notices

The project supplies Apache-2.0 source and a Helm chart; engineers build their own
operator images. Third-party material retains its own licenses. Preserve this
file and `LICENSE` with redistributed operator binaries.

Current scope: Go **1.27.5**, `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`, `./cmd`,
refreshed 2026-12-10. Module versions come from the selected graph; production
packages come from `go list -deps`. Full named legal documents from production
modules and attribution-bearing leading comments from selected source files are
retained below, deduplicating identical text (trailing whitespace normalized). Module-wide texts may cover optional
subcomponents not linked into this build. This inventory is not a provenance or
legal compatibility guarantee. Recheck for other platforms, tags or toolchains.

Generated CRDs retain Kubernetes metadata descriptions from
`k8s.io/apimachinery v0.30.1` (Copyright 2015 The Kubernetes Authors). The Helm
chart includes its own license/notices. Container base-image packages and
user-supplied dashboards have separate obligations; this bundle does not cover
or certify them. No official prebuilt operator image is distributed.

See [current module inventory](docs/LICENSE_INVENTORY.md) and the explicitly
historical [2026-10-22 report](docs/LICENSE_AUDIT.md). Regenerate using
`python3 hack/refresh-notices.py` with the production Go toolchain and verified
module sources already installed. The generator does not download sources.

## Component index

| Component | Source | Full documents and source notices |
| --- | --- | --- |
| `Go standard library go1.27.5` | [source](https://go.googlesource.com/go/+/refs/tags/go1.27.5/) | [L-56210f826b8f](#l-56210f826b8f), [L-911f8f578293](#l-911f8f578293), [L-96f408bfae65](#l-96f408bfae65), [N-07e77c3d9325](#n-07e77c3d9325), [N-07ebeff56362](#n-07ebeff56362), [N-09f01176e627](#n-09f01176e627), [N-0b88c1cf0f4d](#n-0b88c1cf0f4d), [N-115b35d4c33d](#n-115b35d4c33d), [N-15cc66b91ac9](#n-15cc66b91ac9), [N-19904c9d2c86](#n-19904c9d2c86), [N-1c830a763cea](#n-1c830a763cea), [N-1dd06015cb03](#n-1dd06015cb03), [N-2a80c68726bd](#n-2a80c68726bd), [N-375552032514](#n-375552032514), [N-4eb9182e6a43](#n-4eb9182e6a43), [N-77991885310f](#n-77991885310f), [N-7d8029f7a5e6](#n-7d8029f7a5e6), [N-7e3c3764e54c](#n-7e3c3764e54c), [N-8add579d6381](#n-8add579d6381), [N-9f113c9b4b38](#n-9f113c9b4b38), [N-a0ef6ae8e85c](#n-a0ef6ae8e85c), [N-b021f840b60b](#n-b021f840b60b), [N-b6d28ef83cba](#n-b6d28ef83cba), [N-bf54618ceab8](#n-bf54618ceab8), [N-bf9da72829bc](#n-bf9da72829bc), [N-c90d6aff6cd4](#n-c90d6aff6cd4), [N-d9a162759d7e](#n-d9a162759d7e), [N-e1a70b7abe87](#n-e1a70b7abe87), [N-f479d9e096ea](#n-f479d9e096ea), [N-fe852b9760fd](#n-fe852b9760fd) |
| `github.com/beorn7/perks v1.0.1` | [source](https://proxy.golang.org/github.com/beorn7/perks/@v/v1.0.1.zip) | [L-0db7c9ebb371](#l-0db7c9ebb371) |
| `github.com/cespare/xxhash/v2 v2.2.0` | [source](https://proxy.golang.org/github.com/cespare/xxhash/v2/@v/v2.2.0.zip) | [L-f566a9f97bac](#l-f566a9f97bac) |
| `github.com/davecgh/go-spew v1.1.1` | [source](https://proxy.golang.org/github.com/davecgh/go-spew/@v/v1.1.1.zip) | [L-1b93a317849e](#l-1b93a317849e), [N-86840f3afff6](#n-86840f3afff6), [N-9665f4452df3](#n-9665f4452df3) |
| `github.com/emicklei/go-restful/v3 v3.11.0` | [source](https://proxy.golang.org/github.com/emicklei/go-restful/v3/@v/v3.11.0.zip) | [L-f3e49e29efc5](#l-f3e49e29efc5) |
| `github.com/evanphx/json-patch/v5 v5.9.0` | [source](https://proxy.golang.org/github.com/evanphx/json-patch/v5/@v/v5.9.0.zip) | [L-308d7be20bf9](#l-308d7be20bf9), [N-15cc66b91ac9](#n-15cc66b91ac9), [N-bf9da72829bc](#n-bf9da72829bc), [N-d9a162759d7e](#n-d9a162759d7e), [N-e1a70b7abe87](#n-e1a70b7abe87) |
| `github.com/fsnotify/fsnotify v1.7.0` | [source](https://proxy.golang.org/github.com/fsnotify/fsnotify/@v/v1.7.0.zip) | [L-2dfbe6d2b5eb](#l-2dfbe6d2b5eb) |
| `github.com/go-logr/logr v1.4.1` | [source](https://proxy.golang.org/github.com/go-logr/logr/@v/v1.4.1.zip) | [L-a8ad31b1c3f4](#l-a8ad31b1c3f4), [N-5b6151aaee0a](#n-5b6151aaee0a), [N-7d4edda54dfc](#n-7d4edda54dfc), [N-ab200523cf25](#n-ab200523cf25) |
| `github.com/go-logr/zapr v1.3.0` | [source](https://proxy.golang.org/github.com/go-logr/zapr/@v/v1.3.0.zip) | [L-a8ad31b1c3f4](#l-a8ad31b1c3f4), [N-1331bd2c3122](#n-1331bd2c3122), [N-5b6151aaee0a](#n-5b6151aaee0a), [N-ab200523cf25](#n-ab200523cf25) |
| `github.com/go-openapi/jsonpointer v0.19.6` | [source](https://proxy.golang.org/github.com/go-openapi/jsonpointer/@v/v0.19.6.zip) | [L-50e6751797c5](#l-50e6751797c5), [N-d6b2cc57fc90](#n-d6b2cc57fc90) |
| `github.com/go-openapi/jsonreference v0.20.2` | [source](https://proxy.golang.org/github.com/go-openapi/jsonreference/@v/v0.20.2.zip) | [L-50e6751797c5](#l-50e6751797c5), [N-d6b2cc57fc90](#n-d6b2cc57fc90) |
| `github.com/go-openapi/swag v0.22.3` | [source](https://proxy.golang.org/github.com/go-openapi/swag/@v/v0.22.3.zip) | [L-50e6751797c5](#l-50e6751797c5), [N-cc040a3effc2](#n-cc040a3effc2) |
| `github.com/gogo/protobuf v1.3.2` | [source](https://proxy.golang.org/github.com/gogo/protobuf/@v/v1.3.2.zip) | [L-87390ce6c36f](#l-87390ce6c36f), [N-23be2d1bba11](#n-23be2d1bba11), [N-25d2a7982d51](#n-25d2a7982d51), [N-2d1050b731b1](#n-2d1050b731b1), [N-4c83a85d749a](#n-4c83a85d749a), [N-6c29bfc346bf](#n-6c29bfc346bf), [N-74b6ab5ddce1](#n-74b6ab5ddce1), [N-aff0036be617](#n-aff0036be617), [N-dab7919b37b7](#n-dab7919b37b7), [N-f4a708794a6c](#n-f4a708794a6c), [N-fee50b501633](#n-fee50b501633) |
| `github.com/golang/groupcache v0.0.0-20210331224755-41bb18bfe9da` | [source](https://proxy.golang.org/github.com/golang/groupcache/@v/v0.0.0-20210331224755-41bb18bfe9da.zip) | [L-73ba74dfaa52](#l-73ba74dfaa52), [N-04f492f5a774](#n-04f492f5a774) |
| `github.com/golang/protobuf v1.5.4` | [source](https://proxy.golang.org/github.com/golang/protobuf/@v/v1.5.4.zip) | [L-15c84673fda3](#l-15c84673fda3), [N-2a80c68726bd](#n-2a80c68726bd), [N-b021f840b60b](#n-b021f840b60b), [N-bf9da72829bc](#n-bf9da72829bc), [N-e1a70b7abe87](#n-e1a70b7abe87) |
| `github.com/google/gnostic-models v0.6.8` | [source](https://proxy.golang.org/github.com/google/gnostic-models/@v/v0.6.8.zip) | [L-50e6751797c5](#l-50e6751797c5), [N-ab9213308935](#n-ab9213308935), [N-d7edb00dd63b](#n-d7edb00dd63b) |
| `github.com/google/go-cmp v0.6.0` | [source](https://proxy.golang.org/github.com/google/go-cmp/@v/v0.6.0.zip) | [L-17b5d209ba8f](#l-17b5d209ba8f), [N-0583dcd8f3bf](#n-0583dcd8f3bf), [N-5d22dd98e304](#n-5d22dd98e304), [N-7f7539980607](#n-7f7539980607), [N-bccf179365a8](#n-bccf179365a8) |
| `github.com/google/gofuzz v1.2.0` | [source](https://proxy.golang.org/github.com/google/gofuzz/@v/v1.2.0.zip) | [L-50e6751797c5](#l-50e6751797c5), [N-d03f316ed295](#n-d03f316ed295) |
| `github.com/google/uuid v1.3.0` | [source](https://proxy.golang.org/github.com/google/uuid/@v/v1.3.0.zip) | [L-0a8d61ed3cbf](#l-0a8d61ed3cbf), [N-51bc16006d9e](#n-51bc16006d9e), [N-768e39e5404c](#n-768e39e5404c), [N-c89ca8672bc7](#n-c89ca8672bc7), [N-e3b099b2749f](#n-e3b099b2749f) |
| `github.com/imdario/mergo v0.3.6` | [source](https://proxy.golang.org/github.com/imdario/mergo/@v/v0.3.6.zip) | [L-cb7684632b72](#l-cb7684632b72), [N-cdeb0e8abb53](#n-cdeb0e8abb53), [N-cfdbd5b8d9b1](#n-cfdbd5b8d9b1) |
| `github.com/josharian/intern v1.0.0` | [source](https://proxy.golang.org/github.com/josharian/intern/@v/v1.0.0.zip) | [L-ad754e4f7d16](#l-ad754e4f7d16) |
| `github.com/json-iterator/go v1.1.12` | [source](https://proxy.golang.org/github.com/json-iterator/go/@v/v1.1.12.zip) | [L-3247931083f0](#l-3247931083f0) |
| `github.com/mailru/easyjson v0.7.7` | [source](https://proxy.golang.org/github.com/mailru/easyjson/@v/v0.7.7.zip) | [L-87baa92c3100](#l-87baa92c3100) |
| `github.com/matttproud/golang_protobuf_extensions v1.0.4` | [source](https://proxy.golang.org/github.com/matttproud/golang_protobuf_extensions/@v/v1.0.4.zip) | [L-516f62208906](#l-516f62208906), [L-a8ad31b1c3f4](#l-a8ad31b1c3f4), [N-20f1f22d3dac](#n-20f1f22d3dac) |
| `github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd` | [source](https://proxy.golang.org/github.com/modern-go/concurrent/@v/v0.0.0-20180306012644-bacd9c7ef1dd.zip) | [L-50e6751797c5](#l-50e6751797c5) |
| `github.com/modern-go/reflect2 v1.0.2` | [source](https://proxy.golang.org/github.com/modern-go/reflect2/@v/v1.0.2.zip) | [L-50e6751797c5](#l-50e6751797c5) |
| `github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822` | [source](https://proxy.golang.org/github.com/munnerz/goautoneg/@v/v0.0.0-20191010083416-a7dc8b61c822.zip) | [L-aa1376b9bc5d](#l-aa1376b9bc5d), [N-c5f48c4fb5a0](#n-c5f48c4fb5a0) |
| `github.com/pkg/errors v0.9.1` | [source](https://proxy.golang.org/github.com/pkg/errors/@v/v0.9.1.zip) | [L-8d427fd87bc9](#l-8d427fd87bc9) |
| `github.com/prometheus/client_golang v1.16.0` | [source](https://proxy.golang.org/github.com/prometheus/client_golang/@v/v1.16.0.zip) | [L-50e6751797c5](#l-50e6751797c5), [L-5ff7ccec357c](#l-5ff7ccec357c), [N-09e5f872bbed](#n-09e5f872bbed), [N-3d961464fcad](#n-3d961464fcad), [N-76678e0ea6e7](#n-76678e0ea6e7), [N-78765552cd3c](#n-78765552cd3c), [N-99ee53b9649e](#n-99ee53b9649e), [N-9ad90c9aae29](#n-9ad90c9aae29), [N-9d979d2a6229](#n-9d979d2a6229), [N-b205862142f1](#n-b205862142f1), [N-be0b726b72aa](#n-be0b726b72aa), [N-e916dbf17303](#n-e916dbf17303) |
| `github.com/prometheus/client_model v0.4.0` | [source](https://proxy.golang.org/github.com/prometheus/client_model/@v/v0.4.0.zip) | [L-50e6751797c5](#l-50e6751797c5), [L-6c79faa15168](#l-6c79faa15168), [N-b16df2d26da5](#n-b16df2d26da5) |
| `github.com/prometheus/common v0.44.0` | [source](https://proxy.golang.org/github.com/prometheus/common/@v/v0.44.0.zip) | [L-50e6751797c5](#l-50e6751797c5), [L-600244c8052c](#l-600244c8052c), [N-3efcfa618053](#n-3efcfa618053), [N-59c26104c1ba](#n-59c26104c1ba), [N-76508903ff65](#n-76508903ff65), [N-9ad90c9aae29](#n-9ad90c9aae29), [N-b205862142f1](#n-b205862142f1) |
| `github.com/prometheus/procfs v0.12.0` | [source](https://proxy.golang.org/github.com/prometheus/procfs/@v/v0.12.0.zip) | [L-497fcdb9fae5](#l-497fcdb9fae5), [L-50e6751797c5](#l-50e6751797c5), [N-09e5f872bbed](#n-09e5f872bbed), [N-3d961464fcad](#n-3d961464fcad), [N-3efcfa618053](#n-3efcfa618053), [N-9d979d2a6229](#n-9d979d2a6229), [N-be0b726b72aa](#n-be0b726b72aa), [N-bf2ecb41a36c](#n-bf2ecb41a36c), [N-dcc8f4ce6b5b](#n-dcc8f4ce6b5b), [N-e916dbf17303](#n-e916dbf17303), [N-ee07fd00b10e](#n-ee07fd00b10e) |
| `github.com/spf13/pflag v1.0.5` | [source](https://proxy.golang.org/github.com/spf13/pflag/@v/v1.0.5.zip) | [L-b8514c577c1c](#l-b8514c577c1c), [N-9f113c9b4b38](#n-9f113c9b4b38) |
| `go.uber.org/multierr v1.11.0` | [source](https://proxy.golang.org/go.uber.org/multierr/@v/v1.11.0.zip) | [L-dcdabe03bef2](#l-dcdabe03bef2), [N-3f3dc9b2e95b](#n-3f3dc9b2e95b) |
| `go.uber.org/zap v1.26.0` | [source](https://proxy.golang.org/go.uber.org/zap/@v/v1.26.0.zip) | [L-7de716e70add](#l-7de716e70add), [N-4adb0ccb75b9](#n-4adb0ccb75b9), [N-4e0141bcb5ab](#n-4e0141bcb5ab), [N-79ec1ceef5af](#n-79ec1ceef5af), [N-a8700f54fd3c](#n-a8700f54fd3c), [N-c928617253de](#n-c928617253de), [N-d683eb4a94f4](#n-d683eb4a94f4), [N-eaaaab1018ed](#n-eaaaab1018ed) |
| `golang.org/x/exp v0.0.0-20220722155223-a9213eeb770e` | [source](https://proxy.golang.org/golang.org/x/exp/@v/v0.0.0-20220722155223-a9213eeb770e.zip) | [L-2d36597f7117](#l-2d36597f7117), [L-96f408bfae65](#l-96f408bfae65), [N-f479d9e096ea](#n-f479d9e096ea) |
| `golang.org/x/net v0.60.0` | [source](https://proxy.golang.org/golang.org/x/net/@v/v0.60.0.zip) | [L-911f8f578293](#l-911f8f578293), [L-96f408bfae65](#l-96f408bfae65), [N-07ebeff56362](#n-07ebeff56362), [N-09f01176e627](#n-09f01176e627), [N-0b88c1cf0f4d](#n-0b88c1cf0f4d), [N-1dd06015cb03](#n-1dd06015cb03), [N-b021f840b60b](#n-b021f840b60b), [N-c90d6aff6cd4](#n-c90d6aff6cd4), [N-e1a70b7abe87](#n-e1a70b7abe87), [N-f479d9e096ea](#n-f479d9e096ea) |
| `golang.org/x/oauth2 v0.12.0` | [source](https://proxy.golang.org/golang.org/x/oauth2/@v/v0.12.0.zip) | [L-2d36597f7117](#l-2d36597f7117), [N-07ebeff56362](#n-07ebeff56362), [N-09f01176e627](#n-09f01176e627) |
| `golang.org/x/sys v0.48.0` | [source](https://proxy.golang.org/golang.org/x/sys/@v/v0.48.0.zip) | [L-911f8f578293](#l-911f8f578293), [L-96f408bfae65](#l-96f408bfae65), [N-07ebeff56362](#n-07ebeff56362), [N-09f01176e627](#n-09f01176e627), [N-0b88c1cf0f4d](#n-0b88c1cf0f4d), [N-1c830a763cea](#n-1c830a763cea), [N-1dd06015cb03](#n-1dd06015cb03), [N-2a80c68726bd](#n-2a80c68726bd), [N-5e1796b49545](#n-5e1796b49545), [N-77991885310f](#n-77991885310f), [N-7e3c3764e54c](#n-7e3c3764e54c), [N-8add579d6381](#n-8add579d6381), [N-9f113c9b4b38](#n-9f113c9b4b38), [N-b021f840b60b](#n-b021f840b60b), [N-bf9da72829bc](#n-bf9da72829bc), [N-c90d6aff6cd4](#n-c90d6aff6cd4), [N-d9a162759d7e](#n-d9a162759d7e), [N-e1a70b7abe87](#n-e1a70b7abe87), [N-f479d9e096ea](#n-f479d9e096ea) |
| `golang.org/x/term v0.46.0` | [source](https://proxy.golang.org/golang.org/x/term/@v/v0.46.0.zip) | [L-911f8f578293](#l-911f8f578293), [L-96f408bfae65](#l-96f408bfae65), [N-2a80c68726bd](#n-2a80c68726bd), [N-d9a162759d7e](#n-d9a162759d7e), [N-f479d9e096ea](#n-f479d9e096ea) |
| `golang.org/x/text v0.42.0` | [source](https://proxy.golang.org/golang.org/x/text/@v/v0.42.0.zip) | [L-911f8f578293](#l-911f8f578293), [L-96f408bfae65](#l-96f408bfae65), [N-15cc66b91ac9](#n-15cc66b91ac9), [N-1c830a763cea](#n-1c830a763cea), [N-d9a162759d7e](#n-d9a162759d7e), [N-e1a70b7abe87](#n-e1a70b7abe87) |
| `golang.org/x/time v0.3.0` | [source](https://proxy.golang.org/golang.org/x/time/@v/v0.3.0.zip) | [L-2d36597f7117](#l-2d36597f7117), [L-96f408bfae65](#l-96f408bfae65), [N-1c830a763cea](#n-1c830a763cea), [N-8add579d6381](#n-8add579d6381) |
| `gomodules.xyz/jsonpatch/v2 v2.4.0` | [source](https://proxy.golang.org/gomodules.xyz/jsonpatch/v2/@v/v2.4.0.zip) | [L-a8ad31b1c3f4](#l-a8ad31b1c3f4) |
| `google.golang.org/protobuf v1.33.0` | [source](https://proxy.golang.org/google.golang.org/protobuf/@v/v1.33.0.zip) | [L-4835612df009](#l-4835612df009), [L-96f408bfae65](#l-96f408bfae65), [N-2a80c68726bd](#n-2a80c68726bd), [N-2f706d67271d](#n-2f706d67271d), [N-8add579d6381](#n-8add579d6381), [N-8f9030ca2521](#n-8f9030ca2521), [N-b021f840b60b](#n-b021f840b60b), [N-bf54618ceab8](#n-bf54618ceab8), [N-c90d6aff6cd4](#n-c90d6aff6cd4) |
| `gopkg.in/inf.v0 v0.9.1` | [source](https://proxy.golang.org/gopkg.in/inf.v0/@v/v0.9.1.zip) | [L-050855d9ceed](#l-050855d9ceed) |
| `gopkg.in/yaml.v2 v2.4.0` | [source](https://proxy.golang.org/gopkg.in/yaml.v2/@v/v2.4.0.zip) | [L-a8ad31b1c3f4](#l-a8ad31b1c3f4), [L-a94710b55e03](#l-a94710b55e03), [L-f6c2dd3a67b5](#l-f6c2dd3a67b5) |
| `gopkg.in/yaml.v3 v3.0.1` | [source](https://proxy.golang.org/gopkg.in/yaml.v3/@v/v3.0.1.zip) | [L-324926617f47](#l-324926617f47), [L-f6c2dd3a67b5](#l-f6c2dd3a67b5), [N-c0d1b6e0d38e](#n-c0d1b6e0d38e), [N-d536743d3e9c](#n-d536743d3e9c) |
| `k8s.io/api v0.30.1` | [source](https://proxy.golang.org/k8s.io/api/@v/v0.30.1.zip) | [L-50e6751797c5](#l-50e6751797c5), [N-01472a348256](#n-01472a348256), [N-1171afe95118](#n-1171afe95118), [N-402448500f34](#n-402448500f34), [N-5d03d9fc44b9](#n-5d03d9fc44b9), [N-67233a3807b5](#n-67233a3807b5), [N-675564032d40](#n-675564032d40), [N-8ed1024c800c](#n-8ed1024c800c), [N-b2ab7bc494eb](#n-b2ab7bc494eb), [N-bf1a885b70e6](#n-bf1a885b70e6), [N-c3460caaffda](#n-c3460caaffda), [N-e8efd26f0efc](#n-e8efd26f0efc) |
| `k8s.io/apiextensions-apiserver v0.30.1` | [source](https://proxy.golang.org/k8s.io/apiextensions-apiserver/@v/v0.30.1.zip) | [L-50e6751797c5](#l-50e6751797c5), [N-01472a348256](#n-01472a348256), [N-b2ab7bc494eb](#n-b2ab7bc494eb), [N-e8efd26f0efc](#n-e8efd26f0efc) |
| `k8s.io/apimachinery v0.30.1` | [source](https://proxy.golang.org/k8s.io/apimachinery/@v/v0.30.1.zip) | [L-2d36597f7117](#l-2d36597f7117), [L-50e6751797c5](#l-50e6751797c5), [L-96f408bfae65](#l-96f408bfae65), [N-01472a348256](#n-01472a348256), [N-1171afe95118](#n-1171afe95118), [N-15cc66b91ac9](#n-15cc66b91ac9), [N-402448500f34](#n-402448500f34), [N-5d03d9fc44b9](#n-5d03d9fc44b9), [N-67233a3807b5](#n-67233a3807b5), [N-675564032d40](#n-675564032d40), [N-7a6138926ff8](#n-7a6138926ff8), [N-8ed1024c800c](#n-8ed1024c800c), [N-9f113c9b4b38](#n-9f113c9b4b38), [N-b2ab7bc494eb](#n-b2ab7bc494eb), [N-c3460caaffda](#n-c3460caaffda), [N-e8efd26f0efc](#n-e8efd26f0efc) |
| `k8s.io/client-go v0.30.1` | [source](https://proxy.golang.org/k8s.io/client-go/@v/v0.30.1.zip) | [L-2d36597f7117](#l-2d36597f7117), [L-50e6751797c5](#l-50e6751797c5), [L-96f408bfae65](#l-96f408bfae65), [N-01472a348256](#n-01472a348256), [N-1171afe95118](#n-1171afe95118), [N-402448500f34](#n-402448500f34), [N-5d03d9fc44b9](#n-5d03d9fc44b9), [N-67233a3807b5](#n-67233a3807b5), [N-675564032d40](#n-675564032d40), [N-7a6138926ff8](#n-7a6138926ff8), [N-8ed1024c800c](#n-8ed1024c800c), [N-b2ab7bc494eb](#n-b2ab7bc494eb), [N-bf1a885b70e6](#n-bf1a885b70e6), [N-c3460caaffda](#n-c3460caaffda), [N-e8efd26f0efc](#n-e8efd26f0efc) |
| `k8s.io/klog/v2 v2.120.1` | [source](https://proxy.golang.org/k8s.io/klog/v2/@v/v2.120.1.zip) | [L-73ba74dfaa52](#l-73ba74dfaa52), [N-6c07a4c3fd9a](#n-6c07a4c3fd9a), [N-78f05f6d50ec](#n-78f05f6d50ec), [N-7a6138926ff8](#n-7a6138926ff8), [N-8701cc9ddc26](#n-8701cc9ddc26), [N-8ed1024c800c](#n-8ed1024c800c), [N-c3460caaffda](#n-c3460caaffda) |
| `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340` | [source](https://proxy.golang.org/k8s.io/kube-openapi/@v/v0.0.0-20240228011516-70dd3763d340.zip) | [L-14a34c4db2d2](#l-14a34c4db2d2), [L-50e6751797c5](#l-50e6751797c5), [N-1171afe95118](#n-1171afe95118), [N-2ba14181c288](#n-2ba14181c288), [N-5d03d9fc44b9](#n-5d03d9fc44b9), [N-8add579d6381](#n-8add579d6381), [N-8ed1024c800c](#n-8ed1024c800c), [N-bf54618ceab8](#n-bf54618ceab8), [N-c3460caaffda](#n-c3460caaffda), [N-cc040a3effc2](#n-cc040a3effc2), [N-e8efd26f0efc](#n-e8efd26f0efc), [N-f479d9e096ea](#n-f479d9e096ea) |
| `k8s.io/utils v0.0.0-20230726121419-3b25d923346b` | [source](https://proxy.golang.org/k8s.io/utils/@v/v0.0.0-20230726121419-3b25d923346b.zip) | [L-2d36597f7117](#l-2d36597f7117), [L-50e6751797c5](#l-50e6751797c5), [L-96f408bfae65](#l-96f408bfae65), [L-dd26a7abddd0](#l-dd26a7abddd0), [N-1171afe95118](#n-1171afe95118), [N-402448500f34](#n-402448500f34), [N-67233a3807b5](#n-67233a3807b5), [N-675564032d40](#n-675564032d40), [N-7a6138926ff8](#n-7a6138926ff8), [N-8ed1024c800c](#n-8ed1024c800c), [N-9f113c9b4b38](#n-9f113c9b4b38), [N-c3460caaffda](#n-c3460caaffda), [N-e8efd26f0efc](#n-e8efd26f0efc) |
| `sigs.k8s.io/controller-runtime v0.18.4` | [source](https://proxy.golang.org/sigs.k8s.io/controller-runtime/@v/v0.18.4.zip) | [L-a8ad31b1c3f4](#l-a8ad31b1c3f4), [N-01472a348256](#n-01472a348256), [N-2ba14181c288](#n-2ba14181c288), [N-5d03d9fc44b9](#n-5d03d9fc44b9), [N-654e80232607](#n-654e80232607), [N-67233a3807b5](#n-67233a3807b5), [N-675564032d40](#n-675564032d40), [N-7a6138926ff8](#n-7a6138926ff8), [N-8ed1024c800c](#n-8ed1024c800c), [N-bf1a885b70e6](#n-bf1a885b70e6), [N-c3460caaffda](#n-c3460caaffda), [N-e8efd26f0efc](#n-e8efd26f0efc), [N-fa57f58407b1](#n-fa57f58407b1) |
| `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd` | [source](https://proxy.golang.org/sigs.k8s.io/json/@v/v0.0.0-20221116044647-bc3834ca7abd.zip) | [L-ef523ecf6292](#l-ef523ecf6292), [N-15cc66b91ac9](#n-15cc66b91ac9), [N-bf9da72829bc](#n-bf9da72829bc), [N-c3460caaffda](#n-c3460caaffda), [N-d9a162759d7e](#n-d9a162759d7e), [N-e1a70b7abe87](#n-e1a70b7abe87) |
| `sigs.k8s.io/structured-merge-diff/v4 v4.4.1` | [source](https://proxy.golang.org/sigs.k8s.io/structured-merge-diff/v4/@v/v4.4.1.zip) | [L-a8ad31b1c3f4](#l-a8ad31b1c3f4), [N-01472a348256](#n-01472a348256), [N-6367a7f1fcd0](#n-6367a7f1fcd0), [N-67233a3807b5](#n-67233a3807b5), [N-675564032d40](#n-675564032d40), [N-da1affabf6ba](#n-da1affabf6ba) |
| `sigs.k8s.io/yaml v1.3.0` | [source](https://proxy.golang.org/sigs.k8s.io/yaml/@v/v1.3.0.zip) | [L-24653fd8a393](#l-24653fd8a393), [N-15cc66b91ac9](#n-15cc66b91ac9) |

### L-050855d9ceed

- `gopkg.in/inf.v0 v0.9.1`: `LICENSE`.

````text
Copyright (c) 2012 Péter Surányi. Portions Copyright (c) 2009 The Go
Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-0a8d61ed3cbf

- `github.com/google/uuid v1.3.0`: `LICENSE`.

````text
Copyright (c) 2009,2014 Google Inc. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-0db7c9ebb371

- `github.com/beorn7/perks v1.0.1`: `LICENSE`.

````text
Copyright (C) 2013 Blake Mizerany

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE
LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION
WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
````

### L-14a34c4db2d2

- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/LICENSE`.

````text
Copyright (c) 2020 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-15c84673fda3

- `github.com/golang/protobuf v1.5.4`: `LICENSE`.

````text
Copyright 2010 The Go Authors.  All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

    * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
    * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
    * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-17b5d209ba8f

- `github.com/google/go-cmp v0.6.0`: `LICENSE`.

````text
Copyright (c) 2017 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-1b93a317849e

- `github.com/davecgh/go-spew v1.1.1`: `LICENSE`.

````text
ISC License

Copyright (c) 2012-2016 Dave Collins <dave@davec.name>

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
````

### L-24653fd8a393

- `sigs.k8s.io/yaml v1.3.0`: `LICENSE`.

````text
The MIT License (MIT)

Copyright (c) 2014 Sam Ghods

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.


Copyright (c) 2012 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-2d36597f7117

- `golang.org/x/exp v0.0.0-20220722155223-a9213eeb770e`: `LICENSE`.
- `golang.org/x/oauth2 v0.12.0`: `LICENSE`.
- `golang.org/x/time v0.3.0`: `LICENSE`.
- `k8s.io/apimachinery v0.30.1`: `third_party/forked/golang/LICENSE`.
- `k8s.io/client-go v0.30.1`: `third_party/forked/golang/LICENSE`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `inotify/LICENSE`.

````text
Copyright (c) 2009 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-2dfbe6d2b5eb

- `github.com/fsnotify/fsnotify v1.7.0`: `LICENSE`.

````text
Copyright © 2012 The Go Authors. All rights reserved.
Copyright © fsnotify Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without modification,
are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.
* Redistributions in binary form must reproduce the above copyright notice, this
  list of conditions and the following disclaimer in the documentation and/or
  other materials provided with the distribution.
* Neither the name of Google Inc. nor the names of its contributors may be used
  to endorse or promote products derived from this software without specific
  prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS BE LIABLE FOR
ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
(INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON
ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-308d7be20bf9

- `github.com/evanphx/json-patch/v5 v5.9.0`: `LICENSE`.

````text
Copyright (c) 2014, Evan Phoenix
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.
* Redistributions in binary form must reproduce the above copyright notice,
  this list of conditions and the following disclaimer in the documentation
  and/or other materials provided with the distribution.
* Neither the name of the Evan Phoenix nor the names of its contributors
  may be used to endorse or promote products derived from this software
  without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-3247931083f0

- `github.com/json-iterator/go v1.1.12`: `LICENSE`.

````text
MIT License

Copyright (c) 2016 json-iterator

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
````

### L-324926617f47

- `gopkg.in/yaml.v3 v3.0.1`: `LICENSE`.

````text
This project is covered by two different licenses: MIT and Apache.

#### MIT License ####

The following files were ported to Go from C files of libyaml, and thus
are still covered by their original MIT license, with the additional
copyright staring in 2011 when the project was ported over:

    apic.go emitterc.go parserc.go readerc.go scannerc.go
    writerc.go yamlh.go yamlprivateh.go

Copyright (c) 2006-2010 Kirill Simonov
Copyright (c) 2006-2011 Kirill Simonov

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
of the Software, and to permit persons to whom the Software is furnished to do
so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

### Apache License ###

All the remaining project files are covered by the Apache license:

Copyright (c) 2011-2019 Canonical Ltd

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
````

### L-4835612df009

- `google.golang.org/protobuf v1.33.0`: `LICENSE`.

````text
Copyright (c) 2018 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-497fcdb9fae5

- `github.com/prometheus/procfs v0.12.0`: `NOTICE`.

````text
procfs provides functions to retrieve system, kernel and process
metrics from the pseudo-filesystem proc.

Copyright 2014-2015 The Prometheus Authors

This product includes software developed at
SoundCloud Ltd. (http://soundcloud.com/).
````

### L-50e6751797c5

- `github.com/go-openapi/jsonpointer v0.19.6`: `LICENSE`.
- `github.com/go-openapi/jsonreference v0.20.2`: `LICENSE`.
- `github.com/go-openapi/swag v0.22.3`: `LICENSE`.
- `github.com/google/gnostic-models v0.6.8`: `LICENSE`.
- `github.com/google/gofuzz v1.2.0`: `LICENSE`.
- `github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd`: `LICENSE`.
- `github.com/modern-go/reflect2 v1.0.2`: `LICENSE`.
- `github.com/prometheus/client_golang v1.16.0`: `LICENSE`.
- `github.com/prometheus/client_model v0.4.0`: `LICENSE`.
- `github.com/prometheus/common v0.44.0`: `LICENSE`.
- `github.com/prometheus/procfs v0.12.0`: `LICENSE`.
- `k8s.io/api v0.30.1`: `LICENSE`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `LICENSE`.
- `k8s.io/apimachinery v0.30.1`: `LICENSE`.
- `k8s.io/client-go v0.30.1`: `LICENSE`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `LICENSE`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/errors/LICENSE`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/LICENSE`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/strfmt/LICENSE`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/validate/LICENSE`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `LICENSE`.

````text
Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/

   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

   1. Definitions.

      "License" shall mean the terms and conditions for use, reproduction,
      and distribution as defined by Sections 1 through 9 of this document.

      "Licensor" shall mean the copyright owner or entity authorized by
      the copyright owner that is granting the License.

      "Legal Entity" shall mean the union of the acting entity and all
      other entities that control, are controlled by, or are under common
      control with that entity. For the purposes of this definition,
      "control" means (i) the power, direct or indirect, to cause the
      direction or management of such entity, whether by contract or
      otherwise, or (ii) ownership of fifty percent (50%) or more of the
      outstanding shares, or (iii) beneficial ownership of such entity.

      "You" (or "Your") shall mean an individual or Legal Entity
      exercising permissions granted by this License.

      "Source" form shall mean the preferred form for making modifications,
      including but not limited to software source code, documentation
      source, and configuration files.

      "Object" form shall mean any form resulting from mechanical
      transformation or translation of a Source form, including but
      not limited to compiled object code, generated documentation,
      and conversions to other media types.

      "Work" shall mean the work of authorship, whether in Source or
      Object form, made available under the License, as indicated by a
      copyright notice that is included in or attached to the work
      (an example is provided in the Appendix below).

      "Derivative Works" shall mean any work, whether in Source or Object
      form, that is based on (or derived from) the Work and for which the
      editorial revisions, annotations, elaborations, or other modifications
      represent, as a whole, an original work of authorship. For the purposes
      of this License, Derivative Works shall not include works that remain
      separable from, or merely link (or bind by name) to the interfaces of,
      the Work and Derivative Works thereof.

      "Contribution" shall mean any work of authorship, including
      the original version of the Work and any modifications or additions
      to that Work or Derivative Works thereof, that is intentionally
      submitted to Licensor for inclusion in the Work by the copyright owner
      or by an individual or Legal Entity authorized to submit on behalf of
      the copyright owner. For the purposes of this definition, "submitted"
      means any form of electronic, verbal, or written communication sent
      to the Licensor or its representatives, including but not limited to
      communication on electronic mailing lists, source code control systems,
      and issue tracking systems that are managed by, or on behalf of, the
      Licensor for the purpose of discussing and improving the Work, but
      excluding communication that is conspicuously marked or otherwise
      designated in writing by the copyright owner as "Not a Contribution."

      "Contributor" shall mean Licensor and any individual or Legal Entity
      on behalf of whom a Contribution has been received by Licensor and
      subsequently incorporated within the Work.

   2. Grant of Copyright License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      copyright license to reproduce, prepare Derivative Works of,
      publicly display, publicly perform, sublicense, and distribute the
      Work and such Derivative Works in Source or Object form.

   3. Grant of Patent License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      (except as stated in this section) patent license to make, have made,
      use, offer to sell, sell, import, and otherwise transfer the Work,
      where such license applies only to those patent claims licensable
      by such Contributor that are necessarily infringed by their
      Contribution(s) alone or by combination of their Contribution(s)
      with the Work to which such Contribution(s) was submitted. If You
      institute patent litigation against any entity (including a
      cross-claim or counterclaim in a lawsuit) alleging that the Work
      or a Contribution incorporated within the Work constitutes direct
      or contributory patent infringement, then any patent licenses
      granted to You under this License for that Work shall terminate
      as of the date such litigation is filed.

   4. Redistribution. You may reproduce and distribute copies of the
      Work or Derivative Works thereof in any medium, with or without
      modifications, and in Source or Object form, provided that You
      meet the following conditions:

      (a) You must give any other recipients of the Work or
          Derivative Works a copy of this License; and

      (b) You must cause any modified files to carry prominent notices
          stating that You changed the files; and

      (c) You must retain, in the Source form of any Derivative Works
          that You distribute, all copyright, patent, trademark, and
          attribution notices from the Source form of the Work,
          excluding those notices that do not pertain to any part of
          the Derivative Works; and

      (d) If the Work includes a "NOTICE" text file as part of its
          distribution, then any Derivative Works that You distribute must
          include a readable copy of the attribution notices contained
          within such NOTICE file, excluding those notices that do not
          pertain to any part of the Derivative Works, in at least one
          of the following places: within a NOTICE text file distributed
          as part of the Derivative Works; within the Source form or
          documentation, if provided along with the Derivative Works; or,
          within a display generated by the Derivative Works, if and
          wherever such third-party notices normally appear. The contents
          of the NOTICE file are for informational purposes only and
          do not modify the License. You may add Your own attribution
          notices within Derivative Works that You distribute, alongside
          or as an addendum to the NOTICE text from the Work, provided
          that such additional attribution notices cannot be construed
          as modifying the License.

      You may add Your own copyright statement to Your modifications and
      may provide additional or different license terms and conditions
      for use, reproduction, or distribution of Your modifications, or
      for any such Derivative Works as a whole, provided Your use,
      reproduction, and distribution of the Work otherwise complies with
      the conditions stated in this License.

   5. Submission of Contributions. Unless You explicitly state otherwise,
      any Contribution intentionally submitted for inclusion in the Work
      by You to the Licensor shall be under the terms and conditions of
      this License, without any additional terms or conditions.
      Notwithstanding the above, nothing herein shall supersede or modify
      the terms of any separate license agreement you may have executed
      with Licensor regarding such Contributions.

   6. Trademarks. This License does not grant permission to use the trade
      names, trademarks, service marks, or product names of the Licensor,
      except as required for reasonable and customary use in describing the
      origin of the Work and reproducing the content of the NOTICE file.

   7. Disclaimer of Warranty. Unless required by applicable law or
      agreed to in writing, Licensor provides the Work (and each
      Contributor provides its Contributions) on an "AS IS" BASIS,
      WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
      implied, including, without limitation, any warranties or conditions
      of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A
      PARTICULAR PURPOSE. You are solely responsible for determining the
      appropriateness of using or redistributing the Work and assume any
      risks associated with Your exercise of permissions under this License.

   8. Limitation of Liability. In no event and under no legal theory,
      whether in tort (including negligence), contract, or otherwise,
      unless required by applicable law (such as deliberate and grossly
      negligent acts) or agreed to in writing, shall any Contributor be
      liable to You for damages, including any direct, indirect, special,
      incidental, or consequential damages of any character arising as a
      result of this License or out of the use or inability to use the
      Work (including but not limited to damages for loss of goodwill,
      work stoppage, computer failure or malfunction, or any and all
      other commercial damages or losses), even if such Contributor
      has been advised of the possibility of such damages.

   9. Accepting Warranty or Additional Liability. While redistributing
      the Work or Derivative Works thereof, You may choose to offer,
      and charge a fee for, acceptance of support, warranty, indemnity,
      or other liability obligations and/or rights consistent with this
      License. However, in accepting such obligations, You may act only
      on Your own behalf and on Your sole responsibility, not on behalf
      of any other Contributor, and only if You agree to indemnify,
      defend, and hold each Contributor harmless for any liability
      incurred by, or claims asserted against, such Contributor by reason
      of your accepting any such warranty or additional liability.

   END OF TERMS AND CONDITIONS

   APPENDIX: How to apply the Apache License to your work.

      To apply the Apache License to your work, attach the following
      boilerplate notice, with the fields enclosed by brackets "[]"
      replaced with your own identifying information. (Don't include
      the brackets!)  The text should be enclosed in the appropriate
      comment syntax for the file format. We also recommend that a
      file or class name and description of purpose be included on the
      same "printed page" as the copyright notice for easier
      identification within third-party archives.

   Copyright [yyyy] [name of copyright owner]

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
````

### L-516f62208906

- `github.com/matttproud/golang_protobuf_extensions v1.0.4`: `NOTICE`.

````text
Copyright 2012 Matt T. Proud (matt.proud@gmail.com)
````

### L-56210f826b8f

- `Go standard library go1.27.5`: `src/crypto/internal/boring/LICENSE`.

````text
The Go source code and supporting files in this directory
are covered by the usual Go license (see ../../../../LICENSE).

When building with GOEXPERIMENT=boringcrypto, the following applies.

The goboringcrypto_linux_amd64.syso object file is built
from BoringSSL source code by build/build.sh and is covered
by the BoringSSL license reproduced below and also at
https://boringssl.googlesource.com/boringssl/+/fips-20220613/LICENSE.

BoringSSL is a fork of OpenSSL. As such, large parts of it fall under OpenSSL
licensing. Files that are completely new have a Google copyright and an ISC
license. This license is reproduced at the bottom of this file.

Contributors to BoringSSL are required to follow the CLA rules for Chromium:
https://cla.developers.google.com/clas

Some files from Intel are under yet another license, which is also included
underneath.

The OpenSSL toolkit stays under a dual license, i.e. both the conditions of the
OpenSSL License and the original SSLeay license apply to the toolkit. See below
for the actual license texts. Actually both licenses are BSD-style Open Source
licenses. In case of any license issues related to OpenSSL please contact
openssl-core@openssl.org.

The following are Google-internal bug numbers where explicit permission from
some authors is recorded for use of their work. (This is purely for our own
record keeping.)
  27287199
  27287880
  27287883

  OpenSSL License
  ---------------

/* ====================================================================
 * Copyright (c) 1998-2011 The OpenSSL Project.  All rights reserved.
 *
 * Redistribution and use in source and binary forms, with or without
 * modification, are permitted provided that the following conditions
 * are met:
 *
 * 1. Redistributions of source code must retain the above copyright
 *    notice, this list of conditions and the following disclaimer.
 *
 * 2. Redistributions in binary form must reproduce the above copyright
 *    notice, this list of conditions and the following disclaimer in
 *    the documentation and/or other materials provided with the
 *    distribution.
 *
 * 3. All advertising materials mentioning features or use of this
 *    software must display the following acknowledgment:
 *    "This product includes software developed by the OpenSSL Project
 *    for use in the OpenSSL Toolkit. (http://www.openssl.org/)"
 *
 * 4. The names "OpenSSL Toolkit" and "OpenSSL Project" must not be used to
 *    endorse or promote products derived from this software without
 *    prior written permission. For written permission, please contact
 *    openssl-core@openssl.org.
 *
 * 5. Products derived from this software may not be called "OpenSSL"
 *    nor may "OpenSSL" appear in their names without prior written
 *    permission of the OpenSSL Project.
 *
 * 6. Redistributions of any form whatsoever must retain the following
 *    acknowledgment:
 *    "This product includes software developed by the OpenSSL Project
 *    for use in the OpenSSL Toolkit (http://www.openssl.org/)"
 *
 * THIS SOFTWARE IS PROVIDED BY THE OpenSSL PROJECT ``AS IS'' AND ANY
 * EXPRESSED OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
 * IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR
 * PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE OpenSSL PROJECT OR
 * ITS CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
 * SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT
 * NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
 * LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION)
 * HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT,
 * STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE)
 * ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED
 * OF THE POSSIBILITY OF SUCH DAMAGE.
 * ====================================================================
 *
 * This product includes cryptographic software written by Eric Young
 * (eay@cryptsoft.com).  This product includes software written by Tim
 * Hudson (tjh@cryptsoft.com).
 *
 */

 Original SSLeay License
 -----------------------

/* Copyright (C) 1995-1998 Eric Young (eay@cryptsoft.com)
 * All rights reserved.
 *
 * This package is an SSL implementation written
 * by Eric Young (eay@cryptsoft.com).
 * The implementation was written so as to conform with Netscapes SSL.
 *
 * This library is free for commercial and non-commercial use as long as
 * the following conditions are aheared to.  The following conditions
 * apply to all code found in this distribution, be it the RC4, RSA,
 * lhash, DES, etc., code; not just the SSL code.  The SSL documentation
 * included with this distribution is covered by the same copyright terms
 * except that the holder is Tim Hudson (tjh@cryptsoft.com).
 *
 * Copyright remains Eric Young's, and as such any Copyright notices in
 * the code are not to be removed.
 * If this package is used in a product, Eric Young should be given attribution
 * as the author of the parts of the library used.
 * This can be in the form of a textual message at program startup or
 * in documentation (online or textual) provided with the package.
 *
 * Redistribution and use in source and binary forms, with or without
 * modification, are permitted provided that the following conditions
 * are met:
 * 1. Redistributions of source code must retain the copyright
 *    notice, this list of conditions and the following disclaimer.
 * 2. Redistributions in binary form must reproduce the above copyright
 *    notice, this list of conditions and the following disclaimer in the
 *    documentation and/or other materials provided with the distribution.
 * 3. All advertising materials mentioning features or use of this software
 *    must display the following acknowledgement:
 *    "This product includes cryptographic software written by
 *     Eric Young (eay@cryptsoft.com)"
 *    The word 'cryptographic' can be left out if the rouines from the library
 *    being used are not cryptographic related :-).
 * 4. If you include any Windows specific code (or a derivative thereof) from
 *    the apps directory (application code) you must include an acknowledgement:
 *    "This product includes software written by Tim Hudson (tjh@cryptsoft.com)"
 *
 * THIS SOFTWARE IS PROVIDED BY ERIC YOUNG ``AS IS'' AND
 * ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
 * IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
 * ARE DISCLAIMED.  IN NO EVENT SHALL THE AUTHOR OR CONTRIBUTORS BE LIABLE
 * FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
 * DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS
 * OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION)
 * HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
 * LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY
 * OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF
 * SUCH DAMAGE.
 *
 * The licence and distribution terms for any publically available version or
 * derivative of this code cannot be changed.  i.e. this code cannot simply be
 * copied and put under another distribution licence
 * [including the GNU Public Licence.]
 */


ISC license used for completely new code in BoringSSL:

/* Copyright (c) 2015, Google Inc.
 *
 * Permission to use, copy, modify, and/or distribute this software for any
 * purpose with or without fee is hereby granted, provided that the above
 * copyright notice and this permission notice appear in all copies.
 *
 * THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
 * WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
 * MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY
 * SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
 * WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION
 * OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF OR IN
 * CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE. */


Some files from Intel carry the following license:

# Copyright (c) 2012, Intel Corporation
#
# All rights reserved.
#
# Redistribution and use in source and binary forms, with or without
# modification, are permitted provided that the following conditions are
# met:
#
# *  Redistributions of source code must retain the above copyright
#    notice, this list of conditions and the following disclaimer.
#
# *  Redistributions in binary form must reproduce the above copyright
#    notice, this list of conditions and the following disclaimer in the
#    documentation and/or other materials provided with the
#    distribution.
#
# *  Neither the name of the Intel Corporation nor the names of its
#    contributors may be used to endorse or promote products derived from
#    this software without specific prior written permission.
#
#
# THIS SOFTWARE IS PROVIDED BY INTEL CORPORATION ""AS IS"" AND ANY
# EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
# IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR
# PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL INTEL CORPORATION OR
# CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL,
# EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO,
# PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR
# PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF
# LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
# NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
# SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-5ff7ccec357c

- `github.com/prometheus/client_golang v1.16.0`: `NOTICE`.

````text
Prometheus instrumentation library for Go applications
Copyright 2012-2015 The Prometheus Authors

This product includes software developed at
SoundCloud Ltd. (http://soundcloud.com/).


The following components are included in this product:

perks - a fork of https://github.com/bmizerany/perks
https://github.com/beorn7/perks
Copyright 2013-2015 Blake Mizerany, Björn Rabenstein
See https://github.com/beorn7/perks/blob/master/README.md for license details.

Go support for Protocol Buffers - Google's data interchange format
http://github.com/golang/protobuf/
Copyright 2010 The Go Authors
See source code for license details.

Support for streaming Protocol Buffer messages for the Go language (golang).
https://github.com/matttproud/golang_protobuf_extensions
Copyright 2013 Matt T. Proud
Licensed under the Apache License, Version 2.0
````

### L-600244c8052c

- `github.com/prometheus/common v0.44.0`: `NOTICE`.

````text
Common libraries shared by Prometheus Go components.
Copyright 2015 The Prometheus Authors

This product includes software developed at
SoundCloud Ltd. (http://soundcloud.com/).
````

### L-6c79faa15168

- `github.com/prometheus/client_model v0.4.0`: `NOTICE`.

````text
Data model artifacts for Prometheus.
Copyright 2012-2015 The Prometheus Authors

This product includes software developed at
SoundCloud Ltd. (http://soundcloud.com/).
````

### L-73ba74dfaa52

- `github.com/golang/groupcache v0.0.0-20210331224755-41bb18bfe9da`: `LICENSE`.
- `k8s.io/klog/v2 v2.120.1`: `LICENSE`.

````text
Apache License
Version 2.0, January 2004
http://www.apache.org/licenses/

TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

1. Definitions.

"License" shall mean the terms and conditions for use, reproduction, and
distribution as defined by Sections 1 through 9 of this document.

"Licensor" shall mean the copyright owner or entity authorized by the copyright
owner that is granting the License.

"Legal Entity" shall mean the union of the acting entity and all other entities
that control, are controlled by, or are under common control with that entity.
For the purposes of this definition, "control" means (i) the power, direct or
indirect, to cause the direction or management of such entity, whether by
contract or otherwise, or (ii) ownership of fifty percent (50%) or more of the
outstanding shares, or (iii) beneficial ownership of such entity.

"You" (or "Your") shall mean an individual or Legal Entity exercising
permissions granted by this License.

"Source" form shall mean the preferred form for making modifications, including
but not limited to software source code, documentation source, and configuration
files.

"Object" form shall mean any form resulting from mechanical transformation or
translation of a Source form, including but not limited to compiled object code,
generated documentation, and conversions to other media types.

"Work" shall mean the work of authorship, whether in Source or Object form, made
available under the License, as indicated by a copyright notice that is included
in or attached to the work (an example is provided in the Appendix below).

"Derivative Works" shall mean any work, whether in Source or Object form, that
is based on (or derived from) the Work and for which the editorial revisions,
annotations, elaborations, or other modifications represent, as a whole, an
original work of authorship. For the purposes of this License, Derivative Works
shall not include works that remain separable from, or merely link (or bind by
name) to the interfaces of, the Work and Derivative Works thereof.

"Contribution" shall mean any work of authorship, including the original version
of the Work and any modifications or additions to that Work or Derivative Works
thereof, that is intentionally submitted to Licensor for inclusion in the Work
by the copyright owner or by an individual or Legal Entity authorized to submit
on behalf of the copyright owner. For the purposes of this definition,
"submitted" means any form of electronic, verbal, or written communication sent
to the Licensor or its representatives, including but not limited to
communication on electronic mailing lists, source code control systems, and
issue tracking systems that are managed by, or on behalf of, the Licensor for
the purpose of discussing and improving the Work, but excluding communication
that is conspicuously marked or otherwise designated in writing by the copyright
owner as "Not a Contribution."

"Contributor" shall mean Licensor and any individual or Legal Entity on behalf
of whom a Contribution has been received by Licensor and subsequently
incorporated within the Work.

2. Grant of Copyright License.

Subject to the terms and conditions of this License, each Contributor hereby
grants to You a perpetual, worldwide, non-exclusive, no-charge, royalty-free,
irrevocable copyright license to reproduce, prepare Derivative Works of,
publicly display, publicly perform, sublicense, and distribute the Work and such
Derivative Works in Source or Object form.

3. Grant of Patent License.

Subject to the terms and conditions of this License, each Contributor hereby
grants to You a perpetual, worldwide, non-exclusive, no-charge, royalty-free,
irrevocable (except as stated in this section) patent license to make, have
made, use, offer to sell, sell, import, and otherwise transfer the Work, where
such license applies only to those patent claims licensable by such Contributor
that are necessarily infringed by their Contribution(s) alone or by combination
of their Contribution(s) with the Work to which such Contribution(s) was
submitted. If You institute patent litigation against any entity (including a
cross-claim or counterclaim in a lawsuit) alleging that the Work or a
Contribution incorporated within the Work constitutes direct or contributory
patent infringement, then any patent licenses granted to You under this License
for that Work shall terminate as of the date such litigation is filed.

4. Redistribution.

You may reproduce and distribute copies of the Work or Derivative Works thereof
in any medium, with or without modifications, and in Source or Object form,
provided that You meet the following conditions:

You must give any other recipients of the Work or Derivative Works a copy of
this License; and
You must cause any modified files to carry prominent notices stating that You
changed the files; and
You must retain, in the Source form of any Derivative Works that You distribute,
all copyright, patent, trademark, and attribution notices from the Source form
of the Work, excluding those notices that do not pertain to any part of the
Derivative Works; and
If the Work includes a "NOTICE" text file as part of its distribution, then any
Derivative Works that You distribute must include a readable copy of the
attribution notices contained within such NOTICE file, excluding those notices
that do not pertain to any part of the Derivative Works, in at least one of the
following places: within a NOTICE text file distributed as part of the
Derivative Works; within the Source form or documentation, if provided along
with the Derivative Works; or, within a display generated by the Derivative
Works, if and wherever such third-party notices normally appear. The contents of
the NOTICE file are for informational purposes only and do not modify the
License. You may add Your own attribution notices within Derivative Works that
You distribute, alongside or as an addendum to the NOTICE text from the Work,
provided that such additional attribution notices cannot be construed as
modifying the License.
You may add Your own copyright statement to Your modifications and may provide
additional or different license terms and conditions for use, reproduction, or
distribution of Your modifications, or for any such Derivative Works as a whole,
provided Your use, reproduction, and distribution of the Work otherwise complies
with the conditions stated in this License.

5. Submission of Contributions.

Unless You explicitly state otherwise, any Contribution intentionally submitted
for inclusion in the Work by You to the Licensor shall be under the terms and
conditions of this License, without any additional terms or conditions.
Notwithstanding the above, nothing herein shall supersede or modify the terms of
any separate license agreement you may have executed with Licensor regarding
such Contributions.

6. Trademarks.

This License does not grant permission to use the trade names, trademarks,
service marks, or product names of the Licensor, except as required for
reasonable and customary use in describing the origin of the Work and
reproducing the content of the NOTICE file.

7. Disclaimer of Warranty.

Unless required by applicable law or agreed to in writing, Licensor provides the
Work (and each Contributor provides its Contributions) on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied,
including, without limitation, any warranties or conditions of TITLE,
NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A PARTICULAR PURPOSE. You are
solely responsible for determining the appropriateness of using or
redistributing the Work and assume any risks associated with Your exercise of
permissions under this License.

8. Limitation of Liability.

In no event and under no legal theory, whether in tort (including negligence),
contract, or otherwise, unless required by applicable law (such as deliberate
and grossly negligent acts) or agreed to in writing, shall any Contributor be
liable to You for damages, including any direct, indirect, special, incidental,
or consequential damages of any character arising as a result of this License or
out of the use or inability to use the Work (including but not limited to
damages for loss of goodwill, work stoppage, computer failure or malfunction, or
any and all other commercial damages or losses), even if such Contributor has
been advised of the possibility of such damages.

9. Accepting Warranty or Additional Liability.

While redistributing the Work or Derivative Works thereof, You may choose to
offer, and charge a fee for, acceptance of support, warranty, indemnity, or
other liability obligations and/or rights consistent with this License. However,
in accepting such obligations, You may act only on Your own behalf and on Your
sole responsibility, not on behalf of any other Contributor, and only if You
agree to indemnify, defend, and hold each Contributor harmless for any liability
incurred by, or claims asserted against, such Contributor by reason of your
accepting any such warranty or additional liability.

END OF TERMS AND CONDITIONS

APPENDIX: How to apply the Apache License to your work

To apply the Apache License to your work, attach the following boilerplate
notice, with the fields enclosed by brackets "[]" replaced with your own
identifying information. (Don't include the brackets!) The text should be
enclosed in the appropriate comment syntax for the file format. We also
recommend that a file or class name and description of purpose be included on
the same "printed page" as the copyright notice for easier identification within
third-party archives.

   Copyright [yyyy] [name of copyright owner]

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

     http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
````

### L-7de716e70add

- `go.uber.org/zap v1.26.0`: `LICENSE.txt`.

````text
Copyright (c) 2016-2017 Uber Technologies, Inc.

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
````

### L-87390ce6c36f

- `github.com/gogo/protobuf v1.3.2`: `LICENSE`.

````text
Copyright (c) 2013, The GoGo Authors. All rights reserved.

Protocol Buffers for Go with Gadgets

Go support for Protocol Buffers - Google's data interchange format

Copyright 2010 The Go Authors.  All rights reserved.
https://github.com/golang/protobuf

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

    * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
    * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
    * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-87baa92c3100

- `github.com/mailru/easyjson v0.7.7`: `LICENSE`.

````text
Copyright (c) 2016 Mail.Ru Group

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
````

### L-8d427fd87bc9

- `github.com/pkg/errors v0.9.1`: `LICENSE`.

````text
Copyright (c) 2015, Dave Cheney <dave@cheney.net>
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.

* Redistributions in binary form must reproduce the above copyright notice,
  this list of conditions and the following disclaimer in the documentation
  and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-911f8f578293

- `Go standard library go1.27.5`: `LICENSE`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/LICENSE`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/LICENSE`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/LICENSE`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/LICENSE`.
- `golang.org/x/net v0.60.0`: `LICENSE`.
- `golang.org/x/sys v0.48.0`: `LICENSE`.
- `golang.org/x/term v0.46.0`: `LICENSE`.
- `golang.org/x/text v0.42.0`: `LICENSE`.

````text
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-96f408bfae65

- `Go standard library go1.27.5`: `PATENTS`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/PATENTS`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/PATENTS`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/PATENTS`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/PATENTS`.
- `golang.org/x/exp v0.0.0-20220722155223-a9213eeb770e`: `PATENTS`.
- `golang.org/x/net v0.60.0`: `PATENTS`.
- `golang.org/x/sys v0.48.0`: `PATENTS`.
- `golang.org/x/term v0.46.0`: `PATENTS`.
- `golang.org/x/text v0.42.0`: `PATENTS`.
- `golang.org/x/time v0.3.0`: `PATENTS`.
- `google.golang.org/protobuf v1.33.0`: `PATENTS`.
- `k8s.io/apimachinery v0.30.1`: `third_party/forked/golang/PATENTS`.
- `k8s.io/client-go v0.30.1`: `third_party/forked/golang/PATENTS`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `inotify/PATENTS`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `internal/third_party/forked/golang/PATENTS`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `third_party/forked/golang/PATENTS`.

````text
Additional IP Rights Grant (Patents)

"This implementation" means the copyrightable works distributed by
Google as part of the Go project.

Google hereby grants to You a perpetual, worldwide, non-exclusive,
no-charge, royalty-free, irrevocable (except as stated in this section)
patent license to make, have made, use, offer to sell, sell, import,
transfer and otherwise run, modify and propagate the contents of this
implementation of Go, where such license applies only to those patent
claims, both currently owned or controlled by Google and acquired in
the future, licensable by Google that are necessarily infringed by this
implementation of Go.  This grant does not include claims that would be
infringed only as a consequence of further modification of this
implementation.  If you or your agent or exclusive licensee institute or
order or agree to the institution of patent litigation against any
entity (including a cross-claim or counterclaim in a lawsuit) alleging
that this implementation of Go or any code incorporated within this
implementation of Go constitutes direct or contributory patent
infringement, or inducement of patent infringement, then any patent
rights granted to you under this License for this implementation of Go
shall terminate as of the date such litigation is filed.
````

### L-a8ad31b1c3f4

- `github.com/go-logr/logr v1.4.1`: `LICENSE`.
- `github.com/go-logr/zapr v1.3.0`: `LICENSE`.
- `github.com/matttproud/golang_protobuf_extensions v1.0.4`: `LICENSE`.
- `gomodules.xyz/jsonpatch/v2 v2.4.0`: `LICENSE`.
- `gopkg.in/yaml.v2 v2.4.0`: `LICENSE`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `LICENSE`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `LICENSE`.

````text
Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/

   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

   1. Definitions.

      "License" shall mean the terms and conditions for use, reproduction,
      and distribution as defined by Sections 1 through 9 of this document.

      "Licensor" shall mean the copyright owner or entity authorized by
      the copyright owner that is granting the License.

      "Legal Entity" shall mean the union of the acting entity and all
      other entities that control, are controlled by, or are under common
      control with that entity. For the purposes of this definition,
      "control" means (i) the power, direct or indirect, to cause the
      direction or management of such entity, whether by contract or
      otherwise, or (ii) ownership of fifty percent (50%) or more of the
      outstanding shares, or (iii) beneficial ownership of such entity.

      "You" (or "Your") shall mean an individual or Legal Entity
      exercising permissions granted by this License.

      "Source" form shall mean the preferred form for making modifications,
      including but not limited to software source code, documentation
      source, and configuration files.

      "Object" form shall mean any form resulting from mechanical
      transformation or translation of a Source form, including but
      not limited to compiled object code, generated documentation,
      and conversions to other media types.

      "Work" shall mean the work of authorship, whether in Source or
      Object form, made available under the License, as indicated by a
      copyright notice that is included in or attached to the work
      (an example is provided in the Appendix below).

      "Derivative Works" shall mean any work, whether in Source or Object
      form, that is based on (or derived from) the Work and for which the
      editorial revisions, annotations, elaborations, or other modifications
      represent, as a whole, an original work of authorship. For the purposes
      of this License, Derivative Works shall not include works that remain
      separable from, or merely link (or bind by name) to the interfaces of,
      the Work and Derivative Works thereof.

      "Contribution" shall mean any work of authorship, including
      the original version of the Work and any modifications or additions
      to that Work or Derivative Works thereof, that is intentionally
      submitted to Licensor for inclusion in the Work by the copyright owner
      or by an individual or Legal Entity authorized to submit on behalf of
      the copyright owner. For the purposes of this definition, "submitted"
      means any form of electronic, verbal, or written communication sent
      to the Licensor or its representatives, including but not limited to
      communication on electronic mailing lists, source code control systems,
      and issue tracking systems that are managed by, or on behalf of, the
      Licensor for the purpose of discussing and improving the Work, but
      excluding communication that is conspicuously marked or otherwise
      designated in writing by the copyright owner as "Not a Contribution."

      "Contributor" shall mean Licensor and any individual or Legal Entity
      on behalf of whom a Contribution has been received by Licensor and
      subsequently incorporated within the Work.

   2. Grant of Copyright License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      copyright license to reproduce, prepare Derivative Works of,
      publicly display, publicly perform, sublicense, and distribute the
      Work and such Derivative Works in Source or Object form.

   3. Grant of Patent License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      (except as stated in this section) patent license to make, have made,
      use, offer to sell, sell, import, and otherwise transfer the Work,
      where such license applies only to those patent claims licensable
      by such Contributor that are necessarily infringed by their
      Contribution(s) alone or by combination of their Contribution(s)
      with the Work to which such Contribution(s) was submitted. If You
      institute patent litigation against any entity (including a
      cross-claim or counterclaim in a lawsuit) alleging that the Work
      or a Contribution incorporated within the Work constitutes direct
      or contributory patent infringement, then any patent licenses
      granted to You under this License for that Work shall terminate
      as of the date such litigation is filed.

   4. Redistribution. You may reproduce and distribute copies of the
      Work or Derivative Works thereof in any medium, with or without
      modifications, and in Source or Object form, provided that You
      meet the following conditions:

      (a) You must give any other recipients of the Work or
          Derivative Works a copy of this License; and

      (b) You must cause any modified files to carry prominent notices
          stating that You changed the files; and

      (c) You must retain, in the Source form of any Derivative Works
          that You distribute, all copyright, patent, trademark, and
          attribution notices from the Source form of the Work,
          excluding those notices that do not pertain to any part of
          the Derivative Works; and

      (d) If the Work includes a "NOTICE" text file as part of its
          distribution, then any Derivative Works that You distribute must
          include a readable copy of the attribution notices contained
          within such NOTICE file, excluding those notices that do not
          pertain to any part of the Derivative Works, in at least one
          of the following places: within a NOTICE text file distributed
          as part of the Derivative Works; within the Source form or
          documentation, if provided along with the Derivative Works; or,
          within a display generated by the Derivative Works, if and
          wherever such third-party notices normally appear. The contents
          of the NOTICE file are for informational purposes only and
          do not modify the License. You may add Your own attribution
          notices within Derivative Works that You distribute, alongside
          or as an addendum to the NOTICE text from the Work, provided
          that such additional attribution notices cannot be construed
          as modifying the License.

      You may add Your own copyright statement to Your modifications and
      may provide additional or different license terms and conditions
      for use, reproduction, or distribution of Your modifications, or
      for any such Derivative Works as a whole, provided Your use,
      reproduction, and distribution of the Work otherwise complies with
      the conditions stated in this License.

   5. Submission of Contributions. Unless You explicitly state otherwise,
      any Contribution intentionally submitted for inclusion in the Work
      by You to the Licensor shall be under the terms and conditions of
      this License, without any additional terms or conditions.
      Notwithstanding the above, nothing herein shall supersede or modify
      the terms of any separate license agreement you may have executed
      with Licensor regarding such Contributions.

   6. Trademarks. This License does not grant permission to use the trade
      names, trademarks, service marks, or product names of the Licensor,
      except as required for reasonable and customary use in describing the
      origin of the Work and reproducing the content of the NOTICE file.

   7. Disclaimer of Warranty. Unless required by applicable law or
      agreed to in writing, Licensor provides the Work (and each
      Contributor provides its Contributions) on an "AS IS" BASIS,
      WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
      implied, including, without limitation, any warranties or conditions
      of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A
      PARTICULAR PURPOSE. You are solely responsible for determining the
      appropriateness of using or redistributing the Work and assume any
      risks associated with Your exercise of permissions under this License.

   8. Limitation of Liability. In no event and under no legal theory,
      whether in tort (including negligence), contract, or otherwise,
      unless required by applicable law (such as deliberate and grossly
      negligent acts) or agreed to in writing, shall any Contributor be
      liable to You for damages, including any direct, indirect, special,
      incidental, or consequential damages of any character arising as a
      result of this License or out of the use or inability to use the
      Work (including but not limited to damages for loss of goodwill,
      work stoppage, computer failure or malfunction, or any and all
      other commercial damages or losses), even if such Contributor
      has been advised of the possibility of such damages.

   9. Accepting Warranty or Additional Liability. While redistributing
      the Work or Derivative Works thereof, You may choose to offer,
      and charge a fee for, acceptance of support, warranty, indemnity,
      or other liability obligations and/or rights consistent with this
      License. However, in accepting such obligations, You may act only
      on Your own behalf and on Your sole responsibility, not on behalf
      of any other Contributor, and only if You agree to indemnify,
      defend, and hold each Contributor harmless for any liability
      incurred by, or claims asserted against, such Contributor by reason
      of your accepting any such warranty or additional liability.

   END OF TERMS AND CONDITIONS

   APPENDIX: How to apply the Apache License to your work.

      To apply the Apache License to your work, attach the following
      boilerplate notice, with the fields enclosed by brackets "{}"
      replaced with your own identifying information. (Don't include
      the brackets!)  The text should be enclosed in the appropriate
      comment syntax for the file format. We also recommend that a
      file or class name and description of purpose be included on the
      same "printed page" as the copyright notice for easier
      identification within third-party archives.

   Copyright {yyyy} {name of copyright owner}

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
````

### L-a94710b55e03

- `gopkg.in/yaml.v2 v2.4.0`: `LICENSE.libyaml`.

````text
The following files were ported to Go from C files of libyaml, and thus
are still covered by their original copyright and license:

    apic.go
    emitterc.go
    parserc.go
    readerc.go
    scannerc.go
    writerc.go
    yamlh.go
    yamlprivateh.go

Copyright (c) 2006 Kirill Simonov

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
of the Software, and to permit persons to whom the Software is furnished to do
so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
````

### L-aa1376b9bc5d

- `github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822`: `LICENSE`.

````text
Copyright (c) 2011, Open Knowledge Foundation Ltd.
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

    Redistributions of source code must retain the above copyright
    notice, this list of conditions and the following disclaimer.

    Redistributions in binary form must reproduce the above copyright
    notice, this list of conditions and the following disclaimer in
    the documentation and/or other materials provided with the
    distribution.

    Neither the name of the Open Knowledge Foundation Ltd. nor the
    names of its contributors may be used to endorse or promote
    products derived from this software without specific prior written
    permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-ad754e4f7d16

- `github.com/josharian/intern v1.0.0`: `license.md`.

````text
MIT License

Copyright (c) 2019 Josh Bleecher Snyder

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
````

### L-b8514c577c1c

- `github.com/spf13/pflag v1.0.5`: `LICENSE`.

````text
Copyright (c) 2012 Alex Ogier. All rights reserved.
Copyright (c) 2012 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-cb7684632b72

- `github.com/imdario/mergo v0.3.6`: `LICENSE`.

````text
Copyright (c) 2013 Dario Castañé. All rights reserved.
Copyright (c) 2012 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-dcdabe03bef2

- `go.uber.org/multierr v1.11.0`: `LICENSE.txt`.

````text
Copyright (c) 2017-2021 Uber Technologies, Inc.

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
````

### L-dd26a7abddd0

- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `internal/third_party/forked/golang/LICENSE`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `third_party/forked/golang/LICENSE`.

````text
Copyright (c) 2012 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-ef523ecf6292

- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `LICENSE`.

````text
Files other than internal/golang/* licensed under:


                                 Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/

   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

   1. Definitions.

      "License" shall mean the terms and conditions for use, reproduction,
      and distribution as defined by Sections 1 through 9 of this document.

      "Licensor" shall mean the copyright owner or entity authorized by
      the copyright owner that is granting the License.

      "Legal Entity" shall mean the union of the acting entity and all
      other entities that control, are controlled by, or are under common
      control with that entity. For the purposes of this definition,
      "control" means (i) the power, direct or indirect, to cause the
      direction or management of such entity, whether by contract or
      otherwise, or (ii) ownership of fifty percent (50%) or more of the
      outstanding shares, or (iii) beneficial ownership of such entity.

      "You" (or "Your") shall mean an individual or Legal Entity
      exercising permissions granted by this License.

      "Source" form shall mean the preferred form for making modifications,
      including but not limited to software source code, documentation
      source, and configuration files.

      "Object" form shall mean any form resulting from mechanical
      transformation or translation of a Source form, including but
      not limited to compiled object code, generated documentation,
      and conversions to other media types.

      "Work" shall mean the work of authorship, whether in Source or
      Object form, made available under the License, as indicated by a
      copyright notice that is included in or attached to the work
      (an example is provided in the Appendix below).

      "Derivative Works" shall mean any work, whether in Source or Object
      form, that is based on (or derived from) the Work and for which the
      editorial revisions, annotations, elaborations, or other modifications
      represent, as a whole, an original work of authorship. For the purposes
      of this License, Derivative Works shall not include works that remain
      separable from, or merely link (or bind by name) to the interfaces of,
      the Work and Derivative Works thereof.

      "Contribution" shall mean any work of authorship, including
      the original version of the Work and any modifications or additions
      to that Work or Derivative Works thereof, that is intentionally
      submitted to Licensor for inclusion in the Work by the copyright owner
      or by an individual or Legal Entity authorized to submit on behalf of
      the copyright owner. For the purposes of this definition, "submitted"
      means any form of electronic, verbal, or written communication sent
      to the Licensor or its representatives, including but not limited to
      communication on electronic mailing lists, source code control systems,
      and issue tracking systems that are managed by, or on behalf of, the
      Licensor for the purpose of discussing and improving the Work, but
      excluding communication that is conspicuously marked or otherwise
      designated in writing by the copyright owner as "Not a Contribution."

      "Contributor" shall mean Licensor and any individual or Legal Entity
      on behalf of whom a Contribution has been received by Licensor and
      subsequently incorporated within the Work.

   2. Grant of Copyright License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      copyright license to reproduce, prepare Derivative Works of,
      publicly display, publicly perform, sublicense, and distribute the
      Work and such Derivative Works in Source or Object form.

   3. Grant of Patent License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      (except as stated in this section) patent license to make, have made,
      use, offer to sell, sell, import, and otherwise transfer the Work,
      where such license applies only to those patent claims licensable
      by such Contributor that are necessarily infringed by their
      Contribution(s) alone or by combination of their Contribution(s)
      with the Work to which such Contribution(s) was submitted. If You
      institute patent litigation against any entity (including a
      cross-claim or counterclaim in a lawsuit) alleging that the Work
      or a Contribution incorporated within the Work constitutes direct
      or contributory patent infringement, then any patent licenses
      granted to You under this License for that Work shall terminate
      as of the date such litigation is filed.

   4. Redistribution. You may reproduce and distribute copies of the
      Work or Derivative Works thereof in any medium, with or without
      modifications, and in Source or Object form, provided that You
      meet the following conditions:

      (a) You must give any other recipients of the Work or
          Derivative Works a copy of this License; and

      (b) You must cause any modified files to carry prominent notices
          stating that You changed the files; and

      (c) You must retain, in the Source form of any Derivative Works
          that You distribute, all copyright, patent, trademark, and
          attribution notices from the Source form of the Work,
          excluding those notices that do not pertain to any part of
          the Derivative Works; and

      (d) If the Work includes a "NOTICE" text file as part of its
          distribution, then any Derivative Works that You distribute must
          include a readable copy of the attribution notices contained
          within such NOTICE file, excluding those notices that do not
          pertain to any part of the Derivative Works, in at least one
          of the following places: within a NOTICE text file distributed
          as part of the Derivative Works; within the Source form or
          documentation, if provided along with the Derivative Works; or,
          within a display generated by the Derivative Works, if and
          wherever such third-party notices normally appear. The contents
          of the NOTICE file are for informational purposes only and
          do not modify the License. You may add Your own attribution
          notices within Derivative Works that You distribute, alongside
          or as an addendum to the NOTICE text from the Work, provided
          that such additional attribution notices cannot be construed
          as modifying the License.

      You may add Your own copyright statement to Your modifications and
      may provide additional or different license terms and conditions
      for use, reproduction, or distribution of Your modifications, or
      for any such Derivative Works as a whole, provided Your use,
      reproduction, and distribution of the Work otherwise complies with
      the conditions stated in this License.

   5. Submission of Contributions. Unless You explicitly state otherwise,
      any Contribution intentionally submitted for inclusion in the Work
      by You to the Licensor shall be under the terms and conditions of
      this License, without any additional terms or conditions.
      Notwithstanding the above, nothing herein shall supersede or modify
      the terms of any separate license agreement you may have executed
      with Licensor regarding such Contributions.

   6. Trademarks. This License does not grant permission to use the trade
      names, trademarks, service marks, or product names of the Licensor,
      except as required for reasonable and customary use in describing the
      origin of the Work and reproducing the content of the NOTICE file.

   7. Disclaimer of Warranty. Unless required by applicable law or
      agreed to in writing, Licensor provides the Work (and each
      Contributor provides its Contributions) on an "AS IS" BASIS,
      WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
      implied, including, without limitation, any warranties or conditions
      of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A
      PARTICULAR PURPOSE. You are solely responsible for determining the
      appropriateness of using or redistributing the Work and assume any
      risks associated with Your exercise of permissions under this License.

   8. Limitation of Liability. In no event and under no legal theory,
      whether in tort (including negligence), contract, or otherwise,
      unless required by applicable law (such as deliberate and grossly
      negligent acts) or agreed to in writing, shall any Contributor be
      liable to You for damages, including any direct, indirect, special,
      incidental, or consequential damages of any character arising as a
      result of this License or out of the use or inability to use the
      Work (including but not limited to damages for loss of goodwill,
      work stoppage, computer failure or malfunction, or any and all
      other commercial damages or losses), even if such Contributor
      has been advised of the possibility of such damages.

   9. Accepting Warranty or Additional Liability. While redistributing
      the Work or Derivative Works thereof, You may choose to offer,
      and charge a fee for, acceptance of support, warranty, indemnity,
      or other liability obligations and/or rights consistent with this
      License. However, in accepting such obligations, You may act only
      on Your own behalf and on Your sole responsibility, not on behalf
      of any other Contributor, and only if You agree to indemnify,
      defend, and hold each Contributor harmless for any liability
      incurred by, or claims asserted against, such Contributor by reason
      of your accepting any such warranty or additional liability.

   END OF TERMS AND CONDITIONS

   APPENDIX: How to apply the Apache License to your work.

      To apply the Apache License to your work, attach the following
      boilerplate notice, with the fields enclosed by brackets "{}"
      replaced with your own identifying information. (Don't include
      the brackets!)  The text should be enclosed in the appropriate
      comment syntax for the file format. We also recommend that a
      file or class name and description of purpose be included on the
      same "printed page" as the copyright notice for easier
      identification within third-party archives.

   Copyright {yyyy} {name of copyright owner}

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.


------------------

internal/golang/* files licensed under:


Copyright (c) 2009 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### L-f3e49e29efc5

- `github.com/emicklei/go-restful/v3 v3.11.0`: `LICENSE`.

````text
Copyright (c) 2012,2013 Ernest Micklei

MIT License

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE
LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION
WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
````

### L-f566a9f97bac

- `github.com/cespare/xxhash/v2 v2.2.0`: `LICENSE.txt`.

````text
Copyright (c) 2016 Caleb Spare

MIT License

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE
LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION
WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
````

### L-f6c2dd3a67b5

- `gopkg.in/yaml.v2 v2.4.0`: `NOTICE`.
- `gopkg.in/yaml.v3 v3.0.1`: `NOTICE`.

````text
Copyright 2011-2016 Canonical Ltd.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
````

### N-01472a348256

- `k8s.io/api v0.30.1`: `admission/v1/doc.go`.
- `k8s.io/api v0.30.1`: `admission/v1/register.go`.
- `k8s.io/api v0.30.1`: `admission/v1/types.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1/doc.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1/register.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1/types.go`.
- `k8s.io/api v0.30.1`: `apiserverinternal/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `apiserverinternal/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `apiserverinternal/v1alpha1/types.go`.
- `k8s.io/api v0.30.1`: `core/v1/well_known_labels.go`.
- `k8s.io/api v0.30.1`: `core/v1/well_known_taints.go`.
- `k8s.io/api v0.30.1`: `discovery/v1/doc.go`.
- `k8s.io/api v0.30.1`: `discovery/v1/register.go`.
- `k8s.io/api v0.30.1`: `discovery/v1/types.go`.
- `k8s.io/api v0.30.1`: `discovery/v1/well_known_labels.go`.
- `k8s.io/api v0.30.1`: `discovery/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `discovery/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `discovery/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `discovery/v1beta1/well_known_labels.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta2/doc.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta2/register.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta2/types.go`.
- `k8s.io/api v0.30.1`: `networking/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `networking/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `networking/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `node/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `node/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `node/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1/doc.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1/register.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1/types.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/conversion.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/deepcopy.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/defaults.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/doc.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/marshal.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/register.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/types.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/types_jsonschema.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/mapper.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/negotiate.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/cache/expiring.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/buildmanagerinfo.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/capmanagers.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/conflict.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/skipnonapplied.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/stripmeta.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/structuredmerge.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1beta1/event_expansion.go`.
- `k8s.io/client-go v0.30.1`: `tools/internal/events/interfaces.go`.
- `k8s.io/client-go v0.30.1`: `tools/leaderelection/resourcelock/multilock.go`.
- `k8s.io/client-go v0.30.1`: `tools/record/util/util.go`.
- `k8s.io/client-go v0.30.1`: `util/cert/server_inspection.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/builder/webhook.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cache/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cache/multi_namespace_cache.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/conversion/conversion.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/log/zap/kube_helpers.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/log/zap/zap.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/alias.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/conversion/conversion.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/serialize.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `schema/equals.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/fields.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/jsontagutil.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/list.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/listreflect.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/listunstructured.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/map.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/mapreflect.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/mapunstructured.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/scalar.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/structreflect.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/valuereflect.go`.

````text
/*
Copyright 2019 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-04f492f5a774

- `github.com/golang/groupcache v0.0.0-20210331224755-41bb18bfe9da`: `lru/lru.go`.

````text
/*
Copyright 2013 Google Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

     http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-0583dcd8f3bf

- `github.com/google/go-cmp v0.6.0`: `cmp/internal/value/pointer.go`.

````text
// Copyright 2018, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-07e77c3d9325

- `Go standard library go1.27.5`: `src/crypto/internal/fips140/edwards25519/edwards25519.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/edwards25519/field/fe.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/edwards25519/field/fe_generic.go`.

````text
// Copyright (c) 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-07ebeff56362

- `Go standard library go1.27.5`: `src/crypto/internal/boring/doc.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/boring/goboringcrypto.h`.
- `Go standard library go1.27.5`: `src/crypto/internal/boring/notboring.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/boring/sig/sig.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/boring/sig/sig_amd64.s`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha256/sha256block_amd64.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/auth.go`.
- `Go standard library go1.27.5`: `src/internal/cpu/cpu.go`.
- `Go standard library go1.27.5`: `src/internal/cpu/cpu_x86.go`.
- `Go standard library go1.27.5`: `src/internal/cpu/cpu_x86.s`.
- `Go standard library go1.27.5`: `src/internal/poll/fd.go`.
- `Go standard library go1.27.5`: `src/internal/poll/fd_unix.go`.
- `Go standard library go1.27.5`: `src/internal/poll/hook_unix.go`.
- `Go standard library go1.27.5`: `src/internal/poll/sockopt_unix.go`.
- `Go standard library go1.27.5`: `src/internal/testlog/log.go`.
- `Go standard library go1.27.5`: `src/math/big/arith_amd64.go`.
- `Go standard library go1.27.5`: `src/math/big/sqrt.go`.
- `Go standard library go1.27.5`: `src/math/bits/bits.go`.
- `Go standard library go1.27.5`: `src/math/bits/bits_tables.go`.
- `Go standard library go1.27.5`: `src/math/erfinv.go`.
- `Go standard library go1.27.5`: `src/math/exp_amd64.go`.
- `Go standard library go1.27.5`: `src/net/error_posix.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/ciphers.go`.
- `Go standard library go1.27.5`: `src/net/rawconn.go`.
- `Go standard library go1.27.5`: `src/os/pipe2_unix.go`.
- `Go standard library go1.27.5`: `src/os/stat.go`.
- `Go standard library go1.27.5`: `src/runtime/float.go`.
- `Go standard library go1.27.5`: `src/runtime/mwbbuf.go`.
- `Go standard library go1.27.5`: `src/runtime/nonwindows_stub.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/elf.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/map.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/runtime.go`.
- `Go standard library go1.27.5`: `src/runtime/profbuf.go`.
- `Go standard library go1.27.5`: `src/runtime/proflabel.go`.
- `Go standard library go1.27.5`: `src/runtime/runtime_boring.go`.
- `Go standard library go1.27.5`: `src/runtime/rwmutex.go`.
- `Go standard library go1.27.5`: `src/runtime/stubs_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/timeasm.go`.
- `Go standard library go1.27.5`: `src/sort/slice.go`.
- `Go standard library go1.27.5`: `src/strings/builder.go`.
- `Go standard library go1.27.5`: `src/syscall/forkpipe2.go`.
- `Go standard library go1.27.5`: `src/syscall/net.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/cryptobyte/asn1.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/cryptobyte/asn1/asn1.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/cryptobyte/builder.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/cryptobyte/string.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/http/httpproxy/proxy.go`.
- `golang.org/x/net v0.60.0`: `http2/ciphers.go`.
- `golang.org/x/oauth2 v0.12.0`: `internal/doc.go`.
- `golang.org/x/sys v0.48.0`: `unix/dev_linux.go`.
- `golang.org/x/sys v0.48.0`: `unix/pagesize_unix.go`.
- `golang.org/x/sys v0.48.0`: `unix/timestruct.go`.

````text
// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-09e5f872bbed

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/fnv.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/go_collector.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/internal/metric.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/labels.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/num_threads.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/wrap.go`.
- `github.com/prometheus/procfs v0.12.0`: `fs.go`.
- `github.com/prometheus/procfs v0.12.0`: `fs_statfs_type.go`.
- `github.com/prometheus/procfs v0.12.0`: `internal/util/parse.go`.
- `github.com/prometheus/procfs v0.12.0`: `internal/util/sysreadfile.go`.
- `github.com/prometheus/procfs v0.12.0`: `ipvs.go`.
- `github.com/prometheus/procfs v0.12.0`: `mdstat.go`.
- `github.com/prometheus/procfs v0.12.0`: `mountstats.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_dev.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_unix.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_io.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_limits.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_ns.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_stat.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_status.go`.
- `github.com/prometheus/procfs v0.12.0`: `stat.go`.

````text
// Copyright 2018 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-09f01176e627

- `Go standard library go1.27.5`: `src/context/context.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha3/hashes.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha3/keccakf.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha3/sha3.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha3/shake.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/sysrand/rand_getrandom.go`.
- `Go standard library go1.27.5`: `src/internal/goarch/goarch_amd64.go`.
- `Go standard library go1.27.5`: `src/internal/profile/encode.go`.
- `Go standard library go1.27.5`: `src/internal/profile/filter.go`.
- `Go standard library go1.27.5`: `src/internal/profile/profile.go`.
- `Go standard library go1.27.5`: `src/internal/profile/proto.go`.
- `Go standard library go1.27.5`: `src/internal/profile/prune.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/runtime_hash64.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/sys/consts.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/sys/nih.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/getrandom_linux.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/sysnum_linux_amd64.go`.
- `Go standard library go1.27.5`: `src/math/big/float.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/databuffer.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/errors.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/flow.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/frame.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/gotrack.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/http2.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/pipe.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/server.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/write.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/writesched.go`.
- `Go standard library go1.27.5`: `src/os/sticky_notbsd.go`.
- `Go standard library go1.27.5`: `src/os/sys_unix.go`.
- `Go standard library go1.27.5`: `src/path/filepath/symlink_unix.go`.
- `Go standard library go1.27.5`: `src/regexp/onepass.go`.
- `Go standard library go1.27.5`: `src/runtime/alg.go`.
- `Go standard library go1.27.5`: `src/runtime/asm.s`.
- `Go standard library go1.27.5`: `src/runtime/cgo.go`.
- `Go standard library go1.27.5`: `src/runtime/chan.go`.
- `Go standard library go1.27.5`: `src/runtime/cputicks.go`.
- `Go standard library go1.27.5`: `src/runtime/debug/stubs.go`.
- `Go standard library go1.27.5`: `src/runtime/go_tls.h`.
- `Go standard library go1.27.5`: `src/runtime/heapdump.go`.
- `Go standard library go1.27.5`: `src/runtime/iface.go`.
- `Go standard library go1.27.5`: `src/runtime/malloc.go`.
- `Go standard library go1.27.5`: `src/runtime/map.go`.
- `Go standard library go1.27.5`: `src/runtime/memclr_amd64.s`.
- `Go standard library go1.27.5`: `src/runtime/os_linux_noauxv.go`.
- `Go standard library go1.27.5`: `src/runtime/panic.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/protobuf.go`.
- `Go standard library go1.27.5`: `src/runtime/proc.go`.
- `Go standard library go1.27.5`: `src/runtime/race0.go`.
- `Go standard library go1.27.5`: `src/runtime/rdebug.go`.
- `Go standard library go1.27.5`: `src/runtime/string.go`.
- `Go standard library go1.27.5`: `src/runtime/stubs.go`.
- `Go standard library go1.27.5`: `src/runtime/stubs2.go`.
- `Go standard library go1.27.5`: `src/runtime/symtab.go`.
- `Go standard library go1.27.5`: `src/runtime/tagptr_64bit.go`.
- `Go standard library go1.27.5`: `src/sync/atomic/value.go`.
- `Go standard library go1.27.5`: `src/syscall/flock_linux.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/http2/hpack/encode.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/http2/hpack/hpack.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/http2/hpack/huffman.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/http2/hpack/tables.go`.
- `golang.org/x/net v0.60.0`: `http2/databuffer.go`.
- `golang.org/x/net v0.60.0`: `http2/errors.go`.
- `golang.org/x/net v0.60.0`: `http2/flow.go`.
- `golang.org/x/net v0.60.0`: `http2/frame.go`.
- `golang.org/x/net v0.60.0`: `http2/gotrack.go`.
- `golang.org/x/net v0.60.0`: `http2/hpack/encode.go`.
- `golang.org/x/net v0.60.0`: `http2/hpack/hpack.go`.
- `golang.org/x/net v0.60.0`: `http2/hpack/huffman.go`.
- `golang.org/x/net v0.60.0`: `http2/hpack/tables.go`.
- `golang.org/x/net v0.60.0`: `http2/http2.go`.
- `golang.org/x/net v0.60.0`: `http2/pipe.go`.
- `golang.org/x/net v0.60.0`: `http2/write.go`.
- `golang.org/x/oauth2 v0.12.0`: `internal/oauth2.go`.
- `golang.org/x/oauth2 v0.12.0`: `internal/token.go`.
- `golang.org/x/oauth2 v0.12.0`: `internal/transport.go`.
- `golang.org/x/oauth2 v0.12.0`: `oauth2.go`.
- `golang.org/x/oauth2 v0.12.0`: `token.go`.
- `golang.org/x/oauth2 v0.12.0`: `transport.go`.
- `golang.org/x/sys v0.48.0`: `unix/fcntl.go`.

````text
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-0b88c1cf0f4d

- `Go standard library go1.27.5`: `src/crypto/fips140/enforcement.go`.
- `Go standard library go1.27.5`: `src/crypto/hpke/aead.go`.
- `Go standard library go1.27.5`: `src/crypto/hpke/aead_fips140v1.26.go`.
- `Go standard library go1.27.5`: `src/crypto/hpke/kdf.go`.
- `Go standard library go1.27.5`: `src/crypto/hpke/kem.go`.
- `Go standard library go1.27.5`: `src/crypto/hpke/pq.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/constanttime/constant_time.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/entropy/v1.0.0/entropy.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/entropy/v1.0.0/sha384.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/mldsa/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/mldsa/field.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/mldsa/mldsa.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/mldsa/semiexpanded.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/notpurego.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140cache/cache.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140deps/time/time.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/rand/rand.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/rand/rand_fips140v1.26.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/defaults_fips140.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/constraints.go`.
- `Go standard library go1.27.5`: `src/go/ast/directive.go`.
- `Go standard library go1.27.5`: `src/go/token/tree.go`.
- `Go standard library go1.27.5`: `src/internal/abi/bounds.go`.
- `Go standard library go1.27.5`: `src/internal/cpu/cpu_x86_other.go`.
- `Go standard library go1.27.5`: `src/internal/cpu/datacache_x86.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/xchg8.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/cgroup/cgroup.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/cgroup/cgroup_linux.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/cgroup/line_reader.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/cgroup/runtime.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/malloc.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/expand_amd64.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/expand_reference.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/filter.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/filter_amd64.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/filter_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/scan_amd64.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/scan_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/scan_go.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/gc/scan/scan_reference.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/pprof/label/labelset.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/deps.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/pow10tab.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/kernel_version_ge.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/renameat_sysnum_linux.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/utimes.go`.
- `Go standard library go1.27.5`: `src/internal/trace/tracev2/doc.go`.
- `Go standard library go1.27.5`: `src/log/slog/multi_handler.go`.
- `Go standard library go1.27.5`: `src/math/big/arith_amd64.s`.
- `Go standard library go1.27.5`: `src/net/file_posix.go`.
- `Go standard library go1.27.5`: `src/net/http/clientconn.go`.
- `Go standard library go1.27.5`: `src/net/http/csrf.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/writesched_priority_rfc9218.go`.
- `Go standard library go1.27.5`: `src/net/sendfile_nonwindows.go`.
- `Go standard library go1.27.5`: `src/net/url/encoding_table.go`.
- `Go standard library go1.27.5`: `src/os/removeall_unix.go`.
- `Go standard library go1.27.5`: `src/runtime/cgroup_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/dit.go`.
- `Go standard library go1.27.5`: `src/runtime/fipsbypass.go`.
- `Go standard library go1.27.5`: `src/runtime/hexdump.go`.
- `Go standard library go1.27.5`: `src/runtime/linkname_shim.go`.
- `Go standard library go1.27.5`: `src/runtime/list.go`.
- `Go standard library go1.27.5`: `src/runtime/list_manual.go`.
- `Go standard library go1.27.5`: `src/runtime/malloc_stubs.go`.
- `Go standard library go1.27.5`: `src/runtime/mgcmark_greenteagc.go`.
- `Go standard library go1.27.5`: `src/runtime/os_linux64.go`.
- `Go standard library go1.27.5`: `src/runtime/preempt_xreg.go`.
- `Go standard library go1.27.5`: `src/runtime/runtime_clearenv.go`.
- `Go standard library go1.27.5`: `src/runtime/set_vma_name_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/trace/batch.go`.
- `Go standard library go1.27.5`: `src/runtime/trace/encoding.go`.
- `Go standard library go1.27.5`: `src/runtime/trace/flightrecorder.go`.
- `Go standard library go1.27.5`: `src/runtime/trace/recorder.go`.
- `Go standard library go1.27.5`: `src/runtime/trace/subscribe.go`.
- `Go standard library go1.27.5`: `src/runtime/valgrind0.go`.
- `Go standard library go1.27.5`: `src/strconv/number.go`.
- `Go standard library go1.27.5`: `src/unique/canonmap.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/chacha20poly1305/fips140only_go1.26.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/dns/dnsmessage/svcb.go`.
- `golang.org/x/net v0.60.0`: `http2/config_go126.go`.
- `golang.org/x/net v0.60.0`: `internal/httpcommon/ascii.go`.
- `golang.org/x/net v0.60.0`: `internal/httpcommon/headermap.go`.
- `golang.org/x/net v0.60.0`: `internal/httpcommon/request.go`.
- `golang.org/x/net v0.60.0`: `internal/httpsfv/httpsfv.go`.
- `golang.org/x/sys v0.48.0`: `unix/auxv.go`.

````text
// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-115b35d4c33d

- `Go standard library go1.27.5`: `src/runtime/memmove_amd64.s`.

````text
// Derived from Inferno's libkern/memmove-386.s (adapted for amd64)
// https://bitbucket.org/inferno-os/inferno-os/src/master/libkern/memmove-386.s
//
//         Copyright © 1994-1999 Lucent Technologies Inc. All rights reserved.
//         Revisions Copyright © 2000-2007 Vita Nuova Holdings Limited (www.vitanuova.com).  All rights reserved.
//         Portions Copyright 2009 The Go Authors. All rights reserved.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.  IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-1171afe95118

- `k8s.io/api v0.30.1`: `apps/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta2/doc.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta2/register.go`.
- `k8s.io/api v0.30.1`: `authentication/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `authentication/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `authorization/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v1/doc.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v1/register.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v1/types.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta1/doc.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta1/register.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta1/types.go`.
- `k8s.io/api v0.30.1`: `batch/v1/doc.go`.
- `k8s.io/api v0.30.1`: `batch/v1/register.go`.
- `k8s.io/api v0.30.1`: `batch/v1/types.go`.
- `k8s.io/api v0.30.1`: `certificates/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `certificates/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `extensions/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `policy/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `policy/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `rbac/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `rbac/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `rbac/v1alpha1/types.go`.
- `k8s.io/api v0.30.1`: `storage/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `storage/v1beta1/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/priority.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/internalversion/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/internalversion/scheme/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/helpers.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/labels.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/meta.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/micro_time.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/micro_time_proto.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/fields/requirements.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/codec_check.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/schema/interfaces.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/negotiated_codec.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/selection/operator.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/cache/lruexpirecache.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/net/http.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/net/interface.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/net/util.go`.
- `k8s.io/client-go v0.30.1`: `discovery/helper.go`.
- `k8s.io/client-go v0.30.1`: `dynamic/interface.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/event_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/namespace_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/node_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/pod_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/service_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/deployment_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1beta1/eviction_expansion.go`.
- `k8s.io/client-go v0.30.1`: `metadata/interface.go`.
- `k8s.io/client-go v0.30.1`: `rest/config.go`.
- `k8s.io/client-go v0.30.1`: `rest/plugin.go`.
- `k8s.io/client-go v0.30.1`: `rest/url_utils.go`.
- `k8s.io/client-go v0.30.1`: `restmapper/discovery.go`.
- `k8s.io/client-go v0.30.1`: `restmapper/shortcut.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/fake_custom_store.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/mutation_detector.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/reflector_metrics.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/helpers.go`.
- `k8s.io/client-go v0.30.1`: `tools/leaderelection/resourcelock/interface.go`.
- `k8s.io/client-go v0.30.1`: `util/cert/csr.go`.
- `k8s.io/client-go v0.30.1`: `util/homedir/homedir.go`.
- `k8s.io/client-go v0.30.1`: `util/workqueue/default_rate_limiters.go`.
- `k8s.io/client-go v0.30.1`: `util/workqueue/delaying_queue.go`.
- `k8s.io/client-go v0.30.1`: `util/workqueue/metrics.go`.
- `k8s.io/client-go v0.30.1`: `util/workqueue/parallelizer.go`.
- `k8s.io/client-go v0.30.1`: `util/workqueue/rate_limiting_queue.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/common/common.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/common/doc.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `net/ipnet.go`.

````text
/*
Copyright 2016 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-1331bd2c3122

- `github.com/go-logr/zapr v1.3.0`: `zapr.go`.

````text
// Copyright 2018 Solly Ross
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-15cc66b91ac9

- `Go standard library go1.27.5`: `src/bufio/scan.go`.
- `Go standard library go1.27.5`: `src/crypto/elliptic/nistec.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/gcm/gcm.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/rsa/pkcs1v22.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha512/sha512block_amd64.go`.
- `Go standard library go1.27.5`: `src/crypto/md5/md5block.go`.
- `Go standard library go1.27.5`: `src/crypto/md5/md5block_decl.go`.
- `Go standard library go1.27.5`: `src/encoding/encoding.go`.
- `Go standard library go1.27.5`: `src/internal/poll/fd_mutex.go`.
- `Go standard library go1.27.5`: `src/internal/poll/fd_poll_runtime.go`.
- `Go standard library go1.27.5`: `src/internal/poll/sock_cloexec.go`.
- `Go standard library go1.27.5`: `src/internal/singleflight/singleflight.go`.
- `Go standard library go1.27.5`: `src/net/sock_cloexec.go`.
- `Go standard library go1.27.5`: `src/regexp/syntax/perl_groups.go`.
- `Go standard library go1.27.5`: `src/runtime/debug/debug.s`.
- `Go standard library go1.27.5`: `src/runtime/debug/garbage.go`.
- `Go standard library go1.27.5`: `src/runtime/funcdata.h`.
- `Go standard library go1.27.5`: `src/runtime/netpoll.go`.
- `Go standard library go1.27.5`: `src/runtime/netpoll_epoll.go`.
- `Go standard library go1.27.5`: `src/runtime/signal_amd64.go`.
- `Go standard library go1.27.5`: `src/runtime/signal_linux_amd64.go`.
- `Go standard library go1.27.5`: `src/runtime/stack.go`.
- `Go standard library go1.27.5`: `src/runtime/sys_x86.go`.
- `Go standard library go1.27.5`: `src/runtime/textflag.h`.
- `Go standard library go1.27.5`: `src/strconv/isprint.go`.
- `Go standard library go1.27.5`: `src/sync/pool.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/transform/transform.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/norm/transform.go`.
- `github.com/evanphx/json-patch/v5 v5.9.0`: `internal/json/fold.go`.
- `golang.org/x/text v0.42.0`: `transform/transform.go`.
- `golang.org/x/text v0.42.0`: `unicode/norm/transform.go`.
- `k8s.io/apimachinery v0.30.1`: `third_party/forked/golang/json/fields.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/fold.go`.
- `sigs.k8s.io/yaml v1.3.0`: `fields.go`.

````text
// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-19904c9d2c86

- `Go standard library go1.27.5`: `src/crypto/internal/fips140/edwards25519/scalar.go`.

````text
// Copyright (c) 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-1c830a763cea

- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/gcm/gcm_asm.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/p256_asm.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha3/sha3_amd64.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/root_linux.go`.
- `Go standard library go1.27.5`: `src/internal/goos/goos.go`.
- `Go standard library go1.27.5`: `src/internal/poll/hook_cloexec.go`.
- `Go standard library go1.27.5`: `src/internal/race/doc.go`.
- `Go standard library go1.27.5`: `src/internal/race/norace.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/atomic_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/stubs.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/sys/sys.go`.
- `Go standard library go1.27.5`: `src/math/big/decimal.go`.
- `Go standard library go1.27.5`: `src/math/big/floatconv.go`.
- `Go standard library go1.27.5`: `src/math/big/floatmarsh.go`.
- `Go standard library go1.27.5`: `src/math/big/ftoa.go`.
- `Go standard library go1.27.5`: `src/math/big/intconv.go`.
- `Go standard library go1.27.5`: `src/math/big/intmarsh.go`.
- `Go standard library go1.27.5`: `src/math/big/natconv.go`.
- `Go standard library go1.27.5`: `src/math/big/ratconv.go`.
- `Go standard library go1.27.5`: `src/math/big/ratmarsh.go`.
- `Go standard library go1.27.5`: `src/mime/encodedword.go`.
- `Go standard library go1.27.5`: `src/mime/quotedprintable/writer.go`.
- `Go standard library go1.27.5`: `src/net/addrselect.go`.
- `Go standard library go1.27.5`: `src/net/conf.go`.
- `Go standard library go1.27.5`: `src/net/file.go`.
- `Go standard library go1.27.5`: `src/net/hook.go`.
- `Go standard library go1.27.5`: `src/net/hook_unix.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/client_conn_pool.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/transport.go`.
- `Go standard library go1.27.5`: `src/net/http/method.go`.
- `Go standard library go1.27.5`: `src/net/nss.go`.
- `Go standard library go1.27.5`: `src/os/exec/exec_unix.go`.
- `Go standard library go1.27.5`: `src/os/signal/doc.go`.
- `Go standard library go1.27.5`: `src/regexp/backtrack.go`.
- `Go standard library go1.27.5`: `src/runtime/asm_ppc64x.h`.
- `Go standard library go1.27.5`: `src/runtime/cgo_mmap.go`.
- `Go standard library go1.27.5`: `src/runtime/cgocheck.go`.
- `Go standard library go1.27.5`: `src/runtime/cpuflags_amd64.go`.
- `Go standard library go1.27.5`: `src/runtime/fastlog2.go`.
- `Go standard library go1.27.5`: `src/runtime/mbarrier.go`.
- `Go standard library go1.27.5`: `src/runtime/msan0.go`.
- `Go standard library go1.27.5`: `src/runtime/sys_nonppc64x.go`.
- `Go standard library go1.27.5`: `src/runtime/trace/trace.go`.
- `Go standard library go1.27.5`: `src/strconv/doc.go`.
- `Go standard library go1.27.5`: `src/strings/compare.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/bidi/bidi.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/bidi/bracket.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/bidi/core.go`.
- `golang.org/x/sys v0.48.0`: `unix/constants.go`.
- `golang.org/x/text v0.42.0`: `unicode/bidi/bidi.go`.
- `golang.org/x/text v0.42.0`: `unicode/bidi/bracket.go`.
- `golang.org/x/text v0.42.0`: `unicode/bidi/core.go`.
- `golang.org/x/time v0.3.0`: `rate/rate.go`.

````text
// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-1dd06015cb03

- `Go standard library go1.27.5`: `src/compress/flate/level1.go`.
- `Go standard library go1.27.5`: `src/compress/flate/level2.go`.
- `Go standard library go1.27.5`: `src/compress/flate/level3.go`.
- `Go standard library go1.27.5`: `src/compress/flate/level4.go`.
- `Go standard library go1.27.5`: `src/compress/flate/level5.go`.
- `Go standard library go1.27.5`: `src/compress/flate/level6.go`.
- `Go standard library go1.27.5`: `src/compress/flate/load_store.go`.
- `Go standard library go1.27.5`: `src/compress/flate/regmask_amd64.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/drbg/entropy_fips140.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/rsa/largeexponent.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140only/random_fips140v1.28.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/rand/random_fips140v1.28.go`.
- `Go standard library go1.27.5`: `src/crypto/mldsa/mldsa.go`.
- `Go standard library go1.27.5`: `src/crypto/mldsa/mldsa_fips140v1.26.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/policy.go`.
- `Go standard library go1.27.5`: `src/database/sql/closemu.go`.
- `Go standard library go1.27.5`: `src/database/sql/internal/sql.go`.
- `Go standard library go1.27.5`: `src/encoding/json/internal/jsonopts/options_format.go`.
- `Go standard library go1.27.5`: `src/internal/mediatype/mediatype.go`.
- `Go standard library go1.27.5`: `src/internal/poll/fstatat_unix.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/linkname.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/memhash_aes.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/memhash_aes_asm.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/memhash_align_check.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/memhash_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/memhash_nosimd_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/runtime_alg.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/uscale.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/fchmodat_linux.go`.
- `Go standard library go1.27.5`: `src/net/http/http2.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/common.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/api.go`.
- `Go standard library go1.27.5`: `src/os/exec/lookpath.go`.
- `Go standard library go1.27.5`: `src/os/statat.go`.
- `Go standard library go1.27.5`: `src/os/statat_unix.go`.
- `Go standard library go1.27.5`: `src/runtime/libinit.go`.
- `Go standard library go1.27.5`: `src/uuid/uuid.go`.
- `golang.org/x/net v0.60.0`: `http2/client_priority_go127.go`.
- `golang.org/x/net v0.60.0`: `http2/clientconn.go`.
- `golang.org/x/net v0.60.0`: `http2/server_common.go`.
- `golang.org/x/net v0.60.0`: `http2/server_wrap.go`.
- `golang.org/x/net v0.60.0`: `http2/transport_common.go`.
- `golang.org/x/net v0.60.0`: `http2/transport_wrap.go`.
- `golang.org/x/net v0.60.0`: `http2/writesched_common.go`.
- `golang.org/x/net v0.60.0`: `internal/httpcommon/gzip.go`.
- `golang.org/x/sys v0.48.0`: `unix/readv_unix.go`.

````text
// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-20f1f22d3dac

- `github.com/matttproud/golang_protobuf_extensions v1.0.4`: `pbutil/decode.go`.
- `github.com/matttproud/golang_protobuf_extensions v1.0.4`: `pbutil/doc.go`.
- `github.com/matttproud/golang_protobuf_extensions v1.0.4`: `pbutil/encode.go`.

````text
// Copyright 2013 Matt T. Proud
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-23be2d1bba11

- `github.com/gogo/protobuf v1.3.2`: `proto/duration.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/table_marshal.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/table_merge.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/table_unmarshal.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/timestamp.go`.

````text
// Go support for Protocol Buffers - Google's data interchange format
//
// Copyright 2016 The Go Authors.  All rights reserved.
// https://github.com/golang/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google Inc. nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-25d2a7982d51

- `github.com/gogo/protobuf v1.3.2`: `proto/encode_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/extensions_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/lib_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/skip_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/text_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `sortkeys/sortkeys.go`.

````text
// Protocol Buffers for Go with Gadgets
//
// Copyright (c) 2013, The GoGo Authors. All rights reserved.
// http://github.com/gogo/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-2a80c68726bd

- `Go standard library go1.27.5`: `src/internal/bytealg/equal_generic.go`.
- `Go standard library go1.27.5`: `src/internal/oserror/errors.go`.
- `Go standard library go1.27.5`: `src/internal/poll/errno_unix.go`.
- `Go standard library go1.27.5`: `src/internal/profile/merge.go`.
- `Go standard library go1.27.5`: `src/internal/reflectlite/asm.s`.
- `Go standard library go1.27.5`: `src/math/bits/bits_errors.go`.
- `Go standard library go1.27.5`: `src/math/fma.go`.
- `Go standard library go1.27.5`: `src/net/http/clone.go`.
- `Go standard library go1.27.5`: `src/os/error_errno.go`.
- `Go standard library go1.27.5`: `src/runtime/checkptr.go`.
- `Go standard library go1.27.5`: `src/runtime/debuglog.go`.
- `Go standard library go1.27.5`: `src/runtime/debuglog_off.go`.
- `Go standard library go1.27.5`: `src/runtime/mgcscavenge.go`.
- `Go standard library go1.27.5`: `src/runtime/mpagealloc.go`.
- `Go standard library go1.27.5`: `src/runtime/mpagealloc_64bit.go`.
- `Go standard library go1.27.5`: `src/runtime/mpagecache.go`.
- `Go standard library go1.27.5`: `src/runtime/mpallocbits.go`.
- `Go standard library go1.27.5`: `src/runtime/mranges.go`.
- `Go standard library go1.27.5`: `src/runtime/nbpipe_pipe2.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/pprof_rusage.go`.
- `Go standard library go1.27.5`: `src/runtime/preempt.go`.
- `Go standard library go1.27.5`: `src/runtime/sigqueue_note.go`.
- `Go standard library go1.27.5`: `src/runtime/time_nofake.go`.
- `Go standard library go1.27.5`: `src/sync/poolqueue.go`.
- `Go standard library go1.27.5`: `src/syscall/sockcmsg_unix_other.go`.
- `Go standard library go1.27.5`: `src/syscall/time_nofake.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/byteorder.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/cpu_linux_noinit.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/hwcap_linux.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/buffer.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/defaults.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/discard.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/proto.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/registry.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/wire.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/wrappers.go`.
- `golang.org/x/sys v0.48.0`: `unix/fdset.go`.
- `golang.org/x/sys v0.48.0`: `unix/readdirent_getdents.go`.
- `golang.org/x/sys v0.48.0`: `unix/sockcmsg_unix_other.go`.
- `golang.org/x/term v0.46.0`: `term.go`.
- `golang.org/x/term v0.46.0`: `term_unix.go`.
- `google.golang.org/protobuf v1.33.0`: `encoding/prototext/doc.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/descopts/options.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/messageset/messageset.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filedesc/build.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filedesc/desc.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filedesc/desc_init.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filedesc/desc_lazy.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filedesc/desc_list.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filedesc/placeholder.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filetype/build.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/any_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/api_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/descriptor_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/doc.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/duration_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/empty_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/field_mask_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/go_features_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/goname.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/map_entry.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/source_context_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/struct_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/timestamp_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/type_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/wrappers.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/genid/wrappers_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/checkinit.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_extension.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_field.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_map.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_map_go112.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_message.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_messageset.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_tables.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_unsafe.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/decode.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/encode.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/enum.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/extension.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/legacy_export.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/message_reflect.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/validate.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/weak.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/strs/strings.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/version/version.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/checkinit.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/doc.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/encode.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/equal.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/extension.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/merge.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/messageset.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/proto_methods.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/reset.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/size.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/wrappers.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protodesc/desc_init.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protodesc/desc_resolve.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protodesc/desc_validate.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protodesc/editions.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protodesc/proto.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/source.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/source_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `runtime/protoiface/methods.go`.
- `google.golang.org/protobuf v1.33.0`: `runtime/protoimpl/version.go`.

````text
// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-2ba14181c288

- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/schemaconv/proto_models.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/internal/field/selector/utils.go`.

````text
/*
Copyright 2022 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-2d1050b731b1

- `github.com/gogo/protobuf v1.3.2`: `proto/decode.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/encode.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/extensions.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/lib.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/message_set.go`.

````text
// Go support for Protocol Buffers - Google's data interchange format
//
// Copyright 2010 The Go Authors.  All rights reserved.
// https://github.com/golang/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google Inc. nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-2f706d67271d

- `google.golang.org/protobuf v1.33.0`: `types/descriptorpb/descriptor.pb.go`.
- `google.golang.org/protobuf v1.33.0`: `types/known/anypb/any.pb.go`.
- `google.golang.org/protobuf v1.33.0`: `types/known/durationpb/duration.pb.go`.
- `google.golang.org/protobuf v1.33.0`: `types/known/timestamppb/timestamp.pb.go`.

````text
// Protocol Buffers - Google's data interchange format
// Copyright 2008 Google Inc.  All rights reserved.
// https://developers.google.com/protocol-buffers/
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google Inc. nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-375552032514

- `Go standard library go1.27.5`: `src/crypto/internal/fips140/edwards25519/scalarmult.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/edwards25519/tables.go`.

````text
// Copyright (c) 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-3d961464fcad

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/build_info_collector.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/collectors/collectors.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/collectors/dbstats_collector.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/collectors/expvar_collector.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/collectors/go_collector_latest.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/collectors/process_collector.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/go_collector_latest.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/internal/go_collector_options.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/internal/go_runtime_metrics.go`.
- `github.com/prometheus/procfs v0.12.0`: `cmdline.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_cgroups.go`.

````text
// Copyright 2021 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-3efcfa618053

- `github.com/prometheus/common v0.44.0`: `expfmt/openmetrics_create.go`.
- `github.com/prometheus/procfs v0.12.0`: `cpuinfo_x86.go`.
- `github.com/prometheus/procfs v0.12.0`: `kernel_random.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_conntrackstat.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_ip_socket.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_protocols.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_tcp.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_udp.go`.
- `github.com/prometheus/procfs v0.12.0`: `netstat.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_cgroup.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_smaps.go`.
- `github.com/prometheus/procfs v0.12.0`: `slab.go`.

````text
// Copyright 2020 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-3f3dc9b2e95b

- `go.uber.org/multierr v1.11.0`: `error.go`.
- `go.uber.org/multierr v1.11.0`: `error_post_go120.go`.

````text
// Copyright (c) 2017-2023 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-402448500f34

- `k8s.io/api v0.30.1`: `authentication/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `authorization/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `authorization/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `core/v1/doc.go`.
- `k8s.io/api v0.30.1`: `core/v1/register.go`.
- `k8s.io/api v0.30.1`: `core/v1/types.go`.
- `k8s.io/api v0.30.1`: `extensions/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `extensions/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `policy/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `storage/v1beta1/register.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/help.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/resource/quantity_proto.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/resource/scale_int.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/group_version.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/time_proto.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/unstructured/helpers.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/unstructured/unstructured.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/unstructured/unstructured_list.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/validation/validation.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/watch.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/conversion/deep_equal.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/fields/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/fields/fields.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/fields/selector.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/register.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/schema/group_version.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/scheme_builder.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/protobuf/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/protobuf/protobuf.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/streaming/streaming.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/swagger_doc_generator.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/types_proto.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/types/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/types/namespacedname.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/types/nodename.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/types/patch.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/types/uid.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/errors/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/errors/errors.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/framer/framer.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/json/json.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/net/port_range.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/net/port_split.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/validation/field/path.go`.
- `k8s.io/client-go v0.30.1`: `discovery/discovery_client.go`.
- `k8s.io/client-go v0.30.1`: `rest/urlbackoff.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/controller.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/listwatch.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/shared_informer.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/undelta_store.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/doc.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/helpers.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `tools/leaderelection/healthzadaptor.go`.
- `k8s.io/client-go v0.30.1`: `tools/leaderelection/leaderelection.go`.
- `k8s.io/client-go v0.30.1`: `tools/metrics/metrics.go`.
- `k8s.io/client-go v0.30.1`: `tools/record/events_cache.go`.
- `k8s.io/client-go v0.30.1`: `tools/record/fake.go`.
- `k8s.io/client-go v0.30.1`: `transport/cache.go`.
- `k8s.io/client-go v0.30.1`: `transport/config.go`.
- `k8s.io/client-go v0.30.1`: `transport/round_trippers.go`.
- `k8s.io/client-go v0.30.1`: `transport/transport.go`.
- `k8s.io/client-go v0.30.1`: `util/flowcontrol/backoff.go`.
- `k8s.io/client-go v0.30.1`: `util/workqueue/queue.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `trace/trace.go`.

````text
/*
Copyright 2015 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-4adb0ccb75b9

- `go.uber.org/zap v1.26.0`: `internal/level_enabler.go`.

````text
// Copyright (c) 2022 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-4c83a85d749a

- `github.com/gogo/protobuf v1.3.2`: `proto/deprecated.go`.

````text
// Go support for Protocol Buffers - Google's data interchange format
//
// Copyright 2018 The Go Authors.  All rights reserved.
// https://github.com/golang/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google Inc. nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-4e0141bcb5ab

- `go.uber.org/zap v1.26.0`: `sink.go`.
- `go.uber.org/zap v1.26.0`: `writer.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/sampler.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/tee.go`.

````text
// Copyright (c) 2016-2022 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-4eb9182e6a43

- `Go standard library go1.27.5`: `src/internal/profile/graph.go`.

````text
// Copyright 2014 Google Inc. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-51bc16006d9e

- `github.com/google/uuid v1.3.0`: `dce.go`.
- `github.com/google/uuid v1.3.0`: `doc.go`.
- `github.com/google/uuid v1.3.0`: `hash.go`.
- `github.com/google/uuid v1.3.0`: `marshal.go`.
- `github.com/google/uuid v1.3.0`: `node.go`.
- `github.com/google/uuid v1.3.0`: `sql.go`.
- `github.com/google/uuid v1.3.0`: `time.go`.
- `github.com/google/uuid v1.3.0`: `util.go`.
- `github.com/google/uuid v1.3.0`: `version1.go`.
- `github.com/google/uuid v1.3.0`: `version4.go`.

````text
// Copyright 2016 Google Inc.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-59c26104c1ba

- `github.com/prometheus/common v0.44.0`: `internal/bitbucket.org/ww/goautoneg/autoneg.go`.

````text
/*
Copyright (c) 2011, Open Knowledge Foundation Ltd.
All rights reserved.

HTTP Content-Type Autonegotiation.

The functions in this package implement the behaviour specified in
http://www.w3.org/Protocols/rfc2616/rfc2616-sec14.html

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

	Redistributions of source code must retain the above copyright
	notice, this list of conditions and the following disclaimer.

	Redistributions in binary form must reproduce the above copyright
	notice, this list of conditions and the following disclaimer in
	the documentation and/or other materials provided with the
	distribution.

	Neither the name of the Open Knowledge Foundation Ltd. nor the
	names of its contributors may be used to endorse or promote
	products derived from this software without specific prior written
	permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
*/
````

### N-5b6151aaee0a

- `github.com/go-logr/logr v1.4.1`: `context_slog.go`.
- `github.com/go-logr/logr v1.4.1`: `logr.go`.
- `github.com/go-logr/zapr v1.3.0`: `zapr.go`.

````text
/*
Copyright 2019 The logr Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-5d03d9fc44b9

- `k8s.io/api v0.30.1`: `admissionregistration/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1alpha1/types.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2beta1/doc.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2beta1/register.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2beta1/types.go`.
- `k8s.io/api v0.30.1`: `authentication/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `authentication/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `authentication/v1alpha1/types.go`.
- `k8s.io/api v0.30.1`: `certificates/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `certificates/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta3/doc.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta3/register.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta3/types.go`.
- `k8s.io/api v0.30.1`: `networking/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `networking/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `networking/v1alpha1/types.go`.
- `k8s.io/api v0.30.1`: `resource/v1alpha2/doc.go`.
- `k8s.io/api v0.30.1`: `resource/v1alpha2/register.go`.
- `k8s.io/api v0.30.1`: `resource/v1alpha2/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/allocator.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/fieldmanager.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/lastapplied.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/manager.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/typeconverter.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/sets/byte.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/sets/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/sets/empty.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/sets/int.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/sets/int32.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/sets/int64.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/sets/set.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/sets/string.go`.
- `k8s.io/client-go v0.30.1`: `discovery/aggregated_discovery.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/retry_with_deadline.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/synctrack/synctrack.go`.
- `k8s.io/client-go v0.30.1`: `transport/cache_go118.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/cached/cache.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/flags.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/schemaconv/openapi.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/util/proto/document_v3.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/gnostic.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/certwatcher/metrics/metrics.go`.

````text
/*
Copyright 2022 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-5d22dd98e304

- `github.com/google/go-cmp v0.6.0`: `cmp/internal/value/name.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/report_references.go`.

````text
// Copyright 2020, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-5e1796b49545

- `golang.org/x/sys v0.48.0`: `unix/endian_little.go`.

````text
// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
//go:build 386 || amd64 || amd64p32 || alpha || arm || arm64 || loong64 || mipsle || mips64le || mips64p32le || nios2 || ppc64le || riscv || riscv64 || sh
````

### N-6367a7f1fcd0

- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/managers.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `merge/update.go`.

````text
/*
Copyright 2018 The Kubernetes Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-654e80232607

- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/manager/server.go`.

````text
/*
Copyright 2022 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

   http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-67233a3807b5

- `k8s.io/api v0.30.1`: `certificates/v1/doc.go`.
- `k8s.io/api v0.30.1`: `certificates/v1/register.go`.
- `k8s.io/api v0.30.1`: `certificates/v1/types.go`.
- `k8s.io/api v0.30.1`: `core/v1/lifecycle.go`.
- `k8s.io/api v0.30.1`: `events/v1/doc.go`.
- `k8s.io/api v0.30.1`: `events/v1/register.go`.
- `k8s.io/api v0.30.1`: `events/v1/types.go`.
- `k8s.io/api v0.30.1`: `networking/v1/well_known_annotations.go`.
- `k8s.io/api v0.30.1`: `networking/v1beta1/well_known_annotations.go`.
- `k8s.io/api v0.30.1`: `node/v1/doc.go`.
- `k8s.io/api v0.30.1`: `node/v1/register.go`.
- `k8s.io/api v0.30.1`: `node/v1/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/conditions.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/micro_time_fuzz.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/time_fuzz.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/intstr/instr_fuzz.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/atmostevery.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/lastappliedmanager.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/lastappliedupdater.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/managedfieldsupdater.go`.
- `k8s.io/client-go v0.30.1`: `rest/exec.go`.
- `k8s.io/client-go v0.30.1`: `rest/warnings.go`.
- `k8s.io/client-go v0.30.1`: `transport/cert_rotation.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `net/port.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/dryrun.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/metadata_client.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/namespaced_client.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/object.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/watch.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cluster/cluster.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cluster/internal.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/log/zap/flags.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/ratelimiter/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/ratelimiter/ratelimiter.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/allocator.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/reflectcache.go`.

````text
/*
Copyright 2020 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-675564032d40

- `k8s.io/api v0.30.1`: `autoscaling/v2beta2/doc.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta2/register.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta2/types.go`.
- `k8s.io/api v0.30.1`: `coordination/v1/doc.go`.
- `k8s.io/api v0.30.1`: `coordination/v1/register.go`.
- `k8s.io/api v0.30.1`: `coordination/v1/types.go`.
- `k8s.io/api v0.30.1`: `coordination/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `coordination/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `coordination/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `node/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `node/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `node/v1alpha1/types.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1beta1/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/fieldmanager.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/gvkparser.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/fields.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/managedfields.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/pathelement.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/versionconverter.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/typeconverter.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/naming/from_stack.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/version/helpers.go`.
- `k8s.io/client-go v0.30.1`: `discovery/doc.go`.
- `k8s.io/client-go v0.30.1`: `dynamic/scheme.go`.
- `k8s.io/client-go v0.30.1`: `dynamic/simple.go`.
- `k8s.io/client-go v0.30.1`: `metadata/metadata.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/doc.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/register.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/types.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1beta1/register.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1beta1/types.go`.
- `k8s.io/client-go v0.30.1`: `plugin/pkg/client/auth/exec/exec.go`.
- `k8s.io/client-go v0.30.1`: `plugin/pkg/client/auth/exec/metrics.go`.
- `k8s.io/client-go v0.30.1`: `tools/leaderelection/metrics.go`.
- `k8s.io/client-go v0.30.1`: `tools/leaderelection/resourcelock/leaselock.go`.
- `k8s.io/client-go v0.30.1`: `transport/token_source.go`.
- `k8s.io/client-go v0.30.1`: `util/connrotation/connrotation.go`.
- `k8s.io/client-go v0.30.1`: `util/keyutil/key.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `net/ipfamily.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `net/net.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `pointer/pointer.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `alias.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/builder/controller.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/builder/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/builder/options.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cache/cache.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cache/informer_cache.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cache/internal/cache_reader.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cache/internal/informers.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/apiutil/apimachinery.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/client.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/client_rest_resources.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/interfaces.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/options.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/patch.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/typed_client.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/unstructured_client.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/controller/controller.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/controller/controllerutil/controllerutil.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/controller/controllerutil/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/controller/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/event/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/event/event.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/handler/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/handler/enqueue.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/handler/enqueue_mapped.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/handler/enqueue_owner.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/handler/eventhandler.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/internal/controller/controller.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/internal/controller/metrics/metrics.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/internal/log/log.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/internal/recorder/recorder.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/internal/source/event_handler.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/leaderelection/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/leaderelection/leader_election.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/log/deleg.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/log/log.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/log/null.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/log/warning_handler.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/manager/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/manager/internal.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/manager/manager.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/metrics/client_go_adapter.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/metrics/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/metrics/registry.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/metrics/server/server.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/metrics/workqueue.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/predicate/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/predicate/predicate.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/reconcile/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/reconcile/reconcile.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/recorder/recorder.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/scheme/scheme.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/source/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/source/source.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/defaulter.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/http.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/validator.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/internal/metrics/metrics.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/server.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/doc.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/element.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/fromvalue.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/path.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/pathelementmap.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/serialize-pe.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `fieldpath/set.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `merge/conflict.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `schema/doc.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `schema/elements.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `schema/schemaschema.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/compare.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/doc.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/helpers.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/merge.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/parser.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/reconcile_schema.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/tofieldset.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/typed.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/validate.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/doc.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/value.go`.
- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `value/valueunstructured.go`.

````text
/*
Copyright 2018 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-6c07a4c3fd9a

- `k8s.io/klog/v2 v2.120.1`: `internal/buffer/buffer.go`.
- `k8s.io/klog/v2 v2.120.1`: `internal/severity/severity.go`.

````text
// Copyright 2013 Google Inc. All Rights Reserved.
// Copyright 2022 The Kubernetes Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-6c29bfc346bf

- `github.com/gogo/protobuf v1.3.2`: `proto/discard.go`.

````text
// Go support for Protocol Buffers - Google's data interchange format
//
// Copyright 2017 The Go Authors.  All rights reserved.
// https://github.com/golang/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google Inc. nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-74b6ab5ddce1

- `github.com/gogo/protobuf v1.3.2`: `proto/properties.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/text.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/text_parser.go`.

````text
// Protocol Buffers for Go with Gadgets
//
// Copyright (c) 2013, The GoGo Authors. All rights reserved.
// http://github.com/gogo/protobuf
//
// Go support for Protocol Buffers - Google's data interchange format
//
// Copyright 2010 The Go Authors.  All rights reserved.
// https://github.com/golang/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google Inc. nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-76508903ff65

- `github.com/prometheus/common v0.44.0`: `model/alert.go`.
- `github.com/prometheus/common v0.44.0`: `model/fingerprinting.go`.
- `github.com/prometheus/common v0.44.0`: `model/labels.go`.
- `github.com/prometheus/common v0.44.0`: `model/labelset.go`.
- `github.com/prometheus/common v0.44.0`: `model/metric.go`.
- `github.com/prometheus/common v0.44.0`: `model/model.go`.
- `github.com/prometheus/common v0.44.0`: `model/time.go`.
- `github.com/prometheus/common v0.44.0`: `model/value.go`.
- `github.com/prometheus/common v0.44.0`: `model/value_float.go`.
- `github.com/prometheus/common v0.44.0`: `model/value_histogram.go`.
- `github.com/prometheus/common v0.44.0`: `model/value_type.go`.

````text
// Copyright 2013 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-76678e0ea6e7

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/internal/difflib.go`.

````text
// Copyright 2022 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// It provides tools to compare sequences of strings and generate textual diffs.
//
// Maintaining `GetUnifiedDiffString` here because original repository
// (https://github.com/pmezard/go-difflib) is no loger maintained.
````

### N-768e39e5404c

- `github.com/google/uuid v1.3.0`: `uuid.go`.

````text
// Copyright 2018 Google Inc.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-77991885310f

- `Go standard library go1.27.5`: `src/bytes/reader.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/aes_asm.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/ticket.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/pem_decrypt.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/root.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/sec1.go`.
- `Go standard library go1.27.5`: `src/go/ast/commentmap.go`.
- `Go standard library go1.27.5`: `src/go/doc/synopsis.go`.
- `Go standard library go1.27.5`: `src/math/floor_amd64.s`.
- `Go standard library go1.27.5`: `src/mime/quotedprintable/reader.go`.
- `Go standard library go1.27.5`: `src/net/lookup.go`.
- `Go standard library go1.27.5`: `src/os/signal/sig.s`.
- `Go standard library go1.27.5`: `src/os/signal/signal.go`.
- `Go standard library go1.27.5`: `src/os/signal/signal_unix.go`.
- `Go standard library go1.27.5`: `src/os/sys.go`.
- `Go standard library go1.27.5`: `src/path/filepath/symlink.go`.
- `Go standard library go1.27.5`: `src/reflect/asm_amd64.s`.
- `Go standard library go1.27.5`: `src/reflect/makefunc.go`.
- `Go standard library go1.27.5`: `src/regexp/syntax/doc.go`.
- `Go standard library go1.27.5`: `src/runtime/compiler.go`.
- `Go standard library go1.27.5`: `src/runtime/env_posix.go`.
- `Go standard library go1.27.5`: `src/runtime/lfstack.go`.
- `Go standard library go1.27.5`: `src/runtime/signal_unix.go`.
- `Go standard library go1.27.5`: `src/runtime/vdso_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/vdso_linux_amd64.go`.
- `Go standard library go1.27.5`: `src/strings/search.go`.
- `Go standard library go1.27.5`: `src/sync/runtime.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/internal/poly1305/poly1305.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/internal/poly1305/sum_asm.go`.
- `golang.org/x/sys v0.48.0`: `unix/race0.go`.

````text
// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-78765552cd3c

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/internal/almost_equal.go`.

````text
// Copyright (c) 2015 Björn Rabenstein
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// The code in this package is copy/paste to avoid a dependency. Hence this file
// carries the copyright of the original repo.
// https://github.com/beorn7/floats
````

### N-78f05f6d50ec

- `k8s.io/klog/v2 v2.120.1`: `exit.go`.

````text
// Go support for leveled logs, analogous to https://code.google.com/p/google-glog/
//
// Copyright 2013 Google Inc. All Rights Reserved.
// Copyright 2022 The Kubernetes Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-79ec1ceef5af

- `go.uber.org/zap v1.26.0`: `internal/pool/pool.go`.
- `go.uber.org/zap v1.26.0`: `internal/stacktrace/stack.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/lazy_with.go`.

````text
// Copyright (c) 2023 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-7a6138926ff8

- `k8s.io/apimachinery v0.30.1`: `pkg/api/equality/semantic.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/errors/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/errors/errors.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/errors.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/firsthit_restmapper.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/interfaces.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/meta.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/multirestmapper.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/restmapper.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/resource/amount.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/resource/math.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/resource/quantity.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/resource/suffix.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/validation/generic.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/validation/objectmeta.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/conversion.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/duration.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/register.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/time.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/conversion/converter.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/conversion/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/conversion/helper.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/conversion/queryparams/convert.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/conversion/queryparams/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/labels/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/labels/labels.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/labels/selector.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/codec.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/conversion.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/embedded.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/error.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/extension.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/helper.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/interfaces.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/scheme.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/codec_factory.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/json/json.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/json/meta.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/recognizer/recognizer.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/serializer/versioning/versioning.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/diff/diff.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/intstr/intstr.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/runtime/runtime.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/strategicpatch/patch.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/uuid/uuid.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/validation/field/errors.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/validation/validation.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/wait/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/wait/wait.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/yaml/decoder.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/version/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/version/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/watch/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/watch/filter.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/watch/mux.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/watch/streamwatcher.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/watch/watch.go`.
- `k8s.io/client-go v0.30.1`: `pkg/version/base.go`.
- `k8s.io/client-go v0.30.1`: `pkg/version/doc.go`.
- `k8s.io/client-go v0.30.1`: `pkg/version/version.go`.
- `k8s.io/client-go v0.30.1`: `rest/client.go`.
- `k8s.io/client-go v0.30.1`: `rest/request.go`.
- `k8s.io/client-go v0.30.1`: `rest/transport.go`.
- `k8s.io/client-go v0.30.1`: `rest/watch/decoder.go`.
- `k8s.io/client-go v0.30.1`: `rest/watch/encoder.go`.
- `k8s.io/client-go v0.30.1`: `tools/auth/clientauth.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/delta_fifo.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/doc.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/expiration_cache.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/expiration_cache_fakes.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/fifo.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/index.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/listers.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/reflector.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/store.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/thread_safe_store.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/latest/latest.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/register.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/types.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/v1/conversion.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/v1/register.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/v1/types.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/auth_loaders.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/client_config.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/config.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/doc.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/loader.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/merged_client_builder.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/overrides.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/validation.go`.
- `k8s.io/client-go v0.30.1`: `tools/record/doc.go`.
- `k8s.io/client-go v0.30.1`: `tools/record/event.go`.
- `k8s.io/client-go v0.30.1`: `tools/reference/ref.go`.
- `k8s.io/client-go v0.30.1`: `util/cert/cert.go`.
- `k8s.io/client-go v0.30.1`: `util/cert/io.go`.
- `k8s.io/client-go v0.30.1`: `util/cert/pem.go`.
- `k8s.io/client-go v0.30.1`: `util/flowcontrol/throttle.go`.
- `k8s.io/client-go v0.30.1`: `util/workqueue/doc.go`.
- `k8s.io/klog/v2 v2.120.1`: `internal/clock/clock.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `clock/clock.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `clock/testing/fake_clock.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/healthz/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/healthz/healthz.go`.

````text
/*
Copyright 2014 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-7d4edda54dfc

- `github.com/go-logr/logr v1.4.1`: `discard.go`.

````text
/*
Copyright 2020 The logr Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-7d8029f7a5e6

- `Go standard library go1.27.5`: `src/crypto/internal/fips140/edwards25519/doc.go`.

````text
// Copyright (c) 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-7e3c3764e54c

- `Go standard library go1.27.5`: `src/cmp/cmp.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/ctr.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/bigmod/nat_asm.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/mlkem/mlkem768.go`.
- `Go standard library go1.27.5`: `src/crypto/mlkem/mlkem.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/quic.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/oid.go`.
- `Go standard library go1.27.5`: `src/encoding/binary/native_endian_little.go`.
- `Go standard library go1.27.5`: `src/encoding/json/internal/internal.go`.
- `Go standard library go1.27.5`: `src/encoding/json/internal/jsonflags/flags.go`.
- `Go standard library go1.27.5`: `src/encoding/json/internal/jsonopts/options.go`.
- `Go standard library go1.27.5`: `src/encoding/json/internal/jsonwire/decode.go`.
- `Go standard library go1.27.5`: `src/encoding/json/internal/jsonwire/encode.go`.
- `Go standard library go1.27.5`: `src/encoding/json/internal/jsonwire/wire.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/doc.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/export.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/options.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/quote.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/options.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2_options.go`.
- `Go standard library go1.27.5`: `src/go/build/constraint/vers.go`.
- `Go standard library go1.27.5`: `src/hash/crc32/gen.go`.
- `Go standard library go1.27.5`: `src/internal/abi/compiletype.go`.
- `Go standard library go1.27.5`: `src/internal/abi/funcpc.go`.
- `Go standard library go1.27.5`: `src/internal/abi/iface.go`.
- `Go standard library go1.27.5`: `src/internal/abi/map.go`.
- `Go standard library go1.27.5`: `src/internal/abi/stack.go`.
- `Go standard library go1.27.5`: `src/internal/abi/stub.s`.
- `Go standard library go1.27.5`: `src/internal/abi/switch.go`.
- `Go standard library go1.27.5`: `src/internal/abi/symtab.go`.
- `Go standard library go1.27.5`: `src/internal/abi/type.go`.
- `Go standard library go1.27.5`: `src/internal/bisect/bisect.go`.
- `Go standard library go1.27.5`: `src/internal/bytealg/lastindexbyte_generic.go`.
- `Go standard library go1.27.5`: `src/internal/chacha8rand/chacha8.go`.
- `Go standard library go1.27.5`: `src/internal/chacha8rand/chacha8_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/chacha8rand/chacha8_generic.go`.
- `Go standard library go1.27.5`: `src/internal/filepathlite/path_nonwindows.go`.
- `Go standard library go1.27.5`: `src/internal/godebugs/table.go`.
- `Go standard library go1.27.5`: `src/internal/poll/fd_unixjs.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/fcntl_unix.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/pidfd_linux.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/siginfo_linux.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/siginfo_linux_other.go`.
- `Go standard library go1.27.5`: `src/internal/trace/tracev2/events.go`.
- `Go standard library go1.27.5`: `src/internal/trace/tracev2/spec.go`.
- `Go standard library go1.27.5`: `src/io/fs/format.go`.
- `Go standard library go1.27.5`: `src/io/fs/readlink.go`.
- `Go standard library go1.27.5`: `src/iter/iter.go`.
- `Go standard library go1.27.5`: `src/log/internal/internal.go`.
- `Go standard library go1.27.5`: `src/log/slog/internal/ignorepc.go`.
- `Go standard library go1.27.5`: `src/math/rand/v2/chacha8.go`.
- `Go standard library go1.27.5`: `src/math/rand/v2/pcg.go`.
- `Go standard library go1.27.5`: `src/mime/multipart/readmimeheader.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/writesched_roundrobin.go`.
- `Go standard library go1.27.5`: `src/net/http/mapping.go`.
- `Go standard library go1.27.5`: `src/net/http/pattern.go`.
- `Go standard library go1.27.5`: `src/net/http/routing_index.go`.
- `Go standard library go1.27.5`: `src/net/http/routing_tree.go`.
- `Go standard library go1.27.5`: `src/net/mptcpsock_linux.go`.
- `Go standard library go1.27.5`: `src/net/netcgo_off.go`.
- `Go standard library go1.27.5`: `src/net/netgo_off.go`.
- `Go standard library go1.27.5`: `src/net/rlimit_unix.go`.
- `Go standard library go1.27.5`: `src/net/tcpsock_unix.go`.
- `Go standard library go1.27.5`: `src/os/file_open_unix.go`.
- `Go standard library go1.27.5`: `src/os/pidfd_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/coro.go`.
- `Go standard library go1.27.5`: `src/runtime/fds_unix.go`.
- `Go standard library go1.27.5`: `src/runtime/minmax.go`.
- `Go standard library go1.27.5`: `src/runtime/os_unix.go`.
- `Go standard library go1.27.5`: `src/runtime/pinner.go`.
- `Go standard library go1.27.5`: `src/runtime/rand.go`.
- `Go standard library go1.27.5`: `src/runtime/security_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/security_unix.go`.
- `Go standard library go1.27.5`: `src/runtime/symtabinl.go`.
- `Go standard library go1.27.5`: `src/runtime/tagptr.go`.
- `Go standard library go1.27.5`: `src/runtime/test_amd64.go`.
- `Go standard library go1.27.5`: `src/runtime/test_amd64.s`.
- `Go standard library go1.27.5`: `src/runtime/trace.go`.
- `Go standard library go1.27.5`: `src/runtime/tracebuf.go`.
- `Go standard library go1.27.5`: `src/runtime/tracecpu.go`.
- `Go standard library go1.27.5`: `src/runtime/traceevent.go`.
- `Go standard library go1.27.5`: `src/runtime/tracemap.go`.
- `Go standard library go1.27.5`: `src/runtime/traceregion.go`.
- `Go standard library go1.27.5`: `src/runtime/traceruntime.go`.
- `Go standard library go1.27.5`: `src/runtime/tracestack.go`.
- `Go standard library go1.27.5`: `src/runtime/tracestatus.go`.
- `Go standard library go1.27.5`: `src/runtime/tracestring.go`.
- `Go standard library go1.27.5`: `src/runtime/tracetime.go`.
- `Go standard library go1.27.5`: `src/runtime/tracetype.go`.
- `Go standard library go1.27.5`: `src/slices/sort.go`.
- `Go standard library go1.27.5`: `src/sync/atomic/doc_64.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/endian_little.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/runtime_auxv.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/runtime_auxv_go121.go`.
- `golang.org/x/sys v0.48.0`: `unix/mremap.go`.

````text
// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-7f7539980607

- `github.com/google/go-cmp v0.6.0`: `cmp/compare.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/export.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/internal/diff/debug_disable.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/internal/diff/diff.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/internal/function/func.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/internal/value/sort.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/options.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/path.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/report.go`.

````text
// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-86840f3afff6

- `github.com/davecgh/go-spew v1.1.1`: `spew/common.go`.
- `github.com/davecgh/go-spew v1.1.1`: `spew/config.go`.
- `github.com/davecgh/go-spew v1.1.1`: `spew/doc.go`.
- `github.com/davecgh/go-spew v1.1.1`: `spew/dump.go`.
- `github.com/davecgh/go-spew v1.1.1`: `spew/format.go`.
- `github.com/davecgh/go-spew v1.1.1`: `spew/spew.go`.

````text
/*
 * Copyright (c) 2013-2016 Dave Collins <dave@davec.name>
 *
 * Permission to use, copy, modify, and distribute this software for any
 * purpose with or without fee is hereby granted, provided that the above
 * copyright notice and this permission notice appear in all copies.
 *
 * THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
 * WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
 * MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
 * ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
 * WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
 * ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
 * OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
 */
````

### N-8701cc9ddc26

- `k8s.io/klog/v2 v2.120.1`: `internal/dbg/dbg.go`.
- `k8s.io/klog/v2 v2.120.1`: `klog.go`.
- `k8s.io/klog/v2 v2.120.1`: `klog_file.go`.

````text
// Go support for leveled logs, analogous to https://code.google.com/p/google-glog/
//
// Copyright 2013 Google Inc. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-8add579d6381

- `Go standard library go1.27.5`: `src/crypto/ecdh/ecdh.go`.
- `Go standard library go1.27.5`: `src/crypto/ecdh/nist.go`.
- `Go standard library go1.27.5`: `src/crypto/ecdh/x25519.go`.
- `Go standard library go1.27.5`: `src/crypto/ecdsa/ecdsa_legacy.go`.
- `Go standard library go1.27.5`: `src/crypto/ecdsa/notboring.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/boring/bbig/big.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/nistec.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/p224.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/p224_sqrt.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/p256_ordinv.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/p384.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/p521.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/subtle/xor.go`.
- `Go standard library go1.27.5`: `src/crypto/rsa/notboring.go`.
- `Go standard library go1.27.5`: `src/crypto/subtle/xor.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/cache.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/arshal_any.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/intern.go`.
- `Go standard library go1.27.5`: `src/errors/join.go`.
- `Go standard library go1.27.5`: `src/go/doc/comment/doc.go`.
- `Go standard library go1.27.5`: `src/go/doc/comment/html.go`.
- `Go standard library go1.27.5`: `src/go/doc/comment/markdown.go`.
- `Go standard library go1.27.5`: `src/go/doc/comment/parse.go`.
- `Go standard library go1.27.5`: `src/go/doc/comment/print.go`.
- `Go standard library go1.27.5`: `src/go/doc/comment/std.go`.
- `Go standard library go1.27.5`: `src/go/doc/comment/text.go`.
- `Go standard library go1.27.5`: `src/internal/coverage/rtcov/rtcov.go`.
- `Go standard library go1.27.5`: `src/internal/goos/unix.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/sys/consts_norace.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/syscall/linux/asm_linux_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/runtime/syscall/linux/defs_linux_amd64.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/syscall/linux/syscall_linux.go`.
- `Go standard library go1.27.5`: `src/internal/saferio/io.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/constants.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/kernel_version_linux.go`.
- `Go standard library go1.27.5`: `src/log/slog/attr.go`.
- `Go standard library go1.27.5`: `src/log/slog/doc.go`.
- `Go standard library go1.27.5`: `src/log/slog/handler.go`.
- `Go standard library go1.27.5`: `src/log/slog/internal/buffer/buffer.go`.
- `Go standard library go1.27.5`: `src/log/slog/json_handler.go`.
- `Go standard library go1.27.5`: `src/log/slog/level.go`.
- `Go standard library go1.27.5`: `src/log/slog/logger.go`.
- `Go standard library go1.27.5`: `src/log/slog/record.go`.
- `Go standard library go1.27.5`: `src/log/slog/text_handler.go`.
- `Go standard library go1.27.5`: `src/log/slog/value.go`.
- `Go standard library go1.27.5`: `src/net/dnsconfig.go`.
- `Go standard library go1.27.5`: `src/net/http/responsecontroller.go`.
- `Go standard library go1.27.5`: `src/runtime/arena.go`.
- `Go standard library go1.27.5`: `src/runtime/covercounter.go`.
- `Go standard library go1.27.5`: `src/runtime/covermeta.go`.
- `Go standard library go1.27.5`: `src/runtime/create_file_unix.go`.
- `Go standard library go1.27.5`: `src/runtime/mem.go`.
- `Go standard library go1.27.5`: `src/runtime/mgclimit.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/pe.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/proto_other.go`.
- `Go standard library go1.27.5`: `src/runtime/retry.go`.
- `Go standard library go1.27.5`: `src/runtime/stkframe.go`.
- `Go standard library go1.27.5`: `src/runtime/unsafe.go`.
- `Go standard library go1.27.5`: `src/slices/zsortanyfunc.go`.
- `Go standard library go1.27.5`: `src/slices/zsortordered.go`.
- `Go standard library go1.27.5`: `src/sort/zsortfunc.go`.
- `Go standard library go1.27.5`: `src/sort/zsortinterface.go`.
- `Go standard library go1.27.5`: `src/sync/atomic/type.go`.
- `Go standard library go1.27.5`: `src/sync/oncefunc.go`.
- `Go standard library go1.27.5`: `src/syscall/rlimit.go`.
- `Go standard library go1.27.5`: `src/syscall/rlimit_stub.go`.
- `Go standard library go1.27.5`: `src/time/format_rfc3339.go`.
- `Go standard library go1.27.5`: `src/time/zoneinfo_goroot.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/parse.go`.
- `golang.org/x/sys v0.48.0`: `unix/syscall_linux_alarm.go`.
- `golang.org/x/time v0.3.0`: `rate/sometimes.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/value_equal.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/arshal_any.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/intern.go`.

````text
// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-8ed1024c800c

- `k8s.io/api v0.30.1`: `certificates/v1alpha1/types.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1/doc.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1/register.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1/types.go`.
- `k8s.io/api v0.30.1`: `networking/v1alpha1/well_known_labels.go`.
- `k8s.io/api v0.30.1`: `resource/v1alpha2/namedresources.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/internalversion/defaults.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/splice.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/internal/versioncheck.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/wait/backoff.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/wait/delay.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/wait/error.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/wait/loop.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/wait/poll.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/wait/timer.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/doc.go`.
- `k8s.io/client-go v0.30.1`: `openapi/typeconverter.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/object-names.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/reflector_data_consistency_detector.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/synctrack/lazy.go`.
- `k8s.io/klog/v2 v2.120.1`: `format.go`.
- `k8s.io/klog/v2 v2.120.1`: `internal/serialize/keyvalues_slog.go`.
- `k8s.io/klog/v2 v2.120.1`: `internal/sloghandler/sloghandler_slog.go`.
- `k8s.io/klog/v2 v2.120.1`: `klogr_slog.go`.
- `k8s.io/klog/v2 v2.120.1`: `safeptr.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/serialization.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `ptr/ptr.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cache/delegating_by_gvk_cache.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/apiutil/errors.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/apiutil/restmapper.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/config/controller.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/metrics/server/doc.go`.

````text
/*
Copyright 2023 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-8f9030ca2521

- `google.golang.org/protobuf v1.33.0`: `types/gofeaturespb/go_features.pb.go`.

````text
// Protocol Buffers - Google's data interchange format
// Copyright 2023 Google Inc.  All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd
````

### N-9665f4452df3

- `github.com/davecgh/go-spew v1.1.1`: `spew/bypass.go`.

````text
// Copyright (c) 2015-2016 Dave Collins <dave@davec.name>
//
// Permission to use, copy, modify, and distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
// WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
// MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
// ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
// WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
// ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
// OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
````

### N-99ee53b9649e

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/desc.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/promhttp/http.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/timer.go`.

````text
// Copyright 2016 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-9ad90c9aae29

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/get_pid.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/histogram.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/process_collector.go`.
- `github.com/prometheus/common v0.44.0`: `expfmt/decode.go`.
- `github.com/prometheus/common v0.44.0`: `expfmt/encode.go`.
- `github.com/prometheus/common v0.44.0`: `expfmt/expfmt.go`.
- `github.com/prometheus/common v0.44.0`: `model/fnv.go`.
- `github.com/prometheus/common v0.44.0`: `model/silence.go`.

````text
// Copyright 2015 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-9d979d2a6229

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/process_collector_other.go`.
- `github.com/prometheus/procfs v0.12.0`: `arp.go`.
- `github.com/prometheus/procfs v0.12.0`: `cpuinfo.go`.
- `github.com/prometheus/procfs v0.12.0`: `crypto.go`.
- `github.com/prometheus/procfs v0.12.0`: `fscache.go`.
- `github.com/prometheus/procfs v0.12.0`: `internal/fs/fs.go`.
- `github.com/prometheus/procfs v0.12.0`: `internal/util/readfile.go`.
- `github.com/prometheus/procfs v0.12.0`: `internal/util/valueparser.go`.
- `github.com/prometheus/procfs v0.12.0`: `loadavg.go`.
- `github.com/prometheus/procfs v0.12.0`: `meminfo.go`.
- `github.com/prometheus/procfs v0.12.0`: `mountinfo.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_sockstat.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_softnet.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_environ.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_fdinfo.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_maps.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_psi.go`.
- `github.com/prometheus/procfs v0.12.0`: `schedstat.go`.
- `github.com/prometheus/procfs v0.12.0`: `swaps.go`.
- `github.com/prometheus/procfs v0.12.0`: `vm.go`.
- `github.com/prometheus/procfs v0.12.0`: `zoneinfo.go`.

````text
// Copyright 2019 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-9f113c9b4b38

- `Go standard library go1.27.5`: `src/bufio/bufio.go`.
- `Go standard library go1.27.5`: `src/bytes/buffer.go`.
- `Go standard library go1.27.5`: `src/bytes/bytes.go`.
- `Go standard library go1.27.5`: `src/compress/flate/deflate.go`.
- `Go standard library go1.27.5`: `src/compress/flate/huffman_bit_writer.go`.
- `Go standard library go1.27.5`: `src/compress/flate/huffman_code.go`.
- `Go standard library go1.27.5`: `src/compress/flate/inflate.go`.
- `Go standard library go1.27.5`: `src/compress/flate/token.go`.
- `Go standard library go1.27.5`: `src/compress/gzip/gunzip.go`.
- `Go standard library go1.27.5`: `src/compress/zlib/reader.go`.
- `Go standard library go1.27.5`: `src/compress/zlib/writer.go`.
- `Go standard library go1.27.5`: `src/container/heap/heap.go`.
- `Go standard library go1.27.5`: `src/container/list/list.go`.
- `Go standard library go1.27.5`: `src/crypto/aes/aes.go`.
- `Go standard library go1.27.5`: `src/crypto/cipher/cbc.go`.
- `Go standard library go1.27.5`: `src/crypto/cipher/ctr.go`.
- `Go standard library go1.27.5`: `src/crypto/hmac/hmac.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/aes.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/aes_generic.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/const.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/hmac/hmac.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/rsa/pkcs1v15.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha256/sha256.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha256/sha256block.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha512/sha512.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha512/sha512block.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/subtle/constant_time.go`.
- `Go standard library go1.27.5`: `src/crypto/md5/md5.go`.
- `Go standard library go1.27.5`: `src/crypto/rc4/rc4.go`.
- `Go standard library go1.27.5`: `src/crypto/rsa/pkcs1v15.go`.
- `Go standard library go1.27.5`: `src/crypto/rsa/rsa.go`.
- `Go standard library go1.27.5`: `src/crypto/sha1/sha1.go`.
- `Go standard library go1.27.5`: `src/crypto/sha1/sha1block.go`.
- `Go standard library go1.27.5`: `src/crypto/sha256/sha256.go`.
- `Go standard library go1.27.5`: `src/crypto/sha512/sha512.go`.
- `Go standard library go1.27.5`: `src/crypto/subtle/constant_time.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/alert.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/common.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/handshake_client.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/handshake_messages.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/handshake_server.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/prf.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/tls.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/x509.go`.
- `Go standard library go1.27.5`: `src/encoding/asn1/asn1.go`.
- `Go standard library go1.27.5`: `src/encoding/asn1/common.go`.
- `Go standard library go1.27.5`: `src/encoding/asn1/marshal.go`.
- `Go standard library go1.27.5`: `src/encoding/base64/base64.go`.
- `Go standard library go1.27.5`: `src/encoding/binary/binary.go`.
- `Go standard library go1.27.5`: `src/encoding/hex/hex.go`.
- `Go standard library go1.27.5`: `src/encoding/pem/pem.go`.
- `Go standard library go1.27.5`: `src/encoding/xml/read.go`.
- `Go standard library go1.27.5`: `src/encoding/xml/xml.go`.
- `Go standard library go1.27.5`: `src/expvar/expvar.go`.
- `Go standard library go1.27.5`: `src/flag/flag.go`.
- `Go standard library go1.27.5`: `src/fmt/doc.go`.
- `Go standard library go1.27.5`: `src/fmt/format.go`.
- `Go standard library go1.27.5`: `src/fmt/print.go`.
- `Go standard library go1.27.5`: `src/go/ast/ast.go`.
- `Go standard library go1.27.5`: `src/go/ast/filter.go`.
- `Go standard library go1.27.5`: `src/go/ast/scope.go`.
- `Go standard library go1.27.5`: `src/go/ast/walk.go`.
- `Go standard library go1.27.5`: `src/go/doc/comment.go`.
- `Go standard library go1.27.5`: `src/go/doc/doc.go`.
- `Go standard library go1.27.5`: `src/go/doc/filter.go`.
- `Go standard library go1.27.5`: `src/go/doc/reader.go`.
- `Go standard library go1.27.5`: `src/go/parser/interface.go`.
- `Go standard library go1.27.5`: `src/go/parser/parser.go`.
- `Go standard library go1.27.5`: `src/go/scanner/errors.go`.
- `Go standard library go1.27.5`: `src/go/scanner/scanner.go`.
- `Go standard library go1.27.5`: `src/go/token/token.go`.
- `Go standard library go1.27.5`: `src/hash/adler32/adler32.go`.
- `Go standard library go1.27.5`: `src/hash/crc32/crc32.go`.
- `Go standard library go1.27.5`: `src/hash/hash.go`.
- `Go standard library go1.27.5`: `src/internal/poll/fd_posix.go`.
- `Go standard library go1.27.5`: `src/internal/poll/sockopt.go`.
- `Go standard library go1.27.5`: `src/internal/reflectlite/type.go`.
- `Go standard library go1.27.5`: `src/internal/reflectlite/value.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/atomic_amd64.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/atob.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/atof.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/atoi.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/decimal.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/ftoa.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/itoa.go`.
- `Go standard library go1.27.5`: `src/io/io.go`.
- `Go standard library go1.27.5`: `src/io/ioutil/ioutil.go`.
- `Go standard library go1.27.5`: `src/io/pipe.go`.
- `Go standard library go1.27.5`: `src/log/log.go`.
- `Go standard library go1.27.5`: `src/math/abs.go`.
- `Go standard library go1.27.5`: `src/math/asin.go`.
- `Go standard library go1.27.5`: `src/math/atan.go`.
- `Go standard library go1.27.5`: `src/math/atan2.go`.
- `Go standard library go1.27.5`: `src/math/big/arith.go`.
- `Go standard library go1.27.5`: `src/math/big/doc.go`.
- `Go standard library go1.27.5`: `src/math/big/int.go`.
- `Go standard library go1.27.5`: `src/math/big/nat.go`.
- `Go standard library go1.27.5`: `src/math/big/natdiv.go`.
- `Go standard library go1.27.5`: `src/math/big/natmul.go`.
- `Go standard library go1.27.5`: `src/math/bits.go`.
- `Go standard library go1.27.5`: `src/math/cbrt.go`.
- `Go standard library go1.27.5`: `src/math/const.go`.
- `Go standard library go1.27.5`: `src/math/exp.go`.
- `Go standard library go1.27.5`: `src/math/floor.go`.
- `Go standard library go1.27.5`: `src/math/frexp.go`.
- `Go standard library go1.27.5`: `src/math/ldexp.go`.
- `Go standard library go1.27.5`: `src/math/log.go`.
- `Go standard library go1.27.5`: `src/math/log10.go`.
- `Go standard library go1.27.5`: `src/math/modf.go`.
- `Go standard library go1.27.5`: `src/math/pow.go`.
- `Go standard library go1.27.5`: `src/math/pow10.go`.
- `Go standard library go1.27.5`: `src/math/rand/exp.go`.
- `Go standard library go1.27.5`: `src/math/rand/normal.go`.
- `Go standard library go1.27.5`: `src/math/rand/rand.go`.
- `Go standard library go1.27.5`: `src/math/rand/rng.go`.
- `Go standard library go1.27.5`: `src/math/rand/v2/exp.go`.
- `Go standard library go1.27.5`: `src/math/rand/v2/normal.go`.
- `Go standard library go1.27.5`: `src/math/rand/v2/rand.go`.
- `Go standard library go1.27.5`: `src/math/rand/v2/zipf.go`.
- `Go standard library go1.27.5`: `src/math/rand/zipf.go`.
- `Go standard library go1.27.5`: `src/math/sinh.go`.
- `Go standard library go1.27.5`: `src/math/sqrt.go`.
- `Go standard library go1.27.5`: `src/math/tanh.go`.
- `Go standard library go1.27.5`: `src/math/unsafe.go`.
- `Go standard library go1.27.5`: `src/net/dnsclient.go`.
- `Go standard library go1.27.5`: `src/net/dnsclient_unix.go`.
- `Go standard library go1.27.5`: `src/net/dnsconfig_unix.go`.
- `Go standard library go1.27.5`: `src/net/fd_unix.go`.
- `Go standard library go1.27.5`: `src/net/hosts.go`.
- `Go standard library go1.27.5`: `src/net/http/client.go`.
- `Go standard library go1.27.5`: `src/net/http/cookie.go`.
- `Go standard library go1.27.5`: `src/net/http/fs.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/chunked.go`.
- `Go standard library go1.27.5`: `src/net/http/request.go`.
- `Go standard library go1.27.5`: `src/net/http/response.go`.
- `Go standard library go1.27.5`: `src/net/http/servemux121.go`.
- `Go standard library go1.27.5`: `src/net/http/server.go`.
- `Go standard library go1.27.5`: `src/net/http/status.go`.
- `Go standard library go1.27.5`: `src/net/http/transfer.go`.
- `Go standard library go1.27.5`: `src/net/ip.go`.
- `Go standard library go1.27.5`: `src/net/ipsock.go`.
- `Go standard library go1.27.5`: `src/net/ipsock_posix.go`.
- `Go standard library go1.27.5`: `src/net/net.go`.
- `Go standard library go1.27.5`: `src/net/parse.go`.
- `Go standard library go1.27.5`: `src/net/port_unix.go`.
- `Go standard library go1.27.5`: `src/net/sock_linux.go`.
- `Go standard library go1.27.5`: `src/net/sock_posix.go`.
- `Go standard library go1.27.5`: `src/net/sockopt_posix.go`.
- `Go standard library go1.27.5`: `src/net/tcpsock.go`.
- `Go standard library go1.27.5`: `src/net/tcpsock_posix.go`.
- `Go standard library go1.27.5`: `src/net/tcpsockopt_posix.go`.
- `Go standard library go1.27.5`: `src/net/tcpsockopt_unix.go`.
- `Go standard library go1.27.5`: `src/net/udpsock.go`.
- `Go standard library go1.27.5`: `src/net/udpsock_posix.go`.
- `Go standard library go1.27.5`: `src/net/unixsock.go`.
- `Go standard library go1.27.5`: `src/net/unixsock_posix.go`.
- `Go standard library go1.27.5`: `src/net/url/url.go`.
- `Go standard library go1.27.5`: `src/os/dir_unix.go`.
- `Go standard library go1.27.5`: `src/os/error.go`.
- `Go standard library go1.27.5`: `src/os/exec.go`.
- `Go standard library go1.27.5`: `src/os/exec/exec.go`.
- `Go standard library go1.27.5`: `src/os/exec_posix.go`.
- `Go standard library go1.27.5`: `src/os/exec_unix.go`.
- `Go standard library go1.27.5`: `src/os/file.go`.
- `Go standard library go1.27.5`: `src/os/file_posix.go`.
- `Go standard library go1.27.5`: `src/os/file_unix.go`.
- `Go standard library go1.27.5`: `src/os/getwd.go`.
- `Go standard library go1.27.5`: `src/os/path.go`.
- `Go standard library go1.27.5`: `src/os/proc.go`.
- `Go standard library go1.27.5`: `src/os/stat_linux.go`.
- `Go standard library go1.27.5`: `src/os/sys_linux.go`.
- `Go standard library go1.27.5`: `src/os/types.go`.
- `Go standard library go1.27.5`: `src/os/types_unix.go`.
- `Go standard library go1.27.5`: `src/path/filepath/path.go`.
- `Go standard library go1.27.5`: `src/path/path.go`.
- `Go standard library go1.27.5`: `src/reflect/deepequal.go`.
- `Go standard library go1.27.5`: `src/reflect/type.go`.
- `Go standard library go1.27.5`: `src/reflect/value.go`.
- `Go standard library go1.27.5`: `src/regexp/regexp.go`.
- `Go standard library go1.27.5`: `src/runtime/asm_amd64.s`.
- `Go standard library go1.27.5`: `src/runtime/atomic_pointer.go`.
- `Go standard library go1.27.5`: `src/runtime/cgocall.go`.
- `Go standard library go1.27.5`: `src/runtime/debug.go`.
- `Go standard library go1.27.5`: `src/runtime/extern.go`.
- `Go standard library go1.27.5`: `src/runtime/mbitmap.go`.
- `Go standard library go1.27.5`: `src/runtime/mcache.go`.
- `Go standard library go1.27.5`: `src/runtime/mcentral.go`.
- `Go standard library go1.27.5`: `src/runtime/mfinal.go`.
- `Go standard library go1.27.5`: `src/runtime/mfixalloc.go`.
- `Go standard library go1.27.5`: `src/runtime/mgc.go`.
- `Go standard library go1.27.5`: `src/runtime/mgcmark.go`.
- `Go standard library go1.27.5`: `src/runtime/mgcsweep.go`.
- `Go standard library go1.27.5`: `src/runtime/mgcwork.go`.
- `Go standard library go1.27.5`: `src/runtime/mheap.go`.
- `Go standard library go1.27.5`: `src/runtime/mprof.go`.
- `Go standard library go1.27.5`: `src/runtime/msize.go`.
- `Go standard library go1.27.5`: `src/runtime/mstats.go`.
- `Go standard library go1.27.5`: `src/runtime/os_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/os_linux_generic.go`.
- `Go standard library go1.27.5`: `src/runtime/print.go`.
- `Go standard library go1.27.5`: `src/runtime/rt0_linux_amd64.s`.
- `Go standard library go1.27.5`: `src/runtime/runtime.go`.
- `Go standard library go1.27.5`: `src/runtime/runtime1.go`.
- `Go standard library go1.27.5`: `src/runtime/runtime2.go`.
- `Go standard library go1.27.5`: `src/runtime/select.go`.
- `Go standard library go1.27.5`: `src/runtime/sema.go`.
- `Go standard library go1.27.5`: `src/runtime/sigqueue.go`.
- `Go standard library go1.27.5`: `src/runtime/sigtab_linux_generic.go`.
- `Go standard library go1.27.5`: `src/runtime/slice.go`.
- `Go standard library go1.27.5`: `src/runtime/sys_linux_amd64.s`.
- `Go standard library go1.27.5`: `src/runtime/time.go`.
- `Go standard library go1.27.5`: `src/runtime/traceback.go`.
- `Go standard library go1.27.5`: `src/runtime/type.go`.
- `Go standard library go1.27.5`: `src/runtime/write_err.go`.
- `Go standard library go1.27.5`: `src/sort/sort.go`.
- `Go standard library go1.27.5`: `src/strconv/bytealg.go`.
- `Go standard library go1.27.5`: `src/strconv/quote.go`.
- `Go standard library go1.27.5`: `src/strings/reader.go`.
- `Go standard library go1.27.5`: `src/strings/strings.go`.
- `Go standard library go1.27.5`: `src/sync/mutex.go`.
- `Go standard library go1.27.5`: `src/sync/once.go`.
- `Go standard library go1.27.5`: `src/sync/rwmutex.go`.
- `Go standard library go1.27.5`: `src/syscall/asm_linux_amd64.s`.
- `Go standard library go1.27.5`: `src/syscall/dirent.go`.
- `Go standard library go1.27.5`: `src/syscall/exec_unix.go`.
- `Go standard library go1.27.5`: `src/syscall/syscall.go`.
- `Go standard library go1.27.5`: `src/syscall/syscall_linux.go`.
- `Go standard library go1.27.5`: `src/syscall/syscall_linux_amd64.go`.
- `Go standard library go1.27.5`: `src/syscall/syscall_unix.go`.
- `Go standard library go1.27.5`: `src/text/tabwriter/tabwriter.go`.
- `Go standard library go1.27.5`: `src/time/sleep.go`.
- `Go standard library go1.27.5`: `src/time/tick.go`.
- `Go standard library go1.27.5`: `src/time/time.go`.
- `Go standard library go1.27.5`: `src/time/zoneinfo_read.go`.
- `Go standard library go1.27.5`: `src/time/zoneinfo_unix.go`.
- `Go standard library go1.27.5`: `src/unicode/casetables.go`.
- `Go standard library go1.27.5`: `src/unicode/digit.go`.
- `Go standard library go1.27.5`: `src/unicode/letter.go`.
- `Go standard library go1.27.5`: `src/unicode/utf8/utf8.go`.
- `Go standard library go1.27.5`: `src/unsafe/unsafe.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/dns/dnsmessage/message.go`.
- `github.com/spf13/pflag v1.0.5`: `flag.go`.
- `github.com/spf13/pflag v1.0.5`: `golangflag.go`.
- `golang.org/x/sys v0.48.0`: `unix/asm_linux_amd64.s`.
- `golang.org/x/sys v0.48.0`: `unix/dirent.go`.
- `golang.org/x/sys v0.48.0`: `unix/syscall.go`.
- `golang.org/x/sys v0.48.0`: `unix/syscall_linux.go`.
- `golang.org/x/sys v0.48.0`: `unix/syscall_linux_amd64.go`.
- `golang.org/x/sys v0.48.0`: `unix/syscall_unix.go`.
- `k8s.io/apimachinery v0.30.1`: `third_party/forked/golang/reflect/deep_equal.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `internal/third_party/forked/golang/net/ip.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `internal/third_party/forked/golang/net/parse.go`.

````text
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-a0ef6ae8e85c

- `Go standard library go1.27.5`: `src/math/mod.go`.

````text
// Copyright 2009-2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-a8700f54fd3c

- `go.uber.org/zap v1.26.0`: `zapcore/increase_level.go`.

````text
// Copyright (c) 2020 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-ab200523cf25

- `github.com/go-logr/logr v1.4.1`: `context.go`.
- `github.com/go-logr/logr v1.4.1`: `sloghandler.go`.
- `github.com/go-logr/logr v1.4.1`: `slogr.go`.
- `github.com/go-logr/logr v1.4.1`: `slogr/slogr.go`.
- `github.com/go-logr/logr v1.4.1`: `slogsink.go`.
- `github.com/go-logr/zapr v1.3.0`: `slogzapr.go`.
- `github.com/go-logr/zapr v1.3.0`: `zapr_slog.go`.

````text
/*
Copyright 2023 The logr Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-ab9213308935

- `github.com/google/gnostic-models v0.6.8`: `openapiv2/OpenAPIv2.go`.
- `github.com/google/gnostic-models v0.6.8`: `openapiv2/OpenAPIv2.pb.go`.
- `github.com/google/gnostic-models v0.6.8`: `openapiv2/document.go`.
- `github.com/google/gnostic-models v0.6.8`: `openapiv3/OpenAPIv3.go`.
- `github.com/google/gnostic-models v0.6.8`: `openapiv3/OpenAPIv3.pb.go`.
- `github.com/google/gnostic-models v0.6.8`: `openapiv3/document.go`.

````text
// Copyright 2020 Google LLC. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-aff0036be617

- `github.com/gogo/protobuf v1.3.2`: `proto/duration_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/timestamp_gogo.go`.

````text
// Protocol Buffers for Go with Gadgets
//
// Copyright (c) 2016, The GoGo Authors. All rights reserved.
// http://github.com/gogo/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-b021f840b60b

- `Go standard library go1.27.5`: `src/crypto/internal/fips140/alias/alias.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/subtle/xor_amd64.s`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/subtle/xor_asm.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/randutil/randutil.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/handshake_client_tls13.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/handshake_server_tls13.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/key_schedule.go`.
- `Go standard library go1.27.5`: `src/errors/wrap.go`.
- `Go standard library go1.27.5`: `src/fmt/errors.go`.
- `Go standard library go1.27.5`: `src/internal/bytealg/bytealg.go`.
- `Go standard library go1.27.5`: `src/internal/bytealg/compare_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/bytealg/compare_native.go`.
- `Go standard library go1.27.5`: `src/internal/bytealg/count_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/bytealg/count_native.go`.
- `Go standard library go1.27.5`: `src/internal/bytealg/equal_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/bytealg/equal_native.go`.
- `Go standard library go1.27.5`: `src/internal/bytealg/index_amd64.go`.
- `Go standard library go1.27.5`: `src/internal/bytealg/index_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/bytealg/index_native.go`.
- `Go standard library go1.27.5`: `src/internal/bytealg/indexbyte_amd64.s`.
- `Go standard library go1.27.5`: `src/internal/bytealg/indexbyte_native.go`.
- `Go standard library go1.27.5`: `src/internal/fmtsort/sort.go`.
- `Go standard library go1.27.5`: `src/internal/lazyregexp/lazyre.go`.
- `Go standard library go1.27.5`: `src/internal/poll/fd_fsync_posix.go`.
- `Go standard library go1.27.5`: `src/internal/poll/fd_writev_unix.go`.
- `Go standard library go1.27.5`: `src/internal/poll/splice_linux.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/math/math.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/at.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/at_fstatat.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/at_sysnum_linux.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/at_sysnum_newfstatat_linux.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/nonblocking_unix.go`.
- `Go standard library go1.27.5`: `src/math/trig_reduce.go`.
- `Go standard library go1.27.5`: `src/net/error_unix.go`.
- `Go standard library go1.27.5`: `src/net/http/roundtrip.go`.
- `Go standard library go1.27.5`: `src/net/sockaddr_posix.go`.
- `Go standard library go1.27.5`: `src/net/splice_linux.go`.
- `Go standard library go1.27.5`: `src/os/rawconn.go`.
- `Go standard library go1.27.5`: `src/os/removeall_at.go`.
- `Go standard library go1.27.5`: `src/runtime/cpuflags.go`.
- `Go standard library go1.27.5`: `src/runtime/debug/mod.go`.
- `Go standard library go1.27.5`: `src/runtime/debugcall.go`.
- `Go standard library go1.27.5`: `src/runtime/map_fast32.go`.
- `Go standard library go1.27.5`: `src/runtime/map_fast64.go`.
- `Go standard library go1.27.5`: `src/runtime/map_faststr.go`.
- `Go standard library go1.27.5`: `src/runtime/mgcstack.go`.
- `Go standard library go1.27.5`: `src/runtime/os_nonopenbsd.go`.
- `Go standard library go1.27.5`: `src/runtime/stubs3.go`.
- `Go standard library go1.27.5`: `src/runtime/stubs_amd64.go`.
- `Go standard library go1.27.5`: `src/runtime/trace/annotation.go`.
- `Go standard library go1.27.5`: `src/runtime/vdso_elf64.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/chacha20/chacha_noasm.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/chacha20poly1305/xchacha20poly1305.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/internal/alias/alias.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/internal/poly1305/sum_generic.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/http/httpguts/guts.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/cpu.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/cpu_gc_x86.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/cpu_gc_x86.s`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/cpu_x86.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/deprecated.go`.
- `golang.org/x/net v0.60.0`: `http/httpguts/guts.go`.
- `golang.org/x/sys v0.48.0`: `unix/affinity_linux.go`.
- `golang.org/x/sys v0.48.0`: `unix/aliases.go`.
- `golang.org/x/sys v0.48.0`: `unix/ioctl_unsigned.go`.
- `golang.org/x/sys v0.48.0`: `unix/syscall_linux_gc.go`.
- `google.golang.org/protobuf v1.33.0`: `encoding/prototext/decode.go`.
- `google.golang.org/protobuf v1.33.0`: `encoding/prototext/encode.go`.
- `google.golang.org/protobuf v1.33.0`: `encoding/protowire/wire.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/descfmt/stringer.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/detrand/rand.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/defval/default.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/tag/tag.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/text/decode.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/text/decode_number.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/text/decode_string.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/text/decode_token.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/text/doc.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/encoding/text/encode.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/errors/errors.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filedesc/desc_list_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/flags/flags.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/flags/proto_legacy_disable.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/api_export.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/codec_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/convert.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/convert_list.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/convert_map.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/legacy_enum.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/legacy_extension.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/legacy_file.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/legacy_message.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/merge_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/message.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/message_reflect_field.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/message_reflect_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/pointer_unsafe.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/pragma/pragma.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/set/ints.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/strs/strings_unsafe_go121.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/decode.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/decode_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/encode_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/proto.go`.
- `google.golang.org/protobuf v1.33.0`: `proto/size_gen.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protodesc/desc.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/proto.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/type.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/value.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/value_union.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/value_unsafe_go121.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoregistry/registry.go`.
- `google.golang.org/protobuf v1.33.0`: `runtime/protoiface/legacy.go`.
- `google.golang.org/protobuf v1.33.0`: `runtime/protoimpl/impl.go`.

````text
// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-b16df2d26da5

- `github.com/prometheus/client_model v0.4.0`: `go/metrics.pb.go`.

````text
// Copyright 2013 Prometheus Team
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-b205862142f1

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/collector.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/counter.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/doc.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/expvar_collector.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/gauge.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/metric.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/registry.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/summary.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/untyped.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/value.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/vec.go`.
- `github.com/prometheus/common v0.44.0`: `expfmt/text_create.go`.
- `github.com/prometheus/common v0.44.0`: `expfmt/text_parse.go`.
- `github.com/prometheus/common v0.44.0`: `model/signature.go`.

````text
// Copyright 2014 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-b2ab7bc494eb

- `k8s.io/api v0.30.1`: `admission/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `admission/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `admission/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `admission/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `admission/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `admission/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `admission/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2/generated.pb.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `apiserverinternal/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `apiserverinternal/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `apiserverinternal/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `apps/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `apps/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `apps/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta2/generated.pb.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta2/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta2/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta2/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `authentication/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `authentication/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `authentication/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `authentication/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `authentication/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `authentication/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `authentication/v1alpha1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `authentication/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `authentication/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `authentication/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `authentication/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `authorization/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `authorization/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `authorization/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `authorization/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `authorization/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `authorization/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `authorization/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2/generated.pb.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta2/generated.pb.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta2/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta2/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2beta2/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `batch/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `batch/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `batch/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `batch/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `batch/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `batch/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `batch/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `certificates/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `certificates/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `certificates/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `certificates/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `certificates/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `certificates/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `certificates/v1alpha1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `certificates/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `certificates/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `certificates/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `certificates/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `coordination/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `coordination/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `coordination/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `coordination/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `coordination/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `coordination/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `coordination/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `core/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `core/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `core/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `discovery/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `discovery/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `discovery/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `discovery/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `discovery/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `discovery/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `discovery/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `events/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `events/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `events/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `events/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `events/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `events/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `events/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `extensions/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `extensions/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `extensions/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `extensions/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta2/generated.pb.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta2/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta2/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta2/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta3/generated.pb.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta3/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta3/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `flowcontrol/v1beta3/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `networking/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `networking/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `networking/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `networking/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `networking/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `networking/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `networking/v1alpha1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `networking/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `networking/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `networking/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `networking/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `node/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `node/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `node/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `node/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `node/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `node/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `node/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `node/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `node/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `node/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `policy/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `policy/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `policy/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `policy/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `policy/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `policy/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `policy/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `rbac/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `rbac/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `rbac/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `rbac/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `rbac/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `rbac/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `rbac/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `rbac/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `rbac/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `rbac/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `resource/v1alpha2/generated.pb.go`.
- `k8s.io/api v0.30.1`: `resource/v1alpha2/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `resource/v1alpha2/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `storage/v1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `storage/v1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `storage/v1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `storage/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `storage/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `storage/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `storage/v1alpha1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `storage/v1beta1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `storage/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `storage/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `storage/v1beta1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/api v0.30.1`: `storagemigration/v1alpha1/generated.pb.go`.
- `k8s.io/api v0.30.1`: `storagemigration/v1alpha1/types_swagger_doc_generated.go`.
- `k8s.io/api v0.30.1`: `storagemigration/v1alpha1/zz_generated.deepcopy.go`.
- `k8s.io/api v0.30.1`: `storagemigration/v1alpha1/zz_generated.prerelease-lifecycle.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/generated.pb.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/zz_generated.conversion.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/zz_generated.deepcopy.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/v1/zz_generated.defaults.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/zz_generated.deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/resource/generated.pb.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/resource/zz_generated.deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/internalversion/zz_generated.conversion.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/internalversion/zz_generated.deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/generated.pb.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/types_swagger_doc_generated.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/unstructured/zz_generated.deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/zz_generated.conversion.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/zz_generated.deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/zz_generated.defaults.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/generated.pb.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/types_swagger_doc_generated.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/zz_generated.defaults.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/labels/zz_generated.deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/generated.pb.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/schema/generated.pb.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/zz_generated.deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/intstr/generated.pb.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/watch/zz_generated.deepcopy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/auditannotation.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/expressionwarning.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/matchcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/matchresources.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/mutatingwebhook.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/mutatingwebhookconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/namedrulewithoperations.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/paramkind.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/paramref.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/rule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/rulewithoperations.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/servicereference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/typechecking.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/validatingadmissionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/validatingadmissionpolicybinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/validatingadmissionpolicybindingspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/validatingadmissionpolicyspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/validatingadmissionpolicystatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/validatingwebhook.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/validatingwebhookconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/validation.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/variable.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1/webhookclientconfig.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/auditannotation.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/expressionwarning.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/matchcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/matchresources.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/namedrulewithoperations.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/paramkind.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/paramref.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/typechecking.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/validatingadmissionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/validatingadmissionpolicybinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/validatingadmissionpolicybindingspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/validatingadmissionpolicyspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/validatingadmissionpolicystatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/validation.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1alpha1/variable.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/auditannotation.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/expressionwarning.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/matchcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/matchresources.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/mutatingwebhook.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/mutatingwebhookconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/namedrulewithoperations.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/paramkind.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/paramref.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/servicereference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/typechecking.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/validatingadmissionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/validatingadmissionpolicybinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/validatingadmissionpolicybindingspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/validatingadmissionpolicyspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/validatingadmissionpolicystatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/validatingwebhook.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/validatingwebhookconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/validation.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/variable.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/admissionregistration/v1beta1/webhookclientconfig.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apiserverinternal/v1alpha1/serverstorageversion.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apiserverinternal/v1alpha1/storageversion.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apiserverinternal/v1alpha1/storageversioncondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apiserverinternal/v1alpha1/storageversionstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/controllerrevision.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/daemonset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/daemonsetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/daemonsetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/daemonsetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/daemonsetupdatestrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/deployment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/deploymentcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/deploymentspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/deploymentstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/deploymentstrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/replicaset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/replicasetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/replicasetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/replicasetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/rollingupdatedaemonset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/rollingupdatedeployment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/rollingupdatestatefulsetstrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/statefulset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/statefulsetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/statefulsetordinals.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/statefulsetpersistentvolumeclaimretentionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/statefulsetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/statefulsetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1/statefulsetupdatestrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/controllerrevision.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/deployment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/deploymentcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/deploymentspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/deploymentstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/deploymentstrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/rollbackconfig.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/rollingupdatedeployment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/rollingupdatestatefulsetstrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/statefulset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/statefulsetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/statefulsetordinals.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/statefulsetpersistentvolumeclaimretentionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/statefulsetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/statefulsetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta1/statefulsetupdatestrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/controllerrevision.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/daemonset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/daemonsetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/daemonsetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/daemonsetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/daemonsetupdatestrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/deployment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/deploymentcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/deploymentspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/deploymentstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/deploymentstrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/replicaset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/replicasetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/replicasetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/replicasetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/rollingupdatedaemonset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/rollingupdatedeployment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/rollingupdatestatefulsetstrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/scale.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/statefulset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/statefulsetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/statefulsetordinals.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/statefulsetpersistentvolumeclaimretentionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/statefulsetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/statefulsetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/apps/v1beta2/statefulsetupdatestrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v1/crossversionobjectreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v1/horizontalpodautoscaler.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v1/horizontalpodautoscalerspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v1/horizontalpodautoscalerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v1/scale.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v1/scalespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v1/scalestatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/containerresourcemetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/containerresourcemetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/crossversionobjectreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/externalmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/externalmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/horizontalpodautoscaler.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/horizontalpodautoscalerbehavior.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/horizontalpodautoscalercondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/horizontalpodautoscalerspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/horizontalpodautoscalerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/hpascalingpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/hpascalingrules.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/metricidentifier.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/metricspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/metricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/metrictarget.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/metricvaluestatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/objectmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/objectmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/podsmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/podsmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/resourcemetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2/resourcemetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/containerresourcemetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/containerresourcemetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/crossversionobjectreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/externalmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/externalmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/horizontalpodautoscaler.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/horizontalpodautoscalercondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/horizontalpodautoscalerspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/horizontalpodautoscalerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/metricspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/metricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/objectmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/objectmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/podsmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/podsmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/resourcemetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta1/resourcemetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/containerresourcemetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/containerresourcemetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/crossversionobjectreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/externalmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/externalmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/horizontalpodautoscaler.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/horizontalpodautoscalerbehavior.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/horizontalpodautoscalercondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/horizontalpodautoscalerspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/horizontalpodautoscalerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/hpascalingpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/hpascalingrules.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/metricidentifier.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/metricspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/metricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/metrictarget.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/metricvaluestatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/objectmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/objectmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/podsmetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/podsmetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/resourcemetricsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/autoscaling/v2beta2/resourcemetricstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/cronjob.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/cronjobspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/cronjobstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/job.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/jobcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/jobspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/jobstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/jobtemplatespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/podfailurepolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/podfailurepolicyonexitcodesrequirement.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/podfailurepolicyonpodconditionspattern.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/podfailurepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/successpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/successpolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1/uncountedterminatedpods.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1beta1/cronjob.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1beta1/cronjobspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1beta1/cronjobstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/batch/v1beta1/jobtemplatespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1/certificatesigningrequest.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1/certificatesigningrequestcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1/certificatesigningrequestspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1/certificatesigningrequeststatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1alpha1/clustertrustbundle.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1alpha1/clustertrustbundlespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1beta1/certificatesigningrequest.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1beta1/certificatesigningrequestcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1beta1/certificatesigningrequestspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/certificates/v1beta1/certificatesigningrequeststatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/coordination/v1/lease.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/coordination/v1/leasespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/coordination/v1beta1/lease.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/coordination/v1beta1/leasespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/affinity.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/apparmorprofile.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/attachedvolume.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/awselasticblockstorevolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/azurediskvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/azurefilepersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/azurefilevolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/capabilities.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/cephfspersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/cephfsvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/cinderpersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/cindervolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/claimsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/clientipconfig.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/clustertrustbundleprojection.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/componentcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/componentstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/configmap.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/configmapenvsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/configmapkeyselector.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/configmapnodeconfigsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/configmapprojection.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/configmapvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/container.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/containerimage.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/containerport.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/containerresizepolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/containerstate.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/containerstaterunning.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/containerstateterminated.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/containerstatewaiting.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/containerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/csipersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/csivolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/daemonendpoint.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/downwardapiprojection.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/downwardapivolumefile.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/downwardapivolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/emptydirvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/endpointaddress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/endpointport.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/endpoints.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/endpointsubset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/envfromsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/envvar.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/envvarsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/ephemeralcontainer.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/ephemeralcontainercommon.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/ephemeralvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/event.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/eventseries.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/eventsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/execaction.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/fcvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/flexpersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/flexvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/flockervolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/gcepersistentdiskvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/gitrepovolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/glusterfspersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/glusterfsvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/grpcaction.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/hostalias.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/hostip.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/hostpathvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/httpgetaction.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/httpheader.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/iscsipersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/iscsivolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/keytopath.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/lifecycle.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/lifecyclehandler.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/limitrange.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/limitrangeitem.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/limitrangespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/loadbalanceringress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/loadbalancerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/localobjectreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/localvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/modifyvolumestatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/namespace.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/namespacecondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/namespacespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/namespacestatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nfsvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/node.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodeaddress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodeaffinity.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodecondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodeconfigsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodeconfigstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodedaemonendpoints.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/noderuntimehandler.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/noderuntimehandlerfeatures.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodeselector.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodeselectorrequirement.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodeselectorterm.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodestatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/nodesysteminfo.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/objectfieldselector.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/objectreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolume.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumeclaim.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumeclaimcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumeclaimspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumeclaimstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumeclaimtemplate.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumeclaimvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/persistentvolumestatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/photonpersistentdiskvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/pod.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podaffinity.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podaffinityterm.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podantiaffinity.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/poddnsconfig.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/poddnsconfigoption.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podip.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podos.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podreadinessgate.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podresourceclaim.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podresourceclaimstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podschedulinggate.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podsecuritycontext.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podtemplate.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/podtemplatespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/portstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/portworxvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/preferredschedulingterm.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/probe.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/probehandler.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/projectedvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/quobytevolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/rbdpersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/rbdvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/replicationcontroller.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/replicationcontrollercondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/replicationcontrollerspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/replicationcontrollerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/resourceclaim.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/resourcefieldselector.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/resourcequota.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/resourcequotaspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/resourcequotastatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/resourcerequirements.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/scaleiopersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/scaleiovolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/scopedresourceselectorrequirement.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/scopeselector.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/seccompprofile.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/secret.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/secretenvsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/secretkeyselector.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/secretprojection.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/secretreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/secretvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/securitycontext.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/selinuxoptions.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/service.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/serviceaccount.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/serviceaccounttokenprojection.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/serviceport.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/servicespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/servicestatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/sessionaffinityconfig.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/sleepaction.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/storageospersistentvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/storageosvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/sysctl.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/taint.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/tcpsocketaction.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/toleration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/topologyselectorlabelrequirement.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/topologyselectorterm.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/topologyspreadconstraint.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/typedlocalobjectreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/typedobjectreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/volume.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/volumedevice.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/volumemount.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/volumemountstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/volumenodeaffinity.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/volumeprojection.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/volumeresourcerequirements.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/volumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/vspherevirtualdiskvolumesource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/weightedpodaffinityterm.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/core/v1/windowssecuritycontextoptions.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1/endpoint.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1/endpointconditions.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1/endpointhints.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1/endpointport.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1/endpointslice.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1/forzone.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1beta1/endpoint.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1beta1/endpointconditions.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1beta1/endpointhints.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1beta1/endpointport.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1beta1/endpointslice.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/discovery/v1beta1/forzone.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/events/v1/event.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/events/v1/eventseries.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/events/v1beta1/event.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/events/v1beta1/eventseries.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/daemonset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/daemonsetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/daemonsetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/daemonsetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/daemonsetupdatestrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/deployment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/deploymentcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/deploymentspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/deploymentstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/deploymentstrategy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/httpingresspath.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/httpingressrulevalue.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingressbackend.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingressloadbalanceringress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingressloadbalancerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingressportstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingressrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingressrulevalue.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingressspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingressstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ingresstls.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/ipblock.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/networkpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/networkpolicyegressrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/networkpolicyingressrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/networkpolicypeer.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/networkpolicyport.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/networkpolicyspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/replicaset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/replicasetcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/replicasetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/replicasetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/rollbackconfig.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/rollingupdatedaemonset.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/rollingupdatedeployment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/extensions/v1beta1/scale.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/exemptprioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/flowdistinguishermethod.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/flowschema.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/flowschemacondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/flowschemaspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/flowschemastatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/groupsubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/limitedprioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/limitresponse.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/nonresourcepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/policyruleswithsubjects.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/prioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/prioritylevelconfigurationcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/prioritylevelconfigurationreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/prioritylevelconfigurationspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/prioritylevelconfigurationstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/queuingconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/resourcepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/serviceaccountsubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/subject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1/usersubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/exemptprioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/flowdistinguishermethod.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/flowschema.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/flowschemacondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/flowschemaspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/flowschemastatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/groupsubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/limitedprioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/limitresponse.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/nonresourcepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/policyruleswithsubjects.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/prioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/prioritylevelconfigurationcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/prioritylevelconfigurationreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/prioritylevelconfigurationspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/prioritylevelconfigurationstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/queuingconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/resourcepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/serviceaccountsubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/subject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta1/usersubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/exemptprioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/flowdistinguishermethod.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/flowschema.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/flowschemacondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/flowschemaspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/flowschemastatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/groupsubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/limitedprioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/limitresponse.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/nonresourcepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/policyruleswithsubjects.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/prioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/prioritylevelconfigurationcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/prioritylevelconfigurationreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/prioritylevelconfigurationspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/prioritylevelconfigurationstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/queuingconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/resourcepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/serviceaccountsubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/subject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta2/usersubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/exemptprioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/flowdistinguishermethod.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/flowschema.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/flowschemacondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/flowschemaspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/flowschemastatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/groupsubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/limitedprioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/limitresponse.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/nonresourcepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/policyruleswithsubjects.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/prioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/prioritylevelconfigurationcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/prioritylevelconfigurationreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/prioritylevelconfigurationspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/prioritylevelconfigurationstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/queuingconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/resourcepolicyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/serviceaccountsubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/subject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/flowcontrol/v1beta3/usersubject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/internal/internal.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/condition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/deleteoptions.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/labelselector.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/labelselectorrequirement.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/managedfieldsentry.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/objectmeta.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/ownerreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/preconditions.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/typemeta.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/httpingresspath.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/httpingressrulevalue.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressbackend.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressclassparametersreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressclassspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressloadbalanceringress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressloadbalancerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressportstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressrulevalue.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressservicebackend.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingressstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ingresstls.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/ipblock.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/networkpolicy.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/networkpolicyegressrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/networkpolicyingressrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/networkpolicypeer.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/networkpolicyport.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/networkpolicyspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1/servicebackendport.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1alpha1/ipaddress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1alpha1/ipaddressspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1alpha1/parentreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1alpha1/servicecidr.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1alpha1/servicecidrspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1alpha1/servicecidrstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/httpingresspath.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/httpingressrulevalue.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressbackend.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressclassparametersreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressclassspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressloadbalanceringress.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressloadbalancerstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressportstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressrulevalue.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingressstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/networking/v1beta1/ingresstls.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1/overhead.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1/runtimeclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1/scheduling.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1alpha1/overhead.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1alpha1/runtimeclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1alpha1/runtimeclassspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1alpha1/scheduling.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1beta1/overhead.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1beta1/runtimeclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/node/v1beta1/scheduling.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/policy/v1/eviction.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/policy/v1/poddisruptionbudget.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/policy/v1/poddisruptionbudgetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/policy/v1/poddisruptionbudgetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/policy/v1beta1/eviction.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/policy/v1beta1/poddisruptionbudget.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/policy/v1beta1/poddisruptionbudgetspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/policy/v1beta1/poddisruptionbudgetstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1/aggregationrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1/clusterrole.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1/clusterrolebinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1/policyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1/role.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1/rolebinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1/roleref.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1/subject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1alpha1/aggregationrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1alpha1/clusterrole.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1alpha1/clusterrolebinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1alpha1/policyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1alpha1/role.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1alpha1/rolebinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1alpha1/roleref.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1alpha1/subject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1beta1/aggregationrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1beta1/clusterrole.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1beta1/clusterrolebinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1beta1/policyrule.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1beta1/role.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1beta1/rolebinding.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1beta1/roleref.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/rbac/v1beta1/subject.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/allocationresult.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/allocationresultmodel.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/driverallocationresult.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/driverrequests.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesallocationresult.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesattribute.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesattributevalue.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesfilter.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesinstance.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesintslice.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesrequest.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesresources.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/namedresourcesstringslice.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/podschedulingcontext.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/podschedulingcontextspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/podschedulingcontextstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaim.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaimconsumerreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaimparameters.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaimparametersreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaimschedulingstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaimspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaimstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaimtemplate.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclaimtemplatespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclassparameters.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceclassparametersreference.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourcefilter.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourcefiltermodel.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourcehandle.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourcemodel.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourcerequest.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourcerequestmodel.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/resourceslice.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/structuredresourcehandle.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/resource/v1alpha2/vendorparameters.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/scheduling/v1/priorityclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/scheduling/v1alpha1/priorityclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/scheduling/v1beta1/priorityclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/csidriver.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/csidriverspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/csinode.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/csinodedriver.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/csinodespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/csistoragecapacity.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/storageclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/tokenrequest.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/volumeattachment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/volumeattachmentsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/volumeattachmentspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/volumeattachmentstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/volumeerror.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1/volumenoderesources.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1alpha1/csistoragecapacity.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1alpha1/volumeattachment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1alpha1/volumeattachmentsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1alpha1/volumeattachmentspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1alpha1/volumeattachmentstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1alpha1/volumeattributesclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1alpha1/volumeerror.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/csidriver.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/csidriverspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/csinode.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/csinodedriver.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/csinodespec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/csistoragecapacity.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/storageclass.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/tokenrequest.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/volumeattachment.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/volumeattachmentsource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/volumeattachmentspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/volumeattachmentstatus.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/volumeerror.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storage/v1beta1/volumenoderesources.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storagemigration/v1alpha1/groupversionresource.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storagemigration/v1alpha1/migrationcondition.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storagemigration/v1alpha1/storageversionmigration.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storagemigration/v1alpha1/storageversionmigrationspec.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/storagemigration/v1alpha1/storageversionmigrationstatus.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/clientset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/scheme/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/scheme/register.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1/admissionregistration_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1/mutatingwebhookconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1/validatingadmissionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1/validatingadmissionpolicybinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1/validatingwebhookconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1alpha1/admissionregistration_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1alpha1/validatingadmissionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1alpha1/validatingadmissionpolicybinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1beta1/admissionregistration_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1beta1/mutatingwebhookconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1beta1/validatingadmissionpolicy.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1beta1/validatingadmissionpolicybinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/admissionregistration/v1beta1/validatingwebhookconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apiserverinternal/v1alpha1/apiserverinternal_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apiserverinternal/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apiserverinternal/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apiserverinternal/v1alpha1/storageversion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1/apps_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1/controllerrevision.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1/daemonset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1/deployment.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1/replicaset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1/statefulset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta1/apps_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta1/controllerrevision.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta1/deployment.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta1/statefulset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta2/apps_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta2/controllerrevision.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta2/daemonset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta2/deployment.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta2/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta2/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta2/replicaset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/apps/v1beta2/statefulset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1/authentication_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1/selfsubjectreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1/tokenreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1alpha1/authentication_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1alpha1/selfsubjectreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1beta1/authentication_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1beta1/selfsubjectreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authentication/v1beta1/tokenreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1/authorization_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1/localsubjectaccessreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1/selfsubjectaccessreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1/selfsubjectrulesreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1/subjectaccessreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1beta1/authorization_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1beta1/localsubjectaccessreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1beta1/selfsubjectaccessreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1beta1/selfsubjectrulesreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/authorization/v1beta1/subjectaccessreview.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v1/autoscaling_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v1/horizontalpodautoscaler.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2/autoscaling_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2/horizontalpodautoscaler.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2beta1/autoscaling_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2beta1/horizontalpodautoscaler.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2beta2/autoscaling_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2beta2/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2beta2/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/autoscaling/v2beta2/horizontalpodautoscaler.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1/batch_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1/cronjob.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1/job.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1beta1/batch_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1beta1/cronjob.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/batch/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1/certificates_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1/certificatesigningrequest.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1alpha1/certificates_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1alpha1/clustertrustbundle.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1beta1/certificates_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1beta1/certificatesigningrequest.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/coordination/v1/coordination_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/coordination/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/coordination/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/coordination/v1/lease.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/coordination/v1beta1/coordination_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/coordination/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/coordination/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/coordination/v1beta1/lease.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/componentstatus.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/configmap.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/core_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/endpoints.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/event.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/limitrange.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/namespace.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/node.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/persistentvolume.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/persistentvolumeclaim.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/pod.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/podtemplate.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/replicationcontroller.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/resourcequota.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/secret.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/service.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/core/v1/serviceaccount.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/discovery/v1/discovery_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/discovery/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/discovery/v1/endpointslice.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/discovery/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/discovery/v1beta1/discovery_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/discovery/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/discovery/v1beta1/endpointslice.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/discovery/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1/event.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1/events_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1beta1/event.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1beta1/events_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/events/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/daemonset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/deployment.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/extensions_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/ingress.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/networkpolicy.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/extensions/v1beta1/replicaset.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1/flowcontrol_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1/flowschema.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1/prioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta1/flowcontrol_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta1/flowschema.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta1/prioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta2/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta2/flowcontrol_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta2/flowschema.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta2/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta2/prioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta3/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta3/flowcontrol_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta3/flowschema.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta3/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/flowcontrol/v1beta3/prioritylevelconfiguration.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1/ingress.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1/ingressclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1/networking_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1/networkpolicy.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1alpha1/ipaddress.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1alpha1/networking_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1alpha1/servicecidr.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1beta1/ingress.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1beta1/ingressclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/networking/v1beta1/networking_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1/node_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1/runtimeclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1alpha1/node_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1alpha1/runtimeclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1beta1/node_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/node/v1beta1/runtimeclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1/eviction.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1/poddisruptionbudget.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1/policy_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1beta1/eviction.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1beta1/poddisruptionbudget.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1beta1/policy_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1/clusterrole.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1/clusterrolebinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1/rbac_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1/role.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1/rolebinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1alpha1/clusterrole.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1alpha1/clusterrolebinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1alpha1/rbac_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1alpha1/role.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1alpha1/rolebinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1beta1/clusterrole.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1beta1/clusterrolebinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1beta1/rbac_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1beta1/role.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/rbac/v1beta1/rolebinding.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/podschedulingcontext.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/resource_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/resourceclaim.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/resourceclaimparameters.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/resourceclaimtemplate.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/resourceclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/resourceclassparameters.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/resource/v1alpha2/resourceslice.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1/priorityclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1/scheduling_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1alpha1/priorityclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1alpha1/scheduling_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1beta1/priorityclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/scheduling/v1beta1/scheduling_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1/csidriver.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1/csinode.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1/csistoragecapacity.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1/storage_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1/storageclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1/volumeattachment.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1alpha1/csistoragecapacity.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1alpha1/storage_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1alpha1/volumeattachment.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1alpha1/volumeattributesclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1beta1/csidriver.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1beta1/csinode.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1beta1/csistoragecapacity.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1beta1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1beta1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1beta1/storage_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1beta1/storageclass.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storage/v1beta1/volumeattachment.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storagemigration/v1alpha1/doc.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storagemigration/v1alpha1/generated_expansion.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storagemigration/v1alpha1/storagemigration_client.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/storagemigration/v1alpha1/storageversionmigration.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1/zz_generated.conversion.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1/zz_generated.deepcopy.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1/zz_generated.defaults.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1beta1/zz_generated.conversion.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1beta1/zz_generated.deepcopy.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1beta1/zz_generated.defaults.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/zz_generated.deepcopy.go`.
- `k8s.io/client-go v0.30.1`: `rest/zz_generated.deepcopy.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/v1/zz_generated.conversion.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/v1/zz_generated.deepcopy.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/v1/zz_generated.defaults.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/zz_generated.deepcopy.go`.

````text
/*
Copyright The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-b6d28ef83cba

- `Go standard library go1.27.5`: `src/mime/multipart/multipart.go`.

````text
// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
````

### N-bccf179365a8

- `github.com/google/go-cmp v0.6.0`: `cmp/internal/flags/flags.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/report_compare.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/report_reflect.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/report_slices.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/report_text.go`.
- `github.com/google/go-cmp v0.6.0`: `cmp/report_value.go`.

````text
// Copyright 2019, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-be0b726b72aa

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/observer.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/promhttp/delegator.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/promhttp/instrument_client.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/promhttp/instrument_server.go`.
- `github.com/prometheus/procfs v0.12.0`: `buddyinfo.go`.

````text
// Copyright 2017 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-bf1a885b70e6

- `k8s.io/api v0.30.1`: `apidiscovery/v2/doc.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2/register.go`.
- `k8s.io/api v0.30.1`: `apidiscovery/v2/types.go`.
- `k8s.io/api v0.30.1`: `storagemigration/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `storagemigration/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `storagemigration/v1alpha1/types.go`.
- `k8s.io/client-go v0.30.1`: `features/envvar.go`.
- `k8s.io/client-go v0.30.1`: `features/features.go`.
- `k8s.io/client-go v0.30.1`: `features/known_features.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/fieldowner.go`.

````text
/*
Copyright 2024 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-bf2ecb41a36c

- `github.com/prometheus/procfs v0.12.0`: `net_xfrm.go`.

````text
// Copyright 2017 Prometheus Team
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-bf54618ceab8

- `Go standard library go1.27.5`: `src/crypto/internal/fips140/ecdsa/ecdsa_noasm.go`.
- `Go standard library go1.27.5`: `src/embed/embed.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/decode.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/encode.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/errors.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/pools.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/state.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/token.go`.
- `Go standard library go1.27.5`: `src/encoding/json/jsontext/value.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/arshal.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/arshal_default.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/arshal_embedded.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/arshal_funcs.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/arshal_methods.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/arshal_time.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/doc.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/errors.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/fold.go`.
- `Go standard library go1.27.5`: `src/go/build/constraint/expr.go`.
- `Go standard library go1.27.5`: `src/internal/abi/abi.go`.
- `Go standard library go1.27.5`: `src/internal/abi/abi_amd64.go`.
- `Go standard library go1.27.5`: `src/internal/cpu/cpu.s`.
- `Go standard library go1.27.5`: `src/internal/poll/copy_file_range_linux.go`.
- `Go standard library go1.27.5`: `src/internal/poll/iovec_unix.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/unaligned.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/atoc.go`.
- `Go standard library go1.27.5`: `src/internal/strconv/ctoa.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/execenv/execenv_default.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/copy_file_range_unix.go`.
- `Go standard library go1.27.5`: `src/internal/testlog/exit.go`.
- `Go standard library go1.27.5`: `src/internal/unsafeheader/unsafeheader.go`.
- `Go standard library go1.27.5`: `src/io/fs/fs.go`.
- `Go standard library go1.27.5`: `src/io/fs/glob.go`.
- `Go standard library go1.27.5`: `src/io/fs/readdir.go`.
- `Go standard library go1.27.5`: `src/io/fs/readfile.go`.
- `Go standard library go1.27.5`: `src/io/fs/stat.go`.
- `Go standard library go1.27.5`: `src/io/fs/sub.go`.
- `Go standard library go1.27.5`: `src/io/fs/walk.go`.
- `Go standard library go1.27.5`: `src/net/fd_posix.go`.
- `Go standard library go1.27.5`: `src/net/netip/netip.go`.
- `Go standard library go1.27.5`: `src/net/netip/uint128.go`.
- `Go standard library go1.27.5`: `src/os/dirent_linux.go`.
- `Go standard library go1.27.5`: `src/os/zero_copy_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/histogram.go`.
- `Go standard library go1.27.5`: `src/runtime/lockrank_off.go`.
- `Go standard library go1.27.5`: `src/runtime/mcheckmark.go`.
- `Go standard library go1.27.5`: `src/runtime/metrics.go`.
- `Go standard library go1.27.5`: `src/runtime/metrics/description.go`.
- `Go standard library go1.27.5`: `src/runtime/metrics/doc.go`.
- `Go standard library go1.27.5`: `src/runtime/metrics/histogram.go`.
- `Go standard library go1.27.5`: `src/runtime/metrics/sample.go`.
- `Go standard library go1.27.5`: `src/runtime/metrics/value.go`.
- `Go standard library go1.27.5`: `src/runtime/mspanset.go`.
- `Go standard library go1.27.5`: `src/runtime/preempt_nonwindows.go`.
- `Go standard library go1.27.5`: `src/sync/runtime2.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/errors/is_go113.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/impl/merge.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/order/order.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/order/range.go`.
- `google.golang.org/protobuf v1.33.0`: `reflect/protoreflect/methods.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/arshal.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/arshal_default.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/arshal_funcs.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/arshal_inlined.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/arshal_methods.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/arshal_time.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/decode.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/doc.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/encode.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/errors.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/fold.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/pools.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/state.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/token.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/value.go`.

````text
// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-bf9da72829bc

- `Go standard library go1.27.5`: `src/compress/gzip/gzip.go`.
- `Go standard library go1.27.5`: `src/crypto/cipher/cfb.go`.
- `Go standard library go1.27.5`: `src/crypto/cipher/cipher.go`.
- `Go standard library go1.27.5`: `src/crypto/cipher/io.go`.
- `Go standard library go1.27.5`: `src/crypto/des/const.go`.
- `Go standard library go1.27.5`: `src/crypto/elliptic/elliptic.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/sysrand/rand.go`.
- `Go standard library go1.27.5`: `src/crypto/rand/rand.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/cipher_suites.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/conn.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/key_agreement.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2_decode.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2_encode.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2_indent.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2_scanner.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2_stream.go`.
- `Go standard library go1.27.5`: `src/fmt/scan.go`.
- `Go standard library go1.27.5`: `src/go/ast/print.go`.
- `Go standard library go1.27.5`: `src/go/token/position.go`.
- `Go standard library go1.27.5`: `src/html/entity.go`.
- `Go standard library go1.27.5`: `src/html/escape.go`.
- `Go standard library go1.27.5`: `src/internal/filepathlite/path_unix.go`.
- `Go standard library go1.27.5`: `src/io/ioutil/tempfile.go`.
- `Go standard library go1.27.5`: `src/io/multi.go`.
- `Go standard library go1.27.5`: `src/math/acosh.go`.
- `Go standard library go1.27.5`: `src/math/asinh.go`.
- `Go standard library go1.27.5`: `src/math/atanh.go`.
- `Go standard library go1.27.5`: `src/math/big/arith_decl.go`.
- `Go standard library go1.27.5`: `src/math/big/rat.go`.
- `Go standard library go1.27.5`: `src/math/copysign.go`.
- `Go standard library go1.27.5`: `src/math/dim.go`.
- `Go standard library go1.27.5`: `src/math/dim_amd64.s`.
- `Go standard library go1.27.5`: `src/math/erf.go`.
- `Go standard library go1.27.5`: `src/math/exp_amd64.s`.
- `Go standard library go1.27.5`: `src/math/expm1.go`.
- `Go standard library go1.27.5`: `src/math/gamma.go`.
- `Go standard library go1.27.5`: `src/math/hypot.go`.
- `Go standard library go1.27.5`: `src/math/hypot_amd64.s`.
- `Go standard library go1.27.5`: `src/math/j0.go`.
- `Go standard library go1.27.5`: `src/math/j1.go`.
- `Go standard library go1.27.5`: `src/math/jn.go`.
- `Go standard library go1.27.5`: `src/math/lgamma.go`.
- `Go standard library go1.27.5`: `src/math/log1p.go`.
- `Go standard library go1.27.5`: `src/math/log_amd64.s`.
- `Go standard library go1.27.5`: `src/math/logb.go`.
- `Go standard library go1.27.5`: `src/math/nextafter.go`.
- `Go standard library go1.27.5`: `src/math/remainder.go`.
- `Go standard library go1.27.5`: `src/math/signbit.go`.
- `Go standard library go1.27.5`: `src/math/sincos.go`.
- `Go standard library go1.27.5`: `src/mime/grammar.go`.
- `Go standard library go1.27.5`: `src/mime/mediatype.go`.
- `Go standard library go1.27.5`: `src/mime/type.go`.
- `Go standard library go1.27.5`: `src/mime/type_unix.go`.
- `Go standard library go1.27.5`: `src/net/dial.go`.
- `Go standard library go1.27.5`: `src/net/http/header.go`.
- `Go standard library go1.27.5`: `src/net/http/pprof/pprof.go`.
- `Go standard library go1.27.5`: `src/net/iprawsock.go`.
- `Go standard library go1.27.5`: `src/net/iprawsock_posix.go`.
- `Go standard library go1.27.5`: `src/net/pipe.go`.
- `Go standard library go1.27.5`: `src/net/textproto/header.go`.
- `Go standard library go1.27.5`: `src/net/textproto/pipeline.go`.
- `Go standard library go1.27.5`: `src/net/textproto/reader.go`.
- `Go standard library go1.27.5`: `src/net/textproto/textproto.go`.
- `Go standard library go1.27.5`: `src/net/textproto/writer.go`.
- `Go standard library go1.27.5`: `src/os/env.go`.
- `Go standard library go1.27.5`: `src/os/exec/lp_unix.go`.
- `Go standard library go1.27.5`: `src/os/tempfile.go`.
- `Go standard library go1.27.5`: `src/path/filepath/match.go`.
- `Go standard library go1.27.5`: `src/path/filepath/path_unix.go`.
- `Go standard library go1.27.5`: `src/path/match.go`.
- `Go standard library go1.27.5`: `src/runtime/complex.go`.
- `Go standard library go1.27.5`: `src/runtime/error.go`.
- `Go standard library go1.27.5`: `src/runtime/mem_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/pprof.go`.
- `Go standard library go1.27.5`: `src/runtime/softfloat64.go`.
- `Go standard library go1.27.5`: `src/sort/search.go`.
- `Go standard library go1.27.5`: `src/syscall/env_unix.go`.
- `Go standard library go1.27.5`: `src/time/format.go`.
- `Go standard library go1.27.5`: `src/unicode/utf16/utf16.go`.
- `github.com/evanphx/json-patch/v5 v5.9.0`: `internal/json/decode.go`.
- `github.com/evanphx/json-patch/v5 v5.9.0`: `internal/json/encode.go`.
- `github.com/evanphx/json-patch/v5 v5.9.0`: `internal/json/indent.go`.
- `github.com/evanphx/json-patch/v5 v5.9.0`: `internal/json/scanner.go`.
- `github.com/evanphx/json-patch/v5 v5.9.0`: `internal/json/stream.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/extensions.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/properties.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/text_decode.go`.
- `github.com/golang/protobuf v1.5.4`: `proto/text_encode.go`.
- `golang.org/x/sys v0.48.0`: `unix/env_unix.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/decode.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/encode.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/indent.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/scanner.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/stream.go`.

````text
// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-c0d1b6e0d38e

- `gopkg.in/yaml.v3 v3.0.1`: `apic.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `emitterc.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `parserc.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `readerc.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `scannerc.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `writerc.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `yamlh.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `yamlprivateh.go`.

````text
//
// Copyright (c) 2011-2019 Canonical Ltd
// Copyright (c) 2006-2010 Kirill Simonov
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of
// this software and associated documentation files (the "Software"), to deal in
// the Software without restriction, including without limitation the rights to
// use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
// of the Software, and to permit persons to whom the Software is furnished to do
// so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
````

### N-c3460caaffda

- `k8s.io/api v0.30.1`: `autoscaling/v2/doc.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2/register.go`.
- `k8s.io/api v0.30.1`: `autoscaling/v2/types.go`.
- `k8s.io/api v0.30.1`: `policy/v1/doc.go`.
- `k8s.io/api v0.30.1`: `policy/v1/register.go`.
- `k8s.io/api v0.30.1`: `policy/v1/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/dump/dump.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/extract.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/managedfields/scalehandler.go`.
- `k8s.io/client-go v0.30.1`: `applyconfigurations/meta/v1/unstructured.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/policy/v1/eviction_expansion.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1/doc.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1/register.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/v1/types.go`.
- `k8s.io/client-go v0.30.1`: `rest/with_retry.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/api/v1/defaults.go`.
- `k8s.io/klog/v2 v2.120.1`: `contextual.go`.
- `k8s.io/klog/v2 v2.120.1`: `contextual_slog.go`.
- `k8s.io/klog/v2 v2.120.1`: `imports.go`.
- `k8s.io/klog/v2 v2.120.1`: `internal/serialize/keyvalues.go`.
- `k8s.io/klog/v2 v2.120.1`: `k8s_references.go`.
- `k8s.io/klog/v2 v2.120.1`: `k8s_references_slog.go`.
- `k8s.io/klog/v2 v2.120.1`: `klogr.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/handler3/handler.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/component.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/encoding.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/example.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/external_documentation.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/header.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/media_type.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/operation.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/parameter.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/path.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/request_body.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/response.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/security_scheme.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/server.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/spec3/spec.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `clock/testing/simple_interval_clock.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `net/parse.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `strings/slices/slices.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/cache/internal/selector.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/certwatcher/certwatcher.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/certwatcher/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/codec.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/defaulter_custom.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/validator_custom.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/conversion/decoder.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `doc.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/kubernetes_patch.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `json.go`.

````text
/*
Copyright 2021 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-c5f48c4fb5a0

- `github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822`: `autoneg.go`.

````text
/*
HTTP Content-Type Autonegotiation.

The functions in this package implement the behaviour specified in
http://www.w3.org/Protocols/rfc2616/rfc2616-sec14.html

Copyright (c) 2011, Open Knowledge Foundation Ltd.
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

    Redistributions of source code must retain the above copyright
    notice, this list of conditions and the following disclaimer.

    Redistributions in binary form must reproduce the above copyright
    notice, this list of conditions and the following disclaimer in
    the documentation and/or other materials provided with the
    distribution.

    Neither the name of the Open Knowledge Foundation Ltd. nor the
    names of its contributors may be used to endorse or promote
    products derived from this software without specific prior written
    permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
*/
````

### N-c89ca8672bc7

- `github.com/google/uuid v1.3.0`: `null.go`.

````text
// Copyright 2021 Google Inc.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-c90d6aff6cd4

- `Go standard library go1.27.5`: `src/bytes/iter.go`.
- `Go standard library go1.27.5`: `src/crypto/cipher/gcm.go`.
- `Go standard library go1.27.5`: `src/crypto/fips140/fips140.go`.
- `Go standard library go1.27.5`: `src/crypto/hkdf/hkdf.go`.
- `Go standard library go1.27.5`: `src/crypto/hpke/hpke.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/cbc.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/cbc_noasm.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/ctr_asm.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/gcm/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/gcm/cmac.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/gcm/ctrkdf.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/gcm/gcm_generic.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/gcm/gcm_nonces.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/aes/gcm/ghash.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/check/check.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/drbg/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/drbg/ctrdrbg.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/drbg/rand.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/ecdh/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/ecdh/ecdh.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/ecdsa/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/ecdsa/ecdsa.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/ecdsa/hmacdrbg.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/ed25519/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/ed25519/ed25519.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/fips140.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/hkdf/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/hkdf/hkdf.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/hmac/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/indicator.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/mlkem/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/mlkem/field.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/p256_table.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/notasan.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/notboring.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/rsa/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/rsa/keygen.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/rsa/rsa.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha256/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha3/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/sha512/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/tls12/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/tls12/tls12.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/tls13/cast.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/tls13/tls13.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140deps/byteorder/byteorder.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140deps/cpu/cpu.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140deps/godebug/godebug.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140hash/hash.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140only/fips140only.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/impl/impl.go`.
- `Go standard library go1.27.5`: `src/crypto/rand/text.go`.
- `Go standard library go1.27.5`: `src/crypto/rsa/fips.go`.
- `Go standard library go1.27.5`: `src/crypto/sha3/sha3.go`.
- `Go standard library go1.27.5`: `src/crypto/subtle/dit.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/defaults.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/ech.go`.
- `Go standard library go1.27.5`: `src/crypto/tls/internal/fips140tls/fipstls.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2_inject.go`.
- `Go standard library go1.27.5`: `src/internal/abi/escape.go`.
- `Go standard library go1.27.5`: `src/internal/abi/rangefuncconsts.go`.
- `Go standard library go1.27.5`: `src/internal/abi/runtime.go`.
- `Go standard library go1.27.5`: `src/internal/asan/doc.go`.
- `Go standard library go1.27.5`: `src/internal/asan/noasan.go`.
- `Go standard library go1.27.5`: `src/internal/byteorder/byteorder.go`.
- `Go standard library go1.27.5`: `src/internal/filepathlite/path.go`.
- `Go standard library go1.27.5`: `src/internal/msan/doc.go`.
- `Go standard library go1.27.5`: `src/internal/msan/nomsan.go`.
- `Go standard library go1.27.5`: `src/internal/poll/copy_file_range_unix.go`.
- `Go standard library go1.27.5`: `src/internal/poll/sendfile.go`.
- `Go standard library go1.27.5`: `src/internal/poll/sendfile_unix.go`.
- `Go standard library go1.27.5`: `src/internal/profilerecord/profilerecord.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/exithook/hooks.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/group.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/map.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/runtime.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/runtime_fast32.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/runtime_fast64.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/runtime_faststr.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/table.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/maps/table_debug.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/sys/no_dit.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/syscall/linux/defs_linux.go`.
- `Go standard library go1.27.5`: `src/internal/stringslite/strings.go`.
- `Go standard library go1.27.5`: `src/internal/sync/hashtriemap.go`.
- `Go standard library go1.27.5`: `src/internal/sync/mutex.go`.
- `Go standard library go1.27.5`: `src/internal/sync/runtime.go`.
- `Go standard library go1.27.5`: `src/internal/synctest/synctest.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/eaccess.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/faccessat_syscall.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/nofollow_posix.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/syscall.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/tcsetpgrp_linux.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/waitid_linux.go`.
- `Go standard library go1.27.5`: `src/maps/iter.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/config.go`.
- `Go standard library go1.27.5`: `src/os/eloop_other.go`.
- `Go standard library go1.27.5`: `src/os/exec_linux.go`.
- `Go standard library go1.27.5`: `src/os/root.go`.
- `Go standard library go1.27.5`: `src/os/root_nonwindows.go`.
- `Go standard library go1.27.5`: `src/os/root_openat.go`.
- `Go standard library go1.27.5`: `src/os/root_unix.go`.
- `Go standard library go1.27.5`: `src/os/zero_copy_posix.go`.
- `Go standard library go1.27.5`: `src/reflect/badlinkname.go`.
- `Go standard library go1.27.5`: `src/reflect/iter.go`.
- `Go standard library go1.27.5`: `src/reflect/map.go`.
- `Go standard library go1.27.5`: `src/runtime/badlinkname.go`.
- `Go standard library go1.27.5`: `src/runtime/badlinkname_linux.go`.
- `Go standard library go1.27.5`: `src/runtime/ints.s`.
- `Go standard library go1.27.5`: `src/runtime/linkname.go`.
- `Go standard library go1.27.5`: `src/runtime/linkname_unix.go`.
- `Go standard library go1.27.5`: `src/runtime/lock_spinbit.go`.
- `Go standard library go1.27.5`: `src/runtime/mcleanup.go`.
- `Go standard library go1.27.5`: `src/runtime/mem_nonsbrk.go`.
- `Go standard library go1.27.5`: `src/runtime/note_other.go`.
- `Go standard library go1.27.5`: `src/runtime/secret.go`.
- `Go standard library go1.27.5`: `src/runtime/secret_amd64.s`.
- `Go standard library go1.27.5`: `src/runtime/secret_asm.go`.
- `Go standard library go1.27.5`: `src/runtime/stubs_nonwasm.go`.
- `Go standard library go1.27.5`: `src/runtime/synctest.go`.
- `Go standard library go1.27.5`: `src/runtime/traceallocfree.go`.
- `Go standard library go1.27.5`: `src/runtime/vgetrandom_linux.go`.
- `Go standard library go1.27.5`: `src/slices/iter.go`.
- `Go standard library go1.27.5`: `src/strings/iter.go`.
- `Go standard library go1.27.5`: `src/sync/map.go`.
- `Go standard library go1.27.5`: `src/syscall/badlinkname_unix.go`.
- `Go standard library go1.27.5`: `src/syscall/linkname_unix.go`.
- `Go standard library go1.27.5`: `src/unique/clone.go`.
- `Go standard library go1.27.5`: `src/unique/doc.go`.
- `Go standard library go1.27.5`: `src/unique/handle.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/sys/cpu/cpu_other_x86.go`.
- `Go standard library go1.27.5`: `src/weak/doc.go`.
- `Go standard library go1.27.5`: `src/weak/pointer.go`.
- `golang.org/x/net v0.60.0`: `http2/unencrypted.go`.
- `golang.org/x/sys v0.48.0`: `unix/vgetrandom_linux.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/editiondefaults/defaults.go`.
- `google.golang.org/protobuf v1.33.0`: `internal/filedesc/editions.go`.

````text
// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-c928617253de

- `go.uber.org/zap v1.26.0`: `zapcore/buffered_write_syncer.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/clock.go`.

````text
// Copyright (c) 2021 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-cc040a3effc2

- `github.com/go-openapi/swag v0.22.3`: `convert.go`.
- `github.com/go-openapi/swag v0.22.3`: `doc.go`.
- `github.com/go-openapi/swag v0.22.3`: `file.go`.
- `github.com/go-openapi/swag v0.22.3`: `json.go`.
- `github.com/go-openapi/swag v0.22.3`: `loading.go`.
- `github.com/go-openapi/swag v0.22.3`: `name_lexem.go`.
- `github.com/go-openapi/swag v0.22.3`: `net.go`.
- `github.com/go-openapi/swag v0.22.3`: `path.go`.
- `github.com/go-openapi/swag v0.22.3`: `post_go18.go`.
- `github.com/go-openapi/swag v0.22.3`: `post_go19.go`.
- `github.com/go-openapi/swag v0.22.3`: `split.go`.
- `github.com/go-openapi/swag v0.22.3`: `util.go`.
- `github.com/go-openapi/swag v0.22.3`: `yaml.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/contact_info.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/external_docs.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/header.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/info.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/items.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/license.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/operation.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/parameter.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/path_item.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/paths.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/ref.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/response.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/responses.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/schema.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/security_scheme.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/swagger.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/validation/spec/tag.go`.

````text
// Copyright 2015 go-swagger maintainers
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-cdeb0e8abb53

- `github.com/imdario/mergo v0.3.6`: `map.go`.

````text
// Copyright 2014 Dario Castañé. All rights reserved.
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-cfdbd5b8d9b1

- `github.com/imdario/mergo v0.3.6`: `doc.go`.
- `github.com/imdario/mergo v0.3.6`: `merge.go`.
- `github.com/imdario/mergo v0.3.6`: `mergo.go`.

````text
// Copyright 2013 Dario Castañé. All rights reserved.
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-d03f316ed295

- `github.com/google/gofuzz v1.2.0`: `bytesource/bytesource.go`.
- `github.com/google/gofuzz v1.2.0`: `doc.go`.
- `github.com/google/gofuzz v1.2.0`: `fuzz.go`.

````text
/*
Copyright 2014 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-d536743d3e9c

- `gopkg.in/yaml.v3 v3.0.1`: `decode.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `encode.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `resolve.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `sorter.go`.
- `gopkg.in/yaml.v3 v3.0.1`: `yaml.go`.

````text
//
// Copyright (c) 2011-2019 Canonical Ltd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-d683eb4a94f4

- `go.uber.org/zap v1.26.0`: `error.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/error.go`.

````text
// Copyright (c) 2017 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-d6b2cc57fc90

- `github.com/go-openapi/jsonpointer v0.19.6`: `pointer.go`.
- `github.com/go-openapi/jsonreference v0.20.2`: `reference.go`.

````text
// Copyright 2013 sigu-399 ( https://github.com/sigu-399 )
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-d7edb00dd63b

- `github.com/google/gnostic-models v0.6.8`: `compiler/context.go`.
- `github.com/google/gnostic-models v0.6.8`: `compiler/error.go`.
- `github.com/google/gnostic-models v0.6.8`: `compiler/extensions.go`.
- `github.com/google/gnostic-models v0.6.8`: `compiler/helpers.go`.
- `github.com/google/gnostic-models v0.6.8`: `compiler/main.go`.
- `github.com/google/gnostic-models v0.6.8`: `compiler/reader.go`.
- `github.com/google/gnostic-models v0.6.8`: `extensions/extension.pb.go`.
- `github.com/google/gnostic-models v0.6.8`: `extensions/extensions.go`.
- `github.com/google/gnostic-models v0.6.8`: `jsonschema/base.go`.
- `github.com/google/gnostic-models v0.6.8`: `jsonschema/display.go`.
- `github.com/google/gnostic-models v0.6.8`: `jsonschema/models.go`.
- `github.com/google/gnostic-models v0.6.8`: `jsonschema/operations.go`.
- `github.com/google/gnostic-models v0.6.8`: `jsonschema/reader.go`.
- `github.com/google/gnostic-models v0.6.8`: `jsonschema/writer.go`.

````text
// Copyright 2017 Google LLC. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-d9a162759d7e

- `Go standard library go1.27.5`: `src/crypto/cipher/ofb.go`.
- `Go standard library go1.27.5`: `src/crypto/crypto.go`.
- `Go standard library go1.27.5`: `src/crypto/des/block.go`.
- `Go standard library go1.27.5`: `src/crypto/des/cipher.go`.
- `Go standard library go1.27.5`: `src/crypto/dsa/dsa.go`.
- `Go standard library go1.27.5`: `src/crypto/ecdsa/ecdsa.go`.
- `Go standard library go1.27.5`: `src/crypto/rand/util.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/cert_pool.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/pkcs1.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/pkcs8.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/pkix/pkix.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/root_unix.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/verify.go`.
- `Go standard library go1.27.5`: `src/database/sql/convert.go`.
- `Go standard library go1.27.5`: `src/database/sql/driver/driver.go`.
- `Go standard library go1.27.5`: `src/database/sql/driver/types.go`.
- `Go standard library go1.27.5`: `src/database/sql/sql.go`.
- `Go standard library go1.27.5`: `src/encoding/base32/base32.go`.
- `Go standard library go1.27.5`: `src/encoding/binary/varint.go`.
- `Go standard library go1.27.5`: `src/encoding/csv/reader.go`.
- `Go standard library go1.27.5`: `src/encoding/csv/writer.go`.
- `Go standard library go1.27.5`: `src/encoding/xml/marshal.go`.
- `Go standard library go1.27.5`: `src/encoding/xml/typeinfo.go`.
- `Go standard library go1.27.5`: `src/errors/errors.go`.
- `Go standard library go1.27.5`: `src/go/ast/import.go`.
- `Go standard library go1.27.5`: `src/go/ast/resolve.go`.
- `Go standard library go1.27.5`: `src/go/doc/example.go`.
- `Go standard library go1.27.5`: `src/go/doc/exports.go`.
- `Go standard library go1.27.5`: `src/go/token/serialize.go`.
- `Go standard library go1.27.5`: `src/hash/crc32/crc32_amd64.go`.
- `Go standard library go1.27.5`: `src/hash/crc32/crc32_amd64.s`.
- `Go standard library go1.27.5`: `src/hash/crc32/crc32_generic.go`.
- `Go standard library go1.27.5`: `src/hash/fnv/fnv.go`.
- `Go standard library go1.27.5`: `src/internal/poll/sockopt_linux.go`.
- `Go standard library go1.27.5`: `src/internal/poll/sockoptip.go`.
- `Go standard library go1.27.5`: `src/math/sin.go`.
- `Go standard library go1.27.5`: `src/math/tan.go`.
- `Go standard library go1.27.5`: `src/mime/multipart/formdata.go`.
- `Go standard library go1.27.5`: `src/mime/multipart/writer.go`.
- `Go standard library go1.27.5`: `src/net/cgo_stub.go`.
- `Go standard library go1.27.5`: `src/net/file_unix.go`.
- `Go standard library go1.27.5`: `src/net/http/doc.go`.
- `Go standard library go1.27.5`: `src/net/http/filetransport.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/sniff.go`.
- `Go standard library go1.27.5`: `src/net/http/jar.go`.
- `Go standard library go1.27.5`: `src/net/http/sniff.go`.
- `Go standard library go1.27.5`: `src/net/http/transport.go`.
- `Go standard library go1.27.5`: `src/net/interface.go`.
- `Go standard library go1.27.5`: `src/net/interface_linux.go`.
- `Go standard library go1.27.5`: `src/net/lookup_unix.go`.
- `Go standard library go1.27.5`: `src/net/mac.go`.
- `Go standard library go1.27.5`: `src/net/sendfile.go`.
- `Go standard library go1.27.5`: `src/net/sockopt_linux.go`.
- `Go standard library go1.27.5`: `src/net/sockoptip4_linux.go`.
- `Go standard library go1.27.5`: `src/net/sockoptip6_posix.go`.
- `Go standard library go1.27.5`: `src/os/path_unix.go`.
- `Go standard library go1.27.5`: `src/os/user/lookup.go`.
- `Go standard library go1.27.5`: `src/os/user/lookup_stubs.go`.
- `Go standard library go1.27.5`: `src/os/user/user.go`.
- `Go standard library go1.27.5`: `src/regexp/exec.go`.
- `Go standard library go1.27.5`: `src/regexp/syntax/compile.go`.
- `Go standard library go1.27.5`: `src/regexp/syntax/parse.go`.
- `Go standard library go1.27.5`: `src/regexp/syntax/prog.go`.
- `Go standard library go1.27.5`: `src/regexp/syntax/regexp.go`.
- `Go standard library go1.27.5`: `src/regexp/syntax/simplify.go`.
- `Go standard library go1.27.5`: `src/runtime/cgocallback.go`.
- `Go standard library go1.27.5`: `src/runtime/cpuprof.go`.
- `Go standard library go1.27.5`: `src/runtime/debug/stack.go`.
- `Go standard library go1.27.5`: `src/runtime/lock_futex.go`.
- `Go standard library go1.27.5`: `src/strings/replace.go`.
- `Go standard library go1.27.5`: `src/sync/atomic/asm.s`.
- `Go standard library go1.27.5`: `src/sync/atomic/doc.go`.
- `Go standard library go1.27.5`: `src/sync/cond.go`.
- `Go standard library go1.27.5`: `src/sync/waitgroup.go`.
- `Go standard library go1.27.5`: `src/syscall/exec_linux.go`.
- `Go standard library go1.27.5`: `src/syscall/lsf_linux.go`.
- `Go standard library go1.27.5`: `src/syscall/netlink_linux.go`.
- `Go standard library go1.27.5`: `src/syscall/sockcmsg_linux.go`.
- `Go standard library go1.27.5`: `src/syscall/sockcmsg_unix.go`.
- `Go standard library go1.27.5`: `src/time/sys_unix.go`.
- `Go standard library go1.27.5`: `src/time/zoneinfo.go`.
- `Go standard library go1.27.5`: `src/unicode/graphic.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/norm/composition.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/norm/forminfo.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/norm/input.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/norm/iter.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/norm/normalize.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/norm/readwriter.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/norm/trie.go`.
- `github.com/evanphx/json-patch/v5 v5.9.0`: `internal/json/tags.go`.
- `golang.org/x/sys v0.48.0`: `unix/sockcmsg_linux.go`.
- `golang.org/x/sys v0.48.0`: `unix/sockcmsg_unix.go`.
- `golang.org/x/term v0.46.0`: `terminal.go`.
- `golang.org/x/text v0.42.0`: `unicode/norm/composition.go`.
- `golang.org/x/text v0.42.0`: `unicode/norm/forminfo.go`.
- `golang.org/x/text v0.42.0`: `unicode/norm/input.go`.
- `golang.org/x/text v0.42.0`: `unicode/norm/iter.go`.
- `golang.org/x/text v0.42.0`: `unicode/norm/normalize.go`.
- `golang.org/x/text v0.42.0`: `unicode/norm/readwriter.go`.
- `golang.org/x/text v0.42.0`: `unicode/norm/trie.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/tags.go`.

````text
// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-da1affabf6ba

- `sigs.k8s.io/structured-merge-diff/v4 v4.4.1`: `typed/remove.go`.

````text
/*
Copyright 2019 The Kubernetes Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-dab7919b37b7

- `github.com/gogo/protobuf v1.3.2`: `proto/clone.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/equal.go`.

````text
// Go support for Protocol Buffers - Google's data interchange format
//
// Copyright 2011 The Go Authors.  All rights reserved.
// https://github.com/golang/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google Inc. nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-dcc8f4ce6b5b

- `github.com/prometheus/procfs v0.12.0`: `doc.go`.

````text
// Copyright 2014 Prometheus Team
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-e1a70b7abe87

- `Go standard library go1.27.5`: `src/compress/flate/deflatefast.go`.
- `Go standard library go1.27.5`: `src/compress/flate/dict_decoder.go`.
- `Go standard library go1.27.5`: `src/crypto/ed25519/ed25519.go`.
- `Go standard library go1.27.5`: `src/crypto/sha1/sha1block_amd64.go`.
- `Go standard library go1.27.5`: `src/database/sql/ctxutil.go`.
- `Go standard library go1.27.5`: `src/internal/nettrace/nettrace.go`.
- `Go standard library go1.27.5`: `src/internal/poll/writev.go`.
- `Go standard library go1.27.5`: `src/internal/reflectlite/swapper.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/sys/intrinsics.go`.
- `Go standard library go1.27.5`: `src/math/big/prime.go`.
- `Go standard library go1.27.5`: `src/net/http/http.go`.
- `Go standard library go1.27.5`: `src/net/http/httptrace/trace.go`.
- `Go standard library go1.27.5`: `src/net/port.go`.
- `Go standard library go1.27.5`: `src/net/writev_unix.go`.
- `Go standard library go1.27.5`: `src/os/dir.go`.
- `Go standard library go1.27.5`: `src/os/executable.go`.
- `Go standard library go1.27.5`: `src/os/executable_procfs.go`.
- `Go standard library go1.27.5`: `src/os/stat_unix.go`.
- `Go standard library go1.27.5`: `src/os/user/lookup_unix.go`.
- `Go standard library go1.27.5`: `src/os/wait_waitid.go`.
- `Go standard library go1.27.5`: `src/reflect/swapper.go`.
- `Go standard library go1.27.5`: `src/runtime/cgo_sigaction.go`.
- `Go standard library go1.27.5`: `src/runtime/plugin.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/label.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/proto.go`.
- `Go standard library go1.27.5`: `src/runtime/pprof/protomem.go`.
- `Go standard library go1.27.5`: `src/runtime/utf8.go`.
- `Go standard library go1.27.5`: `src/syscall/setuidgid_linux.go`.
- `Go standard library go1.27.5`: `src/syscall/timestruct.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/chacha20/chacha_generic.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/chacha20poly1305/chacha20poly1305.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/chacha20poly1305/chacha20poly1305_amd64.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/chacha20poly1305/chacha20poly1305_generic.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/http/httpguts/httplex.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/idna/idna.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/idna/punycode.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/net/idna/trie.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/secure/bidirule/bidirule.go`.
- `Go standard library go1.27.5`: `src/vendor/golang.org/x/text/unicode/bidi/prop.go`.
- `github.com/evanphx/json-patch/v5 v5.9.0`: `internal/json/tables.go`.
- `github.com/golang/protobuf v1.5.4`: `ptypes/any.go`.
- `github.com/golang/protobuf v1.5.4`: `ptypes/doc.go`.
- `github.com/golang/protobuf v1.5.4`: `ptypes/duration.go`.
- `github.com/golang/protobuf v1.5.4`: `ptypes/timestamp.go`.
- `golang.org/x/net v0.60.0`: `http/httpguts/httplex.go`.
- `golang.org/x/net v0.60.0`: `idna/idna.go`.
- `golang.org/x/net v0.60.0`: `idna/punycode.go`.
- `golang.org/x/net v0.60.0`: `idna/trie.go`.
- `golang.org/x/sys v0.48.0`: `unix/bluetooth_linux.go`.
- `golang.org/x/sys v0.48.0`: `unix/syscall_linux_amd64_gc.go`.
- `golang.org/x/sys v0.48.0`: `unix/syscall_unix_gc.go`.
- `golang.org/x/text v0.42.0`: `secure/bidirule/bidirule.go`.
- `golang.org/x/text v0.42.0`: `unicode/bidi/prop.go`.
- `sigs.k8s.io/json v0.0.0-20221116044647-bc3834ca7abd`: `internal/golang/encoding/json/tables.go`.

````text
// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-e3b099b2749f

- `github.com/google/uuid v1.3.0`: `node_net.go`.

````text
// Copyright 2017 Google Inc.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-e8efd26f0efc

- `k8s.io/api v0.30.1`: `admission/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `admission/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `admission/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `admissionregistration/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `apps/v1/doc.go`.
- `k8s.io/api v0.30.1`: `apps/v1/register.go`.
- `k8s.io/api v0.30.1`: `apps/v1/types.go`.
- `k8s.io/api v0.30.1`: `apps/v1beta2/types.go`.
- `k8s.io/api v0.30.1`: `authentication/v1/doc.go`.
- `k8s.io/api v0.30.1`: `authentication/v1/register.go`.
- `k8s.io/api v0.30.1`: `authentication/v1/types.go`.
- `k8s.io/api v0.30.1`: `authorization/v1/doc.go`.
- `k8s.io/api v0.30.1`: `authorization/v1/register.go`.
- `k8s.io/api v0.30.1`: `authorization/v1/types.go`.
- `k8s.io/api v0.30.1`: `batch/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `batch/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `batch/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `certificates/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `core/v1/annotation_key_constants.go`.
- `k8s.io/api v0.30.1`: `core/v1/objectreference.go`.
- `k8s.io/api v0.30.1`: `core/v1/resource.go`.
- `k8s.io/api v0.30.1`: `core/v1/taint.go`.
- `k8s.io/api v0.30.1`: `core/v1/toleration.go`.
- `k8s.io/api v0.30.1`: `events/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `events/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `events/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `networking/v1/doc.go`.
- `k8s.io/api v0.30.1`: `networking/v1/register.go`.
- `k8s.io/api v0.30.1`: `networking/v1/types.go`.
- `k8s.io/api v0.30.1`: `rbac/v1/doc.go`.
- `k8s.io/api v0.30.1`: `rbac/v1/register.go`.
- `k8s.io/api v0.30.1`: `rbac/v1/types.go`.
- `k8s.io/api v0.30.1`: `rbac/v1beta1/doc.go`.
- `k8s.io/api v0.30.1`: `rbac/v1beta1/register.go`.
- `k8s.io/api v0.30.1`: `rbac/v1beta1/types.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `scheduling/v1alpha1/types.go`.
- `k8s.io/api v0.30.1`: `storage/v1/doc.go`.
- `k8s.io/api v0.30.1`: `storage/v1/register.go`.
- `k8s.io/api v0.30.1`: `storage/v1/types.go`.
- `k8s.io/api v0.30.1`: `storage/v1alpha1/doc.go`.
- `k8s.io/api v0.30.1`: `storage/v1alpha1/register.go`.
- `k8s.io/api v0.30.1`: `storage/v1alpha1/types.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/deepcopy.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/doc.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/helpers.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/register.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/types.go`.
- `k8s.io/apiextensions-apiserver v0.30.1`: `pkg/apis/apiextensions/types_jsonschema.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/meta/lazy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/api/validation/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/internalversion/register.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/internalversion/scheme/register.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/internalversion/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1/controller_ref.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/conversion.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/deepcopy.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/doc.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/register.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/apis/meta/v1beta1/types.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/runtime/converter.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/mergepatch/errors.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/mergepatch/util.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/strategicpatch/errors.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/strategicpatch/meta.go`.
- `k8s.io/apimachinery v0.30.1`: `pkg/util/strategicpatch/types.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/import.go`.
- `k8s.io/client-go v0.30.1`: `kubernetes/typed/certificates/v1beta1/certificatesigningrequest_expansion.go`.
- `k8s.io/client-go v0.30.1`: `openapi/client.go`.
- `k8s.io/client-go v0.30.1`: `openapi/groupversion.go`.
- `k8s.io/client-go v0.30.1`: `pkg/apis/clientauthentication/install/install.go`.
- `k8s.io/client-go v0.30.1`: `restmapper/category_expansion.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/heap.go`.
- `k8s.io/client-go v0.30.1`: `tools/cache/mutation_cache.go`.
- `k8s.io/client-go v0.30.1`: `tools/clientcmd/flag.go`.
- `k8s.io/client-go v0.30.1`: `tools/pager/pager.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/schemaconv/smd.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/util/proto/doc.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/util/proto/document.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/util/proto/openapi.go`.
- `k8s.io/utils v0.0.0-20230726121419-3b25d923346b`: `buffer/ring_growing.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/config/config.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/client/config/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/manager/signals/doc.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/manager/signals/signal.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/manager/signals/signal_posix.go`.

````text
/*
Copyright 2017 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-e916dbf17303

- `github.com/prometheus/client_golang v1.16.0`: `prometheus/promhttp/option.go`.
- `github.com/prometheus/client_golang v1.16.0`: `prometheus/vnext.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_interrupts.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_netstat.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_snmp.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_snmp6.go`.
- `github.com/prometheus/procfs v0.12.0`: `proc_sys.go`.
- `github.com/prometheus/procfs v0.12.0`: `softirqs.go`.
- `github.com/prometheus/procfs v0.12.0`: `thread.go`.

````text
// Copyright 2022 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-eaaaab1018ed

- `go.uber.org/zap v1.26.0`: `array.go`.
- `go.uber.org/zap v1.26.0`: `buffer/buffer.go`.
- `go.uber.org/zap v1.26.0`: `buffer/pool.go`.
- `go.uber.org/zap v1.26.0`: `config.go`.
- `go.uber.org/zap v1.26.0`: `doc.go`.
- `go.uber.org/zap v1.26.0`: `encoder.go`.
- `go.uber.org/zap v1.26.0`: `field.go`.
- `go.uber.org/zap v1.26.0`: `flag.go`.
- `go.uber.org/zap v1.26.0`: `global.go`.
- `go.uber.org/zap v1.26.0`: `http_handler.go`.
- `go.uber.org/zap v1.26.0`: `internal/bufferpool/bufferpool.go`.
- `go.uber.org/zap v1.26.0`: `internal/color/color.go`.
- `go.uber.org/zap v1.26.0`: `internal/exit/exit.go`.
- `go.uber.org/zap v1.26.0`: `level.go`.
- `go.uber.org/zap v1.26.0`: `logger.go`.
- `go.uber.org/zap v1.26.0`: `options.go`.
- `go.uber.org/zap v1.26.0`: `sugar.go`.
- `go.uber.org/zap v1.26.0`: `time.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/console_encoder.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/core.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/doc.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/encoder.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/entry.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/field.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/hook.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/json_encoder.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/level.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/level_strings.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/marshaler.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/memory_encoder.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/reflected_encoder.go`.
- `go.uber.org/zap v1.26.0`: `zapcore/write_syncer.go`.

````text
// Copyright (c) 2016 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
````

### N-ee07fd00b10e

- `github.com/prometheus/procfs v0.12.0`: `net_route.go`.
- `github.com/prometheus/procfs v0.12.0`: `net_wireless.go`.

````text
// Copyright 2023 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
````

### N-f479d9e096ea

- `Go standard library go1.27.5`: `src/crypto/elliptic/params.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/bigmod/nat.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/p224.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/p224_invert.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/p256.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/p256_invert.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/p384.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/p384_invert.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/p521.go`.
- `Go standard library go1.27.5`: `src/crypto/internal/fips140/nistec/fiat/p521_invert.go`.
- `Go standard library go1.27.5`: `src/crypto/x509/parser.go`.
- `Go standard library go1.27.5`: `src/encoding/json/v2/fields.go`.
- `Go standard library go1.27.5`: `src/go/parser/resolver.go`.
- `Go standard library go1.27.5`: `src/internal/abi/abi_test.s`.
- `Go standard library go1.27.5`: `src/internal/goarch/goarch.go`.
- `Go standard library go1.27.5`: `src/internal/godebug/godebug.go`.
- `Go standard library go1.27.5`: `src/internal/goexperiment/flags.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/doc.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/types.go`.
- `Go standard library go1.27.5`: `src/internal/runtime/atomic/types_64bit.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/getrandom.go`.
- `Go standard library go1.27.5`: `src/internal/syscall/unix/net.go`.
- `Go standard library go1.27.5`: `src/maps/maps.go`.
- `Go standard library go1.27.5`: `src/math/dim_asm.go`.
- `Go standard library go1.27.5`: `src/math/exp2_noasm.go`.
- `Go standard library go1.27.5`: `src/math/exp_asm.go`.
- `Go standard library go1.27.5`: `src/math/floor_asm.go`.
- `Go standard library go1.27.5`: `src/math/hypot_asm.go`.
- `Go standard library go1.27.5`: `src/math/log_asm.go`.
- `Go standard library go1.27.5`: `src/math/stubs.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/ascii/print.go`.
- `Go standard library go1.27.5`: `src/net/http/internal/http2/ascii.go`.
- `Go standard library go1.27.5`: `src/net/http/transport_default_other.go`.
- `Go standard library go1.27.5`: `src/net/unixsock_readmsg_cmsg_cloexec.go`.
- `Go standard library go1.27.5`: `src/os/user/listgroups_unix.go`.
- `Go standard library go1.27.5`: `src/reflect/abi.go`.
- `Go standard library go1.27.5`: `src/reflect/float32reg_generic.go`.
- `Go standard library go1.27.5`: `src/reflect/visiblefields.go`.
- `Go standard library go1.27.5`: `src/runtime/asan0.go`.
- `Go standard library go1.27.5`: `src/runtime/asm_amd64.h`.
- `Go standard library go1.27.5`: `src/runtime/mgcpacer.go`.
- `Go standard library go1.27.5`: `src/runtime/time_linux_amd64.s`.
- `Go standard library go1.27.5`: `src/runtime/tls_stub.go`.
- `Go standard library go1.27.5`: `src/slices/slices.go`.
- `Go standard library go1.27.5`: `src/strings/clone.go`.
- `golang.org/x/exp v0.0.0-20220722155223-a9213eeb770e`: `maps/maps.go`.
- `golang.org/x/net v0.60.0`: `http2/ascii.go`.
- `golang.org/x/sys v0.48.0`: `unix/ifreq_linux.go`.
- `golang.org/x/sys v0.48.0`: `unix/ioctl_linux.go`.
- `golang.org/x/sys v0.48.0`: `unix/sysvshm_linux.go`.
- `golang.org/x/sys v0.48.0`: `unix/sysvshm_unix.go`.
- `golang.org/x/term v0.46.0`: `term_unix_other.go`.
- `k8s.io/kube-openapi v0.0.0-20240228011516-70dd3763d340`: `pkg/internal/third_party/go-json-experiment/json/fields.go`.

````text
// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
````

### N-f4a708794a6c

- `github.com/gogo/protobuf v1.3.2`: `proto/pointer_unsafe.go`.

````text
// Go support for Protocol Buffers - Google's data interchange format
//
// Copyright 2012 The Go Authors.  All rights reserved.
// https://github.com/golang/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//     * Neither the name of Google Inc. nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````

### N-fa57f58407b1

- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/decode.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/multi.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/response.go`.
- `sigs.k8s.io/controller-runtime v0.18.4`: `pkg/webhook/admission/webhook.go`.

````text
/*
Copyright 2018 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

   http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
````

### N-fe852b9760fd

- `Go standard library go1.27.5`: `src/vendor/golang.org/x/crypto/chacha20/xor.go`.

````text
// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found src the LICENSE file.
````

### N-fee50b501633

- `github.com/gogo/protobuf v1.3.2`: `proto/custom_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/pointer_unsafe_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/properties_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/table_marshal_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/table_unmarshal_gogo.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/wrappers.go`.
- `github.com/gogo/protobuf v1.3.2`: `proto/wrappers_gogo.go`.

````text
// Protocol Buffers for Go with Gadgets
//
// Copyright (c) 2018, The GoGo Authors. All rights reserved.
// http://github.com/gogo/protobuf
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//     * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//     * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
````
