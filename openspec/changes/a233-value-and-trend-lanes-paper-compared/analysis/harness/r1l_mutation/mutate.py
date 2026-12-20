#!/usr/bin/env python3
# a233 r1l(거울 키 여섯 더함 · 판 2026-12-20 → 2026-12-20b, 사람 결정 D10 142) 구현자 변이.
#   ① 새 키 여섯의 판별력(L01 ~ L29) — 값이 같은 다른 선언 · 구멍 상수 맞바꿈 · 단위 · 사다리 순서 · 키 빠짐 · 오타 · 묶음 자리 · kind ·
#     새 판 파일 값 한 글자 · r1MirrorRefs / rulesNewLeaves 의 새 줄 지움 · 생산 선언 값 바꿈 · 손 숫자.
#   ② 판 글자 꼴 다시(r1k_mutation 의 N1 ~ N13 · S06n · V01n · V02n · O01n 을 지금 판 2026-12-20b · 바로 앞 판 2026-12-20 으로 옮김 — id 끝 「l」).
# 틀은 r1k_mutation 과 같음: 구현자 r1f_mutation/mutate.py 를 그대로 읽어 변이 목록(M)만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT).
# 판별 전용 go 캐시 · 디스크 기록은 r1k_mutation/run.py 가 감쌈.
# 실행: python3 -I r1k_mutation/run.py <워크트리 루트> r1l_mutation/mutate.py [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1f_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
assert src.count("a233-r1f-mut-") == 2, "사본 접두 모양이 바뀜"
# 접두 바꾸기를 자르는 자리를 구하기 전에 함(r1k Manager 하네스의 SyntaxError 교훈 — review §74).
src = src.replace("a233-r1f-mut-", "a233-r1l-mut-")
a = src.index("\nM = [\n")
b = src.index("\n]\n", a) + len("\n]\n")
assert src.count("\nM = [\n") == 1 and "def ops_check" in src[b:], "구현자 하네스 모양이 바뀜"

PKG = os.path.join(ROOT, "tools/a233-lane-paper-compare")
RD, RS, ET, PIN_T, DT = "rules_dump.go", "rules_stamp.go", "r1f_editions_test.go", "r1_pin_test.go", "rules_dump_test.go"
RIG, WC = "regime_index_guard.go", "window_check.go"
R20, RB, RC = "rules/rules-2026-12-20.json", "rules/rules-2026-12-20b.json", "rules/rules-2026-12-20c.json"
KEPT, DRIFT, STAMPF = "TestRulesPastEditionFilesKept", "TestRulesFileMatchesCode", "TestRulesStampMatchesMirrorFile"
PIN, CENSUS, K1209, LIT = "TestR1PinMirrorKeysReadNamedDeclarations", "TestRulesFileReadByTestsOnly", "TestRulesFileKeysMatch1209", "TestRulesDumpHasNoRuleLiterals"
GAP, WHOLE = "TestR1lMirrorGapNumbers", "TestR1lWindowTimeLimitWholeSeconds"
CONST = 'const rulesMirrorEdition = "2026-12-20b"'
PAST20 = '\t"2026-12-20": "f280bc9d4fb2dc3e839e47df18219b421d3367f1a8818887f917777acc47e00d", // r1l(판 올림 2026-12-20 → 2026-12-20b)에서 더함\n'

rd_src = open(os.path.join(PKG, RD), encoding="utf-8").read()


def block(start, end_after):
    # 원본 rules_dump.go 에서 start 로 시작해 end_after 로 끝나는 첫 덩어리(정확히 한 번 있어야 함) — 여러 줄 앵커를 손으로 옮겨 적지 않게.
    i = rd_src.index(start)
    j = rd_src.index(end_after, i) + len(end_after)
    assert rd_src.count(rd_src[i:j]) == 1, start
    return rd_src[i:j]


WINDOW = block("\t\t\t\t// 60초는 매수 비율", '로 남음"},\n\t\t\t\t}},\n')
GAPS = block("\t\t\t\t// 12-15 판 뒤 생긴", "\t\t\t\t}},\n")
KIND = block('\t\t\t\t\t{"kind", ', '로 남음"},\n')
LANEA_RULE = '\t\t\t{"laneA", rulesObj{\n\t\t\t\t{"pass_score", laneAPass},\n'
assert rd_src.count(LANEA_RULE) == 1

