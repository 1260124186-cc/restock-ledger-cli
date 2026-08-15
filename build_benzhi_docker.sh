#!/usr/bin/env sh
set -eu

platform="${1:-linux/arm64}"
image="restock-ledger-cli:benzhi"

docker buildx build --platform "$platform" --load -f benzhi.Dockerfile -t "$image" .
container_id="$(docker run -d --platform "$platform" "$image")"
trap 'docker rm -f "$container_id" >/dev/null 2>&1 || true' EXIT

docker exec "$container_id" go build ./...
docker exec "$container_id" go run ./cmd/restock-ledger -input testdata/replenishment.csv
