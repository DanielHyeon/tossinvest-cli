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

- [x] 4.1 `make image CHANGE=a205-exit-observation-2s` · 닫힌 창에서 엔진 교체(design 「배포」)
  - 결과(2026-11-30 종결 1단계 기록): **a205 전용 `make image` 없이 a207 · a209 이미지로 배포됨.** 착지 `ae025f919` 는
    a207 이미지 커밋 `baeddfe31`(`tossos:a207-blocked-exit-retry-dedupe-baeddfe31`, image `ec3b4aaa9117`, 생성 2026-11-28T01:00:40Z — 먼저 릴리스)과
    현재 릴리스 a209 이미지 커밋 `8db0463b7` 의 조상(`git merge-base --is-ancestor` 둘 다 rc 0).
    `docker ps` · `docker image inspect` 읽기(2026-11-30 18:54 KST): `tossos-tossos-1` · `tossos-httpapi-1` 둘 다 image `0c4c813eb033`
    = `tossos:a209-console-exit-evidence-counts-arming-rows-only-8db0463b7`(47시간 가동). 교체 창은 이 기록에서 다시 재지 않음.
- [x] 4.2 교체 뒤 `exit_states.last_observed_at` 간격이 ≈2.1s 인지 읽기 전용으로 확인, journal.db 성장 관찰(R3)
  - **주기 확인 — 예측보다 p50 +0.13s, 원인 미측정.** Manager 2026-11-30 08:15~08:16 KST, 0.25s 폴링 40초: 값이 바뀐 행 4, 간격 66 —
    min 2.12 · p50 2.29 · p90 2.35 · max 2.37 s. design F1 예측(≈2.07~2.16s, US 1종목 근거)보다 p50 이 약 0.13s 김 — 4행이라 처리시간이 늘었다는
    추정이고 원인은 재지 않음. 5s 때 중앙 5.083s, 최대 표본 간격 약 5.1s → 약 2.4s. 재측정(같은 방법을 커밋한 `analysis/a205_measure.py cadence`,
    2026-11-30 18:56 KST, 바뀐 행 1, 간격 19): min 2.07 · p50 2.08 · p90 2.09 · max 2.15 s — 1행일 때는 F1 예측 범위 안
    (`analysis/a205_measure.cadence.out.txt`). 행 수와 처리시간의 관계는 두 표본뿐이라 원인 증명 아님.
  - **R3 관찰 — 판정 기준 없는 관찰 과제**(design R3 은 성장률 상한을 정하지 않았음 — PASS · FAIL 아님). journal.db 08:16 KST 68,947,968 B →
    18:34 KST 73,314,304 B(+4,366,336 B, KR 정규 · NXT 하루 — Manager), 18:55 재측정 같은 값 · page_count 17,899 · page_size 4,096 · freelist 0,
    WAL 4,564,992 B 일정(checkpoint 동작). 11-30 KST `exit_events` 1,204 행 중 막힘 에피소드가 거절 반복 535 + 압축 행 531(JSON 0 B).
    압축되지 않은 recomputed 행 스냅숏 JSON 은 행당 약 6.2~6.3 KB 라 a207 압축이 없었다면 약 3.3 MB 가 더 쌓였을 것(추정).
    미국 세션 몫은 재지 않음(18:55 기준). 원문 `analysis/a205_measure.growth.out.txt`.
- [ ] 4.3 `make gate CHANGE=a205-exit-observation-2s` → archive
