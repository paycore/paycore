#!/usr/bin/env bash
# Locate a usable bun and exec it.
#
# bun is intentionally NOT hermetic here: there is no bun ruleset in the Bazel
# Central Registry yet, so the frontend apps shell out to the developer's bun.
# The version is pinned in .bun-version and checked below so CI and laptops
# agree.
set -euo pipefail

BUN="${BUN_BIN:-}"
if [[ -z "${BUN}" ]]; then
  if command -v bun >/dev/null 2>&1; then
    BUN="$(command -v bun)"
  elif [[ -x "${HOME}/.bun/bin/bun" ]]; then
    BUN="${HOME}/.bun/bin/bun"
  else
    echo "error: bun not found. Install it with:  curl -fsSL https://bun.sh/install | bash" >&2
    echo "       or set BUN_BIN=/path/to/bun" >&2
    exit 127
  fi
fi

WORKSPACE_DIR="${BUILD_WORKSPACE_DIRECTORY:-$(pwd)}"
PIN_FILE="${WORKSPACE_DIR}/.bun-version"
if [[ -f "${PIN_FILE}" ]]; then
  want="$(tr -d '[:space:]' < "${PIN_FILE}")"
  have="$("${BUN}" --version 2>/dev/null | tr -d '[:space:]')"
  if [[ -n "${want}" && "${have}" != "${want}" ]]; then
    echo "warning: bun ${have} in use but .bun-version pins ${want} (bun upgrade --to ${want})" >&2
  fi
fi

exec "${BUN}" "$@"
