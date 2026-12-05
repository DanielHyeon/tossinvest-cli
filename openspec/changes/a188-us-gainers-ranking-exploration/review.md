# Review

## 제안 단계 기록 (Manager, 2026-11-13)

- 계기: 사용자와 미국·한국 전략 분리 검토 중, 로스 카메론식 원본 조건이 지금 미국 표본에서 0건임을 확인함. 사용자 결정 「일주일만 재서 검토」.
- memory recall: ai-memory 는 관련 결정·함정 페이지 없음(세션 발췌만). Hindsight 는 이번에 조회하지 않음 — 그 채널은 안 봤음.
- 근거 수치의 출처(스크래치 계산, 저장소에 커밋하지 않음): 미국 표본 주가 분포·원본 조건 통과 건수·거래량 배수 분포·28건 재현. 프로브 원장과 공식 1분봉(둘째 키, 553회, 2026-11-13 01:11~01:24 KST)으로 계산함. 사후에 고른 탐색 수치임.
- 수수료 0.1% 는 a185 3.4 실측(2026-11-13 01:34 KST). 환전 비용 0 은 사용자 진술이고 실측이 아님.
- 편집 전 AST 5개를 먼저 만들고 design Context 를 거기서 옮김(`analysis/pre-edit-ast/`, base `be90ea3e7`).
- not-applicable: 변이 원장·다중 적대 리뷰의 전면 적용(측정 도구, 주문 경로 아님). 기본 경로 불변만 변이와 다른 계열 리뷰로 봄.

## 구현 재개 — 병합과 base 재고정 (Opus 구현자, 2026-12-06)

- 재개 지시: 사용자 「진행」(2026-12-06), Manager 배정. 코드 단계(1.x·2.x·3.1·3.2)만.
- 병합: `git merge origin/main`(6bd2f0e5e) → 병합 커밋 `13af6c2e2`. 충돌은 PM 생성물 5개뿐 — `docs/pm/portfolio/_registry.yaml`·`features/FEAT-TOS-006.yaml` 는 main 목록 + a188 하나, `docs/pm/generated/*` 3개는 `generate_master_tracker.py` 로 재생성(`--check` rc 0).
- base 재고정 사유(WORKFLOW 「사람 승인 base 재고정」 1~3):
  1. 귀속 실측 — 옛 base `be90ea3e7` 이후 이 change 디렉터리를 만진 비병합 커밋 2개(`9392cc68c`, `2df79c5cb`)의 `.go` 변경 수는 각각 0. 자기 Go 커밋 0.
  2. 옛 base 에서 `check_analysis.py --change a188-us-gainers-ranking-exploration` rc 1 — required 144, 창 안 882 커밋이 전부 base 뒤 착지한 형제 change 몫(첫 줄: 「base be90ea3e7ed6 → working tree … required 144 function(s) — judged at HEAD 13af6c2e24f6」).
  3. 승인 — Manager 지시(2026-12-06) 「base-commit.txt 는 병합 뒤 HEAD 기준으로 다시 고정해야 하면 그 사유를 review.md 에 적는다」. 새 base 는 병합 커밋 `13af6c2e2`, `base-commit.txt` 단독 커밋으로 남김.
- 편집 전 AST 재생성(병합 HEAD `13af6c2e2`): `analysis/pre-edit-ast/` 의 5개(probe-cycle·selectionrulefor·validaterunflags·resolveprofileoutput·validateprofileoutput)와 바이트 동일(`cmp`). design 의 줄 번호(collect.go:82·361·463, selection.go:229-230, main.go:236)는 병합 뒤에도 같음.

## a166 census 고정값 갱신 — Manager 결정과 Non-goals 예외 (2026-12-06)

design D1 은 `--ranking` 을 `runCommandWithOptions` 안의 지역 `FlagSet` 에 정의해야 하는데, 그 함수 본문은 a166 census(`internal/accountbudgetruntime/testdata/a166-wiring/shapes.json`)가 gofmt 텍스트로 고정하고 있어 편집하면 `TestA166WiringCensusBaseline` 이 「reviewed function shape changed」로 실패함(실측 `analysis/reader-census-1.3.md`, 반증 원문 `analysis/census-repair/census-before-after.txt`). Manager 결정(2026-12-06, 1안 승인): 그 파일의 키 `tools/a128-jev-shadow-probe/main.go||runCommandWithOptions` 값 하나만 갱신함 — 같은 키의 선례 a189 `3af104af9`. proposal Non-goals 의 「`internal/` 편집」 금지에 대한 예외이며 범위는 testdata 의 그 값 하나뿐임: 생산 코드·census 시험 코드·`sites.json`·다른 89 키는 그대로(`analysis/census-repair/shapes-key-diff.txt`). 갱신한 값은 예산을 거치지 않는 새 호출을 넣지 않음(플래그 정의 1·검사 분기 1·패키지 변수 대입 1) — 갱신 뒤 census 의 우회 변이 시험(`TestA166WiringCensusRejectsBypasses`)도 통과. 선택 시험에 `go test ./internal/accountbudgetruntime/...` 를 넣음.

