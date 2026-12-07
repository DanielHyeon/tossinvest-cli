#!/usr/bin/env python3
# a233 W2d 자기 변이 하네스 — W2c 구현자 하네스(../w2c_mutation/mutate.py)의 틀을 그대로 씀(Manager 하네스와 같은 방식):
# 사본 tools/a233-w2d-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제. 변이 목록과 사본 이름만 바꿈.
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]   (W2c 하네스는 이 파일 기준 상대 경로로 찾음 — 절대경로를 박지 않음)
# 실호출 0: 시험은 가짜 전송 · 가짜 시계만 씀.
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "w2d"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w2d-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w2d-mut-"

DC, SO = "disclosure_cache.go", "supply_official.go"

M = [
    # --- (a) 메우기의 캐시 읽기 실패: 「원문 없음」 과 「못 읽음」 을 가름 ---
    # pass1 은 io/fs 미사용으로 BUILD-FAIL — `_ = fs.ErrNotExist` 를 남김(pass2).
    ("D01", DC, [("\tif errors.Is(err, fs.ErrNotExist) {\n\t\treturn discCacheEntry{}, false, nil\n\t}\n", "\t_ = fs.ErrNotExist\n")],
     "ENOENT 도 못 읽음(일시)으로 → 메우기 원문 없음 시험"),
    ("D02", DC, [("\tif err != nil {\n\t\treturn discCacheEntry{}, false, err\n\t}\n\tdefer f.Close()", "\tif err != nil {\n\t\treturn discCacheEntry{}, false, nil\n\t}\n\tdefer f.Close()")],
     "열기 오류(EACCES · ELOOP)를 원문 없음으로(옛 동작) → mode 000 · symlink 시험"),
    ("D03", DC, [("\t\treturn discCacheEntry{}, false, err // 열린 핸들의 stat 실패", "\t\treturn discCacheEntry{}, false, nil // 열린 핸들의 stat 실패")],
     "stat 실패를 원문 없음으로(방어용 — 시험으로 만들 길 없음, 생존 예상)"),
    ("D04", DC, [("\tif !fi.Mode().IsRegular() {\n\t\treturn discCacheEntry{}, false, nil", "\tif !fi.Mode().IsRegular() {\n\t\treturn discCacheEntry{}, false, errors.New(\"x\")")],
     "일반 파일 아님을 못 읽음으로 → directory 시험"),
    ("D05", DC, [("\t\treturn discCacheEntry{}, false, err // 읽기 실패", "\t\treturn discCacheEntry{}, false, nil // 읽기 실패")],
     "읽기 실패(EIO)를 원문 없음으로(방어용 — 시험으로 만들 길 없음, 생존 예상)"),
    ("D06", DC, [("\tif int64(len(raw)) > discCacheMaxFile {\n\t\treturn discCacheEntry{}, false, nil", "\tif int64(len(raw)) > discCacheMaxFile {\n\t\treturn discCacheEntry{}, false, errors.New(\"x\")")],
     "읽기 상한 초과를 못 읽음으로 → over the read cap 시험"),
    ("D07", DC, [("\tif json.Unmarshal(raw, &e) != nil || e.Name != name {\n\t\treturn discCacheEntry{}, false, nil", "\tif json.Unmarshal(raw, &e) != nil || e.Name != name {\n\t\treturn discCacheEntry{}, false, errors.New(\"x\")")],
     "해석 불가 · 이름 불일치를 못 읽음으로 → not json · other name 시험"),
    ("D08", DC, [("\tif hex.EncodeToString(sum[:]) != e.SHA256 {\n\t\treturn discCacheEntry{}, false, nil", "\tif hex.EncodeToString(sum[:]) != e.SHA256 {\n\t\treturn discCacheEntry{}, false, errors.New(\"x\")")],
     "해시 불일치를 못 읽음으로 → hash mismatch 시험"),
    ("D09", DC, [("\tif _, err := time.Parse(time.RFC3339Nano, e.FetchedAt); err != nil {\n\t\treturn discCacheEntry{}, false, nil", "\tif _, err := time.Parse(time.RFC3339Nano, e.FetchedAt); err != nil {\n\t\treturn discCacheEntry{}, false, err")],
     "시각 모양 불일치를 못 읽음으로 → bad fetched_at 시험"),
    ("D10", DC, [("\t\treturn discCacheEntry{}, false, nil // 캐시 디렉터리 없는", "\t\treturn discCacheEntry{}, false, errors.New(\"x\") // 캐시 디렉터리 없는")],
     "캐시 디렉터리 없는 세션을 못 읽음으로 → 디렉터리 없음 시험(W2c)"),
    ("D11", DC, [("\t\tif rerr != nil && s.backfill {", "\t\tif rerr != nil {")],
     "앞으로 도는 단계도 못 읽음에서 멈춤 → forward re-read 시험"),
    ("D12", DC, [("\t\tif rerr != nil && s.backfill {", "\t\tif false && rerr != nil && s.backfill {")],
     "메우기도 못 읽음을 원문 없음으로(옛 동작) → 일시 실패 시험"),
    ("D13", DC, [("Endpoint: name, Reason: discReasonCacheRead}", "Endpoint: name, Reason: discReasonBackfill}")],
     "못 읽음 사유를 원문 없음으로(결정적 결측으로 둔갑) → 일시 실패 시험"),
    ("D14", DC, [("Endpoint: name, Reason: discReasonCacheRead}", "Endpoint: name, Reason: discReasonSchema}")],
     "못 읽음 사유를 schema 로(응답 형식 오류로 둔갑) → 일시 실패 시험"),
    ("D15", DC, [("Endpoint: name, Reason: discReasonCacheRead}", "Endpoint: s.path(name), Reason: discReasonCacheRead}")],
     "오류에 캐시 경로를 실음 → 경로 없음 단언"),
    ("D16", DC, [("\t\tcase discLimit(err):\n\t\t\twhy = discDocForm4 + \"_\" + disclosureGapDeferred\n",
                  "\t\tcase errors.As(err, &de) && de.Reason == discReasonCacheRead:\n\t\t\treturn Form4Result{}, err\n\t\tcase discLimit(err):\n\t\t\twhy = discDocForm4 + \"_\" + disclosureGapDeferred\n")],
     "Form 4 원문 못 읽음이 단계를 버림 → US Form 4 기록만 시험"),
    ("D17", "disclosure_http.go", [("discReasonCacheRead  = \"cache_unreadable\"", "discReasonCacheRead  = \"unmeasured_shape\"")],
     "못 읽음 사유 값을 결정적 사유 값과 같게 → 일시 실패 시험"),
    # --- (b) 메우기 결측 stdout 줄 ---
    ("E01", SO, [("\tif len(gone) > 0 {\n\t\ts.deferred = append(", "\tif false && len(gone) > 0 {\n\t\ts.deferred = append(")],
     "메우기 줄 삭제 → 늦은 신호 · KR 체결 메우기 · US 건너뛴 날 시험"),
    ("E02", SO, [("\tif len(gone) > 0 {\n\t\ts.deferred = append(", "\tif true {\n\t\ts.deferred = append(")],
     "결측 0 이어도 줄을 냄 → 줄 없음 단언(캐시 메우기 · 한도 · US 금요일)"),
    ("E03", SO, [("len(gone), s.m, day, strings.Join(gone, \" \")))", "len(gone), s.m, day, strings.Join(gone[:1], \" \")))")],
     "메우기 줄에 첫 종목만 → 두 종목 시험"),
    ("E04", SO, [("len(gone), s.m, day, strings.Join(gone, \" \")))", "1, s.m, day, strings.Join(gone, \" \")))")],
     "메우기 줄 건수 고정 → 두 종목 시험"),
    ("E05", SO, [("len(gone), s.m, day, strings.Join(gone, \" \")))", "len(gone), s.m, s.day, strings.Join(gone, \" \")))")],
     "메우기 줄 날짜를 실행 날짜로 → KR 체결 회차 메우기 시험(단계 날짜 d0)"),
    ("E06", SO, [("\t\tif slices.ContainsFunc(r.Missing, discBackfillMiss) {\n\t\t\tgone = append(gone, r.Symbol)",
                  "\t\tif slices.Contains(r.Missing, disclosureGapBackfill) {\n\t\t\tgone = append(gone, r.Symbol)")],
     "문서 단위 사유(<문서>_backfill_no_original)를 정확 일치로 찾음(0 이 됨) → 메우기 줄 시험"),
    ("E07", SO, [("\t\tif slices.ContainsFunc(r.Missing, discBackfillMiss) {\n\t\t\tgone = append(gone, r.Symbol)",
                  "\t\tif slices.Contains(r.Missing, disclosureGapDeferred) {\n\t\t\tgone = append(gone, r.Symbol)")],
     "메우기 줄 종목을 한도 판정으로 고름 → 한도 · 메우기 두 줄 시험"),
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
