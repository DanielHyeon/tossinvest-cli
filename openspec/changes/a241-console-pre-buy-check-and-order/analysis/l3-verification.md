# a241 L3 검증 기록(task 3.0 ~ 3.10)

실 API · 운영 설정(`~/.config/tossctl` · `/var/lib/tossos`) · 운영 장부 · 운영 콘솔 0. 주문은 지어낸 창구(`fakeBuyDesk` · `fakeConsoleOrderer`)와 로컬 httptest 서버뿐 — 실주문 0.

## 커밋

| 커밋 | 내용 |
|---|---|
| `73cf9e5de` · `30acc60d0` | 3.0 L1 보정 — 「장 밖 시간」 배지 · 추격 한도 초과 줄 따로 · 판정 경계를 호가로 내린 한도로(지금가 ≥ 내린 한도) |
| `1d824d750` | L3 시험 · route 정적 검사 · spec 델타(같은 커밋) · a166 census 등록 |
| `3160adbef` | L3 생산 코드 |
| `fcd842932` · `06308c5c3` | 변이 판에서 드러난 시험 보강 · 확인 화면 구분선 |
| `367be4103` · `1af762712` · `d65f0c1e7` | gstack 리뷰 뒤 시험 보강 · 수리 · Ready 앞 거부 단언 |

## 시험

- 새 시험 함수 40 — `internal/console/a241_buy_order_test.go` 24 · `a241_buy_static_test.go` 3 · `a241_buy_off_fixtures_test.go` 1(토글 OFF 바이트 동일) · `cmd/tossctl/a241_console_buy_test.go` 9 · `internal/config/a241_console_buy_order_test.go` 3. 3.0 은 l1b 파일에 새 시험 3 + 기존 시험 셋의 기대값 변경. 기존 정적 시험 넷 편집(static_test · orders_static_test).
- 최종(HEAD `d65f0c1e7`, `tdd/l3-green.txt`): console · cmd/tossctl · config · accountbudgetruntime(a166 census) · trading · hybrid · official — 무태그 rc 0, `-tags tossos_testseams` rc 0,
  `-race`(A241Buy · A241ConsoleBuy) rc 0, `go vet`(무태그 · 태그) rc 0, `gofmt -l` 0.
- 넓은 판(HEAD `3160adbef`, `tdd/l3-green-untagged-3160adbef.txt` · `l3-green-tagged-3160adbef.txt`): `internal/config` 에 추이 의존하는 38 패키지 + config · accountbudgetruntime · trading · hybrid · official
  (39개, 시험 있는 38) — 무태그 38 ok rc 0, 태그 38 ok rc 0. 그 뒤 바뀐 것은 console · cmd/tossctl 뿐이라 위 최종 판이 다시 덮음.
  - 이 판 전 미커밋 상태의 한 판에서 둘이 실패했음(보고): `cmd/tossctl TestValidateOpenAPICredentialsTransportError`(병렬 시험의 닫힌 포트 재사용 경합 — 단독 20회 통과, 커밋 뒤 전체 판 통과),
    `tools/a112-mb-us-source` 둘(「compiled input is not approved」 — 추적 안 된 새 생산 파일을 거부하는 도구, 커밋 뒤 통과).
- RED: 3.0 은 구현 전 컴파일 실패(`tdd/l3-red-3.0.txt`), L3 정적 검사 넷은 편집 전 관찰(`tdd/l3-red-static.txt`), 행동 시험은 구현과 같은 세션에서 썼음 — 구현 전 실행은 컴파일 실패(`tdd/l3-red-console.txt`)뿐이라
  갈래별 「시험이 결함을 잡는다」 증명은 변이 원장(`l3-mutations.md`, 92개 생존 0)이 대신함.
- 저장소 전체 시험 · `make gate` 는 돌리지 않음(지시서 — Manager 몫).

## 변이 · 리뷰

- 변이 원장 `l3-mutations.md` — 92개, 최종 생존 0 · panic 0(도중 생존 4: X54 · X07 · X10 · X11 → 시험 보강).
- 다중 적대 리뷰 둘 + gstack `review` 한 번 — `l3-adversarial.md`(지적 18 + 8, 처분 표).
  gstack 기록은 `completed:false`(Step 4.7 탐색 QA 를 돌리지 않았고 수리 뒤 재리뷰를 한 판만 함 — 비례: 수리는 변이 · 시험으로 다시 잼).

## 화면(규칙 13) — `analysis/screens/l3/`, 휴대폰 폭 390px

