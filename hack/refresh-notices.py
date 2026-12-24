#!/usr/bin/env python3
"""Refresh build-specific notices from verified local Go sources; no downloads.
Run with Go 1.27.5 on PATH after `go mod download all && go mod verify`.
The inventory lists selected modules; notices cover production dependencies.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
os.chdir(ROOT)
env = dict(os.environ, CGO_ENABLED="0", GOOS="linux", GOARCH="amd64", GOTOOLCHAIN="local", GOFLAGS="-mod=readonly")
def go(*args):
    return subprocess.check_output(["go", *args], env=env, text=True)
def objects(text):
    decoder = json.JSONDecoder()
    while text.strip():
        text = text.lstrip()
        item, end = decoder.raw_decode(text)
        yield item
        text = text[end:]
version = go("env", "GOVERSION").strip()
if version != "go1.27.5":
    raise SystemExit("Use the production Go 1.27.5 toolchain to refresh this inventory")
modules = list(objects(go("list", "-m", "-json", "all")))
packages = list(objects(go("list", "-deps", "-json", "./cmd")))
tests = list(objects(go("list", "-deps", "-test", "-json", "./...")))
linked = {p["Module"]["Path"] for p in packages if "Module" in p}
tested = {p["Module"]["Path"] for p in tests if "Module" in p}
legal = re.compile(r"^(?:licen[cs]e|copying|notice|patents|copyright)(?:[._-].*)?$", re.I)
marker = re.compile(r"copyright|licensed under|redistribution and use|permission is hereby granted|SPDX-License", re.I)
def documents(directory):
    return sorted(p for p in directory.rglob("*") if p.is_file() and p.suffix not in {".go", ".py", ".sh", ".yml", ".yaml"} and legal.match(p.name) and ".git" not in p.parts)
def escape_module(value):
    return re.sub(r"[A-Z]", lambda m: "!" + m[0].lower(), value)
def source(module):
    return "https://proxy.golang.org/" + escape_module(module["Path"]) + "/@v/" + escape_module(module["Version"]) + ".zip"
texts = {}
component_refs = {}
def add(component, filename, content, prefix):
    content = "\n".join(line.rstrip() for line in content.strip().splitlines()) + "\n"
    key = prefix + "-" + hashlib.sha256(content.encode()).hexdigest()[:12]
    entry = texts.setdefault(key, {"text": content, "sources": set()})
    assert entry["text"] == content
    entry["sources"].add((component, filename))
    component_refs.setdefault(component, set()).add(key)
def add_documents(component, directory):
    for path in documents(directory):
        add(component, path.relative_to(directory).as_posix(), path.read_text(), "L")
module_rows = []
components = {}
for m in modules:
    if m.get("Main"):
        continue
    if "Replace" in m:
        raise SystemExit("Review replaced modules before generating notices")
    directory = Path(m["Dir"]) if "Dir" in m else Path(go("env", "GOMODCACHE").strip()) / (escape_module(m["Path"]) + "@" + escape_module(m["Version"]))
    scope = "production" if m["Path"] in linked else "test" if m["Path"] in tested else "graph only"
    if not directory.is_dir() and scope == "production":
        raise SystemExit("Missing production source: " + m["Path"])
    files = documents(directory) if directory.is_dir() else []
    names = ", ".join("`" + f.relative_to(directory).as_posix() + "`" for f in files) or ("No named legal file; manual review needed" if directory.is_dir() else "Source unavailable locally; not inspected")
    evidence = f"[{names}]({source(m)})"
    # Reviewed exact-version upstream evidence; never substitute for production sources.
    if not directory.is_dir() and (m["Path"], m["Version"]) == ("google.golang.org/grpc", "v1.58.3"):
        evidence = "[Apache-2.0 LICENSE and NOTICE verified upstream](#grpc-v1583-upstream-evidence); module archive not inspected locally"
    module_rows.append(f'| `{m["Path"]}` | `{m["Version"]}` | {scope} | {evidence} |')
    if scope == "production":
        component = m["Path"] + " " + m["Version"]
        components[m["Path"]] = (component, directory, source(m))
        add_documents(component, directory)
goroot = Path(go("env", "GOROOT").strip())
standard = "Go standard library " + version
components["stdlib"] = (standard, goroot, "https://go.googlesource.com/go/+/refs/tags/" + version + "/")
# Root legal texts and all nested legal files beneath selected package ancestors.
for name in ["LICENSE", "PATENTS"]:
    if (goroot / name).is_file():
        add(standard, name, (goroot / name).read_text(), "L")
for p in packages:
    m = p.get("Module", {})
    if m.get("Main"):
        continue
    component, directory, _ = components["stdlib" if p.get("Standard") else m["Path"]]
    pkgdir = Path(p["Dir"])
    if p.get("Standard"):
        for ancestor in [pkgdir, *pkgdir.parents]:
            if ancestor == goroot:
                break
            if goroot not in ancestor.parents:
                raise SystemExit("Package outside GOROOT")
            for f in ancestor.iterdir():
                if f.is_file() and legal.match(f.name):
                    add(component, f.relative_to(directory).as_posix(), f.read_text(), "L")
    for field in ["GoFiles", "CgoFiles", "CFiles", "CXXFiles", "HFiles", "SFiles", "SysoFiles", "EmbedFiles"]:
        for name in p.get(field, []):
            path = pkgdir / name
            if path.suffix == ".syso":
                raise SystemExit("Review binary source attribution manually")
            data = path.read_text(errors="replace")
            # Preserve complete leading comment groups, including build markers,
            # when they contain attribution/licensing text; do not paraphrase.
            match = re.match(r"\A(?:\s|//[^\n]*(?:\n|$)|/\*[\s\S]*?\*/)*", data)
            header = match[0].strip() if match else ""
            for block in re.findall(r"(?m)(?://[^\n]*(?:\n|$))+|/\*[\s\S]*?\*/", header):
                if marker.search(block):
                    add(component, path.relative_to(directory).as_posix(), block, "N")
lines = ["# Third-party notices", "", "The project supplies Apache-2.0 source and a Helm chart; engineers build their own", "operator images. Third-party material retains its own licenses. Preserve this", "file and `LICENSE` with redistributed operator binaries.", "", "Current scope: Go **1.27.5**, `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`, `./cmd`,", "refreshed 2026-12-23. Module versions come from the selected graph; production", "packages come from `go list -deps`. Full named legal documents from production", "modules and attribution-bearing leading comments from selected source files are", "retained below, deduplicating identical text (trailing whitespace normalized). Module-wide texts may cover optional", "subcomponents not linked into this build. This inventory is not a provenance or", "legal compatibility guarantee. Recheck for other platforms, tags or toolchains.", "", "Generated CRDs retain Kubernetes metadata descriptions from", "`k8s.io/apimachinery v0.30.1` (Copyright 2015 The Kubernetes Authors). The Helm", "chart includes its own license/notices. Container base-image packages and", "user-supplied dashboards have separate obligations; this bundle does not cover", "or certify them. No official prebuilt operator image is distributed.", "", "See [current module inventory](docs/LICENSE_INVENTORY.md) and the explicitly", "historical [2026-10-22 report](docs/LICENSE_AUDIT.md). Regenerate using", "`python3 hack/refresh-notices.py` with the production Go toolchain and verified", "module sources already installed. The generator does not download sources.", "", "## Component index", "", "| Component | Source | Full documents and source notices |", "| --- | --- | --- |"]
for component, _, url in sorted(components.values()):
    refs = ", ".join(f"[{k}](#{k.lower()})" for k in sorted(component_refs.get(component, [])))
    if not refs:
        raise SystemExit("Missing notices for " + component)
    lines.append(f"| `{component}` | [source]({url}) | {refs} |")
for key, entry in sorted(texts.items()):
    lines.extend(["", "### " + key, ""])
    for component, filename in sorted(entry["sources"]):
        lines.append(f"- `{component}`: `{filename}`.")
    fence = "`" * max(4, max((len(x) for x in re.findall(r"`+", entry["text"])), default=0) + 1)
    lines.extend(["", fence + "text", entry["text"].rstrip(), fence])
Path("THIRD_PARTY_NOTICES.md").write_text("\n".join(lines) + "\n")
intro = f'''# Current Go module and notice inventory

Refreshed 2026-12-23 for the updated module graph, with Go **1.27.5** and
`CGO_ENABLED=0 GOOS=linux GOARCH=amd64`. Source-build minimum: Go **1.26**.
Apache-2.0 licensing of this repository is unchanged. Engineers build their own
images; this is not an inventory of a published container image.

This table contains **{len(module_rows)} selected dependency modules**. Production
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
Current production updates include x/net v0.64.0, x/text v0.44.0, x/sys v0.50.0,
x/term v0.48.0, and Go 1.27.5. The four modules retain Go's BSD-style LICENSE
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
'''
evidence_note = """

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
"""
Path("docs/LICENSE_INVENTORY.md").write_text(intro + "\n".join(module_rows) + evidence_note)
print(f"Inventoried {len(module_rows)} modules; bundled {len(components)} production components and {len(texts)} distinct texts")
