#!/usr/bin/env python3
# a233 W2a 자기 변이 하네스 — 패키지를 사본(tools/a233-w2a-mut-<pid>/)에 떠서 변이 하나씩 넣고 스위트 전체를 돌림.
# 무변이 대조군이 GREEN 이 아니면 멈춤(사본이 깨지면 모든 변이가 CAUGHT 로 찍힘).
# 빌드 실패는 CAUGHT 로 세지 않음. 각 변이는 정확히 한 곳에만 맞아야 함(아니면 하네스 오류로 멈춤).
# 실행: python3 -I <this> <저장소 루트>   (저장소 루트는 인자로 받음 — 절대경로를 박지 않음)
import os, re, shutil, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
MUT = os.path.join(ROOT, "tools", f"a233-w2a-mut-{os.getpid()}")

# (id, 파일, 옛 문자열, 새 문자열, 잡아야 하는 시험 · 설명)
M = [
    ("M01", "disclosure_cache.go",
     "if !ok || name == base && e.NoData || name == dayName && !d.daily && !e.NoData {",
     "if true || !ok || name == base && e.NoData || name == dayName && !d.daily && !e.NoData {", "캐시 적중을 버림 → 적중 호출 0 시험"),
    ("M02", "disclosure_cache.go",
     "if d.daily || noData {\n\t\tname = dayName",
     "if d.daily {\n\t\tname = dayName", "013 을 고정 이름에 씀 → 013 은 날짜 이름 시험"),
    ("M03", "disclosure_cache.go",
     "if !ok || name == base && e.NoData ||",
     "if !ok ||", "고정 이름의 013 을 적중으로 받음 → 013 날짜 이름 시험"),
    ("M03b", "disclosure_cache.go",
     " || name == dayName && !d.daily && !e.NoData {",
     " {", "날마다 받지 않는 문서의 날짜 이름 본문을 적중으로 받음 → 해시 불일치 시험의 날짜 이름 경우"),
    ("M04", "disclosure_cache.go",
     "if hex.EncodeToString(sum[:]) != e.SHA256 {\n\t\treturn discCacheEntry{}, false",
     "if false && hex.EncodeToString(sum[:]) != e.SHA256 {\n\t\treturn discCacheEntry{}, false", "해시 불일치를 적중으로 받음 → 해시 불일치 재조회 시험"),
    ("M05", "disclosure_cache.go",
     "os.Remove(filepath.Join(s.dir, ent.Name()))", "_ = filepath.Join(s.dir, ent.Name())", "다른 날짜 파일을 안 지움 → 날짜 이름 시험"),
    ("M06", "disclosure_cache.go",
     "if bytes.Contains(e.Body, []byte(v)) {", "if false && bytes.Contains(e.Body, []byte(v)) {", "비밀 든 본문을 씀 → 비밀 없음 시험"),
    ("M07", "disclosure_cache.go",
     "case discReasonSchema, discReasonUnmeasured, discReasonTooLarge, discReasonCoverage:\n\t\treturn false",
     "case discReasonSchema, discReasonUnmeasured, discReasonTooLarge, discReasonCoverage:\n\t\treturn true",
     "결정적 → 일시 → 결정 · 일시 시험"),
    ("M08", "disclosure_cache.go",
     "return latched || code < 400 || code >= 500", "return latched || code < 400 || code >= 400", "4xx 결정적을 일시로 → 분할 시험"),
    ("M09", "disclosure_cache.go",
     "return de.Detail != dartStatusNoData", "return false", "013 밖 status 를 결정적으로 → 분할 시험"),
    ("M10", "disclosure_cache.go",
     "case err == nil:\n\tcase errors.As(err, &de) && de.Reason == discReasonDartStatus && de.Detail == dartStatusNoData:",
     "case err == nil:\n\tcase errors.As(err, &de) && (de.Reason == discReasonDartStatus && de.Detail == dartStatusNoData || de.Reason == discReasonCallCap):\n\t\tif de.Reason == discReasonCallCap {\n\t\t\ts.tap.body = []byte(\"{}\")\n\t\t}",
     "상한 도달을 013 처럼 캐시 → 상한 비캐시 시험"),
    ("M11", "assemble_lanea.go",
     "if discTransient(err) {\n\t\treturn \"\", false", "if false {\n\t\treturn \"\", false",
     "조립기가 일시 실패를 결측으로 굳힘 → 결정 · 일시 · 재개 시험"),
    ("M12", "assemble_lanea.go",
     "if why := laneACheck(c, CandidateA{Symbol: sym}, &CandidateSignal{}); why != \"input_missing\" {",
     "if why := laneACheck(c, CandidateA{Symbol: sym}, &CandidateSignal{}); why != \"input_missing\" && why != \"near_resistance\" {",
     "선판정이 한 가격 사유를 통과시킴 → 동치 시험"),
    ("M13", "assemble_lanea.go",
     "if laneAPriceScreen(c, cand.Symbol) == \"\" {", "if laneAPriceScreen(c, cand.Symbol) != \"daily_missing\" {",
     "가격 탈락 후보에 공시 호출 → 선판정 호출 0 시험"),
    ("M14", "assemble_lanea.go",
     "r.Report.FilingID[:8] <= strings.ReplaceAll(day, \"-\", \"\")",
     "r.Report.FilingID[:8] < strings.ReplaceAll(day, \"-\", \"\")", "as-of 당일 제외 → 경계 시험"),
    ("M15", "assemble_lanea.go",
     "\tin.Sources = append(in.Sources, ds.take()...)\n", "", "공시 출처 기록 누락 → 출처 시험"),
    ("M16", "supply_official.go",
     "in.Sources = slices.Concat(s.shared, s.rec.take(), in.Sources)",
     "in.Sources = slices.Concat(s.shared, s.rec.take())", "조립기 출처를 덮어씀 → Sources 결합 시험"),
    ("M17", "assemble_lanea.go",
     "dpsYear := p.latestY - 1", "dpsYear := p.latestY", "배당 연도 규칙 → KR 조립 시험"),
    ("M18", "assemble_lanea.go",
     "if why != \"\" {\n\t\t\t\t// 더 최근 보고서가 해석 불가면",
     "if false {\n\t\t\t\t// 더 최근 보고서가 해석 불가면", "해석 불가 최신을 건너뛰고 옛 보고서 채택 → 결정적 시험"),
    # 조정자 지시 변이 2 종
    ("M19", "lanea.go", "MOVE_PRICE_BACK", "", "가격 검사를 공시 검사 뒤로 되돌림 → 조건 ① 시험"),
    ("M20", "lanea.go",
     "if cand.Sector == nil || cand.MarketCap == nil {\n\t\treturn \"input_missing\"",
     "if cand.Sector == nil || cand.MarketCap == nil {\n\t\treturn \"input_invalid\"",
     "공시 결측을 다른 사유로 → 조건 ② 시험"),
    ("M21", "lanea.go",
     "\tfor _, it := range items {\n\t\tif it == nil || *it < 0 || *it > 2 {\n\t\t\treturn \"input_missing\"\n\t\t}\n\t}\n",
     "\t_ = items\n", "항목 결측 검사 삭제 → 조건 ② 시험(nil 역참조로 죽을 수 있음)"),
    # 리뷰 수리(2026-12-07)로 생긴 가드
    ("M22", "supply_official.go",
     "if s.a.AuthStopped() || s.a.Transient() != \"\" {\n\t\treturn nil\n\t}\n\treturn s.disc.Assemble",
     "if false {\n\t\treturn nil\n\t}\n\treturn s.disc.Assemble", "공식 API 실패 뒤에도 공시 호출 → 공식 실패 시 공시 0 시험"),
    ("M23", "disclosure_cache.go", "os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK", "os.O_RDONLY|syscall.O_NONBLOCK",
     "캐시 심링크를 따라감 → 특수 파일 시험(symlink)"),
    ("M24", "disclosure_cache.go", "os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK", "os.O_RDONLY|syscall.O_NOFOLLOW",
     "FIFO 열기에서 멎음 → 특수 파일 시험(fifo)"),
    ("M25", "disclosure_cache.go", "if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {",
     "if fi, err := f.Stat(); err != nil || fi == nil {", "연 핸들의 일반 파일 검사 삭제 → 특수 파일 시험"),
    ("M26", "disclosure_cache.go", "raw, err := io.ReadAll(io.LimitReader(f, discCacheMaxFile+1))",
     "raw, err := io.ReadAll(f)", "읽기 상한 삭제 → 상한 초과 시험(메모리만 다를 수 있음)"),
    ("M27", "disclosure_cache.go", "if ok && ok2 && officialValidDate(day) && ent.Name() != e.Name+\".json\" {",
     "if ok && ok2 && day != \"\" && ent.Name() != e.Name+\".json\" {", "지울 이름의 날짜 꼴 검사 삭제 → 정리 시험"),
    ("M28", "disclosure_cache.go", "PRUNE_BACK_TO_GLOB", "", "정리를 Glob 으로 되돌림 → 경로 속 [ ] 시험"),
    ("M29", "assemble_lanea.go", "case len(d.DPS.FilingID) < 8 || d.DPS.FilingID[:8] > strings.ReplaceAll(day, \"-\", \"\"):",
     "case len(d.DPS.FilingID) < 8:", "배당 접수일 > 단계 날짜 검사 삭제 → KR 결측 사유 시험"),
    ("M30", "assemble_lanea.go", "r.Missing = append(r.Missing, \"sector_invalid\")", "r.Missing = append(r.Missing, \"sector_absent\")",
     "업종 모양 밖을 빈 값으로 → KR 결측 사유 시험"),
    ("M31", "assemble_lanea.go",
     "\t\tw, ok := discMissReason(discDocSubmissions, err)\n\t\tif !ok {\n\t\t\treturn rec, err\n\t\t}",
     "\t\tw, _ := discMissReason(discDocSubmissions, err)", "US submissions 일시 실패를 결측으로 굳힘 → US 결정 · 일시 시험"),
    ("M32", "assemble_lanea.go",
     "\t\tw, ok := discMissReason(discDocCompanyFacts, err)\n\t\tif !ok {\n\t\t\treturn rec, err\n\t\t}",
     "\t\tw, _ := discMissReason(discDocCompanyFacts, err)", "US companyfacts 일시 실패를 결측으로 굳힘 → US 결정 · 일시 시험"),
    ("M33", "run_cmd.go", "m == MarketKR && discMax > dartDailyLimit", "discMax > dartDailyLimit",
     "일일 상한을 US 에도 적용 → US 상한 대조 행"),
]

