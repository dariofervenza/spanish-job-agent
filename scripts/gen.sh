#!/bin/sh
# Generate the Go gRPC contract from the shared .proto (engine/proto/normalization.proto,
# the single source of truth, owned by the Rust engine side). The generated Go files are
# GITIGNORED, so any build / test / lint on a fresh tree must run this first. The Rust half
# needs no script: build.rs compiles it into target/ at build time.
#
#   sh scripts/gen.sh
#
# Requires on PATH: buf, protoc-gen-go, protoc-gen-go-grpc (install commands in
# orchestrator/README.md).
set -e
cd "$(dirname "$0")/.."

buf generate engine/proto --template engine/proto/buf.gen.yaml
echo "✓ generated Go gRPC contract -> orchestrator/internal/infrastructure/enginev1/"
