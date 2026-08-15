#!/usr/bin/env sh
set -eu

platform="${1:-linux/arm64}"
tag_suffix="$(printf '%s' "$platform" | tr '/' '-')"
image="shipment-batch-cli:benzhi-${tag_suffix}"

docker buildx build --load --platform "$platform" -f benzhi.Dockerfile -t "$image" .
docker run --rm --entrypoint sh "$image" -c 'go build ./...'
docker run --rm "$image" -input /app/testdata/sample-batch.json
