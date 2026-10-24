#!/usr/bin/env bash
# Uses preinstalled local binaries only. Does not download tools or use kubeconfig.
set -euo pipefail
: "${KUBEBUILDER_ASSETS:?Set KUBEBUILDER_ASSETS to a directory containing kube-apiserver and etcd}"
for binary in kube-apiserver etcd; do
  [[ -x "${KUBEBUILDER_ASSETS}/${binary}" ]] || { echo "Missing executable: ${KUBEBUILDER_ASSETS}/${binary}" >&2; exit 1; }
done
root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "${root_dir}"
go test -tags=envtest ./internal/controller -run '^TestRealAPILifecycleAndRBAC$' -count=1 -timeout=3m -v
