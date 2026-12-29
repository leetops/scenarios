#!/usr/bin/env bash
# Builds the base images on this computer, for the tests.
#
# Usage: bases.sh [kubernetes]
set -euo pipefail
cd "$(dirname "$0")/../base"

docker build --quiet --tag ghcr.io/leetops/base-linux:1 linux
if [[ ${1-} == kubernetes ]]; then
    docker build --quiet --tag ghcr.io/leetops/base-kubernetes:1 kubernetes
    docker build --quiet --tag ghcr.io/leetops/base-kubernetes:cluster-1 cluster
fi
