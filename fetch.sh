#!/usr/bin/env bash
# Usage: fetch.sh <checkouts dir> [project...]
# Clones the tested release of each project in projects.tsv.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$1" && cd "$1" && shift
grep -v '^#' "$here/projects.tsv" | while IFS=$'\t' read -r name repo tag _; do
  [[ $# -eq 0 || " $* " == *" $name "* ]] || continue
  [[ -d ${repo##*/} ]] || git clone -q --depth 1 --branch "$tag" "https://github.com/$repo" "${repo##*/}"
done
