#!/usr/bin/env python3
# a233 로트 D 둘째 묶음(브리프 r1d2 — 외부 리뷰 5번 · 「개장 지연」 줄 · 1가) 구현자 변이.
# 틀은 r1d_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 1회 일치 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패는 CAUGHT 로 세지 않음 · 잡은 시험 이름 전부 출력 ·
# 변이마다 need(잡은 목록에 있어야) / deny(없어야) 판정 OK / BAD.
# 묶음(브리프 「변이」 최소 목록):
#   redir — ④ 리다이렉트 · 주소 허용 목록: CheckRedirect 제거(①②③ 이 잡아야 — ④ 만 잡으면 BAD: deny 로 셈) · ErrUseLastResponse → nil · 주소 검사 제거(④) ·
#           scheme / host / port 비교를 하나씩 뺌 · 호스트 비교를 접두 / 접미 일치로 · 주소 검사가 GET 만 / POST 만 봄 · 거절 때 base 를 부른 뒤 거절 ·
#           허용 호스트를 요청에서 읽음(자기 자신과 비교) · 기준 주소 없는 기록 전송이 다 통과(빈 기준 주소 = 검사 끔).
#   delay — ⑤ 「개장 지연」 줄: 줄이 B 칸을 다시 냄 · A 대신 B 를 셈 · 까닭 꼬리 삭제.
#   bar   — ⑥ 1가: < → <= · 가드 제거 · 가드를 넓은 관계로 넓힘 · 새 사건 조건을 「결함 봉이 있었으면 늘」 로 · 「마지막 봉이 결함」 대신 「첫 봉이 결함」 으로 ·
#           새 사건 삭제 · 사유 글자 값 · 리포트가 계좌마다 겹쳐 셈 · 리포트 결함 봉 수가 사건 건수를 셈 · 못 읽는 detail 을 0 으로 · 리포트 유효 봉 없음 건수를 다른 사유로.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [묶음 이름 · 변이 id ...]   (실호출 0 — 시험은 httptest 로컬 서버 · 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1d2_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1d2-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1d2-mut-"
PKG = ns["PKG"]


def digest():
    # 원본 패키지 무변이 확인 — 하위 폴더(testdata/ · rules/)까지(공용 틀은 맨 위 파일만 셈).
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest

RC, SR, RP, SE, AD = "run_cmd.go", "source_record.go", "report.go", "session.go", "account_day.go"
# ④
CR = "CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },"
ORIG = "case !r.sameOrigin(req.URL):"
SAME = "return o != nil && u.Scheme == o.Scheme && u.Hostname() == o.Hostname() && u.Port() == o.Port()"
REFUSE = "\t\treturn nil, fmt.Errorf(\"a233: %s request %s refused\", req.Method, why)"
SETO = "rec.origin = o"
C1, C2, C3 = "TestR1d2RedirectSameHostNotFollowed", "TestR1d2RedirectOtherHostNotFollowed", "TestR1d2TokenRedirectSendsKeysOnce"
L4, L4N = "TestR1d2RecorderRefusesOtherOrigin", "TestR1d2RecorderWithoutOriginRefusesAll"
# ⑤
OD = "TestR1dReportOpenDelayedLine"
GOLD = ["TestReportGoldenAndDeterministic", "TestV5dOldLedgerReportUnchanged"]
# ⑥
GUARD = "case mb.high.Cmp(mb.low) < 0:"
NOVALID = "if i, h := a.position(m, sym); h && a.Positions[i].StopUnjudged && len(bad[sym]) > 0 {"
EV = "log.event(a, m, sym, EventExitUnavailable, ReasonBarMalformedNoValidBar, \"\")"
INV, DST, SAME6, NOV, EQ, WIDE, PF, RPT = ("TestR1d2InvertedBarIsValueDefect", "TestR1d2InvertedBarDelayedStopOnNextValidBar", "TestR1d2InvertedBarSameAsExistingDefect",
                                           "TestR1d2NoValidBarAfterDefect", "TestR1d2EqualHighLowIsNotDefect", "TestR1d2WideRelationStaysNormal",
                                           "TestR1d2PriceFieldDefects", "TestR1d2ReportDefectLine")

