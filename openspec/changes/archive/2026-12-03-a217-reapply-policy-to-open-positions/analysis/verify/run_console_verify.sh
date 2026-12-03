#!/usr/bin/env bash
# a217 4.3 — 격리된 임시 경로에서 실제 tossctl 콘솔 + 실제 엔진 command service(합성 저널)를 띄우고 헤드리스 Chrome 으로 잼.
# 사용: run_console_verify.sh <git archive 로 푼 사본(tools/a217consoleverify/main.go 포함)> <작업 폴더> <결과 폴더>
# 운영 config · 저널 · 콘솔 · 컨테이너 · 토큰 무접근: 아래 env 가 testenv.Env 와 같은 경로를 전부 임시로 돌림.
set -euo pipefail
COPY=$(realpath "$1"); WORK=$(realpath -m "$2"); OUT=$(realpath -m "$3")
mkdir -p "$WORK" "$OUT"
export GOFLAGS="-trimpath -buildvcs=false" GOCACHE="$WORK/gocache"
( cd "$COPY" && go build -o "$WORK/a217consoleverify" ./tools/a217consoleverify && go build -o "$WORK/tossctl" ./cmd/tossctl )
CFG="$WORK/cfg"; mkdir -p -m 700 "$CFG"
export HOME="$WORK/home" XDG_CONFIG_HOME="$WORK/xdg-config" XDG_CACHE_HOME="$WORK/xdg-cache" XDG_DATA_HOME="$WORK/xdg-data" \
  TOSSOS_DATA_DIR="$WORK/tossos-data" TOSSCTL_OPENAPI_KEY="" TOSSCTL_OPENAPI_SECRET=""
mkdir -p "$HOME" "$XDG_CONFIG_HOME" "$XDG_CACHE_HOME" "$XDG_DATA_HOME" "$TOSSOS_DATA_DIR"
"$WORK/a217consoleverify" -dir "$CFG" > "$WORK/engine-side.log" 2>&1 &
ENGINE=$!
for _ in $(seq 1 100); do grep -q "ready" "$WORK/engine-side.log" && break; sleep 0.2; done
grep -q "ready" "$WORK/engine-side.log" || { cat "$WORK/engine-side.log"; kill $ENGINE; exit 1; }
PORT=$((47000 + $$ % 900))
"$WORK/tossctl" --config-dir "$CFG" console --port "$PORT" > "$WORK/console.log" 2>&1 &
CONSOLE=$!
trap 'kill $CONSOLE $ENGINE 2>/dev/null || true' EXIT
TOKEN=""
for _ in $(seq 1 150); do
  TOKEN=$(grep -o 'session=[A-Za-z0-9_-]*' "$WORK/console.log" | head -1 | cut -d= -f2 || true)
  [ -n "$TOKEN" ] && break; sleep 0.2
done
[ -n "$TOKEN" ] || { echo "no session token"; cat "$WORK/console.log"; exit 1; }
node "$(dirname "$0")/cdp_verify.mjs" "http://127.0.0.1:$PORT" "$TOKEN" "$OUT"
sed "s/session=[A-Za-z0-9_-]*/session=<redacted>/g" "$WORK/console.log" > "$OUT/console-stderr.txt"
cp "$WORK/engine-side.log" "$OUT/engine-side.txt"
