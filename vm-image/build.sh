#!/bin/bash
# build.sh - Build the Stockyard VM image
#
# Builds the image containing all development tools.
# Firecracker builds via Docker; the Apple `container` target builds
# natively with `container build` (Apple's BuildKit-shim builder, no Docker
# needed).
# stockyard-shell and stockyard-snapshot are NOT baked in —
# they're injected at deploy time so they can update independently.
#
# Usage:
#   ./build.sh                    # Build with default settings
#   IMAGE_NAME=my-image ./build.sh   # Custom image name
#   IMAGE_TAG=v1.0.0 ./build.sh      # Custom tag
#   TARGET=container ./build.sh      # Apple `container` target → stockyard.local/<name>:container

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}"

# Configuration with defaults
IMAGE_NAME="${IMAGE_NAME:-stockyard-vm}"
IMAGE_TAG="${IMAGE_TAG:-latest}"
VM_USER="${VM_USER:-mooby}"
VARIANT="${VARIANT:-ubuntu}"
# Build target stage: "firecracker" (default) or "container".
TARGET="${TARGET:-firecracker}"
# Platform for the container target (Apple Silicon → arm64).
PLATFORM="${PLATFORM:-linux/arm64}"

# Qualified OCI ref for the Apple `container` target (PRI-2178).
# Unqualified names are normalized to docker.io/library/<name> by
# containerd-style stores (false Docker Hub provenance) and are squattable
# on Docker Hub — anything that PULLS an unqualified ref asks Hub for it.
# stockyard.local declares "built here, never pulled".
# The Firecracker/rootfs pipeline is deliberately NOT qualified: its Docker
# tag is consumed locally by convert-to-rootfs.sh, and the Linux registry
# names images at `stockyard image import` time.
CONTAINER_IMAGE_REF="stockyard.local/${IMAGE_NAME}:container"

# Select Dockerfile based on variant
if [ "$VARIANT" = "alpine" ]; then
    DOCKERFILE="Dockerfile.alpine"
    # Default tag for alpine includes the variant
    if [ "$IMAGE_TAG" = "latest" ]; then
        IMAGE_TAG="alpine"
    fi
else
    DOCKERFILE="Dockerfile"
fi

echo "=== Building Stockyard VM Image ==="
echo "Variant: ${VARIANT}"
echo "Target:  ${TARGET}"
if [ "$TARGET" = "container" ]; then
    echo "Image: ${CONTAINER_IMAGE_REF}"
else
    echo "Image: ${IMAGE_NAME}:${IMAGE_TAG}"
fi
echo "VM User: ${VM_USER}"
echo "Dockerfile: ${DOCKERFILE}"
echo ""

# Build the image
if [ "$TARGET" = "container" ]; then
    echo "=== Building container target (${PLATFORM}) ==="
    # Apple's `container` ships a native builder (BuildKit shim in a builder
    # VM). Two quirks, both handled here:
    #  - Dockerfiles are capped at 16384 bytes (apple/container#735). When
    #    over, build from a comment-stripped copy: only top-level `#` comment
    #    lines are dropped, so the `# syntax=` directive and indented in-RUN
    #    shell comments survive and semantics are unchanged.
    #  - `-f` and the context dir must be absolute paths.
    BUILD_FILE="${SCRIPT_DIR}/${DOCKERFILE}"
    if [ "$(wc -c < "${BUILD_FILE}")" -gt 16384 ]; then
        mkdir -p "${SCRIPT_DIR}/output"
        STRIPPED="${SCRIPT_DIR}/output/Dockerfile.container"
        awk 'NR==1 || $0 !~ /^#/' "${BUILD_FILE}" > "${STRIPPED}"
        echo "(Dockerfile exceeds the builder's 16KB limit; using comment-stripped copy: ${STRIPPED})"
        BUILD_FILE="${STRIPPED}"
    fi
    container build \
        --build-arg VM_USER="${VM_USER}" \
        --target container \
        --platform "${PLATFORM}" \
        -t "${CONTAINER_IMAGE_REF}" \
        -f "${BUILD_FILE}" \
        "${SCRIPT_DIR}"
else
    echo "=== Building firecracker target ==="
    docker build \
        --build-arg VM_USER="${VM_USER}" \
        --target firecracker \
        -t "${IMAGE_NAME}:${IMAGE_TAG}" \
        -f "${DOCKERFILE}" \
        .
fi

echo ""
echo "=== Build Complete ==="
if [ "$TARGET" = "container" ]; then
    echo "Image: ${CONTAINER_IMAGE_REF}"
    echo ""
    echo "Next steps:"
    echo "  - Create a task from it:"
    echo "      stockyard run --name my-task"
    echo "  - (The image is already in Apple's container store — no load step)"
else
    echo "Image: ${IMAGE_NAME}:${IMAGE_TAG}"
    echo ""
    echo "Next steps:"
    echo "  - Convert to rootfs: IMAGE_TAG=${IMAGE_TAG} ./convert-to-rootfs.sh"
    echo "  - Run container:     docker run -it ${IMAGE_NAME}:${IMAGE_TAG} /bin/bash"
fi
