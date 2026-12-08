# a238 tasks

> 착수 2026-12-09(base `d645ccde4`, 브랜치 `test/a238-refresh-call-count`, worktree `/home/daniel/tossos-work/a238`).
> 사용자 「후속 시험 전용 change로 승인. 이름 `a238-refresh-call-count`, 생산 코드 0줄」(2026-12-09 03:38). 시험 전용 change.

## 1. 계약

- [x] 1.1 Manager: proposal · tasks, 생산 함수 AST 산출물 `analysis/ast-evidence/Hints.work.ast.json` · `Hints.Run.ast.json`(base `d645ccde4`). 기억 recall(Hindsight `tossos-dev-episodes` · ai-memory) — a229 · a235 · a236 종결 교훈(⑤ 는 required 0 이어도 review.md 의 「Function Logic Map: not-applicable」 표지 필요 · 새 파일만 더한 change 는 `--record-landing` 불가 · 게이트 ② 는 미완료 체크박스를 셈).
- [x] 1.2 Story `STORY-TOS-a238` 등록(a237 선례 — FEAT-TOS-001 · `_registry.yaml`), tracker 재생성 + `--check`, strict validate. — `docs/pm/portfolio/stories/STORY-TOS-a238.yaml`(FEAT-TOS-001 · `_registry.yaml`, found_by = a237 외부 리뷰 E1 · 사용자 승인 2026-12-09 03:38), `generate_master_tracker.py --check` rc 0, `openspec validate a238-refresh-call-count --strict` valid.

## 2. RED

- [ ] 2.1 결정적 RED(Acceptance 1): 사본(git 밖, 실제 저장소 아님 단언)에서 세 변형(계수 앞 이중 호출 · 계수 뒤 이중 호출 · 토픽 바꿔 넘김) → a237 시험은 통과, 새 시험은 수 · 토픽 문구로 실패. 하네스는 `analysis/harness/` 에 커밋(a237 `copy_harness.py` 방식 + 메모리 상한), 결과 `analysis/red.out.txt`.

## 3. GREEN

- [ ] 3.1 새 시험(가짜 refresh 호출 정확히 3 · 토픽마다 정확히 1). 새 파일 `internal/filldetect/a238_refresh_call_count_test.go` 의 새 함수. 한글 주석(왜 그 시점의 호출 수가 최종인지).
- [ ] 3.2 Acceptance 2 · 3 실행 원문 `analysis/verify.out.txt`(`-count=200` · `-race -count=50` · 패키지 무태그 · `tossos_testseams` · `check_analysis.py` · 생산 Go diff 0).

## 4. 리뷰 · 종결

- [ ] 4.1 gstack review → 처분, `review.md`(「Function Logic Map: not-applicable」 표지 포함). 변이 원장 · 다중 적대 리뷰 `not-applicable — 시험 전용, 게이트 판정 불변`.
- [ ] 4.2 Manager 독립 검증(독립 변이 · 반복 실행).
- [ ] 4.3 외부 리뷰 1회(Codex, **archive 전**) → 처분을 `review.md` 에.
- [ ] 4.4 종결(사용자 승인 범위): 완료 게이트 → archive(`--skip-specs`) → Story 경로 · PM sync → push.

main 병합은 archive 뒤 Manager 가 한다(직전에 「새로 시작한 작업 있나」 확인) — 게이트 밖이라 체크박스 없이 적음. CI 없음(워크플로는 의도적으로 꺼져 있음).
