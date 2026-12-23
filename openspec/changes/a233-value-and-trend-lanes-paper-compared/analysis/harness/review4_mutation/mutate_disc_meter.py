#!/usr/bin/env python3
"""공시 전송 계측(disclosure_meter.go — tasks 5.2, design D10 168 「확인 2」)의 변이 목록.

쓰는 법: python3 -I mutate_disc_meter.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
X1 ~ X6 은 시험을 쓰기 전에 정한 목록이다(design D10 168 「확인 2 의 변이 목록」). 앵커와 변이 글자는 구현 뒤에 적었다.
X3 은 코드 0 칸에 센다 — 맵을 먼저 만들어 panic 이 아니라 시험의 단언으로 잡히게 했다.
변이마다 도구 시험 전체를 돌리고(좁히지 않음), 틀의 대조군이 앞뒤로 TestA166WiringCensus 도 돌린다.
변이마다의 census 는 같은 변이를 종류만 census-pass 로 다시 실은 X1c ~ X6c 가 잰다 — 계측은 census 가 고정한 모양이 아니므로 통과가 기대다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

METER, CACHE, RUNC = "disclosure_meter.go", "disclosure_cache.go", "run_cmd.go"
T_UNIT = ["TestDiscMeterCountsAndLine"]
T_TAP = ["TestDiscTapMetersEverySentRequest"]
T_SUM = ["TestDiscMeterSumEqualsAttempts"]
T_OUT = ["TestRunPrintsDiscMeterLine"]
T_ERR = ["TestRunFailureCarriesDiscMeter"]

COUNT = "\tm.codes[resp.StatusCode]++\n"
ERRS = "\t\tm.errs++\n"
NOTE = "\tt.meter.note(resp, err) // 본문 읽기 앞에서 셈 — 본문 읽기가 실패한 200 도 서버가 200 으로 답한 요청임\n"
EARLY = "\tif err != nil || resp.StatusCode != http.StatusOK {\n"
READ = (
    "\t\treturn resp, err\n\t}\n"
    "\tb, err := io.ReadAll(io.LimitReader(resp.Body, discMaxBody+1))\n"
    "\tresp.Body.Close()\n"
    "\tif err != nil {\n"
    "\t\treturn nil, err // 클라이언트가 사유(전송 · 시간 초과)로만 바꿈 — 원 오류 문구를 싣지 않음\n"
    "\t}\n"
)

r4.M = [
    ("X1", "tool", METER, COUNT, "\tif resp.StatusCode == http.StatusOK {\n\t" + COUNT + "\t}\n", T_UNIT + T_TAP + T_SUM + T_OUT + T_ERR, "200 이 아닌 응답을 세지 않음"),
    ("X2", "tool", METER, ERRS, "", T_UNIT + T_TAP + T_SUM, "전송 오류를 세지 않음"),
    ("X3", "tool", METER, ERRS, "\t\tif m.codes == nil {\n\t\t\tm.codes = map[int]int{}\n\t\t}\n\t\tm.codes[0]++\n", T_UNIT + T_TAP + T_SUM, "전송 오류를 응답 코드 칸에 셈"),
    ("X4", "tool", RUNC, "\t\tfmt.Fprintf(stdout, \"run: 공시 전송 계측 — %s\\n\", ds.tap.meter.String())\n", "", T_OUT, "성공 출력에서 계측 줄을 빼먹음"),
    ("X5", "tool", RUNC, "\t\t\terr = fmt.Errorf(\"%w (공시 전송 계측 — %s)\", err, ds.tap.meter.String()) // 멈추게 한 코드(429 · 5xx · 404)가 여기서 보임\n", "", T_ERR, "실패 문구에 계측을 붙이지 않음"),
    ("X6", "tool", CACHE, NOTE + EARLY + READ, EARLY + "\t\tt.meter.note(resp, err)\n" + READ + "\tt.meter.note(resp, nil)\n", T_TAP + T_SUM, "본문 읽기가 실패한 200 을 세지 않음(세는 자리를 본문 읽기 뒤로)"),
]
r4.M += [(m[0] + "c", "census-pass", *m[2:5], "", m[6] + " — census") for m in r4.M]

if __name__ == "__main__":
    r4.main()
