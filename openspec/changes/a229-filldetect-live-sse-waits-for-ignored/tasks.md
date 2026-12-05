# a229 tasks

> 착수 2026-12-05(base `56291c86b`, 브랜치 `test/a229-filldetect-live-sse-waits-for-ignored`, worktree `/home/daniel/tossos-work/a229`).
> 사용자 「1번으로 진행해」(2026-12-05, a227 · a228 종결 보고의 후속 후보 1). 시험 전용 change.

## 1. 계약

- [x] 1.1 Manager: proposal · tasks · review(freeze 경량), AST 산출물 `analysis/ast-evidence/`(시험 함수 + `Hints.Observe` · `Listen` · `Run` · `work`), 기억 회고(Hindsight a227 교훈 6).
- [x] 1.2 Story `STORY-TOS-a229` 등록(도구 · 시험 선례 a202 의 feature), tracker 재생성 + `--check`, strict validate. — `docs/pm/portfolio/stories/STORY-TOS-a229.yaml`(FEAT-TOS-001 · `_registry.yaml`), `generate_master_tracker.py --check` rc 0, `openspec validate … --strict` valid.

## 2. RED

- [x] 2.1 FLM 번들: `scaffold_analysis.py --change a229-filldetect-live-sse-waits-for-ignored --file internal/filldetect/hints_test.go --func TestListenConsumesALiveSSEStream` → ast.json · risk-pattern-report · FLM · BTM 을 채움(TODO 0). — `analysis/function-logic/internal-filldetect--testlistenconsumesalivessestream/`(편집 전 ast.json revision base, sha `6d8504ca…`; risk 매칭 0), `check_analysis.py` rc 0(required 0 — 편집 전).
- [ ] 2.2 결정적 RED 하네스(Acceptance 1): 사본(git 밖, 실제 저장소 아님 단언)에서 넷째 프레임 앞 지연 → 현재 시험 FAIL 원문. 하네스는 `analysis/harness/` 에 커밋, 결과 `analysis/red.out.txt`.

## 3. GREEN

- [ ] 3.1 320 행 대기 조건 `Refreshes >= 3 && Events >= 4`(한글 주석: 왜 Events 를 기다리는지 — 같은 잠금 구간).
- [ ] 3.2 같은 하네스로 지연 사본 PASS, 반증 사본(Acceptance 2) FAIL 문구 확인 → `analysis/green.out.txt`.
- [ ] 3.3 Acceptance 3 · 4 실행 원문 `analysis/verify.out.txt`. FLM 번들 갱신(편집 후 source hash).

## 4. 리뷰 · 종결

- [ ] 4.1 구현 적대 리뷰(별도 에이전트) → 처분 → gstack review → 처분, `review.md`. 변이 원장 · 다중 적대 리뷰 `not-applicable — 시험 전용, 게이트 판정 불변`.
- [ ] 4.2 Manager 독립 검증.
- [ ] 4.3 착지 기록(필요 시) → origin/main merge → 완료 게이트(사용자 승인 범위) → archive(`--skip-specs`) → Story 경로 · PM sync → `openspec validate --all` → push. Manager main 병합.
