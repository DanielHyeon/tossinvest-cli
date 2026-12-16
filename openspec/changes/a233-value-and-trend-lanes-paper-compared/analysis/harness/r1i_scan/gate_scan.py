#!/usr/bin/env python3
# a233 r1i 2부 사전 실측 — 「검증을 진입 조건으로」 가 거부할 정상 입력을 셈(브리프 「거부할 정상 입력을 먼저 셈」).
# 패키지를 사본(tools/a233-r1i-scan-<pid>/)에 떠서 Run · Report · runCommand 를 감싼 계측을 넣고 시험 전건을 돌림.
# 감싼 함수는 원래 함수를 부르기 전에 상태 루트를 검증(두 시장 · 첫 단계부터 다시 계산 · signals.json · accounts.json 바이트 대조 —
# 지금 Verify 와 같은 규칙, 단계 0 은 통과)하고 (호출자 · 시험 이름 · 검증 결과 · 원래 호출의 오류 유무)를 한 줄씩 적음.
# runCommand 는 진입 조건이 들어갈 자리(클라이언트를 열기 전 — stageRulesStamp 바로 앞)에서 잼.
# 실행: python3 -I <this> <워크트리 루트> <출력 파일>   (실호출 0 — 시험은 지어낸 입력 · httptest 만 씀, 상한 6G)
import os, re, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
OUT = os.path.abspath(sys.argv[2])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
CP = os.path.join(ROOT, "tools", f"a233-r1i-scan-{os.getpid()}")
LOG = CP + ".log"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

GEN = r'''package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
)

// scanTest 는 호출 스택에서 시험 함수 이름을 찾음.
func scanTest() string {
	pc := make([]uintptr, 64)
	n := runtime.Callers(2, pc)
	fr := runtime.CallersFrames(pc[:n])
	for {
		f, more := fr.Next()
		if i := strings.LastIndex(f.Function, ".Test"); i >= 0 {
			return f.Function[i+1:]
		}
		if !more {
			return "?"
		}
	}
}

// scanVerify 는 지금 Verify 와 같은 규칙(단계 0 은 통과)으로 상태를 검증함.
func scanVerify(root string) (int, string) {
	n := 0
	for _, m := range []Market{MarketKR, MarketUS} {
		refs, err := marketStages(root, m)
		if err != nil {
			return n, "stages: " + err.Error()
		}
		prev := NewLedger()
		for _, ref := range refs {
			stored, err := readStage(ref)
			if err != nil {
				return n, fmt.Sprintf("unreadable %s %s %s: %v", m, ref.day, ref.stage, err)
			}
			got, next, err := computeStage(prev, m, ref.day, ref.stage, stored[0])
			if err != nil {
				return n, fmt.Sprintf("recompute %s %s %s: %v", m, ref.day, ref.stage, err)
			}
			for i := 1; i < len(stateFiles); i++ {
				if !bytes.Equal(got[i], stored[i]) {
					return n, fmt.Sprintf("mismatch %s %s %s/%s: %s", m, ref.day, ref.stage, stateFiles[i], firstDiff(i, got[i], stored[i]))
				}
			}
			prev = next
			n++
		}
	}
	return n, ""
}

func scanLog(caller, root string) func(err error) {
	n, why := scanVerify(root)
	t := scanTest()
	return func(err error) {
		f, e := os.OpenFile(os.Getenv("A233_SCAN_LOG"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if e != nil {
			return
		}
		defer f.Close()
		v := "OK"
		if why != "" {
			v = "FAIL " + strings.ReplaceAll(why, "\n", " ")
		}
		res := "call-ok"
		if err != nil {
			res = "call-err " + strings.ReplaceAll(err.Error(), "\n", " ")
		}
		fmt.Fprintf(f, "%s\t%s\tstages=%d\t%s\t%s\n", caller, t, n, v, res)
	}
}

func Run(root string, m Market, day, stage string, tradingDays []string, sup Supplier) error {
	done := scanLog("Run", root)
	err := scanRunOrig(root, m, day, stage, tradingDays, sup)
	done(err)
	return err
}

func Report(root, asOf string) (string, error) {
	done := scanLog("Report", root)
	s, err := scanReportOrig(root, asOf)
	done(err)
	return s, err
}

func runCommand(vals map[string]string, state string, stdout io.Writer) error {
	scanGatePos = nil
	err := scanRunCommandOrig(vals, state, stdout)
	if scanGatePos != nil {
		scanGatePos(err)
	}
	return err
}

var scanGatePos func(error)
'''

