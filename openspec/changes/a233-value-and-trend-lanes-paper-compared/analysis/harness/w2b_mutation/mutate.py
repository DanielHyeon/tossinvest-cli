#!/usr/bin/env python3
# a233 W2b 자기 변이 하네스 — 패키지를 사본(tools/a233-w2b-mut-<pid>/)에 떠서 변이 하나씩 넣고 스위트 전체를 돌림(W2a 하네스와 같은 틀).
# 무변이 대조군이 GREEN 이 아니면 멈춤(사본이 깨지면 모든 변이가 CAUGHT 로 찍힘).
# 빌드 실패는 CAUGHT 로 세지 않음. 각 변이의 (옛, 새) 쌍은 정확히 한 곳에만 맞아야 함(아니면 하네스 오류로 멈춤).
# 실행: python3 -I <this> <저장소 루트> [변이 id ...]   (저장소 루트는 인자로 받음 — 절대경로를 박지 않음)
import os, re, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-w2b-mut-{os.getpid()}")
STALE_PREFIX = "a233-w2b-mut-"

# (id, 파일, [(옛, 새), ...], 설명 — 잡아야 하는 시험)
M = [
    # --- 0. W2a 이월(총괄 지시 1 · 2) ---
    ("a13a", "assemble_lanea.go", [("DPS: dps, ObservedPrice: price}", "DPS: dps, ObservedPrice: \"1\"}")],
     "KR 채점 관측가를 1 로 → 점수 값 시험"),
    ("a13b", "assemble_lanea.go", [("\t\"context\"\n", "\t\"context\"\n\t\"math/big\"\n"),
                                   ("DPS: dps, ObservedPrice: price}",
                                    "DPS: dps, ObservedPrice: func() string { r, _ := new(big.Rat).SetString(price); return r.Mul(r, big.NewRat(2, 1)).FloatString(0) }()}")],
     "KR 채점 관측가를 종가 2배로 → 점수 값 시험"),
    ("D72a", "disclosure_cache.go", [("kind: discDocFnltt, parts: []string{corp, strconv.Itoa(year), reprt}, daily: true}",
                                      "kind: discDocFnltt, parts: []string{corp, strconv.Itoa(year), reprt}}")],
     "정기보고서를 고정 이름으로(D10 72 되돌림) → 단계 날짜 만료 시험"),
    ("D72b", "disclosure_cache.go", [("kind: discDocAlot, parts: []string{corp, strconv.Itoa(year), dartReprtFY}, daily: true}",
                                      "kind: discDocAlot, parts: []string{corp, strconv.Itoa(year), dartReprtFY}}")],
     "배당을 고정 이름으로(D10 72 되돌림) → 단계 날짜 만료 시험"),
    ("T01", "disclosure_cache.go", [("s.now().Sub(at) > discCompanyTTL {", "false && s.now().Sub(at) > discCompanyTTL {")],
     "기업개황 만료 검사 삭제 → TTL 시험"),
    ("T02", "disclosure_cache.go", [("const discCompanyTTL = 30 * 24 * time.Hour", "const discCompanyTTL = 24 * time.Hour")],
     "기업개황 만료 24시간 → TTL 시험"),
    ("T03", "disclosure_cache.go", [("s.now().Sub(at) > discCompanyTTL {", "s.now().Sub(at) >= discCompanyTTL {")],
     "만료 경계 >= → TTL 경계 시험"),
    ("N01", "disclosure_cache.go", [("for i := 0; s.notJSON(d, err); i++ {", "for i := 0; false && s.notJSON(d, err); i++ {")],
     "비 JSON 재시도 끔 → 재시도 · not_json 사유 시험"),
    ("N02", "disclosure_cache.go", [("{1 * time.Second, 2 * time.Second, 4 * time.Second}", "{1 * time.Second, 2 * time.Second}")],
     "재시도 2회 → 재시도 횟수 시험"),
    ("N03", "disclosure_cache.go", [("{1 * time.Second, 2 * time.Second, 4 * time.Second}", "{1 * time.Second, 2 * time.Second, 2 * time.Second}")],
     "백오프 간격 바꿈 → 대기 기록 시험"),
    ("N04", "disclosure_cache.go", [("discReasonCoverage, discReasonNotJSON:\n\t\treturn false", "discReasonCoverage:\n\t\treturn false")],
     "not_json 을 일시로 → 결정 · 일시 분할 시험"),
    ("N05", "disclosure_cache.go", [("if werr := s.wait(ctx, discNotJSONBackoff[i]); werr != nil {",
                                     "if werr := s.wait(ctx, discNotJSONBackoff[i]); false && werr != nil {")],
     "대기 중 취소 무시 → ctx 취소 시험"),
    ("N06", "disclosure_cache.go", [("\t\ts.tap.body = nil\n\t\terr = call(at)", "\t\terr = call(at)")],
     "재시도 전 붙잡은 본문 비우기 삭제 → 재시도 시험"),
    ("N07", "disclosure_cache.go", [("d.kind == discDocCorpCode || d.kind == discDocForm4 ||", "d.kind == discDocCorpCode ||")],
     "Form 4(XML)도 비 JSON 재시도 → Form 4 호출 수 시험"),
    ("N08", "disclosure_cache.go", [("return s.tap.body != nil && !json.Valid(s.tap.body)", "return s.tap.body != nil")],
     "JSON 인 모양 불일치도 재시도 → schema 는 재시도 없음 시험"),
    ("F4a", "disclosure_cache.go", [("kind: discDocForm4, parts: []string{f.Accession}}", "kind: discDocForm4, parts: []string{f.Accession}, daily: true}")],
     "Form 4 를 날짜 이름으로(만료 생김) → 접수번호 캐시 시험"),
    ("F4b", "disclosure_cache.go", [("if _, err := parseForm4(b, cik, f.Accession); err != nil {",
                                     "if _, err := parseForm4(b, cik, f.Accession); false && err != nil {")],
     "해석 못 하는 Form 4 원문도 캐시 → Form 4 실패 시험"),
    ("F4c", "disclosure_cache.go", [("why, ok := discMissReason(discDocForm4, err)\n\t\tif !ok {", "why, ok := discMissReason(discDocForm4, err)\n\t\tif !ok && false {")],
     "Form 4 일시 실패를 확인 불가로 굳힘 → 단계 미기록 시험"),
    ("c6", "disclosure_cache.go", [("if _, err := time.Parse(time.RFC3339Nano, e.FetchedAt); err != nil {",
                                    "if _, err := time.Parse(time.RFC3339Nano, e.FetchedAt); false && err != nil {")],
     "fetched_at 모양 틀린 캐시를 적중으로 → 재조회 시험"),
    ("c18", "disclosure_cache.go", [("parseEdgarFacts(body, cik, day, at)", "parseEdgarFacts(body, cik, \"9999-12-31\", at)")],
     "세션 경유 companyfacts 에 판정일 안 넘김 → as-of 경계 시험"),
    ("a4", "assemble_lanea.go", [("d.DPS.FilingID[:8] > strings.ReplaceAll(day, \"-\", \"\")", "d.DPS.FilingID[:8] >= strings.ReplaceAll(day, \"-\", \"\")")],
     "KR 배당 접수일 당일 제외 → 당일 포함 경계 시험"),
    ("a9", "assemble_lanea.go", [("\t\t\tmissing = append(missing, why)", "\t\t\t_ = why")],
     "필요 보고서 결정적 실패 사유 버림 → missing 시험"),
    ("a22", "assemble_lanea.go", [("\tslices.Sort(r.Missing)", "\t_ = r.Missing")],
     "결측 사유 정렬 삭제 → 정렬 시험"),
    ("a3", "assemble_lanea.go", [("in.LaneAScores = []LaneAScore{}", "in.LaneAScores = nil")],
     "가격 통과 0 의 lane_a_scores 를 null 로 → [] 시험"),
    ("s1", "supply_official.go", [("if s.a.AuthStopped() || s.a.Transient() != \"\" {", "if s.a.Transient() != \"\" {")],
     "인증 걸쇠 뒤에도 공시 호출 → 인증 실패 호출 0 시험"),
    # --- 응답 형식 오류 표지(D10 71 · 총괄 지시 2) ---
    ("G01", "lanea.go", [("if cand.DisclosureGap != \"\" && cand.MarketCap != nil && (", "if false && cand.DisclosureGap != \"\" && cand.MarketCap != nil && (")],
     "갭 사유 분기 삭제 → response_format_error 시험"),
    ("G02", "lanea.go", [("if cand.DisclosureGap != \"\" && cand.MarketCap != nil && (", "if cand.DisclosureGap != \"\" && (")],
     "시총 nil 에도 갭 사유 → 시총 nil = input_missing 시험"),
    ("G03", "lanea.go", [("|| cand.Item6 == nil || cand.Sector == nil) {", "|| cand.Item6 == nil) {")],
     "업종 nil 은 갭 사유에서 뺌 → 업종 결측 갭 시험"),
    ("G04", "assemble_lanea.go", [("c.DisclosureGap = disclosureGapResponseFormat", "c.DisclosureGap = \"\"")],
     "조립기가 표지를 안 붙임 → 비 JSON 한 종목 · US 갭 시험"),
    ("G05", "state.go", [("if c.DisclosureGap != \"\" && !slices.Contains(disclosureGapReasons, c.DisclosureGap) {",
                          "if false && c.DisclosureGap != \"\" && !slices.Contains(disclosureGapReasons, c.DisclosureGap) {")],
     "허용 목록 검사 삭제 → 단계 입력 거절 시험"),
    ("G06", "state.go", [("{\"not_json\", \"schema\", \"unmeasured_shape\", \"body_too_large\"}", "{\"schema\", \"unmeasured_shape\", \"body_too_large\"}")],
     "형식 결측에서 not_json 뺌 → 상수 고정 · 건수 시험"),
    ("G07", "state.go", [("strings.HasSuffix(why, \"_\"+r)", "strings.Contains(why, r)")],
     "접미 대신 포함 → 형식 결측 판정 시험"),
    # --- 레인 · 실행 ---
    ("L01", "assemble_lanea.go", [("func (laneADisc) Lanes() (bool, bool) { return true, false }", "func (laneADisc) Lanes() (bool, bool) { return false, false }")],
     "Lanes 되돌림 → 생산 US 거부 안 됨 시험"),
    ("L02", "assemble_lanea.go", [("in.Earnings, in.Form4 = []EarnRecord{}, []Form4Result{}", "in.Earnings, in.Form4 = nil, nil")],
     "US 기록 0건을 null 로 → 통과 0 기록 시험"),
    ("L03", "assemble_lanea.go", [("err = usLaneARecords(ctx, ds, in, &rec, cand, ciks[cand.Symbol], sub, subWhy, fut)",
                                   "_, _, _ = sub, subWhy, fut")],
     "실적 구간 · Form 4 조립 안 함 → US 조립 시험"),
    ("R01", "run_cmd.go", [("\tif !krFills {\n\t\tif ds, err = runDeps.discOpen(", "\tif true {\n\t\tif ds, err = runDeps.discOpen(")],
     "KR 체결 회차도 공시 세션 엶 → 세션 0 시험"),
    ("R02", "run_cmd.go", [("krFills := m == MarketKR && stage == StageFills", "krFills := false")],
     "KR 체결 회차 구분 삭제 → 공시 인자 거절 · 세션 0 시험"),
    ("R03", "run_cmd.go", [("ds.future = sup.futureDays", "_ = sup.futureDays")],
     "run 이 미래 거래일 공급자를 안 끼움 → US run 실적 구간 시험"),
    # --- US 실적 구간 ---
    ("U01", "assemble_us.go", [("if e.date < p3 {", "if e.date <= p3 {")],
     "p3 경계 → 지난 구간 경계 시험"),
    ("U02", "assemble_us.go", [("e.date > future[earnWindowTradingDays] {", "e.date >= future[earnWindowTradingDays] {")],
     "넷째 미래 거래일 경계 → 구간 밖 경계 시험"),
    ("U03", "assemble_us.go", [("\t\t\tif err != nil {\n\t\t\t\treturn nil, err\n\t\t\t}\n\t\t\tf.days = d", "\t\t\tif err != nil {\n\t\t\t\treturn nil, nil\n\t\t\t}\n\t\t\tf.days = d")],
     "미래 거래일 일시 실패를 삼킴 → 단계 미기록 시험"),
    ("U04", "assemble_us.go", [("if !f.done {", "if true {")],
     "미래 거래일을 후보마다 받음 → 달력 호출 수 시험"),
    ("U05", "assemble_us.go", [("if sub.CoveredFrom != \"\" {", "if false && sub.CoveredFrom != \"\" {")],
     "submissions 범위 검사 삭제 → coverage 시험"),
    ("U06", "assemble_us.go", [(".Format(\"2006-01-02\") >= p3 {", ".Format(\"2006-01-02\") > p3 {")],
     "범위 경계 → coverage 경계 시험"),
    ("U07", "assemble_us.go", [("usDayDist(g, est) < nd {", "usDayDist(g, est) <= nd {")],
     "짝짓기 같은 거리면 늦은 추정 → 짝짓기 시험"),
    ("U08", "assemble_us.go", [("if actual == nil || nd < best {", "if actual == nil || nd <= best {")],
     "실제 접수일 같은 거리면 늦은 것 → 기록 시험"),
    ("U09", "assemble_us.go", [("if err != nil || len(future) == 0 {", "if err != nil {")],
     "미래 거래일 0 이어도 판정 → 미확인 시험"),
    ("U10", "assemble_us.go", [("inWindow = inWindow || why == EarnNotHeldWindow", "inWindow = why == EarnNotHeldWindow")],
     "마지막 추정만 봄 → 구간 안 우선 시험"),
    ("U11", "assemble_us.go", [("case len(unpassed) == 0:", "case false:")],
     "직전 연도 8-K 없음 보류 삭제 → 보류 시험"),
    ("U12", "assemble_us.go", [("\t\t\trecs = append(recs, r)\n\t\t\tbreak", "\t\t\trecs = append(recs, r)")],
     "지난 추정 기록을 전부 → 기록 시험"),
    ("U13", "assemble_us.go", [("f.FilingDate <= day {", "f.FilingDate < day {")],
     "판정일 당일 8-K 제외 → 당일 포함 시험"),
    ("U14", "assemble_us.go", [("\t\tin.Form4 = append(in.Form4, Form4Result{Symbol: cand.Symbol, Status: Form4StatusUnavailable, Reason: subWhy})\n", "")],
     "submissions 없을 때 Form 4 확인 불가 기록 누락 → Form 4 실패 시험"),
    ("U15", "assemble_us.go", [("case inWindow:", "case inWindow && !unknown:")],
     "구간 안보다 미확인 우선 → 우선순위 시험"),
    # --- 미래 거래일 공급 ---
    ("P01", "supply_official.go", [("len(out) < usFutureDays;", "len(out) < usFutureDays-1;")],
     "미래 거래일 6개 → 공급 시험"),
    # P02(pass1 생존): futureDays 의 날짜 불일치 검사는 어댑터(official.go Calendar)와 이중이라 리뷰 뒤 지움 — 이제 판정 한 곳을 변이함.
    ("P02b", "official.go", [("if resp.Today.Date != date {", "if false && resp.Today.Date != date {")],
     "어댑터의 달력 날짜 불일치 검사 삭제 → 공급 시험(today date mismatch)"),
    ("P03", "supply_official.go", [("|| !officialValidDate(sd.NextBusinessDay) || sd.NextBusinessDay <= cur {", "|| !officialValidDate(sd.NextBusinessDay) {")],
     "뒤로 가는 다음 영업일 허용 → 공급 시험"),
    ("P04", "supply_official.go", [("if _, err := s.calendar(cur); err != nil {\n\t\t\treturn nil, err", "if _, err := s.calendar(cur); err != nil {\n\t\t\treturn out, nil")],
     "달력 오류를 미확인으로 → 공급 오류 시험"),
    # --- 리포트 ---
    ("Q01", "report.go", [("\t\treturn \" (\" + reportFillNoDisc + \")\"", "\t\treturn \"\"")],
     "매매 표시 삭제 → 리포트 표시 · 골든 시험"),
    ("Q02", "report.go", [("why += \" · \" + reportFillNoDisc", "why += \"\"")],
     "갈린 지점 표시 삭제 → 리포트 표시 시험"),
    ("Q03", "report.go", [("\tr.formatErrorLine(line)\n", "")],
     "형식 오류 줄 삭제 → 머리말 · 골든 시험"),
    ("Q04", "report.go", [("\t\t\tif f.Status == Form4StatusUnavailable {\n\t\t\t\tunavailable++", "\t\t\tif false {\n\t\t\t\tunavailable++")],
     "Form 4 확인 불가 세지 않음 → Form 4 줄 시험"),
]


