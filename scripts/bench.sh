#!/usr/bin/env bash
set -euo pipefail

# The #173 benchmark suite as one command: the Go microbenchmarks behind the
# performance report (pkg/styles, pkg/router, pkg/flow, pkg/server, pkg/runtime,
# and any package that grows benchmarks later), with the metadata that makes one
# run comparable to another: date, Go version, OS/arch and CPU. Results go to
# bench-<date>.txt in the repo root and to the terminal. docs/benchmarks.md says
# how to read them.
#
#   scripts/bench.sh                        # 250 ms per benchmark, one pass, -cpu=1
#   BENCHTIME=1s COUNT=5 scripts/bench.sh   # a longer, steadier run
#   TASKSET=2 scripts/bench.sh              # pin to one CPU on Linux (what the
#                                           # #173 router and styles runs did)
#   docker run --rm -v "$PWD":/gox -w /gox golang:1.27 scripts/bench.sh
#
# Standard library only, like the report itself: go test -run '^$' -bench .
# -benchmem on ./pkg/...

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BENCHTIME="${BENCHTIME:-250ms}"
COUNT="${COUNT:-1}"
CPU="${CPU:-1}"

cd "${ROOT_DIR}"

# The CPU's name, best effort: the field /proc/cpuinfo fills on Linux, sysctl on macOS,
# or a note that it isn't known.
CPU_NAME="unknown"
if model="$(grep -m1 '^model name' /proc/cpuinfo 2>/dev/null | cut -d: -f2- | sed 's/^ *//')"; then
  CPU_NAME="${model:-unknown}"
elif model="$(sysctl -n machdep.cpu.brand_string 2>/dev/null)"; then
  CPU_NAME="${model:-unknown}"
fi

PIN=()
if [ -n "${TASKSET:-}" ] && command -v taskset >/dev/null 2>&1; then
  PIN=(taskset -c "${TASKSET}")
  CPU_NAME="${CPU_NAME} (pinned to CPU ${TASKSET})"
fi

OUT="bench-$(date +%Y%m%d-%H%M%S).txt"
{
  echo "# GoVex microbenchmarks (issue #173)"
  echo "# date:      $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "# go:        $(go version)"
  echo "# os/arch:   $(go env GOOS)/$(go env GOARCH)"
  echo "# cpu:       ${CPU_NAME}"
  echo "# command:   go test -run '^$' -bench . -benchmem -benchtime ${BENCHTIME} -count ${COUNT} -cpu ${CPU} ./pkg/..."
  echo
  "${PIN[@]}" go test -run '^$' -bench . -benchmem -benchtime "${BENCHTIME}" -count "${COUNT}" -cpu "${CPU}" ./pkg/...
} | tee "${OUT}"

echo
echo "wrote ${OUT}. Compare runs with benchstat OLD.txt NEW.txt (go install golang.org/x/perf/cmd/benchstat@latest),"
echo "or read the medians by hand, as docs/benchmarks.md describes."
