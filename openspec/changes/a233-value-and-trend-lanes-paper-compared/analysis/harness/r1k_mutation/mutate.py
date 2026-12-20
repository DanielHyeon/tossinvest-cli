#!/usr/bin/env python3
# a233 r1k(규칙 거울 판 2026-12-15 → 2026-12-20, 사람 결정 D10 111 (ㅂ) · D10 132 (아)) 구현자 변이 — 옛 판 글자 2026-12-15 에 앵커가 걸려
# 미적용(NOT_APPLIED)이 되거나, 앵커는 맞지만 「지금 판」 을 가리키던 뜻이 판을 올려 「지난 판」 으로 바뀐 기존 변이의 새 판 글자 꼴 +
# 이 로트가 더한 표 한 줄(rulesPastEditions 의 12-15)의 판별력.
# 틀은 r1f_mgr_mutation 과 같음: 구현자 r1f_mutation/mutate.py 를 그대로 읽어 변이 목록(M)만 바꿔 끼움(사본에서만 변이 · 무변이 대조군 앞뒤 ·
# 앵커 1회 일치 · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT).
# 판별 전용 go 캐시 · 디스크 기록은 r1k_mutation/run.py 가 감쌈(이 파일은 r1f 틀 그대로).
# 실행: python3 -I r1k_mutation/run.py <워크트리 루트> r1k_mutation/mutate.py [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1f_mutation/mutate.py")
src = open(IMPL, encoding="utf-8").read()
a = src.index("\nM = [\n")
b = src.index("\n]\n", a) + len("\n]\n")
assert src.count("\nM = [\n") == 1 and "def ops_check" in src[b:], "구현자 하네스 모양이 바뀜"
assert src.count("a233-r1f-mut-") == 2, "사본 접두 모양이 바뀜"
src = src.replace("a233-r1f-mut-", "a233-r1k-mut-")

RD, RS, ET = "rules_dump.go", "rules_stamp.go", "r1f_editions_test.go"
R15, R20, R21 = "rules/rules-2026-12-15.json", "rules/rules-2026-12-20.json", "rules/rules-2026-12-21.json"
KEPT, DRIFT, STAMPF = "TestRulesPastEditionFilesKept", "TestRulesFileMatchesCode", "TestRulesStampMatchesMirrorFile"
PIN, CENSUS = "TestR1PinMirrorKeysReadNamedDeclarations", "TestRulesFileReadByTestsOnly"
CONST = 'const rulesMirrorEdition = "2026-12-20"'
PAST15 = '\t"2026-12-15": "d42dbbc5b5724afb5a90394e4cee3a0a1b5dcb19f203037b681fa8410bcb2b52", // r1k(판 올림 2026-12-15 → 2026-12-20)에서 더함\n'

