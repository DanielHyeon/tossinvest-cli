# a205 tasks

> 사용자 지시 2026-11-27(두 시장 모두 5s → 2s, 개발 · 시험 · 리뷰 · 커밋 · push 까지). 배포 · `make image` · 엔진 교체 · 운영 토글 · main 병합 · archive 는
> 사람 승인 별도 — 이 change 의 작업 브랜치에서 하지 않음. High-risk(손절 · 익절 관측 경로).

## 1. 계약 · 증거

- [x] 1.1 Story `STORY-TOS-a205` → FEAT-TOS-009, registry · PM generated 갱신, `--check` rc 0
- [x] 1.2 proposal · design(D1~D6) · exit-policy spec 델타 · `openspec validate a205-exit-observation-2s --strict` rc 0
- [x] 1.3 `base-commit.txt`(`e2921fc00`) 고정
- [x] 1.4 CodeGraph 1.6.0 hard evidence · CodeGraphContext not-applicable 사유 · evidence reconciliation(`analysis/code-context/`)
- [x] 1.5 분기 주장 AST 근거 7개(`analysis/ast-evidence/claims.md` C1~C4)
- [x] 1.6 편집할 기존 시험 함수 3개(r1 #1 뒤 1개 추가)의 FLM/BTM 번들(`analysis/function-logic/`), Pre-Edit 선언(`review.md`)

## 2. RED → GREEN

- [x] 2.1 사전 탐침: 상수만 2s 로 바꾼 엔진 패키지 시험 rc 0(406.7s) — 엔진 시험 함수 편집 불필요 확인 뒤 상수 되돌림
- [x] 2.2 RED: `internal/app/engine/a205_exit_observation_interval_test.go`(기본 2s · 옵션 없는 관측자 2s · 하한가 예산 읽기 1s · 사전조회 1s) ·
      콘솔 두 시험 기대값 2s(+ r1 #1: 개요 재로드 시험 횟수 10 → 16) — 실패 출력 `analysis/verify/red.txt`
- [x] 2.3 GREEN: `DefaultExitObservationInterval` · `lineRefreshInterval` · `engineRuntimeInterval` 2s, 주석(outage 「four intervals」 · a197 시한 근거) — 출력 `analysis/verify/green.txt`
- [x] 2.4 FLM 번들 갱신(GREEN 뒤 AST 재추출) · `check_analysis.py --change a205-exit-observation-2s` 결과 기록

## 3. 검증 · 리뷰

- [x] 3.1 대상 시험: `go test ./internal/app/engine/... ./internal/console/...`, `cmd/tossctl`, `make lint`, 엔진 · 콘솔 태그 시험(`make test-seams` 범위 중), `make test-race` 의 엔진 목록 — 원문 `analysis/verify/`
- [x] 3.2 gstack review(적대적 Eng 관점, 작성자와 다른 계열 — Codex) 최대 2회차, 지적 · 처분 `review.md`(새 가드 추가 금지)
- [x] 3.3 커밋 전 `git diff --cached --name-only` 전수 확인, 브랜치 push

## 4. 사람 승인 뒤 (이 change 범위 밖에서 사람이 시작)

- [x] 4.1 배포 — a207 · a209 이미지로 배포됨(a205 전용 `make image CHANGE=a205-exit-observation-2s` 없음, 교체 창은 이 기록에서 재지 않음)
  - 착지 `ae025f919` 는 a207 이미지 커밋 `baeddfe31`(image `ec3b4aaa9117`, 생성 2026-11-28T10:00:40+09:00 — 먼저 릴리스)과 현재 릴리스 a209 이미지 커밋
    `8db0463b7`(image `0c4c813eb033`)의 조상(`merge-base --is-ancestor` 둘 다 rc 0). `tossos-tossos-1` · `tossos-httpapi-1` 둘 다 `0c4c813eb033`
    = `tossos:a209-console-exit-evidence-counts-arming-rows-only-8db0463b7`, 컨테이너 생성 2026-11-28 20:18:08 · 20:17:55 KST — 원문 `analysis/a205_deploy.out.txt`(20:05 KST 읽기).
- [x] 4.2 교체 뒤 `exit_states.last_observed_at` 간격이 ≈2.1s 인지 읽기 전용으로 확인, journal.db 성장 관찰(R3)
  - **주기 확인 — 2s 주기로 돎. 예측보다 김, 원인 미측정.** Manager(스크립트 `analysis/a205_manager_cadence_0815.py`, 출력 `analysis/a205_manager_0815.out.txt`):
    쉘 08:15:29~08:16:18 KST(폴링 40초, 전체 약 49초), 갱신 행 4, 간격 66 — min 2.12 · p50 2.29 · p90 2.35 · max 2.37 s.
    design F1 예측 p50 = 2 + (5.083 − 5) = 2.083s 대비 +0.21s, 예측 범위 상한 2.16s 대비 +0.13s.
    재측정(`analysis/a205_measure.py cadence 40`, 18:56 KST, 갱신 행 1, 간격 19): min 2.07 · p50 2.08 · p90 2.09 · max 2.15 s(`analysis/a205_measure.cadence.out.txt`).
    교란 요인 둘 — 어느 쪽도 단정하지 않음: (1) 갱신 행 수 4 대 1, (2) Manager 창이 거절 반복 구간 시작(첫 `PROPOSAL_REFUSED` · 첫 비압축 LADDER_PARTIAL 08:15:50,
    `analysis/a205_measure.growth.out.txt`)과 겹침 — 그 창 안 PLACE 13 건 전부 `opposite_pending_order_exists` 거절(`analysis/a205_measure.places.out.txt`).
    최대 표본 간격 2.37s 는 짧은 두 창의 관측 최댓값이지 상한이 아님(5s 때 관측 약 5.1s).
  - **R3 관찰 — 판정 기준 없는 관찰 과제**(design R3 은 상한을 정하지 않았음 — PASS · FAIL 아님). 두 checkpoint 시점(db mtime 08:16:02 · 18:34:02 KST,
    Manager 출력) 사이 db 크기 차 +4,366,336 B(68,947,968 → 73,314,304 B). 하루 성장률은 주장하지 않음.
    checkpoint · WAL 재시작 직접 증거(`analysis/a205_measure.wal.out.txt` 원 출력): 19:09:17 db mtime 19:08:52 · WAL checkpoint 순번 112 · mxFrame 11 →
    19:43:17 mxFrame 984 → 19:44:17 db mtime 19:43:50 · 순번 113 · mxFrame 12. WAL 파일 크기가 일정한 것은 최고 수위라 증거로 쓰지 않음.
    `exit_events` KST 일별 행: 11-24 5 · 11-25 244 · 11-26 79 · 11-27 239 · 11-28 0 · 11-29 0 · 11-30 1,204(20:05 KST 까지 부분일) —
    11-30 중 거절 반복(`PROPOSAL_REFUSED`) 535(PLACE 사유 `opposite_pending_order_exists` 534 + `dispatch_rejected_by_broker` 1) + 압축 행 531(JSON 0 B).
    같은 조건의 5s 기준선이 없음(2.5배 여부는 재지 못함). 압축 안 된 recomputed 행 스냅숏 JSON 행당 6,246~6,314 B → a207 압축이 없었다면 약 3.3 MB 더(추정).
    미국 세션 몫은 재지 않음 → `docs/ROADMAP.md` 「a205 이월」 R3.
  - a207 이월 관측(같은 읽기에서 얻음 — 이 change 의 판정 아님, 정본 `review.md` 「종결 기록」 · `docs/ROADMAP.md` 「a207 이월」):
    압축 행 531/531 이 생산 압축 술어를 만족, 압축 안 된 무장 행 12 는 0/12. engine.log `exit.proposal_unblocked` 3건이 원장의 해소 3건과 하나씩 맞음
    (`analysis/a205_unblock_log.out.txt`). 원격 수신만 미측정.
- [x] 4.3 `make gate CHANGE=a205-exit-observation-2s` → archive
  - 사용자 「네 돌리세요」(2026-11-30 — a205 종결 · 게이트 진행). 착지 `ae025f919`(기존 `landed-commit.txt` — `check_analysis` required 3 evidence complete,
    재기록 불필요) → `git merge origin/main` 불필요(origin/main = 브랜치 base `9443af467`, rebase 아님) → 이 체크 · tracker 재생성 → sdd-sync → gate → archive.
    gate 결과는 `review.md` 「완료 게이트」.
