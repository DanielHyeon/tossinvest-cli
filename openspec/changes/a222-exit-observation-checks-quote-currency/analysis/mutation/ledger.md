# a222 변이 원장 — design 「변이 원장」 M1~M14 + 구현자가 찾은 분기 M15~M20 + 4.3 구현 리뷰 처분 N1 · N2 · N4 · N7 · N8 · N9 · N10

- 하네스: `analysis/harness/mutation_ledger.py`(커밋됨, a220 하네스를 옮겨 대상 · 변이만 바꿈). 사본 하나(`git archive b627e00b0 go.mod go.sum internal cmd`, 디렉터리 이름에 pid)에서 변이마다 대상 파일 둘(`exit_quote_currency.go` · `exitloop.go`)을 원본 바이트로 되돌리고(sha 단언) 치환 하나(정확히 1 회 일치 단언)를 적용함. 한 번에 하나.
- Go 코드 HEAD `b627e00b0`(4.3 구현 리뷰 수리 — 그 뒤 커밋은 시험 파일 주석 정렬(gofmt) · 문서뿐). 선택 시험 `-run '^(TestA222|TestA090)'` · 패키지 `./internal/app/engine/`. GOFLAGS 없음.
- 4.1 판(HEAD `08c87d9d8`, M1~M20 22 개 CAUGHT)을 같은 하네스로 **전부 다시 돌림** — 4.3 편집 뒤에도 옛 변이가 같은 판정인지 확인.
- **무변이 대조군 GREEN**(`ledger.log` 머리 `control ok=True failed=[]`).
- **실제 worktree 불변**: 대상 파일 둘의 sha 가 실행 전후 같음(`ledger.log` 머리 · 끝).
- 판정: CAUGHT 29 · SURVIVED 0.

