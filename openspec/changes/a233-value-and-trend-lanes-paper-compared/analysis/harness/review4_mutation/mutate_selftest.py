#!/usr/bin/env python3
"""self-test 명령(tasks 3.12 — design D10 146)의 변이 목록.

쓰는 법: python3 -I mutate_selftest.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
S01 ~ S11 은 시험을 쓰기 전에 정한 목록이다(19일만 돎 / US 건너뜀 / verify 오류 무시 / 단계 수 검사 제거 / verify 단계 수 검사 제거 /
체결 없는 계좌 통과 / 물타기 갈림 검사 약화 / 임시 폴더 안 지움 / 홈을 읽음 / 인자 허용 / 리포트를 안 만듦).
S12 ~ S15 는 구현 뒤에 더했다(창 확인 칸 · 시계 · 검사 실패 무시 · 검사 건너뜀). 앵커는 모두 구현 뒤에 적었다.
S05 는 행동 시험으로 닿지 않는 갈래를 지우는 변이다(두 수가 같은 목록에서 나온다). 첫 판(b688152e4)에서는 need 를 비워 재었고 살아남았다.
그 뒤 구조 고정 시험(selftest_pin_test.go)을 더해 need 를 그 시험으로 적었다(D10 146).
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

VERIFY = '\tn, err := Verify(root)\n\tif err != nil {\n'
CHECK = "\tif err := check(root, asOf, runDays, out); err != nil {\n"
BRANCH = '\tif args[0] == "self-test" {\n\t\tif err := selfTestCommand(stdout); err != nil {\n'
HOME = ('\tif args[0] == "self-test" {\n\t\tif _, herr := defaultStateRoot(); herr != nil {\n'
        '\t\t\tfmt.Fprintln(stderr, "a233-lane-paper-compare:", herr)\n\t\t\treturn 1\n\t\t}\n\t\tif err := selfTestCommand(stdout); err != nil {\n')
ALLOWED = '"report": {"--state", "--as-of"},\n'

T_RUN = ["TestSelfTestCommandRunsBothMarkets"]
T_BAD = ["TestSelfTestCheckRejectsBadState"]
T_REQ = ["TestSelfTestRequire"]
T_IN = ["TestSelfTestInStopsOnCheckFailure"]

r4.M = [
    ("S01", "tool", "selftest.go", "\t\tfor _, day := range w.days[selfTestHistory:] {\n", "\t\tfor _, day := range w.days[selfTestHistory+1:] {\n", T_RUN, "하루를 덜 돎(19 거래일)"),
    ("S02", "tool", "selftest.go", "var selfTestMarkets = []Market{MarketKR, MarketUS}\n", "var selfTestMarkets = []Market{MarketKR}\n", T_RUN, "US 를 건너뜀"),
    ("S03", "tool", "selftest.go", VERIFY, '\tn, err := Verify(root)\n\tif false && err != nil {\n', T_BAD, "verify 오류를 무시함"),
    ("S04", "tool", "selftest.go", "\t\tif want := 2 * runDays; stages[m] != want {\n", "\t\tif want := 2 * runDays; false && stages[m] != want {\n", T_BAD, "시장별 단계 수 검사를 지움"),
    ("S05", "tool", "selftest.go", "\tif n != total {\n", "\tif false && n != total {\n", ["TestSelfTestCheckComparesVerifyCount"], "verify 가 본 단계 수 검사를 지움(행동으로는 닿지 않는 갈래 — 구조 고정 시험이 잡아야 함)"),
    ("S06", "tool", "selftest.go", "\t\tif trades[need.m][need.id] < 1 {\n", "\t\tif trades[need.m][need.id] < 0 {\n", T_REQ, "체결 없는 계좌를 통과시킴"),
    ("S07", "tool", "selftest.go", "kr[AccountB] <= kr[AccountBNoAvg] {\n", "kr[AccountB] < kr[AccountBNoAvg] {\n", T_REQ, "B 와 B-noavg 가 같아도 통과시킴(물타기가 안 서도 통과)"),
    ("S08", "tool", "selftest.go", "\t\tif rerr := os.RemoveAll(dir); err == nil {\n", "\t\tif rerr := error(nil); err == nil {\n", T_RUN + T_IN, "임시 폴더를 지우지 않음"),
    ("S09", "tool", "cli.go", BRANCH, HOME, T_RUN, "self-test 가 기본 상태 루트(홈)를 먼저 풂"),
    ("S10", "tool", "cli.go", ALLOWED, '"report": {"--state", "--as-of"}, "self-test": {"--state", "--as-of"},\n', ["TestSelfTestTakesNoArguments"], "self-test 가 --state · --as-of 를 받음"),
    ("S11", "tool", "selftest.go", "\tif err := reportCommand(root, asOf, &rep); err != nil {\n", "\tif err := error(nil); err != nil {\n", T_RUN, "리포트를 만들지 않음"),
    # ── 구현 뒤에 더한 것
    ("S12", "tool", "selftest.go", "CandidatesB: w.candB, CalendarCheckedFrom: w.days[0]}}\n", "CandidatesB: w.candB}}\n", ["TestSelfTestSupplyWritesWindowStart"], "창 확인 칸 X 를 적지 않음"),
    ("S13", "tool", "selftest.go", "\troot := filepath.Join(dir, \"state\")\n", "\troot := filepath.Join(dir, \"state\")\n\t_ = time.Now()\n", ["TestSelfTestSourceStaysOffline", "TestSelfTestReachNoNetworkOrClock"], "self-test 가 벽시계를 읽음"),
    ("S14", "tool", "selftest.go", CHECK, "\tif err := check(root, asOf, runDays, out); false && err != nil {\n", T_IN, "검사가 거절해도 PASS 줄을 냄"),
    ("S15", "tool", "selftest.go", "selfTestIn(out, selfTestRunDays, selfTestCheck) }\n", "selfTestIn(out, selfTestRunDays, func(string, string, int, io.Writer) error { return nil }) }\n", T_RUN, "명령이 검사를 건너뜀"),
]

if __name__ == "__main__":
    r4.main()
