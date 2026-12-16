#!/usr/bin/env python3
# a233 r1f(규칙 거울 판 2026-12-14 → 2026-12-15) Manager 독립 변이 — 구현자 r1f_mutation 과 다른 축.
# 틀은 구현자 r1f_mutation/mutate.py 를 그대로 읽어 변이 목록(M)만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 ·
# 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT).
# 축: ① 지난 판 파일의 「값은 같고 바이트만 다름」 · 이름 바꿈 ② 판 글자를 다른 지난 판으로 · 파일 없이 올림 ③ 판 글자를 쓰는 자리마다 손으로 적은 글자
#     (옛 값 = 판을 올리기 전에는 안 보이던 것 · 새 값 = 값이 같은 변이) ④ 옛 Manager 변이의 새 꼴(r1m_mgr G13 → M9 · r1m2b_mgr K1 → M10)
#     ⑤ panic 으로만 죽던 옛 변이(r1p2 C01 · r1 G15)의 panic 없는 같은 뜻 꼴(M11 ~ M13) · 가드만 지운 꼴(M14 — 측정용).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1f_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
a = src.index("\nM = [\n")
b = src.index("\n]\n", a) + len("\n]\n")
assert src.count("\nM = [\n") == 1 and "def ops_check" in src[b:], "구현자 하네스 모양이 바뀜"

RD, RS = "rules_dump.go", "rules_stamp.go"
R14, R15 = "rules/rules-2026-12-14.json", "rules/rules-2026-12-15.json"
KEPT, DRIFT, STAMPF = "TestRulesPastEditionFilesKept", "TestRulesFileMatchesCode", "TestRulesStampMatchesMirrorFile"
PIN, CENSUS = "TestR1PinMirrorKeysReadNamedDeclarations", "TestRulesFileReadByTestsOnly"
CONST = 'const rulesMirrorEdition = "2026-12-15"'
GUARD = 'panic("a233: rules-dump: no field " + field)'
TAG = 'rulesJSONTag(Position{}, "EntryATR")'
NIL = "\tif s == nil {\n\t\treturn nil\n\t}\n\tswitch {\n\tcase s.Edition == \"\":"

MGR_M = [
    ("M1", [("sub", R14, '"판": "2026-12-14",', '"판":  "2026-12-14",')], [KEPT], "12-14 파일: 값은 같고 바이트만 다름(빈칸 하나)"),
    ("M2", [("new", R14, R14 + ".bak", '"2026-12-14"', '"2026-12-14"'), ("del", R14)], [KEPT], "12-14 파일 이름을 바꿈(.bak)"),
    ("M3", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-13"')], [KEPT, DRIFT], "판 글자를 다른 지난 판(12-13)으로"),
    ("M4", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-16"')], [KEPT, DRIFT], "판 글자만 올리고 새 파일을 안 만듦"),
    ("M6", [("sub", RS, "RulesStamp{Edition: rulesMirrorEdition,", 'RulesStamp{Edition: "2026-12-14",')], [STAMPF], "판 도장의 판 글자를 옛 판으로 손으로 적음(판을 올리기 전에는 값이 같아 안 보이던 것)"),
    ("M7", [("sub", RD, '{"판", rulesMirrorEdition},', '{"판", "2026-12-15"},')], [PIN], "거울 「판」 을 손으로 적음(값 같음)"),
    ("M8", [("sub", RD, '{"version", rulesMirrorEdition},', '{"version", "2026-12-14"},')], [DRIFT], "거울 version 을 옛 판으로 손으로 적음"),
    ("M9", [("sub", RS, "RulesStamp{Edition: rulesMirrorEdition,", 'RulesStamp{Edition: "2026-12-15",')], [CENSUS], "판 도장의 판 글자를 손으로 적음(값 같음 — r1m_mgr G13 의 새 꼴)"),
    ("M10", [("sub", R15, '      "chase": {\n        "ma_days": 60\n', '      "chase": {\n        "ma_days": 61\n')], [DRIFT], "지금 판 파일에서 추격 60일선 값만 61 로(r1m2b_mgr K1 의 새 꼴)"),
    ("M11", [("sub", RS, NIL, NIL.replace("return nil", 'return fmt.Errorf("a233: mutant")'))], [], "판 없는 옛 기록(nil)을 통과 대신 거절(r1p2 C01 의 panic 없는 꼴)"),
    ("M12", [("sub", RD, TAG, 'rulesJSONTag(Position{}, "EntryPrice")')], [DRIFT], "store_field 가 다른 있는 필드를 읽음(r1 G15 의 panic 없는 꼴)"),
    ("M13", [("sub", RD, GUARD, 'return ""'), ("sub", RD, TAG, 'rulesJSONTag(Position{}, "EntryAtr")')], [DRIFT], "없는 필드 + 멈춤 가드 지움 → 빈 store_field(r1 G15 를 가드 없이)"),
    ("M14", [("sub", RD, GUARD, 'return ""')], [], "멈춤 가드만 지움(없는 필드가 없으면 결과 같음 — 가드를 단언하는 시험이 있는지 측정)"),
]

exec(compile(src[:a] + "\nM = MGR_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1f_mgr_mut", "MGR_M": MGR_M})
