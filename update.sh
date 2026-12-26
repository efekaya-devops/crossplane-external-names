#!/usr/bin/env bash
# Fetches the provider sources named in VERSIONS and regenerates data/ and docs/.
# "./update.sh latest" first moves VERSIONS to the newest upstream releases.
set -euo pipefail
cd "$(dirname "$0")"

if [ "${1:-}" = latest ]; then
  new=""
  for p in azure aws gcp; do
    tag=$(git ls-remote --tags --refs --sort=-v:refname "https://github.com/crossplane-contrib/provider-upjet-$p" 'v*' |
      sed 's|.*refs/tags/||' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sed -n 1p)
    [ -n "$tag" ] || { echo "no release tag found for $p" >&2; exit 1; }
    new+="$p=$tag"$'\n'
  done
  printf '%s' "$new" > VERSIONS
fi

mkdir -p .upstream
while IFS='=' read -r p tag; do
  dir=.upstream/provider-upjet-$p
  if [ ! -d "$dir" ]; then
    git init -q "$dir"
    git -C "$dir" remote add origin "https://github.com/crossplane-contrib/provider-upjet-$p"
    git -C "$dir" sparse-checkout set apis config
  fi
  git -C "$dir" fetch -q --depth 1 --filter=blob:none origin "refs/tags/$tag:refs/tags/$tag"
  git -C "$dir" -c advice.detachedHead=false checkout -q "$tag"
done < VERSIONS

rm -rf docs
go run . -markdown docs
