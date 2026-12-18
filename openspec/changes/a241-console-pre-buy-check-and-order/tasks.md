# a241 tasks

## 0. 착수 전(Manager)

- [x] 0.1 사람 결정 원문 기록(design D1) · 로트 나누기(D2)
- [x] 0.2 설계 문서를 사람에게 공유하고 코드 착수 승인 받기 — L1 만 승인(D1-5), L3 는 L1 결과를 본 뒤
- [x] 0.3 하루 누적 상한 5,000만 원(D6-4a) · 재무 자료 경로 ③ 뒤 ①(D5) — 사람 결정 D1-5

## 1. L1 — 사기 전 확인 화면(읽기)

- [x] 1.1 CodeGraph: 콘솔 공유 공식 클라이언트(`newConsoleBroker`)의 시세 · 일봉 · 달력 · 환율 읽기, 기존 TTL 캐시, 편입 설정 읽기, 엔진 `opts.Costs` 생성자(D3 — 본전 식은 공개 확인됨)
- [x] 1.2 계산 함수(새 파일): ATR14 · 추격 한도 · ATR 사용 배수 · 세션 주의 · 예상 손절선 · 주 수 ↔ 금액 · 호가 단위 내림 — RED 먼저(경계 · 계산 불가 갈래)
- [x] 1.3 엔진 추적 하한 배율 세 값을 엔진 파일 AST 로 읽어 콘솔 값과 대조하는 시험(D3)
- [x] 1.4 `/buy-check` 화면(GET · 상태 변경 없음) — 휴대폰 화면 폭 우선, 규칙 12 · 20(UI 스킬 1~3개)
- [x] 1.5 화면을 실제로 띄워 확인(규칙 13 — 지어낸 시세 seam 으로, 실계좌 버튼은 누르지 않음)
- [x] 1.6 gstack 리뷰 · 선택 시험 · 커밋 · push

## 1b. L1b — 화면 재설계(사람 승인 D1-7, 시안 `analysis/screens/v3/`)

- [x] 1b.1 계산: 기본 가격 min(지금가, 추격 한도) · 한도 모르면 기본 가격 없음 · 상태 셋 · 손절 폭의 ATR 배수 · 시각 KST
- [x] 1b.2 종목명 읽기 경로 · 보유 / 최근 칩 · 최근 매도(장부 읽기 전용)
- [x] 1b.3 화면(이 화면만 토스 참고 모양 — `docs/console-design.md` 에 예외 기록) · 오류 자동 포커스 · 개발 용어 치환 · 다른 화면에서 들어오는 링크
- [x] 1b.4 시험(RED 먼저) · 변이 · 휴대폰 폭 캡처(세 상태 · 라이트 / 다크)
- [ ] 1b.5 Manager 확인 → 사람에게 실제 화면 공유 → L3 착수 결정

## 2. L2 — 기업가치 적정가 → **a242 로 분리**(사람 승인 2026-12-18 「a241 L2(기업가치 적정가) 별도 작업 묶음 분리 승인」)

옛 할 일 2.1(사람 결정 ③ 뒤 ① — 완료) · 2.2 ~ 2.4 는 `openspec/changes/a242-console-pre-buy-fair-value/tasks.md` 1.1 ~ 1.4 로 옮김.
이 change 에는 적정가 칸의 「아직 연결하지 않았어요 …」 표시와 주문 비차단만 남음 — 시험 `TestA241FairValueFoldAlwaysRenders` · `TestA241FairValueUnavailableDoesNotBlockTheOrder`.

## 3. L3 — 지정가 매수 발주(High-risk)

- [x] 3.0 L1 보정(사람 결정 D1-8): 「장 밖 시간」 별도 배지 + 추격 한도 초과 줄 병기 · 추격 판정을 호가로 내린 한도로
- [x] 3.1 CodeGraph + 증거 조정: 콘솔 route 등록 · CSRF · origin gate · network boundary peer IP · 설정 저장 · audit · `trading.Service.Place` · hybrid 공식 경로 · 콘솔 budget 배선([확인 필요] D6-7)
- [x] 3.2 고칠 기존 함수마다 FLM/BTM(`tools/logic-map`) — High-risk 라 면제 없음, Pre-Edit 선언
- [x] 3.3 설정 `console.buy_order.enabled` · `console.buy_order.allowed_peers`(기본 꺼짐 · 빈 목록) — 토글 OFF 바이트 동일 시험
- [x] 3.4 확인 표지(1회 · 5분 · 내용 해시 · 멱등 키) — RED: 재사용 · 만료 · 해시 불일치
- [x] 3.5 확정 route — 검증 순서(D6-4) · 거부 갈래마다 브로커 호출 0 RED · 상한 경계 3,000,000 / 3,000,001 · 하루 누적 50,000,000 / 50,000,001(D6-4a) · US 환율 없음 거부
- [x] 3.5a 종목명 미확인 · 판정 못 함이면 표지 발급 거부 · 확정 거부(D6-11 · 12)
- [x] 3.6 audit 줄 · 발주 전 audit 실패 시 발주 0 · 발주 뒤 기록 실패 화면
- [x] 3.7 route 정적 검사 갱신 — 주문 route 는 둘뿐 · 매수 · 지정가만(spec 문장과 같은 커밋)
- [x] 3.8 spec 델타 확정(operator-console · vpn-console-access · console-pre-buy-order) · `openspec validate --strict`
- [x] 3.9 변이 원장(거부 갈래 각각 + 순서 변이) — 생존 0, panic 은 잡힌 것 아님
- [ ] 3.10 다중 적대 리뷰 · gstack 리뷰 · Manager 독립 변이
- [ ] 3.11 외부 리뷰 1회(archive 전)

## 4. L4 — 배포(사람 승인마다)

- [ ] 4.1 완료 게이트 · archive · main 병합(사람 승인)
- [ ] 4.2 운영 반영(`make image CHANGE=a241-…`) · 엔진 정지 창 확인(사람 승인)
- [ ] 4.3 휴대폰 접속: 콘솔 허용 CIDR 에 휴대폰 테일스케일 주소 · 인증서 · 주문 peer 목록(사람 승인 — 운영 설정)
- [ ] 4.4 토글 ON(사람) · 사람이 직접 1주 · 최소 금액으로 첫 실주문 확인 · 엔진 편입 확인