K_M = [
    # ① 옛 판 글자 앵커라 미적용이 된 변이의 새 꼴
    ("N1", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-15"')], [KEPT, DRIFT], "판 글자를 바로 앞 판으로 되돌림(r1f E1 · r1m R6 의 새 꼴)"),
    ("N3", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-21"'), ("new", R20, R21, '"2026-12-20"', '"2026-12-21"')], [KEPT],
     "판을 다시 올리고(12-21 · 새 파일은 코드와 같은 바이트) 앞 판 12-20 을 rulesPastEditions 에 안 더함(r1f E7 의 새 꼴)"),
    ("N5", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-13"')], [KEPT, DRIFT], "판 글자를 다른 지난 판(12-13)으로(r1f_mgr M3 의 새 꼴)"),
    ("N6", [("sub", RD, CONST, 'const rulesMirrorEdition = "2026-12-21"')], [KEPT, DRIFT], "판 글자만 올리고 새 파일을 안 만듦(r1f_mgr M4 의 새 꼴)"),
    # ② 앵커는 맞지만 「지금 판」 의 뜻이 「지난 판」 으로 바뀐 변이의 새 꼴
    ("N2", [("new", R20, R21, '"2026-12-20"', '"2026-12-20"')], [KEPT], "rules/ 에 판 표에 없는 파일 하나 더함(지금 판 사본 — r1f E6 의 새 꼴)"),
    ("N4", [("del", R20)], [KEPT, DRIFT, STAMPF], "지금 판 파일 지움(r1f E8 의 새 꼴 — 옛 꼴은 이제 지난 판 12-15 를 지움)"),
    ("N7", [("sub", RD, '{"판", rulesMirrorEdition},', '{"판", "2026-12-20"},')], [PIN], "거울 「판」 을 손으로 적음(값 같음 — r1f_mgr M7 의 새 꼴)"),
    ("N8", [("sub", RS, "RulesStamp{Edition: rulesMirrorEdition,", 'RulesStamp{Edition: "2026-12-20",')], [CENSUS], "판 도장의 판 글자를 손으로 적음(값 같음 — r1f_mgr M9 의 새 꼴)"),
    ("N9", [("sub", R20, '      "chase": {\n        "ma_days": 60\n', '      "chase": {\n        "ma_days": 61\n')], [DRIFT], "지금 판 파일에서 추격 60일선 값만 61 로(r1f_mgr M10 의 새 꼴)"),
    # ③ 이 로트가 더한 표 한 줄(12-15)
    ("N10", [("sub", ET, PAST15, "")], [KEPT], "rulesPastEditions 에서 12-15 줄을 뺌(판을 올리고 앞 판을 안 더한 것)"),
    ("N11", [("sub", R15, '"판": "2026-12-15",', '"판":  "2026-12-15",')], [KEPT], "12-15 파일: 값은 같고 바이트만 다름(빈칸 하나)"),
    ("N12", [("del", R15)], [KEPT], "12-15(지난 판) 파일 지움"),
    ("N13", [("sub", R15, '"판": "2026-12-15",\n  "version": "2026-12-15",', '"판": "2026-12-20",\n  "version": "2026-12-20",')], [KEPT],
     "12-15 파일을 지금 판 바이트로 덮어씀(제자리 고침 — 판 줄 둘)"),
    # ④ 판 도장 변이 가운데 앵커가 시작 커밋(2f9927e29)에서 이미 안 맞는 것의 새 꼴 — 판 글자 때문이 아니라 r1i 가 그 코드를 옮겨서(r1p2 S06 · V01 · V02)
    ("S06n", [("sub", "state.go", "\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n\t// 진입 조건", "\tstamp, _ := stageRulesStamp()\n\t// 진입 조건")],
     ["TestRulesStampErrorWritesNothing"], "Run 이 판 오류를 삼킴(r1p2 S06 의 새 꼴 — state.go 의 앵커 뒤 줄이 r1i 진입 조건으로 바뀜)"),
    ("V01n", [("sub", "verify_gate.go", "reason, tail := stateMismatch, rulesStampNote(stored[0])", 'reason, tail := stateMismatch, ""')],
     ["TestRulesStampVerifyNote"], "검증 덧붙임 삭제 — 바이트 다름(r1p2 V01 의 새 꼴 — verify.go → verify_gate.go)"),
    ("V02n", [("sub", "verify_gate.go", "err, rulesStampNote(stored[0]))", 'err, "")')],
     ["TestRulesStampVerifyNote"], "검증 덧붙임 삭제 — 다시 계산 실패(r1p2 V02 의 새 꼴 — verify.go → verify_gate.go)"),
    # ⑤ r1p3 O01 의 컴파일되는 새 꼴(마무리 로트에서 더함) — 옛 꼴은 판 만들기 넉 줄을 지우고 클라이언트 연 뒤에 넣는데, r1i 뒤로 그 사이의
    # verifyState(state, &stamp) 가 stamp 를 먼저 읽어 이름이 시험 파일의 함수 stamp 로 풀려 빌드 실패. 새 꼴은 그 자리에 빈 판 변수만 두고
    # (verifyState 의 cur 는 갈린 단계의 사유 분류에만 쓰임) 판 만들기 · 오류 검사를 공식 클라이언트를 연 뒤로 옮김.
    ("O01n", [("sub", "run_cmd.go", "\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n", "\tvar stamp RulesStamp\n"),
              ("sub", "run_cmd.go", "\ta := newOfficialAdapter(r, maxCalls)\n",
               "\ta := newOfficialAdapter(r, maxCalls)\n\tstamp, err = stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n")],
     ["TestR1PinRunStampErrorStopsBeforeClients"], "판 만들기를 공식 클라이언트 · 공시 세션을 연 뒤로 옮김(r1p3 O01 의 컴파일되는 새 꼴)"),
]

exec(compile(src[:a] + "\nM = K_M\n" + src[b:], IMPL, "exec"), {"__name__": "r1k_mut", "K_M": K_M})
