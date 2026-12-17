#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if curl -sf http://127.0.0.1:8766/api/health >/dev/null; then echo '测试端口 8766 已占用'; exit 1; fi
set -a; . ./.env; set +a
start(){
 tests/launch.sh >>.local/testapi.log 2>&1 &
 pid=$!
 trap 'kill "$pid" 2>/dev/null || true' EXIT
 n=0
 until curl -sf http://127.0.0.1:8766/api/health >/dev/null; do sleep .2; n=$((n+1)); if [ "$n" -ge 80 ]; then tail .local/testapi.log; exit 1; fi; done
}
stop(){
 kill "$pid"; wait "$pid" 2>/dev/null || true
 trap - EXIT
}
if [ "${1:-}" = "maps" ]; then
 : "${AMAP_WEB_KEY:?请先配置高德 Web 端 Key}" "${AMAP_JS_CODE:?请先配置高德安全密钥}"
 tests/isolated.sh
 start
 node tests/maps.mjs
 stop
 exit 0
fi
if [ "${1:-}" != "browser" ]; then
 tests/isolated.sh
 start
 node tests/api.mjs
 stop
 start
 node tests/api.mjs restart
 stop
fi
if [ "${1:-}" != "api" ]; then
 tests/isolated.sh
 start
 node tests/browser.mjs
 node tests/addresses.mjs
 node tests/responsive.mjs
 node tests/keyboard.mjs
 stop
fi