| # | 변이 | 파일 | 판정 | 잡은 시험(실패) |
|---|---|---|---|---|
| M1 | 거름 삭제 | `internal/app/engine/exitloop.go` | **CAUGHT** | `TestA222AnExpiredMisScaledQuoteIsCausedByTheCurrency`, `TestA222FilteredPositionDoesNotBlockAnotherStop`, `TestA222JustPastTheBoundaryIsFiltered`, `TestA222KRPositionDoesNotJudgeAUSDTaggedQuote`, `TestA222PersistentMismatchRaisesTheUnobservedAlertWithItsCause`, `TestA222USPositionDoesNotJudgeAKRWTaggedQuote`, `TestA222UndeterminableHighWaterFallsBackToTheEntry` |
| M2 | 빈 통화도 대조(빈 꼬리표를 시장과 다른 값으로 봄) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222EmptyUnknownAndMatchingTagsAreJudgedAsBefore`, `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyWarningIsLatchedPerRun` |
| M3 | 모르는 통화도 대조 | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222EmptyUnknownAndMatchingTagsAreJudgedAsBefore`, `TestA222QuoteCurrencyCheckTable` |
| M4 | adoptionCurrency 대신 currencyFor(모르는 시장 → KRW) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222UnknownMarketIsNeverFiltered` |
| M5 | 미관측 기록 없이 continue | `internal/app/engine/exitloop.go` | **CAUGHT** | `TestA222AnExpiredMisScaledQuoteIsCausedByTheCurrency`, `TestA222FilteredPositionDoesNotBlockAnotherStop`, `TestA222JustPastTheBoundaryIsFiltered`, `TestA222KRPositionDoesNotJudgeAUSDTaggedQuote`, `TestA222PersistentMismatchRaisesTheUnobservedAlertWithItsCause`, `TestA222USPositionDoesNotJudgeAKRWTaggedQuote` |
| M6a | 꼬리표 대문자화 제거 | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222JustPastTheBoundaryIsFiltered`, `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| M6b | 꼬리표 공백 제거 삭제 | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222JustPastTheBoundaryIsFiltered`, `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| M7 | 규모 조건 삭제(꼬리표만 엇갈려도 거름) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222AnExpiredTagOnlyQuoteDoesNotWarn`, `TestA222ClosedPositionLeavesTheQuoteCurrencyLatch`, `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyMismatchIsJudgedAndWarned`, `TestA222TagOnlyWarningIsLatchedPerRun`, `TestA222UndeterminableEntryIsNeverFiltered` |
| M8a | KR 문턱 경계 < → <= | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| M8b | US 문턱 경계 > → >= | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| M9 | 진입가 판단 불가 시 거름 | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222UndeterminableEntryIsNeverFiltered` |
| M10 | 경고를 B8(quoteUsable) 앞으로 | `internal/app/engine/exitloop.go` | **CAUGHT** | `TestA222AnExpiredTagOnlyQuoteDoesNotWarn` |
| M11 | 방향 검사 삭제(양쪽 문턱을 두 시장 모두에) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| M12 | big.Rat 정확 비교 대신 float64 값(53 비트 반올림)으로 비교 | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| M13 | 고점 기준 삭제(진입가만) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| M14 | 경고 래치 삭제(주기마다 경고) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222ClosedPositionLeavesTheQuoteCurrencyLatch`, `TestA222TagOnlyWarningIsLatchedPerRun` |
| M15 | 래치 해제 삭제(시장 통화 · 빈 꼬리표가 와도 유지) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222TagOnlyWarningIsLatchedPerRun` |
| M16 | 모르는 꼬리표도 래치 해제 | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222TagOnlyWarningIsLatchedPerRun` |
| M17 | CanonicalDecimal 선판독 제거(big.Rat 이 16진 · 지수 표기를 받음) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222UndeterminableEntryIsNeverFiltered` |
| M18 | 고점 판독 불가면 거르지 않음(진입가 기준으로 떨어지지 않음) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable`, `TestA222UndeterminableHighWaterFallsBackToTheEntry` |
| M19 | D3: observe 가 꼬리표를 싣지 않음 | `internal/app/engine/exitloop.go` | **CAUGHT** | `TestA222AnExpiredMisScaledQuoteIsCausedByTheCurrency`, `TestA222ClosedPositionLeavesTheQuoteCurrencyLatch`, `TestA222FilteredPositionDoesNotBlockAnotherStop`, `TestA222JustPastTheBoundaryIsFiltered`, `TestA222KRPositionDoesNotJudgeAUSDTaggedQuote`, `TestA222PersistentMismatchRaisesTheUnobservedAlertWithItsCause`, `TestA222TagOnlyMismatchIsJudgedAndWarned`, `TestA222TagOnlyWarningIsLatchedPerRun`, `TestA222USPositionDoesNotJudgeAKRWTaggedQuote`, `TestA222UndeterminableHighWaterFallsBackToTheEntry` |
| M20 | 0 이하 진입가를 판단 가능으로 봄(부호 검사 삭제) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable` |
| N1 | 거름 갈래 continue → break(같은 주기 뒤 포지션의 판정 · 손절이 사라짐) | `internal/app/engine/exitloop.go` | **CAUGHT** | `TestA222FilteredPositionDoesNotBlockAnotherStop` |
| N2 | 경고 currency 를 원문 그대로(정규화 삭제) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| N4 | 거름을 quoteUsable(B8) 뒤로(만료 원인이 앞섬) | `internal/app/engine/exitloop.go` | **CAUGHT** | `TestA222AnExpiredMisScaledQuoteIsCausedByTheCurrency` |
| N7 | KR 도 고점 기준(진입가와 고점 중 큰 값) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222QuoteCurrencyCheckTable` |
| N8 | 경고 market 을 원문 그대로(정규화 삭제) | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222TagOnlyMismatchIsJudgedAndWarned` |
| N9 | 경고 래치 정리 호출 삭제 | `internal/app/engine/exitloop.go` | **CAUGHT** | `TestA222ClosedPositionLeavesTheQuoteCurrencyLatch` |
| N10 | 경고 래치 정리가 held 를 보지 않고 전부 지움 | `internal/app/engine/exit_quote_currency.go` | **CAUGHT** | `TestA222ClosedPositionLeavesTheQuoteCurrencyLatch`, `TestA222TagOnlyWarningIsLatchedPerRun` |

## 판정 메모

- M6 은 대문자화 제거(M6a)와 공백 제거 삭제(M6b)로 나눠 잼 — 둘 다 엔진 시험 5g(`" usd "` · `" krw "`)가 잡음(r2 P3-3 재매핑 확인).
- M12(float): `big.Rat` 대신 53 비트로 반올림한 값을 비교 — 엔진 시험 5b 의 소수 경계(진입 0.0029 · 시세 0.0580, 진입 0.0015 · 시세 0.000075)가 판정 대신 거름으로 바뀌어 잡힘.
- M17(CanonicalDecimal 선판독 제거): `big.Rat.SetString` 이 `0x10` · `1e3` 을 받아 진입가를 판단 가능으로 보고 거름 — 엔진 시험 5d 가 잡음(Pre-Edit 「design 과 다른 점」 의 실측 근거).
- M20(진입가 부호 검사 삭제)은 술어 표(US 진입가 `-5` · `0` · 시세 `0`)만 잡음 — 엔진 5d 는 KR 포지션이라 음수 진입가로는 거름 조건(시세 × 20 < 진입가)이 성립하지 않음.
- M10(경고를 B8 앞으로)은 `TestA222AnExpiredTagOnlyQuoteDoesNotWarn` 하나만 잡음(r2 P2-2 의 고정 시험).
- **N1(구현 리뷰 P2-1, `continue` → `break`)**: 4.1 스위트는 통과시켰음(리뷰어 실측). 새 `TestA222FilteredPositionDoesNotBlockAnotherStop` 하나가 잡음 — 거른 포지션이 앞에 선 순서에서 뒤 포지션의 같은 주기 매도가 사라짐.
- N2 · N8(경고 currency · market 정규화 삭제): `TestA222TagOnlyMismatchIsJudgedAndWarned` 의 원문 행(`" krw "` · 저장 market `" US "`)만 잡음.
- N4(거름을 quoteUsable 뒤로): 새 `TestA222AnExpiredMisScaledQuoteIsCausedByTheCurrency` 하나만 잡음(원인이 `quote_expired` 로 바뀜).
- N7(KR 도 고점 기준): 술어 표의 새 행(`USD` · `kr` · 진입 1000 · 고점 100000 · 시세 4000 → TagOnly)만 잡음.
- N9 · N10(P3-4 래치 정리 — 호출 삭제 · held 무시하고 전부 지움): 새 `TestA222ClosedPositionLeavesTheQuoteCurrencyLatch` 가 잡음(N10 은 래치 시험도).
