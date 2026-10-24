# Current Go module and notice inventory

Refreshed 2026-10-24 for the graph after PR #19, with Go **1.27.3** and
`CGO_ENABLED=0 GOOS=linux GOARCH=amd64`. Source-build minimum: Go **1.26**.
Apache-2.0 licensing of this repository is unchanged. Engineers build their own
images; this is not an inventory of a published container image.

This table contains **153 selected dependency modules**. Production
means used by `go list -deps ./cmd`, test means additionally used by repository
tests, and graph only means selected but absent from those package traversals.
A module's selection does not mean its whole source is redistributed. Legal file
links identify exact module archives; paths are inspected from local sources
unless the row explicitly references separately reviewed upstream evidence.
Classifications are build reachability, not legal approvals. Graph/test modules'
legal texts are not all bundled into the production notices.

The [notice bundle](../THIRD_PARTY_NOTICES.md) preserves full named legal files
from production modules and leading attribution/license comments from selected
source files, including Go runtime sources. The generator is conservative about
module-wide documents, but cannot detect every unmarked copied snippet or prove
provenance. Review source-specific exceptions and downstream distribution duties.

The [older report](LICENSE_AUDIT.md) remains a dated historical assessment; its
versions, counts, tool/base-image observations and checks are not current claims.
Current production updates include x/net v0.60.0, x/text v0.42.0, x/sys v0.48.0,
x/term v0.46.0, and Go 1.27.3. The four modules retain Go's BSD-style LICENSE
and PATENTS texts. New/changed source attribution is preserved in the bundle.
No Grafana source/library is linked by the production package traversal.

Reproduce from a clean checkout with the production Go toolchain:

```bash
go mod download all
go mod verify
python3 hack/refresh-notices.py
git diff -- go.mod go.sum THIRD_PARTY_NOTICES.md docs/LICENSE_INVENTORY.md
```

`go mod download all` can add checksum entries; review them separately, do not
commit unrelated dependency changes as part of a notice refresh. The generator
fails if production source directories are missing or replacements need review.
It makes no network requests itself. Missing test/graph source is explicitly
marked uninspected unless separately reviewed evidence is explicitly cited.
Container base-image notices, build-tool licenses,
user-provided configuration and other target platforms require separate review.

