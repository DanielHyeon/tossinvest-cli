#!/usr/bin/env python3
# a233 L1t(tasks 3.35 — 시험 전용 로트) 구현자 자기 변이. 브리프 「판별력」 2번: 새 시험(l1_gaps_test.go · l1_netcalls_test.go)이 닫은 자리를
# 생산 코드 쪽에서 다른 손짓으로 깨 봄 — Manager 변이(g1 g3 a1 a2 a8, l1_mgr_mutation)와 겹치지 않는 꼴.
#   X01 넘어간 정리 주문(logic_stop:)을 다음 신호 단계가 지움(사유가 남아 있으면 그날 날짜로 다시 섬 — 「그대로 넘어감」 이 깨짐)
#   X02 US 단계에서 붙인 계좌 A 보유 종목을 조립이 건너뜀(KR 보유만 가격 선판정 없이 받음)
#   X03 신호 단계의 「보유 종목 일봉 이력 없음」 검사 삭제(다른 오류 문구로 멈춤)
#   X04 신호 단계의 「보유 종목 일봉 해석 실패」 검사 삭제(이력 없음 문구로 멈춤 — 두 행이 갈리지 않음)
#   X05 넘어간 시가 매도를 첫 봉 시가가 아니라 종가로 체결
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED ·
# 원본 sha256 불변 · 빌드 실패는 CAUGHT 로 세지 않음. digest 는 testdata/ · rules/ 하위까지 셈(l1_mutation 과 같음).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 픽스처 · 가짜 전송 · 가짜 시계만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "l1t_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-l1t-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-l1t-mut-"
PKG = ns["PKG"]


def digest():
    # 원본 패키지 무변이 확인 — 하위 폴더(testdata/ · rules/)까지(공용 틀은 맨 위 파일만 셈).
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest

LA, AL, AD = "lanea.go", "assemble_lanea_logic.go", "account_day.go"
M = [
    ("X01", LA, [("\ta.rejudgeCarried(c, sells, log) //",
                  "\tfor sym, o := range sells {\n\t\tif len(o.Reason) > 11 && o.Reason[:11] == \"logic_stop:\" {\n\t\t\tdelete(sells, sym)\n\t\t}\n\t}\n"
                  "\ta.rejudgeCarried(c, sells, log) //")],
     "넘어간 정리 주문을 다음 신호 단계가 지움"),
    ("X02", AL, [("if slices.Contains(heldA, cand.Symbol) || laneAInUniverse(", "if in.Day.Market == MarketKR && slices.Contains(heldA, cand.Symbol) || laneAInUniverse(")],
     "US 단계에서 붙인 보유 종목을 조립이 건너뜀"),
    ("X03", AD, [("\t\t\tif len(c.series[sym]) == 0 {\n", "\t\t\tif false && len(c.series[sym]) == 0 {\n")],
     "보유 종목 일봉 이력 없음 검사 삭제"),
    ("X04", AD, [("\t\t\tif msg, bad := c.invalid[sym]; bad {\n", "\t\t\tif msg, bad := c.invalid[sym]; false && bad {\n")],
     "보유 종목 일봉 해석 실패 검사 삭제"),
    ("X05", AD, [("bar.raw.Open, TradeOpenSell", "bar.raw.Close, TradeOpenSell")],
     "넘어간 시가 매도를 첫 봉 종가로 체결"),
]
ns["M"] = M

if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for a, b in reps:
            n = s.count(a)
            if n != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, n, repr(a[:70]))
            s = s.replace(a, b, 1)
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
