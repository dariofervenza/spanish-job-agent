#!/bin/sh
# Generate the Ent entities from orchestrator/ent/schema — the source of truth
# for the persistence schema (the owner's Ent-native migration of #6). The
# generated files are GITIGNORED (same rule as the Go gRPC stubs), so any
# build / test / lint on a fresh tree must run this first; scripts/test.sh and
# scripts/lint.sh run it in their generate group.
#
# The entc codegen is a module tool directive (go.mod: `tool entgo.io/ent/
# cmd/entc`) — no separate plugin install, just the Go toolchain (and a warm
# module cache or network for the first run).
#
#   sh scripts/gen-ent.sh
set -e
cd "$(dirname "$0")/.."
cd orchestrator
go generate ./ent
echo "✓ generated Ent entities -> orchestrator/ent/"
