# a207 tasks

> 사용자 목표: 막힌 청산 재시도가 반복 기록 · 반복 알림을 만들지 않게 함. 재시도 빈도 · 즉시성은 바꾸지 않음(§0.3).
> 1단계(이 커밋)는 조사 + 제안만이며 생산 코드 변경 0. 2단계는 proposal 「사람이 결정할 것」이 정해지고 READY 가 된 뒤 시작함. High-risk(청산 · 원장).

## 1. 조사 · 계약(1단계)

- [x] 1.1 기억 회고: `scripts/memory-recall.sh`(결과 0) · Hindsight `tossos-dev-episodes`(직접 선례 0) · ai-memory(세션 기록뿐 — 결정 페이지 0)
- [x] 1.2 반복 경로 AST 열거 21 개(`analysis/ast-evidence/claims.md` C1~C12)
- [x] 1.3 쓰기 · 읽기 · 알림 지점 조정: CodeGraph 1.6.0 callers · `affected --filter '*_test.go'` · `rg`(`analysis/code-context/evidence-reconciliation.md`)
- [x] 1.4 운영 저널 읽기 전용 사본 집계(`analysis/a207_measure.py` · `.out.txt`) · 압축 판정 질의 비용(`analysis/a207_latency.py`), 사본 삭제
- [x] 1.5 proposal · design · exit-policy spec 델타, Story `STORY-TOS-a207` → FEAT-TOS-009, `openspec validate --strict` · PM `--check`
- [x] 1.6 경량 리뷰 1회(`review.md`)

## 2. 구현(2단계 — READY 뒤)

- [x] 2.1 사람 결정 1~6 반영(2026-11-27 승인), `base-commit.txt` = 9d694ffb3 고정, Pre-Edit 선언(review.md), design D8 앵커 계약 + a206 브랜치 술어 반영(3b1159dd7)
- [x] 2.2 FLM 번들 6: `appendExitEventTx` · `hydrateExitEventEvidence` · `ExitObserver.release` · `ExitObserver.submit` · `ExitObserver.endExitOrderCycle` · `reasonText`(recordExitJudgementTx 는 편집하지 않음 — 압축 판정을 appendExitEventTx 로 옮김, review.md Pre-Edit)
- [x] 2.3 RED: T1~T8 + 콘솔 문구(`analysis/tdd/red-*.txt` — 상수 · 사건 종류 · 빈 함수만 먼저 둬 단언 실패로 RED)
- [x] 2.4 GREEN: D1~D4(journal 압축 · 리더 · 질의 실패 시 전체 행) → D5(release 메모리 셈) → D6(해소 알림) · 콘솔 문구(`analysis/tdd/green-*.txt`)
- [x] 2.5 변이 원장(`analysis/mutation-ledger.md`): 1 회차 13/15 CAUGHT(M6 · M6b 생존 → 조건 단순화), 최종 16/16 CAUGHT, M10 구조상 NA
- [x] 2.6 선택 시험(journal 전체 · engine exit 관련 -run · console · operatorview · obs · execgw -run A166|Replay · 태그 시험 해당분) · `make lint` · `check_analysis.py` — review.md 「2단계 시험 기록」
- [x] 2.7 다중 적대 리뷰(Codex 보이스 둘 r1 — P1 0 · P2 5 · P3 2, r2 — 해소 확인 · P3 1, 상한 도달) — review.md

## 3. 사람 승인 뒤(이 change 밖에서 사람이 시작)

- [x] 3.1 main 병합 · `make image` · 엔진 교체(두 시장 닫힌 창)
  - 결과(2026-11-29 종결 1단계 기록): 착지 `857394ff4` 는 main(`7a315e301`)의 조상(`git merge-base --is-ancestor` rc 0).
    a207 이미지 `tossos:a207-blocked-exit-retry-dedupe-baeddfe31`(image `ec3b4aaa9117`, 생성 2026-11-28T01:00:40Z)이 먼저 릴리스로 배포됐고,
    2026-11-28 저녁 a209 이미지로 교체되며 롤백 핀으로 남음(Manager 확인). 교체 창은 이 기록에서 다시 재지 않음.
    `docker ps`/`docker inspect` 읽기 재확인(2026-11-29): `tossos-tossos-1` · `tossos-httpapi-1` 둘 다 image `0c4c813eb033`
    = `tossos:a209-console-exit-evidence-counts-arming-rows-only-8db0463b7`, 기동 `tossos-tossos-1` 2026-11-28T11:18:09Z · `tossos-httpapi-1` 11:17:55Z. a209 는 a207 을 포함함(조상).
- [x] 3.2 **[처분 2026-11-29] 미측정 이월 — 사용자 결정(2026-11-29 「1·1·1」 1번). 운영 표본 0 이라 실측은 실행하지 않았다. `docs/ROADMAP.md` 「a207 이월」.** 운영 저널 읽기 전용 확인: 다음 막힘에서 압축 행 · 해소 알림 실측
  - **미측정 — 운영 표본 0, 사용자 결정으로 미측정 종결**(2026-11-29 「1·1·1」 중 1번). PASS · 확인이 아님.
    근거: Manager 가 운영 저널 `exit_events` 를 python sqlite 읽기 전용으로 집계(2026-11-29 17:3x KST) — 마지막 행 2026-11-27T05:23:29Z,
    a209 교체 뒤 0 행. 마지막 행이 a207 이미지 생성 시각보다 앞서므로 a207 · a209 배포 뒤 막힌 청산 재시도 표본이 0 이고,
    압축 행 · 해소 알림은 운영에서 한 번도 관측되지 않음. 실측은 후속 관측(2026-11-30 월 이후)으로 넘김 — 담당 자리 `docs/ROADMAP.md` 「a207 이월」.
- [x] 3.3 `make gate CHANGE=a207-blocked-exit-retry-dedupe` → archive
  - 사용자 「a207·a209 게이트 승인」(2026-11-29). 착지 `857394ff4`(기존 `landed-commit.txt` — `check_analysis` required 6 evidence complete, 재기록 불필요)
    → `git merge origin/main` 불필요(origin/main = 브랜치 base `7a315e301`, rebase 아님) → 이 체크 · tracker 재생성 → sdd-sync → gate → archive.
    gate 결과는 `review.md` 「완료 게이트」.
