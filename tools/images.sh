#!/usr/bin/env bash
# Builds and pushes the images that changed since the last publication, and
# writes their digests. All the scenarios share one package, because GitHub
# creates every package as private and only a person can make it public.
#
# Usage: images.sh <registry> <previous commit, or ""> <digests file>
set -euo pipefail
cd "$(dirname "$0")/.."

registry=$1
previous=$2
digests=$3
platforms=${PLATFORMS:-linux/amd64,linux/arm64}
commit=$(git rev-parse HEAD)
metadata=$(mktemp)
trap 'rm -f "$metadata"' EXIT

# Without a previous publication, everything is new.
if [[ -n $previous ]] && ! git cat-file -e "$previous^{commit}"; then
    echo "the previous publication, $previous, is not in the history" >&2
    exit 1
fi
changed() { [[ -z $previous ]] || ! git diff --quiet "$previous" HEAD -- "$1"; }

# push <name> <tag> <folder> builds an image and prints its digest.
push() {
    docker buildx build --platform "$platforms" --pull --push --metadata-file "$metadata" \
        --label org.opencontainers.image.source=https://github.com/leetops/scenarios \
        --label "org.opencontainers.image.revision=$commit" \
        --tag "$registry/$1:$2" "$3" >&2
    jq --exit-status --raw-output '."containerimage.digest"' "$metadata"
}

# The check comes first: names and files are safe to use after it.
slugs=$(go run -C tools ./publish -list)
echo '{}' > "$digests"
add() { jq --arg name "$1" --arg digest "$2" '.[$name] = $digest' "$digests" > "$metadata" && cat "$metadata" > "$digests"; }

# The slash keeps the names of the base images apart from the scenarios.
all=false
kubernetes=false
if changed base/linux; then
    echo "publishing base/linux"
    all=true
    digest=$(push base-linux 1 base/linux)
    add base/linux "$digest"
fi
if $all || changed base/kubernetes; then
    echo "publishing base/kubernetes"
    kubernetes=true
    digest=$(push base-kubernetes 1 base/kubernetes)
    add base/kubernetes "$digest"
fi
if changed base/cluster; then
    echo "publishing base/cluster"
    digest=$(push base-kubernetes cluster-1 base/cluster)
    add base/cluster "$digest"
fi
for slug in $slugs; do
    if $all || changed "scenarios/$slug" || { $kubernetes && grep -q '^environment: kubernetes$' "scenarios/$slug/scenario.yaml"; }; then
        echo "publishing $slug"
        digest=$(push scenarios "$slug-$commit" "scenarios/$slug")
        add "$slug" "$digest"
    fi
done
