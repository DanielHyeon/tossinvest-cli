#!/usr/bin/env python3
"""r1 세 파일 훑기 분류기 — scan.go 의 TSV(stdin)를 읽어 항목마다 분류를 붙임.

분류(R1 브리프 §4 「규칙 값인데 파일에 없는 것」):
  R  규칙 값 — 종이 계좌 판정 · 리포트 판정 · 경고를 바꾸는 수(파일에 없음)
  O  운영 상수 — 호출 한도 · 캐시 · 재시도 · 권한(판정 아님)
  F  외부 서식 — 날짜 배치 · 정규식 · 서식 번호 · 상태 코드 · 경로 · 사유 코드 이름
  P  배관 — 0 · 1 · 인덱스 · 배열 크기 · 단위 환산 · 오류 문구
  D  리포트 표시 — 문구 · 표시 자릿수 · 집계 창(T = TestRulesReportTextMatchesConstants 가 고정)
분류 근거는 아래 표(파일:줄 단위)와 기본 규칙뿐 — 손으로 고친 행은 OVERRIDE 에 다 있음.
사용: go build -o <스크래치>/r1scan scan.go && <스크래치>/r1scan <도구>/report.go … | python3 classify.py
"""
import re
import sys

# 파일:줄 → (분류, 메모). 메모가 있는 행은 보고서 표에 그대로 나감.
OVERRIDE = {
    "report.go:524:0": ("P", "obs > 0 나눗셈 가드"),
    "report.go:50": ("R", "judgeWeeks 8·10·12 — 판정 일정(D9)"),
    "report.go:53": ("R", "judgeMinCloses 10 — 판정 최소 청산 건수"),
    "report.go:54": ("R", "prelimWeeks 4 — 예비 표시 시작 주"),
    "report.go:524": ("R", "10*n > 3*obs — 20일선 아래·200일선 위 날 30% 초과 경고(식 안 리터럴)"),
    "edgar.go:663": ("R", "a.fy-3 — US 무배당 판정 3개 회계연도(식 안 리터럴; KR 은 서식 칸 3개)"),
    "disclosure_cache.go:49": ("O", "discCompanyTTL 30일(D10 71)"),
    "disclosure_cache.go:52": ("O", "discNotJSONBackoff 1·2·4초"),
    "disclosure_cache.go:166": ("O", "캐시 디렉터리 권한 0o700"),
    "disclosure_cache.go:229": ("O", "discCacheMaxFile = 2 × discMaxBody"),
    "disclosure_cache.go:485": ("O", "HTTP 4xx 가 아니면 일시 오류(재시도 분류) — 경계 400·500"),
    "disclosure_http.go:36": ("O", "dartDailyLimit 2000(design D3)"),
    "disclosure_http.go:38": ("O", "edgarMinInterval 초당 5회(design D3)"),
    "disclosure_http.go:41": ("O", "discTimeout 30초"),
    "disclosure_http.go:43": ("O", "discMaxBody 64 MiB"),
    "disclosure_http.go:179": ("O", "HTTP 300 미만 = 성공, 400 이상 = 실패 분류"),
    "edgar.go:432": ("F", "분기 길이 91일 ± 7일 — 사실 고르기 문턱(경계: 사람 판단)"),
    "edgar.go:179": ("F", "8-K 항목 2.02(실적 발표 서식 번호)"),
    "edgar.go:390": ("F", "Q1·H1·Q3·FY ↔ 10-Q/10-K 서식과 순서"),
    "edgar.go:622": ("P", "기간 종류 정렬 순서 1~4"),
    "report.go:1259": ("D", "ratio(\"0.6\") — 리포트 「52주 고가 대비 -40% 이하」 묶음 문턱(식 안 리터럴, 경계: 사람 판단)"),
    "report.go:1156": ("D", "[]int{4, 8} — 신호 단위 4·8주 수익 집계 창(식 안 리터럴, 경계: 사람 판단)"),
    "report.go:525": ("D", "백분율 표시 100"),
    "report.go:290": ("D", "pct — 백분율 표시(× 100, 소수 2자리)"),
    "report.go:939": ("D", "백분율 표시(× 100, 소수 2자리)"),
    "report.go:279": ("D", "fmtSigned 자릿수"),
    "report.go:298": ("D", "groupThousands"),
    "report.go:302": ("D", "groupThousands"),
    "report.go:304": ("D", "groupThousands 3자리 묶음"),
    "report.go:1323": ("D", "중앙값 표시"),
    "report.go:1324": ("D", "중앙값 소수 1자리"),
    "report.go:1744": ("D", "1주 포지션 문구 고르기(qty == 1)"),
    "report.go:147": ("D", "머리줄 관측 주 수(days / 7)"),
    "report.go:342": ("D", "시장 목록 빈 값 표시"),
    "report.go:1616": ("D", "ATR 규칙 줄 빈 값 표시"),
}

# TestRulesReportTextMatchesConstants 가 숫자를 상수와 대조하는 문구가 사는 줄.
TESTED = {
    "report.go:25", "report.go:36", "report.go:42", "report.go:149", "report.go:233",
    "report.go:665", "report.go:689", "report.go:1049", "report.go:1210", "report.go:1284",
    "report.go:1623", "report.go:1654", "report.go:1682", "report.go:1732", "report.go:1742",
}


def classify(loc, kind, value):
    # 「파일:줄:값」 이 「파일:줄」 보다 먼저 — 한 줄에 규칙 값과 배관이 같이 있을 때 가름
    for key in (loc + ":" + value, loc):
        if key in OVERRIDE:
            return OVERRIDE[key]
    v = value.strip('"')
    if kind == "digit-string":
        if v.startswith(("a233:", "a233: ", "form 4", "form 4:")) or v == "a233: ":
            return ("P", "오류 문구")
        if v in ("2006-01-02", "20060102"):
            return ("F", "날짜 배치")
        if loc.startswith("report.go"):
            return ("D", "")
        return ("F", "")
    if v in ("0", "1"):
        return ("P", "")
    return ("P", "")


def main():
    rows = []
    for line in sys.stdin:
        if line.startswith("#") or not line.strip():
            continue
        loc, kind, value = line.rstrip("\n").split("\t")[:3]
        cls, memo = classify(loc, kind, value)
        if cls == "D" and loc in TESTED:
            cls = "D/T"
        rows.append((loc, kind, value, cls, memo))
    count = {}
    for r in rows:
        count[r[3]] = count.get(r[3], 0) + 1
    print(f"# 합계 {len(rows)}")
    for k in sorted(count):
        print(f"# {k} {count[k]}")
    for loc, kind, value, cls, memo in rows:
        if kind == "digit-string":
            # 문자열은 수 토큰과 앞 16자만 — 저장소 산출물에 회사명 · 종목 기호가 섞이지 않게 함(전문은 파일:줄로 봄)
            body = value.strip('"')
            value = "수[" + "·".join(re.findall(r"\d+(?:\.\d+)?", body)) + "] " + body[:16] + ("…" if len(body) > 16 else "")
        print(f"{loc}\t{kind}\t{cls}\t{value}\t{memo}")


if __name__ == "__main__":
    main()
