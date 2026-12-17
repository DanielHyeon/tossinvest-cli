#!/usr/bin/env python3
# a233 r1i6(report 진입 조건 · 6번 겹친 날) Manager 독립 변이 — 구현자 r1i_mutation 의 갈래 P 와 다른 축.
# 틀은 구현자 r1i_mutation/mutate.py 를 그대로 읽어 변이 목록(M)과 사본 접두만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 · 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT, need 가 비면 어느 시험이든 잡으면 CAUGHT).
# 축: ① 검증 범위(KR 만) · 거부 때 stdout 에 글자를 씀 · 거부 사유에서 불일치 목록을 버림 · 판을 넘김(report 는 판을 따지지 않음)
#     ② 그리기: 쓰기 오류를 삼킴 · 기준일을 안 넘김 · cli 가 명령을 안 거치고 바로 그림
#     ③ 읽기: 두 시장을 한 칸에 겹쳐 씀 · 판정이 단계 읽기 실패를 무시하고 빈 바이트로 감
#     ⑤ 리포트 쓰기 실패(r1i8 — 사람 회신 2026-12-17 21:00 Q6 → 시험 전용, 구현자 P18 ~ P22 와 다른 축): 실패 때 줄을 하나 더 씀 · 둘로 나눠 쓰며 앞 오류를 버림 ·
#        파일 쪽 오류(PathError)만 삼킴 · 지어낸 오류만 삼킴 · 오류에서 대상 파일 이름을 떼어 냄. Q6 의 need 를 새 시험으로 채움.
#     ④ 6번: 겹친 날을 「어느 한쪽」 으로 셈 · 꼬리 숫자를 구멍 일수로 · 구멍 / 결함 봉을 날짜 칸으로만 셈
# 안 돌린 것: readState 의 읽기 실패 뒤 break 삭제 — 판정 · 그리기 둘 다 첫 실패에서 멈추거나 기준일 뒤라 안 보므로 출력이 같음(읽는 양만 다름).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1i_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
TAIL = "\nM = [(mid, ops, need, desc) for mid, ops, need, desc in M]\n"
assert src.count("\nM = [\n") == 1 and src.count(TAIL) == 1 and src.count("a233-r1i-mut-") == 2, "구현자 하네스 모양이 바뀜"
src = src.replace("a233-r1i-mut-", "a233-r1i6mgr-mut-")
a = src.index("\nM = [\n")
b = src.index(TAIL) + len(TAIL)

RCMD, VG, RR, CLI = "report_cmd.go", "verify_gate.go", "report_r1i.go", "cli.go"
RREFUSE, RSINGLE, REQ = "TestR1iReportRefusesTamperedState", "TestR1iReportDrawSingleProductionCall", "TestR1iReportCleanEqualsHelper"
RWRITE = "TestR1iReportWriteFailureIsFailure"
OVERLAP, RLINE = "TestR1iIndexDefectOverlapCountsBothSides", "TestR1iIndexDefectReportLine"

JUDGE = "judgeState(s, nil)"
REFUSE_RET = "\t\treturn fmt.Errorf(\"a233: report refused — %w\", err)\n"
WRITE = "\t_, err = io.WriteString(stdout, out)\n\treturn err\n"
DRAW = "drawReport(s, asOf)"
PUT = "\t\ts.markets[m] = hm\n"
STERR = "\t\t\tif st.err != nil {\n\t\t\t\treturn nil, n, fmt.Errorf(\"%s: %s: %w\", stateUnreadable, where, st.err)"
BOTH = "\t\t\tif miss && bad {\n"
TAILN = "fmt.Sprintf(\" (겹친 날 %d일은 두 쪽에 다 셈)\", overlap)"
MISS = "\t\t\tmiss := g.Code == ReasonIndexBarMissing || g.IndexBarMissing != \"\"\n"
BAD = "\t\t\tbad := g.Code == ReasonIndexBarMalformed || g.IndexBarMalformed != \"\"\n"
CLICALL = "\t\terr = reportCommand(state, asOf, stdout)\n"

