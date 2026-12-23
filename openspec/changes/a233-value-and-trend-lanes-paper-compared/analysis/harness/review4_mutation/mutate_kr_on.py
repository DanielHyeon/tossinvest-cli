#!/usr/bin/env python3
"""KR 켜기(assemble_laneb.go laneABDisc.Lanes · run_cmd.go 의 문 — tasks 5.2, design D10 169)의 변이 목록.

쓰는 법: python3 -I mutate_kr_on.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
K1 ~ K3 은 시험을 쓰기 전에 정한 목록이다(design D10 169 「변이 목록」). 앵커와 변이 글자는 구현 뒤에 적었다.
변이마다 도구 시험 전체를 돌리고(좁히지 않음), 틀의 대조군이 앞뒤로 TestA166WiringCensus 도 돌린다.
변이마다의 census 는 같은 변이를 종류만 census-pass 로 다시 실은 K1c ~ K3c 가 잰다 — 이 줄들은 census 가 고정한 모양이 아니므로 통과가 기대다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

LANEB, RUNC = "assemble_laneb.go", "run_cmd.go"
T_ON = ["TestRunKRProductionAssemblerPassesGate"]
T_GATE = ["TestRunRefusesWithoutDisclosureAssembler"]

LANES = "func (laneABDisc) Lanes() (bool, bool) { return true, true }\n"
GATE = "\tif la, lb := runDeps.disc.Lanes(); !la || m == MarketKR && !lb {\n"

r4.M = [
    ("K1", "tool", LANEB, LANES, LANES.replace("true, true", "true, false"), T_ON, "KR 을 다시 끔(Lanes 를 (true, false) 로)"),
    ("K2", "tool", RUNC, GATE, GATE.replace(" || m == MarketKR && !lb", ""), T_GATE, "문에서 KR 의 레인 B 요구를 뺌"),
    ("K3", "tool", RUNC, GATE, GATE.replace("m == MarketKR && !lb", "!lb"), T_GATE, "문이 시장을 가르지 않고 레인 B 를 요구함(US 도 거부)"),
]
r4.M += [(m[0] + "c", "census-pass", *m[2:5], "", m[6] + " — census") for m in r4.M]

if __name__ == "__main__":
    r4.main()
