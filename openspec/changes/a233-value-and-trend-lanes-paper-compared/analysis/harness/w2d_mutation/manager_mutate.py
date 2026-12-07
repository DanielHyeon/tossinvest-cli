#!/usr/bin/env python3
# a233 W2d Manager 독립 변이 — 구현자 W2c 하네스(mutate.py)의 틀(사본 · 무변이 대조군 전후 · 앵커 1곳 · 원본 sha)을 그대로 쓰고 변이 목록만 바꿈.
# 실행: python3 -I <this> <구현자 mutate.py> <저장소 루트> [--dry] [변이 id ...]
import os, sys

HARN, ROOT = sys.argv[1], os.path.abspath(sys.argv[2])
rest = sys.argv[3:]
DRY = "--dry" in rest
rest = [a for a in rest if a != "--dry"]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
src = src.rstrip()[: -len("main()")]
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "mgr"}
exec(compile(src, HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-mgr-mutw2d-{os.getpid()}")

LA, DC, RP, RC, SO, AU = "assemble_lanea.go", "disclosure_cache.go", "report.go", "run_cmd.go", "supply_official.go", "opendart_audit.go"

M = [
    ("m1", DC, [("\t\tif rerr != nil && s.backfill {", "\t\tif rerr != nil || false && s.backfill {")], "앞으로 도는 단계도 캐시 읽기 오류에서 멈춤(다시 받지 않음)"),
    ("m3", DC, [("Endpoint: name, Reason: discReasonCacheRead}", "Endpoint: name, Reason: discReasonBackfill}")], "못 읽은 원문을 「원문 없음」 사유로(옛 동작으로 굳음)"),
    ("m4", DC, [("Endpoint: name, Reason: discReasonCacheRead}", "Endpoint: s.path(name), Reason: discReasonCacheRead}")], "오류에 캐시 경로를 실음"),
    ("m5", DC, [("\tif errors.Is(err, fs.ErrNotExist) {", "\tif false && errors.Is(err, fs.ErrNotExist) {")], "파일 없음(ENOENT)도 읽기 오류로"),
    ("m6", DC, [("\tif !fi.Mode().IsRegular() {\n\t\treturn discCacheEntry{}, false, nil", "\tif !fi.Mode().IsRegular() {\n\t\treturn discCacheEntry{}, false, errors.New(\"x\")")], "일반 파일 아님(디렉터리)을 읽기 오류로"),
    ("m7", DC, [("\tif json.Unmarshal(raw, &e) != nil || e.Name != name {\n\t\treturn discCacheEntry{}, false, nil", "\tif json.Unmarshal(raw, &e) != nil || e.Name != name {\n\t\treturn discCacheEntry{}, false, errors.New(\"x\")")], "해석 불가 · 이름 불일치를 읽기 오류로"),
    ("m8", DC, [("discReasonNotJSON, discReasonBackfill:", "discReasonNotJSON, discReasonBackfill, discReasonCacheRead:")], "cache_unreadable 을 결정적으로(그 종목만 결측 · 단계 씀)"),
    ("m9", DC, [("\tswitch de.Reason {\n\tcase discReasonCallCap:\n\t\treturn true\n", "\tswitch de.Reason {\n\tcase discReasonCacheRead:\n\t\treturn true\n\tcase discReasonCallCap:\n\t\treturn true\n")], "cache_unreadable 을 한도로(refresh_deferred · 단계 씀)"),
    ("m17", DC, [("\t\tif rerr != nil && s.backfill {", "\t\tif rerr != nil && s.backfill && name == dayName {")], "고정 이름 문서의 읽기 오류는 「없음」 으로"),
    ("m10", SO, [("\t\tif slices.ContainsFunc(r.Missing, discBackfillMiss) {\n\t\t\tgone = append(gone, r.Symbol)", "\t\tif slices.Contains(r.Missing, disclosureGapDeferred) {\n\t\t\tgone = append(gone, r.Symbol)")], "메우기 줄 종목을 갱신 못 함 판정으로 고름"),
    ("m11", SO, [("len(gone), s.m, day, strings.Join(gone, \" \")))", "len(gone), s.m, day, strings.Join(gone[:1], \" \")))")], "메우기 줄에 첫 종목만"),
    ("m12", SO, [("\tif len(gone) > 0 {", "\tif len(gone) > 1 {")], "메우기 결측이 한 종목이면 줄 없음"),
    ("m13", SO, [("len(gone), s.m, day, strings.Join(gone, \" \")))", "len(gone), s.m, s.day, strings.Join(gone, \" \")))")], "메우기 줄의 날짜를 단계 날짜 대신 실행 날짜로"),
    ("m14", SO, [("len(late), s.m, day, strings.Join(late, \" \")))", "len(late), s.m, s.day, strings.Join(late, \" \")))")], "갱신 못 함 줄의 날짜를 단계 날짜 대신 실행 날짜로"),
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
