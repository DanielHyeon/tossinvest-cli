#!/usr/bin/env python3
# a233 p8 시험(TestR1PinStampShapeUSStages, D10 114 ③) 구현자 자기 변이 — Manager 변이 p8(US 체결 단계만 건너뜀)과 짝인 다른 단계:
#   q1 US 신호 단계만 판 모양 검사를 건너뜀.
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <워크트리 루트>
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + sys.argv[2:]
ns = {"__name__": "p8_self"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-p8self-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-p8self-mut-"
CHK = "\treturn checkRulesStamp(in.Rules, m, day, stage)\n"  # manager_mutate.py p8 과 같은 앵커
ns["M"] = [
    ("q1", "state.go", [(CHK, "\tif stage == stageSignals && m == MarketUS {\n\t\treturn nil\n\t}\n" + CHK)], "US 신호 단계만 판 모양 검사를 건너뜀"),
]
ns["main"]()
