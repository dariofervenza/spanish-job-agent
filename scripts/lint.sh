#!/bin/sh
# The lint gates for both languages in one run, in the order CI runs them: Go, then Rust.
# The script does not stop at the first failure — the point of running it by hand is to know
# which gate failed. Exit status is 1 when anything failed, which is what CI gates on.
#
# The output is a terminal view, not a log: each group prints a header, each gate one line
# (a mark, the name, the seconds it took), and a summary table closes the run. A gate's
# output is captured and printed only when it failed — a passing clippy/golangci compile log
# is noise, a failing one is the finding. Colour appears on a terminal only; a pipe or a CI
# log gets the same text without escapes.
#
# Gates — Go (orchestrator): golangci-lint (.golangci.yml), gofmt -l, go vet.
#        Rust (engine):       cargo fmt --check, cargo clippy --all-targets -D warnings
#                             -W clippy::pedantic (the hardened gate).
#
# The Go gates need the generated gRPC contract AND the generated Ent entities on disk
# (the enginev1 + ent packages must typecheck), so this runs scripts/gen.sh +
# scripts/gen-ent.sh first. Set GEN=0 on a machine without buf / the plugins on PATH.
#
#   sh scripts/lint.sh
set -u
cd "$(dirname "$0")/.."

if [ -t 1 ]; then
    BOLD=$(printf '\033[1m')
    DIM=$(printf '\033[2m')
    RED=$(printf '\033[31m')
    GREEN=$(printf '\033[32m')
    CYAN=$(printf '\033[36m')
    OFF=$(printf '\033[0m')
else
    BOLD=''
    DIM=''
    RED=''
    GREEN=''
    CYAN=''
    OFF=''
fi

failed=''
buf=$(mktemp)
trap 'rm -f "$buf"' EXIT

group() {
    printf '\n%s%s▸ %s%s\n' "$BOLD" "$CYAN" "$1" "$OFF"
}

# One gate: one line on success, the captured output under the mark on failure. The tally
# feeds the summary table.
gate() {
    group_name=$1
    label=$2
    shift 2
    if [ -t 1 ]; then
        printf '  %s… %s%s%s' "$DIM" "$BOLD" "$label" "$OFF"
    fi
    started=$(date +%s)
    if "$@" >"$buf" 2>&1; then
        rc=0
    else
        rc=1
        failed="$failed $label"
    fi
    elapsed=$(( $(date +%s) - started ))
    if [ -t 1 ]; then
        printf '\r\033[K'
    fi
    if [ "$rc" -eq 0 ]; then
        printf '  %s✓%s %s%s%s %s(%ss)%s\n' "$GREEN" "$OFF" "$BOLD" "$label" "$OFF" "$DIM" "$elapsed" "$OFF"
    else
        printf '  %s✗%s %s%s%s %s(%ss)%s\n' "$RED" "$OFF" "$BOLD" "$label" "$OFF" "$DIM" "$elapsed" "$OFF"
        tail -n 40 "$buf" | sed "s/^/${DIM}    │${OFF} /"
    fi
    eval "gates_$group_name=\$(( \${gates_$group_name:-0} + 1 ))"
    eval "secs_$group_name=\$(( \${secs_$group_name:-0} + $elapsed ))"
    if [ "$rc" -eq 0 ]; then
        eval "ok_$group_name=\$(( \${ok_$group_name:-0} + 1 ))"
    fi
}

if [ "${GEN:-1}" = 1 ]; then
    group generate
    gate generate "gen.sh" sh scripts/gen.sh
    gate generate "gen-ent.sh" sh scripts/gen-ent.sh
fi

group go
cd orchestrator
gate go "golangci-lint" golangci-lint run ./...
gate go "gofmt -l" sh -c '[ -z "$(gofmt -l .)" ]'
gate go "go vet" go vet ./...
cd ..

group rust
cd engine
gate rust "cargo fmt --check" cargo fmt --check
gate rust "cargo clippy (hardened)" cargo clippy --all-targets -- -D warnings -W clippy::pedantic
cd ..

# The summary: one row per group that ran, then the verdict. A group with no gate (GEN=0
# skips generate) simply has no row.
printf '\n%s┌──────────┬───────┬──────┐%s\n' "$DIM" "$OFF"
printf '│ %-8s │ %-5s │ %-4s │\n' "group" "gates" "time"
printf '├──────────┼───────┼──────┤\n'
total=0
for g in generate go rust; do
    eval "n=\${gates_$g:-0}"
    if [ "$n" -gt 0 ]; then
        eval "o=\${ok_$g:-0}"
        eval "s=\${secs_$g:-0}"
        printf '│ %-8s │ %2s/%2s │ %3ss │\n' "$g" "$o" "$n" "$s"
        total=$(( total + n ))
    fi
done
printf '└──────────┴───────┴──────┘%s\n' "$OFF"

if [ -n "$failed" ]; then
    printf '  %s✗ failed:%s%s\n\n' "$RED" "$OFF" "$failed"
    exit 1
fi
printf '  %s✓ all %s gates passed%s\n\n' "$GREEN" "$total" "$OFF"
