# a237 tasks

> 착수 2026-12-08(base `d4370ab21`, 브랜치 `test/a237-filldetect-live-sse-asserts-exact-events`, worktree `/home/daniel/tossos-work/a237`).
> 사용자 「a229 G1을 그 사이에 진행한다」(2026-12-08 15:50 — 시험 파일만 · 생산 코드 0줄). 시험 전용 change.

## 1. 계약

- [x] 1.1 Manager: proposal · tasks, 기존 시험 함수 AST 산출물 `analysis/ast-evidence/TestListenConsumesALiveSSEStream.ast.json`(base `d4370ab21`).
- [x] 1.2 Story `STORY-TOS-a237` 등록(a229 선례 — FEAT-TOS-001 · `_registry.yaml`), tracker 재생성 + `--check`, strict validate. — `docs/pm/portfolio/stories/STORY-TOS-a237.yaml`(FEAT-TOS-001 · `_registry.yaml`), `generate_master_tracker.py --check` rc 0, `openspec validate … --strict` valid.

## 2. RED

- [x] 2.1 결정적 RED(Acceptance 1): 사본(git 밖, 실제 저장소 아님 단언)에서 중복 전달 변형 둘 → 고치기 전 시험은 통과, 새 단언은 수 문구로 실패. 하네스는 `analysis/harness/` 에 커밋(a229 `copy_harness.py` 방식), 결과 `analysis/red.out.txt`. — `analysis/harness/copy_harness.py`(원본은 `__file__` → `git rev-parse --show-toplevel` 로 유도, 사본 `/tmp/claude-1000/a237-red/<이름>`, 뿌리 · 대상이 git 밖임을 「not a git repository」 문구로만 통과시키는 fail-closed 단언, 지우는 것 없음). `red.out.txt`(r2, 새 시험 sha `1df5d29c…`): [none] 옛 10/10 · 새 10/10 PASS(rc 0), [dup-frame] 옛 10/10 PASS · 새 10/10 `events = 5, want exactly 4 — a frame was delivered or counted more than once (or lost)`(rc 1), [observe-double] 같음(rc 1), 「timed out」 0. r1 은 기대값을 `len(a237Frames)` 로 써서 dup-frame 에서 수 단언이 안 걸렸음(review.md) — 리터럴 4 로 고침.

## 3. GREEN

- [x] 3.1 새 단언(관측 프레임 정확히 4 · refresh 정확히 3). 새 시험 함수 · 새 파일 우선 — 기존 함수를 고치면 FLM 번들(`scaffold_analysis.py`)과 이유. 한글 주석(왜 정확히 4 인지 — 서버가 넷을 보내고 막힘). — 새 파일 `internal/filldetect/a237_live_sse_exact_count_test.go` 의 새 함수 `TestListenObservesExactlyTheFramesOfALiveSSEStream`(기존 함수 본문 0 줄 변경 → FLM 번들 불요). 서버가 넷을 보낸 뒤 스트림을 닫고, `push.WithLogger` 가 스트림 끝(재연결 전 logf, `internal/push/listen.go` 123-131)에서 Stats 를 떠 두고 청취 ctx 를 취소해 재연결을 막음(134-136) — 중복 프레임이 단언 뒤에 도착하는 타이밍이 없음. gofmt · vet 깨끗.
- [x] 3.2 Acceptance 2 · 3 실행 원문 `analysis/verify.out.txt`(`-count=200` · `-race -count=50` · 패키지 무태그 · `tossos_testseams` · `check_analysis.py` · 생산 Go diff 0). — HEAD `f6c869cb7` 에서: `-count=200` PASS 200/200(rc 0), `-race -count=50` PASS 50/50 · DATA RACE 0(rc 0), `go test ./internal/filldetect/...` 무태그 · `tossos_testseams` 둘 다 ok(rc 0), `check_analysis.py` 첫 실행 rc 1(review.md 표지 없음) → `review.md` 「Function Logic Map: not-applicable」 뒤 rc 0(required 0, 「evidence complete or diff-proven exempt」), strict valid, 생산 Go diff 빈 출력. 다섯째 프레임이 올 수 없는 이유는 `review.md` 「구현 선택」.

## 4. 리뷰 · 종결

- [x] 4.1 gstack review → 처분, `review.md`. 변이 원장 · 다중 적대 리뷰 `not-applicable — 시험 전용, 게이트 판정 불변`. — 재부팅 뒤 다시 1회(Testing · Maintainability · 적대 패스, Codex 는 네트워크 금지로 생략): 지적 7, 기각 2(R3 · R4) · 잔여 5(R1 refresh 단언 RED 미실측 · R2 재연결 중복 미커버 · R5~R7 하네스 Low), 수용해 고친 것 0 — 시험 파일 편집 0, 생산 제안 0(`review.md` 「4.1」).
- [x] 4.2 Manager 독립 검증. — HEAD `0426a3dd8`: 새 시험 `-count=200` 200/0 · `-race -count=50` 50/0 · DATA RACE 0, 패키지 무태그 · testseams ok, 생산 diff 0, 독립 변이 6(`analysis/harness/manager_mutate.py`) = 결정적 CAUGHT 5 · m4(큐 이중 삽입) 399/400, R1 수용(시험 불변) — `review.md` 「4.2」.
- [x] 4.3 종결(사용자 승인 범위): 완료 게이트 → archive(`--skip-specs`) → Story 경로 · PM sync → push. main 병합은 Manager(직전에 「새로 시작한 작업 있나」 확인).
  — 종결 준비(2026-12-08): origin/main `d4370ab21` 기준 0 뒤 · ⑤ required 0 · 착지 기록 불가(`--record-landing` rc 1, 고정 번들 0). 게이트 ② 가 이 줄도 세므로 여기서 체크(a236 4.1 선례) — 게이트 · archive · push 결과는 이 체크 뒤 커밋에 기록. CI 없음(워크플로는 의도적으로 꺼져 있음).
  — 결과: 게이트 r1 `GATE_RC=0`(HEAD `5c09f5ab5`, 11단계 전부 OK, 재실행 없음 — `review.md` 「완료 게이트」) → `openspec archive … --skip-specs -y` rc 0(`openspec/specs/` 변경 0) → Story 경로 archive 로 · PM `--check` rc 0 · `openspec validate --all` 52 passed · 0 failed(strict 4/52, advisory). 하네스 둘(`copy_harness.py` · `manager_mutate.py`)은 `__file__` → `git rev-parse --show-toplevel` 로 원본을 유도하고 `openspec` 경로 문자열 0 — 새 경로에서 실제 재실행은 안 함.
