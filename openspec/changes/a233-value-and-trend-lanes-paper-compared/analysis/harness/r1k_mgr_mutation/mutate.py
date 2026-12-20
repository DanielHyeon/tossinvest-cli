#!/usr/bin/env python3
# a233 r1k(규칙 거울 판 2026-12-15 → 2026-12-20) Manager 독립 변이 — 구현자 r1k_mutation(N1 ~ N13 · S06n · V01n · V02n)과 다른 축.
# 틀은 r1f_mutation/mutate.py 를 그대로 읽어 변이 목록(M)만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 ·
# 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT). 판별 전용 go 캐시 · 디스크 기록은 r1k_mutation/run.py 가 감쌈.
# 축: ① 판 글자를 쓰는 자리마다 「바로 앞 판」 을 손으로 적음(판을 올리기 전에는 값이 같아 안 보이던 것 — 구현자는 값이 같은 꼴만 잼)
#     ② 지금 판 파일의 「값은 같고 바이트만 다름」 · 파일 속 판 글자만 옛 판 ③ run 진입 조건의 「다른 판」 판정(이번 판 올림이 기대는 자리):
#     판 글자만 견줌 · sha 만 견줌 · 제안 폴더 이름 ④ 리포트 골든의 판 줄을 옛 판으로 되돌림 ⑤ 표류 시험 비교를 약하게 + 지금 판 파일 값(Q10 · Q11).
# 실행: python3 -I r1k_mutation/run.py <워크트리 루트> r1k_mgr_mutation/mutate.py [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1f_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
assert src.count("a233-r1f-mut-") == 2, "사본 접두 모양이 바뀜"
# 접두 길이가 달라 자르는 자리(a · b)를 구하기 전에 바꿈
src = src.replace("a233-r1f-mut-", "a233-r1kmgr-mut-")
a = src.index("\nM = [\n")
b = src.index("\n]\n", a) + len("\n]\n")
assert src.count("\nM = [\n") == 1 and "def ops_check" in src[b:], "구현자 하네스 모양이 바뀜"

RD, RS, VG = "rules_dump.go", "rules_stamp.go", "verify_gate.go"
R20, GOLDF = "rules/rules-2026-12-20.json", "testdata/a233-lot1b-report-golden.txt"
DRIFT, STAMPF, GOLD = "TestRulesFileMatchesCode", "TestRulesStampMatchesMirrorFile", "TestReportGoldenAndDeterministic"
SAME = "\t\tif *was == *cur {\n"
RT = "rules_dump_test.go"
FVAL, FVAL2 = '"max_stop_pct_of_price": 0.25,', '"max_stop_pct_of_price": 0.26,'

MGR_M = [
    ("Q1", [("sub", RD, '{"version", rulesMirrorEdition},', '{"version", "2026-12-15"},')], [DRIFT], "거울 version 을 바로 앞 판으로 손으로 적음(r1f_mgr M8 의 새 꼴)"),
    ("Q2", [("sub", RD, '{"판", rulesMirrorEdition},', '{"판", "2026-12-15"},')], [DRIFT], "거울 「판」 을 바로 앞 판으로 손으로 적음"),
    ("Q3", [("sub", RS, "RulesStamp{Edition: rulesMirrorEdition,", 'RulesStamp{Edition: "2026-12-15",')], [STAMPF], "판 도장의 판 글자를 바로 앞 판으로 손으로 적음(r1f_mgr M6 의 새 꼴)"),
    ("Q4", [("sub", R20, '"판": "2026-12-20",', '"판":  "2026-12-20",')], [DRIFT], "지금 판 파일: 값은 같고 바이트만 다름(빈칸 하나)"),
    ("Q5", [("sub", R20, '"version": "2026-12-20",', '"version": "2026-12-15",')], [DRIFT], "지금 판 파일의 version 글자만 옛 판"),
    ("Q6", [("sub", VG, SAME, "\t\tif was.Edition == cur.Edition {\n")], [], "다른 판 판정이 판 글자만 견줌(sha 가 달라도 같은 판으로 봄)"),
    ("Q7", [("sub", VG, SAME, "\t\tif was.SHA256 == cur.SHA256 {\n")], [], "다른 판 판정이 sha 만 견줌(판 글자가 달라도 같은 판으로 봄 — 측정)"),
    ("Q8", [("sub", VG, '"-rules-"+cur.Edition)', '"-rules-"+cur.SHA256[:12])')], [], "제안 폴더 이름에 판 글자 대신 sha 앞 12자"),
    ("Q9", [("sub", GOLDF, "규칙 판 — 기록: 2026-12-20 (sha256 f280bc9d4fb2) 단계 12", "규칙 판 — 기록: 2026-12-15 (sha256 d42dbbc5b572) 단계 12")], [GOLD], "리포트 골든의 판 줄을 옛 판으로 되돌림"),
    # Q10 · Q11: r1_mutation W01 · W02 의 지금 판 꼴 — 옛 꼴은 12-13 파일 값을 바꾸는데 그 파일은 이제 지난 판이라 약하게 한 비교가 보지 않음(구현자 기록 「재지 못함」).
    ("Q10", [("sub", RT, "\tif !bytes.Equal(got, want) {\n", "\tif len(got) != len(want) {\n"), ("sub", R20, FVAL, FVAL2)], [DRIFT], "표류 시험의 바이트 비교 → 길이 비교 + 지금 판 파일 값 한 글자(길이 같음)"),
    ("Q11", [("sub", RT, "\t\tswitch {\n\t\tcase !inC:", "\t\tif strings.HasPrefix(k, \"atr.\") {\n\t\t\tcontinue\n\t\t}\n\t\tswitch {\n\t\tcase !inC:"), ("sub", R20, FVAL, FVAL2)], [DRIFT], "잎 비교에서 atr 묶음 건너뜀 + 지금 판 파일의 atr 값 한 글자"),
]

exec(compile(src[:a] + "\nM = MGR_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1k_mgr_mut", "MGR_M": MGR_M})
