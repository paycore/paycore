"""Thin bun wrappers for the JS/TS apps in this monorepo.

There is no bun ruleset in the Bazel Central Registry, so JS apps are driven
through `bazel run` targets that shell out to the developer's bun (version
pinned by //:.bun-version). Go and protobuf stay fully hermetic.

Usage in apps/web-client/BUILD.bazel:

    load("//tools/bun:defs.bzl", "bun_task")

    bun_task(name = "dev",   script = "dev")
    bun_task(name = "build", script = "build")
"""

load("@rules_shell//shell:sh_binary.bzl", "sh_binary")

# These targets operate on the source tree and fetch from the network, so they
# are never part of a sandboxed build.
_TAGS = [
    "manual",
    "no-sandbox",
    "requires-network",
]

def bun_task(name, script = None, package_dir = None, args = None, **kwargs):
    """Creates a `bazel run` target that runs `bun run <script>` in a package.

    Args:
        name: target name.
        script: package.json script to run; defaults to the target name.
        package_dir: workspace-relative directory of the package.json;
            defaults to the directory of the calling BUILD file.
        args: extra arguments appended after the script name.
        **kwargs: forwarded to sh_binary.
    """
    sh_binary(
        name = name,
        srcs = ["//tools/bun:run.sh"],
        args = [
            package_dir if package_dir != None else native.package_name(),
            script if script != None else name,
        ] + (args or []),
        tags = _TAGS + kwargs.pop("tags", []),
        **kwargs
    )

def bun_install(name = "install", package_dir = None, **kwargs):
    """Creates a `bazel run` target that runs `bun install` in a package.

    Args:
        name: target name.
        package_dir: workspace-relative directory to install from; defaults to
            the directory of the calling BUILD file. For a bun workspace this
            is normally the repository root.
        **kwargs: forwarded to sh_binary.
    """
    sh_binary(
        name = name,
        srcs = ["//tools/bun:install.sh"],
        args = [package_dir if package_dir != None else native.package_name()],
        tags = _TAGS + kwargs.pop("tags", []),
        **kwargs
    )
