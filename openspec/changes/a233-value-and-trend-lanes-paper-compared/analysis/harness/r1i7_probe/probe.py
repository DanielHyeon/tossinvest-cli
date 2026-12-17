#!/usr/bin/env python3
# a233 r1i 후속(r1i7 — 시험 전용 로트) 「못 잡은 이유를 돌려서 확인」 하네스(브리프 r1i-brief-4 2번).
# 변이를 넣은 사본(tools/a233-r1i7-probe-<pid>/ — 원본 패키지는 안 바꿈)에 임시 출력 줄(PROBE …)을 더 넣고 지정 시험(또는 패키지 전건)을 돌려,
# 변이가 건드린 값이 시험 입력에서 원본과 같은 값이 되는지 · 아예 안 읽히는지 · 읽히지만 단언이 그 값을 안 보는지를 실제 값으로 찍음.
# 변이 손짓은 Manager 하네스(r1i_mgr_mutation) · 구현자 하네스(r1i_mutation)와 같은 글자. 사본은 끝나면 지움. 메모리 상한 6G(systemd-run).
# PROBE 줄은 바로 앞의 「=== RUN」 시험 이름을 붙여 출력함(병렬 시험이 있으면 귀속이 흐릴 수 있음 — 이 로트의 지정 시험은 t.Parallel 을 안 씀).
# 실행: python3 -I <this> <워크트리 루트> <id> [<id> ...]   (실호출 0 — 시험은 지어낸 입력 · 로컬 fixture 만)
import hashlib, os, re, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-r1i7-probe-{os.getpid()}")
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]

VG, RC, SO, RG, RR, GD = "verify_gate.go", "run_cmd.go", "supply_official.go", "regime.go", "report_r1i.go", "regime_index_guard.go"
P = lambda s: "\t" + "println(fmt.Sprintf(" + s + "))\n"

# (id, [(파일, 옛, 새)], go test -run 정규식(None = 패키지 전건), 설명)
LAST = "\t\tlast = prev.refs[n-1].day\n"
LASTIN = "\t\t\tprev, lastIn = next, stored[0]\n"
ROWS = "\tfor i := first; i < len(stateFiles); i++ {\n\t\tif !bytes.Equal(got[i], stored[i]) {\n\t\t\trows = append(rows,"
VCAP = "\tif r := []rune(s); len(r) > stateDiffValueMax {\n"
WIN = "indexBarDefects(avail[n-ma200Days:], tradingDays)"
PASS = "newOfficialSupplier(context.Background(), a, rec, m, state, day, vs[m])"
STG = "\t\tfor _, l := range r.stages(m, stageSignals) {\n\t\t\tif c := l.acc.Ledger.Progress[m].Regime.Code; c == ReasonIndexBarMissing"
CALL = "\t\tres, err := s.a.Calendar(s.ctx, string(s.m), p)\n"
PROBE_DAYS = ("\nfunc probeDays(b []byte) []string {\n\tvar in struct {\n\t\tDay struct {\n\t\t\tTradingDays []string `json:\"trading_days\"`\n"
              "\t\t} `json:\"day\"`\n\t}\n\t_ = json.Unmarshal(b, &in)\n\treturn in.Day.TradingDays\n}\n"
              "\nfunc probeOnly(a, b []string) []string {\n\tseen := map[string]bool{}\n\tfor _, d := range b {\n\t\tseen[d] = true\n\t}\n"
              "\tvar out []string\n\tfor _, d := range a {\n\t\tif !seen[d] {\n\t\t\tout = append(out, d)\n\t\t}\n\t}\n\treturn out\n}\n")
VLAST = "func vmLast(v verifiedMarket) string {\n\tif len(v.refs) == 0 {\n\t\treturn \"\"\n\t}\n\treturn v.refs[len(v.refs)-1].day\n}\n"

