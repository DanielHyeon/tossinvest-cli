#!/usr/bin/env python3
"""run 호출 간격(run_pace.go · source_record.go · run_cmd.go — design D10 155)의 변이 목록.

쓰는 법: python3 -I mutate_pace.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
J01 ~ J24 는 시험을 쓰기 전에 정한 목록이다(2026-12-21 18시대 KST — analysis/tdd/5.2-run-pace-mutation-list.txt). 앵커는 구현 뒤에 적었다.
변이마다 도구 시험 전체를 돌린다(좁히지 않음).
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

PF, SR, RC = "run_pace.go", "source_record.go", "run_cmd.go"
T_UNK = ["TestRunPacerUnknownLimitWaitsOneSecondFromRequestEnd"]
T_KNOWN = ["TestRunPacerKnownLimitWaitsTwoSecondsOverSmallestLimit"]
T_HOLD = ["TestRunPacerRemainingZeroHoldsEveryEndpoint"]
T_MISS = ["TestRunPacerMissingHeadersNeverSpeedUp"]
T_FAIL = ["TestRunPacerSleepFailureSendsNothing"]
T_TOKEN = ["TestRunPacerLeavesTokenPostAlone"]
T_TERR = ["TestRunPacerTransportErrorStillSpacesTheNextCall"]
T_LINE = ["TestRunPacerLine"]
T_OPEN = ["TestRunDefaultOpenAttachesThePacer"]
T_OUT = ["TestRunPrintsPaceLine"]
T_ERR = ["TestRunFailurePrintsPaceLine"]

WAIT = "\tif err := r.pace.wait(req.Context(), name); err != nil {\n\t\treturn nil, err\n\t}\n"
NOTE = "\tr.pace.note(name, resp, err)\n"
LAST = "\te.lastAt = p.now()\n\te.sent++\n\tif err != nil {\n\t\treturn\n\t}\n"
HOLD = "\tif l.remaining == 0 {\n"
UNTIL = "\tuntil := p.hold\n\tif e := p.ends[name]; e != nil {\n"
SLEEP = "\tselect {\n\tcase <-t.C:\n\t\treturn nil\n\tcase <-ctx.Done():\n\t\treturn ctx.Err()\n\t}\n"
OUT = "\tif rec.pace != nil {\n\t\tfmt.Fprintf(stdout, \"run: 호출 간격 — %s\\n\", rec.pace.String())\n\t}\n"
ERR = "\t\tif rec.pace != nil {\n\t\t\terr = fmt.Errorf(\"%w (호출 간격 — %s)\", err, rec.pace.String()) // 429 를 준 끝점 · 끝점별 한도가 여기서 보임\n\t\t}\n"

r4.M = [
    ("J01", "tool", SR, WAIT, "", T_UNK, "보내기 전 간격 기다림을 부르지 않음"),
    ("J02", "tool", SR, NOTE, "", T_UNK, "응답 뒤 기록을 부르지 않음"),
    ("J03", "tool", SR, WAIT, "\t_ = r.pace.wait(req.Context(), name)\n", T_FAIL, "기다림이 실패해도 요청을 보냄"),
    ("J04", "tool", PF, "const runPaceUnknown = time.Second\n", "const runPaceUnknown = 0 * time.Second\n", T_UNK, "한도 미상 간격 1초 → 0"),
    ("J05", "tool", PF, "\td := 2 * time.Second / time.Duration(e.minLimit)\n", "\td := time.Second / time.Duration(e.minLimit)\n", T_KNOWN, "한도 앎 간격 2초 ÷ Limit → 1초 ÷ Limit"),
    ("J06", "tool", PF, "\tif e.minLimit == 0 || l.limit < e.minLimit {\n", "\tif true {\n", T_KNOWN, "Limit 을 가장 작은 값이 아니라 가장 최근 값으로"),
    ("J07", "tool", PF, HOLD, "\tif false {\n", T_HOLD, "remaining 0 뒤의 막음을 세우지 않음"),
    ("J08", "tool", PF, "\t\tp.hold = e.lastAt.Add(time.Duration(l.reset) * time.Second)\n", "\t\tp.hold = e.lastAt.Add(time.Duration(l.reset) * time.Millisecond)\n", T_HOLD, "막음 길이 reset 초 → reset 밀리초"),
    ("J09", "tool", PF, HOLD, "\tif true {\n", T_KNOWN, "막음을 remaining 값과 무관하게 늘 세움"),
    ("J10", "tool", PF, "\te.lastAt = p.now()\n\te.sent++\n", "\tif e.lastAt.IsZero() {\n\t\te.lastAt = p.now()\n\t}\n\te.sent++\n", T_UNK, "마지막 요청 시각을 첫 요청에만 찍음"),
    ("J11", "tool", PF, "\t\tif t := e.lastAt.Add(e.interval()); t.After(until) {\n", "\t\tif t := p.now().Add(e.interval()); t.After(until) {\n", T_UNK, "간격을 지금부터 잼(지난 시간을 빼지 않음)"),
    ("J12", "tool", PF, "\t\te.unknown = true\n", "", T_MISS, "헤더가 안 읽혀도 미상 깃발을 세우지 않음"),
    ("J13", "tool", PF, "\t\td = max(d, runPaceUnknown) // 헤더가 오다 말다 하면 느린 쪽\n", "\t\t_ = runPaceUnknown\n", T_MISS, "미상 깃발이 서도 앎 간격 그대로"),
    ("J14", "tool", PF, "\t\td = max(d, runPaceUnknown) // 헤더가 오다 말다 하면 느린 쪽\n", "\t\td = runPaceUnknown\n", T_MISS, "미상 깃발이 서면 앎 간격을 버리고 1초"),
    ("J15", "tool", PF, UNTIL, "\tvar until time.Time\n\tif e := p.ends[name]; e != nil {\n\t\tuntil = p.hold\n", T_HOLD, "막음이 이미 본 끝점에만 걸림"),
    ("J16", "tool", PF, "\tif p == nil || name == \"\" {\n\t\treturn nil\n\t}\n", "\tif p == nil {\n\t\treturn nil\n\t}\n", T_TOKEN, "토큰 발급 POST 도 간격 · 막음을 기다림"),
    ("J17", "tool", PF, LAST, "\tif err != nil {\n\t\treturn\n\t}\n\te.lastAt = p.now()\n\te.sent++\n", T_TERR, "전송 오류면 마지막 요청 시각을 찍지 않음"),
    ("J18", "tool", PF, "\t\te.limited++\n", "", T_LINE, "429 응답 수를 세지 않음"),
    ("J19", "tool", RC, "\t\trec.pace = newRunPacer(rec.now)\n", "", T_OPEN, "기본 open 이 간격기를 붙이지 않음"),
    ("J20", "tool", PF, SLEEP, "\t<-t.C\n\t_ = ctx\n\treturn nil\n", ["TestPaceSleep"], "실제 쉼이 취소를 무시함"),
    ("J21", "tool", RC, OUT, "", T_OUT, "성공 stdout 의 간격 줄을 내지 않음"),
    ("J22", "tool", RC, ERR, "", T_ERR, "실패 문구에 간격 줄을 붙이지 않음"),
    ("J23", "tool", PF, "\treturn &runPacer{now: now, sleep: paceSleep, ends: map[string]*paceEnd{}}\n", "\treturn &runPacer{now: now, sleep: func(context.Context, time.Duration) error { return nil }, ends: map[string]*paceEnd{}}\n", T_OPEN, "새 간격기의 쉼이 실제 쉼이 아님"),
    ("J24", "tool", PF, "\tp.end(name).waited += d\n", "\t_ = p.end(name)\n", T_LINE, "쉰 시간 합을 더하지 않음"),
]

if __name__ == "__main__":
    r4.main()
