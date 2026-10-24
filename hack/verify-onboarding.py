#!/usr/bin/env python3
"""Render the README's install values offline; never contact a cluster/registry."""
from pathlib import Path
import re
import subprocess
import tempfile
import yaml

root = Path(__file__).resolve().parents[1]
readme = (root / 'README.md').read_text()
blocks = re.findall(r'```yaml\n# newcomer-values\n(.*?)```', readme, re.S)
assert len(blocks) == 1, 'Expected one newcomer values example'
values = yaml.safe_load(blocks[0])
with tempfile.TemporaryDirectory() as temporary:
    path = Path(temporary) / 'values.yaml'
    for local in [False, True]:
        current = yaml.safe_load(blocks[0])
        if local:
            current['image'].update(repository='grafana-provisioner', tag='test-revision', pullPolicy='Never')
        path.write_text(yaml.safe_dump(current))
        base = ['helm', 'template', 'grafana-provisioner', str(root / 'kubernetes/helm'), '--namespace', current['namespace'], '-f', str(path)]
        subprocess.run(['helm', 'lint', '--strict', str(root / 'kubernetes/helm'), '-f', str(path)], check=True)
        resources = [x for x in yaml.safe_load_all(subprocess.check_output(base, text=True)) if x]
        deployment = next(x for x in resources if x['kind'] == 'Deployment')
        assert deployment['metadata']['name'] == 'grafana-provisioner-grafana-provisioner'
        assert deployment['metadata']['namespace'] == current['namespace']
        manager = deployment['spec']['template']['spec']['containers'][0]
        assert manager['image'] == current['image']['repository'] + ':' + current['image']['tag']
        assert manager['imagePullPolicy'] == current['image']['pullPolicy']
        env = {x['name']: x.get('value') for x in manager['env']}
        assert env['GRAFANA_URL'] == current['grafana']['url']
        assert env['GRAFANA_CREDENTIALS_SECRET'] == current['grafana']['adminCredentialsSecret']['name']
        assert env['GRAFANA_CREDENTIALS_NAMESPACE'] == current['namespace']
        assert env['GRAFANA_CREDENTIALS_USERNAME_KEY'] == 'username'
        assert env['GRAFANA_CREDENTIALS_PASSWORD_KEY'] == 'password'
        assert not any(x['kind'].startswith('Grafana') or x['kind'] == 'Secret' for x in resources)
for code in re.findall(r'^```bash\n(.*?)^```', readme, re.S | re.M):
    subprocess.run(['bash', '-n'], input=code, text=True, check=True)
print('README registry/kind values, existing Secret wiring, empty declarations and shell syntax passed (offline)')
