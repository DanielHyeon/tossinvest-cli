# a227 Review

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(생산 · 시험 모두). a227 의 Go 는 change 디렉터리 `analysis/_harness/` 의 새 파일뿐(`go test ./...` 밖). 재고정 base `c8d5f7908` 에서 gate ⑤ `check_analysis.py` 실측 「required 0 function(s) — judged at HEAD 60bdc938b923」.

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

## Freeze r2 (최종, 2026-12-05, 원문 `analysis/review/freeze-r2.md`)

판정 BLOCKER 0 · P1 1 · P2 6 · P3 7. r1 15 건 중 닫힘 6 · 부분 8 · 안 닫힘 1(P3-2 → V7 로 닫음). B1 은 D1 래퍼를 재현한 실측으로 닫혔다(소켓 0, docker 연결 실패, PID 4, 래퍼 안 `go list -deps -test -export` rc 0).

| 발견 | 처분 | 반영 |
|---|---|---|
| N1 [P1] Gortex 기본은 시험 파일을 type-check 안 함 | 수용 — env 추가, 판정 칸 유지 | V1 |
| N2 소켓 · 네트워크 단언이 공허할 수 있음 | 수용 | V2 양성 대조 |
| N3 embedded 는 항상 DEGRADED | 수용 | V3 |
| N5 정책 파일 쓰기 가능 | 수용 | V4 |
| N7 · N8 기준 2 쏠림 · 정규화 실패 · 실패 패키지 편향 | 수용 | V5 |
| N9 목록 밖 쓰기를 판정 못 함 | 수용 | V6 |
| N4 · N6 · N10 · N11 · N12 · N13 | 수용 | V7, proposal |

**Manager freeze(2026-12-05):** r2 가 최종 회차다. P1 1 은 env 한 줄과 단언으로 처분했고 재설계는 없다. 구현은 design v3(D1 ~ D7 + V1 ~ V7, V 가 우선) 기준이다.

## 구현 적대 리뷰 r1 (2026-12-05, 원문 `analysis/review/impl-review-r1.md`)

판정은 BLOCKER 0 · P1 0 · P2 0 · P3 7 이다. 리뷰어가 판정 칸 값(Gortex 256/257 · 256/287, CodeGraph 253/257, 기준 2 = 4 엣지 · 피호출 1)을 하네스 밖에서 다시 계산했고 같은 값이 나왔다. 정답 · 표본 시드 · 격리 대조 · 사전 고정(plan.md 수정 12:07:52 < 첫 질의 12:08:59)도 확인했다.
**처분은 보류한다.** 사용자 지적(기준선이 CGC 가 아니라 CodeGraph — Manager 설계 오류)으로 change 범위를 다시 정하는 중이고, P3 7 은 그 결정 뒤에 한꺼번에 처분한다.

**Manager 승인 — base 재고정 `8d49705f9` → `c8d5f7908`(2026-12-05, WORKFLOW 「사람 승인 base 재고정」 2, a225 선례와 같은 Manager 승인)**:
a227 은 `revision: current` 번들이 0 이라 착지를 기록할 수 없다(도구: 「no `revision: current` evidence pins a landing for this change」). 그래서 origin/main 병합 `154d220e5` 뒤 ⑤ 창
`8d49705f9..워킹트리` 에 a226 착지 몫 함수 3(`ExitObserver.externalBuyLog` · `ExitObserver.givebackFailed` · `a225OpsQueries`)이 들어와
`check_analysis.py --change a227-gortex-isolated-trial` 이 required 3 · rc 1 (judged at HEAD `77dace258`).
귀속 실측(1, 종결 에이전트): 옛 base 이후 자기 비병합 Go 커밋 2(`ddbc5ae56` · `ecb88533d`) — 둘 다 change 디렉터리 `analysis/_harness/` 의 새 파일이라 base 에 있던 함수 수정 0.
a227 비병합 커밋이 change 디렉터리 밖에서 고친 `.go` 0. 요구 함수 3 은 a226 커밋 `ddc4494c5` · `f89a7085f` · `5fb731eaa` 몫이다.
귀속 실측(1, Manager 독립): `c8d5f7908` 은 HEAD 의 조상, `git diff --name-only c8d5f7908 HEAD -- '*.go'` 중 a227 디렉터리 밖 0; 요구 함수 3 은 a226 착지 몫이고 a226 은 자기 게이트(GATE PASS 11/11)로 통과.
승인: base 를 `c8d5f7908`(병합한 origin/main)로 재고정, `base-commit.txt` 단독 커밋. 새 base 에서 required 0 은 커밋 뒤 도구로 확인한다.

## 완료 게이트 (5.1)

- **gate-r1 FAIL**(rc 2, HEAD `d8e2ce3b1`, 기록 `analysis/gate/gate-r1.*` · `75b3d1a16`): ①~⑦ OK(⑤ required 0), ⑧ `make test-seams` 에서
  `internal/filldetect` `TestListenConsumesALiveSSEStream` — `hints_test.go:322: ignored = 0, want 1 (the web-push frame)`. ⑨ ~ ⑪ 미실행.
  단독 `-tags tossos_testseams -count=300` 재현 0(`analysis/gate/filldetect-repeat-300.log`).
- **Manager 처분(2026-12-05) — 1회 재실행**(a222 `47d4b9671` 선례: 부하 → Manager 처분 1회 재실행). 근거: 실패는 a227 이 안 건드린
  internal/filldetect TestListenConsumesALiveSSEStream(Refreshes>=3 만 기다리고 Ignored 처리를 안 기다림 — 부하 의존 경합), 같은 코드가
  `c8d5f7908` 에서 a226 게이트 통과, 단독 -count=300 실패 0, a227 의 change 디렉터리 밖 Go diff 0. r2 도 같은 시험으로 FAIL 이면 재재실행 없이 멈춘다.
  재실행 직전 `/proc/loadavg`: `6.12 7.80 11.50 3/4341 280476`(20 코어, go test · gate 프로세스 0).
- 별도 후보(a227 범위 밖): `TestListenConsumesALiveSSEStream` 이 `Refreshes >= 3` 와 함께 `Ignored == 1` 까지 기다리도록 시험 수리.
