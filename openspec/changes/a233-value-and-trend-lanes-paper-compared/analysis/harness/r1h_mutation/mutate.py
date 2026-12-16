#!/usr/bin/env python3
# a233 r1h(외부 리뷰 셋째 묶음 지적 3 「가」 · 4 · 5 · 6 — 사람 회신 2026-12-17 2번 · 3번) 구현자 변이.
# 틀은 r1f_mutation/mutate.py 그대로(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 정확히 1회 일치(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패 · 메모리 상한은 CAUGHT 로 세지 않음.
# 변이마다 need(잡아야 할 시험 이름)를 두고, 잡은 시험에 need 가 전부 있고 panic 이 없을 때만 CAUGHT(need 없이 실패 = CAUGHT-OTHER,
# panic 이 낌 = CAUGHT-PANIC — 둘 다 잡힌 것으로 세지 않음).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력 · 저장소 파일만 씀)
import hashlib, os, shutil, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1h_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1h-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1h-mut-"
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

RU, AD, RP = "rules.go", "account_day.go", "report.go"
HBL, HEQ = "TestR1hParseSeriesHighBelowLow", "TestR1hDailyHighEqualsLowAccepted"
CAND, HELD = "TestR1hDailyInvalidCandidateOnly", "TestR1hDailyInvalidHeldStopsPhase"
RLINE, RBIND = "TestR1hReportDailyInvalidLine", "TestR1hReportDailyInvalidFromSignalPhase"
FPT = "TestR1hFilterContributionPerTrade"
FWD, NOTE = "TestR1hForwardReturnEarlierStage", "TestR1hSignalReturnsNote"
USG = "TestR1hUSGapNoRecord"

GUARD = "\t\tif d.high.Cmp(d.low) < 0 {\n"
GERR = "\t\t\treturn nil, fmt.Errorf(\"a233: daily bar %s high %s below low %s\", date, b.High, b.Low)\n"
NEWP = "\t\t\t\topen[t.Symbol] = p\n\t\t\t\tout = append(out, p)\n"

