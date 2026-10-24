#!/usr/bin/env bash
set -euo pipefail

chart_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
values_file="${chart_dir}/tests/general-folder-dashboards-values.yaml"
rendered="$(helm template grafana-provisioner "${chart_dir}" -f "${values_file}")"

dashboard_document() {
  # Helm puts separators before documents, including no separator after the
  # last document. Match the complete kind/name and flush at EOF too.
  awk -v name="$1" '
    function emit() {
      if (doc ~ /(^|\n)kind: GrafanaDashboard(\n|$)/ &&
          doc ~ ("(^|\n)  name: \"?" name "\"?(\n|$)")) {
        printf "%s", doc
      }
    }
    /^---[[:space:]]*$/ { emit(); doc=""; next }
    { doc=doc $0 ORS }
    END { emit() }
  ' <<<"${rendered}"
}

general_doc="$(dashboard_document general-overview-myorg)"
folder_doc="$(dashboard_document services-overview-myorg)"

if [[ -z "${general_doc}" ]]; then
  echo "General dashboard was not rendered" >&2
  exit 1
fi

if grep -q 'folderRef:' <<<"${general_doc}"; then
  echo "General dashboard unexpectedly contains folderRef" >&2
  exit 1
fi

if ! grep -q 'organizationRef: "myorg"' <<<"${general_doc}"; then
  echo "General dashboard is missing the expected organizationRef" >&2
  exit 1
fi

if [[ -z "${folder_doc}" ]]; then
  echo "Folder dashboard was not rendered" >&2
  exit 1
fi

if ! grep -q 'folderRef: "services-myorg"' <<<"${folder_doc}"; then
  echo "Folder dashboard is missing its expected folderRef" >&2
  exit 1
fi

echo "Helm General-folder dashboard rendering test passed"