L_M = [
    # ① 새 키 — 값이 같은 다른 선언(거울 바이트 같음 → 키 ↔ 선언 표만 잡을 수 있음)
    ("L01", [("sub", RD, '{"cap_ladder", rulesNumList(gapCapLadder)},',
              '{"cap_ladder", []json.Number{json.Number(regimeCaps[RegimeOffense]), json.Number(regimeCaps[RegimeNeutral]), json.Number(regimeCaps[RegimeDefense])}},')],
     [PIN], "cap_ladder 가 값이 같은 regimeCaps(v4 §1 국면 상한)를 읽음"),
    ("L02", [("sub", RD, '{"normal_max", indexGapNormalMax},', '{"normal_max", regimeStaleTradingDays},')], [PIN],
     "normal_max 가 값이 같은 regimeStaleTradingDays(2)를 읽음"),
    ("L03", [("sub", RD, '{"recent_limit", indexRecentGapLimit},', '{"recent_limit", maxLegs},')], [PIN],
     "recent_limit 가 값이 같은 maxLegs(3)를 읽음"),
    ("L04", [("sub", RD, '{"time_limit_seconds", int64(windowTimeLimit / time.Second)},', '{"time_limit_seconds", priorHighBars},')], [PIN],
     "time_limit_seconds 가 값이 같은 priorHighBars(60)를 읽음"),
    # 구멍 상수 셋 서로 맞바꿈(값 다름)
    ("L05", [("sub", RD, '{"normal_max", indexGapNormalMax},', '{"normal_max", indexRecentGapLimit},'),
             ("sub", RD, '{"recent_limit", indexRecentGapLimit},', '{"recent_limit", indexGapNormalMax},')], [PIN, GAP, DRIFT],
     "normal_max ↔ recent_limit 맞바꿈"),
    ("L06", [("sub", RD, '{"downgrade_max", indexGapDowngradeMax},', '{"downgrade_max", indexGapNormalMax},')], [PIN, GAP, DRIFT],
     "downgrade_max 가 indexGapNormalMax 를 읽음"),
    ("L07", [("sub", RD, '{"recent_limit", indexRecentGapLimit},', '{"recent_limit", indexGapDowngradeMax},')], [PIN, GAP, DRIFT],
     "recent_limit 가 indexGapDowngradeMax 를 읽음"),
    # 단위
    ("L08", [("sub", RD, "int64(windowTimeLimit / time.Second)", "int64(windowTimeLimit / time.Millisecond)")], [GAP, DRIFT], "time_limit_seconds 를 밀리초로(60000)"),
    ("L09", [("sub", RD, "int64(windowTimeLimit / time.Second)", "int64(windowTimeLimit / time.Minute)")], [GAP, DRIFT], "time_limit_seconds 를 분으로(1)"),
    # 사다리
    ("L10", [("sub", RD, "\t\tout = append(out, json.Number(s))\n", "\t\tout = append([]json.Number{json.Number(s)}, out...)\n")], [GAP, DRIFT],
     "사다리 순서 뒤집기(rulesNumList 가 앞에 붙임)"),
    ("L11", [("sub", RD, '{"cap_ladder", rulesNumList(gapCapLadder)},', '{"cap_ladder", gapCapLadder},')], [PIN, GAP, DRIFT],
     "사다리를 수가 아닌 글자 목록으로(\"0.9\" …)"),
    ("L12", [("sub", RD, "\tfor _, s := range ss {\n\t\tout = append(out, json.Number(s))\n\t}\n",
              "\tfor _, s := range ss[1:] {\n\t\tout = append(out, json.Number(s))\n\t}\n")], [GAP, DRIFT], "사다리 첫 칸 빠뜨림"),
    # 키 빠짐 · 오타 · 자리
    ("L13", [("sub", RD, '\t\t\t\t\t{"recent_limit", indexRecentGapLimit},\n', "")], [PIN, GAP, DRIFT, K1209], "recent_limit 키 빠뜨림"),
    ("L14", [("sub", RD, '{"downgrade_max", indexGapDowngradeMax},', '{"downgrad_max", indexGapDowngradeMax},')], [PIN, GAP, DRIFT, K1209],
     "키 이름 오타(downgrad_max)"),
    ("L15", [("sub", RD, WINDOW, ""), ("sub", RD, LANEA_RULE, WINDOW.replace("\n\t\t\t\t", "\n\t\t\t").replace("\t\t\t\t// 60초", "\t\t\t// 60초", 1) + LANEA_RULE)],
     [PIN, GAP, DRIFT, K1209], "window_check 묶음을 rule.regime 밖(rule 바로 아래)에 둠"),
    ("L16", [("sub", RD, GAPS, ""), ("sub", RD, WINDOW, WINDOW + GAPS)], [GAP, DRIFT], "index_bar_gaps ↔ window_check 순서 바꿈"),
    # kind
    ("L17", [("sub", RD, KIND, '\t\t\t\t\t{"kind", ""},\n')], [PIN, GAP, DRIFT], "kind 를 빈 글자로"),
    ("L18", [("sub", RD, '" +\n\t\t\t\t\t\tReasonIndexWindowUnverified + " 로 남음"', 'index_window_unverified 로 남음"')], [PIN],
     "kind 의 사유 글자를 선언 대신 손으로 적음(바이트 같음)"),
    ("L19", [("sub", RD, "\"실행 시간 상한 — ", "\"60초 실행 시간 상한 — ")], [LIT, GAP, DRIFT], "kind 에 손 숫자(60초)"),
    # 손 숫자
    ("L20", [("sub", RD, '{"normal_max", indexGapNormalMax},', '{"normal_max", 2},')], [LIT, PIN], "normal_max 를 손 숫자 2 로(바이트 같음)"),
    ("L21", [("sub", RD, '{"cap_ladder", rulesNumList(gapCapLadder)},', '{"cap_ladder", rulesNumList([]string{"0.9", "0.7", "0.5"})},')], [LIT, PIN],
     "사다리를 손 글자로(바이트 같음)"),
    # 새 판 파일 값 한 글자
    ("L22", [("sub", RB, '"normal_max": 2,', '"normal_max": 3,')], [DRIFT, GAP, STAMPF], "새 판 파일에서 normal_max 2 → 3"),
    ("L23", [("sub", RB, '"time_limit_seconds": 60,', '"time_limit_seconds": 61,')], [DRIFT, GAP, STAMPF], "새 판 파일에서 time_limit_seconds 60 → 61"),
    # 표류 감지 표의 새 줄 지움
    ("L24", [("sub", PIN_T, '\t"rule.regime.index_bar_gaps.normal_max":       {"indexGapNormalMax"},\n', "")], [PIN], "r1MirrorRefs 에서 normal_max 줄 지움"),
    ("L25", [("sub", PIN_T, '\t"rule.regime.window_check.kind":               {"ReasonIndexWindowUnverified"},\n', "")], [PIN], "r1MirrorRefs 에서 kind 줄 지움"),
    ("L26", [("sub", DT, ' "rule.regime.window_check.kind",\n', "\n")], [K1209], "rulesNewLeaves 에서 kind 줄 지움"),
    # 생산 선언 값 바꿈(거울 표류 · 손 기대값 시험 + 판정 시험이 잡는지 둘 다 적음)
    ("L27", [("sub", RIG, "\tindexGapNormalMax    = 2\n", "\tindexGapNormalMax    = 3\n")], [DRIFT, GAP], "생산 indexGapNormalMax 2 → 3"),
    ("L28", [("sub", RIG, 'var gapCapLadder = []string{"0.9", "0.7", "0.5"}', 'var gapCapLadder = []string{"0.9", "0.6", "0.5"}')], [DRIFT, GAP],
     "생산 gapCapLadder 가운데 칸 0.7 → 0.6"),
    ("L29", [("sub", WC, "const windowTimeLimit = 60 * time.Second", "const windowTimeLimit = 61 * time.Second")], [DRIFT, GAP], "생산 windowTimeLimit 60 → 61초"),
    ("L30", [("sub", WC, "const windowTimeLimit = 60 * time.Second", "const windowTimeLimit = 60500 * time.Millisecond")], [WHOLE],
     "생산 windowTimeLimit 60.5초(거울은 60 으로 잘려 표류 시험이 못 봄)"),
    # ② 판 글자 꼴 다시(지금 판 2026-12-20b · 바로 앞 판 2026-12-20)
    ("N1l", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-20"')], [KEPT, DRIFT], "판 글자를 바로 앞 판으로 되돌림(r1k N1 의 새 꼴)"),
    ("N3l", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-20c"'), ("new", RB, RC, '"2026-12-20b"', '"2026-12-20c"')], [KEPT],
     "판을 다시 올리고(12-20c · 새 파일은 코드와 같은 바이트) 앞 판 12-20b 를 rulesPastEditions 에 안 더함(r1k N3 의 새 꼴)"),
    ("N5l", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-13"')], [KEPT, DRIFT], "판 글자를 다른 지난 판(12-13)으로(r1k N5 의 새 꼴)"),
    ("N6l", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-20c"')], [KEPT, DRIFT], "판 글자만 올리고 새 파일을 안 만듦(r1k N6 의 새 꼴)"),
    ("N2l", [("new", RB, RC, '"2026-12-20b"', '"2026-12-20b"')], [KEPT], "rules/ 에 판 표에 없는 파일 하나 더함(지금 판 사본 — r1k N2 의 새 꼴)"),
    ("N4l", [("del", RB)], [KEPT, DRIFT, STAMPF], "지금 판 파일 지움(r1k N4 의 새 꼴)"),
    ("N7l", [("sub", RD, '{"판", rulesMirrorEdition},', '{"판", "2026-12-20b"},')], [PIN], "거울 「판」 을 손으로 적음(값 같음 — r1k N7 의 새 꼴)"),
    ("N8l", [("sub", RS, "RulesStamp{Edition: rulesMirrorEdition,", 'RulesStamp{Edition: "2026-12-20b",')], [CENSUS], "판 도장의 판 글자를 손으로 적음(값 같음 — r1k N8 의 새 꼴)"),
    ("N9l", [("sub", RB, '      "chase": {\n        "ma_days": 60\n', '      "chase": {\n        "ma_days": 61\n')], [DRIFT], "지금 판 파일에서 추격 60일선 값만 61 로(r1k N9 의 새 꼴)"),
    ("N10l", [("sub", ET, PAST20, "")], [KEPT], "rulesPastEditions 에서 12-20 줄을 뺌(판을 올리고 앞 판을 안 더한 것 — r1k N10 의 새 꼴)"),
    ("N11l", [("sub", R20, '"판": "2026-12-20",', '"판":  "2026-12-20",')], [KEPT], "12-20 파일: 값은 같고 바이트만 다름(빈칸 하나 — r1k N11 의 새 꼴)"),
    ("N12l", [("del", R20)], [KEPT], "12-20(지난 판) 파일 지움(r1k N12 의 새 꼴)"),
    ("N13l", [("sub", R20, '"판": "2026-12-20",\n  "version": "2026-12-20",', '"판": "2026-12-20b",\n  "version": "2026-12-20b",')], [KEPT],
     "12-20 파일의 판 줄 둘을 지금 판 글자로 덮어씀(제자리 고침 — r1k N13 의 새 꼴)"),
    # r1k 의 판 도장 배관 꼴 그대로(판 글자와 무관 — 배관 파일 토큰이 같으므로 결과가 같아야 함)
    ("S06n", [("sub", "state.go", "\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n\t// 진입 조건", "\tstamp, _ := stageRulesStamp()\n\t// 진입 조건")],
     ["TestRulesStampErrorWritesNothing"], "Run 이 판 오류를 삼킴(r1k S06n 그대로)"),
    ("V01n", [("sub", "verify_gate.go", "reason, tail := stateMismatch, rulesStampNote(stored[0])", 'reason, tail := stateMismatch, ""')],
     ["TestRulesStampVerifyNote"], "검증 덧붙임 삭제 — 바이트 다름(r1k V01n 그대로)"),
    ("V02n", [("sub", "verify_gate.go", "err, rulesStampNote(stored[0]))", 'err, "")')],
     ["TestRulesStampVerifyNote"], "검증 덧붙임 삭제 — 다시 계산 실패(r1k V02n 그대로)"),
    ("O01n", [("sub", "run_cmd.go", "\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n", "\tvar stamp RulesStamp\n"),
              ("sub", "run_cmd.go", "\ta := newOfficialAdapter(r, maxCalls)\n",
               "\ta := newOfficialAdapter(r, maxCalls)\n\tstamp, err = stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n")],
     ["TestR1PinRunStampErrorStopsBeforeClients"], "판 만들기를 공식 클라이언트 · 공시 세션을 연 뒤로 옮김(r1k O01n 그대로)"),
]
assert len({m[0] for m in L_M}) == len(L_M), "변이 id 겹침"

exec(compile(src[:a] + "\nM = L_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1l_mut", "L_M": L_M})