| Module | Version | Build scope | Legal files in exact source archive |
| --- | --- | --- | --- |
| `cloud.google.com/go/compute` | `v1.20.1` | graph only | [`LICENSE`](https://proxy.golang.org/cloud.google.com/go/compute/@v/v1.20.1.zip) |
| `cloud.google.com/go/compute/metadata` | `v0.2.3` | graph only | [`LICENSE`](https://proxy.golang.org/cloud.google.com/go/compute/metadata/@v/v0.2.3.zip) |
| `github.com/NYTimes/gziphandler` | `v1.1.1` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/!n!y!times/gziphandler/@v/v1.1.1.zip) |
| `github.com/alecthomas/kingpin/v2` | `v2.3.2` | graph only | [`COPYING`](https://proxy.golang.org/github.com/alecthomas/kingpin/v2/@v/v2.3.2.zip) |
| `github.com/alecthomas/units` | `v0.0.0-20211218093645-b94a6e3cc137` | graph only | [`COPYING`](https://proxy.golang.org/github.com/alecthomas/units/@v/v0.0.0-20211218093645-b94a6e3cc137.zip) |
| `github.com/antlr/antlr4/runtime/Go/antlr/v4` | `v4.0.0-20230305170008-8188dc5388df` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/antlr/antlr4/runtime/!go/antlr/v4/@v/v4.0.0-20230305170008-8188dc5388df.zip) |
| `github.com/armon/go-socks5` | `v0.0.0-20160902184237-e75332964ef5` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/armon/go-socks5/@v/v0.0.0-20160902184237-e75332964ef5.zip) |
| `github.com/asaskevich/govalidator` | `v0.0.0-20190424111038-f61b66f89f4a` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/asaskevich/govalidator/@v/v0.0.0-20190424111038-f61b66f89f4a.zip) |
| `github.com/beorn7/perks` | `v1.0.1` | production | [`LICENSE`](https://proxy.golang.org/github.com/beorn7/perks/@v/v1.0.1.zip) |
| `github.com/blang/semver/v4` | `v4.0.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/blang/semver/v4/@v/v4.0.0.zip) |
| `github.com/cenkalti/backoff/v4` | `v4.2.1` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/cenkalti/backoff/v4/@v/v4.2.1.zip) |
| `github.com/cespare/xxhash/v2` | `v2.2.0` | production | [`LICENSE.txt`](https://proxy.golang.org/github.com/cespare/xxhash/v2/@v/v2.2.0.zip) |
| `github.com/coreos/go-semver` | `v0.3.1` | graph only | [`LICENSE`, `NOTICE`](https://proxy.golang.org/github.com/coreos/go-semver/@v/v0.3.1.zip) |
| `github.com/coreos/go-systemd/v22` | `v22.5.0` | graph only | [`LICENSE`, `NOTICE`](https://proxy.golang.org/github.com/coreos/go-systemd/v22/@v/v22.5.0.zip) |
| `github.com/creack/pty` | `v1.1.9` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/creack/pty/@v/v1.1.9.zip) |
| `github.com/davecgh/go-spew` | `v1.1.1` | production | [`LICENSE`](https://proxy.golang.org/github.com/davecgh/go-spew/@v/v1.1.1.zip) |
| `github.com/dustin/go-humanize` | `v1.0.1` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/dustin/go-humanize/@v/v1.0.1.zip) |
| `github.com/emicklei/go-restful/v3` | `v3.11.0` | production | [`LICENSE`](https://proxy.golang.org/github.com/emicklei/go-restful/v3/@v/v3.11.0.zip) |
| `github.com/evanphx/json-patch` | `v4.12.0+incompatible` | test | [`LICENSE`](https://proxy.golang.org/github.com/evanphx/json-patch/@v/v4.12.0+incompatible.zip) |
| `github.com/evanphx/json-patch/v5` | `v5.9.0` | production | [`LICENSE`](https://proxy.golang.org/github.com/evanphx/json-patch/v5/@v/v5.9.0.zip) |
| `github.com/felixge/httpsnoop` | `v1.0.3` | graph only | [`LICENSE.txt`](https://proxy.golang.org/github.com/felixge/httpsnoop/@v/v1.0.3.zip) |
| `github.com/fsnotify/fsnotify` | `v1.7.0` | production | [`LICENSE`](https://proxy.golang.org/github.com/fsnotify/fsnotify/@v/v1.7.0.zip) |
| `github.com/fxamacker/cbor/v2` | `v2.6.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/fxamacker/cbor/v2/@v/v2.6.0.zip) |
| `github.com/go-kit/log` | `v0.2.1` | graph only | [`LICENSE`, `term/LICENSE`](https://proxy.golang.org/github.com/go-kit/log/@v/v0.2.1.zip) |
| `github.com/go-logfmt/logfmt` | `v0.5.1` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/go-logfmt/logfmt/@v/v0.5.1.zip) |
| `github.com/go-logr/logr` | `v1.4.1` | production | [`LICENSE`](https://proxy.golang.org/github.com/go-logr/logr/@v/v1.4.1.zip) |
| `github.com/go-logr/stdr` | `v1.2.2` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/go-logr/stdr/@v/v1.2.2.zip) |
| `github.com/go-logr/zapr` | `v1.3.0` | production | [`LICENSE`](https://proxy.golang.org/github.com/go-logr/zapr/@v/v1.3.0.zip) |
| `github.com/go-openapi/jsonpointer` | `v0.19.6` | production | [`LICENSE`](https://proxy.golang.org/github.com/go-openapi/jsonpointer/@v/v0.19.6.zip) |
| `github.com/go-openapi/jsonreference` | `v0.20.2` | production | [`LICENSE`](https://proxy.golang.org/github.com/go-openapi/jsonreference/@v/v0.20.2.zip) |
| `github.com/go-openapi/swag` | `v0.22.3` | production | [`LICENSE`](https://proxy.golang.org/github.com/go-openapi/swag/@v/v0.22.3.zip) |
| `github.com/go-task/slim-sprig` | `v0.0.0-20230315185526-52ccab3ef572` | graph only | [`LICENSE.txt`](https://proxy.golang.org/github.com/go-task/slim-sprig/@v/v0.0.0-20230315185526-52ccab3ef572.zip) |
| `github.com/gogo/protobuf` | `v1.3.2` | production | [`LICENSE`](https://proxy.golang.org/github.com/gogo/protobuf/@v/v1.3.2.zip) |
| `github.com/golang-jwt/jwt/v4` | `v4.5.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/golang-jwt/jwt/v4/@v/v4.5.0.zip) |
| `github.com/golang/groupcache` | `v0.0.0-20210331224755-41bb18bfe9da` | production | [`LICENSE`](https://proxy.golang.org/github.com/golang/groupcache/@v/v0.0.0-20210331224755-41bb18bfe9da.zip) |
| `github.com/golang/protobuf` | `v1.5.4` | production | [`LICENSE`](https://proxy.golang.org/github.com/golang/protobuf/@v/v1.5.4.zip) |
| `github.com/google/btree` | `v1.0.1` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/google/btree/@v/v1.0.1.zip) |
| `github.com/google/cel-go` | `v0.17.8` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/google/cel-go/@v/v0.17.8.zip) |
| `github.com/google/gnostic-models` | `v0.6.8` | production | [`LICENSE`](https://proxy.golang.org/github.com/google/gnostic-models/@v/v0.6.8.zip) |
| `github.com/google/go-cmp` | `v0.6.0` | production | [`LICENSE`](https://proxy.golang.org/github.com/google/go-cmp/@v/v0.6.0.zip) |
| `github.com/google/gofuzz` | `v1.2.0` | production | [`LICENSE`](https://proxy.golang.org/github.com/google/gofuzz/@v/v1.2.0.zip) |
| `github.com/google/pprof` | `v0.0.0-20210720184732-4bb14d4b1be1` | graph only | [`LICENSE`, `third_party/d3/LICENSE`, `third_party/d3flamegraph/LICENSE`, `third_party/svgpan/LICENSE`](https://proxy.golang.org/github.com/google/pprof/@v/v0.0.0-20210720184732-4bb14d4b1be1.zip) |
| `github.com/google/uuid` | `v1.3.0` | production | [`LICENSE`](https://proxy.golang.org/github.com/google/uuid/@v/v1.3.0.zip) |
| `github.com/gorilla/websocket` | `v1.5.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/gorilla/websocket/@v/v1.5.0.zip) |
| `github.com/gregjones/httpcache` | `v0.0.0-20180305231024-9cad4c3443a7` | graph only | [`LICENSE.txt`](https://proxy.golang.org/github.com/gregjones/httpcache/@v/v0.0.0-20180305231024-9cad4c3443a7.zip) |
| `github.com/grpc-ecosystem/go-grpc-middleware` | `v1.3.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/grpc-ecosystem/go-grpc-middleware/@v/v1.3.0.zip) |
| `github.com/grpc-ecosystem/go-grpc-prometheus` | `v1.2.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/grpc-ecosystem/go-grpc-prometheus/@v/v1.2.0.zip) |
| `github.com/grpc-ecosystem/grpc-gateway` | `v1.16.0` | graph only | [`LICENSE.txt`, `internal/casing/LICENSE.md`, `third_party/googleapis/LICENSE`](https://proxy.golang.org/github.com/grpc-ecosystem/grpc-gateway/@v/v1.16.0.zip) |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | `v2.16.0` | graph only | [`LICENSE.txt`, `internal/casing/LICENSE.md`](https://proxy.golang.org/github.com/grpc-ecosystem/grpc-gateway/v2/@v/v2.16.0.zip) |
| `github.com/imdario/mergo` | `v0.3.6` | production | [`LICENSE`](https://proxy.golang.org/github.com/imdario/mergo/@v/v0.3.6.zip) |
| `github.com/inconshreveable/mousetrap` | `v1.1.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/inconshreveable/mousetrap/@v/v1.1.0.zip) |
| `github.com/jessevdk/go-flags` | `v1.4.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/jessevdk/go-flags/@v/v1.4.0.zip) |
| `github.com/jonboulle/clockwork` | `v0.2.2` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/jonboulle/clockwork/@v/v0.2.2.zip) |
| `github.com/josharian/intern` | `v1.0.0` | production | [`license.md`](https://proxy.golang.org/github.com/josharian/intern/@v/v1.0.0.zip) |
| `github.com/jpillora/backoff` | `v1.0.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/jpillora/backoff/@v/v1.0.0.zip) |
| `github.com/json-iterator/go` | `v1.1.12` | production | [`LICENSE`](https://proxy.golang.org/github.com/json-iterator/go/@v/v1.1.12.zip) |
| `github.com/julienschmidt/httprouter` | `v1.3.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/julienschmidt/httprouter/@v/v1.3.0.zip) |
| `github.com/kisielk/errcheck` | `v1.5.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/kisielk/errcheck/@v/v1.5.0.zip) |
| `github.com/kisielk/gotool` | `v1.0.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/kisielk/gotool/@v/v1.0.0.zip) |
| `github.com/kr/pretty` | `v0.3.1` | graph only | [`License`](https://proxy.golang.org/github.com/kr/pretty/@v/v0.3.1.zip) |
| `github.com/kr/pty` | `v1.1.1` | graph only | [`License`](https://proxy.golang.org/github.com/kr/pty/@v/v1.1.1.zip) |
| `github.com/kr/text` | `v0.2.0` | graph only | [`License`](https://proxy.golang.org/github.com/kr/text/@v/v0.2.0.zip) |
| `github.com/mailru/easyjson` | `v0.7.7` | production | [`LICENSE`](https://proxy.golang.org/github.com/mailru/easyjson/@v/v0.7.7.zip) |
| `github.com/matttproud/golang_protobuf_extensions` | `v1.0.4` | production | [`LICENSE`, `NOTICE`](https://proxy.golang.org/github.com/matttproud/golang_protobuf_extensions/@v/v1.0.4.zip) |
| `github.com/moby/spdystream` | `v0.2.0` | graph only | [`LICENSE`, `NOTICE`](https://proxy.golang.org/github.com/moby/spdystream/@v/v0.2.0.zip) |
| `github.com/modern-go/concurrent` | `v0.0.0-20180306012644-bacd9c7ef1dd` | production | [`LICENSE`](https://proxy.golang.org/github.com/modern-go/concurrent/@v/v0.0.0-20180306012644-bacd9c7ef1dd.zip) |
| `github.com/modern-go/reflect2` | `v1.0.2` | production | [`LICENSE`](https://proxy.golang.org/github.com/modern-go/reflect2/@v/v1.0.2.zip) |
| `github.com/munnerz/goautoneg` | `v0.0.0-20191010083416-a7dc8b61c822` | production | [`LICENSE`](https://proxy.golang.org/github.com/munnerz/goautoneg/@v/v0.0.0-20191010083416-a7dc8b61c822.zip) |
| `github.com/mwitkow/go-conntrack` | `v0.0.0-20190716064945-2f068394615f` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/mwitkow/go-conntrack/@v/v0.0.0-20190716064945-2f068394615f.zip) |
| `github.com/mxk/go-flowrate` | `v0.0.0-20140419014527-cca7078d478f` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/mxk/go-flowrate/@v/v0.0.0-20140419014527-cca7078d478f.zip) |
| `github.com/onsi/ginkgo/v2` | `v2.17.1` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/onsi/ginkgo/v2/@v/v2.17.1.zip) |
| `github.com/onsi/gomega` | `v1.32.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/onsi/gomega/@v/v1.32.0.zip) |
| `github.com/peterbourgon/diskv` | `v2.0.1+incompatible` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/peterbourgon/diskv/@v/v2.0.1+incompatible.zip) |
| `github.com/pkg/errors` | `v0.9.1` | production | [`LICENSE`](https://proxy.golang.org/github.com/pkg/errors/@v/v0.9.1.zip) |
| `github.com/pmezard/go-difflib` | `v1.0.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/pmezard/go-difflib/@v/v1.0.0.zip) |
| `github.com/prometheus/client_golang` | `v1.16.0` | production | [`LICENSE`, `NOTICE`](https://proxy.golang.org/github.com/prometheus/client_golang/@v/v1.16.0.zip) |
| `github.com/prometheus/client_model` | `v0.4.0` | production | [`LICENSE`, `NOTICE`](https://proxy.golang.org/github.com/prometheus/client_model/@v/v0.4.0.zip) |
| `github.com/prometheus/common` | `v0.44.0` | production | [`LICENSE`, `NOTICE`](https://proxy.golang.org/github.com/prometheus/common/@v/v0.44.0.zip) |
| `github.com/prometheus/procfs` | `v0.12.0` | production | [`LICENSE`, `NOTICE`](https://proxy.golang.org/github.com/prometheus/procfs/@v/v0.12.0.zip) |
| `github.com/rogpeppe/go-internal` | `v1.10.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/rogpeppe/go-internal/@v/v1.10.0.zip) |
| `github.com/sirupsen/logrus` | `v1.9.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/sirupsen/logrus/@v/v1.9.0.zip) |
| `github.com/soheilhy/cmux` | `v0.1.5` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/soheilhy/cmux/@v/v0.1.5.zip) |
| `github.com/spf13/cobra` | `v1.7.0` | graph only | [`LICENSE.txt`](https://proxy.golang.org/github.com/spf13/cobra/@v/v1.7.0.zip) |
| `github.com/spf13/pflag` | `v1.0.5` | production | [`LICENSE`](https://proxy.golang.org/github.com/spf13/pflag/@v/v1.0.5.zip) |
| `github.com/stoewer/go-strcase` | `v1.2.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/stoewer/go-strcase/@v/v1.2.0.zip) |
| `github.com/stretchr/objx` | `v0.5.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/stretchr/objx/@v/v0.5.0.zip) |
| `github.com/stretchr/testify` | `v1.8.4` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/stretchr/testify/@v/v1.8.4.zip) |
| `github.com/tmc/grpc-websocket-proxy` | `v0.0.0-20220101234140-673ab2c3ae75` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/tmc/grpc-websocket-proxy/@v/v0.0.0-20220101234140-673ab2c3ae75.zip) |
| `github.com/x448/float16` | `v0.8.4` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/x448/float16/@v/v0.8.4.zip) |
| `github.com/xhit/go-str2duration/v2` | `v2.1.0` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/xhit/go-str2duration/v2/@v/v2.1.0.zip) |
| `github.com/xiang90/probing` | `v0.0.0-20190116061207-43a291ad63a2` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/xiang90/probing/@v/v0.0.0-20190116061207-43a291ad63a2.zip) |
| `github.com/yuin/goldmark` | `v1.2.1` | graph only | [`LICENSE`](https://proxy.golang.org/github.com/yuin/goldmark/@v/v1.2.1.zip) |
| `go.etcd.io/bbolt` | `v1.3.8` | graph only | [`LICENSE`](https://proxy.golang.org/go.etcd.io/bbolt/@v/v1.3.8.zip) |
| `go.etcd.io/etcd/api/v3` | `v3.5.10` | graph only | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/api/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/client/pkg/v3` | `v3.5.10` | graph only | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/client/pkg/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/client/v2` | `v2.305.10` | graph only | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/client/v2/@v/v2.305.10.zip) |
| `go.etcd.io/etcd/client/v3` | `v3.5.10` | graph only | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/client/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/pkg/v3` | `v3.5.10` | graph only | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/pkg/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/raft/v3` | `v3.5.10` | graph only | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/raft/v3/@v/v3.5.10.zip) |
| `go.etcd.io/etcd/server/v3` | `v3.5.10` | graph only | [`LICENSE`](https://proxy.golang.org/go.etcd.io/etcd/server/v3/@v/v3.5.10.zip) |
| `go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc` | `v0.42.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc/@v/v0.42.0.zip) |
| `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` | `v0.44.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp/@v/v0.44.0.zip) |
| `go.opentelemetry.io/otel` | `v1.19.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/exporters/otlp/otlptrace` | `v1.19.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/exporters/otlp/otlptrace/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc` | `v1.19.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/metric` | `v1.19.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/metric/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/sdk` | `v1.19.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/sdk/@v/v1.19.0.zip) |
| `go.opentelemetry.io/otel/trace` | `v1.19.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/otel/trace/@v/v1.19.0.zip) |
| `go.opentelemetry.io/proto/otlp` | `v1.0.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.opentelemetry.io/proto/otlp/@v/v1.0.0.zip) |
| `go.uber.org/goleak` | `v1.3.0` | graph only | [`LICENSE`](https://proxy.golang.org/go.uber.org/goleak/@v/v1.3.0.zip) |
| `go.uber.org/multierr` | `v1.11.0` | production | [`LICENSE.txt`](https://proxy.golang.org/go.uber.org/multierr/@v/v1.11.0.zip) |
| `go.uber.org/zap` | `v1.26.0` | production | [`LICENSE.txt`](https://proxy.golang.org/go.uber.org/zap/@v/v1.26.0.zip) |
| `golang.org/x/crypto` | `v0.57.0` | graph only | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/crypto/@v/v0.57.0.zip) |
| `golang.org/x/exp` | `v0.0.0-20220722155223-a9213eeb770e` | production | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/exp/@v/v0.0.0-20220722155223-a9213eeb770e.zip) |
| `golang.org/x/mod` | `v0.41.0` | graph only | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/mod/@v/v0.41.0.zip) |
| `golang.org/x/net` | `v0.60.0` | production | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/net/@v/v0.60.0.zip) |
| `golang.org/x/oauth2` | `v0.12.0` | production | [`LICENSE`](https://proxy.golang.org/golang.org/x/oauth2/@v/v0.12.0.zip) |
| `golang.org/x/sync` | `v0.23.0` | graph only | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/sync/@v/v0.23.0.zip) |
| `golang.org/x/sys` | `v0.48.0` | production | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/sys/@v/v0.48.0.zip) |
| `golang.org/x/term` | `v0.46.0` | production | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/term/@v/v0.46.0.zip) |
| `golang.org/x/text` | `v0.42.0` | production | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/text/@v/v0.42.0.zip) |
| `golang.org/x/time` | `v0.3.0` | production | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/time/@v/v0.3.0.zip) |
| `golang.org/x/tools` | `v0.49.0` | graph only | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/tools/@v/v0.49.0.zip) |
| `golang.org/x/xerrors` | `v0.0.0-20220907171357-04be3eba64a2` | graph only | [`LICENSE`, `PATENTS`](https://proxy.golang.org/golang.org/x/xerrors/@v/v0.0.0-20220907171357-04be3eba64a2.zip) |
| `gomodules.xyz/jsonpatch/v2` | `v2.4.0` | production | [`LICENSE`](https://proxy.golang.org/gomodules.xyz/jsonpatch/v2/@v/v2.4.0.zip) |
| `google.golang.org/appengine` | `v1.6.7` | graph only | [`LICENSE`](https://proxy.golang.org/google.golang.org/appengine/@v/v1.6.7.zip) |
| `google.golang.org/genproto` | `v0.0.0-20230803162519-f966b187b2e5` | graph only | [`LICENSE`](https://proxy.golang.org/google.golang.org/genproto/@v/v0.0.0-20230803162519-f966b187b2e5.zip) |
| `google.golang.org/genproto/googleapis/api` | `v0.0.0-20230726155614-23370e0ffb3e` | graph only | [`LICENSE`](https://proxy.golang.org/google.golang.org/genproto/googleapis/api/@v/v0.0.0-20230726155614-23370e0ffb3e.zip) |
| `google.golang.org/genproto/googleapis/rpc` | `v0.0.0-20230822172742-b8732ec3820d` | graph only | [`LICENSE`](https://proxy.golang.org/google.golang.org/genproto/googleapis/rpc/@v/v0.0.0-20230822172742-b8732ec3820d.zip) |
| `google.golang.org/grpc` | `v1.58.3` | graph only | [Apache-2.0 LICENSE and NOTICE verified upstream](#grpc-v1583-upstream-evidence); module archive not inspected locally |
| `google.golang.org/protobuf` | `v1.33.0` | production | [`LICENSE`, `PATENTS`](https://proxy.golang.org/google.golang.org/protobuf/@v/v1.33.0.zip) |
| `gopkg.in/check.v1` | `v1.0.0-20201130134442-10cb98267c6c` | graph only | [`LICENSE`](https://proxy.golang.org/gopkg.in/check.v1/@v/v1.0.0-20201130134442-10cb98267c6c.zip) |
| `gopkg.in/inf.v0` | `v0.9.1` | production | [`LICENSE`](https://proxy.golang.org/gopkg.in/inf.v0/@v/v0.9.1.zip) |
| `gopkg.in/natefinch/lumberjack.v2` | `v2.2.1` | graph only | [`LICENSE`](https://proxy.golang.org/gopkg.in/natefinch/lumberjack.v2/@v/v2.2.1.zip) |
| `gopkg.in/yaml.v2` | `v2.4.0` | production | [`LICENSE`, `LICENSE.libyaml`, `NOTICE`](https://proxy.golang.org/gopkg.in/yaml.v2/@v/v2.4.0.zip) |
| `gopkg.in/yaml.v3` | `v3.0.1` | production | [`LICENSE`, `NOTICE`](https://proxy.golang.org/gopkg.in/yaml.v3/@v/v3.0.1.zip) |
| `k8s.io/api` | `v0.30.1` | production | [`LICENSE`](https://proxy.golang.org/k8s.io/api/@v/v0.30.1.zip) |
| `k8s.io/apiextensions-apiserver` | `v0.30.1` | production | [`LICENSE`](https://proxy.golang.org/k8s.io/apiextensions-apiserver/@v/v0.30.1.zip) |
| `k8s.io/apimachinery` | `v0.30.1` | production | [`LICENSE`, `third_party/forked/golang/LICENSE`, `third_party/forked/golang/PATENTS`](https://proxy.golang.org/k8s.io/apimachinery/@v/v0.30.1.zip) |
| `k8s.io/apiserver` | `v0.30.1` | graph only | [`LICENSE`](https://proxy.golang.org/k8s.io/apiserver/@v/v0.30.1.zip) |
| `k8s.io/client-go` | `v0.30.1` | production | [`LICENSE`, `third_party/forked/golang/LICENSE`, `third_party/forked/golang/PATENTS`](https://proxy.golang.org/k8s.io/client-go/@v/v0.30.1.zip) |
| `k8s.io/code-generator` | `v0.30.1` | graph only | [`LICENSE`, `third_party/forked/golang/LICENSE`, `third_party/forked/golang/PATENTS`](https://proxy.golang.org/k8s.io/code-generator/@v/v0.30.1.zip) |
| `k8s.io/component-base` | `v0.30.1` | graph only | [`LICENSE`](https://proxy.golang.org/k8s.io/component-base/@v/v0.30.1.zip) |
| `k8s.io/gengo/v2` | `v2.0.0-20240228010128-51d4e06bde70` | graph only | [`LICENSE`](https://proxy.golang.org/k8s.io/gengo/v2/@v/v2.0.0-20240228010128-51d4e06bde70.zip) |
| `k8s.io/klog/v2` | `v2.120.1` | production | [`LICENSE`](https://proxy.golang.org/k8s.io/klog/v2/@v/v2.120.1.zip) |
| `k8s.io/kms` | `v0.30.1` | graph only | [`LICENSE`](https://proxy.golang.org/k8s.io/kms/@v/v0.30.1.zip) |
| `k8s.io/kube-openapi` | `v0.0.0-20240228011516-70dd3763d340` | production | [`LICENSE`, `pkg/internal/third_party/go-json-experiment/json/LICENSE`, `pkg/validation/errors/LICENSE`, `pkg/validation/spec/LICENSE`, `pkg/validation/strfmt/LICENSE`, `pkg/validation/validate/LICENSE`](https://proxy.golang.org/k8s.io/kube-openapi/@v/v0.0.0-20240228011516-70dd3763d340.zip) |
| `k8s.io/utils` | `v0.0.0-20230726121419-3b25d923346b` | production | [`LICENSE`, `inotify/LICENSE`, `inotify/PATENTS`, `internal/third_party/forked/golang/LICENSE`, `internal/third_party/forked/golang/PATENTS`, `third_party/forked/golang/LICENSE`, `third_party/forked/golang/PATENTS`](https://proxy.golang.org/k8s.io/utils/@v/v0.0.0-20230726121419-3b25d923346b.zip) |
| `sigs.k8s.io/apiserver-network-proxy/konnectivity-client` | `v0.29.0` | graph only | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/apiserver-network-proxy/konnectivity-client/@v/v0.29.0.zip) |
| `sigs.k8s.io/controller-runtime` | `v0.18.4` | production | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/controller-runtime/@v/v0.18.4.zip) |
| `sigs.k8s.io/json` | `v0.0.0-20221116044647-bc3834ca7abd` | production | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/json/@v/v0.0.0-20221116044647-bc3834ca7abd.zip) |
| `sigs.k8s.io/structured-merge-diff/v4` | `v4.4.1` | production | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/structured-merge-diff/v4/@v/v4.4.1.zip) |
| `sigs.k8s.io/yaml` | `v1.3.0` | production | [`LICENSE`](https://proxy.golang.org/sigs.k8s.io/yaml/@v/v1.3.0.zip) |

## gRPC v1.58.3 upstream evidence

On 2026-10-24 the official `grpc/grpc-go` tag `v1.58.3` resolved to commit
`bf05b9558c16677e362d231120f8213eb276d406`. Its `go.mod` declares
`google.golang.org/grpc`. The complete GitHub tree listing identified `LICENSE`
and `NOTICE.txt` as its named legal documents; both were read at that commit:

- [LICENSE](https://github.com/grpc/grpc-go/blob/bf05b9558c16677e362d231120f8213eb276d406/LICENSE): Apache License 2.0;
  Git blob `d645695673349e3947e8e5ae42332d0ac3164cd7`.
- [NOTICE.txt](https://github.com/grpc/grpc-go/blob/bf05b9558c16677e362d231120f8213eb276d406/NOTICE.txt):
  Copyright 2014 gRPC authors, with Apache-2.0 attribution;
  Git blob `530197749e9d3826690dfcf08f1bff451695f743`.

This verifies those exact upstream legal documents, not every source header or
byte-for-byte equivalence with the Go proxy archive. That archive remains
unavailable locally. This module is graph-only for the recorded build, so its
texts are not added to the production notice bundle. The generator preserves
this reviewed evidence only for this exact module/version; it does not fetch
GitHub or treat the evidence as a substitute for missing production sources.
