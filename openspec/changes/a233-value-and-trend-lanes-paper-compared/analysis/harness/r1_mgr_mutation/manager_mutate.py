#!/usr/bin/env python3
# a233 R1(rules 거울 파일 + 표류 시험, 로트 1부 58d0291f7) Manager 독립 변이 — 구현자 목록(V · R · F · W · G · X 94개)과 다른 축:
# 「이 키가 어느 선언을 비추는가」 와 「손으로 적은 숫자 0」 을 파일 바이트가 그대로인 채로 어기는 꼴.
#   k1 laneB.tranches 가 maxLegs 대신 값이 같은 maxAveraging 을 읽음 · k2 laneB.min_upside 가 laneBBuy 대신 값이 같은 usBelow200Cap 을 읽음 ·
#   k3 laneB.averaging.trigger_atr_mult 가 avgATRMult 대신 값이 같은 volumeBreakout 을 읽음 ·
#   k4 값을 글자 수(json.Number("0.5"))로 직접 적음 · k5 값을 단위원 산술(1 ÷ (1 + 1))로 지어 적음(리터럴 없이 손 숫자).
# 다섯 다 다시 뽑은 거울의 바이트는 그대로다 — 표류 시험(바이트 비교)은 못 잡는 것이 정상이고, 다른 시험이 잡는지를 잰다.
# 2부(판 표기, 833a1bb22)용 — 구현자 목록(S · C · P · V · O · R · L 36개)과 다른 꼴:
#   p1 공급자가 실어 준 판이 있으면 Run 이 덮어쓰지 않음 · p2 SHA-256 을 끝 줄바꿈을 뺀 바이트로 계산(sha256sum 과 어긋남) ·
#   p3 체결 단계 입력은 판 모양 검사를 건너뜀 · p4 run 이 판 줄을 단계마다 냄(US 는 한 실행에 두 단계) ·
#   p5 리포트가 KR 단계의 판 모양만 검사 · p6 판 글자 32바이트도 거절(경계) · p7 SHA-256 이 64자보다 길어도 받음.
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1mgr-mut-"
TR = '{"tranches", maxLegs}'
UP = '{"min_upside", rulesNum(laneBBuy)}'
TG = '{"trigger_atr_mult", rulesNum(avgATRMult)}'
M = [
    ("k1", "rules_dump.go", [(TR, '{"tranches", maxAveraging}')], "laneB.tranches 가 값이 같은 다른 선언(maxAveraging)을 읽음 — 거울 바이트 그대로"),
    ("k2", "rules_dump.go", [(UP, '{"min_upside", rulesNum(usBelow200Cap)}')], "laneB.min_upside 가 값이 같은 다른 선언(usBelow200Cap)을 읽음 — 거울 바이트 그대로"),
    ("k3", "rules_dump.go", [(TG, '{"trigger_atr_mult", rulesNum(volumeBreakout)}')], "trigger_atr_mult 가 값이 같은 다른 선언(volumeBreakout)을 읽음 — 거울 바이트 그대로"),
    ("k4", "rules_dump.go", [(UP, '{"min_upside", json.Number("0.5")}')], "값을 글자 수로 직접 적음(손 숫자) — 거울 바이트 그대로"),
    ("k5", "rules_dump.go", [(UP, '{"min_upside", rulesNum(quo(rulesUnity, add(rulesUnity, rulesUnity)))}')], "값을 단위원 산술로 지어 적음(리터럴 없는 손 숫자) — 거울 바이트 그대로"),
]
STAMPSET = "\t\tin.Rules = &stamp // 공급자가 실어 준 값이 있어도 덮어씀 — 판은 이 자리 한 곳에서만 정함\n"
SUM = "\tsum := sha256.Sum256(b)\n\treturn RulesStamp{Edition: rulesMirrorEdition"
CHK = "\treturn checkRulesStamp(in.Rules, m, day, stage)\n"
OUT = "\t\tif i == 0 {\n\t\t\tfmt.Fprintf(stdout, \"run: 규칙 판 %s\\n\", stamp.label())\n\t\t}\n"
RCHK = "\t\t\tif err := checkRulesStamp(l.in.Rules, m, l.ref.day, l.ref.stage); err != nil {\n"
EMAX = "\tcase len(s.Edition) > rulesEditionMax:\n"
SLEN = "\tcase len(s.SHA256) != sha256.Size*2:\n"
M += [
    ("p1", "state.go", [(STAMPSET, "\t\tif in.Rules == nil {\n\t\t\tin.Rules = &stamp\n\t\t}\n")], "공급자가 실어 준 판이 있으면 Run 이 덮어쓰지 않음"),
    ("p2", "rules_stamp.go", [(SUM, SUM.replace("sha256.Sum256(b)", "sha256.Sum256(b[:len(b)-1])"))], "SHA-256 을 끝 줄바꿈을 뺀 바이트로 계산(파일의 sha256sum 과 어긋남)"),
    ("p3", "state.go", [(CHK, "\tif stage == StageFills {\n\t\treturn nil\n\t}\n" + CHK)], "체결 단계 입력은 판 모양 검사를 건너뜀"),
    # p4 는 첫 판에서 BUILD-FAIL(반복 변수 i 가 안 쓰임) — 반복문 머리도 같이 바꿔 다시 잼.
    ("p4", "run_cmd.go", [(OUT, "\t\tfmt.Fprintf(stdout, \"run: 규칙 판 %s\\n\", stamp.label())\n"), ("\tfor i, st := range stages {\n", "\tfor _, st := range stages {\n")], "run 이 판 줄을 단계마다 냄"),
    ("p5", "report.go", [(RCHK, RCHK.replace("if err := checkRulesStamp(l.in.Rules, m, l.ref.day, l.ref.stage); err != nil {", "if err := checkRulesStamp(l.in.Rules, m, l.ref.day, l.ref.stage); err != nil && m == MarketKR {"))], "리포트가 KR 단계의 판 모양만 검사(US 는 틀려도 줄에 실림)"),
    ("p6", "rules_stamp.go", [(EMAX, EMAX.replace("> rulesEditionMax", ">= rulesEditionMax"))], "판 글자 32바이트도 거절(경계)"),
    ("p7", "rules_stamp.go", [(SLEN, SLEN.replace("!= sha256.Size*2", "< sha256.Size*2"))], "SHA-256 이 64자보다 길어도 받음"),
]
# 3부(시험 전용 커밋) 뒤 Manager 둘째 판 — 구현자에게 알리지 않은 꼴(알려 준 k1~k3 · p3 · p5 · R10 · S08 과 다른 자리):
#   n1 max_tranches 가 maxLegs 를 읽음 · n2 ma60_exit_volume_mult 가 avgATRMult 를 읽음 · n3 rulesCurrent 의 usBelow200 이 laneBBuy 를 읽음(now 필드 경유) ·
#   n6 target_partial 이 laneBBuy 를 읽음 · n7 step_atr_mult 가 rulesUnity 를 읽음 ·
#   m1 checkBuyFields 의 leg 상한이 maxAveraging · m2 절반 매도 나눗수 자리가 targetATRMult · m3 사다리 간격 자리가 rulesUnity(셋 다 값 같음 — 행동 불변) ·
#   p8 US 체결 단계만 판 모양 검사를 건너뜀 · p9 리포트가 체결 단계의 판 모양은 안 봄.
M += [
    ("n1", "rules_dump.go", [('{"max_tranches", maxAveraging}', '{"max_tranches", maxLegs}')], "max_tranches 가 값이 같은 maxLegs 를 읽음"),
    ("n2", "rules_dump.go", [('{"ma60_exit_volume_mult", rulesNum(volumeBreakout)}', '{"ma60_exit_volume_mult", rulesNum(avgATRMult)}')], "ma60_exit_volume_mult 가 값이 같은 avgATRMult 를 읽음"),
    ("n3", "rules_dump.go", [("usBelow200:  rulesNum(usBelow200Cap),", "usBelow200:  rulesNum(laneBBuy),")], "rulesCurrent 의 usBelow200 이 값이 같은 laneBBuy 를 읽음(now 필드 경유)"),
    ("n6", "rules_dump.go", [('{"target_partial", rulesNum(new(big.Rat).Inv(halfQtyDivisor))}', '{"target_partial", rulesNum(laneBBuy)}')], "target_partial 이 값이 같은 laneBBuy 를 읽음"),
    ("n7", "rules_dump.go", [('{"step_atr_mult", rulesNum(ladderStepATRMult)}', '{"step_atr_mult", rulesNum(rulesUnity)}')], "step_atr_mult 가 값이 같은 rulesUnity 를 읽음"),
    ("m1", "account.go", [("leg > maxLegs ||", "leg > maxAveraging ||")], "checkBuyFields 의 leg 상한이 값이 같은 maxAveraging"),
    ("m2", "account.go", [("floorTo(quo(qty, halfQtyDivisor), unit)", "floorTo(quo(qty, targetATRMult), unit)")], "절반 매도 나눗수 자리가 값이 같은 targetATRMult"),
    ("m3", "account.go", [("mul(mul(atr, ladderStepATRMult), big.NewRat", "mul(mul(atr, rulesUnity), big.NewRat")], "사다리 간격 자리가 값이 같은 rulesUnity"),
    ("p8", "state.go", [(CHK, "\tif stage == StageFills && m == MarketUS {\n\t\treturn nil\n\t}\n" + CHK)], "US 체결 단계만 판 모양 검사를 건너뜀"),
    ("p9", "report.go", [(RCHK, RCHK.replace("err != nil {", "err != nil && l.ref.stage != StageFills {"))], "리포트가 체결 단계의 판 모양은 안 봄"),
]
ns["M"] = M
if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(ROOT, "tools/a233-lane-paper-compare", f), encoding="utf-8").read()
        for a, b in reps:
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
