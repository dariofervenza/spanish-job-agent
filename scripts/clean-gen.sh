#!/bin/sh
# Remove what gen.sh / gen-ent.sh write: the generated Go protobuf / gRPC files
# and the generated Ent entities. They are gitignored, so deleting them is
# safe — `sh scripts/gen.sh` / `sh scripts/gen-ent.sh` write them again. The
# Rust half is not here: build.rs compiles it into target/ at build time (cargo
# clean removes that), so there is nothing generated to clean on the Rust side
# outside target/.
#
#   sh scripts/clean-gen.sh
set -e
cd "$(dirname "$0")/.."

rm -f orchestrator/internal/infrastructure/enginev1/normalization.pb.go \
      orchestrator/internal/infrastructure/enginev1/normalization_grpc.pb.go
echo "✓ removed generated Go gRPC contract"

# The Ent generated code is everything under orchestrator/ent/ EXCEPT the
# committed schema/ sources and generate.go (the .gitignore rule).
find orchestrator/ent -mindepth 1 -maxdepth 1 ! -name schema ! -name generate.go -exec rm -rf {} +
echo "✓ removed generated Ent entities (schema/ + generate.go kept)"
