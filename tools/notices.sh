#!/bin/sh
# Audit Go modules actually linked in the production targets.
set -eu
cd "$(dirname "$0")/.."
go mod verify
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fmt='{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}'
GOOS=linux GOARCH=amd64 CGO_ENABLED=1 go list -mod=readonly -tags production,webkit2_41 -deps -f "$fmt" . > "$tmp/linux"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go list -mod=readonly -tags production -deps -f "$fmt" . > "$tmp/windows"
sort -u "$tmp/linux" "$tmp/windows" | sed '/^$/d' > "$tmp/modules"
test -s "$tmp/modules"
while read -r module version; do
  test -n "$version"
  grep -Fqx "$module $version" AVISOS.txt || { echo "Missing notice for $module $version"; exit 1; }
  grep -Fq "$module $version h1:" go.sum || { echo "Missing checksum for $module $version"; exit 1; }
done < "$tmp/modules"
echo "$(wc -l < "$tmp/modules") linked module versions checked"
