#!/usr/bin/env python3
"""OpenDART 호스트 한정 TLS(disclosure_tls.go — design D10 150)와 KR 접수일 보수 규칙(리뷰 C7 — design D10 151)의 변이 목록.

쓰는 법: python3 -I mutate_c7tls.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

틀(대조군 앞뒤 · 원복 sha256 대조 · 판정)은 옆 파일 mutate.py 의 것을 그대로 쓰고 목록만 바꾼다(-I 라 경로로 직접 싣는다).
X01 ~ X10 · Y01 ~ Y09 는 시험을 쓰기 전에 정한 목록이다(2026-12-21 07시대 KST). 앵커는 구현 뒤에 적었다.
X11 · X12 · Y10 은 구현 뒤에 더했다(새 전송 조립 함수의 두 칸, 판 글자) — 「시험 전에 정함」 이 아니다.
변이마다 도구 시험 전체를 돌린다(좁히지 않음).
"""
import importlib.util
import os

_spec = importlib.util.spec_from_file_location("r4", os.path.join(os.path.dirname(os.path.abspath(__file__)), "mutate.py"))
r4 = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(r4)

TLSF, RUNC, LA, LB = "disclosure_tls.go", "run_cmd.go", "assemble_lanea.go", "assemble_laneb.go"
T_RSA = ["TestDartTLSReachesRSAOnlyServer"]
T_KEEP = ["TestDartTLSKeepsDefaults"]
T_ROUTE = ["TestDiscHostTransportRoutes"]
T_WIRE = ["TestDiscSessionD2UsesHostTransport"]
T_EDGE = ["TestC7FiledBeforeBoundary"]
T_BRAKE = ["TestC7BrakeDocsSameDay"]
CFG = "\treturn &tls.Config{CipherSuites: ids}\n"
HOSTIF = "\tif req.URL.Host == dartHost {\n"
STRICT = "\treturn len(filingID) >= 8 && filingID[:8] < strings.ReplaceAll(day, \"-\", \"\")\n"

