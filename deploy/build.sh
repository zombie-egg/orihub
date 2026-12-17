#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export PATH="$PWD/.local/go/bin:$PATH"
cd server
go build -o ../.local/orihub .
