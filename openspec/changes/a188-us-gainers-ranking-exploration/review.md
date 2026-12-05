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

리뷰 원문은 Manager 가 전달한 요지만 받았음(원문 파일은 diff 만 `/tmp/claude-1000/a188-adv/diff.patch`). 발견 8건(blocker 1 · minor 1 · nit 6). nit 1~6 은 Manager 가 전달한 리뷰 원문 목록(2026-12-06) 순서·문구 그대로임.

| # | 등급 | 발견 | 처분 | 증거 |
|---|---|---|---|---|
| 1 | blocker | `TOP_GAINERS` × `duration=realtime` 은 공식 API 400 — 급상승 회차가 전부 `gap("rankings")`, 시험(`a188_ranking_test.go:55`)이 그 결함을 정답으로 단언 | 순위 표 `rankings` 가 {낱말, 기간}: 기본 (top, realtime), 급상승 (gainers, 1d). `rankingDuration` 을 기동 때 대입되는 변수로 두어 `probe.cycle` 본문 무편집. rig mock 이 스냅숏 문장에서 읽은 금지 조합에 400. 시험 기대값을 1d 로 고침 | `ranking.go`, `a188_contract_test.go`(`TestA188RankingContractIsReadFromTheSnapshot`·`TableFitsTheContract`·`RigRefusesTheForbiddenRankingDuration`), RED `analysis/tdd/red-2.4.txt`, GREEN `green-2.4.txt`, 변이 M7·M9 CAUGHT(`mutation-3.1-r1.txt`) |
| 2 | minor | 기본 아닌 순위가 `--out` 없이 프로필 기본 원장에 섞일 수 있음(a184 정지·상대 로트 라벨) | D6: `setRanking` 이 기본 아닌 순위 + `--out` 미지정을 요청 전에 거절 | `TestA188NonDefaultRankingNeedsAnExplicitOut`, 변이 M8 CAUGHT |
| 3 | nit 1 | `ranking.go:23` 거절 문구와 `main.go:100` 도움말이 허용값 둘을 표와 따로 하드코딩 | `rankingChoices()` 가 표에서 거절 문구·도움말 문구를 만듦 | 커밋 `d6af84d07`(+ census 같은 키 재갱신 `dee15fff9`, `census-repair/shapes-key-diff-r1.txt`) |
| 4 | nit 2 | `screen.go:5` 주석이 `…_of_top100_…` 만 적음 | `of_<WORD>100`(WORD 는 순위 표 — 기본 top, 급상승 gainers)으로 고침 | 커밋 `d6af84d07` |
| 5 | nit 3 | 기동 로그 `pool %d random of top %d` 가 급상승에서도 "top"(로그만) | 로그가 `rankings[rankingType].word`·`rankingType`·`rankingDuration` 을 읽음 | 커밋 `d6af84d07`(+ census 재갱신 `dee15fff9`) |
| 6 | nit 4 | `analysis/harness/mutate.py` 가 `/tmp/claude-1000` 절대경로 | `tempfile.gettempdir()`(TMPDIR 을 따름)로 유도; 실행은 `TMPDIR=/tmp/claude-1000` | 커밋 `ffdcbca5e`(뒤따른 하네스 수정 `462824030`·`088f28627`) |
| 7 | nit 5 | FLM 「편집 뒤」 대응표가 B7~B21 의 +7 만 적고 B1~B6 의 +2 는 안 적음 | B1~B22 전부 편집 전 → 편집 뒤 줄로 적음(B1~B6 +2, B8~ +6) | 커밋 `dee15fff9` |
| 8 | nit 6 | 전역 `rankingType` 에 쓰는 병렬 시험은 현재 0 — 병렬인 `screen_test.go:267`·`judge_test.go:17` 은 대입 전에 거절되므로, 검사 순서를 바꾸면 경합 가능 | 기록만(Manager 처분). r1 뒤 대입은 `setRanking`(`runCommandWithOptions` B7, main.go:127) 안이고, 두 병렬 시험은 그보다 앞의 B4(키 없음)·B6(`--pool`)에서 반환함. 검사 순서를 바꿔 이들이 B7 을 지나게 되거나 값을 바꾸는 시험에 `t.Parallel` 을 붙이면 경합 — 그때는 D1 shortcut 대로 config 필드로 옮김 | 기록만 |

추가로 본 위험(처분 대상 아님, 4.3 에서 확인): 스냅숏 설명상 `TOP_GAINERS` 의 `price.basePrice`·`changeRate` 는 `duration` 시작 시점 기준이고, 입력 상태의 기준가·변화율은 랭킹 행의 `lastPrice/basePrice` 로 계산됨(state.go:126) — `1d` 의 기준 시점이 전일 종가인지는 미실측.

## gstack 리뷰 처분 (구현자, 2026-12-06 — Manager 처분 `df9065ca3` 대로)

gstack 리뷰 발견 8건(blocker 0 · major 0 · minor 4 · nit 4). 「지적」 칸은 Manager 가 전달한 원문 요지(2026-12-06)대로임. 문서 처분 4건은 Manager 가 design 「추록 2」·tasks 4.1 에 적었고,
코드 처분 4건은 `runCommandWithOptions`·`probe.cycle` 을 고치지 않고 반영함(a166 census 키 재변경 없음).

