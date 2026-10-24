#!/usr/bin/env python3
"""Exercise chart validation with synthetic values; never applies manifests."""
import json
import subprocess
from pathlib import Path
import yaml
CHART = Path(__file__).resolve().parents[1] / 'kubernetes/helm'

def render(values):
    return subprocess.run(['helm', 'template', 'input-test', str(CHART), '-f', '-'],
                          input=json.dumps(values), text=True, capture_output=True)

for values in ({}, {'users': []}):
    result = render(values)
    assert result.returncode == 0, result.stderr
    assert not any(x and x.get('kind') == 'GrafanaUser'
                   for x in yaml.safe_load_all(result.stdout)), 'empty users rendered a user CR'

bad = [
 {'organizations': [{'name': 'org', 'folders': [{'name': 'f', 'permissions': [{'level': 'Admin', 'team': 't', 'user': 'u@example.invalid'}]}]}]},
 {'organizations': [{'name': 'org', 'folders': [{'name': 'f', 'permissions': [{'level': 'View'}]}]}]},
 {'organizations': [{'name': 'bad..name'}]},
 {'users': [{'email': 'test@example.invalid', 'isGrafanaAdmin': 'false\n---\nkind: ConfigMap'}]},
 {'users': [{'email': 'a+b@example.invalid'}, {'email': 'a_b@example.invalid'}]},
 {'users': [{'email': 'a@example.invalid', 'orgs': [{'name': 'org', 'role': 'Owner'}]}]},
 {'organizations': [{'name': 'org', 'notificationPolicies': [{'receiver': 'a'}, {'receiver': 'b'}]}]},
 {'organizations': [{'name': 'org', 'datasources': [{'name': 'x', 'type': 'prometheus', 'isDefault': 'true'}]}]},
 {'organizations': [{'name': 'org', 'alertRules': [{'name': 'rule', 'folder': 'f', 'condition': 'A',
   'data': [{'refId': 'A', 'relativeTimeRange': {'from': '0\n---', 'to': 0}}]}]}]},
 {'organizations': [{'name': 'org', 'folders': [{'name': 'a', 'dashboards': [{'name': 'same'}]},
                   {'name': 'b', 'dashboards': [{'name': 'same'}]}]}]},
]
for values in bad:
    result = render(values)
    assert result.returncode != 0, 'invalid/ambiguous input rendered successfully'
result = render({'users': [{'email': 'safe@example.invalid', 'deletionPolicy': 'Retain', 'isGrafanaAdmin': False}],
                 'organizations': [{'name': 'org', 'allowCascadeDelete': True}]})
assert result.returncode == 0, result.stderr
docs = [x for x in yaml.safe_load_all(result.stdout) if x]
user = next(x for x in docs if x['kind'] == 'GrafanaUser')
assert user['spec']['deletionPolicy'] == 'Retain'
org = next(x for x in docs if x['kind'] == 'GrafanaOrganization')
assert org['spec']['allowCascadeDelete'] is True
route = {'receiver': 'child', 'continue': False, 'groupBy': ['team'], 'groupWait': '5s',
         'groupInterval': '2m', 'repeatInterval': '6h'}
result = render({'organizations': [{'name': 'org', 'notificationPolicies': [{'receiver': 'root', 'routes': [route]}]}]})
assert result.returncode == 0, result.stderr
policy = next(x for x in yaml.safe_load_all(result.stdout) if x and x['kind'] == 'GrafanaNotificationPolicy')
expected = {k: v for k, v in route.items() if k != 'continue'}
assert policy['spec']['routes'][0] == expected, 'child route settings were dropped'
result = render({'organizations': [{'name': 'org', 'folders': [{'name': 'Nested', 'uid': 'existing-nested'}]}]})
assert result.returncode == 0, result.stderr
folder = next(x for x in yaml.safe_load_all(result.stdout) if x and x['kind'] == 'GrafanaDashboardFolder')
assert folder['spec']['uid'] == 'existing-nested', 'explicit folder UID was dropped'
result = render({'organizations': [{'name': 'org', 'folders': [{'name': 'Nested', 'uid': 'invalid/uid'}]}]})
assert result.returncode != 0, 'invalid folder UID rendered successfully'
for path in ('Services', [''], [True], ['x'] * 65):
    result = render({'organizations': [{'name': 'org', 'folders': [{'name': 'f', 'parentPath': path}]}]})
    assert result.returncode != 0, 'invalid parentPath rendered successfully'
