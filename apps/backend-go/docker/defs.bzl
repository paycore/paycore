"""Container images for the Go services, built hermetically by Bazel.

The Dockerfiles next to this file build the same binaries for developers who
do not have Bazel; these targets are what CI and deployment use, because they
are reproducible and do not need a Docker daemon to build.
"""

load("@rules_go//go:def.bzl", "go_cross_binary")
load("@rules_oci//oci:defs.bzl", "oci_image", "oci_image_index", "oci_load", "oci_push")
load("@rules_pkg//pkg:tar.bzl", "pkg_tar")

# The architectures the services are published for.
PLATFORMS = {
    "linux_amd64": "@rules_go//go/toolchain:linux_amd64",
    "linux_arm64": "@rules_go//go/toolchain:linux_arm64",
}

def go_service_image(name, binary, repository, exposed_ports = None, entrypoint_args = None):
    """Builds multi-architecture images for one Go binary.

    Creates, for a service named `api`:

      //apps/backend-go/docker:api_image        the multi-arch image index
      //apps/backend-go/docker:api_load         `bazel run` to load into Docker
      //apps/backend-go/docker:api_push         `bazel run` to push

    Args:
        name: service name, e.g. "api".
        binary: the go_binary label to package.
        repository: registry repository to push to.
        exposed_ports: ports to declare on the image.
        entrypoint_args: default arguments appended to the entrypoint.
    """
    images = []

    for platform_name, platform in PLATFORMS.items():
        cross = "{}_{}_binary".format(name, platform_name)
        go_cross_binary(
            name = cross,
            platform = platform,
            target = binary,
        )

        layer = "{}_{}_layer".format(name, platform_name)
        pkg_tar(
            name = layer,
            srcs = [":" + cross],
            # The binary lands at /<name> so the entrypoint is stable across
            # architectures.
            package_dir = "/",
            remap_paths = {"/" + cross: "/" + name},
        )

        image = "{}_{}_image".format(name, platform_name)
        oci_image(
            name = image,
            base = "@distroless_base",
            entrypoint = ["/" + name] + (entrypoint_args or []),
            exposed_ports = exposed_ports,
            tars = [":" + layer],
            # Distroless "nonroot": the services never run as root.
            user = "nonroot",
            workdir = "/",
        )
        images.append(":" + image)

    oci_image_index(
        name = name + "_image",
        images = images,
    )

    # Loads the host-architecture image into the local Docker daemon.
    oci_load(
        name = name + "_load",
        image = ":{}_linux_amd64_image".format(name),
        repo_tags = ["{}:latest".format(repository.split("/")[-1])],
        tags = ["manual"],
    )

    oci_push(
        name = name + "_push",
        image = ":" + name + "_image",
        remote_tags = ["latest"],
        repository = repository,
        tags = ["manual"],
    )