PROBES = [
    ("N1", [(SO, LAST, "\t\tlast = prev.refs[0].day\n\t" + P('"PROBE N1 refs=%d refs[0].day=%s refs[n-1].day=%s same=%t", n, prev.refs[0].day, prev.refs[n-1].day, prev.refs[0].day == prev.refs[n-1].day')),
            (SO, "\tvar out []string\n\tfor cur := s.day; ; {\n", "\tif len(prev.refs) == 0 {\n\t" + P('"PROBE N1 refs=0 (첫 단계 · 사슬 끝점 읽기 없음) last=%q", last') + "\t}\n\tvar out []string\n\tfor cur := s.day; ; {\n")],
     "^TestR1iChainListAndCalls$", "사슬 끝점을 첫 단계 날로"),
    ("N11", [(VG, LASTIN, "\t\t\tprev = next\n\t\t\tif lastIn == nil {\n\t\t\t\tlastIn = stored[0]\n\t\t\t}\n\t\t\tprobeLast = stored[0]\n"),
             (VG, "\t\tvar lastIn []byte\n", "\t\tvar lastIn, probeLast []byte\n"),
             (VG, "\t\tvm := verifiedMarket{refs: refs, ledger: prev}\n",
              "\t\tif lastIn != nil {\n\t\t\tfd, ld := probeDays(lastIn), probeDays(probeLast)\n\t" +
              P('"PROBE N11 %s refs=%d first_stage=%s last_stage=%s first_len=%d last_len=%d only_in_last=%v only_in_first=%v", m, len(refs), refs[0].name(), refs[len(refs)-1].name(), len(fd), len(ld), probeOnly(ld, fd), probeOnly(fd, ld)').replace("\t", "\t\t\t", 1) +
              "\t\t}\n\t\tvm := verifiedMarket{refs: refs, ledger: prev}\n"),
             (VG, "\nfunc enc(v any) string {", PROBE_DAYS + "\nfunc enc(v any) string {")],
     "^TestR1iChainHoleIsIndexBarMissingOnRun$", "저장 목록을 첫 단계에서 읽음"),
    ("N29", [(VG, ROWS, ROWS.replace("i < len(stateFiles)", "i < first+1")),
             (VG, "\tif first == 0 {\n\t\treturn nil\n\t}\n",
              "\tif first == 0 {\n\t\treturn nil\n\t}\n\t{\n\t\tvar df []string\n\t\tfor i := 1; i < len(stateFiles); i++ {\n\t\t\tif !bytes.Equal(got[i], stored[i]) {\n\t\t\t\tdf = append(df, stateFiles[i])\n\t\t\t}\n\t\t}\n\t" +
              P('"PROBE N29 %s %s 갈린 파일 %v", where, stage, df') + "\t}\n")],
     "^TestR1iVerifyReasonsAndList$", "불일치 목록이 처음 갈린 파일만"),
    ("N28", [(VG, VCAP, "\t" + P('"PROBE N28 칸 글자 수 %d", len([]rune(s))').lstrip("\t") + "\tif r := []rune(s); len(r) > stateDiffValueMax*1000 {\n")],
     "^TestR1iDiffListCap$", "값 글자 상한이 사실상 없음"),
    ("N36", [(RG, WIN, "indexBarDefects(dc[len(dc)-ma200Days:], tradingDays)"),
             (RG, "\tavail := dc[:n]\n", "\tavail := dc[:n]\n" + P('"PROBE N36 asOf=%s 봉 %d · asOf 이하 %d · asOf 뒤 %d", asOf, len(dc), n, len(dc)-n'))],
     "^TestR1iRegimeIndexGuard$", "가드 창을 asOf 뒤 봉까지"),
    ("N14", [(RC, PASS, PASS.replace("vs[m]", "vs[MarketKR]")),
             (RC, "\tsup, err := newOfficialSupplier(", P('"PROBE N14 m=%s 자기 L=%q 목록 %d · KR L=%q 목록 %d · 같음=%t", m, vmLast(vs[m]), len(vs[m].days), vmLast(vs[MarketKR]), len(vs[MarketKR].days), vmLast(vs[m]) == vmLast(vs[MarketKR]) && fmt.Sprint(vs[m].days) == fmt.Sprint(vs[MarketKR].days)') + "\tsup, err := newOfficialSupplier("),
             (VG, "\nfunc enc(v any) string {", "\n" + VLAST + "\nfunc enc(v any) string {")],
     None, "run 이 공급자에 늘 KR 검증 결과"),
    # N14b: 같은 변이에서, 공급자가 KR 결과로 만든 거래일 목록과 자기 시장 결과로 만들었을 목록을 같은 자리에서 견줌
    # (두 끝점이 다 「P1 만」 갈래(단계 없음 · L ≥ D)일 때만 호출 없이 다시 만들 수 있음 — 아니면 그렇다고 찍음).
    ("N14b", [(RC, PASS, PASS.replace("vs[m]", "vs[MarketKR]")),
              (RC, "\tsup, err := newOfficialSupplier(", "\tprobeOwn, probeSet = vs[m], true\n\tsup, err := newOfficialSupplier("),
              (SO, "\tsort.Strings(s.days)\n\ts.shared = rec.take()\n",
               "\tsort.Strings(s.days)\n\tif probeArmed {\n\t\tlast := func(v verifiedMarket) string {\n\t\t\tif len(v.refs) == 0 {\n\t\t\t\treturn \"\"\n\t\t\t}\n\t\t\treturn v.refs[len(v.refs)-1].day\n\t\t}\n"
               "\t\tp1 := func(l string) bool { return l == \"\" || l >= day }\n\t\town, used := last(probeOwn), last(prev)\n"
               "\t\tif !p1(own) || !p1(used) {\n\t" + P('"PROBE N14b %s D=%s 자기 L=%q · 넘긴 L=%q — 둘 중 하나가 사슬을 걸음(호출 없이 비교 불가)", m, day, own, used').replace("\t", "\t\t", 1) +
               "\t\t} else {\n\t\t\talt := map[string]bool{day: true}\n\t\t\tfor _, d := range append(slices.Clone(chain), probeOwn.days...) {\n\t\t\t\tif d < day {\n\t\t\t\t\talt[d] = true\n\t\t\t\t}\n\t\t\t}\n"
               "\t\t\tfor _, b := range s.index {\n\t\t\t\tif d, _ := dailyDate(markets[m], b.Timestamp); d < day {\n\t\t\t\t\talt[d] = true\n\t\t\t\t}\n\t\t\t}\n"
               "\t\t\tvar al []string\n\t\t\tfor d := range alt {\n\t\t\t\tal = append(al, d)\n\t\t\t}\n\t\t\tsort.Strings(al)\n\t" +
               P('"PROBE N14b %s D=%s 자기 L=%q · 넘긴 L=%q — 둘 다 P1 만, 목록 같음=%t (넘긴 결과로 %d · 자기 결과로 %d)", m, day, own, used, fmt.Sprint(al) == fmt.Sprint(s.days), len(s.days), len(al)').replace("\t", "\t\t\t", 1) +
               "\t\t}\n\t}\n\ts.shared = rec.take()\n"),
              (SO, "\ts := &officialSupplier{ctx: ctx,", "\tprobeArmed := probeSet\n\tprobeSet = false\n\ts := &officialSupplier{ctx: ctx,"),
              (SO, "\nfunc officialToSession(", "\nvar (\n\tprobeOwn verifiedMarket\n\tprobeSet bool\n)\n\nfunc officialToSession(")],
     None, "run 이 공급자에 늘 KR 검증 결과 — 목록 비교"),
]
# N14c · N14c0: 같은 임시 출력(공급자가 만든 거래일 목록 · 그 run 의 달력 요청 순서)을 변이 사본(N14c)과 무변이 사본(N14c0)에서 찍어 견줌 —
# US run 이 있는 시험 전부(N14 1차 출력에서 m=US 이고 자기 L ≠ 넘긴 L 인 run 이 있는 시험). 두 출력이 줄마다 같으면 그 시험에서 변이는 관측되지 않음.
N14C_TESTS = ("^(TestRunCommandEndToEnd|TestRunDisclosureArgs|TestReportCarriesUniverseBasisAndLateFetchCount|TestRunRefusesRewriteBeforeOpening|"
              "TestRunUSResumesSignalsAfterFillsOnly|TestRunUSResumesNextDayAfterFillsOnlyDay|TestRunUSLaneAReachesGapRule|TestRunUSForm4OnOffIdentical|"
              "TestRunUSSkippedDayIsBackfillPerStage|TestRunUSReportHeadHasEarningsReasonLine)$")