def fresh():
    shutil.rmtree(MUT, ignore_errors=True)
    shutil.copytree(PKG, MUT)


def apply(m):
    mid, f, pairs, _ = m
    p = os.path.join(MUT, f)
    src = open(p, encoding="utf-8").read()
    for old, new in pairs:
        n = src.count(old)
        if n != 1:
            sys.exit(f"harness error: {mid} matches {n} places in {f}: {old!r}")
        src = src.replace(old, new, 1)
    open(p, "w", encoding="utf-8").write(src)


def run():
    r = subprocess.run(["rtk", "proxy", "go", "test", "-count=1", "-v", "."], cwd=MUT,
                       capture_output=True, text=True, timeout=900)
    out = r.stdout + r.stderr
    if "[build failed]" in out or "[setup failed]" in out:
        return "BUILD-FAIL", [l for l in out.splitlines() if l.startswith("./")][:5]
    fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
    panic = re.findall(r"^panic: .*", out, re.M)
    if r.returncode == 0:
        return "SURVIVED", []
    return "CAUGHT", fails + (["PANIC " + panic[0]] if panic else [])


def main():
    only = set(sys.argv[2:])
    # 남은 사본이 있으면 멈춤 — 모듈 안의 변이 package 가 go test ./... · vet · 색인에 섞임.
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith(STALE_PREFIX)]
    if stale:
        sys.exit(f"stale mutation copies under tools/: {stale} — remove them first")
    try:
        run_all(only)
    finally:
        shutil.rmtree(MUT, ignore_errors=True)


def run_all(only):
    # 변이 쌍이 원본에 정확히 한 번씩 맞는지 먼저 전부 확인(긴 실행 도중 멈추지 않게).
    for m in M:
        src = open(os.path.join(PKG, m[1]), encoding="utf-8").read()
        for old, _ in m[2]:
            if src.count(old) != 1:
                sys.exit(f"harness error: {m[0]} matches {src.count(old)} places in {m[1]}: {old!r}")
    fresh()
    v, d = run()
    print(f"CONTROL (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("control not GREEN — stop")
    tally = {}
    for m in M:
        if only and m[0] not in only:
            continue
        fresh()
        apply(m)
        v, d = run()
        tally[v] = tally.get(v, 0) + 1
        print(f"{m[0]} {v} | {m[3]} | {m[1]} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())))


main()
