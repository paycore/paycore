#!/usr/bin/env bash
# Runs a package.json script in a workspace package with bun.
#
# Invoked by the bun_task targets in //tools/bun:defs.bzl as:
#   run.sh <package-dir> <script> [args...]
set -euo pipefail

if [[ $# -lt 2 ]]; then
  echo "usage: run.sh <package-dir> <script> [args...]" >&2
  exit 64
fi

package_dir="$1"
script="$2"
shift 2

# bazel run sets BUILD_WORKSPACE_DIRECTORY to the workspace root. These targets
# operate on the source tree by design: a dev server writes caches and expects
# to watch the real files.
root="${BUILD_WORKSPACE_DIRECTORY:?bun tasks must be started with 'bazel run', not 'bazel build'}"

cd "${root}/${package_dir}"
exec "${root}/tools/bun/bun.sh" run "${script}" "$@"
