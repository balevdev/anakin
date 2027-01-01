#!/usr/bin/env bash
# SPDX-FileCopyrightText: Boyan Balev and contributors
# SPDX-License-Identifier: Elastic-2.0

set -euo pipefail
export SYFT_CHECK_FOR_APP_UPDATE=false

created=$(TZ=UTC0 git log -1 --date=format-local:%Y-%m-%dT%H:%M:%SZ --format=%cd)
mkdir -p dist/sbom

describe() {
	local out=dist/sbom/$1
	bin/syft scan --quiet --source-name "$@" -o spdx-json | jq --arg created "$created" '
		(.packages[] | select(.SPDXID | startswith("SPDXRef-DocumentRoot")) | .versionInfo | sub("^sha256:"; "")) as $digest
		| .creationInfo.created = $created
		| .documentNamespace = "https://github.com/balevdev/anakin/sbom/\(.name)/\($digest)"' > "$out.spdx.json"
	bin/syft scan --quiet --source-name "$@" -o cyclonedx-json |
		jq --arg created "$created" 'del(.serialNumber) | .metadata.timestamp = $created' > "$out.cdx.json"
	bin/sbom-utility validate --quiet --input-file "$out.spdx.json"
	bin/sbom-utility validate --quiet --input-file "$out.cdx.json"
}

while read -r name _; do
	describe "$name" "file:dist/$name"
done < artifacts.allow
for image in dist/images/*; do
	for arch in amd64 arm64; do
		describe "${image##*/}-image-linux-$arch" "oci-dir:$image" --platform "linux/$arch"
	done
done
