# a241 L1b 증거 — CodeGraph · 현재 HEAD 대조(task 1b.1 ~ 1b.3)

- 기준: 워크트리 `TossOS.worktrees/a241`, 브랜치 `feat/a241-console-pre-buy-check`, 시작 커밋 `c4f8cec74`.
- CodeGraph: v1.6.7, 세션 기본 색인(primary checkout). 질의 둘 — `consoleInstrumentNameReader instrumentNameCache InstrumentNames …`,
  `journal.ReadOnly OpenReadOnly methods fills sell side …`. 아래 줄 번호는 모두 워크트리 파일을 다시 열어 확인한 값(`rg -n`).
- 실 API · 운영 장부 · 운영 설정 · 운영 콘솔 읽기 0. 이 문서에 실측은 없음.
- memory recall: `not-applicable` — 지시서(`.briefs/a241-l1b-brief.md`)가 범위 · 사람 결정 원문(D1-6 · D1-7) · 계산 규칙을 모두 주었고 High-risk 편집이 없음.
- Function Logic Map: `not-applicable` — 기존 Go 함수 본문 편집 0(아래 §8). 새 코드는 이 change 가 만든 파일(`a241_*`)과 새 파일뿐.

## 1. 종목명 읽기(1b.2)

| 대상 | 자리 | 결론 |
|---|---|---|
| `consoleInstrumentNameReader` | `cmd/tossctl/console.go:74` | `console.InstrumentNameReader` 의 별칭 — 콘솔이 이미 쓰는 종목명 seam |
| 배선 | `cmd/tossctl/console.go:425` `InstrumentNames: newConsoleInstrumentNames(reads)` | 같은 공유 해석기(`reads` = `consoleBroker`) 위 — 새 클라이언트 없음 |
| `newConsoleInstrumentNames` | `cmd/tossctl/instrument_names.go:18` | 지연 생성 · 검증 rate budget 경로 그대로 |
| `instrumentNameCache.get` | `internal/console/instrument_names.go:88` | 24시간 TTL · 단일 비행 · 검증 중 보류 · 실패 1분 쉼 — 이력 화면(`portfolio.go:768`)과 같은 캐시를 그대로 부름 |
| `safeInstrumentName` | `internal/console/instrument_names.go:231` | 보유 칩 이름도 같은 검사(제어 · 양방향 문자 거부) |

결론: `/buy-check` 는 `c.instrumentNames.get(ctx, c.opts.InstrumentNames, [{market, symbol}], now, hold, reason)` 한 번. cmd/tossctl 변경 0.
이름을 못 읽으면(seam 없음 · 실패 · 검증 중 · 응답에 없음) 코드를 크게 + 「종목 이름을 읽지 못했어요 — 코드를 다시 확인하세요」.

## 2. 보유 칩(1b.2)

- `holdingsCache.peek` (`internal/console/holdings.go:207`): 메모리 스냅숏만 돌려주고 브로커를 부르지 않음(개요 화면이 같은 이유로 씀, `overview.go:655`).
- 결론: 보유 칩 = `c.holdings.peek(now).Rows` — 이 화면이 보유 조회를 늘리지 않음(시험 `TestA241PreTradeChipsCarryTheSymbolOnly` 가 호출 수 0 을 잼).
  포지션 화면이 한 번도 열리지 않았으면 보유 칩은 비어 있음(그대로 — 새 호출로 채우지 않음). 상한 8개.
- 최근 칩: `preTradeCache.recent`(프로세스 메모리, 최대 5개, 재시작하면 비워짐) — 근거 접기에 「최근 확인한 종목은 콘솔을 다시 켜면 비워져요.」.

## 3. 장부 읽기 전용 열기 · 매도 체결 읽기(1b.2)

