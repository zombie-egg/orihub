#!/bin/sh
# Run only on disposable development simulators. The local integration service must be seeded.
set -eu
cd "$(dirname "$0")/.."
umask 077
if [ "$#" -eq 0 ]; then
  echo '用法: ios/check-layout.sh <模拟器 UDID> [更多模拟器 UDID]' >&2
  exit 2
fi
if curl -sf http://127.0.0.1:8766/api/health >/dev/null; then
  echo '测试端口 8766 已被占用' >&2
  exit 1
fi
test -x .local/orihub || { echo '请先运行 ./orihub test' >&2; exit 1; }
. ./.env
tests/launch.sh >.local/layout-api.log 2>&1 &
api=$!
trap 'kill "$api" 2>/dev/null || true' EXIT
for _ in $(seq 1 80); do
  if curl -sf http://127.0.0.1:8766/api/health >/dev/null; then break; fi
  sleep .25
done
curl -fsS http://127.0.0.1:8766/api/health >/dev/null
export TEST_RUNNER_ORIHUB_SIM_LAYOUT=1
export TEST_RUNNER_ORIHUB_STUDENT="${DEMO_PASSWORD:-Orihub2026!}"
export TEST_RUNNER_ORIHUB_COURIER="$TEST_RUNNER_ORIHUB_STUDENT"
result=0
for id in "$@"; do
  case "$id" in *[!A-Fa-f0-9-]*|'') exit 2;; esac
  stop_after_test=false
  if xcrun simctl list devices available | grep -Fq "($id) (Shutdown)"; then
    stop_after_test=true
  fi
  path="$PWD/.local/layout-$id-$(date +%s)"
  if xcodebuild -project ios/Orihub.xcodeproj -scheme Orihub -configuration Debug \
    -destination "platform=iOS Simulator,id=$id" -derivedDataPath "$PWD/.local/SimDerived" \
    -parallel-testing-enabled NO -resultBundlePath "$path.xcresult" \
    -only-testing:OrihubUITests/FlowTests/testSimulatorLayout test >"$path.log" 2>&1; then
    grep 'Orihub simulator screen' "$path.log"
    echo "PASS $path.xcresult"
  else
    echo "FAIL $path.log"
    result=1
  fi
  if [ "$stop_after_test" = true ]; then
    xcrun simctl shutdown "$id" >/dev/null 2>&1 || true
  fi
done
exit "$result"
