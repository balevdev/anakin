#!/usr/bin/env bash
# SPDX-FileCopyrightText: Boyan Balev and contributors
# SPDX-License-Identifier: Elastic-2.0

set -euo pipefail

test -s licences.allow || { echo "licences.allow is missing or empty; add one SPDX identifier per line"; exit 1; }

export GOWORK=off CGO_ENABLED=0 GOFLAGS=-mod=readonly
packages=$(for module in "$@"; do for os in darwin linux windows; do for arch in amd64 arm64; do
	(cd "$module" && GOOS=$os GOARCH=$arch go list -deps -f '{{with .Module}}{{$.ImportPath}}|{{$.Dir}}|{{.Dir}}{{end}}' ./...) || exit 1
done; done; done)

files=$(sort -u <<< "$packages" | while IFS='|' read -r package dir top; do
	[[ -n $package && $package/ != github.com/balevdev/anakin/* ]] || continue
	found=
	while [[ $dir == "$top"* ]]; do
		found+=$(find "$dir" -maxdepth 1 ! -type d \( -iname 'licen[cs]e*' -o -iname 'unlicen[cs]e*' -o -iname 'copying*' \))$'\n'
		dir=${dir%/*}
	done
	test -n "${found//$'\n'}" || { echo "$package has no licence file in $top; remove the module" >&2; exit 1; }
	echo "$found"
done | sed '/^$/d' | sort -u)
test -n "$files" || exit 0

found=$(tr '\n' '\0' <<< "$files" | xargs -0 bin/identify_license -headers) || true
refused=0
while read -r file; do
	names=$(awk -v file="$file " 'index($0, file) == 1 { split(substr($0, length(file) + 1), name, " "); if (name[1] !~ /:/) print name[1] }' <<< "$found" | sort -u)
	for name in ${names:-unknown}; do
		grep -Fxq -- "$name" licences.allow ||
			{ echo "$file has the licence '$name', which licences.allow does not list; remove the module or review the licence"; refused=1; }
	done
done <<< "$files"
exit $refused
