#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export PATH="$PWD/.local/go/bin:$PATH"
case "$(docker info --format '{{.Architecture}}')" in
  arm64|aarch64) arch=arm64;;
  x86_64|amd64) arch=amd64;;
  *) echo "需要 arm64 或 amd64 Docker"; exit 1;;
esac
mkdir -p .local/linux
(cd server; CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o ../.local/linux/orihub .)
chmod 755 .local/linux/orihub
# The scratch image needs trust roots for the HTTPS map service.
deploy/db.sh cp redis:/etc/ssl/certs/ca-certificates.crt .local/linux/ca-certificates.crt
chmod 644 .local/linux/ca-certificates.crt
docker build -f deploy/Dockerfile -t orihub-local:demo .
deploy/db.sh --profile web up --no-deps -d --force-recreate web
