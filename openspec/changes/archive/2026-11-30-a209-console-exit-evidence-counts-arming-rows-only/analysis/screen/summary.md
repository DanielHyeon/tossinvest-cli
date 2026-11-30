# a209 3.2 화면 확인 — 집계 요약

- 일시: 2026-11-29, 검증 에이전트. 도구: headless Chrome(gstack Playwright 1.58.2), 스크립트 `check.js`(두 페이지 행 분류 · 에러 수집) · `check2.js`(SELL · closed 행의 발주 주체 · decision/snapshot 존재 여부).
- 대상: 운영 콘솔 https://127.0.0.1:37085 (이미지 `tossos:a209-console-exit-evidence-counts-arming-rows-only-8db0463b7`). GET 이동과 DOM 읽기만, 클릭 0.
- 원 출력(JSON)은 커밋하지 않음 — 이 파일은 수치만 옮김. 스크린샷 둘도 계좌 데이터라 커밋하지 않음. 계좌 · 종목 · 수량 · 가격 · 주문 ID 없음.

| 페이지 | 행 수 |
|---|---|
| `/orders` | 104 |
| `/orders?side=SELL&state=closed` | 42 |

`/orders?side=SELL&state=closed` 42 행 분해:

| 분류 | 건수 | 근거 연결 |
|---|---|---|
| 엔진 체결 매도 | 28 | 28 모두 연결 · 「평가 완료」 · 경고 사유 줄 0 |
| 엔진 취소 매도 | 1 | 연결(모호 아님) |
| 엔진 외 매도(발주 주체 「그 밖」) — 체결 10 · 취소 3 | 13 | 근거 없음 — 엔진 발의가 아님 |
| 합계 | 42 | |

| 판정 | 값 | 결과 |
|---|---|---|
| `ambiguous_exit_evidence` DOM 출현(두 페이지) | 0 | 통과 |
| 모호 한글 문구 「하나의 주문에 서로 다른 exit 판단 근거가 연결되어 표시하지 않는다」 | 0 | 통과 |
| console.error · pageerror | 0 | 통과 |
| 실패 요청(requestfailed · HTTP ≥ 400) | 0 | 통과 |

한계: `/orders` 목록이 104 건에서 잘려 원장의 체결 청산 134 건 중 28 건만 봄. a207 압축 무장 행에 연결된 체결 주문 0 건이라 design §5 질문 1 의 문구는 화면 판정 불가(`docs/ROADMAP.md` 「a209 이월」). 페이지당 약 3 초만 에러 수집.