r4.M = [
    # ── OpenDART TLS 설정 ──
    ("X01", "tool", TLSF, "\tids := append([]uint16(nil), dartRSAKex...)\n", "\tvar ids []uint16\n", T_RSA, "RSA 키 교환 넷을 뺌(기본 목록만)"),
    ("X02", "tool", TLSF, "\ttls.TLS_RSA_WITH_AES_128_CBC_SHA,\n", "", T_RSA, "넷 가운데 하나(AES_128_CBC_SHA)를 뺌"),
    ("X03", "tool", TLSF, "\tfor _, s := range tls.CipherSuites() {\n\t\tids = append(ids, s.ID)\n\t}\n", "", T_KEEP, "기본 목록(ECDHE)을 버리고 RSA 넷만 줌"),
    ("X04", "tool", TLSF, CFG, CFG.replace("ids}", "ids, InsecureSkipVerify: true}"), T_KEEP, "인증서 검증을 끔"),
    ("X05", "tool", TLSF, CFG, CFG.replace("ids}", "ids, MinVersion: tls.VersionTLS10}"), T_KEEP, "최소 TLS 판을 1.0 으로 낮춤"),
    ("X06", "tool", TLSF, "\ttls.TLS_RSA_WITH_AES_256_CBC_SHA,\n", "\ttls.TLS_RSA_WITH_AES_256_CBC_SHA,\n\ttls.TLS_RSA_WITH_3DES_EDE_CBC_SHA,\n", T_KEEP, "목록에 3DES 를 더함"),
    # ── 호스트 갈래 ──
    ("X07", "tool", TLSF, HOSTIF, "\tif req.URL.Host != dartHost {\n", T_ROUTE, "OpenDART 호스트를 기본 전송으로 보냄(뒤바꿈)"),
    ("X08", "tool", TLSF, HOSTIF, "\tif true {\n", T_ROUTE, "모든 호스트를 OpenDART 전송으로 보냄"),
    ("X09", "tool", TLSF, HOSTIF, "\tif h := req.URL.Host; len(h) >= len(dartHost) && h[len(h)-len(dartHost):] == dartHost {\n", T_ROUTE, "호스트 정확 일치 대신 끝 글자 일치(하위 도메인도 OpenDART 전송)"),
    # ── 생산 조립 ──
    ("X10", "tool", RUNC, "key, contact, newDiscTransport(), now)", "key, contact, nil, now)", T_WIRE, "생산 공시 세션이 새 전송을 안 씀(기본 전송)"),
    ("X11", "tool", TLSF, "\treturn discHostTransport{dart: d, rest: http.DefaultTransport}\n", "\treturn discHostTransport{dart: d, rest: d}\n", T_WIRE, "EDGAR 도 옛 암호를 허용한 전송으로 보냄"),
    ("X12", "tool", TLSF, "\td.TLSClientConfig = dartTLSConfig()\n", "", T_WIRE, "OpenDART 전송에 TLS 설정을 안 넣음"),
    # ── KR 접수일: 엄격 판정 ──
    ("Y01", "tool", LA, STRICT, STRICT.replace("[:8] < ", "[:8] <= "), T_EDGE, "엄격 판정 < 를 <= 로(되돌림)"),
    ("Y09", "tool", LA, STRICT, STRICT.replace("len(filingID) >= 8 &&", "len(filingID) < 8 ||"), T_EDGE, "엄격 판정이 짧은 접수번호를 접수됨으로 침"),
    # ── 값 문서 세 자리는 엄격 ──
    ("Y02", "tool", LA, "\treturn krFiledBefore(r.Report.FilingID, day)\n", "\treturn krFiledOnOrBefore(r.Report.FilingID, day)\n", ["TestAssembleLaneAKRAsOfBoundary"], "정기보고서 자리가 느슨한 판정을 씀"),
    ("Y03", "tool", LA, "\tcase !krFiledBefore(r.DPS.FilingID, day):", "\tcase !krFiledOnOrBefore(r.DPS.FilingID, day):", ["TestAssembleLaneAKRCarryOverSurvivors"], "배당 자리가 느슨한 판정을 씀"),
    ("Y04", "tool", LB, "\tcase !krFiledBefore(sh.FilingID, day):", "\tcase !krFiledOnOrBefore(sh.FilingID, day):", ["TestC7SharesWaitOneDay"], "주식 총수 자리가 느슨한 판정을 씀"),
    # ── 제동 문서 네 자리는 느슨(그대로) ──
    ("Y05", "tool", LB, "\tcase a.FilingID != \"\" && !krFiledOnOrBefore(a.FilingID, day):\n", "\tcase a.FilingID != \"\" && !krFiledBefore(a.FilingID, day):\n", T_BRAKE, "감사의견 자리가 엄격 판정을 씀(당일 비적정을 하루 늦게 봄)"),
    ("Y06", "tool", LB, "\t\tif krFiledOnOrBefore(x.FilingID, day) {", "\t\tif krFiledBefore(x.FilingID, day) {", T_BRAKE, "전환사채 상세 자리가 엄격 판정을 씀"),
    ("Y07", "tool", LB, "\t\tif krFiledOnOrBefore(id, day) && !got[id] {\n", "\t\tif krFiledBefore(id, day) && !got[id] {\n", T_BRAKE, "전환사채 보류 행 자리가 엄격 판정을 씀"),
    ("Y08", "tool", LB, "\t\tif !krFiledOnOrBefore(f.FilingID, day) || seen[f.FilingID] {\n", "\t\tif !krFiledBefore(f.FilingID, day) || seen[f.FilingID] {\n", T_BRAKE, "전환사채 단위 세기 자리가 엄격 판정을 씀"),
    # ── 판 글자 ──
    ("Y10", "tool", "rules_dump.go", 'const rulesMirrorEdition = "2026-12-21b"', 'const rulesMirrorEdition = "2026-12-21"', ["TestRulesPastEditionFilesKept"], "판 글자를 앞 판으로 되돌림"),
]

if __name__ == "__main__":
    r4.main()