SUBS = [
    ("state.go", "func Run(root string, m Market", "func scanRunOrig(root string, m Market"),
    ("report.go", "func Report(root, asOf string)", "func scanReportOrig(root, asOf string)"),
    ("run_cmd.go", "func runCommand(vals map[string]string", "func scanRunCommandOrig(vals map[string]string"),
    # 진입 조건 자리(클라이언트를 열기 전 — 단계 순서 거부 뒤, 판 만들기 앞)
    ("run_cmd.go", "\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n\tvar ds *discSession",
     "\tscanGatePos = scanLog(\"runCommand\", state)\n\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n\tvar ds *discSession"),
]


def main():
    if any(d.startswith("a233-r1i-scan-") for d in os.listdir(os.path.join(ROOT, "tools"))):
        sys.exit("stale scan copy under tools/ — remove it first")
    try:
        shutil.copytree(PKG, CP)
        for f, old, new in SUBS:
            p = os.path.join(CP, f)
            s = open(p, encoding="utf-8").read()
            assert s.count(old) == 1, (f, old[:50], s.count(old))
            open(p, "w", encoding="utf-8").write(s.replace(old, new))
        open(os.path.join(CP, "zz_scan_gen.go"), "w", encoding="utf-8").write(GEN)
        env = dict(os.environ, A233_SCAN_LOG=LOG)
        r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-v", "."], cwd=CP, env=env,
                           capture_output=True, text=True, timeout=1200)
        tail = (r.stdout + r.stderr).strip().splitlines()[-3:]
        failed = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", r.stdout + r.stderr, re.M)))
        lines = open(LOG, encoding="utf-8").read().splitlines() if os.path.exists(LOG) else []
        rows = [l.split("\t") for l in lines]
        fails = [x for x in rows if x[3].startswith("FAIL")]
        # 양성 대조: 계측기가 실패를 볼 수 있는지 — 일부러 깨진 상태를 넘기는 시험(verify_test 등)이 아니라
        # 여기서는 「FAIL 행이 하나라도 있는가 / OK 행이 있는가」 만 적고, 따로 손상 상태 대조를 TestScan 없이 보증하지 않음.
        with open(OUT, "w", encoding="utf-8") as o:
            o.write("# a233 r1i 2부 사전 실측 — 검증 진입 조건이 거부할 정상 입력(go test 사본 계측, 상한 6G)\n")
            o.write(f"# go test 결과 꼬리: {' | '.join(tail)} (rc {r.returncode})\n")
            o.write(f"# 사본에서 실패한 시험(계측 때문 — 함수 이름 · 파일을 세는 census 시험이면 정상): {' '.join(failed) or '-'}\n")
            o.write(f"# 계측 호출 수: {len(rows)} (Run {sum(x[0]=='Run' for x in rows)} · Report {sum(x[0]=='Report' for x in rows)} · runCommand 진입 자리 {sum(x[0]=='runCommand' for x in rows)})\n")
            o.write(f"# 검증 실패 호출 수: {len(fails)}\n")
            byt = {}
            for x in fails:
                byt.setdefault((x[1], x[0]), []).append(x)
            o.write(f"# 검증 실패 (시험 · 자리) 수: {len(byt)}\n")
            o.write(f"# 그중 원래 호출이 성공한 것(수리 뒤 거부되는 것): {sum(1 for v in byt.values() if any(y[4]=='call-ok' for y in v))}\n\n")
            for (t, c), v in sorted(byt.items()):
                ok = sum(1 for y in v if y[4] == "call-ok")
                o.write(f"{t}\t{c}\t호출 {len(v)}(원래 성공 {ok})\t{v[0][3]}\t첫 호출 결과: {v[0][4][:200]}\n")
            o.write("\n# 전 행(호출자 · 시험 · 단계 수 · 검증 · 원래 호출)\n")
            for l in lines:
                o.write(l + "\n")
        print(open(OUT, encoding="utf-8").read().split("\n# 전 행")[0])
    finally:
        shutil.rmtree(CP, ignore_errors=True)
        if os.path.exists(LOG):
            os.remove(LOG)


main()
