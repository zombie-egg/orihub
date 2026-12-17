#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export ORIHUB_ISOLATED_TEST=yes
exec deploy/run.sh