- 띄운 방법: 커밋하지 않은 임시 시험(`newBuyRig` — 지어낸 시세 · 종목명 · 창구)이 각 화면의 HTML 을 임시 폴더에 쓰고, `google-chrome --headless=new --window-size=390,1500` 으로 찍음(다크는 `--force-dark-mode`).
  스크립트 · 외부 자원이 없는 화면이라 정적 HTML 로 같은 그림. chrome 로그에서 `CONSOLE(` · `Content Security Policy` · `Refused to` 0건. 임시 시험 파일은 지움.
- `on-get-390.png` · `on-get-dark-390.png`(켜짐 — 「매수」 단추 · 오늘 콘솔 주문 1,234,000원), `confirm-390.png` · `confirm-dark-390.png`(확인 — 「10,040원 지정가로 10주 매수(100,400원)」),
  `confirm-chase-390.png`(추격 자리여도 확정 단추), `blocked-cap-390.png`(1회 상한 초과 · 「300만 원 안에서는 최대 298주」), `blocked-name-390.png`(D1-8 문구),
  `blocked-unknown-390.png`(판정 못 함), `accepted-390.png`(주문 번호 · 「토스 앱에서 확인하세요」), `broker-error-390.png`(결과 모름), `off-get-390.png`(꺼짐 — L1b 그대로),
  `off-confirm-390.png`(꺼짐의 확정 — 「콘솔 매수 꺼짐」).
- 실제 아이폰 화면 확인은 하지 않음(L4 — 사람).

## FLM

- `python3 tools/logic-map/check_analysis.py --change a241-…`: required 6 — 「evidence complete or diff-proven exempt」(HEAD `d65f0c1e7`, 미커밋 기록 파일 있음).
  번들: `cmd-tossctl--runconsole` · `internal-console--routefindings`(분기 7 → 8) · `internal-console--testeverystatechangingroutealsogoesthroughthecsrfgate` ·
  `internal-console--testtheseamswithverbexemptionsareenumeratedandargued`(L3 편집) · `internal-console--console.routes` · `internal-console--testtheordersrouteisregisteredreadonlyandnothingelseis`(L1 — 같은 파일 편집으로 AST 만 다시).
  표는 `harness/l3_flm.py` 가 ast.json 에서 다시 씀(편집 전 AST 와 분기 열 대조 단언).

## D1-9 후속(사람 결정 2026-12-18, 시작 `7abe4822b`)

- 커밋: `2a61bcc3b`(시험 + spec) · `236c51f7f`(코드) · `72c570d9c`(운영 문서) · 적대 리뷰 뒤 `7f485eb8c`(시험) · `a3f701af0`(코드) · `3271609c6`(문서) · 변이 뒤 `5c64677b6`(시험) · `eec30feaa`(코드 정리).
- 시험(HEAD `eec30feaa`, `tdd/l3-green-d19.txt`): console · cmd/tossctl · config · accountbudgetruntime(census) · trading · hybrid · official — 무태그 rc 0, 태그 rc 0, `-race -run A241` rc 0, vet 0, gofmt 0.
  저장소 전체 시험 · `make gate` 는 돌리지 않음(Manager).
- RED: 새 시험은 편집 전 코드에서 컴파일 실패(`tdd/l3-red-d19.txt` — 새 심볼 없음). 갈래별 증명은 변이 r6(120, 생존 0).
- 새 시험 함수(`internal/console/a241_buy_d19_test.go` 9 · `cmd/tossctl/a241_console_buy_test.go` 1 더함): 결과 모름 누적 경계 · 브로커 거절 안 셈 · 같은 내용 같은 키(두 번 확인 → 같은 키 두 번 발주 · 9분 59초 / 10분 0초 · 값 하나 다르면 새 키) ·
  같은 키 한 번만 셈 · 열린 앞 시도 · 키 칸이 지나면 거부 · 안전 기준 7갈래(장 시간 · 지금가 · 추격 한도 · 추격 배수 · 추적 하한 · 편입 손절 설정 · 환율) · 판정 못 함 ⊂ 안전 기준 미확인 ·
  **적정가 둘**(`TestA241FairValueFoldAlwaysRenders` — 적정가 칸이 늘 「아직 연결하지 않았어요 …」 로 깨지지 않고 보임, 다크는 같은 HTML 에 CSS 만 다름 ·
  `TestA241FairValueUnavailableDoesNotBlockTheOrder` — 계산 불가인 채로 표지 발급 · 확정 · 가짜 브로커 1회) · 거절 판정 표.
- 캡처: `screens/l3/confirm-dedupe-390.png`(확인 화면 중복 방지 줄), `screens/l3/blocked-safety-390.png`(달력 못 읽음 + 추격 자리 → 「장 시간(거래일 달력)」 미확인 거부). CSP · 콘솔 오류 0.
- 운영 문서: `docs/console-buy-order-runbook.md`.
