# make_reasons.py 는 W3c-A3 사유 파일(reasons.json)을 만듦: fixture_verdicts.py 가 남긴 .scratch-w3ca3/changed-rows.json 을 읽어
# eeb7b106b → after 가 바뀐 줄과, 앞 판만 바뀌었지만 W3c-A2 사유가 없는 줄(이번에 성질 시험이 새로 만든 문자열)에 사유를 붙임.
# 평문 판정을 고정한 시험 자리(PIN)는 손으로 그 줄을 읽어 기대값을 대조한 것만 적음 — 문자열이 그 줄에 있어도 원문 문장 칸 · 시험 이름 ·
# 연결 조각 · Repeat 입력이면 고정이 아니라 「고정 시험 없음」(NOPIN 에 그 까닭). 판정 값은 하네스 실측(plain_v)에서만 가져옴.
# 쓰는 법: python3 -I make_reasons.py  (fixture_verdicts.py 를 한 번 돌린 뒤 — 사유 대조는 fixture_verdicts.py 가 다시 함)
import json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, *[".."] * 6))
ROWS = os.path.join(os.path.dirname(ROOT), ".scratch-w3ca3", "changed-rows.json")
REVS = ["d99cae19d", "f57b3badb", "eeb7b106b", "after"]

# 평문 → 그 평문의 판정을 기대값으로 단언하는 시험 줄(2026-12-09 손 대조)
PIN = {
    "…에 한정되지 않습니다": "opendart_audit_s5_test.go:42(const negated, :36)",
    "감사범위는 이에 한정되지 않습니다": "opendart_audit_s4_test.go:55",
    "감사범위는 이에 한정되지 않습니다. 의견거절": "opendart_audit_s4_test.go:54",
    "적정(별도), 면제 한정(연결)": "s6_audit_clause_test.go:196",
    "적정(연결), 면제 한정(별도)": "s6_audit_clause_test.go:196",
    "적정(연결), 면제 한정（별도）": "s6_audit_clause_test.go:196",
    "적정(연결), 한정 - 해당 없음": "w3ca3_test.go:42",
    "적정의견. 감사범위는 이에 한정되지 아니합니다": "s6_audit_clause_test.go:117",
    "적정의견. 한정되는 것으로 해석되지 않습니다": "opendart_audit_s4_test.go:40",
    "적정의견. 한정되지 아니합니다": "opendart_audit_s4_test.go:47",
    "적정의견. 한정된 사항은 없습니다": "opendart_audit_s4_test.go:48",
    "적정의견. 한정의견 없음": "w3ca3_test.go:39",
    "적정의견.면제된 한정감사의견": "s6_audit_clause_test.go:175",
    "적정의견.면제된 한정의견": "opendart_audit_s5_test.go:77",
    "적정의견.면제한정\n의견": "opendart_audit_s5_test.go:81",
    "적정의견.한정 의견 없음": "opendart_audit_s5_test.go:78",
    "적정의견.한정가가가가가가가가않": "opendart_audit_s4_test.go:32",
    "적정의견.한정가가가가가가가아니": "opendart_audit_s4_test.go:37",
    "적정의견.한정가가가가가가가않": "opendart_audit_s4_test.go:31",
    "적정의견.한정가가가가가가가없": "opendart_audit_s4_test.go:35",
    "적정의견.한정가가가가가가아니": "opendart_audit_s4_test.go:36",
    "적정의견.한정감사 범위 없음": "s6_audit_clause_test.go:189",
    "적정의견.한정감사의견 없음": "s6_audit_clause_test.go:175",
    "적정의견.한정견해없음": "opendart_audit_s5_test.go:84",
    "적정의견.한정되지 않음.감사의견 적정": "opendart_audit_s5_test.go:86",
    "적정의견.한정됨않음": "opendart_audit_s5_test.go:101",
    "적정의견.한정의견을 내지 않음": "opendart_audit_s5_test.go:76",
    "적정의견.한정의견이 아니라고 할 수 없음": "s6_audit_clause_test.go:177",
    "적정의견.한정의사항없음": "opendart_audit_s5_test.go:83",
    "적정의견입니다. 감사범위가 한정되지 않습니다 (연결)": "w3ca_test.go:477",
    "적정의견입니다. 감사범위가 한정되지 않습니다(별도)": "w3ca_test.go:476",
    "적정의견입니다. 감사범위는 한정 의견이 아님": "w3ca_test.go:385(LS1 매도 없음 단언)",
    "적정（연결）, 면제 한정（별도）": "s6_audit_clause_test.go:212",
    "한정 의견이 아님": "s6_audit_clause_test.go:144",
    "한정 의견이 아님. 적정의견": "s6_audit_clause_test.go:185",
    "한정감사의견 없음": "w3ca3_test.go:41",
    "한정감사의견아님. 적정의견": "s6_audit_clause_test.go:185",
    "한정감사의견이 아님. 적정의견": "s6_audit_clause_test.go:185",
    "한정되는 것으로 해석되지 않습니다": "w3ca3_test.go:43",
    "한정의견이 아님": "w3ca3_test.go:44",
}
# 평문이 시험 파일에 문자열로 있지만 판정 기대값이 아닌 자리(고정 아님)
NOPIN = {
    "D10 76 …에 한정되지 않습니다 → 판정 제외": "평문은 opendart_audit_s5_test.go:42 의 시험 이름",
    "합성 D10 76 한정견 + 뒤 없 → 제외": "평문은 opendart_audit_s5_test.go:84 의 시험 이름",
    "합성 부정 한정뿐 · 적정 없음 → 확인 불가": "평문은 opendart_audit_s4_test.go:55 의 시험 이름",
    "면제된 한정의견": "평문은 opendart_audit_s5_test.go:77 의 원문 문장 기대 칸",
    "한정 의견 없음": "평문은 opendart_audit_s5_test.go:78 의 원문 문장 기대 칸",
    "한정의견을 내지 않음": "평문은 opendart_audit_s5_test.go:76 의 원문 문장 기대 칸",
    "한정되지 않음. ": "평문은 s6_audit_clause_test.go:273 의 Repeat 입력 조각",
}
# 묶음이 없는 줄 · NFKC 뒤에만 묶음인 줄(성질 (a) 짝이 없어 손으로 씀) — 판정 열은 하네스 표 그대로
MANUAL = {
    "한정(가) 않음": "성질 (a) 시험이 w3ca2_test.go:81 「한정(限定)(가) 않음」 에서 묶음을 지워 만든 문자열(묶음 없음) — W3c-A: D10 85 의 3 Ps 갈래(「한정」 바로 뒤 괄호 묶음이면 내용과 무관하게 닫는 괄호를 넘김)로 뒤 「않」 이 「한정」 을 지움 → W3c-A2: D10 86 조건 1 — 묶음 내용이 「限定」 이 아니라 넘기지 않음, 닫는 괄호가 절 경계 → 비적정(d99 와 같음) — W3c-A3 불변",
    "한정」 않음": "성질 (a) 시험이 w3ca2_test.go:82 「한정(限定)」 않음」 에서 묶음을 지워 만든 문자열(묶음 없음) — W3c-A: D10 85 의 3 Pe 갈래(「한정」 바로 뒤 닫는 낫표 하나를 경계에서 뺌)로 뒤 「않」 이 「한정」 을 지움 → W3c-A2: D10 86 (ii) · 조건 3 — Pe 갈래 삭제, 낫표가 다시 절 경계 → 비적정(d99 와 같음) — W3c-A3 불변",
}
NFKC_PIN = "w3ca3_test.go:77(평문 :72)"
NFKC_ONLY = {"한정︵限定︶되지 않습니다", "한정﹙限定﹚되지 않습니다", "한정⁽限定⁾되지 않습니다"}