N14C_PROBE = [
    (RC, "\tsup, err := newOfficialSupplier(", P('"PROBE N14c run %s %s 자기 L=%q 목록 %d", m, day, vmLast(vs[m]), len(vs[m].days)') + "\tsup, err := newOfficialSupplier("),
    (RC, "\tsup.disc, sup.ds = runDeps.disc, ds\n", P('"PROBE N14c %s %s 공급자 목록 %d개 %s ~ %s · sha %x", m, day, len(sup.days), sup.days[0], sup.days[len(sup.days)-1], sha256.Sum256([]byte(strings.Join(sup.days, ",")))') + "\tsup.disc, sup.ds = runDeps.disc, ds\n"),
    (RC, "\nimport (\n", "\nimport (\n\t\"crypto/sha256\"\n"),
    ("official.go", "func (a *officialAdapter) Calendar(ctx context.Context, country, date string) (officialCalendarResult, error) {\n",
     "func (a *officialAdapter) Calendar(ctx context.Context, country, date string) (officialCalendarResult, error) {\n" + P('"PROBE N14c 달력 요청 %s %s", country, date')),
    (VG, "\nfunc enc(v any) string {", "\n" + VLAST + "\nfunc enc(v any) string {"),
]
PROBES += [
    ("N14c", [(RC, PASS, PASS.replace("vs[m]", "vs[MarketKR]"))] + N14C_PROBE, N14C_TESTS, "run 이 공급자에 늘 KR 검증 결과 — 변이 사본"),
    ("N14c0", list(N14C_PROBE), N14C_TESTS, "같은 임시 출력 — 무변이 사본(대조)"),
]
PROBES += [
    ("N40", [(RR, STG, STG.replace("Progress[m]", "Progress[MarketKR]")),
             (RR, "\t\tfor _, l := range r.stages(m, stageSignals) {\n",
              "\t\tfor _, l := range r.stages(m, stageSignals) {\n\t\t\tif m != MarketKR {\n\t\t\t" + P('"PROBE N40 %s %s 자기 코드 %q · KR 코드 %q", m, l.ref.day, l.acc.Ledger.Progress[m].Regime.Code, l.acc.Ledger.Progress[MarketKR].Regime.Code').lstrip("\t") + "\t\t\t}\n")],
     None, "리포트 줄이 늘 KR 국면"),
    ("N4", [(SO, CALL, P('"PROBE N4 %s 사슬 달력 호출 %s", s.m, p') + "\t\tres, err := s.a.Calendar(s.ctx, string(MarketKR), p)\n")],
     None, "사슬이 늘 KR 달력"),
    ("R05", [(GD, "ReasonIndexBarMissing   = \"index_bar_missing\"", "ReasonIndexBarMissing   = \"index_bar_gap\"")], None, "사유 글자 index_bar_missing 바꿈"),
    ("R06", [(GD, "ReasonIndexBarMalformed = \"index_bar_malformed\"", "ReasonIndexBarMalformed = \"index_bar_bad\"")], None, "사유 글자 index_bar_malformed 바꿈"),
]


