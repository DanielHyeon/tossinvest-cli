#!/usr/bin/env python3
# a233 r1l(거울에 규칙 숫자 다섯을 넣고 판 2026-12-20 → 2026-12-20b, D10 142) Manager 독립 변이 — 구현자 r1l_mutation(L01 ~ L30 · N1l ~ N13l)과 다른 축.
# 틀은 r1f_mutation/mutate.py 를 그대로 읽어 변이 목록(M)만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 ·
# 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT). 판별 전용 go 캐시 · 디스크 기록은 r1k_mutation/run.py 가 감쌈.
# 축: ① 코드와 거울 파일을 같이 바꿈(표류 시험은 둘이 같아 못 봄 — 손으로 적은 기대값 시험 TestR1lMirrorGapNumbers 가 혼자 서는지):
#        값(P1 ~ P3) · 묶음 순서(P4) · 넣지 않기로 한 선언을 묶음에 더함(P5) · kind 의 성격 글(P6) · kind 의 사유 글자(P7)
#     ② 판 글자 2026-12-20b 가 앞 판 2026-12-20 의 뒤 글자라는 점에 기대는 자리: 「다른 판」 판정이 앞 글자가 같으면 같은 판으로 봄(P8) ·
#        판 글자 모양 검사가 영문자를 거절(P9) · 길이 상한이 지금 판보다 짧음(P10)
#     ③ 사람 조건 ③(판은 입력 해시 밖): 입력 해시에 판 글자를 섞음(P11 — 구현자 H1 ~ H6 은 판 멤버 전체 · 모양 가드만 잼)
#     ④ 리포트 골든의 판 줄을 앞 판으로 되돌림(P12) ⑤ 표류 시험 비교를 약하게 + 지금 판(12-20b) 파일 값(P13 · P14 — r1k Manager Q10 · Q11 의 새 꼴)
# 실행: python3 -I r1k_mutation/run.py <워크트리 루트> <이 파일> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1f_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
assert src.count("a233-r1f-mut-") == 2, "사본 접두 모양이 바뀜"
# 접두 길이가 달라 자르는 자리(a · b)를 구하기 전에 바꿈
src = src.replace("a233-r1f-mut-", "a233-r1lmgr-mut-")
a = src.index("\nM = [\n")
b = src.index("\n]\n", a) + len("\n]\n")
assert src.count("\nM = [\n") == 1 and "def ops_check" in src[b:], "구현자 하네스 모양이 바뀜"

PKG = os.path.join(ROOT, "tools", "a233-lane-paper-compare")
RD, RS, VG, ST = "rules_dump.go", "rules_stamp.go", "verify_gate.go", "state.go"
RIG, WC, RT = "regime_index_guard.go", "window_check.go", "rules_dump_test.go"
RB, GOLDF = "rules/rules-2026-12-20b.json", "testdata/a233-lot1b-report-golden.txt"
GAP, DRIFT, GOLD = "TestR1lMirrorGapNumbers", "TestRulesFileMatchesCode", "TestReportGoldenAndDeterministic"
PREFIX = "TestR1l2EditionPrefixIsAnotherEdition"  # r1l2(30cd39c81)가 더한 시험 — 판 1 때는 없었음(need 빈 값으로 잼)


def cut(text, start, end):
    # start 로 시작해 그 뒤 첫 end 로 끝나는 덩이(각각 한 번만 있어야 함).
    assert text.count(start) == 1, ("start", start)
    i = text.index(start)
    j = text.index(end, i) + len(end)
    return text[i:j]


rd = open(os.path.join(PKG, RD), encoding="utf-8").read()
C_GAPS = cut(rd, "\t\t\t\t// 12-15 판 뒤 생긴", "\t\t\t\t}},\n")
C_WIN = cut(rd, "\t\t\t\t// 60초는 매수 비율", "\t\t\t\t}},\n")
assert C_GAPS + C_WIN in rd
rb = open(os.path.join(PKG, RB), encoding="utf-8").read()
F_GAPS = cut(rb, '      "index_bar_gaps": {\n', "      },\n")
F_WIN = cut(rb, '      "window_check": {\n', "      }\n")
assert F_GAPS + F_WIN in rb
F_SWAP = F_WIN[:-1] + ",\n" + F_GAPS[:-2] + "\n"

SAME = "\t\tif *was == *cur {\n"
FVAL, FVAL2 = '"max_stop_pct_of_price": 0.25,', '"max_stop_pct_of_price": 0.26,'

