#!/usr/bin/env bash
# Isolated Grafana HTTP lifecycle test. Does not use kubeconfig or an existing Grafana.
set -euo pipefail
root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
work_dir="$(mktemp -d)"
container_id=""
sink_id=""
cleanup() {
  result=$?
  trap - EXIT
  if [[ ${result} -ne 0 && -n "${container_id}" ]]; then docker logs --tail=60 "${container_id}" || true; fi
  if [[ -n "${sink_id}" ]]; then docker rm -f "${sink_id}" >/dev/null || true; fi
  if [[ -n "${container_id}" ]]; then docker rm -f "${container_id}" >/dev/null || true; fi
  rm -rf "${work_dir}"
  exit "${result}"
}
trap cleanup EXIT
cd "${root_dir}"
CGO_ENABLED=0 GOOS=linux go build -o "${work_dir}/webhook-sink" ./hack/e2e/webhook-sink
# Both containers use an already-cached image. The receiver shares only this
# disposable Grafana's network namespace and records synthetic data in memory.
# Stop optional plugin installs/key downloads for this offline fixture; bundled
# signature verification stays enabled (no unsigned-plugin setting is changed).
# Short config polling is fixture-only; rule evaluation uses Grafana defaults.
container_id="$(docker run --detach --rm --pull=never \
  --publish 127.0.0.1::3000 --publish 127.0.0.1::18080 \
  --env GF_SECURITY_ADMIN_PASSWORD=ci-only-password \
  --env GF_USERS_AUTO_ASSIGN_ORG_ROLE=None \
  --env GF_UNIFIED_ALERTING_ADMIN_CONFIG_POLL_INTERVAL=1s \
  --env GF_UNIFIED_ALERTING_ALERTMANAGER_CONFIG_POLL_INTERVAL=1s \
  --env GF_ANALYTICS_REPORTING_ENABLED=false \
  --env GF_PLUGINS_PREINSTALL_DISABLED=true \
  --env GF_PLUGINS_PUBLIC_KEY_RETRIEVAL_DISABLED=true \
  --env GF_ANALYTICS_CHECK_FOR_UPDATES=false \
  grafana/grafana:12.3.6)"
sink_id="$(docker run --detach --rm --pull=never \
  --network "container:${container_id}" \
  --mount "type=bind,source=${work_dir}/webhook-sink,target=/tmp/webhook-sink,readonly" \
  --entrypoint /tmp/webhook-sink grafana/grafana:12.3.6)"
port="$(docker port "${container_id}" 3000/tcp)"
sink_port="$(docker port "${container_id}" 18080/tcp)"
endpoint="http://${port}"
sink_endpoint="http://${sink_port}"
for attempt in {1..60}; do
  if curl --fail --silent --connect-timeout 2 --max-time 3 "${endpoint}/api/health" >/dev/null && \
     curl --fail --silent --connect-timeout 2 --max-time 3 "${sink_endpoint}/health" >/dev/null; then break; fi
  if [[ ${attempt} == 60 ]]; then echo "Disposable Grafana/webhook receiver did not become ready" >&2; exit 1; fi
  sleep 1
done
GRAFANA_DISPOSABLE_TEST=1 GRAFANA_DISPOSABLE_URL="${endpoint}" \
  GRAFANA_DISPOSABLE_WEBHOOK_EVENTS="${sink_endpoint}/events" \
  go test -tags=integration ./internal/controller -run '^TestDisposableGrafanaLifecycle$' -count=1 -timeout=5m -v