def digest():
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


def run_one(pid, ops, regex, desc):
    shutil.rmtree(MUT, ignore_errors=True)
    shutil.copytree(PKG, MUT)
    for f, old, new in ops:
        p = os.path.join(MUT, f)
        s = open(p, encoding="utf-8").read()
        if s.count(old) != 1:
            print(f"{pid} ANCHOR {f} matches {s.count(old)}: {old[:70]!r}")
            return
        open(p, "w", encoding="utf-8").write(s.replace(old, new))
    cmd = MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-v", "."]
    if regex:
        cmd[-1:-1] = ["-run", regex]
    r = subprocess.run(cmd, cwd=MUT, capture_output=True, text=True, timeout=900)
    out = r.stdout + r.stderr
    print(f"## {pid} — {desc} · 시험 {regex or '패키지 전건'} · rc {r.returncode}")
    if "[build failed]" in out or "[setup failed]" in out:
        print("BUILD FAILED"); print("\n".join(out.splitlines()[:20])); return
    cur, seen = "-", {}
    lines = out.splitlines()
    for i, l in enumerate(lines):
        m = re.match(r"^=== (RUN|CONT)\s+(\S+)", l)
        if m:
            cur = m.group(2)
        if l.startswith("PROBE "):
            k = (cur, l)
            seen[k] = seen.get(k, 0) + 1
    for (t, l), n in seen.items():
        print(f"{t}: {l}" + (f"  (×{n})" if n > 1 else ""))
    # 실패한 시험과 그 메시지(들여쓴 줄) — 지정 시험 밖에서 잡은 시험이 무엇을 단언해 잡았는지
    for i, l in enumerate(lines):
        if re.match(r"^\s*--- FAIL", l):
            print(l)
        elif re.match(r"^\s+\S+_test\.go:\d+:", l):
            print(l[:600])
    print("panic:", bool(re.search(r"^panic: ", out, re.M)))


def main():
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-r1i7-probe-")]
    if stale:
        sys.exit(f"stale probe copies: {stale}")
    start = digest()
    print("SOURCE sha256", start)
    want = sys.argv[2:]
    try:
        for pid, ops, regex, desc in PROBES:
            if pid in want:
                run_one(pid, ops, regex, desc)
    finally:
        shutil.rmtree(MUT, ignore_errors=True)
    end = digest()
    print("SOURCE sha256", end, "unchanged" if end == start else "CHANGED")


main()