# 연산: ("sub", 파일, 옛, 새) — 옛은 정확히 한 번 맞아야 함.
M = [
    # --- 커밋 ① 일봉 가드 ---
    ("H01", [("sub", RU, GUARD, "\t\tif d.high.Cmp(d.low) <= 0 {\n")], [HEQ], "① 가드 < → <=(고가 = 저가도 결함) — 「고가 = 저가」 시험이 단언으로 잡아야 함"),
    ("H02", [("sub", RU, GUARD, "\t\tif false && d.high.Cmp(d.low) < 0 {\n")], [HBL, CAND, HELD, RBIND], "② 가드 삭제"),
    ("H03", [("sub", RU, GERR, "\t\t\tcontinue\n")], [HBL, CAND, HELD, RBIND], "③ 가드가 오류 대신 그 봉을 건너뜀(continue)"),
    ("H04", [("sub", AD, "\tfor _, a := range prev.Accounts {\n\t\tfor _, sym := range a.symbols(m) {\n\t\t\tif msg, bad := c.invalid[sym]; bad {\n",
              "\tfor _, a := range prev.Accounts[:0] {\n\t\tfor _, sym := range a.symbols(m) {\n\t\t\tif msg, bad := c.invalid[sym]; bad {\n")], [HELD],
     "④ 신호 단계의 보유 · 대기 종목 확인을 통째로 건너뜀"),
    ("H04b", [("sub", AD, "\t\t\tif msg, bad := c.invalid[sym]; bad {\n", "\t\t\tif msg, bad := c.invalid[sym]; false && bad {\n")], [HELD],
     "④′ 보유 · 대기 종목의 해석 실패 확인만 건너뜀(봉 없음 확인은 남음 — 문구가 「below low」 · 봉 날짜 없이 바뀜)"),
    ("H04c", [("sub", AD, "\t\t\t\treturn nil, fmt.Errorf(\"a233: daily %s: %w\", sym, err)\n\t\t\t}\n\t\t\t// 보유·대기 종목의 평가 가격이 없으면",
               "\t\t\t\tcontinue\n\t\t\t}\n\t\t\t// 보유·대기 종목의 평가 가격이 없으면")], [HELD],
     "④″ 체결 단계(fillMarks)가 보유 · 대기 종목의 해석 실패를 건너뜀"),
    ("H05", [("sub", RP, "if e.Kind == EventSignalUnavailable && e.Reason == \"daily_invalid\" {", "if e.Kind == EventSignalUnavailable {")], [RLINE],
     "⑤ 리포트 결함 일봉 셈에서 사유 비교를 지움(다른 signal_unavailable 이 섞임)"),
    ("H05b", [("sub", RP, "if e.Kind == EventSignalUnavailable && e.Reason == \"daily_invalid\" {", "if e.Reason == \"daily_invalid\" {")], [RLINE],
     "⑤′ 종류 비교를 지움(다른 종류의 daily_invalid 가 섞임)"),
    ("H06", [("sub", RP, "seen[[2]string{l.ref.day, e.Symbol}], syms[e.Symbol] = true, true", "seen[[2]string{l.ref.day, e.Symbol + \"|\" + e.Account}], syms[e.Symbol] = true, true")], [RLINE],
     "⑥ 셈의 중복 제거를 지움(같은 날 같은 종목 기록마다 셈)"),
    ("H06b", [("sub", RP, "seen[[2]string{l.ref.day, e.Symbol}], syms[e.Symbol] = true, true", "seen[[2]string{\"\", e.Symbol}], syms[e.Symbol] = true, true")], [RLINE],
     "⑥′ 날 축을 지움(종목 수만 셈)"),
    ("H06c", [("sub", RP, "\t\t\tlist = strings.Join(sortedKeys(syms), \", \")\n\t\t}\n\t\treturn fmt.Sprintf(\"종목·날 %d · 종목 %s\", len(seen), list)",
               "\t\t\tlist = strings.Join(sortedKeys(syms), \", \")\n\t\t}\n\t\treturn fmt.Sprintf(\"종목·날 %d · 종목 %s\", len(syms), list)")], [RLINE],
     "⑥″ 종목·날 대신 종목 수를 냄"),
    # --- 커밋 ② 필터 기여 매매 단위 ---
    ("F07", [("sub", RP, NEWP, "\t\t\t\tfresh := true\n\t\t\t\tfor _, q := range out {\n\t\t\t\t\tif q.symbol == t.Symbol {\n\t\t\t\t\t\tq.fin, p, fresh = p.fin, q, false\n"
                                "\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t\topen[t.Symbol] = p\n\t\t\t\tif fresh {\n\t\t\t\t\tout = append(out, p)\n\t\t\t\t}\n")], [FPT],
     "⑦ 필터 기여를 다시 종목 단위로(재매수가 앞 매매에 합쳐지고 마지막 매수의 결과로 덮어씀)"),
    ("F08", [("sub", RP, "\t\tfor _, sym := range sortedKeys(vals) {\n\t\t\taddTo(sym, vals[sym])\n\t\t}\n",
              "\t\tfor _, sym := range sortedKeys(vals) {\n\t\t\tfor _, q := range out {\n\t\t\t\tif q.symbol == sym {\n\t\t\t\t\tq.sum = add(q.sum, vals[sym])\n\t\t\t\t\tbreak\n\t\t\t\t}\n\t\t\t}\n\t\t}\n")], [FPT],
     "⑧ 끝 평가를 그 종목의 첫(닫힌) 매매에 더함"),
    ("F09", [("sub", RP, "\t\tif p.fin == nil {\n\t\t\tnoFin++\n\t\t\tnoFinSym[p.symbol] = true\n\t\t\tcontinue\n\t\t}\n",
              "\t\tif p.fin == nil {\n\t\t\tp.fin = &FinResult{Checks: []FinCheck{{Check: FinCheckDebtIndustry, Status: FinStatusPass}}}\n\t\t}\n")], [FPT],
     "⑨ 필터 결과 없는 매수를 항목에 넣음(통과로 셈 · 따로 줄에서 빠짐)"),
    ("F09b", [("sub", RP, "if f, ok := orderFin[t.Symbol]; ok && l.ref.stage != stageSignals {", "if f, ok := orderFin[t.Symbol]; ok || l.ref.stage != stageSignals {")], [FPT],
     "⑨′ 결과 없는 매수에 빈 결과를 묶음(따로 줄의 셈이 빠짐)"),
    ("F16", [("sub", RP, "\t\t// 배당은 체결 단계에서 그날 체결보다 먼저 적립되므로(FillPhase: applyDividends → fillDay) 같은 단계 안에서도 매매보다 먼저 귀속함.\n"
                         "\t\tfor _, e := range l.acc.Events {\n\t\t\tif e.Account == AccountB && e.Kind == EventDividend {\n\t\t\t\taddTo(e.Symbol, r.num(\"dividend\", e.Detail))\n\t\t\t}\n\t\t}\n",
              "\t\tdefer func(l loaded) {\n\t\t\tfor _, e := range l.acc.Events {\n\t\t\t\tif e.Account == AccountB && e.Kind == EventDividend {\n\t\t\t\t\taddTo(e.Symbol, r.num(\"dividend\", e.Detail))\n\t\t\t\t}\n\t\t\t}\n\t\t}(l)\n")], [FPT],
     "배당을 매매 뒤에(여기서는 함수 끝에) 귀속 — 닫히는 날의 배당이 새 매매로 감"),
    ("F17", [("sub", RP, "\t\t\tif e.Account == AccountB && e.Kind == EventDividend {\n\t\t\t\taddTo(e.Symbol", "\t\t\tif e.Kind == EventDividend {\n\t\t\t\taddTo(e.Symbol")], [FPT],
     "다른 계좌의 배당까지 B 매매에 넣음"),
    # --- 커밋 ③ 사후 수익률 ---
    ("W10", [("sub", RP, "\t\tif last == nil || last.date != want {\n\t\t\tcontinue\n\t\t}\n", "\t\tif last == nil || last.date != want {\n\t\t\treturn \"봉 없음\"\n\t\t}\n")], [FWD, NOTE],
     "⑩ 넘어가기를 다시 즉시 「봉 없음」 으로"),
    ("W11", [("sub", RP, "for i := len(sig) - 1; i >= 0 && sig[i].ref.day >= target; i-- {", "for i := len(sig) - 1; i >= 0; i-- {")], [FWD],
     "⑪ 범위 조건 >= target 을 지움(목표일 전 단계까지 감)"),
    ("W12", [("sub", RP, "\t\t\tv += \" (\" + sig[i].ref.day + \" 단계)\"", "\t\t\t_ = sig[i].ref.day")], [FWD, NOTE], "⑫ 단계 표시를 지움"),
    ("W12b", [("sub", RP, "\t\tif i != len(sig)-1 {\n\t\t\tv += ", "\t\tif true {\n\t\t\tv += ")], [FWD], "⑫′ 최신 단계 값에도 단계 표시"),
    ("W12c", [("sub", RP, "\tb.WriteString(\"\\n- 표시 없는 값은 최신 신호 단계의 봉", "\tb.WriteString(\"\\n- 표시 없는 값은 최신 단계의 봉")], [NOTE], "설명 줄 글자"),
    ("W15", [("sub", RP, "\t\tfor _, d := range sig[i].in.Day.TradingDays {\n\t\t\tif d <= target {", "\t\tfor _, d := range sig[len(sig)-1].in.Day.TradingDays {\n\t\t\tif d <= target {")], [FWD],
     "목표 거래일을 최신 단계의 거래일 목록으로 잼"),
    ("W16", [("sub", RP, "\t\ts, err := seriesAt(m, sig[i], sym)\n\t\tif err != nil {\n\t\t\treturn \"봉 결함\"\n\t\t}\n",
              "\t\ts, err := seriesAt(m, sig[i], sym)\n\t\tif err != nil {\n\t\t\tcontinue\n\t\t}\n")], [FWD], "봉 결함 단계를 넘어 더 이른 단계 값을 적음"),
    # --- 커밋 ④ US 갭 ---
    ("U13", [("sub", RP, "\tif measured == 0 {\n\t\tb.WriteString(\"\\n- US 기록 없음\\n\")", "\tif false && measured == 0 {\n\t\tb.WriteString(\"\\n- US 기록 없음\\n\")")], [USG],
     "⑬ usGap 의 기록 없음 갈래를 지움"),
    ("U14", [("sub", RP, "\tif measured == 0 {\n\t\tb.WriteString(\"\\n- US 기록 없음\\n\")", "\tif measured != 0 {\n\t\tb.WriteString(\"\\n- US 기록 없음\\n\")")], [USG],
     "⑭ 기록 없음 조건을 뒤집음"),
    ("U14b", [("sub", RP, "\t\tmeasured++\n", "")], [USG], "잰 날을 안 셈(늘 기록 없음)"),
    ("U14c", [("sub", RP, "\t\tif l.in.Fills == nil {\n\t\t\tcontinue\n\t\t}\n\t\tmeasured++\n", "\t\tmeasured++\n\t\tif l.in.Fills == nil {\n\t\t\tcontinue\n\t\t}\n")], [USG],
     "Fills 없는 US 체결 단계도 잰 날로 셈"),
]


def ops_check(base, ops):
    for op in ops:
        n = open(os.path.join(base, op[1]), encoding="utf-8").read().count(op[2])
        if n != 1 or op[2] == op[3]:
            return f"sub {op[1]} matches {n}: {op[2][:60]!r}"
    return None


def apply(m):
    mid, ops, _, _ = m
    base = ns["MUT"]
    bad = ops_check(base, ops)
    if bad:
        return f"{mid} {bad}"
    for op in ops:
        p = os.path.join(base, op[1])
        s = open(p, encoding="utf-8").read()
        open(p, "w", encoding="utf-8").write(s.replace(op[2], op[3]))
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
    print("dry: r1h 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
main()
