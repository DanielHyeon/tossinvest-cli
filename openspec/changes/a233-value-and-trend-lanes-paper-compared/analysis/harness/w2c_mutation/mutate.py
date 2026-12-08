#!/usr/bin/env python3
# a233 W2c 자기 변이 하네스 — 패키지를 사본(tools/a233-w2c-mut-<pid>/)에 떠서 변이 하나씩 넣고 스위트 전체를 돌림(W2b 하네스와 같은 틀).
# 무변이 대조군을 처음과 끝에 돌려 둘 다 GREEN 이 아니면 실패(사본이 깨지면 모든 변이가 CAUGHT 로 찍힘 · 끝 대조군은 사본 오염을 잡음).
# 빌드 실패는 CAUGHT 로 세지 않음. 각 변이의 (옛, 새) 쌍은 정확히 한 곳에만 맞아야 함(아니면 하네스 오류로 멈춤).
# 실행: python3 -I <this> <저장소 루트> [변이 id ...]   (저장소 루트는 인자로 받음 — 절대경로를 박지 않음)
# 실호출 0: 시험은 가짜 전송 · 가짜 시계만 씀. 「캐시 전용 세션이 키를 읽음」 변이(K01)는 생산 열기(runDeps.discOpen — 시험에서는 가짜)로 바꿔서 냄 —
# 실제 키 파일 경로를 읽는 변이는 넣지 않음(~/.config/tossos-a233 를 읽지 않음).
import hashlib, os, re, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-w2c-mut-{os.getpid()}")
STALE_PREFIX = "a233-w2c-mut-"

