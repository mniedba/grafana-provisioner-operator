#!/usr/bin/env python3
"""Check Helm fixtures structurally. Requires Helm 3 and PyYAML 6.0.2."""

from pathlib import Path
import re
import subprocess

import yaml


ROOT = Path(__file__).resolve().parents[1]
CHART = ROOT / "kubernetes/helm"


def require(condition, message):
    if not condition:
        raise AssertionError(message)


def render(values=None, *args):
    command = ["helm", "template", "chart-test", str(CHART)]
    if values:
        command += ["-f", str(values)]
    command += list(args)
    output = subprocess.check_output(command, text=True)
    objects = [obj for obj in yaml.safe_load_all(output) if obj]
    identities = set()
    for obj in objects:
        meta = obj["metadata"]
        identity = (obj["apiVersion"], obj["kind"], meta.get("namespace", ""), meta["name"])
        require(identity not in identities, f"Duplicate rendered resource: {identity}")
        identities.add(identity)
        name = meta["name"]
        require(len(name) <= 253 and re.fullmatch(r"[a-z0-9]([-a-z0-9.]*[a-z0-9])?", name),
                f"Invalid resource name: {name}")
    return objects


def resource(objects, kind, name):
    matches = [obj for obj in objects if obj["kind"] == kind and obj["metadata"]["name"] == name]
    require(len(matches) == 1, f"Expected one {kind}/{name}, found {len(matches)}")
    return matches[0]


def verify_references(objects):
    refs = {
        "organizationRef": "GrafanaOrganization",
        "folderRef": "GrafanaDashboardFolder",
        "teamRef": "GrafanaTeam",
        "datasourceRef": "GrafanaDatasource",
    }
    available = {(obj["kind"], obj["metadata"].get("namespace", ""), obj["metadata"]["name"])
                 for obj in objects}

    def walk(value, namespace):
        if isinstance(value, dict):
            for key, child in value.items():
                if key in refs:
                    require((refs[key], namespace, child) in available,
                            f"Missing {refs[key]}/{child} in namespace {namespace}")
                elif key not in {"jsonModel", "jsonData", "secureJsonData", "model", "settings"}:
                    walk(child, namespace)
        elif isinstance(value, list):
            for child in value:
                walk(child, namespace)

    for obj in objects:
        if obj["apiVersion"].startswith("grafana.provisioner.io/"):
            walk(obj.get("spec", {}), obj["metadata"].get("namespace", ""))


