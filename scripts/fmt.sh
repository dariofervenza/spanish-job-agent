#!/bin/sh
# Apply formatting (write, not check): gofmt -w + cargo fmt. The write-side mirror of the
# fmt gates in lint.sh.
#
#   sh scripts/fmt.sh
set -e
cd "$(dirname "$0")/.."

(cd orchestrator && gofmt -w .)
(cd engine && cargo fmt)
echo "✓ formatted (gofmt + cargo fmt)"
