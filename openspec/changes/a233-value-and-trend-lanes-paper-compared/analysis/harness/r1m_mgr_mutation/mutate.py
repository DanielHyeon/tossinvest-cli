#!/usr/bin/env python3
# a233 R1m(거울 정리 — D10 117 · 118) Manager 독립 변이. 구현자 변이(r1m_mutation/mutate.py — 선언 값 +1 · 해시 · 거울 · 경고)와 겹치지 않는 축만 잼:
#   뽑지 않은 식 안 숫자(주봉 바닥 5 · 2, 중간값 ÷ 2, 간이식 ÷ 2)가 시험에 고정돼 있는가 · 뽑은 이름을 쓰는 자리끼리 맞바꿈 ·
#   판 찍힌 단계의 해시를 다시 인코딩으로 계산 · 체결 단계 검사(앞 거래일) 제거 · 거울 키가 값 같은 다른 선언을 읽음 · 판 글자를 도장에 손으로 적음.
# 틀은 r1m_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 일치 수 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(하위 폴더까지) · 빌드 실패는 CAUGHT 로 세지 않음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1m_mgr_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1m-mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1m-mgr-mut-"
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


def apply(m):
    mid, f, pairs, _ = m
    p = os.path.join(ns["MUT"], f)
    s = open(p, encoding="utf-8").read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1 or old == new:
            return f"{mid} matches {n} places in {f} (want 1): {old[:60]!r}"
        s = s.replace(old, new)
    open(p, "w", encoding="utf-8").write(s)
    return None


ns["apply"] = apply

LA, LB, VA, RP, ST, AD, RD, RS = "lanea.go", "laneb.go", "valuation.go", "report.go", "state.go", "account_day.go", "rules_dump.go", "rules_stamp.go"
M = [
    # 뽑지 않은 식 안 숫자 — 거울에는 글자(식 · 「6주 = 앞 4주 + 최근 2주」)로만 있음. 시험이 그 값을 고정하는가.
    ("G1", LB, [("w[len(w)-5 : len(w)-2]", "w[len(w)-4 : len(w)-2]")], "주봉 바닥 앞 칸 시작 5 → 4(뽑지 않은 5)"),
    ("G2", LB, [("for _, p := range w[len(w)-2:] {", "for _, p := range w[len(w)-1:] {")], "주봉 바닥 최근 칸 2주 → 1주(뽑지 않은 2)"),
    ("G3", LB, [('quo(add(cmax, cmin), ratio("2"))', 'quo(add(cmax, cmin), ratio("3"))')], "차트 중간값 ÷ 2 → ÷ 3(거울의 식 글자는 / 2 그대로)"),
    ("G4", VA, [("v.Mul(v, big.NewRat(1, 2))", "v.Mul(v, big.NewRat(1, 3))")], "간이식 평균 ÷ 2 → ÷ 3(뽑지 않은 항등)"),
    # 뽑은 이름을 쓰는 자리 — 선언 값은 그대로 두고 자리끼리 맞바꿈.
    ("G5", LA, [("\t\t\tn := laneAInverseTranche2MADays\n", "\t\t\tn := laneAInverseTranche3MADays\n"),
                ("\t\t\t\tn = laneAInverseTranche3MADays\n", "\t\t\t\tn = laneAInverseTranche2MADays\n")], "역배열 2차 · 3차 이평을 맞바꿈"),
    ("G6", RP, [("reportNeutralWarnOverDen*n > reportNeutralWarnOverNum*obs", "reportNeutralWarnOverNum*n > reportNeutralWarnOverDen*obs")], "중립 경고 분자 · 분모를 맞바꿈"),
    ("G7", LA, [("allUp := last.close.Cmp(ma[laneAItem7MA20Days]) > 0 &&", "allUp := last.close.Cmp(ma[laneAItem7MA5Days]) > 0 &&")], "항목 7 「모두 위」 가 20일선 대신 5일선을 봄"),
    # ①′ 해시 — 판 찍힌 단계를 바이트로 빼지 않고 다시 인코딩해 해시(rules 밖의 결과에 안 닿는 바이트 변경을 못 잡게 됨).
    ("G8", ST, [('\trest := slices.Concat(inRaw[:len(inRaw)-len(tail)], []byte("}\\n"))\n', "\tin.Rules = nil\n\trest, _ := encodeJSON(in)\n")], "판 찍힌 단계의 해시를 다시 인코딩한 바이트로 계산"),
    # 체결 단계 검사 — 앞 거래일이 아니어도 통과(D10 117 §6 「연속 막힌 날이 앞 거래일 없이 시작」 을 실제 실행에서 막는 자리).
    ("G9", AD, [("(pr.Stage != StageDone || prevTradingDay(in.TradingDays, in.Date) != pr.Date)", "(pr.Stage != StageDone)")], "체결 단계의 「바로 앞 거래일」 검사 제거"),
    # 거울 — 키가 값 같은 · 역할 다른 선언을 읽음(거울 바이트는 같음 — 표류 시험으로는 안 보임).
    ("G10", RD, [('{"ma20_weeks", laneAItem7MA20Weeks},', '{"ma20_weeks", laneAItem7MA20Days},')], "item7.ma20_weeks 가 20일선 선언을 읽음(값 같음)"),
    ("G11", RD, [('{"tranche2_ma_days", laneAInverseTranche2MADays},', '{"tranche2_ma_days", laneATargetBreakMA20Days},')], "inverse.tranche2_ma_days 가 목표 이탈 선언을 읽음(값 같음)"),
    ("G12", RD, [('{"bottom_weeks", laneBReentryBottomWeeks}', '{"bottom_weeks", laneBUpsideFloorDigits}')], "reentry.bottom_weeks 가 상승여력 자릿수 선언을 읽음(값 같음 6)"),
    # 판 글자 — 도장이 상수 대신 손으로 적은 같은 글자를 씀(다음에 판을 올리면 도장만 옛 판으로 남음).
    ("G13", RS, [("RulesStamp{Edition: rulesMirrorEdition,", 'RulesStamp{Edition: "2026-12-14",')], "판 도장의 판 글자를 손으로 적음(값 같음)"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for old, new in reps:
            n = s.count(old)
            if n != 1 or old == new:
                bad += 1
                print("ANCHOR", mid, n, repr(old[:70]))
            s = s.replace(old, new)
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
