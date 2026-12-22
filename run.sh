#!/usr/bin/env bash
# Usage: run.sh <checkouts dir> <output dir> [project...]
# Builds the prototype, generates every CRD both ways, and prints the sizes as CSV.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1" "$2"
src=$(cd "$1" && pwd) out=$(cd "$2" && pwd)
shift 2
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
(cd "$here/controller-tools" && go build -o "$bin/controller-gen" ./cmd/controller-gen)
(cd "$here" && go build -o "$bin/crdsize" ./cmd/crdsize)
if [[ $# -eq 0 ]]; then
  mapfile -t names < <(grep -v '^#' "$here/projects.tsv" | cut -f1)
  set -- "${names[@]}"
fi
printf '%s\n' "$@" | xargs -P 4 -I{} "$here/generate.sh" "$bin/controller-gen" "$src" "$out" {} >&2
"$bin/crdsize" "$out"