## 적대 리뷰 r1 처분 (구현자, 2026-12-06 — Manager 처분 a9c6eff21 대로)

리뷰 원문은 Manager 가 전달한 요지만 받았음(원문 파일은 diff 만 `/tmp/claude-1000/a188-adv/diff.patch`). 발견 8건(blocker 1 · minor 1 · nit 6) 중 아래 행의 nit 번호는 전달 순서로 붙였고, 전달문에 내용이 없는 nit 1건은 「원문 확인 필요」로 남김.

| # | 등급 | 발견 | 처분 | 증거 |
|---|---|---|---|---|
| 1 | blocker | `TOP_GAINERS` × `duration=realtime` 은 공식 API 400 — 급상승 회차가 전부 `gap("rankings")`, 시험(`a188_ranking_test.go:55`)이 그 결함을 정답으로 단언 | 순위 표 `rankings` 가 {낱말, 기간}: 기본 (top, realtime), 급상승 (gainers, 1d). `rankingDuration` 을 기동 때 대입되는 변수로 두어 `probe.cycle` 본문 무편집. rig mock 이 스냅숏 문장에서 읽은 금지 조합에 400. 시험 기대값을 1d 로 고침 | `ranking.go`, `a188_contract_test.go`(`TestA188RankingContractIsReadFromTheSnapshot`·`TableFitsTheContract`·`RigRefusesTheForbiddenRankingDuration`), RED `analysis/tdd/red-2.4.txt`, GREEN `green-2.4.txt`, 변이 M7·M9 CAUGHT(`mutation-3.1-r1.txt`) |
| 2 | minor | 기본 아닌 순위가 `--out` 없이 프로필 기본 원장에 섞일 수 있음(a184 정지·상대 로트 라벨) | D6: `setRanking` 이 기본 아닌 순위 + `--out` 미지정을 요청 전에 거절 | `TestA188NonDefaultRankingNeedsAnExplicitOut`, 변이 M8 CAUGHT |
| 3 | nit 1 | 거절 문구·도움말·기동 로그의 순위 낱말이 손으로 적힘 | `rankingChoices()` 로 거절 문구·도움말을, 기동 로그는 `rankings[rankingType].word`·`rankingType`·`rankingDuration` 으로 만듦 | `ranking.go`, `main.go`(census 같은 키 재갱신 `census-repair/shapes-key-diff-r1.txt`) |
| 4 | nit 2 | `screen.go:5` 주석이 `of_top100` 고정 | `of_<WORD>100`(WORD 는 순위 표)으로 고침 | `screen.go:5` |
| 5 | nit 3 | 변이 하네스의 `/tmp/claude-1000` 절대경로 | `tempfile.gettempdir()`(TMPDIR 을 따름)로 유도; 실행은 `TMPDIR=/tmp/claude-1000` | `analysis/harness/mutate.py` |
| 6 | nit 4 | FLM 「편집 뒤」 대응표에 B1~B6 없음 | B1~B22 전부 편집 전 → 편집 뒤 줄로 적음 | `function-logic/tools-a128-jev-shadow-probe--runcommandwithoptions/function-logic-map.md` |
| 7 | nit 5 | (전달문에 내용 없음 — 원문 확인 필요) | 미처분 | — |
| 8 | nit 6 | 패키지 변수를 바꾸는 시험과 병렬 시험의 경합 가능성 | 기록만(Manager 처분). 지금은 값을 바꾸는 시험이 전부 최상위·비병렬이고 `t.Cleanup` 으로 되돌림 — Go 는 최상위 병렬 시험을 순차 시험이 모두 끝난 뒤 재개하므로(`TestSelectionSeedReproduces` 의 PAUSE/CONT) 현재 스위트에는 동시 접근이 없음. 값을 바꾸는 시험에 `t.Parallel` 을 붙이거나 병렬 하위 시험에서 바꾸면 경합이 생김 — 그때는 D1 shortcut 대로 config 필드로 옮김 | `a188_ranking_test.go` 머리 주석 |

추가로 본 위험(처분 대상 아님, 4.3 에서 확인): 스냅숏 설명상 `TOP_GAINERS` 의 `price.basePrice`·`changeRate` 는 `duration` 시작 시점 기준이고, 입력 상태의 기준가·변화율은 랭킹 행의 `lastPrice/basePrice` 로 계산됨(state.go:126) — `1d` 의 기준 시점이 전일 종가인지는 미실측.
