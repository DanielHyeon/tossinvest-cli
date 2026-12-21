#!/usr/bin/env python3
"""공식 API 429 뒤 멈춤(official.go — design D10 153)의 변이 목록.

쓰는 법: python3 -I mutate_ratelimit.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
Q01 ~ Q10 은 시험을 쓰기 전에 정한 목록이다(2026-12-21 08시대 KST). 앵커는 구현 뒤에 적었다.
변이마다 도구 시험 전체를 돌린다(좁히지 않음).
첫 판(b0b3ca6de)에서 Q09 · Q10 은 빌드 실패로 INVALID 였다(안 쓰는 변수 limited) — 잡힌 것이 아니다. 뜻은 그대로 두고 빌드되는 글자로 고쳐 둘만 다시 돌렸다.
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

OF = "official.go"
T_STOP = ["TestOfficialRateLimitStopsFurtherCalls"]
T_MIX = ["TestOfficialServerErrorThenRateLimitStops"]
T_ORDER = ["TestOfficialRateLimitGuardOrder"]
T_WIN = ["TestOfficialUnlatchedCalendarRestoresRateLimit"]
GUARD = "\tif a.rateLimited {\n\t\treturn officialStatusUnconfirmed, officialReasonRateLimited\n\t}\n"
AUTHG = "\tif a.authStopped {\n\t\treturn officialStatusUnconfirmed, officialReasonAuthStopped\n\t}\n"
CAPG = "\tif a.capped() {\n\t\ta.latchTransient(officialReasonCallCap)\n\t\treturn officialStatusUnconfirmed, officialReasonCallCap\n\t}\n"
NOTE = "\t// 429 를 받은 실행은 더 보내지 않음(맨 뒤 — 앞의 두 사유를 가리지 않게). 사유는 그대로 일시 실패라 그 단계는 쓰지 않음.\n"
FLAG = "\tif reason == officialReasonRateLimited {\n\t\ta.rateLimited = true\n\t}\n"
RESTORE = "\ta.transient, a.rateLimited = before, limited\n"
UNLATCH = "\tbefore, limited := a.transient, a.rateLimited\n\tres, err := a.Calendar(ctx, country, date)\n" + RESTORE

r4.M = [
    ("Q01", "tool", OF, NOTE + GUARD, NOTE, T_STOP, "문에서 429 가드를 뺌(429 뒤에도 보냄)"),
    ("Q02", "tool", OF, FLAG, "", T_STOP, "429 를 받아도 깃발을 세우지 않음"),
    ("Q03", "tool", OF, FLAG, FLAG.replace("reason == officialReasonRateLimited", 'reason == officialReasonRateLimited || reason == "official_server"'), T_MIX, "5xx 에도 깃발(5xx 뒤에도 멈춤)"),
    ("Q04", "tool", OF, FLAG, FLAG.replace("reason == officialReasonRateLimited", "officialTransient(reason)"), T_MIX, "일시 실패 전체에 깃발"),
    ("Q05", "tool", OF, FLAG, FLAG.replace("reason == officialReasonRateLimited", "reason == officialReasonRateLimited && a.transient == reason"), T_MIX, "첫 일시 실패가 429 일 때만 깃발(5xx 뒤 429 는 안 멈춤)"),
    ("Q06", "tool", OF, GUARD, GUARD.replace("officialReasonRateLimited\n", "officialReasonCallCap\n"), T_STOP, "막힌 호출의 사유를 call_cap 으로"),
    ("Q07", "tool", OF, AUTHG + CAPG + NOTE + GUARD, GUARD + AUTHG + CAPG + NOTE, T_ORDER, "429 가드를 인증 걸쇠 앞으로"),
    ("Q08", "tool", OF, CAPG + NOTE + GUARD, GUARD + CAPG + NOTE, T_ORDER, "429 가드를 상한 검사 앞으로"),
    ("Q09", "tool", OF, UNLATCH, "\tbefore := a.transient\n\tres, err := a.Calendar(ctx, country, date)\n\ta.transient = before\n", T_WIN, "창 확인 호출이 429 깃발을 되돌리지 않음"),
    ("Q10", "tool", OF, RESTORE, "\ta.transient, a.rateLimited = before, limited && false\n", T_WIN, "창 확인 호출이 깃발을 늘 거짓으로 되돌림"),
]

if __name__ == "__main__":
    r4.main()
