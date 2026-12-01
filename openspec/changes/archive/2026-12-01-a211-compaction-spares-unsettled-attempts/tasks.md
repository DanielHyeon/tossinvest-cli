# a211 tasks

> 사용자 지시 2026-12-01 「1번 후속 진행」: a206 종결 리뷰가 찾은 정비 대상 술어 결함 수리와, 같은 명령의 audit · 시험 · 운영 문서 이월.
> High-risk(원장). 운영 저널 실행 · 엔진 정지 · 배포는 이 change 밖, 사람 승인. 리뷰 최대 2회차, 리뷰가 낸 새 가드 · 새 정책은
> Manager 결정 전 구현 금지.

## 1. 조사 · 계약(Manager)

- [x] 1.1 기억 회고: `scripts/memory-recall.sh` 파일 0 · GBrain 0, Hindsight `tossos-dev-episodes` 는 a206 종결 교훈(2026-12-01 retain)뿐
- [x] 1.2 호출자 · 시험 열거: CodeGraph 1.6.0(primary sync 뒤) · `rg` 전수 → `analysis/code-context/evidence-reconciliation.md`
- [x] 1.3 분기 주장 AST 근거(`analysis/ast-evidence/claims.md` C1~C7, ast 셋, base `26c0603c7`)
- [x] 1.4 proposal · design · position-ledger spec 델타(MODIFIED 2), Story `STORY-TOS-a211` → FEAT-TOS-009, `base-commit.txt`
- [x] 1.5 `openspec validate a211-compaction-spares-unsettled-attempts --strict` valid · PM `--check` current(2026-12-01)
- [x] 1.6 proposal-freeze 리뷰(적대적 1 + gstack 1) → `review.md`, Manager 판정 — 1회차 둘 다 no(P2 6 · 3), 2회차 둘 다 yes · 지적 반영 → **freeze**(2026-12-01, `review.md` §2)

## 2. 구현(Opus — 1.6 뒤)

- [x] 2.1 **전제 P 증명**(design D2): 닫힌 · 완료 포지션의 exit intent 에 새 attempt 가 생기는 경로가 없음을 CodeGraph 호출자(`Prepare` ·
  exit intent 생성 · 기동 따라잡기) + `tools/logic-map` AST 로 보임 → `analysis/ast-evidence/premise-p.md`. **증명 못 하면 멈추고 Manager 에게 돌아옴**
- [x] 2.2 RED: design D4 의 T1 · T2 · T3 · T6 · T7 · T8(백업 전) · T9 · T10 이 base 코드에서 실패함을 기록(실패 출력 원문 → `analysis/red.out.txt`)
- [x] 2.3 GREEN: D2 술어 변수 · 주석, D3 시작 줄 · 모든 경로 끝 줄 · `open` seam · 도움말, D4 픽스처 U 이동(공유 `insertAttempt` 는 그대로). T4 · T5 · T8(busy) 함께
- [x] 2.4 FLM 번들: 본문이 바뀐 기존 함수마다(`runEngineExitEvidenceCompact` · `productionExitEvidenceCompactDeps` · `newEngineExitEvidenceCompactCmdWithDeps` ·
  고친 시험 함수 · `newA206Fixture`), `check_analysis.py --change a211-compaction-spares-unsettled-attempts` rc 0
- [x] 2.5 변이 원장 D5(M1~M9) → `analysis/mutation-ledger.md`, 사본 하네스 무변이 대조군 GREEN 확인 후
- [x] 2.6 대상 시험(`go test ./internal/journal/ ./cmd/tossctl/` 의 a206 · a211 시험) · `make lint` · `make test-seams` 의 해당 패키지
- [x] 2.7 D6 runbook — `docs/operations.md` 의 a206 「실행 금지」 줄을 절로 교체, ROADMAP 「a206 이월」 행 갱신(수리 · 시험 · 시작/끝 줄 · runbook = a211,
  실패 summary 0 값 = a211 비목표)
- [x] 2.8 적대적 리뷰(구현자와 다른 에이전트) → gstack review, 최대 2회차, `review.md`
  — 적대적 1회차 merge-ready yes(P3 3 반영) · gstack 1회차 no(8건 처분) · 2회차 yes(3건 처분), 기록 `review.md` §3
- [x] 2.9 Manager 검증(diff · 시험 원문 · 변이 원장)
  — 2026-12-01 Manager: HEAD `1ddaa1c6f` = remote, gstack 1회차 뒤 production Go 변경 없음, `-run 'A206|A211'` 두 패키지 ok,
  `check_analysis` evidence complete

## 3. 종결(Opus — 2.9 뒤, 게이트는 사람 승인)

- [x] 3.1 착지 기록 → origin/main merge → tracker → `make sdd-sync` → `make sdd-check` → `make gate CHANGE=a211-compaction-spares-unsettled-attempts`
  — 사용자 「게이트 승인」(2026-12-01). 착지 `62a76889f`(커밋 `de8d41a31`, `check_analysis` required 5 evidence complete) → `git merge origin/main`
  (Already up to date — origin/main = base `26c0603c7`, rebase 아님) → 이 체크 · tracker 재생성 → sdd-sync → sdd-check → gate.
  게이트 2단계가 자기 change 의 미완료 줄도 세므로 gate 전에 체크함(a206 3.3 선례). gate 결과는 `review.md` 「완료 게이트」
- [x] 3.2 archive · Story 경로 · push(feature 브랜치), Manager main 병합
  — gate PASS 뒤 archive · Story 경로 · push(feature 브랜치)는 종결 구현자, **main 병합은 Manager(대기)**. gate 2단계 때문에 gate 전에 체크함

운영 반영(수정된 바이너리로 정비를 다시 돌리는 일)은 이 change 의 범위가 아니다 — 필요해지면 사람 승인으로 따로 한다.