def main():
    rows = json.load(open(ROWS, encoding="utf-8"))
    out = {}
    for r in rows:
        raw, p = r["raw"], r["plain"]
        if not (r["late"] or not r["a2"]):
            continue  # 앞 판만 바뀌고 W3c-A2 사유가 있는 줄
        if raw in MANUAL:
            out[raw] = MANUAL[raw]
            continue
        if raw in NFKC_ONLY:
            v = r["v"]
            out[raw] = (f"NFKC 뒤에만 묶음(원문 괄호가 NFKC 로 「(」「)」 가 됨) — 정규화 뒤 걷으면 「한정되지 않습니다」 — 평문 판정 {v[3]}"
                        f"(고정: {NFKC_PIN}) · 네 판 {' → '.join(v)} — d99cae19d 만 묶음 글자가 판정에 끼어 비적정")
            continue
        if p is None:
            sys.exit(f"no plain form and no manual reason: {raw!r}")
        pv = r["plain_v"]
        pin = f"고정: {PIN[p]}" if p in PIN else f"고정 시험 없음 — 네 판 실측 {pv[3]}" + (f"; {NOPIN[p]}" if p in NOPIN else "")
        diff = [n for n, a, b in zip(REVS, r["v"], pv) if a != b]
        tail = f" · 묶음 든 꼴이 평문과 달랐던 판: {' · '.join(diff)}" if diff else ""
        out[raw] = f"묶음을 걷으면 「{p}」 — 평문 판정 {pv[3]}({pin}) · 네 판 평문 판정 {' → '.join(pv)}{tail} — W3c-A3 는 정규화에서 걷어 after 판정 = 평문 판정(성질 (a))"
    json.dump(out, open(os.path.join(HERE, "reasons.json"), "w", encoding="utf-8"), ensure_ascii=False, indent=1, sort_keys=True)
    print(f"reasons {len(out)}")


main()
