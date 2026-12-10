#!/usr/bin/env bash
# Manager: <repo> 의 <ref> 도구 사본에서 패키지 시험 전체 + 실제 자료 판정을 돌림. 사본은 저장소 안 tools/ 아래 pid 붙은 폴더.
set -euo pipefail
REPO="$1"; REF="$2"; TAG="$3"   # 사용: run_real.sh <워크트리> <ref> <꼬리표>
SELF=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)   # 이 폴더(시험 파일의 자리 — 유도)
HERE=${W3CA8_SCRATCH:-$(mktemp -d)}                      # 시험 출력(json)을 둘 곳
STORE="$HOME/.local/share/tossos-a233-w3cd"
DST="$REPO/tools/a233-w3ca8mgr-real-$$"
TMP=$(mktemp -d); trap 'rm -rf "$DST" "$TMP"' EXIT
S0=$(git -C "$REPO" status --porcelain); H0=$(git -C "$REPO" rev-parse HEAD)
git -C "$REPO" archive "$REF" tools/a233-lane-paper-compare | tar -x -C "$TMP"
mv "$TMP/tools/a233-lane-paper-compare" "$DST"
cd "$DST"
CAP="systemd-run --user --scope --quiet -p MemoryMax=6G -p MemorySwapMax=0 -p OOMPolicy=continue"
$CAP rtk proxy go test -count=1 -json . > "$HERE/test-$TAG.json" 2>&1 || echo "go test rc=$?"
python3 -I - "$HERE/test-$TAG.json" <<'PY'
import json,sys,collections
top=collections.Counter(); sub=collections.Counter()
for l in open(sys.argv[1]):
    try: e=json.loads(l)
    except Exception: continue
    if e.get("Test") and e.get("Action") in ("pass","fail","skip"):
        (sub if "/" in e["Test"] else top)[e["Action"]]+=1
print("최상위 시험:", dict(top), "· 하위 시험:", dict(sub))
PY
$CAP rtk proxy go vet . ; echo "vet rc=$?"; echo "gofmt: [$(gofmt -l . | tr '\n' ' ')]"
tail -n +3 "$SELF/zz_w3ca8_real_test.go" > zz_w3ca8_real_test.go   # 머리의 //go:build ignore 두 줄을 떼고 사본에 넣음
W3CA8_IN="$STORE/audit-2025.jsonl" W3CA8_OUT="$STORE/w3ca8-tool-verdicts-$TAG.tsv" $CAP rtk proxy go test -count=1 -run '^TestZZW3ca8Real$' -v . 2>&1 | grep -E 'W3CA8|^(ok|FAIL|---|panic)' || true
cd /; rm -rf "$DST"
[ "$(git -C "$REPO" status --porcelain)" = "$S0" ] && [ "$(git -C "$REPO" rev-parse HEAD)" = "$H0" ] && echo "host unchanged"
