#!/usr/bin/env bash
# Run only against a fresh, disposable kind cluster and synthetic Grafana data.
set -euo pipefail

if [[ "${GITHUB_ACTIONS:-}" != "true" && "${E2E_ALLOW_LOCAL:-}" != "1" ]]; then
  echo "For local execution, explicitly set E2E_ALLOW_LOCAL=1." >&2
  exit 1
fi
for tool in docker kind kubectl helm curl jq; do
  command -v "${tool}" >/dev/null || { echo "Missing required tool: ${tool}" >&2; exit 1; }
done

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
work_dir="$(mktemp -d)"
cluster_name="grafana-provisioner-e2e-${RANDOM}"
namespace=grafana-provisioner-e2e
port_forward_pid=""
# Never read or overwrite the caller's kubeconfig or use their active cluster.
export KUBECONFIG="${work_dir}/kubeconfig"

cleanup() {
  result=$?
  trap - EXIT
  if [[ ${result} -ne 0 && -s "${KUBECONFIG}" ]]; then
    kubectl -n "${namespace}" get pods || true
    kubectl -n "${namespace}" get events --sort-by=.lastTimestamp || true
    kubectl -n "${namespace}" get grafanaorganizations,grafanadatasources,grafanadashboardfolders,grafanadashboards -o yaml || true
    kubectl -n "${namespace}" logs deployment/ci-grafana-provisioner --all-containers --tail=200 || true
    kubectl -n "${namespace}" logs deployment/grafana --tail=100 || true
  fi
  if [[ -n "${port_forward_pid}" ]]; then kill "${port_forward_pid}" 2>/dev/null || true; fi
  kind delete cluster --name "${cluster_name}" || true
  rm -rf "${work_dir}"
  exit "${result}"
}
trap cleanup EXIT

kind create cluster --name "${cluster_name}" --kubeconfig "${KUBECONFIG}" \
  --image "${KIND_NODE_IMAGE:-kindest/node:v1.34.11@sha256:44e222ee2132dab25ff87301682f89eb82c7880ea3a1bf543bfe9708fd08d67d}" --wait 120s
docker build -t grafana-provisioner:e2e "${root_dir}"
kind load docker-image grafana-provisioner:e2e --name "${cluster_name}"
kubectl create namespace "${namespace}"
kubectl -n "${namespace}" apply -f "${root_dir}/hack/e2e/grafana.yaml"
kubectl -n "${namespace}" set image deployment/grafana "grafana=${GRAFANA_IMAGE:-grafana/grafana:12.3.6}"
kubectl -n "${namespace}" rollout status deployment/grafana --timeout=180s

kubectl -n "${namespace}" port-forward --address 127.0.0.1 service/grafana 13000:3000 >"${work_dir}/port-forward.log" 2>&1 &
port_forward_pid=$!
for attempt in {1..60}; do
  if curl --fail --silent --connect-timeout 2 --max-time 3 http://127.0.0.1:13000/api/health >/dev/null; then break; fi
  if [[ ${attempt} -eq 60 ]]; then cat "${work_dir}/port-forward.log" >&2; exit 1; fi
  sleep 1
done

kubectl -n "${namespace}" create secret generic ci-datasource \
  --from-literal=username=ci-datasource-user --from-literal=password=synthetic-initial-password

helm install ci "${root_dir}/kubernetes/helm" --namespace "${namespace}" \
  -f "${root_dir}/hack/e2e/values.yaml" --wait --timeout 180s
kubectl wait --for=condition=Established --timeout=60s -f "${root_dir}/config/crd/bases/"

wait_synced() {
  kubectl -n "${namespace}" wait --for=jsonpath='{.status.phase}'=Synced --timeout=180s "$1"
}
for resource in grafanaorganization/ciorg grafanadatasource/prometheus-ciorg \
  grafanadashboardfolder/services-ciorg grafanadashboard/general-overview-ciorg \
  grafanadashboard/services-overview-ciorg; do
  wait_synced "${resource}"
done

org_id="$(kubectl -n "${namespace}" get grafanaorganization ciorg -o jsonpath='{.status.grafanaID}')"
ds_uid="$(kubectl -n "${namespace}" get grafanadatasource prometheus-ciorg -o jsonpath='{.status.grafanaUID}')"
folder_uid="$(kubectl -n "${namespace}" get grafanadashboardfolder services-ciorg -o jsonpath='{.status.grafanaUID}')"
general_uid="$(kubectl -n "${namespace}" get grafanadashboard general-overview-ciorg -o jsonpath='{.status.grafanaUID}')"
dashboard_uid="$(kubectl -n "${namespace}" get grafanadashboard services-overview-ciorg -o jsonpath='{.status.grafanaUID}')"
[[ "${org_id}" =~ ^[1-9][0-9]*$ && -n "${ds_uid}" && -n "${folder_uid}" && -n "${general_uid}" && -n "${dashboard_uid}" ]]

