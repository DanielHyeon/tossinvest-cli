# Function Logic Map: `runCommandWithOptions`

- Source: `tools/a128-jev-shadow-probe/main.go`(80~219행, base 13af6c2e2)
- AST evidence: `ast.json`(편집 뒤 본문, branches 22). 편집 전 열거는 `../../pre-edit-ast/runcommandwithoptions.ast.json`(편집 전 21개, return 19, defer 2).
- Risk scan: `risk-pattern-report.md`(일치 0건)
- 작성 시점: 편집 전(tasks 1.2). 아래 「편집 전 분기」는 편집 전 AST 를 옮긴 것이고, 「편집 뒤」 절은 2.3 에서 덧붙임.
- 고정: 이 함수 본문은 a166 census(`internal/accountbudgetruntime/testdata/a166-wiring/shapes.json` 키 `tools/a128-jev-shadow-probe/main.go||runCommandWithOptions`)가 gofmt 텍스트로 고정함 — 편집하면 그 값 하나를 같이 갱신함(Manager 승인 2026-12-06, `../../census-repair/`).

## Inputs and invariants

| Input/state | Valid range | Source of truth | Failure behavior |
|---|---|---|---|
| `args` | `run` 하위 명령 플래그 | 호출자 `runCommand`(← `dispatch`) | `flags.Parse` 오류 그대로 반환(B1) |
| `getenv` | `TYPESAFE_API_KEY` 를 읽는 함수 | 호출자 | 키가 비면 `newJudgeClient` 거절(B4) |
| `opts` | `official.Option`(시험이 base URL·HTTP client 를 바꿈) | 호출자 | `factory.NewClient` 에 그대로 전달 |
| 불변식 | 외부 요청(브로커·Jev) 전에 플래그 검사를 끝냄 | 본문 순서(검사 B1~B8 이 자격증명 읽기 B9 앞) | 검사 실패는 요청 0회로 반환 |

## Branches and early returns (편집 전 AST)

| Branch | Condition | Mutation/side effect | Return/error | Required test |
|---|---|---|---|---|
| B1 (99행) | `flags.Parse(args)` 오류 | 없음 | 오류(100행) | 직접 시험 없음(모르는 플래그) |
| B2 (104행) | `Visit` 안 `f.Name == "out"` | `explicitOut = true` | — | `TestProfileFlagsRejectedBeforeCredentials`(`--out` 명시) |
| B3 (109행) | `resolveProfileOutput` 오류 | 없음 | 오류(110행) | `TestProfileFlagsRejectedBeforeCredentials` |
| B4 (114행) | `newJudgeClient` 오류(키 없음) | 없음 | 오류(115행) | `TestRunRefusesToStartWithoutTheAPIKey` |
| B5 (118행) | `parseMarkets` 오류 | 없음 | 오류(119행) | 직접 시험 없음 |
| B6 (121행) | `validateRunFlags` 오류 | 없음 | 오류(122행) | `TestRunFlagsValidatePoolAgainstTop`(`dispatch` 경로) |
| B7 (126행) | `--session` 이 공백 아님 | — | — | `TestA166JEVRequiredMissingManifest`(`--session` 사용) |
| B8 (128행) | `parseManualWindow` 오류 | 없음 | 오류(129행) | 직접 시험 없음(`TestParseManualWindowRejects` 는 함수 직접) |
| B9 (135행) | `apppaths.OpenAPI` 오류 | 없음 | 감싼 오류(136행) | 직접 시험 없음 |
| B10 (139행) | `LoadCredentials` 오류 | 없음 | 감싼 오류(140행) | 직접 시험 없음 |
| B11 (142행) | 자격증명 nil | 없음 | 「no Open API credentials」(143행) | 2.1 의 a188 기동 시험(이 거절에서 멈춤) |
| B12 (150행) | `ParseLaunchConfig` 오류 | 없음 | 오류(151행) | 직접 시험 없음 |
| B13 (155행) | `accountbudgetruntime.Open` 오류 | 없음 | 오류(156행) | `TestA166JEVRequiredMissingManifest` |
| B14 (160행) | `factory.NewClient` 오류 | 없음 | 오류(161행) | 직접 시험 없음 |
| B15 (168행) | `apppaths.Resolve` 오류 | 없음 | 감싼 오류(169행) | 직접 시험 없음 |
| B16 (179행) | `filepath.Abs` 오류 | 없음 | 오류(180행) | 직접 시험 없음 |
| B17 (183행) | `openLedger` 오류 | 없음 | 오류(184행) | 직접 시험 없음 |
| B18 (189행) | `*profile != "current"` | `cohort` 생성 | — | `TestA166JEVOffLocalTokenFailure`(기본 compare) |
| B19 (191행) | `rand.Read` 오류 | 없음 | 오류(192행) | 직접 시험 없음 |
| B20 (203행) | `readLedger` 오류 | 없음 | 오류(204행) | 직접 시험 없음 |
| B21 (215행) | `manualSess != nil` | 로그 1줄 | — | 직접 시험 없음 |
| fallthrough (218행) | 전부 통과 | 측정 루프 | `p.run(ctx, markets)` | `TestA166JEVOffLocalTokenFailure`(첫 요청 실패로 반환) |

