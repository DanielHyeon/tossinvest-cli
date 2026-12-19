#!/usr/bin/env python3
# a233 r1j2(리포트 문구 둘 — design D10 141 (가) · (나)) 구현자 변이.
# 틀은 r1j 구현자 하네스 r1j_mutation/mutate.py 를 그대로 읽어 씀(r1j 가 r1i 하네스를 읽어 목록만 바꿔 끼운 것과 같은 손짓) — 사본에서만 변이 ·
# 무변이 대조군 앞뒤 GREEN · 앵커 정확히 한 번(아니면 NOT_APPLIED) · 원본 sha256 불변 · 메모리 상한 6G · need 를 다 잡고 panic 이 없을 때만 CAUGHT ·
# 디스크 문턱(20개 이상이면 여유 20 GB 미만에서 시작 거절 · 시작 / 10개마다 / 끝 / 최솟값 DISK 줄 · 바닥 2 GB) · 판별 전용 go 캐시 — 전부 r1i 하네스 그대로(빼거나 낮추지 않음).
# 바꾸는 것: 사본 접두(a233-r1j2-mut-), 변이 목록 = r1j 변이 가운데 regime_cap.go 또는 report_r1j.go 를 건드리는 것 전부
#   (r1j2 수리로 앵커가 옮겨진 J14 · J15 는 같은 뜻으로 옮기고 id 에 「p」 — 아래 PORT2) + r1j2 새 갈래 K(K01 ~ K08)
#   + Manager 독립 변이 생존 셋을 닫는 MQ02 · MQ08 · MQ17 과 확인용 MQ24(Manager 지시 2026-12-19 — 「생존한 변이도 시험 보강」).
#   나머지 r1j 변이는 그 파일의 토큰 해시가 20ba80eec 와 같아 다시 돌리지 않음(analysis/measurements/r1j2-token-hash.txt).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 지어낸 입력 · 저장소 파일만 씀)
import os, sys

ROOT = os.path.abspath(sys.argv[1])
IMPL = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1j_mutation/mutate.py")
r1j = open(IMPL, encoding="utf-8").read()
EXEC = "\nexec(compile(src[:cut] + R1J + src[cut:], IMPL, \"exec\"), {\"__name__\": \"r1j_mut\", \"NEW_GUARD\": NEW_GUARD})\n"
assert r1j.count(EXEC) == 1 and r1j.endswith(EXEC), "r1j 하네스 모양이 바뀜"
# r1j 하네스의 앞부분(r1i 하네스 읽기 · 앵커 상수 · R1J 목록 글자)만 돌려 src · cut · R1J · NEW_GUARD 를 얻음 — 마지막 exec(본 실행)는 돌리지 않음.
pre = {"__name__": "r1j2_pre"}
exec(compile(r1j[: -len(EXEC)], IMPL, "exec"), pre)
src, cut, R1J, NEW_GUARD = pre["src"], pre["cut"], pre["R1J"], pre["NEW_GUARD"]
assert src.count("a233-r1j-mut-") == 2 and "DISK_MIN_GB = 20.0" in src and "DISK_FLOOR_GB = 2.0" in src and "GC_BASE" in src, "안전 장치가 r1j 틀에 없음 — 멈춤"
# 접두 바꾸기는 cut 으로 자른 뒤에 함(바꾸면 글자 수가 달라져 cut 위치가 어긋남).
head, tail = src[:cut].replace("a233-r1j-mut-", "a233-r1j2-mut-"), src[cut:].replace("a233-r1j-mut-", "a233-r1j2-mut-")
assert (head + tail).count("a233-r1j2-mut-") == 2