MGR_M = [
    ("P1", [("sub", RIG, "\tindexGapDowngradeMax = 9\n", "\tindexGapDowngradeMax = 8\n"), ("sub", RB, '"downgrade_max": 9,', '"downgrade_max": 8,')], [GAP],
     "생산 indexGapDowngradeMax 9 → 8 + 거울 파일도 8(코드 = 파일)"),
    ("P2", [("sub", RIG, 'var gapCapLadder = []string{"0.9", "0.7", "0.5"}', 'var gapCapLadder = []string{"0.9", "0.7", "0.4"}'),
            ("sub", RB, "          0.7,\n          0.5\n", "          0.7,\n          0.4\n")], [GAP], "생산 사다리 끝 칸 0.5 → 0.4 + 거울 파일도 0.4(코드 = 파일)"),
    ("P3", [("sub", WC, "const windowTimeLimit = 60 * time.Second", "const windowTimeLimit = 90 * time.Second"),
            ("sub", RB, '"time_limit_seconds": 60,', '"time_limit_seconds": 90,')], [GAP], "생산 windowTimeLimit 60 → 90초 + 거울 파일도 90(코드 = 파일)"),
    ("P4", [("sub", RD, C_GAPS + C_WIN, C_WIN + C_GAPS), ("sub", RB, F_GAPS + F_WIN, F_SWAP)], [GAP], "index_bar_gaps ↔ window_check 순서를 코드 · 파일 둘 다 바꿈"),
    ("P5", [("sub", RD, '\t\t\t\t\t{"recent_limit", indexRecentGapLimit},\n', '\t\t\t\t\t{"recent_limit", indexRecentGapLimit},\n\t\t\t\t\t{"max_fill_days", maxFillDays},\n'),
            ("sub", RB, '        "recent_limit": 3,\n', '        "recent_limit": 3,\n        "max_fill_days": 10,\n')], [GAP],
     "넣지 않기로 한 maxFillDays(D10 142 (다))를 구멍 묶음에 더함 — 코드 · 파일 둘 다"),
    ("P6", [("sub", RD, '"실행 시간 상한 — 매수', '"실행 시간 제한 — 매수'), ("sub", RD, "쓰는 시간 상한이고", "쓰는 시간 제한이고"),
            ("sub", RB, '"kind": "실행 시간 상한 — 매수', '"kind": "실행 시간 제한 — 매수'), ("sub", RB, "쓰는 시간 상한이고", "쓰는 시간 제한이고")], [GAP],
     "kind 의 성격 글 「시간 상한」 을 다른 말로 — 코드 · 파일 둘 다"),
    ("P7", [("sub", RD, 'ReasonIndexWindowUnverified + " 로 남음"', 'ReasonIndexBarMissing + " 로 남음"'),
            ("sub", RB, "index_window_unverified 로 남음", "index_bar_missing 로 남음")], [GAP], "kind 가 다른 사유 글자(index_bar_missing)를 적음 — 코드 · 파일 둘 다"),
    ("P8", [("sub", VG, SAME, "\t\tif *was == *cur || (len(cur.Edition) > len(was.Edition) && cur.Edition[:len(was.Edition)] == was.Edition) {\n")], [PREFIX],
     "다른 판 판정: 찍힌 판 글자가 지금 판 글자의 앞부분이면 같은 판으로 봄(2026-12-20 ↔ 2026-12-20b) — 판 1(87f78eaa0)에서 생존, r1l2 시험이 닫음"),
    ("P9", [("sub", RS, '"0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz.-"', '"0123456789.-"')], [], "판 글자 모양 검사가 영문자를 거절(지금 판 2026-12-20b 가 걸림 — 측정)"),
    ("P10", [("sub", RS, "const rulesEditionMax = 32", "const rulesEditionMax = 10")], [], "판 글자 길이 상한 32 → 10(지금 판은 11바이트 — 측정)"),
    ("P11", [("sub", ST, "\treturn sha256.Sum256(rest), nil\n}", "\treturn sha256.Sum256(append(rest, in.Rules.Edition...)), nil\n}")], [],
     "입력 해시에 판 글자를 섞음(sha 는 안 섞음 — 사람 조건 ③, 측정)"),
    ("P12", [("sub", GOLDF, "규칙 판 — 기록: 2026-12-20b (sha256 58b60f2a0219) 단계 12", "규칙 판 — 기록: 2026-12-20 (sha256 f280bc9d4fb2) 단계 12")], [GOLD],
     "리포트 골든의 판 줄을 앞 판으로 되돌림"),
    ("P13", [("sub", RT, "\tif !bytes.Equal(got, want) {\n", "\tif len(got) != len(want) {\n"), ("sub", RB, FVAL, FVAL2)], [DRIFT],
     "표류 시험의 바이트 비교 → 길이 비교 + 지금 판(12-20b) 파일 값 한 글자(길이 같음)"),
    ("P14", [("sub", RT, "\t\tswitch {\n\t\tcase !inC:", "\t\tif strings.HasPrefix(k, \"atr.\") {\n\t\t\tcontinue\n\t\t}\n\t\tswitch {\n\t\tcase !inC:"), ("sub", RB, FVAL, FVAL2)], [DRIFT],
     "잎 비교에서 atr 묶음 건너뜀 + 지금 판(12-20b) 파일의 atr 값 한 글자"),
]

exec(compile(src[:a] + "\nM = MGR_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1l_mgr_mut", "MGR_M": MGR_M})
