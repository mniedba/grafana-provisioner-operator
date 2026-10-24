#!/usr/bin/env bash
# Install a fixed, checksum-verified Helm release without a third-party action.
set -euo pipefail

directory="$(mktemp -d "$RUNNER_TEMP/helm-install.XXXXXX")"
archive=helm-v3.19.0-linux-amd64.tar.gz
cd "$directory"
curl --fail --location --retry 3 --max-time 120 \
  "https://get.helm.sh/$archive" -o "$archive"
curl --fail --location --retry 3 --max-time 120 \
  "https://get.helm.sh/$archive.sha256sum" -o "$archive.sha256sum"
sha256sum --check "$archive.sha256sum"
tar -xzf "$archive"
echo "$directory/linux-amd64" >> "$GITHUB_PATH"
"$directory/linux-amd64/helm" version --short