| 대상 | 자리 | 결론 |
|---|---|---|
| `Console.openJournal` | `internal/console/portfolio.go:136` | 요청마다 `journal.OpenReadOnly` — 콘솔이 이미 쓰는 읽기 전용 열기 |
| `journal.OpenReadOnly` · `readOnlyDSN` | `internal/journal/readonly.go:154` · `:220` | mode=ro · query_only — 쓰기 불가 연결 |
| 체결 사건 표 | `internal/journal/fills.go:1987` `CREATE TABLE fill_events`, 쓰기 `:466` | `side` · `market` · `symbol` · `average_price`(누적 평균, 교체) · `committed_at` |
| `allFillEventsCTE` | `internal/journal/fills.go:1046` | 옛 행(`legacy_fill_event_bindings`)까지 합친 읽기 — 기존 읽기들과 같은 정의 |
| `committed_at` 형식 | `internal/journal/durability.go:798` `nowString` = RFC3339 UTC | 문자열 비교 = 시각 비교 |
| 읽기 전용 메서드 허용 목록 | `internal/journal/readonly_test.go:116` | `*ReadOnly` 에 메서드를 더하면 이 시험 함수 본문을 고쳐야 함 → **패키지 함수**로 둠(`IntakeLotsForBackfill(ctx, ro)` 관례) |

- 기존 읽기 함수 중 「종목 · 시장의 마지막 매도 체결」 을 주는 것은 없음(`AccountTradeTrips` 는 종결 왕복만, 계좌 단위).
- 결론: 새 파일 `internal/journal/a241_last_sell.go` 의 `LastSellSince(ctx, ro, market, symbol, since)` — SELECT 하나, 기존 함수 본문 편집 0.
  같은 주문의 마지막 체결 사건 평균가 = 그 주문의 평균 체결가. 날짜는 `committed_at`(장부 기록 시각)을 한국 시간으로.
  계좌로 거르지 않음(콘솔 운영자 한 명 — 같은 시장 · 같은 종목이면 셈).

## 4. 포지션 · 신호 템플릿(1b.3 들어오는 링크)

- 포지션 보유 행: `internal/console/templates_portfolio.go` `{{define "positions"}}`(173행) 안 행 머리(100행 `holding-name` 다음).
- 신호 후보 행: `internal/console/templates_signals.go` `{{define "signalstable"}}`(243행) 첫 칸.
- 둘 다 템플릿 문자열 상수 편집뿐 — Go 함수 본문 편집 0. 링크는 `/buy-check?symbol=…` 만.

## 5. 콘솔 디자인 시험(1b.3)

- `TestNoSideTabAccentBorders`(`display_primitives_test.go:399`) · `TestMotionContract`(`:427`) · `TestAmbientToneLegibility`(`:686`)는
  `styleBlock`(`:413`) = 공통 `{{define "style"}}` 만 읽음. 화면 순회 시험(상태 줄 · 경계 배지 · 해라체 · 스크립트)은 `consoleScreens`(`status_strip_test.go:39`)
  목록만 돎 — `/buy-check` 는 L1 부터 그 목록 밖.
- 결론: 이 화면은 자기 스타일 블록(`pretrade-style`)만 싣고 공통 블록을 바꾸지 않음 → 공통 시험은 영향 없음. 같은 규칙(측면 띠 · 전환 · blur ·
  포커스 링)과 두 테마 대비를 이 블록에 거는 시험을 새로 둠(`a241_pretrade_style_test.go`, 대비 함수는 공통 시험의 `contrastRatio` 재사용).
- L1 이 공통 블록에 넣었던 `.pretrade-*` 규칙 9줄은 더는 쓰지 않아 지움(공통 블록은 a241 이전과 같은 바이트로 돌아감).

## 6. 보안 머리

- `Console.render` → `renderHTML`(`internal/console/pages.go:395`): CSP `consoleHTMLCSP`(`:389`, `style-src 'unsafe-inline'`, script 없음) · `Referrer-Policy` · `no-store`.
  이 화면도 `c.render` 를 거침 — 인라인 `<style>` 은 허용, 스크립트 0. 세션은 `session0(readOnly(…))`(L1 그대로).

## 7. a166 census

- 새 코드에 `Do` · `RoundTrip` · `NewClient` · `Budget` 셀렉터 없음. `cmd/tossctl` 변경 0 → `shapes.json` 의 콘솔 키(`consoleBroker.resolve` · `buildConsoleAccountBroker`)와 무관.

## 8. 고친 기존 Go 함수

- 없음. 바뀐 Go 파일은 이 change 가 만든 `internal/console/a241_pretrade*.go`(base `7bb567c90` 에 없던 파일)와 새 파일 `internal/journal/a241_last_sell.go`,
  그리고 템플릿 문자열 상수(`templates.go` 의 `.pretrade-*` 9줄 삭제 · `templates_portfolio.go` · `templates_signals.go` 링크 한 줄씩).
