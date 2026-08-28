#!/usr/bin/env bash
# Installs the workspace's JavaScript dependencies with bun.
#
#   install.sh <package-dir> [args...]
set -euo pipefail

package_dir="${1:-.}"
shift || true

root="${BUILD_WORKSPACE_DIRECTORY:?bun install must be started with 'bazel run', not 'bazel build'}"

cd "${root}/${package_dir}"
# --frozen-lockfile so a build never silently resolves a different dependency
# tree than the one committed. Pass --no-frozen-lockfile to update it.
exec "${root}/tools/bun/bun.sh" install --frozen-lockfile "$@"