folders = [{'name': 'prod-logs', 'title': 'Logs', 'parentPath': ['Services', 'Production'],
            'dashboards': [{'name': 'prod-dashboard', 'jsonModel': {}}]},
           {'name': 'dev-logs', 'title': 'Logs', 'parentPath': ['Services', 'Development']}]
result = render({'organizations': [{'name': 'org', 'folders': folders}]})
assert result.returncode == 0, result.stderr
docs = [x for x in yaml.safe_load_all(result.stdout) if x]
rendered = [x for x in docs if x['kind'] == 'GrafanaDashboardFolder']
assert {x['metadata']['name'] for x in rendered} == {'prod-logs-org', 'dev-logs-org'}
assert all(x['spec']['title'] == 'Logs' for x in rendered)
assert [x['spec']['parentPath'] for x in rendered] == [x['parentPath'] for x in folders]
assert next(x for x in docs if x['kind'] == 'GrafanaDashboard')['spec']['folderRef'] == 'prod-logs-org'
result = render({'organizations': [{'name': 'org', 'folders': [{'name': 'root', 'title': 'Logs', 'parentPath': []}]}]})
assert result.returncode == 0, result.stderr
folder = next(x for x in yaml.safe_load_all(result.stdout) if x and x['kind'] == 'GrafanaDashboardFolder')
assert folder['spec']['parentPath'] == [], 'explicit root selection was dropped'
# YAML-looking display names and path components stay string values.
result = render({'organizations': [{'name': 'org', 'folders': [{'name': 'safe', 'title': 'false',
                  'parentPath': ['true', 'x\n---\nkind: ConfigMap']}]}]})
assert result.returncode == 0, result.stderr
folder = next(x for x in yaml.safe_load_all(result.stdout) if x and x['kind'] == 'GrafanaDashboardFolder')
assert folder['spec']['title'] == 'false'
assert folder['spec']['parentPath'] == ['true', 'x\n---\nkind: ConfigMap']
print('Chart type validation, name collision rejection, and lifecycle fields passed')

# Exercise the same helper used after a live ConfigMap lookup, without a schema.
# A temporary chart gives the helper already-parsed lookup data directly.
import tempfile
with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    (root / 'templates').mkdir()
    (root / 'Chart.yaml').write_text('apiVersion: v2\nname: lookup-validation-test\nversion: 0.1.0\n')
    (root / 'templates/_helpers.tpl').write_text((CHART / 'templates/_helpers.tpl').read_text())
    (root / 'templates/check.yaml').write_text('{{ include "grafana-provisioner.validateUser" .Values.lookupUser }}')
    for payload, valid in [({'email': 'test@example.invalid', 'isGrafanaAdmin': 'false'}, False),
                           ({'email': 'test@example.invalid', 'orgs': 'not-an-array'}, False),
                           ({'email': 'test@example.invalid', 'isGrafanaAdmin': False}, True)]:
        result = subprocess.run(['helm', 'template', 'lookup', str(root), '-f', '-'],
                                input=json.dumps({'lookupUser': payload}), text=True, capture_output=True)
        assert (result.returncode == 0) == valid, 'lookup-user runtime validation failed'
print('ConfigMap user runtime validation helper passed independently of values schema')

# Both credential modes must use the live Secret provider, not immutable pod env values.
for credential_values, expected_secret in [
    ({'adminUsername': 'admin', 'adminPassword': 'synthetic-test-only'}, 'input-test-grafana-credentials'),
    ({'adminCredentialsSecret': {'name': 'existing', 'usernameKey': 'user', 'passwordKey': 'pass'}}, 'existing'),
]:
    result = render({'grafana': dict({'url': 'http://grafana:3000'}, **credential_values)})
    assert result.returncode == 0, result.stderr
    docs = [x for x in yaml.safe_load_all(result.stdout) if x]
    deployment = next(x for x in docs if x['kind'] == 'Deployment')
    env = {x['name']: x for x in deployment['spec']['template']['spec']['containers'][0]['env']}
    assert env['GRAFANA_CREDENTIALS_SECRET']['value'] == expected_secret
    assert 'GRAFANA_ADMIN_USER' not in env and 'GRAFANA_ADMIN_PASS' not in env
print('Both Helm credential modes use reloadable Secret references')
