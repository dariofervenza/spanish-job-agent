#!/bin/sh
# Remove what gen.sh writes: the generated Go protobuf / gRPC files. They are gitignored,
# so deleting them is safe — `sh scripts/gen.sh` writes them again. The Rust half is not
# here: build.rs compiles it into target/ at build time (cargo clean removes that), so
# there is nothing generated to clean on the Rust side outside target/.
#
#   sh scripts/clean-gen.sh
set -e
cd "$(dirname "$0")/.."

rm -f orchestrator/internal/infrastructure/enginev1/normalization.pb.go \
      orchestrator/internal/infrastructure/enginev1/normalization_grpc.pb.go
echo "✓ removed generated Go gRPC contract"
