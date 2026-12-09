#!/usr/bin/env python3
# a233 W3c-A 생존 변이 보강 하네스 — W3c-A4 하네스(../w3ca4_mutation/mutate.py)와 같은 틀(W2c 하네스 ../w2c_mutation/mutate.py 를 그대로 씀):
# 사본 tools/a233-w3cas-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — W2c 하네스에 들어 있음).
# 대상은 Manager 독립 변이(W3c-A 로트 끝 5822f53a4)에서 살아남은 여덟 — 일곱(a7 · a8 · c3 · c5 · c6 · e7 · e19)은 w3ca_survivors_test.go 가 잡아야 하고,
# e8 은 동등 변이 판단(../../measurements/w3ca-survivors.txt)이라 결과를 그대로 적음.
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 testdata · 코드로 만든 입력 · 가짜 전송 · 가짜 시계만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "w3cas"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3cas-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3cas-mut-"

OD, DC, AU = "opendart.go", "disclosure_cache.go", "opendart_audit.go"
NEG = "return a.neg >= d && a.dbl < d"
M = [
    ("a7", OD, [("out.Filings[k] = append(out.Filings[k], v...)", "out.Filings[k] = v")], "뒤 창이 앞 창의 같은 종목 발행결정을 덮음"),
    ("a8", OD, [("return errors.As(err, &de) && de.Reason == discReasonSchema && de.Detail == dartCBTotalsMoved",
                 "return errors.As(err, &de) && de.Reason == discReasonSchema")], "「총계 바뀜」 아닌 schema 실패에도 쪽 캐시 지움"),
    ("c3", DC, [('strings.Join([]string{discGroupDART, discDocCBList, wb, we}, "_") + "_"', 'strings.Join([]string{discGroupDART, discDocCBList}, "_") + "_"')],
     "실패 창 말고 다른 창의 쪽 캐시까지 지움"),
    ("c5", DC, [("\t\twb, we = b, e\n", "\t\tif wb == \"\" {\n\t\t\twb, we = b, e\n\t\t}\n")], "실패 창이 아니라 처음 읽은 창의 캐시를 지움"),
    ("c6", DC, [("kind: discDocAudit, parts: []string{corp, strconv.Itoa(year), dartReprtFY}, daily: true}",
                 "kind: discDocAudit, parts: []string{corp, strconv.Itoa(year), dartReprtFY}, daily: false}")], "감사의견을 날짜 없는 고정 이름으로 캐시"),
    ("e7", AU, [(NEG, "return a.neg >= 0 && a.dbl < d")], "같은 절 앞 「한정」 몫의 부정어가 뒤 「한정」 도 지움"),
    ("e19", AU, [("dartAuditDeniedBy(rs, j, dartAuditTermWindow, ", "dartAuditDeniedBy(rs, j, dartAuditTermWindow-1, ")], "용어 바로 뒤 창 한 글자 짧음(W3c-A5 부터 유도한 19 → 18 — 앵커를 옮김, 손짓 그대로)"),
    ("e8", AU, [(NEG, "return a.neg >= d && a.dbl < 0")], "이중 부정을 기준 「한정」 앞 것까지 셈(동등 변이 판단 — 결과 그대로 적음)"),
]

ns["M"] = M

if DRY:
    bad = 0
    for mid, f, pairs, _ in M:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _new in pairs:
            n = s.count(old)
            if n != 1:
                bad += 1
                print(f"NOT_APPLIED {mid}: {n} matches in {f}: {old[:70]!r}")
    print(f"dry: {len(M)} mutants, bad {bad}")
    sys.exit(1 if bad else 0)

ns["main"]()
