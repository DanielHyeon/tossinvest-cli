#!/usr/bin/env python3
# a233 로트 D 둘째 묶음 — 가드를 넣기 전에 「그 가드가 거부할 정상 입력」 을 셈(브리프 r1d2 ④-4 · ⑥ 새로 넣는 것 1).
# 틀은 r1d_dupscan/scan.py 와 같음: 사본(<워크트리>/tools/a233-r1d2-scan-<pid>)에 계측만 넣고 시험 전건(go test -count=1 .)을 돌림 · 앵커 1회 일치 단언 ·
# 메모리 상한 6G · 사본은 끝에 지움 · 원본은 읽기만.
#   host — sourceRecorder.RoundTrip 첫 줄에서 요청의 (메서드 · scheme · host · port · 경로)와, 그 기록 전송을 끼운 공식 클라이언트의 기준 주소
#          (openRecordedOfficial 이 연 클라이언트의 BaseURL — 계측이 그 자리에서 적음)를 적음. 기준 주소가 있는 기록 전송에서 scheme · host · port 중
#          하나라도 다른 요청 수가 「호스트 검사가 거절할 정상 요청」 임(0 이어야 넣음). 기준 주소가 없는 기록 전송(시험이 직접 만든 것)은 시험별 호스트 집합을 찍음.
#   bar  — regular 가 네 가격 · 거래량을 다 읽은 정규장 봉(값 결함 아님)마다 고가 < 저가 여부를 적음(가드가 거절할 정상 봉 — 0 이어야 넣음).
#          참고로 넓은 관계(저가 ≤ 시가 · 종가 ≤ 고가) 위반 봉 수도 셈(넣지 않는 검사 — 5.2 실측 뒤 판정).
# 양성 대조: 계측이 실제로 잡는지 — 사본에 지어낸 시험 하나를 더해 그 시험만 돌림(host: 기준 주소와 다른 호스트로 보낸 요청 1, bar: 고가 < 저가 봉 1).
# 실행: python3 -I <this> <워크트리 루트> host|bar [pos]   (실호출 0 — 시험은 httptest 로컬 서버 · 지어낸 입력만)
import collections, json, os, shutil, subprocess, sys, tempfile

WT = os.path.abspath(sys.argv[1])
MODE = sys.argv[2]
POS = len(sys.argv) > 3 and sys.argv[3] == "pos"
assert MODE in ("host", "bar")
PKG = os.path.join(WT, "tools/a233-lane-paper-compare")
D = os.path.join(WT, "tools", f"a233-r1d2-scan-{os.getpid()}")
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

NAMEFN = '''
func scanTestName() string {
	name := "?"
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	for {
		f, more := fr.Next()
		fn := f.Function[strings.LastIndex(f.Function, "/")+1:]
		if parts := strings.SplitN(fn, ".", 3); len(parts) >= 2 && strings.HasPrefix(parts[1], "Test") {
			name = parts[1]
		}
		if !more {
			break
		}
	}
	return name
}

var scanMu sync.Mutex

func scanWrite(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	scanMu.Lock()
	defer scanMu.Unlock()
	f, err := os.OpenFile(os.Getenv("A233_SCAN_OUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\\n')); err != nil {
		panic(err)
	}
}
'''

HOSTF = '''package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
)

// 사본 전용 계측 — 기록 전송마다 그 클라이언트의 기준 주소, 요청마다 주소 조각을 적음.
var scanOrigins = map[*sourceRecorder]string{}

func scanSetOrigin(r *sourceRecorder, base string) {
	scanMu.Lock()
	scanOrigins[r] = base
	scanMu.Unlock()
}

func scanReq(r *sourceRecorder, req *http.Request) {
	scanMu.Lock()
	o := scanOrigins[r]
	scanMu.Unlock()
	row := map[string]any{"T": scanTestName(), "M": req.Method, "Sc": req.URL.Scheme, "H": req.URL.Hostname(), "P": req.URL.Port(), "Path": req.URL.Path, "O": o}
	if o != "" {
		u, err := url.Parse(o)
		row["Match"] = err == nil && u.Scheme == req.URL.Scheme && u.Hostname() == req.URL.Hostname() && u.Port() == req.URL.Port()
	}
	scanWrite(row)
}
''' + NAMEFN

BARF = '''package main

import (
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"sync"
)

// 사본 전용 계측 — 값 결함 아닌 정규장 봉마다 고가 < 저가 · 넓은 관계 위반을 적음.
func scanBar(mb minuteBar) {
	inv := mb.high.Cmp(mb.low) < 0
	wide := mb.open.Cmp(mb.low) < 0 || mb.open.Cmp(mb.high) > 0 || mb.close.Cmp(mb.low) < 0 || mb.close.Cmp(mb.high) > 0
	scanWrite(map[string]any{"T": scanTestName(), "Inv": inv, "Wide": wide, "Ts": mb.raw.Timestamp})
}
''' + NAMEFN

# 양성 대조 시험(사본에만) — 지어낸 값 · 로컬 서버만.
HOSTPOS = '''package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

func TestZZScanHostPositive(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	a := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer a.Close()
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer b.Close()
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "openapi-credentials.json"), []byte(fmt.Sprintf(`{"apiKey":%q,"secretKey":%q}`, "k-made-up", "s-made-up")), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "openapi-token.json"), []byte(`{"access_token":"t","expires_at":"2999-01-01T00:00:00Z"}`), 0o600)
	rec := &sourceRecorder{now: time.Now}
	if _, err := openRecordedOfficial(dir, rec, http.DefaultTransport, official.WithBaseURL(a.URL)); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodGet, b.URL+"/api/v1/candles", nil)
	if resp, err := rec.RoundTrip(req); err == nil {
		resp.Body.Close()
	}
}
'''

