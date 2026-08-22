#!/usr/bin/env bash
set -euo pipefail

image_name=${1:-task152-sterilecycle}
platform=${2:-linux/amd64}

docker buildx build --platform "$platform" --load -f benzhi.Dockerfile -t "$image_name" .
echo "built $image_name for $platform"