## Calls and live bindings

| Callee | Why called | Error/timeout/retry contract | Evidence |
|---|---|---|---|
| `flag.NewFlagSet`·`flags.*` | 플래그 정의·해석 | `ContinueOnError` — 오류 반환 | AST 82~99 |
| `resolveProfileOutput`·`newJudgeClient`·`parseMarkets`·`validateRunFlags`·`parseManualWindow` | 요청 전 검사 | 오류 반환, 부작용 없음 | AST 108~127 |
| `official.LoadCredentials` | 자격증명(env 또는 파일) | 파일 없음 → nil | AST 138, `internal/official/credentials.go:29` |
| `accountbudgetruntime.Open`·`factory.NewClient` | 예산 공장·브로커 client(a166 census 대상) | 오류 반환, defer 로 공장 닫음 | AST 154·158·159 |
| `selectionRuleFor` | 기동 로그의 규칙 이름 | 없음 | AST 211 |
| `p.run` | 측정 루프 | 원장 쓰기 실패만 오류 | AST 218 |

호출자: `runCommand`(main.go:77) 하나와 시험(`a166_budget_test.go` 70·143행). CodeGraph(primary 색인)와 `rg` 가 같음 — `analysis/reader-census-1.3.md`.

## State mutations and fallbacks

- 패키지 상태를 바꾸지 않음(편집 전). 편집 뒤에는 패키지 변수 `rankingType` 을 검사 직후 한 번 대입함(design D1).
- 대체 경로 없음 — 검사 실패는 모두 반환.

## 편집 계획 (design D1·D2)

- `sessionWindow` 플래그 뒤에 `--ranking`(기본 `MARKET_TRADING_AMOUNT`) 플래그 하나를 더함.
- B6(`validateRunFlags`) 바로 뒤에 `validateRanking(*ranking)` 검사(새 분기 하나)와 `rankingType = *ranking` 대입을 넣음 — 자격증명·예산·요청보다 앞이므로 거절은 요청 0회.
- 새 분기가 B7 이 되어 편집 전 B7~B21 은 B8~B22 로 한 칸씩 밀림(위치 번호). 2.3 에서 편집 뒤 AST 로 다시 셈.
- 그 밖의 본문·로그 줄은 고치지 않음.

## Safety conclusion

- Safe edit boundary: 플래그 정의 1개, 검사 분기 1개, 대입 1줄. 자격증명·예산·client 생성 순서와 내용은 그대로.
- High-risk impact: no(오프라인 측정 도구, 주문 경로 없음). a184 입력 보호 때문에 기본 경로 바이트 불변을 시험(`TestA188DefaultCycleBytesUnchanged`)으로 고정함.

## 편집 뒤 (tasks 2.3, 적대 리뷰 r1 처분 2.4 반영)

- `ast.json` 은 편집 뒤 본문(80~225행)으로 다시 뽑음: 분기 22, return 20, defer 2.
- 새 분기 B7(127행) = `setRanking(*ranking, explicitOut)` 오류 → 반환(128행). `setRanking`(ranking.go, 새 함수)이 허용값 표 `rankings` 로 검사하고, 기본이 아닌 순위에 `--out` 이 없으면 거절하며(D6), 통과하면 패키지 변수 `rankingType`·`rankingDuration` 을 한 번 대입함(D1·D2'). r1 이전의 본문 대입 줄(`rankingType = *ranking`)은 `setRanking` 안으로 옮겨 사라짐.
- 플래그 정의 1개(99~100행, 도움말 문구는 `rankingChoices()` 로 표에서 만듦), 기동 로그 1줄(순위 낱말·순위·기간을 표와 변수에서 읽음)이 바뀜.
- 편집 전 → 편집 뒤 분기 대응(조건·반환 같음): B1(99) → B1(101), B2(104) → B2(106), B3(109) → B3(111), B4(114) → B4(116), B5(118) → B5(120), B6(121) → B6(123), 새 B7(127), B7(126) → B8(132), B8(128) → B9(134), B9(135) → B10(141), B10(139) → B11(145), B11(142) → B12(148), B12(150) → B13(156), B13(155) → B14(161), B14(160) → B15(166), B15(168) → B16(174), B16(179) → B17(185), B17(183) → B18(189), B18(189) → B19(195), B19(191) → B20(197), B20(203) → B21(209), B21(215) → B22(221). B1~B6 은 플래그 정의 2줄 때문에 +2, B8~ 은 +6.
- 검사 순서 불변식(검사 B1~B9 가 자격증명 B10~ 앞)은 그대로임.
- a166 census 값 갱신: 1차 `../../census-repair/shapes-key-diff.txt`, r1 재갱신 `../../census-repair/shapes-key-diff-r1.txt`(둘 다 바뀐 키 1, 나머지 89 불변, sites.json 무변경).