BARPOS = '''package main

import "testing"

func TestZZScanBarPositive(t *testing.T) {
	cal := SessionDay{Market: MarketKR, Day: "2027-01-04", Open: "09:00", Close: "15:30"}
	_, _, _ = regular(cal, []Bar{{Timestamp: "2027-01-04T09:01:00+09:00", Open: "100", High: "99", Low: "101", Close: "100", Volume: "1"}})
}
'''


def main():
    assert not os.path.exists(D)
    shutil.copytree(PKG, D)
    fd, out = tempfile.mkstemp(prefix="r1d2-scan-", suffix=".jsonl")
    os.close(fd)
    try:
        if MODE == "host":
            edits = [("source_record.go", "func (r *sourceRecorder) RoundTrip(req *http.Request) (*http.Response, error) {\n",
                      "func (r *sourceRecorder) RoundTrip(req *http.Request) (*http.Response, error) {\n\tscanReq(r, req)\n"),
                     ("run_cmd.go", "\treturn officialOpen(configDir, opts...)\n}",
                      "\tc, err := officialOpen(configDir, opts...)\n\tif err == nil {\n\t\tscanSetOrigin(rec, c.BaseURL())\n\t}\n\treturn c, err\n}"),
                     # 계측이 BaseURL 을 쓰므로 이름 화이트리스트 census(static_official_test.go)에 그 이름 하나를 더함 — 첫 판(2026-12-15)은 이것 없이 그 시험 하나로 RED 였음.
                     ("static_official_test.go", '\t"official.Client",\n', '\t"official.Client",\n\t"official.Client.BaseURL",\n')]
            hook, pos = HOSTF, HOSTPOS
        else:
            edits = [("session.go", "\t\tif mb.bad != nil {\n\t\t\tmb.open, mb.high, mb.low, mb.close = nil, nil, nil, nil\n\t\t}\n",
                      "\t\tif mb.bad == nil {\n\t\t\tscanBar(mb)\n\t\t}\n\t\tif mb.bad != nil {\n\t\t\tmb.open, mb.high, mb.low, mb.close = nil, nil, nil, nil\n\t\t}\n")]
            hook, pos = BARF, BARPOS
        for f, old, new in edits:
            p = os.path.join(D, f)
            s = open(p, encoding="utf-8").read()
            assert s.count(old) == 1, ("anchor", f)
            open(p, "w", encoding="utf-8").write(s.replace(old, new))
        open(os.path.join(D, "zz_scan.go"), "w", encoding="utf-8").write(hook)
        run = []
        if POS:
            open(os.path.join(D, "zz_scan_pos_test.go"), "w", encoding="utf-8").write(pos)
            run = ["-run", "^TestZZScan"]
        r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1"] + run + ["."], cwd=D, env=dict(os.environ, A233_SCAN_OUT=out),
                           capture_output=True, text=True, timeout=1800)
        tail = (r.stdout + r.stderr).strip().splitlines()
        print("go test rc", r.returncode, tail[-1:] if tail else [])
        if r.returncode != 0:
            print("\n".join(tail[-30:]))
            sys.exit("suite failed — results invalid")
        rows = [json.loads(l) for l in open(out, encoding="utf-8")]
        if MODE == "host":
            withO = [x for x in rows if x["O"]]
            noO = [x for x in rows if not x["O"]]
            bad = [x for x in withO if not x["Match"]]
            print(f"RoundTrip 요청 {len(rows)} · 기준 주소 있는 기록 전송의 요청 {len(withO)} · 그중 scheme·host·port 불일치 {len(bad)}")
            print("기준 주소 있는 요청의 (메서드, 경로 머리) 분포:", dict(collections.Counter((x["M"], "/".join(x["Path"].split("/")[:4])) for x in withO).most_common(12)))
            print("기준 주소 있는 요청의 시험 수:", len({x["T"] for x in withO}), "· 기준 주소 scheme 집합:", sorted({x["O"].split(":")[0] for x in withO}))
            for x in bad[:10]:
                print("  MISMATCH", x["T"], x["M"], x["Sc"], x["H"], x["P"], x["Path"], "origin", x["O"])
            by = collections.defaultdict(set)
            for x in noO:
                by[x["T"]].add((x["Sc"], x["H"], x["P"]))
            print(f"기준 주소 없는 기록 전송(시험이 직접 만듦)의 요청 {len(noO)} · 시험 {len(by)}:")
            for t, hs in sorted(by.items()):
                print(f"  {t}: 서로 다른 (scheme, host, port) {len(hs)}개")
            sys.exit(0 if POS or not bad else 1)
        inv = [x for x in rows if x["Inv"]]
        wide = [x for x in rows if x["Wide"]]
        print(f"값 결함 아닌 정규장 봉 {len(rows)} · 시험 {len({x['T'] for x in rows})}개")
        print(f"고가 < 저가 {len(inv)} · 시험 {sorted({x['T'] for x in inv})[:12]}")
        print(f"(참고 · 넣지 않는 검사) 넓은 관계 위반 {len(wide)} · 시험 {len({x['T'] for x in wide})}개 {sorted({x['T'] for x in wide})[:12]}")
        sys.exit(0 if POS or not inv else 1)
    finally:
        shutil.rmtree(D, ignore_errors=True)
        os.remove(out)


main()
