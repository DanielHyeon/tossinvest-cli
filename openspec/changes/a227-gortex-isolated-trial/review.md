# a227 Review

## Freeze r1 (2026-12-05, 원문 `analysis/review/freeze-r1.md`)

판정 BLOCKER 1 · P1 2 · P2 5 · P3 7.

| 발견 | 처분 | 반영 |
|---|---|---|
| B1 `--ro-bind / /` 래퍼가 unix 소켓(docker · dbus · tossctl) · 호스트 PID 를 막지 않음 | 수용. Manager 실측: docker `_ping` `OK rc=0`, PID 693. 좁힌 래퍼에서는 소켓 없음, PID 4 | D1 필요 경로만 · `--unshare-all`, D2 격리 단언 |
| P1-1 색인 완료 전에 질의할 수 있음 | 수용 | D5 완료 증거 · 예열 · 시한 · 출처 등급 · 「미완료」 |
| P1-2 판정 칸 미정, FP 범주 미정, 여유폭 없음 | 수용 | D7 판정 칸 하나 · 분모 제외 범주 · 놓친 엣지 ≥ 10 |
| P2-1 `config.yaml` 은 `mcp.tools` 를 안 읽음, preset 이 allowlist 와 합쳐짐, 부분집합 단언은 빈 집합도 통과 | 수용 | D2 preset 없음 · `.gortex.yaml` deny · 같음 · ToolEffects · 거절 단언 |
| P2-2 하네스가 시험 변형 · 외부 시험 패키지 · 제네릭 · init 을 못 다룸 | 수용 | D3 |
| P2-3 `IssueReduction` 모호, 「호출자 ≥ 1」 편향, 미시 재현율 쏠림 | 수용 | D4 명시 · 필터 제거, D6 최대 함수 뺀 값 |
| P2-4 래퍼 밖 단계와 그 env 미정 | 수용 | D1 래퍼 밖 단계 목록 |
| P2-5 `$ISO` 전체 rw | 수용 | D1 `bin/` · `etc/` 읽기 전용 |
| P3-1 디스크 추정 없음 · a227 에 `.codegraph` 없음 | 수용 | D6 디스크 예산, D5 init |
| P3-2 「HEAD = base」 불가능 | 수용 | D5 Go diff 0 |
| P3-3 CodeGraph JSON 처리 규칙 | 수용 | D5 |
| P3-4 3-2 clone vs D1 archive, `gortex-src/` 미커밋 | 수용 | design 머리말 우선 규칙, 위험 |
| P3-5 `tar -t` 판정 없음, 두 출처 = 둘 다 GitHub | 수용 | 위험 |
| P3-6 gh 상태 · `GIT_CEILING_DIRECTORIES` · git init 전역 설정 | 수용 | D1 |
| P3-7 하네스가 어떤 게이트에서도 안 돎 | 수용 | D3 자기 시험 기록 |