def main():
    source = ROOT / "config/crd/bases"
    source_names = {path.name for path in source.glob("*.yaml")}
    bundled_names = {path.name for path in (CHART / "crds").glob("*.yaml")}
    require(source_names == bundled_names and len(source_names) == 9,
            "Expected the same nine CRDs in config/crd/bases and the Helm chart")
    for name in sorted(source_names):
        require((source / name).read_bytes() == (CHART / "crds" / name).read_bytes(),
                f"Bundled CRD is stale: {name}; run make helm-crds-sync")

    default = render()
    require(not any(obj["kind"].startswith("Grafana") for obj in default),
            "Default values unexpectedly provision Grafana resources")

    cluster_role = resource(default, "ClusterRole", "chart-test-grafana-provisioner")
    cm_rules = [r for r in cluster_role["rules"] if "configmaps" in r.get("resources", [])]
    require(cm_rules and all(set(r["verbs"]) <= {"get", "list", "watch"} for r in cm_rules),
            "Cluster-wide ConfigMap writes must not be granted")
    claim_role = resource(default, "Role", "chart-test-grafana-provisioner-claims")
    pod_namespace = resource(default, "Deployment", "chart-test-grafana-provisioner")["metadata"]["namespace"]
    require(claim_role["metadata"]["namespace"] == pod_namespace, "Claim Role must use the pod namespace")
    require(claim_role["rules"] == [{"apiGroups": [""], "resources": ["configmaps"], "verbs": ["get", "create", "delete"]}],
            "Claim Role must grant only the operations needed by durable claims")
    claim_binding = resource(default, "RoleBinding", "chart-test-grafana-provisioner-claims")
    require(claim_binding["metadata"]["namespace"] == pod_namespace and
            claim_binding["roleRef"]["kind"] == "Role" and
            claim_binding["roleRef"]["name"] == claim_role["metadata"]["name"], "Wrong claim Role binding")
    require(claim_binding["subjects"][0]["namespace"] == pod_namespace, "Wrong claim ServiceAccount namespace")

    general = render(CHART / "tests/general-folder-dashboards-values.yaml")
    verify_references(general)
    general_spec = resource(general, "GrafanaDashboard", "general-overview-myorg")["spec"]
    require("folderRef" not in general_spec, "General dashboard must omit folderRef")
    require(general_spec["organizationRef"] == "myorg", "Wrong General dashboard organization")
    folder_spec = resource(general, "GrafanaDashboard", "services-overview-myorg")["spec"]
    require(folder_spec["folderRef"] == "services-myorg", "Wrong folder dashboard reference")
    require(isinstance(folder_spec["jsonModel"], dict), "Dashboard JSON must render as an object")

    permissions = render(CHART / "tests/permissions-values.yaml")
    verify_references(permissions)
    require("permissions" not in resource(permissions, "GrafanaDashboardFolder", "default-permissions")["spec"],
            "Omitted folder permissions must stay omitted")
    require(resource(permissions, "GrafanaDashboardFolder", "empty-permissions")["spec"]["permissions"] == [],
            "Explicit empty permissions must remain an empty list")
    require(resource(permissions, "GrafanaDashboardFolder", "restricted-permissions")["spec"]["permissions"] ==
            [{"level": "Edit", "teamRef": "backend-permissions"}], "Wrong team permission mapping")
    require(not any(obj["kind"] == "Secret" for obj in permissions),
            "Existing credentials Secret must not create an inline credentials Secret")
    deployment = resource(permissions, "Deployment", "chart-test-grafana-provisioner")
    env = {entry["name"]: entry.get("value")
           for entry in deployment["spec"]["template"]["spec"]["containers"][0]["env"]}
    require(env.get("GRAFANA_CREDENTIALS_SECRET") == "existing-grafana-admin", "Wrong credentials Secret")
    require(env.get("GRAFANA_CREDENTIALS_USERNAME_KEY") == "login", "Wrong username Secret key")

    external_sa = render(None, "--set", "serviceAccount.create=false", "--set", "serviceAccount.name=external-sa")
    require(not any(obj["kind"] == "ServiceAccount" for obj in external_sa),
            "An external ServiceAccount must not be created")
    pod = resource(external_sa, "Deployment", "chart-test-grafana-provisioner")["spec"]["template"]["spec"]
    require(pod["serviceAccountName"] == "external-sa", "External ServiceAccount is not referenced")

    e2e = render(ROOT / "hack/e2e/values.yaml")
    verify_references(e2e)
    require(resource(e2e, "Secret", "chart-test-grafana-credentials")["type"] == "Opaque",
            "Inline credentials Secret is missing")
    ds_spec = resource(e2e, "GrafanaDatasource", "prometheus-ciorg")["spec"]
    require(ds_spec["basicAuth"] and ds_spec["basicAuthUserFrom"] ==
            {"secretKeyRef": {"name": "ci-datasource", "key": "username"}},
            "Wrong rendered datasource username Secret reference")
    require(ds_spec["secureJsonDataFrom"] ==
            [{"targetField": "basicAuthPassword", "secretKeyRef": {"name": "ci-datasource", "key": "password"}}],
            "Wrong rendered datasource password Secret reference")
    require("secureJsonData" not in ds_spec and "basicAuthUser" not in ds_spec,
            "Secret-backed fixture must not render inline credentials")
    print("Helm fixtures, references, permissions, credential modes, and CRD copies passed")


if __name__ == "__main__":
    main()
