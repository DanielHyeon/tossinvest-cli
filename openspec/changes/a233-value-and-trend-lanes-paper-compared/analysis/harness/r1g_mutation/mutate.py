#!/usr/bin/env python3
# a233 r1g(셋째 리뷰 처분 1번 — 생존 M14 닫기, 시험 전용) 구현자 변이 — rules_dump.go rulesJSONTag 의 「없는 필드면 멈춤」 가드를
# 새 시험(r1g_jsontag_test.go TestRulesJSONTagNoFieldStops)이 단언으로 잡는지 잼.
# 틀은 r1f_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 정확히 1회 일치(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패 · 메모리 상한은 CAUGHT 로 세지 않음 ·
# need(잡아야 할 시험)가 전부 실패하고 panic 이 없을 때만 CAUGHT(need 없이 실패 = CAUGHT-OTHER, panic 이 낌 = CAUGHT-PANIC).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력 · 저장소 파일만 씀)
import hashlib, os, shutil, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1g_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1g-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1g-mut-"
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


RD = "rules_dump.go"
GUARD = 'panic("a233: rules-dump: no field " + field)'
NEED = ["TestRulesJSONTagNoFieldStops"]

# (id, [(파일, 옛, 새)] — 옛은 정확히 한 번 맞아야 함, need, 설명)
M = [
    ("g1", [(RD, GUARD, 'return ""')], NEED, "가드를 return \"\" 로(= Manager M14)"),
    ("g2", [(RD, GUARD, "return field")], NEED, "가드를 return field 로(빈 글자가 아닌 틀린 값)"),
    ("g3", [(RD, GUARD, 'panic("a233: rules-dump: no such field " + field)')], NEED, "가드 문구 글자를 바꿈(no field → no such field)"),
    ("g4", [(RD, "\tif !ok {\n\t\t// 필드 이름이 바뀌면", "\tif false && !ok {\n\t\t// 필드 이름이 바뀌면")], NEED, "가드 조건을 끔(if false && !ok — 빈 태그를 돌려줌)"),
]


def ops_check(base, ops):
    for f, old, new in ops:
        n = open(os.path.join(base, f), encoding="utf-8").read().count(old)
        if n != 1 or old == new:
            return f"sub {f} matches {n}: {old[:60]!r}"
    return None


def apply(m):
    mid, ops, _, _ = m
    base = ns["MUT"]
    bad = ops_check(base, ops)
    if bad:
        return f"{mid} {bad}"
    for f, old, new in ops:
        p = os.path.join(base, f)
        s = open(p, encoding="utf-8").read()
        open(p, "w", encoding="utf-8").write(s.replace(old, new))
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
    print("dry: r1g 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
main()
