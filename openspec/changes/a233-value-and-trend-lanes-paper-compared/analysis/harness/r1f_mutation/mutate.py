#!/usr/bin/env python3
# a233 r1f(규칙 거울 판 2026-12-14 → 2026-12-15, 사람 결정 D10 111 (ㅂ) · D10 125 (바)) 구현자 변이 — 지난 판 파일 보존 시험
# (r1f_editions_test.go TestRulesPastEditionFilesKept)과 판 글자의 판별력.
# 틀은 r1m_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 일치 수 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패 · 메모리 상한은 CAUGHT 로 세지 않음.
# 바꾼 것: 변이마다 need(잡아야 할 시험 이름)를 두고, 잡은 시험에 need 가 전부 있고 panic 이 없을 때만 CAUGHT(need 없이 실패 = CAUGHT-OTHER,
# panic 이 낌 = CAUGHT-PANIC — 둘 다 잡힌 것으로 세지 않음). 파일 지우기 · 새 파일 쓰기 변이.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력 · 저장소 파일만 씀)
import hashlib, os, shutil, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1f_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1f-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1f-mut-"
PKG = ns["PKG"]


def digest():
    # 원본 패키지 무변이 확인 — 하위 폴더(testdata/ · rules/)까지.
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest

RD = "rules_dump.go"
R13, R14, R15, R16 = "rules/rules-2026-12-13.json", "rules/rules-2026-12-14.json", "rules/rules-2026-12-15.json", "rules/rules-2026-12-16.json"
KEPT = "TestRulesPastEditionFilesKept"
DRIFT = "TestRulesFileMatchesCode"
STAMPF = "TestRulesStampMatchesMirrorFile"
GOLD = "TestReportGoldenAndDeterministic"

# 연산: ("sub", 파일, 옛, 새) — 정확히 한 번 맞아야 함 · ("del", 파일) — 있어야 함 · ("new", 원본 파일, 새 파일, 옛, 새) — 원본을 읽어 옛→새(옛 일치 수는 2 이상 허용)로 새 파일을 씀(새 파일은 없어야 함).
M = [
    ("E1", [("sub", RD, 'const rulesMirrorEdition = "2026-12-15"', 'const rulesMirrorEdition = "2026-12-14"')], [KEPT, DRIFT],
     "판 글자를 옛 판으로 되돌림(R1m R6 의 새 꼴 — 옛 앵커 2026-12-14 → 2026-12-13 은 판을 올려 안 맞음)"),
    ("E2", [("del", R14)], [KEPT], "12-14(지난 판) 파일 지움"),
    ("E3", [("sub", R14, '"stock_gap_halve_at": -0.02\n', '"stock_gap_halve_at": -0.02,\n      "pullback_and_recovery_same_day": "recovery"\n')], [KEPT],
     "12-14 파일을 로트 D 처럼 제자리에서 고침(키 한 줄 — 바이트가 ca6691153ef7 꼴)"),
    ("E4", [("del", R13)], [KEPT], "12-13(지난 판) 파일 지움"),
    ("E5", [("sub", R13, '"max_stop_pct_of_price": 0.25,', '"max_stop_pct_of_price": 0.26,')], [KEPT], "12-13 파일 값 한 글자"),
    ("E6", [("new", R15, R16, '"2026-12-15"', '"2026-12-15"')], [KEPT], "rules/ 에 판 표에 없는 파일 하나 더함(지금 판 사본)"),
    ("E7", [("sub", RD, 'const rulesMirrorEdition = "2026-12-15"', 'const rulesMirrorEdition = "2026-12-16"'), ("new", R15, R16, '"2026-12-15"', '"2026-12-16"')], [KEPT],
     "판을 다시 올리고(12-16 · 새 파일은 코드와 같은 바이트) 앞 판 12-15 를 rulesPastEditions 에 안 더함"),
    ("E8", [("del", R15)], [KEPT, DRIFT, STAMPF], "지금 판 파일 지움"),
]


def ops_check(base, ops):
    # 사본(또는 원본) 기준으로 연산이 맞는지 — 어긋나면 사유 글자, 맞으면 None.
    for op in ops:
        if op[0] == "sub":
            n = open(os.path.join(base, op[1]), encoding="utf-8").read().count(op[2])
            if n != 1 or op[2] == op[3]:
                return f"sub {op[1]} matches {n}: {op[2][:60]!r}"
        elif op[0] == "del":
            if not os.path.isfile(os.path.join(base, op[1])):
                return f"del {op[1]} missing"
        elif op[0] == "new":
            if os.path.exists(os.path.join(base, op[2])) or open(os.path.join(base, op[1]), encoding="utf-8").read().count(op[3]) < 1:
                return f"new {op[2]} exists or {op[3]!r} absent in {op[1]}"
    return None


def apply(m):
    mid, ops, _, _ = m
    base = ns["MUT"]
    bad = ops_check(base, ops)
    if bad:
        return f"{mid} {bad}"
    for op in ops:
        if op[0] == "sub":
            p = os.path.join(base, op[1])
            s = open(p, encoding="utf-8").read()
            open(p, "w", encoding="utf-8").write(s.replace(op[2], op[3]))
        elif op[0] == "del":
            os.remove(os.path.join(base, op[1]))
        else:
            s = open(os.path.join(base, op[1]), encoding="utf-8").read()
            open(os.path.join(base, op[2]), "w", encoding="utf-8").write(s.replace(op[3], op[4]))
    return None


def main():
    only = set(sys.argv[2:])
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith(ns["STALE_PREFIX"])]
    if stale:
        sys.exit(f"stale mutation copies under tools/: {stale} — remove them first")
    try:
        start = digest()
        print(f"SOURCE sha256 {start}", flush=True)
        ns["fresh"]()
        v, d = ns["run"]()
        print(f"CONTROL (무변이) {v} {d}", flush=True)
        if v != "SURVIVED":
            sys.exit("control not GREEN — stop")
        tally = {}
        for m in M:
            if only and m[0] not in only:
                continue
            ns["fresh"]()
            bad = apply(m)
            if bad:
                v, d = "NOT_APPLIED", [bad]
            else:
                v, d = ns["run"]()
                if v == "CAUGHT":
                    if any(x.startswith("PANIC") for x in d):
                        v = "CAUGHT-PANIC"
                    elif not set(m[2]) <= set(d):
                        v = "CAUGHT-OTHER"
            tally[v] = tally.get(v, 0) + 1
            print(f"{m[0]} {v} | {m[3]} | need {', '.join(m[2])} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
        ns["fresh"]()
        v, d = ns["run"]()
        print(f"CONTROL-END (무변이) {v} {d}", flush=True)
        if v != "SURVIVED":
            sys.exit("end control not GREEN — results invalid")
        end = digest()
        print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}", flush=True)
        if end != start:
            sys.exit("source package changed during the run")
        print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())))
    finally:
        shutil.rmtree(ns["MUT"], ignore_errors=True)


if DRY:
    bad = 0
    for m in M:
        b = ops_check(PKG, m[1])
        if b:
            bad += 1
            print("ANCHOR", m[0], b)
    print("dry: r1f 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
main()