| # | 등급 | 지적 | 처분 | 커밋 |
|---|---|---|---|---|
| 1 | minor 1 | D6 가드가 `--out` 명시만 봄(경로가 기본 원장과 같아도 통과) | 문서: D6 범위 정정 — 코드는 「기본 아닌 순위는 `--out` 명시」까지, 경로 구별은 운영 절차(4.1 단위 파일 절대경로 대조). 코드 변경 없음 | `df9065ca3` (Manager) |
| 2 | minor 2 | tasks 4.1 에 고정 바이너리 지정 누락(`run-probe.sh` 가 `go run` 으로 떨어짐) | 문서: 4.1 전용 고정 바이너리(primary 빌드, `vcs.revision` 확인) · 단위별 `A128_PROBE_BIN` drop-in · `--config-dir` 명시, 공용 바이너리 무변경 | `df9065ca3` (Manager) |
| 3 | minor 3 | 급상승 `1d` 랭킹의 `rankedAt`·duration 이 원장에 안 남음 | 문서: 알려진 한계로 기록, 4.1 절차에 첫 세션 `1d` 의미 확인(4.3) | `df9065ca3` (Manager) |
| 4 | minor 4 | 계약 파서가 문형 다른 금지 줄을 조용히 빠뜨림 | 코드: description 의 `unsupported-ranking-duration` 언급 수 ≠ 정규식 매칭 줄 수면 읽기 실패. 반증 시험 `TestA188RankingContractRefusesAnUnparsedForbiddenLine`(사본 스냅숏에 다른 문형 금지 줄 1개 추가 → 「2 … but 1 match」 오류), 변이 M10 CAUGHT | `484cdaa8b` |
| 5 | nit 1 | `selection.go` 주석(5-6·35-36·228행)이 옛 고정값 | 코드(주석만): `<WORD>`·「기본 순위에서」로. `selectionRuleFor` 는 문서 주석만 바뀌어 `ast.json` 의 `source_sha256` 만 갱신(줄·분기 동일) | `484cdaa8b` |
| 6 | nit 2 | 기본 경로 `ranking_type` 을 골든만 고정 | 코드(시험): `TestA188DefaultCycleWithPool45KeepsTheA184Name` 이 state 파일마다 `"ranking_type":"MARKET_TRADING_AMOUNT"` 단언(급상승 시험과 공용 헬퍼 `requireStatesRankingType`), 변이 M11 CAUGHT | `484cdaa8b` |
| 7 | nit 3 | `TOP_GAINERS` 를 KR·BOTH 에서도 받음 | 기록만: 운영은 US 만, KR `1d` 의미 미실측. 거절 분기는 census 이유로 넣지 않음(추록 2 「시장 범위」) | `df9065ca3` (Manager) |
| 8 | nit 4 | `rankingChoices` 축약 가능 | 코드: `slices.Sorted(maps.Keys(rankings))`(이름순 — 지금 표에서 출력 동일, 거절 문구 시험 통과). `ranking.go` 는 base 에 없는 새 파일이라 FLM 대상 아님(check_analysis required 3 에 없음) | `484cdaa8b` |

검증(HEAD `484cdaa8b`, 원문 `analysis/verify-3.3.txt`): 프로브 + `internal/accountbudgetruntime` go test ok, vet·gofmt 출력 0,
strict validate valid, PM `--check` current, `check_analysis` rc 0(evidence complete). 변이(원문 `analysis/mutation-3.3.txt`):
대조군 GREEN → M1~M11 11/11 CAUGHT → 원복 뒤 대조군 GREEN.

3.3 「다른 계열 모델 리뷰」: `not-applicable` — Codex 등 외부 모델로 코드를 보내지 않음(외부 전송 0). Claude 적대 리뷰 r1 과
gstack 리뷰 두 번으로 갈음하고, 처분은 위 두 표에 있음.

## Manager 독립 검증 (2026-12-06, HEAD 9ca065f76)

Manager 실측을 구현자가 같은 명령으로 다시 돌려 일치를 확인함(HEAD `9ca065f76`).

- HEAD = `origin/feat/a188-us-gainers-ranking-exploration` = `9ca065f76`. `git status --short` 는 기존 미추적 `openspec/config.yaml` 1줄뿐.
- base `13af6c2e2` 대비 change 디렉터리 · PM 밖 변경: `internal/accountbudgetruntime/testdata/a166-wiring/shapes.json` 1 +
  `tools/a128-jev-shadow-probe/` 10 파일(`a188_contract_test.go` · `a188_default_bytes_test.go` · `a188_ranking_test.go` · `collect.go` ·
  `helpers_test.go` · `main.go` · `ranking.go` · `screen.go` · `selection.go` · `testdata/a188-default-cycle.golden`).
- shapes.json 키 90 → 90, 바뀐 키 `tools/a128-jev-shadow-probe/main.go||runCommandWithOptions` 하나, 추가 · 삭제 0.
- 순위 표: 기본 `MARKET_TRADING_AMOUNT` → (top, realtime), `TOP_GAINERS` → (gainers, 1d).
- `go test -count=1` 프로브 · `internal/accountbudgetruntime` ok(rc 0), `go vet` rc 0, `gofmt -l` 0줄,
  `check_analysis` 「evidence complete or diff-proven exempt」 rc 0, strict validate valid, PM `--check` current(rc 0),
  `analysis/mutation-3.3.txt` 「끝: 판정 이상 0건」 rc 0.
- 공용 고정 바이너리 `~/.local/share/tossos-a128/bin/a128-jev-shadow-probe` mtime 2026-12-02 01:41:57 KST 그대로(재빌드 없음).

판정: 코드 단계 완료. 4.x(운영 5세션)는 사람 승인 대기 — 사용자 결정 「1b」(US 타이머 재가동 안 함)와 충돌하므로 Manager 가 사용자에게 다시 물음.