# r1d3(2026-12-15) — 생존 B7 · B11 과 panic 으로만 잡히던 B1 을 닫는 시험(r1d3_survivor_test.go). need 를 그 시험으로 바꿈:
# B7 · B11 은 r1d2 판에서 SURVIVED 였으므로 옛 need(NOV · RPT)는 그 변이를 못 잡는 시험이었음.
EQ3, LIT3, CNT3 = "TestR1d3EqualHighLowBarsAreNormal", "TestR1d3NoValidBarReasonLiteral", "TestR1d3NoValidBarCountIgnoresOtherReasons"

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    # --- redir(④) ---
    ("H1", "redir", RC, [(CR, "")], "CheckRedirect 제거(기본 동작 — 10번까지 따라감)", [C1, C2, C3], [L4, L4N]),
    ("H2", "redir", RC, [(CR, "CheckRedirect: func(*http.Request, []*http.Request) error { return nil },")], "ErrUseLastResponse → nil(따라감)", [C1, C2, C3], [L4, L4N]),
    ("H3", "redir", SR, [(ORIG, "case false:")], "주소 검사 제거", [L4, L4N], [C1, C2, C3]),
    ("H4", "redir", SR, [(SAME, "return o != nil && u.Hostname() == o.Hostname() && u.Port() == o.Port()")], "scheme 비교를 뺌", [L4], [C1, C2, C3]),
    ("H5", "redir", SR, [(SAME, "return o != nil && u.Scheme == o.Scheme && u.Port() == o.Port()")], "host 비교를 뺌", [L4], [C1, C2, C3]),
    ("H6", "redir", SR, [(SAME, "return o != nil && u.Scheme == o.Scheme && u.Hostname() == o.Hostname()")], "port 비교를 뺌", [L4], [C1, C2, C3]),
    ("H7", "redir", SR, [(SAME, "return o != nil && u.Scheme == o.Scheme && strings.HasPrefix(u.Hostname(), o.Hostname()) && u.Port() == o.Port()")], "호스트 비교를 접두 일치로", [L4], [C1, C2, C3]),
    ("H8", "redir", SR, [(SAME, "return o != nil && u.Scheme == o.Scheme && strings.HasSuffix(u.Hostname(), o.Hostname()) && u.Port() == o.Port()")], "호스트 비교를 접미 일치로", [L4], [C1, C2, C3]),
    ("H9", "redir", SR, [(ORIG, "case req.Method == http.MethodGet && !r.sameOrigin(req.URL):")], "주소 검사가 GET 만 봄", [L4, L4N], [C1, C2, C3]),
    ("H10", "redir", SR, [(ORIG, "case req.Method == http.MethodPost && !r.sameOrigin(req.URL):")], "주소 검사가 POST 만 봄", [L4, L4N], [C1, C2, C3]),
    ("H11", "redir", SR, [(REFUSE, "\t\t_, _ = r.base.RoundTrip(req)\n" + REFUSE)], "거절 때 base 를 부른 뒤 거절", [L4, L4N], [C1, C2, C3]),
    ("H12", "redir", SR, [(SAME, "o = u\n\treturn o != nil && u.Scheme == o.Scheme && u.Hostname() == o.Hostname() && u.Port() == o.Port()")], "허용 기준 주소를 요청에서 읽음(자기 자신과 비교)", [L4, L4N], [C1, C2, C3]),
    ("H13", "redir", SR, [(SAME, "return o == nil || u.Scheme == o.Scheme && u.Hostname() == o.Hostname() && u.Port() == o.Port()")], "기준 주소 없는 기록 전송은 다 통과", [L4N], [C1, C2, C3]),
    ("H14", "redir", RC, [(SETO, "_ = o")], "openRecordedOfficial 이 기준 주소를 안 넘김(생산 기록 전송이 전부 거절)",
     [C1, L4], []),
    # --- delay(⑤) ---
    ("O1", "delay", RP, [('return fmt.Sprintf("A %d", n[AccountA])', 'return fmt.Sprintf("A %d · B %d · B-noavg %d", n[AccountA], n[AccountB], n[AccountBNoAvg])')], "개장 지연 줄이 B 칸을 다시 냄", [OD] + GOLD, []),
    ("O2", "delay", RP, [('return fmt.Sprintf("A %d", n[AccountA])', 'return fmt.Sprintf("A %d", n[AccountB])')], "개장 지연 줄이 A 대신 B 를 셈", [OD], []),
    ("O3", "delay", RP, [('})+" "+reportOpenDelayedLaneB)', "}))")], "까닭 꼬리 삭제", [OD] + GOLD, []),
    # --- bar(⑥) ---
    ("B1", "bar", SE, [(GUARD, "case mb.high.Cmp(mb.low) <= 0:")], "< → <=(고가 = 저가가 결함)", [EQ, EQ3], []),
    ("B2", "bar", SE, [(GUARD, "case false:")], "가드 제거", [INV, DST, SAME6, NOV, PF], []),
    ("B3", "bar", SE, [(GUARD, "case mb.high.Cmp(mb.low) < 0 || mb.open.Cmp(mb.low) < 0 || mb.open.Cmp(mb.high) > 0 || mb.close.Cmp(mb.low) < 0 || mb.close.Cmp(mb.high) > 0:")],
     "가드를 넓은 관계로 넓힘", [WIDE], []),
    ("B4", "bar", AD, [(NOVALID, "if i, h := a.position(m, sym); h && i >= 0 && len(bad[sym]) > 0 {")], "새 사건 조건을 「결함 봉이 있었으면 늘」 로", [NOV], []),
    ("B5", "bar", AD, [(NOVALID, "if i, h := a.position(m, sym); h && i >= 0 && len(bad[sym]) > 0 && bad[sym][mins[0]] {")], "「마지막 봉이 결함」 대신 「첫 봉이 결함」 으로", [NOV], []),
    ("B6", "bar", AD, [(EV, "_ = sym")], "새 사건 삭제", [NOV], []),
    ("B7", "bar", "account.go", [('ReasonBarMalformedNoValidBar = "bar_malformed_no_valid_bar"', 'ReasonBarMalformedNoValidBar = "bar_malformed_last"')], "사유 글자 값", [LIT3], []),
    ("B8", "bar", RP, [("\t\t\t\t\tif seen[k] {\n\t\t\t\t\t\tcontinue\n\t\t\t\t\t}\n", "")], "리포트 결함 봉 수가 계좌마다 겹쳐 셈", [RPT], []),
    ("B9", "bar", RP, [("bars[m] += n", "bars[m] += n / n")], "리포트 결함 봉 수가 사건 건수를 셈", [RPT], []),
    ("B10", "bar", RP, [("\t\t\t\t\t\tunread[m]++\n\t\t\t\t\t\tcontinue\n", "\t\t\t\t\t\tcontinue\n")], "못 읽는 detail 을 셈 불가 대신 0 으로", [RPT], []),
    ("B11", "bar", RP, [("e.Kind == EventExitUnavailable && e.Reason == ReasonBarMalformedNoValidBar", "e.Kind == EventExitUnavailable")], "유효 봉 없음 건수가 다른 청산 판정 불가까지 셈", [CNT3], []),
]