# (id, 파일, [(옛, 새), ...], 설명 — 잡아야 하는 시험)
M = [
    # --- 1. 메우기: 공시 실호출 0 · 그날 원문만 ---
    ("B01", "disclosure_cache.go", [("\tif s.backfill {\n\t\t// 메우기는 받지 않음", "\tif false && s.backfill {\n\t\t// 메우기는 받지 않음")],
     "메우기에서 캐시 없으면 받음 → 메우기 HTTP 0 시험"),
    ("B02", "disclosure_cache.go", [("\tnames := []string{dayName}\n",
                                     "\tnames := []string{dayName}\n\tif s.backfill && s.dir != \"\" {\n\t\tents, _ := os.ReadDir(s.dir)\n\t\tfor _, ent := range ents {\n"
                                     "\t\t\tif n, ok := strings.CutSuffix(ent.Name(), \".json\"); ok && strings.HasPrefix(n, base+\"_d\") {\n\t\t\t\tnames = append(names, n)\n\t\t\t}\n\t\t}\n\t}\n")],
     "메우기가 다른 날짜 이름 원문도 읽음 → 그날 원문만 시험"),
    ("B03", "disclosure_cache.go", [("\treturn got <= day && got >= ", "\treturn got >= ")],
     "단계 날짜 뒤에 수집한 기업개황을 메우기가 읽음 → as-of 시험"),
    ("B04", "disclosure_cache.go", [("\treturn got <= day && got >= d.AddDate(0, 0, -int(discCompanyTTL/(24*time.Hour))).Format(time.DateOnly)", "\t_ = d\n\treturn got <= day")],
     "메우기 기업개황 30일 하한 삭제 → 31일 시험"),  # pass1 은 d 미사용으로 BUILD-FAIL — `_ = d` 를 더함
    ("B05", "disclosure_cache.go", [("got := at.In(markets[s.market].loc).Format(time.DateOnly)", "got := at.UTC().Format(time.DateOnly)")],
     "기업개황 수집일을 UTC 날짜로 → KST 아침 수집 시험"),
    ("B06", "supply_official.go", [("s.ds.backfill = day != s.rec.now()", "s.ds.backfill = s.day != s.rec.now()")],
     "메우기를 실행 단위로 판정 → 건너뛴 날 단계 시험"),
    ("B07", "supply_official.go", [("s.ds.backfill = day != s.rec.now().In(markets[s.m].loc).Format(time.DateOnly)", "s.ds.backfill = day != s.rec.now().UTC().Format(time.DateOnly)")],
     "메우기 판정을 UTC 날짜로 → KR 아침 · US 저녁 시험"),
    ("B08", "assemble_lanea.go", [("} else if w, ok := discMissReason(table, err); ok && discBackfillMiss(w) {", "} else if w, ok := discMissReason(table, err); false && ok && discBackfillMiss(w) {")],  # pass1 은 w 미정의로 BUILD-FAIL
     "시장 전체 표 메우기 원문 없음 → 단계 버림 → 전원 결측 시험"),
    ("B09", "disclosure_cache.go", [("discReasonCoverage, discReasonNotJSON, discReasonBackfill:", "discReasonCoverage, discReasonNotJSON:")],
     "메우기 원문 없음을 일시로 → 결정적 결측 시험"),
    ("B10", "disclosure_cache.go", [("\tif s.dir == \"\" {\n\t\treturn discCacheEntry{}, false", "\tif false && s.dir == \"\" {\n\t\treturn discCacheEntry{}, false")],
     "캐시 디렉터리 없는 세션이 현재 디렉터리를 읽음 → 디렉터리 없음 시험"),
    ("B11", "disclosure_cache.go", [("\tif at.After(s.now()) {\n\t\treturn false", "\tif false && at.After(s.now()) {\n\t\treturn false")],
     "미래 fetched_at 을 유효로 → 미래 수집 시각 시험"),
    # --- 2. KR 체결 회차의 캐시 전용 세션 ---
    ("K01", "run_cmd.go", [("ds, err = openCacheOnlySession(m, cacheDir, runDeps.now)", "ds, err = runDeps.discOpen(m, cacheDir, 1, runDeps.now)")],
     "캐시 전용 세션 대신 생산 열기(키 읽음) → 세션 열기 0 · 키 0 시험"),
    ("K02", "run_cmd.go", [("if krFills && vals[discCapArg[MarketKR]] != \"\" {", "if false && krFills && vals[discCapArg[MarketKR]] != \"\" {")],
     "KR 체결 회차가 --max-dart-calls 를 받음 → 사용법 오류 시험"),
    # --- 3. 한도 ---
    ("L01", "disclosure_http.go", [("\t\tg.stopped = fmt.Sprintf(\"http_%d\", code)\n", "\t\tif code != http.StatusTooManyRequests {\n\t\t\tg.stopped = fmt.Sprintf(\"http_%d\", code)\n\t\t}\n")],
     "429 뒤에도 호출 계속 → 429 뒤 HTTP 0 시험"),
    ("L02", "assemble_lanea.go", [("\t\t\tif !discLimit(err) {\n\t\t\t\treturn fmt.Errorf(\"a233: lane A %s %s %s: %w\", m, day, cand.Symbol, err)",
                                   "\t\t\tif true {\n\t\t\t\treturn fmt.Errorf(\"a233: lane A %s %s %s: %w\", m, day, cand.Symbol, err)")],
     "종목 한도 → 단계 미기록(옛 동작) → 한도 단계 씀 시험"),
    ("L03", "assemble_lanea.go", [("\t\tif discLimit(err) {\n\t\t\twhy = disclosureGapDeferred", "\t\tif false {\n\t\t\twhy = disclosureGapDeferred")],
     "시장 전체 표 한도 → 단계 미기록(옛 동작) → 표 429 시험"),
    ("L04", "assemble_lanea.go", [("sl.rec, sl.subWhy, sl.src = laneAWhole(cand.Symbol, disclosureGapDeferred, m), disclosureGapDeferred, nil", "sl.rec = sl.rec.done()")],
     "일부만 받은 종목을 채점(부분 결과) → 부분 문서 시험"),
    ("L05", "assemble_lanea.go", [("\tfor _, first := range []bool{true, false} {", "\tfor _, first := range []bool{false, true} {")],
     "보유 종목 먼저를 뒤집음 → 보유 먼저 시험"),
    ("L06", "assemble_lanea.go", [("\tfor k, i := range pass {\n\t\tsl := &slots[k]\n\t\tsl.rec.apply(", "\tfor _, k := range order {\n\t\ti := pass[k]\n\t\tsl := &slots[k]\n\t\tsl.rec.apply(")],
     "기록 순서가 받는 순서를 따라감 → 바이트 불변 · 기록 순서 시험"),
    ("L07", "assemble_lanea.go", [("\t\t} else if m == MarketUS {\n\t\t\tsl.rec.USEarnings = sl.subWhy\n\t\t}\n",
                                   "\t\t} else if m == MarketUS {\n\t\t\tsl.rec.USEarnings = sl.subWhy\n\t\t}\n"
                                   "\t\tif m == MarketUS && sl.subWhy == \"\" {\n\t\t\tif sl.f4, err = ds.edgarForm4(ctx, cand.Symbol, ciks[cand.Symbol], sl.sub, day); err != nil {\n"
                                   "\t\t\t\treturn err\n\t\t\t}\n\t\t\tsl.f4src = ds.take()\n\t\t}\n"),
                                  ("\tif m == MarketUS {\n\t\tfor _, k := range order {", "\tif false && m == MarketUS {\n\t\tfor _, k := range order {")],
     "Form 4 를 종목마다 판정 문서 바로 뒤에(판정 문서보다 먼저) → 판정 문서 먼저 시험"),
    ("L08", "assemble_lanea.go", [("\t\t\tsl.f4src = ds.take()\n", "\t\t\tsl.f4src = ds.take()\n\t\t\tif strings.HasSuffix(sl.f4.Reason, disclosureGapDeferred) {\n\t\t\t\tsl.rec.Missing = append(sl.rec.Missing, disclosureGapDeferred)\n\t\t\t}\n")],
     "Form 4 한도가 후보 표지를 바꿈 → Form 4 는 기록만 시험"),
    ("L09", "disclosure_cache.go", [("\t\tcase errors.As(err, &de) && !discAuth(de):", "\t\tcase false:")],
     "Form 4 5xx 가 단계를 버림 → Form 4 실패 단계 씀 시험"),
    ("L10", "disclosure_cache.go", [("\t\tcase discLimit(err):\n\t\t\twhy = discDocForm4 + \"_\" + disclosureGapDeferred\n", "")],
     "Form 4 한도를 form4_<사유> 로 → form4_refresh_deferred 시험"),
    ("L11", "disclosure_cache.go", [("\t\treturn de.Detail == strconv.Itoa(http.StatusUnauthorized) || de.Detail == strconv.Itoa(http.StatusForbidden)", "\t\treturn false")],
     "Form 4 401 도 기록만으로 → 인증 실패 단계 미기록 시험"),
    ("L12", "disclosure_cache.go", [("\t\treturn de.Detail == dartStatusLimit\n", "\t\treturn false\n")],
     "OpenDART 020 을 한도로 안 봄 → dart 020 시험"),
    ("L13", "assemble_lanea.go", [("sl.rec, sl.subWhy, sl.src = laneAWhole(cand.Symbol, disclosureGapDeferred, m), disclosureGapDeferred, nil", "sl.rec, sl.src = laneAWhole(cand.Symbol, disclosureGapDeferred, m), nil")],
     "갱신 못 한 US 종목도 Form 4 를 받음 → 상한 Form 4 기록 시험"),
    ("L14", "assemble_lanea.go", [("sl.rec, sl.subWhy, sl.src = laneAWhole(cand.Symbol, disclosureGapDeferred, m), disclosureGapDeferred, nil", "sl.rec, sl.subWhy = laneAWhole(cand.Symbol, disclosureGapDeferred, m), disclosureGapDeferred")],
     "갱신 못 한 종목의 부분 문서를 출처에 실음 → 출처 시험"),
    ("L15", "assemble_lanea.go", [("\tif m == MarketUS {\n\t\tif _, err := fut.get(); err != nil {", "\tif false {\n\t\tif _, err := fut.get(); err != nil {")],
     "미래 거래일을 EDGAR 앞에서 받지 않음 → 미래 거래일 먼저 시험"),
    ("L16", "supply_official.go", [("\t\tif s.a.AuthStopped() || s.a.Transient() != \"\" {\n\t\t\treturn nil, fmt.Errorf(\"a233: %s %s future trading days",
                                    "\t\tif false {\n\t\t\treturn nil, fmt.Errorf(\"a233: %s %s future trading days")],
     "미래 거래일 달력 일시 실패를 오류로 안 냄 → EDGAR 0 시험"),
    # --- 4. 표지 · 허용 목록 ---
    ("G01", "assemble_lanea.go", [("\tcase slices.Contains(missing, disclosureGapDeferred):\n\t\treturn disclosureGapDeferred\n\tcase slices.ContainsFunc(missing, discFormatMiss):\n\t\treturn disclosureGapResponseFormat\n",
                                   "\tcase slices.ContainsFunc(missing, discFormatMiss):\n\t\treturn disclosureGapResponseFormat\n\tcase slices.Contains(missing, disclosureGapDeferred):\n\t\treturn disclosureGapDeferred\n")],
     "표지 우선순위 뒤집기(형식 > 갱신 못 함) → 우선순위 시험"),
    ("G02", "assemble_lanea.go", [("\tcase slices.ContainsFunc(missing, discFormatMiss):\n\t\treturn disclosureGapResponseFormat\n\tcase slices.ContainsFunc(missing, discBackfillMiss):\n\t\treturn disclosureGapBackfill\n",
                                   "\tcase slices.ContainsFunc(missing, discBackfillMiss):\n\t\treturn disclosureGapBackfill\n\tcase slices.ContainsFunc(missing, discFormatMiss):\n\t\treturn disclosureGapResponseFormat\n")],
     "표지 우선순위 뒤집기(메우기 > 형식) → 우선순위 시험"),
    ("G03", "assemble_lanea.go", [("var disclosureGapReasons = []string{disclosureGapResponseFormat, disclosureGapBackfill, disclosureGapDeferred}", "var disclosureGapReasons = []string{disclosureGapResponseFormat, disclosureGapDeferred}")],
     "허용 목록에서 backfill_no_original 뺌 → 허용 목록 · run 시험"),
    ("G04", "assemble_lanea.go", [("var disclosureGapReasons = []string{disclosureGapResponseFormat, disclosureGapBackfill, disclosureGapDeferred}", "var disclosureGapReasons = []string{disclosureGapResponseFormat, disclosureGapBackfill}")],
     "허용 목록에서 refresh_deferred 뺌 → 허용 목록 · run 시험"),
    # --- 5. stdout · 리포트 ---
    ("R01", "report.go", [("\tr.disclosureGapLines(line)\n", "")],
     "리포트 두 줄 삭제 → 골든 · run 리포트 시험"),
    ("R02", "report.go", [("\t\t\td += \"(\" + strings.Join(days, \"; \") + \")\"", "\t\t\t_ = days")],
     "갱신 못 함 줄에 건수만(종목 목록 삭제) → 리포트 줄 시험"),
    ("R03", "run_cmd.go", [("\t\tfmt.Fprintln(stdout, line)", "\t\t_ = line")],
     "stdout 갱신 못 함 줄 삭제 → run stdout 시험"),
    # --- 6. W2b 생존 변이 다시(n8 · t2 · s2 · s3 · p8 — W2b 하네스와 같은 손짓) ---
    ("n8", "disclosure_cache.go", [("return s.tap.body != nil && !json.Valid(s.tap.body)", "return !json.Valid(s.tap.body)")],
     "본문이 nil 인 schema 오류도 재시도 → 본문 없는 schema 시험"),
    ("t2", "disclosure_cache.go", [("\t\tif name == base && d.kind == discDocCompany {", "\t\tif name == base {")],
     "30일 만료가 고정 이름 문서 전부(Form 4 원문 포함)에 걸림 → Form 4 만료 없음 시험"),
    ("s2", "supply_official.go", [("|| sd.NextBusinessDay <= cur {", "|| sd.NextBusinessDay < cur {")],
     "다음 영업일이 같은 날이어도 받음 → 같은 날 멈춤 시험"),
    ("s3", "supply_official.go", [("if !ok || !officialValidDate(sd.NextBusinessDay) || sd.NextBusinessDay <= cur {", "if !ok || sd.NextBusinessDay <= cur {")],
     "다음 영업일 날짜 모양 검사 삭제 → 깨진 날짜 멈춤 시험"),
    ("p8", "report.go", [("\tr.usEarningsReasonLine(line)\n", "")],
     "US 실적 까닭 줄 호출 삭제 → 리포트 머리 시험"),
    # --- 7. 이어받은 구현자(2026-12-08)가 더한 것 — 배관 · 걸쇠 뒤 요청 · 리포트 건수 ---
    ("L17", "disclosure_cache.go", [("\t\treturn de.Detail == fmt.Sprintf(\"http_%d\", http.StatusTooManyRequests) || de.Detail == \"dart_\"+dartStatusLimit", "\t\treturn false")],
     "429 · 020 걸쇠 뒤 요청(group_stopped)을 한도로 안 봄 → 429 뒤 남은 종목 시험"),
    ("L18", "disclosure_cache.go", [("\t\treturn de.Detail == fmt.Sprintf(\"http_%d\", http.StatusUnauthorized) || de.Detail == fmt.Sprintf(\"http_%d\", http.StatusForbidden)", "\t\treturn false")],
     "401 · 403 걸쇠 뒤 Form 4 요청을 기록만으로 → 인증 걸쇠 단계 미기록 시험"),
    ("L19", "supply_official.go", [("\t\ts.ds.held = held\n", "")],
     "공급자가 보유 종목을 세션에 안 넘김 → run 수준 보유 먼저 시험"),
    ("C01", "disclosure_cache.go", [("\tc.dart.stopped, c.edgar.stopped = \"cache_only\", \"cache_only\"\n", "")],
     "캐시 전용 세션 걸쇠 삭제 → 캐시 전용 세션 요청 0 시험"),
    ("R04", "report.go", [("\t\t\t\t\tnb++\n", "")],
     "메우기 건수를 안 셈 → 리포트 원문 없음 줄 시험"),
    ("L20", "supply_official.go", [("\t\tif s.a.AuthStopped() || s.a.Transient() != \"\" {\n\t\t\treturn nil, fmt.Errorf(\"a233: %s %s future trading days",
                                    "\t\tif s.a.Transient() != \"\" {\n\t\t\treturn nil, fmt.Errorf(\"a233: %s %s future trading days")],
     "미래 거래일 달력 인증 걸쇠 갈래 삭제 → 달력 401 EDGAR 0 시험(gstack 리뷰 testing)"),
    ("L21", "disclosure_cache.go", [("\t\treturn de.Detail == strconv.Itoa(http.StatusUnauthorized) || de.Detail == strconv.Itoa(http.StatusForbidden)\n",
                                     "\t\treturn de.Detail == strconv.Itoa(http.StatusUnauthorized)\n")],
     "Form 4 403 을 인증 걸쇠로 안 봄 → Form 4 403 단계 미기록 시험(gstack 리뷰 testing)"),
    ("C02", "disclosure_cache.go", [("\tif cacheDir != \"\" {\n\t\tif fi, err := os.Lstat(cacheDir); err != nil || !fi.IsDir() {",
                                     "\tif false && cacheDir != \"\" {\n\t\tif fi, err := os.Lstat(cacheDir); err != nil || !fi.IsDir() {")],
     "캐시 전용 세션의 캐시 경로 검사 삭제 → 없는 경로 · 파일 거절 시험(gstack 리뷰 testing)"),
]