api() {
  curl --fail --silent --show-error --connect-timeout 5 --max-time 15 \
    --user admin:ci-only-password --header "X-Grafana-Org-Id: ${org_id}" "http://127.0.0.1:13000$1"
}
api "/api/orgs/${org_id}" | jq -e '.name == "CIOrg"' >/dev/null
api "/api/datasources/uid/${ds_uid}" | jq -e '.url == "http://initial.invalid" and .type == "prometheus" and .jsonData["managed-by"] == "grafana-provisioner" and .basicAuth and .basicAuthUser == "ci-datasource-user" and .secureJsonFields.basicAuthPassword and (.secureJsonData | not)' >/dev/null
api "/api/dashboards/uid/${general_uid}" | jq -e '.dashboard.title == "General Overview" and (.meta.folderUid // "") == ""' >/dev/null
api "/api/dashboards/uid/${dashboard_uid}" | jq -e --arg folder "${folder_uid}" \
  '.dashboard.title == "Services Overview" and .meta.folderUid == $folder and (.dashboard.tags | index("managed-by:grafana-provisioner")) != null' >/dev/null

# Exercise actual CRD admission, rather than relying solely on Helm lint.
if kubectl -n "${namespace}" patch grafanadatasource prometheus-ciorg --type=merge \
  -p '{"spec":{"access":"invalid"}}' --dry-run=server >"${work_dir}/invalid.log" 2>&1; then
  echo "CRD admitted an invalid datasource access mode" >&2
  exit 1
fi
grep -q 'Unsupported value' "${work_dir}/invalid.log"

wait_updated() {
  local resource=$1 previous_hash=$2
  for attempt in {1..90}; do
    state="$(kubectl -n "${namespace}" get "${resource}" -o json)"
    if jq -e --arg old "${previous_hash}" '.status.phase == "Synced" and .status.lastSyncedHash != null and .status.lastSyncedHash != $old' <<<"${state}" >/dev/null; then return; fi
    sleep 2
  done
  echo "Timed out waiting for update: ${resource}" >&2
  return 1
}
# Rotate the Secret without changing the GrafanaDatasource spec.
old_hash="$(kubectl -n "${namespace}" get grafanadatasource prometheus-ciorg -o jsonpath='{.status.lastSyncedHash}')"
kubectl -n "${namespace}" patch secret ci-datasource --type=merge \
  -p '{"stringData":{"username":"ci-datasource-rotated","password":"synthetic-rotated-password"}}'
wait_updated grafanadatasource/prometheus-ciorg "${old_hash}"
api "/api/datasources/uid/${ds_uid}" | jq -e '.basicAuthUser == "ci-datasource-rotated" and .secureJsonFields.basicAuthPassword and (.secureJsonData | not)' >/dev/null

old_hash="$(kubectl -n "${namespace}" get grafanadatasource prometheus-ciorg -o jsonpath='{.status.lastSyncedHash}')"
kubectl -n "${namespace}" patch grafanadatasource prometheus-ciorg --type=merge -p '{"spec":{"url":"http://updated.invalid"}}'
wait_updated grafanadatasource/prometheus-ciorg "${old_hash}"
api "/api/datasources/uid/${ds_uid}" | jq -e '.url == "http://updated.invalid"' >/dev/null

old_hash="$(kubectl -n "${namespace}" get grafanadashboard services-overview-ciorg -o jsonpath='{.status.lastSyncedHash}')"
kubectl -n "${namespace}" patch grafanadashboard services-overview-ciorg --type=merge -p '{"spec":{"jsonModel":{"panels":[],"schemaVersion":39,"description":"Updated by lifecycle test"}}}'
wait_updated grafanadashboard/services-overview-ciorg "${old_hash}"
api "/api/dashboards/uid/${dashboard_uid}" | jq -e '.dashboard.description == "Updated by lifecycle test"' >/dev/null

expect_absent() {
  local status
  status="$(curl --silent --show-error --connect-timeout 5 --max-time 15 --output "${work_dir}/response.json" \
    --write-out '%{http_code}' --user admin:ci-only-password \
    --header "X-Grafana-Org-Id: ${org_id}" "http://127.0.0.1:13000$1")"
  [[ "${status}" == 404 ]] || { echo "Expected HTTP 404 for $1; received ${status}" >&2; return 1; }
}
# Delete leaves before parents so finalizers retain their required dependencies.
kubectl -n "${namespace}" delete grafanadashboard general-overview-ciorg services-overview-ciorg --timeout=120s
expect_absent "/api/dashboards/uid/${general_uid}"
expect_absent "/api/dashboards/uid/${dashboard_uid}"
kubectl -n "${namespace}" delete grafanadashboardfolder services-ciorg --timeout=120s
expect_absent "/api/folders/${folder_uid}"
kubectl -n "${namespace}" delete grafanadatasource prometheus-ciorg --timeout=120s
expect_absent "/api/datasources/uid/${ds_uid}"
kubectl -n "${namespace}" delete grafanaorganization ciorg --timeout=120s
# Org lookup is a server-admin endpoint; do not send the deleted org as context.
status="$(curl --silent --show-error --connect-timeout 5 --max-time 15 --output "${work_dir}/response.json" \
  --write-out '%{http_code}' --user admin:ci-only-password "http://127.0.0.1:13000/api/orgs/${org_id}")"
[[ "${status}" == 404 ]]
echo "Real Grafana creation, update, General/folder placement, CRD admission, and finalizer deletion passed"