PRICE_BLOCK_START = "\ts, why := c.seriesAt(cand.Symbol)\n"
DISC_BLOCK = ("\titems := []*int{cand.Item2, cand.Item3, cand.Item4, cand.Item6}\n"
              "\tfor _, it := range items {\n\t\tif it == nil || *it < 0 || *it > 2 {\n\t\t\treturn \"input_missing\"\n\t\t}\n\t}\n"
              "\tif cand.Sector == nil || cand.MarketCap == nil {\n\t\treturn \"input_missing\"\n\t}\n")


def fresh():
    shutil.rmtree(MUT, ignore_errors=True)
    shutil.copytree(PKG, MUT)


def apply(m):
    mid, f, old, new, _ = m
    p = os.path.join(MUT, f)
    src = open(p, encoding="utf-8").read()
    if old == "PRUNE_BACK_TO_GLOB":
        # 리뷰 수리 전 꼴: 캐시 경로를 패턴에 그대로 넣은 Glob
        a = src.index("\t// 목록은 디렉터리를 직접 읽어")
        b = src.index("\treturn nil\n}", a)
        src = src[:a] + ('\told, err := filepath.Glob(filepath.Join(s.dir, base+"_d*.json"))\n\tif err != nil {\n\t\treturn err\n\t}\n'
                         '\tfor _, p := range old {\n\t\tif p != s.path(e.Name) {\n\t\t\tos.Remove(p)\n\t\t}\n\t}\n') + src[b:]
    elif old == "MOVE_PRICE_BACK":
        # 옛 순서 복원: 공시 입력 검사(항목 · 업종 · 시총 nil)를 seriesAt 앞으로 옮김
        assert src.count(DISC_BLOCK) == 1 and src.count(PRICE_BLOCK_START) == 1, mid
        src = src.replace(DISC_BLOCK, "", 1).replace(PRICE_BLOCK_START, DISC_BLOCK + PRICE_BLOCK_START, 1)
    else:
        n = src.count(old)
        if n != 1:
            sys.exit(f"harness error: {mid} matches {n} places in {f}")
        src = src.replace(old, new, 1)
    open(p, "w", encoding="utf-8").write(src)


