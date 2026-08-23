#!/bin/bash
set -e

usage() {
  echo "Usage: bash build_benzhi_docker.sh <image_name> [platform]"
  echo ""
  echo "  image_name   Docker 镜像名（默认 my-project）"
  echo "  platform     构建平台（默认 linux/amd64；可选 linux/arm64）"
  echo ""
  echo "示例:"
  echo "  bash build_benzhi_docker.sh my-project linux/amd64"
  echo "  bash build_benzhi_docker.sh my-project linux/arm64"
}

IMAGE_NAME=${1:-my-project}
DOCKER_PLATFORM=${2:-linux/amd64}

docker build --platform "$DOCKER_PLATFORM" -f benzhi.Dockerfile -t "$IMAGE_NAME" .

echo ""
echo "✅ Docker image '$IMAGE_NAME' built successfully!"
echo ""
echo "📋 Next steps (for testing):"
echo "  • Interactive shell：docker run -it $IMAGE_NAME:latest"
echo "  • Smoke test：docker run --rm $IMAGE_NAME:latest /app/forceenv --smoke-test"
