#!/bin/sh
# Derive a truthful fork version from an ancestral stable release tag.
set -eu
description="$(git describe --tags --match 'v[0-9]*' --exclude '*-*' --long --abbrev=12)" || {
    echo 'Build version derivation failed: stable release ancestry is required' >&2
    exit 1
}
if ! printf '%s\n' "$description" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+-[0-9]+-g[a-f0-9]+$'; then
    echo 'Build version derivation failed: invalid git description' >&2
    exit 1
fi
tag="${description%%-*}"
suffix="${description#*-}"
distance="${suffix%%-*}"
revision="${suffix#*-g}"
if [ "$distance" = 0 ]; then
    printf '%s\n' "$tag"
else
    printf '%s+gsa.%s.g%s\n' "$tag" "$distance" "$revision"
fi
