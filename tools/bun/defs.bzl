"""Thin bun wrappers for the JS/TS apps in this monorepo.

There is no bun ruleset in the Bazel Central Registry, so JS apps are driven
through `bazel run` targets that shell out to the developer's bun (version
pinned by //:.bun-version). Go and protobuf stay fully hermetic.

Usage in apps/web-client/BUILD.bazel:

    load("//tools/bun:defs.bzl", "bun_task")

    bun_task(name = "dev",   script = "dev")
    bun_task(name = "build", script = "build")
    bun_task(name = "test",  script = "test")
"""

load("@rules_shell//shell:sh_binary.bzl", "sh_binary")

def bun_task(name, script, package_dir = None, args = None, **kwargs):
    """Creates a `bazel run` target that runs `bun run <script>` in a package.

    Args:
        name: target name.
        script: package.json script to run.
        package_dir: workspace-relative directory of the package.json;
            defaults to the directory of the calling BUILD file.
        args: extra arguments appended to the bun invocation.
        **kwargs: forwarded to sh_binary.
    """
    pkg = package_dir if package_dir != None else native.package_name()
    runner = "_%s_runner.sh" % name
    native.genrule(
        name = "_%s_runner" % name,
        outs = [runner],
        cmd = """cat > $@ <<'SH'
#!/usr/bin/env bash
set -euo pipefail
cd "${{BUILD_WORKSPACE_DIRECTORY}}/{pkg}"
exec "${{BUILD_WORKSPACE_DIRECTORY}}/tools/bun/bun.sh" run {script} "$@"
SH
chmod +x $@""".format(pkg = pkg, script = script),
        executable = True,
    )
    sh_binary(
        name = name,
        srcs = [runner],
        args = args,
        tags = kwargs.pop("tags", []) + ["requires-network", "no-sandbox"],
        **kwargs
    )

def bun_install(name = "install", package_dir = None, **kwargs):
    """Creates a `bazel run` target that runs `bun install` in a package.

    Args:
        name: target name.
        package_dir: workspace-relative directory of the package.json;
            defaults to the directory of the calling BUILD file.
        **kwargs: forwarded to sh_binary.
    """
    pkg = package_dir if package_dir != None else native.package_name()
    runner = "_%s_runner.sh" % name
    native.genrule(
        name = "_%s_runner" % name,
        outs = [runner],
        cmd = """cat > $@ <<'SH'
#!/usr/bin/env bash
set -euo pipefail
cd "${{BUILD_WORKSPACE_DIRECTORY}}/{pkg}"
exec "${{BUILD_WORKSPACE_DIRECTORY}}/tools/bun/bun.sh" install --frozen-lockfile "$@"
SH
chmod +x $@""".format(pkg = pkg),
        executable = True,
    )
    sh_binary(
        name = name,
        srcs = [runner],
        tags = kwargs.pop("tags", []) + ["requires-network", "no-sandbox"],
        **kwargs
    )
