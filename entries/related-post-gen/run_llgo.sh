#!/usr/bin/env bash
set -euo pipefail

# Mirror of the LLGo target wrapper for zupat/related_post_gen.
# Reuses upstream go/ and go_con/ sources verbatim under the Zero-Hack policy.
LLGO_BIN="${LLGO_BIN:-llgo}"
LLGO_OPT="${LLGO_OPT:--O2}"
UPSTREAM_DIR="${1:-.}"

if ! command -v "${LLGO_BIN}" >/dev/null 2>&1; then
  echo "error: ${LLGO_BIN} not found in PATH" >&2
  exit 1
fi

echo "Building go_llgo from ${UPSTREAM_DIR}/go with ${LLGO_BIN} ${LLGO_OPT}..."
(cd "${UPSTREAM_DIR}/go" && "${LLGO_BIN}" build "${LLGO_OPT}" -o related_llgo .)

echo "Building go_llgo_con from ${UPSTREAM_DIR}/go_con with ${LLGO_BIN} ${LLGO_OPT}..."
(cd "${UPSTREAM_DIR}/go_con" && "${LLGO_BIN}" build "${LLGO_OPT}" -o related_llgo_con .)

echo "Running go_llgo..."
(cd "${UPSTREAM_DIR}/go" && ./related_llgo)

echo "Running go_llgo_con..."
(cd "${UPSTREAM_DIR}/go_con" && ./related_llgo_con)
