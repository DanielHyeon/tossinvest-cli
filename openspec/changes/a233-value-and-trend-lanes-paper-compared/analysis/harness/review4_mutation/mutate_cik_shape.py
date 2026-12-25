#!/usr/bin/env python3
"""companyfacts cik 형 받기(edgar.go parseEdgarFactsCIK · parseEdgarFacts — tasks 5.2, design D10 178)의 변이 목록.

쓰는 법: python3 -I mutate_cik_shape.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
목록은 구현과 시험이 끝난 뒤 Manager 가 정했다(시험 전에 정한 목록이 아니다 — 구현자는 이 목록을 보지 않았다).
K1 ~ K11 이 첫 판(722e5ff0f)의 목록이다. K5 는 need 가 빈 「측정」 이다: 빈 문자열을 정규식이 받아도 strconv.Atoi 가 거절하는 둘째 벽이 있어 행동이 같다(살아남는 것이 기대).
변이마다 도구 시험 전체를 돌리고(좁히지 않음), 틀의 대조군이 앞뒤로 TestA166WiringCensus 도 돌린다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

EDGAR = "edgar.go"
T_SHAPE = ["TestEdgarFactsCIKShape"]
T_BOTH = ["TestEdgarFactsCIKShape", "TestEdgarCompanyFactsStringCIKCached"]

RE = 'edgarFactsCIKRaw = regexp.MustCompile(`^([0-9]+|"[0-9]+")$`)'
ATOI = '\tn, err := strconv.Atoi(strings.Trim(string(raw), `"`))\n'
RET = "\treturn n, err == nil // 오류는 정수 범위 초과뿐\n"
NOTOK = "\tgot, ok := parseEdgarFactsCIK(d.Cik)\n\tif !ok {\n"
DIFF = "\tif got != cik {\n"
DECODE = '\tif dec.Decode(&d) != nil {\n\t\treturn EdgarFacts{}, errors.New("companyfacts: json shape")\n\t}\n\tgot, ok := parseEdgarFactsCIK(d.Cik)\n'
T_DECODE = ["TestEdgarFactsDecodeErrorRejected"]


def re(new):
    return RE.replace('`^([0-9]+|"[0-9]+")$`', "`" + new + "`")


r4.M = [
    ("K1", "tool", EDGAR, RE, re('^([0-9]+)$'), T_BOTH, "문자열 형을 받지 않음(수리 전 동작)"),
    # K2 의 need 는 첫 판(722e5ff0f) 뒤에 바꿨다: 숫자 형을 거절하면 기존 시험 TestCacheRescoreHarness 의 시험 코드(cache_rescore_test.go:268)가
    # nil 을 따라가다 panic 해 시험 실행이 거기서 끝나고, 알파벳 뒤쪽인 TestEdgarFactsCIKShape 는 돌지도 못한다(첫 판 판정 「지정 시험 밖」 · 실패 9).
    # 그래서 panic 앞에서 실패하는 기존 US 조립 시험을 need 로 둔다. panic 은 생산 코드가 아니라 시험 도우미의 것이다(고치지 않음 — 후속 항목).
    ("K2", "tool", EDGAR, RE, re('^("[0-9]+")$'), ["TestAssembleLaneAUS"], "숫자 형을 받지 않음"),
    ("K3", "tool", EDGAR, RE, re('^(-?[0-9]+|"[0-9]+")$'), T_SHAPE, "음수 숫자를 모양으로 받음(문구가 cik differs 로 바뀜)"),
    ("K4", "tool", EDGAR, RE, re('^([0-9]+|"-?[0-9]+")$'), T_SHAPE, "음수 문자열을 모양으로 받음"),
    ("K5", "tool", EDGAR, RE, re('^([0-9]+|"[0-9]*")$'), [], "빈 문자열을 정규식이 받음 — Atoi 가 거절하는 둘째 벽(측정)"),
    ("K6", "tool", EDGAR, RE, re('([0-9]+|"[0-9]+")'), T_SHAPE, "정규식의 처음 · 끝 고정을 뺌(「+320193」 이 받아들여짐)"),
    ("K7", "tool", EDGAR, RE, re('^([0-9]+|"[0-9]{10}")$'), T_SHAPE, "문자열 형을 10글자로만 받음(0 을 채우지 않은 문자열 거절)"),
    ("K8", "tool", EDGAR, ATOI, "\tn, err := strconv.Atoi(string(raw))\n\t_ = strings.Trim\n", T_BOTH, "따옴표를 벗기지 않음"),
    # K9 는 첫 판에서 INVALID 였다(변이 글자가 err 를 쓰지 않아 빌드 실패 — Manager 의 변이 작성 오류). 둘째 판부터 Atoi 줄까지 함께 바꾼다.
    ("K9", "tool", EDGAR, ATOI + RET, ATOI.replace("n, err :=", "n, _ :=") + "\treturn n, true\n", T_SHAPE, "정수 범위 초과를 받음(문구가 cik differs 로 바뀜)"),
    ("K10", "tool", EDGAR, NOTOK, "\tgot, ok := parseEdgarFactsCIK(d.Cik)\n\tif false && !ok {\n", T_SHAPE, "모양 거절을 건너뜀"),
    ("K11", "tool", EDGAR, DIFF, "\tif false && got != cik {\n", T_SHAPE, "요청 CIK 와 비교하지 않음"),
    # K12 ~ K14 는 커밋 722e5ff0f 의 적대 리뷰가 「살아남는다」 고 짚은 변이 셋이다. 시험을 더한 뒤 목록에 넣었다(둘째 판부터).
    # K12 는 둘째 판에서 INVALID 였다(변이 글자가 앵커의 「got, ok :=」 줄까지 지워 빌드 실패 — Manager 의 변이 작성 오류). 셋째 판(K12 · K12c 만)에서 고쳐 다시 잼.
    ("K12", "tool", EDGAR, DECODE, "\t_ = dec.Decode(&d)\n\tgot, ok := parseEdgarFactsCIK(d.Cik)\n", T_DECODE, "본문 디코드 오류를 버림(형이 다른 사실 칸이 0 값으로 통과 — 리뷰 고칠 것 2)"),
    ("K13", "tool", EDGAR, RE, re('^([0-9]+|"[0-9]{1,10}")$'), T_SHAPE, "문자열 형을 10글자까지만 받음(리뷰 참고 4)"),
    ("K14", "tool", EDGAR, DIFF, "\tif int32(got) != int32(cik) {\n", T_SHAPE, "요청 CIK 와 32비트로 비교함(2^32 를 더한 값이 같아짐 — 리뷰 참고 4)"),
    # K15 는 둘째 커밋의 판 올림(2026-12-23b → 2026-12-25)을 되돌리는 변이다(앞 lot 의 N07 과 같은 꼴).
    ("K15", "tool", "rules_dump.go", 'const rulesMirrorEdition = "2026-12-25"', 'const rulesMirrorEdition = "2026-12-23b"', ["TestRulesPastEditionFilesKept"], "판 글자를 앞 판으로 되돌림"),
]
r4.M += [(m[0] + "c", "census-pass", *m[2:5], "", m[6] + " — census") for m in r4.M]

if __name__ == "__main__":
    r4.main()
