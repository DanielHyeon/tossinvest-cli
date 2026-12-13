#!/usr/bin/env python3
# a233 R1 3부(시험 전용, 사람 답 D10 112) 구현자 변이 — 새 시험 넷(r1_pin_test.go)의 판별력:
#   R 1부 참조 되돌림 R01~R10(r1_mutation 과 같은 앵커) · S08 runCommand 판 오류 삼킴(2부 생존) ·
#   K ① 표 완전성(시험 표에서 키 하나 뺌) · 손 값 키를 같은 바이트의 선언 읽기로 바꿈 · 값이 같은 다른 상수
#   G ③ 모양 가드 하나씩 지움 · 리포트가 US 만 검사 · checkStageInput 이 US 를 건너뜀
#   O ④ runCommand 의 판 만들기를 클라이언트 연 뒤로 옮김
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED ·
# 원본 sha256 불변. 바꾼 것: digest 가 rules/ 하위까지 셈 · 파일 삭제 변이 · 실패 메시지 앞 몇 줄(키 이름 · 「파일 없음」)을 결과에 실음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 가짜 전송 · 가짜 시계만 씀)
import hashlib, os, re, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1p3-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1p3-mut-"
PKG = ns["PKG"]
RULES = "rules/rules-2026-12-13.json"
DELETE = "DELETE"


def digest():
    # 원본 패키지 무변이 확인 — rules/ 하위 파일까지(공용 틀은 맨 위 파일만 셈).
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


base_apply = ns["apply"]


def apply(m):
    # 파일 삭제 변이(F06)만 따로 — 나머지는 공용 앵커 규칙(정확히 한 번).
    # 쌍 가운데 세 칸짜리 (파일, 옛, 새) 는 다른 파일에 넣음(G12 — 두 파일에 걸친 변이).
    if m[2] != DELETE and any(len(p) == 3 for p in m[2]):
        for p in m[2]:
            f, old, new = p if len(p) == 3 else (m[1],) + tuple(p)
            bad = base_apply((m[0], f, [(old, new)], m[3]))
            if bad:
                return bad
        return None
    if m[2] == DELETE:
        p = os.path.join(ns["MUT"], m[1])
        if not os.path.isfile(p):
            return f"{m[0]}: {m[1]} not in copy"
        os.remove(p)
        return None
    return base_apply(m)


MSG = re.compile(r"(rules|규칙 판|섞임|want|got|stdout)")


def run():
    r = subprocess.run(ns["MEMCAP"] + ["rtk", "proxy", "go", "test", "-count=1", "-v", "."], cwd=ns["MUT"],
                       capture_output=True, text=True, timeout=900)
    out = r.stdout + r.stderr
    if "signal: killed" in out:
        return "KILLED", ["memory cap " + ns["MEMCAP_MAX"]]
    if "[build failed]" in out or "[setup failed]" in out:
        return "BUILD-FAIL", [l for l in out.splitlines() if l.startswith("./")][:5]
    fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
    panic = re.findall(r"^panic: .*", out, re.M)
    if r.returncode == 0:
        return "SURVIVED", []
    # 실패 메시지 앞 네 줄(TestRules* 출력에서) — 키 이름을 찍었는지 결과에 남김.
    msgs = []
    for l in out.splitlines():
        s = l.strip()
        if s.startswith(("r1_pin_test.go:",)):
            msgs.append("MSG " + s[:170])
        if len(msgs) == 4:
            break
    return "CAUGHT", fails + (["PANIC " + panic[0]] if panic else []) + msgs


ns["digest"], ns["apply"], ns["run"] = digest, apply, run

