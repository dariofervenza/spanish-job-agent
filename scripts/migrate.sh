#!/bin/sh
# Apply the Ent schema (Schema.Create — idempotent) to the database at
# storage.path and exit: the explicit migrate step for #6. The app also
# migrates on Open, so this is only needed for a pre-deploy / operator step
# (#24). Ent's runtime Schema.Create replaces #6's versioned SQL runner
# (owner amendment 2026-12-31: no down-migrations — re-opening an existing
# file is a no-op, nothing is ever deleted).
#
#   sh scripts/migrate.sh ../engine/config.yaml
set -e
cd "$(dirname "$0")/.."
cd orchestrator
config=${1:?"usage: sh scripts/migrate.sh <config.yaml>"}
go run ./cmd/entmigrate --config "$config"
