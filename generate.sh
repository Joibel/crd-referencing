#!/usr/bin/env bash
# Usage: generate.sh <controller-gen> <checkouts dir> <output dir> <project>
# Writes base/ and refs/ (the project's own options), and, for projects which
# strip descriptions, base-docs/ and refs-docs/ (the same without maxDescLen).
set -uo pipefail
gen=$1 src=$2 out=$3 want=$4
here=$(cd "$(dirname "$0")" && pwd)
line=$(awk -F'\t' -v n="$want" '$1==n' "$here/projects.tsv")
dir=$(cut -f4 <<<"$line") opts=$(cut -f5 <<<"$line") paths=$(cut -f6 <<<"$line")
repo=$(cut -f2 <<<"$line")
cd "$src/${repo##*/}/$dir" || exit 1
# -mod=mod is refused in workspace mode
[[ $(go env GOWORK) == *go.work ]] || export GOFLAGS=-mod=mod
run() { # variant, options
  [[ $1 == ${ONLY:-*} ]] || return 0
  local o=$out/$want/$1
  mkdir -p "$o"
  timeout 500 "$gen" "crd${2:+:$2}" "paths=$paths" "output:dir=$o" >"$out/$want/$1.log" 2>&1
  echo "$want $1 exit=$? files=$(find "$o" -name '*.yaml' | wc -l)"
}
run base "$opts"
run refs "${opts:+$opts,}localRefs=true"
if [[ $opts == *maxDescLen=* ]]; then
  full=$(sed -E 's/(^|,)maxDescLen=[0-9]+//; s/^,//' <<<"$opts")
  run base-docs "$full"
  run refs-docs "${full:+$full,}localRefs=true"
fi