def fresh():
    shutil.rmtree(MUT, ignore_errors=True)
    shutil.copytree(PKG, MUT)


def apply(m):
    # 앵커가 정확히 한 번 맞지 않으면 None(NOT_APPLIED) — 변이를 넣지 않은 실행을 CAUGHT/SURVIVED 로 세지 않음.
    mid, f, pairs, _ = m
    p = os.path.join(MUT, f)
    src = open(p, encoding="utf-8").read()
    for old, new in pairs:
        n = src.count(old)
        if n != 1:
            return f"{mid} matches {n} places in {f}: {old[:60]!r}"
        src = src.replace(old, new, 1)
    open(p, "w", encoding="utf-8").write(src)
    return None


def digest():
    # 원본 패키지 무변이 확인용 — 파일 이름 · 내용 전부의 sha256.
    h = hashlib.sha256()
    for n in sorted(os.listdir(PKG)):
        fp = os.path.join(PKG, n)
        if os.path.isfile(fp):
            h.update(n.encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


# 메모리 상한: 끝없이 할당하는 변이(2026-12-08 W3c-A X01 — 시험 바이너리 34 GB, 호스트 OOM 두 번)가 호스트를 못 먹게
# 시험을 자기 cgroup 에서 돌림. 상한을 넘으면 그 시험 바이너리만 죽고(「signal: killed」) 하네스는 남음(OOMPolicy=continue).
MEMCAP_MAX = "6G"
MEMCAP = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=" + MEMCAP_MAX,
          "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]


def run():
    # -trimpath 는 쓰지 않음 — 소스를 읽는 census 시험(runtime.Caller 경로)이 깨져 무변이 대조군이 RED 가 됨(2026-12-08 실측).
    r = subprocess.run(MEMCAP + ["rtk", "proxy", "go", "test", "-count=1", "-v", "."], cwd=MUT,
                       capture_output=True, text=True, timeout=900)
    out = r.stdout + r.stderr
    if "signal: killed" in out:
        return "KILLED", ["memory cap " + MEMCAP_MAX]  # 단언이 잡은 것이 아님 — CAUGHT 로 세지 않음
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
    start = digest()
    print(f"SOURCE sha256 {start}", flush=True)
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
        bad = apply(m)
        if bad:
            v, d = "NOT_APPLIED", [bad]
        else:
            v, d = run()
        tally[v] = tally.get(v, 0) + 1
        print(f"{m[0]} {v} | {m[3]} | {m[1]} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
    fresh()
    v, d = run()
    print(f"CONTROL-END (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("end control not GREEN — results invalid")
    end = digest()
    print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}", flush=True)
    if end != start:
        sys.exit("source package changed during the run")
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())))


main()
