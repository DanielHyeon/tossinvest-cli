#!/usr/bin/env python3
"""전송 계측(run_meter.go — tasks 5.2 준비, design D10 149)의 변이 목록.

쓰는 법: python3 -I mutate_meter.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
T01 ~ T15 는 시험을 쓰기 전에 정한 목록이다(세는 대상 5 · 한도 헤더 5 · 줄 글자 1 · run 출력 3 · census 1). 앵커는 구현 뒤에 적었다.
변이마다 도구 시험 전체를 돌린다(좁히지 않음).
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

METER, REC, RUNC = "run_meter.go", "source_record.go", "run_cmd.go"
T_COUNT = ["TestCallMeterCountsTransport"]
T_OUT = ["TestRunPrintsMeterLine"]
T_ERR = ["TestRunFailureCarriesMeter"]
NOTE = "\tr.meter.note(name == \"\", resp, err)\n"
REFUSE = "\t\treturn nil, fmt.Errorf(\"a233: %s request %s refused\", req.Method, why)\n"
OUT = "\tfmt.Fprintf(stdout, \"run: 전송 계측 — %s\\n\", rec.meter.String())\n"
LAST = "\tfmt.Fprintf(stdout, \"run: HTTP 시도 %d / 상한 %d\\n\", a.Attempts(), maxCalls)\n"

r4.M = [
    # ── 세는 대상 ──
    ("T01", "tool", REC, NOTE, "", T_COUNT + T_OUT + T_ERR, "보낸 요청을 세지 않음"),
    ("T02", "tool", REC, NOTE, NOTE.replace('name == ""', 'name != ""'), T_COUNT + T_OUT, "GET 과 토큰 발급을 뒤바꿔 셈"),
    ("T03", "tool", METER, "resp.StatusCode >= 200 && resp.StatusCode < 300 {\n\t\t\tm.tokensOK++", "resp.StatusCode >= 200 {\n\t\t\tm.tokensOK++", T_COUNT, "실패한 토큰 발급도 2xx 로 셈"),
    ("T04", "tool", METER, "\tcase err != nil:\n\t\tm.errs++\n", "\tcase err != nil:\n", T_COUNT, "전송 오류를 세지 않음"),
    ("T14", "tool", REC, REFUSE, "\t\tr.meter.note(false, nil, fmt.Errorf(\"refused\"))\n" + REFUSE, T_COUNT, "거절한 요청(보내지 않음)도 셈"),
    ("T15", "tool", METER, "\t\tm.codes[resp.StatusCode]++\n", "\t\tm.codes[resp.StatusCode/100*100]++\n", T_COUNT + T_OUT, "401 을 다른 4xx 와 합쳐 셈"),
    # ── 한도 헤더 ──
    ("T05", "tool", METER, "\tcase token:\n\t\tm.tokens++\n", "\tcase token:\n\t\tm.tokens++\n\t\tif err == nil {\n\t\t\tif l := fetchReadLimits(resp.Header); l.ok {\n\t\t\t\tm.minRemain = min(m.minRemain, l.remaining)\n\t\t\t}\n\t\t}\n", T_COUNT, "토큰 응답의 한도 헤더를 섞음"),
    ("T06", "tool", METER, "\t\t\tif m.withLim == 0 || l.remaining < m.minRemain {\n", "\t\t\tif true {\n", T_COUNT, "remaining 최솟값 대신 최근 값"),
    ("T07", "tool", METER, "\t\t\tm.maxReset = max(m.maxReset, l.reset)\n", "\t\t\tm.maxReset = l.reset\n", T_COUNT, "reset 최댓값 대신 최근 값"),
    ("T08", "tool", METER, "\t\t\tm.limit = l.limit\n", "\t\t\tif m.withLim == 0 {\n\t\t\t\tm.limit = l.limit\n\t\t\t}\n", T_COUNT, "limit 최근 값 대신 첫 값"),
    ("T09", "tool", METER, "if l := fetchReadLimits(resp.Header); l.ok {\n\t\t\tif m.withLim == 0", "if l := fetchReadLimits(resp.Header); true {\n\t\t\tif m.withLim == 0", T_COUNT, "셋이 다 안 읽힌 응답도 읽힌 것으로 셈"),
    # ── 줄 글자 ──
    ("T10", "tool", METER, "slices.Sorted(maps.Keys(m.codes))", "slices.Collect(maps.Keys(m.codes))", T_COUNT, "상태 코드 순서를 맵 순회에 맡김"),
    # ── run 출력 ──
    ("T11", "tool", RUNC, OUT, "", T_OUT, "성공한 실행이 계측 줄을 내지 않음"),
    ("T12", "tool", RUNC, "\t\terr = fmt.Errorf(\"%w (전송 계측 — %s)\", err, rec.meter.String())\n", "", T_ERR, "실패 문구에 계측을 붙이지 않음"),
    ("T13", "tool", RUNC, OUT + LAST, LAST + OUT, T_OUT + ["TestRunPrintsHTTPAttempts"], "계측 줄을 「HTTP 시도」 줄 뒤에 냄"),
    # ── census: 기록 전송의 본문은 a166 배선 census 가 모양으로 고정함 ──
    ("T16", "census", REC, NOTE, "", r4.SHAPE, "기록 전송 본문에서 계측 호출을 빼면 census 가 막음"),
]

if __name__ == "__main__":
    r4.main()