def run():
    r = subprocess.run(["rtk", "proxy", "go", "test", "-count=1", "-v", "."], cwd=MUT,
                       capture_output=True, text=True, timeout=900)
    out = r.stdout + r.stderr
    if "[build failed]" in out or "[setup failed]" in out:
        return "BUILD-FAIL", [l for l in out.splitlines() if l.startswith("./")][:5]
    fails = sorted(set(re.findall(r"^--- FAIL: (\S+)", out, re.M)))
    panic = re.findall(r"^panic: .*", out, re.M)
    if r.returncode == 0:
        return "SURVIVED", []
    return "CAUGHT", fails + (["PANIC " + panic[0]] if panic else [])


def main():
    only = set(sys.argv[2:])
    # 남은 사본이 있으면 멈춤 — 모듈 안의 변이 package 가 go test ./... · vet · 색인에 섞임(리뷰 지적).
    stale = [d for d in os.listdir(os.path.join(ROOT, "tools")) if d.startswith("a233-w2a-mut-")]
    if stale:
        sys.exit(f"stale mutation copies under tools/: {stale} — remove them first")
    try:
        run_all(only)
    finally:
        shutil.rmtree(MUT, ignore_errors=True)


def run_all(only):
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
        print(f"{m[0]} {v} | {m[4]} | {m[1]} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())))


main()