def groups_of(sel):
    names = {g for _, g, *_ in M}
    ids = set()
    for a in sel:
        if a in names:
            ids |= {mid for mid, g, *_ in M if g == a}
        else:
            ids.add(a)
    return ids


def run_all(only):
    # 공용 틀의 run_all 과 같은 순서(대조군 → 변이 → 끝 대조군 → sha256) — 변이마다 need/deny 판정만 더함.
    start = digest()
    print(f"SOURCE sha256 {start}", flush=True)
    ns["fresh"]()
    v, d = ns["run"]()
    print(f"CONTROL (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("control not GREEN — stop")
    tally, bad = {}, 0
    for mid, g, f, pairs, desc, need, deny in M:
        if only and mid not in only:
            continue
        ns["fresh"]()
        miss = ns["apply"]((mid, f, pairs, desc))
        if miss:
            v, d = "NOT_APPLIED", [miss]
        else:
            v, d = ns["run"]()
        ok = v == "CAUGHT" and all(n in d for n in need) and not any(n in d for n in deny)
        bad += not ok
        tally[v] = tally.get(v, 0) + 1
        print(f"{mid} [{g}] {v} {'OK' if ok else 'BAD'} | {desc} | {f} | need {need} deny {deny} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
    ns["fresh"]()
    v, d = ns["run"]()
    print(f"CONTROL-END (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("end control not GREEN — results invalid")
    end = digest()
    print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}", flush=True)
    if end != start:
        sys.exit("source package changed during the run")
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())), "· need/deny 어긋남", bad)


ns["run_all"] = run_all
only = groups_of(args)

if DRY:
    bad = n = 0
    for mid, g, f, reps, *_ in M:
        if only and mid not in only:
            continue
        n += 1
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for old, new in reps:
            c = s.count(old)
            if c != 1 or old == new:
                bad += 1
                print("ANCHOR", mid, c, repr(old[:70]))
    print("dry: 변이", n, "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
sys.argv = [HARN, ROOT] + sorted(only)
ns["main"]()