AD = "account_day.go"
AC = "account.go"
RS = "rules_stamp.go"
RP = "report.go"
RC = "run_cmd.go"
ST = "state.go"
PIN = "r1_pin_test.go"
RD = "rules_dump.go"
STAMP = "\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n"
M = [
    # --- R: 1부 참조 되돌림(② 가 잡아야 함) ---
    ("R01", AD, [("chg.Cmp(indexGapBlockAt) <= 0", 'chg.Cmp(ratio("-0.04")) <= 0')], "참조 되돌림 indexGapBlockAt"),
    ("R02", AD, [("chg.Cmp(indexGapHalveAt) <= 0", 'chg.Cmp(ratio("-0.03")) <= 0')], "참조 되돌림 indexGapHalveAt"),
    ("R03", AD, [("chg.Cmp(stockGapHalveAt) <= 0", 'chg.Cmp(ratio("-0.02")) <= 0')], "참조 되돌림 stockGapHalveAt"),
    ("R04", AC, [("quo(qty, halfQtyDivisor)", 'quo(qty, ratio("2"))')], "참조 되돌림 halfQtyDivisor"),
    ("R05", AC, [("mul(atr, ladderStepATRMult)", 'mul(atr, ratio("1"))')], "참조 되돌림 ladderStepATRMult"),
    ("R06", "valuation.go", [("Mul(eps, valCoefEPS)", "Mul(eps, big.NewRat(11, 2))")], "참조 되돌림 valCoefEPS"),
    ("R07", "valuation.go", [("Mul(bps, valCoefBPS)", "Mul(bps, big.NewRat(9, 20))")], "참조 되돌림 valCoefBPS"),
    ("R08", "valuation.go", [("Mul(dps, valCoefDPS)", "Mul(dps, big.NewRat(4, 1))")], "참조 되돌림 valCoefDPS"),
    ("R09", "valuation.go", [("v.Mul(v, valCoefScale)", "v.Mul(v, big.NewRat(9, 10))")], "참조 되돌림 valCoefScale"),
    ("R10", AC, [("leg > maxLegs ||", "leg > 3 ||")], "참조 되돌림 checkBuyFields maxLegs(1부 생존)"),
    ("R11", AC, [("leg > maxLegs ||", "leg > maxAveraging ||")], "checkBuyFields 가 값이 같은 다른 상수(maxAveraging)를 읽음"),
    # --- S08: 2부 생존(④ 가 잡아야 함) ---
    ("S08", RC, [(STAMP, "\tstamp, _ := stageRulesStamp()\n")], "runCommand 가 판 오류를 삼킴(2부 생존)"),
    ("O01", RC, [(STAMP, ""), ("\ta := newOfficialAdapter(r, maxCalls)\n", "\ta := newOfficialAdapter(r, maxCalls)\n" + STAMP)], "판 만들기를 클라이언트 연 뒤로 옮김"),
    # --- K: ① 표 완전성 · 손 값 키 · 같은 값 다른 상수 ---
    ("K01", PIN, [('\t"laneB.tranches":', '\t// "laneB.tranches":')], "시험 표에서 키 하나 뺌(주석 처리 — 완전성)"),
    ("K02", RD, [('{"stop_atr_source", "entry_atr"},\n\t\t\t{"target_atr_mult"', '{"stop_atr_source", rulesJSONTag(Position{}, "EntryATR")},\n\t\t\t{"target_atr_mult"')], "손 값 키를 같은 바이트의 선언 읽기로 바꿈"),
    ("K03", RD, [('{"max_tranches", maxAveraging}', '{"max_tranches", maxLegs}')], "max_tranches 가 값이 같은 maxLegs 를 읽음"),
    ("K04", RD, [('{"steps", laneBSteps}', '{"steps", 7}')], "steps 를 손 숫자로(바이트 같음)"),
    ("K05", PIN, [('\t"atr.method":', '\t// "atr.method":')], "시험 표에서 손 값 키 하나 뺌(주석 처리 — 완전성)"),
    # --- G: ③ 모양 가드 하나씩 · 시장 · 단계 ---
    ("G01", RS, [('case s.Edition == "":', 'case false && s.Edition == "":')], "빈 판 가드 지움"),
    ("G02", RS, [("case len(s.Edition) > rulesEditionMax:", "case false && len(s.Edition) > rulesEditionMax:")], "판 길이 가드 지움"),
    ("G03", RS, [('case strings.Trim(s.Edition, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz.-") != "":', 'case false && strings.Trim(s.Edition, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz.-") != "":')], "판 글자 가드 지움"),
    ("G04", RS, [("case len(s.SHA256) != sha256.Size*2:", "case false && len(s.SHA256) != sha256.Size*2:")], "sha 길이 가드 지움"),
    ("G05", RS, [('case strings.Trim(s.SHA256, "0123456789abcdef") != "":', 'case false && strings.Trim(s.SHA256, "0123456789abcdef") != "":')], "sha 16진 가드 지움"),
    ("G06", RP, [("if err := checkRulesStamp(l.in.Rules, m, l.ref.day, l.ref.stage); err != nil {", "if err := checkRulesStamp(l.in.Rules, m, l.ref.day, l.ref.stage); err != nil && m == MarketUS {")], "리포트가 US 단계만 검사"),
    ("G07", ST, [("\treturn checkRulesStamp(in.Rules, m, day, stage)\n", "\tif stage == stageSignals {\n\t\treturn checkRulesStamp(in.Rules, m, day, stage)\n\t}\n\treturn nil\n")], "체결 단계만 판 검사 건너뜀(신호만 검사 — p3 와 같은 꼴, 다른 철자)"),
]
ns["M"] = M
if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        p = os.path.join(PKG, f)
        if reps == DELETE:
            if not os.path.isfile(p):
                bad += 1
                print("MISSING", mid, f)
            continue
        for r in reps:
            f2, a, b = r if len(r) == 3 else (f,) + tuple(r)
            s = open(os.path.join(PKG, f2), encoding="utf-8").read()
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