MGR_M = [
    ("Q1", [(RCMD, JUDGE, "judgeState(heldState{root: s.root, markets: map[Market]heldMarket{MarketKR: s.markets[MarketKR]}}, nil)")], [RREFUSE], "report 검증이 KR 만 봄(US 단계 손상을 그대로 그림)"),
    ("Q2", [(RCMD, REFUSE_RET, "\t\t_, _ = io.WriteString(stdout, \"\\n\")\n" + REFUSE_RET)], [RREFUSE], "거부하면서 stdout 에 한 글자를 씀"),
    ("Q4", [(RCMD, REFUSE_RET, "\t\tmsg := err.Error()\n\t\tfor i := range msg {\n\t\t\tif msg[i] == '\\n' {\n\t\t\t\tmsg = msg[:i]\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\t\treturn fmt.Errorf(\"a233: report refused — %s\", msg)\n")], [RREFUSE], "거부 사유에서 불일치 목록(둘째 줄부터)을 버림"),
    ("Q5", [(RCMD, JUDGE, "judgeState(s, &RulesStamp{})")], [RREFUSE], "report 가 판을 넘김(손상이 다른 판 기록으로 보임)"),
    ("Q6", [(RCMD, WRITE, "\t_, _ = io.WriteString(stdout, out)\n\treturn nil\n")], [RWRITE], "리포트 쓰기 오류를 삼킴(잘린 리포트에 rc 0)"),
    ("Q21", [(CLI, CLICALL, "\t\tif err = reportCommand(state, asOf, stdout); err != nil {\n\t\t\tfmt.Fprintln(stderr, \"report: 씀\")\n\t\t}\n")], [RWRITE], "report 가 실패해도 stderr 에 「씀」 줄을 하나 더 씀(성공 문구가 섞임)"),
    ("Q22", [(RCMD, WRITE, "\th := len(out) / 2\n\t_, _ = io.WriteString(stdout, out[:h])\n\t_, err = io.WriteString(stdout, out[h:])\n\treturn err\n")], [RWRITE], "리포트를 둘로 나눠 쓰며 앞쪽 쓰기 오류를 버림(실패 뒤 또 씀)"),
    ("Q24", [(RCMD, WRITE, "\t_, err = io.WriteString(stdout, out)\n\tif _, ok := err.(interface{ Timeout() bool }); ok {\n\t\treturn nil\n\t}\n\treturn err\n")], [RWRITE], "파일 쪽 쓰기 오류(PathError — 디스크 가득 참이 이 꼴)만 삼킴"),
    ("Q25", [(RCMD, WRITE, "\t_, err = io.WriteString(stdout, out)\n\tif _, ok := err.(interface{ Timeout() bool }); !ok {\n\t\treturn nil\n\t}\n\treturn err\n")], [RWRITE], "파일 쪽이 아닌 쓰기 오류(감싼 writer)만 삼킴"),
    ("Q26", [(RCMD, WRITE, "\t_, err = io.WriteString(stdout, out)\n\tif u, ok := err.(interface{ Unwrap() error }); ok {\n\t\treturn fmt.Errorf(\"write: %w\", u.Unwrap())\n\t}\n\treturn err\n")], [RWRITE], "쓰기 오류에서 대상 파일 이름을 떼어 냄(무엇에 쓰다 실패했는지 사라짐)"),
    ("Q7", [(RCMD, DRAW, "drawReport(s, \"9999-12-31\")")], [REQ], "명령이 기준일을 그리기에 안 넘김"),
    ("Q17", [(CLI, CLICALL, "\t\tvar out string\n\t\tif out, err = drawReport(readState(state), asOf); err == nil {\n\t\t\t_, err = io.WriteString(stdout, out)\n\t\t}\n")], [RSINGLE, RREFUSE], "cli 의 report 가 명령을 안 거치고 바로 그림(검증 없음)"),
    ("Q9", [(VG, PUT, "\t\ts.markets[MarketKR] = hm\n")], [], "읽기가 두 시장을 KR 칸에 겹쳐 씀(US 가 KR 을 덮고 US 는 빔)"),
    ("Q12", [(VG, STERR, STERR.replace("if st.err != nil", "if false && st.err != nil"))], [RREFUSE], "판정이 단계 읽기 실패를 무시하고 빈 바이트로 감(사유 문구가 바뀜)"),
    ("Q14", [(RR, BOTH, "\t\t\tif miss || bad {\n")], [OVERLAP], "6번: 겹친 날을 「어느 한쪽이라도」 로 셈"),
    ("Q15", [(RR, TAILN, TAILN.replace(", overlap)", ", len(days[ReasonIndexBarMissing]))"))], [OVERLAP], "6번: 꼬리 숫자가 겹친 날이 아니라 구멍 일수"),
    ("Q16", [(RR, MISS, "\t\t\tmiss := g.IndexBarMissing != \"\"\n")], [RLINE], "6번: 구멍을 날짜 칸으로만 셈(코드만 있는 기록이 빠짐)"),
    ("Q16b", [(RR, BAD, "\t\t\tbad := g.IndexBarMalformed != \"\"\n")], [RLINE], "6번: 결함 봉을 날짜 칸으로만 셈"),
]

exec(compile(src[:a] + "\nM = MGR_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1i6_mgr_mut", "MGR_M": MGR_M})
