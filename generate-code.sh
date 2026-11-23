#!/usr/bin/env bash
# Regenerates transport/http/endpoint from the OpenAPI spec.
# oapi-codegen is pinned as a Go tool in go.mod (`tool` directive), so every developer
# and CI use the same version — no machine-specific paths.
#
#   ./generate-code.sh
set -euo pipefail
cd "$(dirname "$0")"

SPEC="./docs/collina-api-openapi-spec-V1.0.0.json"
OUT="./transport/http/endpoint"

rm -rf "$OUT"
mkdir -p "$OUT"

go tool oapi-codegen -generate types      -package endpoint -o "$OUT/request-response-gen.go"  "$SPEC"
go tool oapi-codegen -generate chi-server -package endpoint -o "$OUT/chi-server-endpoint-gen.go" "$SPEC"
go tool oapi-codegen -generate spec       -package endpoint -o "$OUT/swagger-spec-gen.go"       "$SPEC"

echo "Generated $OUT from $SPEC"