R1J2 = r'''
# ---- r1j2: 목록을 두 파일(regime_cap.go · report_r1j.go)을 건드리는 r1j 변이로 좁히고, 수리로 옮겨진 앵커를 같은 뜻으로 옮김(PORT2 — id 에 「p」).
TOUCH = {RCAP, RJ}
RCC_CMP2 = "if low := gapCapDown(capRatio); low.Cmp(capRatio) < 0 && b.exposure.Cmp(mul(low, b.equity)) > 0 {"
PORT2 = {
    "J14": ("J14p", [(RCAP, RCC_CMP2, "if low := gapCapDown(capRatio); low.Cmp(capRatio) < 0 && b.exposure.Cmp(mul(capRatio, b.equity)) > 0 && low != nil {")],
            [NOTWORSE, HELD], "보유 초과 비교를 하향 전 상한으로"),
    "J15": ("J15p", [(RCAP, RCC_CMP2, RCC_CMP2.replace(") > 0 {", ") >= 0 {"))], [HELD], "보유 초과 > ↔ >=(같으면 적음)"),
}
M = [PORT2.get(m[0], m) for m in M if any(f in TOUCH for f, _, _ in m[1])]
R1J_KEPT = [m[0] for m in M]

# ---- r1j2 새 갈래 K(need 는 글자를 단언하는 시험)
GL_OVR = ("\t\tif regimeUnjudged(g.Code) {\n"
          "\t\t\t// 그 단계가 판정 불가면 실제는 새 매수 0 — k 등급 문장 대신 사유 글자를 적음(r1j2 — D10 141 (나), k ≥ 10 도 index_gaps_over_limit 로 이 꼴).\n"
          "\t\t\twhy = \"새 매수 0 — 국면 판정 불가(\" + g.Code + \")\"\n\t\t}\n")
K = [
    ("K01", [(RCAP, RCC_CMP2, RCC_CMP)], [HELD], "수리 1 조건 삭제(옛 동작 — 바닥에서도 적음)"),
    ("K02", [(RCAP, "low.Cmp(capRatio) < 0 &&", "low.Cmp(capRatio) > 0 &&")], [HELD, NOTWORSE], "수리 1 부등호 뒤집기(하향된 상한이 더 클 때만 — 늘 거짓)"),
    ("K03", [(RCAP, "low.Cmp(capRatio) < 0 &&", "low.Cmp(capRatio) <= 0 &&")], [HELD], "수리 1 「같음」 포함(바닥에서도 적음)"),
    ("K04", [(RJ, GL_OVR, "")], [RLINES], "수리 2 덮어쓰기 삭제(판정 불가여도 k 등급 문장)"),
    ("K05", [(RJ, "\t\tif regimeUnjudged(g.Code) {\n", "\t\tif true || regimeUnjudged(g.Code) {\n")], [RLINES, GOLD], "수리 2 를 판정된 단계에도"),
    ("K06", [(RJ, "\"새 매수 0 — 국면 판정 불가(\" + g.Code + \")\"", "\"새 매수 0 — 국면 판정 불가(\" + g.Regime + \")\"")], [RLINES], "사유 글자 대신 국면 이름"),
    ("K07", [(RJ, "\t\tif regimeUnjudged(g.Code) {\n", "\t\tif g.Code != \"\" {\n")], [RLINES], "판정 불가 목록 대신 코드 유무(20일선 아래 · 200일선 위 중립도 덮어씀)"),
    ("K08", [(RJ, "\t\t\twhy = \"새 매수 0 — 국면 판정 불가(\" + g.Code + \")\"\n", "\t\t\twhy = \"새 매수 0\"\n")], [RLINES], "사유 글자를 빼고 「새 매수 0」 만(r1j 의 k ≥ 10 문장)"),
]
# ---- Manager 독립 변이(20ba80eec)에서 생존한 셋과 확인용 하나(Manager 지시 2026-12-19) — need 는 r1j2 가 더한 시험(Q02 · Q08) · 멈춘 이유 글자 시험(MQ24)
WCB = "window_check.go"
K += [
    ("MQ02", [(WCB, "if res.Status != officialStatusOK || officialToSession(s.m, res.Day) == nil || !officialValidDate(p)",
               "if res.Status != officialStatusOK || !officialValidDate(p)")], ["TestR1jWindowStopsOnBrokenSession"], "걷기가 정규장 창이 깨진 달력을 받아들임(Manager Q02)"),
    ("MQ08", [(AD, "\tif gapNote != \"\" && binding == \"regime_cap\" {\n", "\tif gapNote != \"\" {\n")], ["TestR1jDowngradeOtherBindingKeepsReason"],
     "다른 제약이 묶어도 사유를 gap_regime_cap 으로(Manager Q08)"),
    ("MQ24", [(WCB, "\tcase s.a.capped():\n\t\treturn officialCalendarResult{}, windowStopCap, nil\n", "")], [STOPR],
     "windowCall 사전 확인(호출 상한) 삭제 — Q04 동등성이 기대는 자리"),
    ("MQ17", [(WCB, "\t\tif p > w0 && !have[p] {\n", "\t\tif !have[p] {\n")], ["TestR1jWindowChainSkipsW0"],
     "걷기가 창 밖(W0 미만) 봉 없는 날까지 구멍으로 적음(Manager Q17)"),
]
M += K
M = [(mid, ops, need, desc) for mid, ops, need, desc in M]
print("r1j2 목록: r1j 에서 고름", len(R1J_KEPT), "(" + " ".join(R1J_KEPT) + ") · 새 갈래 K", len(K), flush=True)
'''

exec(compile(head + R1J + R1J2 + tail, IMPL, "exec"), {"__name__": "r1j2_mut", "NEW_GUARD": NEW_GUARD})
