# a216 gstack review (`/review`) — 1회

- 대상: worktree `/home/daniel/tossos-work/a216`, branch `feat/a216-common-exit-policy-selection-reaches-the-engine`, HEAD `6b0a80086`, base `4552d55d9`(= origin/main)
- 일시: 2026-12-02, 리뷰어: Claude(Opus 5.5) 서브에이전트, gstack review skill(preamble 4e82fa4c839f)
- 방식: 읽기 전용. 코드 편집 · 커밋 · push · PR · 댓글 0. gstack Fix-First 의 AUTO-FIX/ASK 적용 단계는 **건너뜀**(호출자 제약) — 아래 항목은 전부 보고만.
- diff 규모: 전체 158 파일 +19,833/−57, 제품 코드(`internal/`·`cmd/`) 1,321 줄(시험 포함). openspec 증거 파일은 맥락으로만 읽음.

## 판정

**Pre-Landing Review: 9 issues (0 critical, 9 informational) — INCOMPLETE(브라우저 QA 재실행 안 함, 아래 「QA」).**

blocker 없음. 안전 불변식 위반 없음. 셋은 should-fix(표시 문구 1 · 시험 공백 2), 나머지는 nit 이거나 이미 수용된 위험을 보강한 것.

## 안전 점검(직접 확인)

| 항목 | 결과 | 근거 |
|---|---|---|
| 토글 OFF = 이전 동작 | 해당 토글 없음. config 가 비어 있으면 = RATCHET, 그대로 | `config/engine.go:357-361`, 엔진은 기동 때만 읽음 |
| 엔진 판정 · 주문 · 손절 경로 | 편집 없음. `Runtime` 응답에 읽기 전용 필드 2개만 추가 | `internal/app/engine/position_policy_command.go:129-130` |
| a166 census 함수(`NewContext`·`NewOrderPath`·`assembleEngine`) | 편집 없음 | diff 에 없음 |
| runtime config 변경의 audit | 기존 seam 으로 남김(잠금 · 원자 rename · audit). audit 은 best-effort | `cmd/tossctl/exitpolicysettings.go:22-41`(issues I2) |
| 사람 승인 없는 config 쓰기 경로 | 없음. HTTP API apply 는 훅 없이 돌고, 이 키는 원격에서 403 | `cmd/tossctl/httpapi.go:424`(빈 허용표), `:549`. Replayed 는 훅보다 앞에서 반환(`store.go:766-772`), 원장 M2·M4 CAUGHT |
| 훅 오류 = config 불변 | 성립. Save 는 rename 전에만 실패하고, rename 뒤 audit 실패는 nil 을 돌려줌 | `config/exit_policy_io.go:32-70`, `exitpolicysettings.go:31-40` |
| `ExitPolicy` 저장이 다른 필드를 지우는지 | 지우지 않음. 구조체 필드가 `CommonPolicy`·`Rejected` 둘뿐이고 `Rejected` 는 저장 안 함 | `config/engine.go:71-74` |
| 생산 Commander 가 훅을 버리는지 | 버리지 않음. 콘솔은 `*optimization.Store` 를 직접 받고, `actorCommander.Apply` 도 req 를 그대로 넘김 | `cmd/tossctl/console.go:252,433`, `store.go:699-701` |
| 주문 · 토글 · 승인 · 비상 청산 버튼의 즉시성 | POST 경로는 바뀌지 않음. `/optimization` GET 에 엔진 `Runtime` RPC 한 번이 늘었음(DB 안 씀, 상한 5초) | `a216_common_policy.go:193`, `positionpolicyrpc/runtime_unix.go:47`, `position_policy_cache.go`(Runtime 은 DB 를 만지지 않는다는 a081 근거) |
| 시험이 운영 파일을 만지는지 | 안 만짐. 새 시험은 전부 `t.TempDir()`, cmd/tossctl 시험 추가 0 | `a216_common_policy_test.go:40`, `a216_before_commit_test.go:46…` |

## 발견 (순위)

### Blocker
없음.

### Should-fix

**S1 — [INFORMATIONAL] (confidence 6/10) `internal/console/a216_common_policy.go:189-192`, `:168-175`: 이력에 키가 없는 상태를 「콘솔 선택 = RATCHET」으로 비교함**
- 무엇: `desired` 는 `Snapshot.Desired[commonPolicyKey]` 의 값만 보고 `Known=true` 로 만든다. 그래서 「키를 한 번도 적용한 적 없음」과 「빈 값으로 되돌림」이 같아진다. a216 이전 코드는 빈 desired 를 「config 로 대체」로 다뤘다(지운 `selectedCommonPolicy`).
- 실패 시나리오: config 를 a050 이전에 설정했거나 손으로 `Y` 를 넣었고 최적화로는 적용한 적이 없다. 그러면 엔진은 `Y` 로 돌고, 카드에는 이런 안내가 계속 뜬다: 「콘솔 선택(없음(기존 RATCHET))과 다음 기동 값(Y)이 다름 — 없음(기존 RATCHET) 를 엔진에 넣으려면 먼저 Y 를 적용해 맞춘 뒤 없음(기존 RATCHET) 를 적용(두 단계)」. 운영자가 이를 따르면 다음 기동부터 보호 정책이 RATCHET 으로 바뀐다. 사람의 preview · 승인 없이는 아무것도 바뀌지 않으니 오도하는 문구일 뿐이다(데이터 · 주문 영향 없음).
- design D3 과 spec 이 빈 desired 를 「아는 값」으로 다루므로 spec 위반은 아니다. 다만 5.2 에서 하는 운영 config 와 스냅숏 desired 대조에 이 상태가 있으면 문구가 틀린다.
- 수리(최소): `v, ok := page.Snapshot.Desired[commonPolicyKey]`. `!ok` 이면 두 단계 안내를 내지 않거나 「이력에 선택 없음」으로 바꿔 말함. 시험 한 줄.
- 출처: 적대 리뷰 F1, 부모가 코드로 재확인함.

**S2 — [INFORMATIONAL] (confidence 8/10) `internal/console/a216_common_policy.go:139-140`: 「floor-only 꺼짐」 갈래를 지키는 시험이 없음**
- 무엇: `Enabled=true`·`FloorOnlyExit=false` 인 시험 픽스처가 없다(`rg "floor-only 꺼짐|FloorOnlyExit: false" internal/console/*_test.go` → 0건). `config.floorOnlyIgnoredReason` 은 `!FloorOnlyExit` 이면 `""` 를 돌려준다(`a208_floor_only_ignored.go:14-15`).
- 실패 시나리오: 이 갈래를 지우거나 순서를 바꿔도 스위트는 초록이다. 그 상태로 배포되면 토글이 꺼져 있는데도 카드 · preview · 적용 안내가 「floor-only 유효 — 새 편입은 부분익절 없이 … 보호선 사본을 씀」이라고 말한다. 익절 동작을 거꾸로 말하는 문구다(High-risk 표시). `err != nil` 갈래도 시험이 없다. 시험 1(`TestA216ApplySavesTheConfigExactlyOnce`)은 Settings 를 배선하지 않아 결과 줄을 사실상 단언하지 않는다.
- 수리: `TestA216PreviewShowsTheRealBeforeAndFloorOnly` 에 `FloorOnlyExit=false` 단계와 Load 오류 단계를 넣는다. 각 단계는 자기만 내는 문장이 있고 「floor-only 유효」가 없음을 단언한다. 원장에 변이 「`!FloorOnlyExit` 갈래 삭제」를 추가한다.
- 출처: Testing specialist, 부모가 재확인함.

**S3 — [INFORMATIONAL] (confidence 7/10) `internal/console/a216_common_policy.go:170-172`: 두 단계 안내의 「config 빈 값」 갈래를 지키는 시험이 없음**
- 무엇: 두 단계 안내 시험은 공통 부분 문자열 `"두 단계"` 만 단언한다(`a216_common_policy_test.go:197`). config="" · 이력=X 인 경우가 없다. 이는 a216 이전 콘솔에서 적용한 운영 상태와 같은 모양이다.
- 실패 시나리오: `cfg.ID == ""` 갈래를 지우면 문구가 「먼저  를 적용해 맞춘 뒤」가 된다. 문장 안의 두 ID 순서를 바꿔도 전부 통과한다. 그러면 첫 배포 직후 운영자가 가장 먼저 볼 안내가 틀린다. 학습된 함정 「공통 부분 문자열 단언은 갈래 삭제를 못 잡는다」와 같은 유형이다.
- 수리: config="" · 이력=HYBRID_50 행을 추가하고 「먼저 공통 정책 없는 버전으로 되돌리기를 적용해 맞춘 뒤 COMMON_LADDER_HYBRID_50 를 적용」을 정확히 단언한다.
- 출처: Testing specialist(test_stub 있음). 「`"두 단계"` 만 단언」은 부모가 재확인함.

### Nit

**N1 — (confidence 8/10) `internal/console/templates_optimization.go:88`**: `<ul … role="status">` 는 목록 role 을 덮어 `<li>` 의 목록 의미가 사라진다(axe 의 aria-allowed-role · listitem 위반). 서버 렌더 정적 내용이라 live region 효과도 없다. 수리: `role` 을 지우거나 `<div role="status"><ul>…</ul></div>`. (design specialist)

**N2 — (confidence 6/10) `templates_optimization.go:104-105`**: 비활성 버튼 옆 `<p class="policy-disabled-reason">` 는 버튼 라벨을 그대로 되풀이한다. 그래서 스크린리더가 같은 문장을 두 번 읽고, 「현재 적용됨」은 이유가 아니라 상태다. `aria-describedby` 연결도 없다. review.md §4 P2-4 의 「최소」 처분을 다듬는 수준이다. 수리: 실제 이유(「이력 desired 와 같은 값 — 적용할 변경 없음」)를 쓰고 `id` + `aria-describedby` 로 연결. 구현자 스크린샷이 이 줄보다 먼저 찍혔을 수 있다(design specialist 관찰, 미확인).

**N3 — (confidence 6/10) `templates_optimization.go:68`**: Load 실패 배너가 아직 「legacy effective config를 읽지 못했다」이다. 같은 페이지는 이 값을 「다음 기동 값(config)」이라 부르고 「Effective」는 엔진 값을 가리킨다. 그래서 한 값에 이름이 둘, 「effective」 한 단어에 뜻이 둘이다. 수리: 문구를 「다음 기동 값(config)을 읽지 못했다」로. 필드 이름 `LegacyCurrent`·`LegacyLoadErr` 정리는 선택. (maintainability specialist)

**N4 — (confidence 6/10) `a216_common_policy.go:168`, `:149-159`**: config 가 거부된 값(미등록 ID `Z`)이면 두 단계 안내가 억제된다. 이력 X 타일은 「먼저 다음 기동 값을 적용」으로 막혀 있지만 Z 타일은 없다. 그래서 다른 등록 정책을 적용하면 Z 를 덮는다는 복구 경로를 화면이 말하지 않는다. 그동안 엔진은 첫 진입 조립을 거부한다(`strategy_entry_supervisor.go:367-368`). 수리: `cfg.Refused != ""` 일 때 복구 안내 한 줄. (적대 F2)

**N5 — (confidence 5/10, INVESTIGATE) `a216_common_policy.go:225`, `:279`**: preview 가 보여 준 「실제 before(config)」는 적용 시점에 묶이지 않는다. preview 와 적용 사이에 config 를 손으로 고치거나 백업을 복원하면, 운영자가 승인한 before→after 와 실제가 다르다. 이 seam 이 유일한 생산 writer 라 범위 밖 편집이 있을 때만 생긴다. design D2 가 「Load · 비교 없음」을 고른 결과이므로 사람이 결정할 일이다. (적대 F3)

**N6 — (confidence 5/10, INVESTIGATE) `internal/config/adoption_flock_unix.go:37` ← `a216_common_policy.go:225` ← `optimization.go:193`**: `LOCK_EX` 에 시한이 없다. 잠금을 쥔 프로세스가 멈추면 적용 요청이 영영 돌아오지 않고, SQLite 쓰기 tx 와 풀 연결 하나를 계속 쥔다. issues I9 는 「다른 preview · apply 가 5초 뒤 실패」만 적었다. 「그 요청은 영영 안 끝나 콘솔 재시작까지 최적화 쓰기가 막힌다」를 I9 에 한 줄 보탤 것. `flock` 은 원래 ctx 를 모르므로 `WithoutCancel` 이 이를 나쁘게 만들지는 않는다. 현재 잠금을 쥐는 쪽은 모두 짧은 저장이라 이론상의 위험이다. (적대 F4)

### 정보(결함 아님)
- `/optimization` GET 은 카테고리와 무관하게 엔진 `Runtime` RPC 를 한 번 부른다(`optimization.go:108` → `a216_common_policy.go:193`). Runtime 은 엔진 DB 를 만지지 않으므로(a081 `position_policy_cache.go` 근거) 손절 판정에는 영향이 없다. 엔진 소켓이 멈췄을 때만 화면이 최대 5초 늦는다. performance specialist 는 NO FINDINGS.
- `optimization-commit-after-external` 페이지의 `<title>` 이 「거부됨」인데 본문은 「config 는 저장되었을 수 있음」이다. 제목을 본문 h1 과 맞추면 좋다(사소).

## review.md §4 · issues 와 겹치는 것 (재보고 안 함 · 확인만)
- §4 P2-1 `WithoutCancel`: 반영 확인함(`optimization.go:193`), 원장 R8 CAUGHT.
- §4 P2-3 최소 권한: `exitPolicyReader`·`adoptionSettingsReader`·`commonPolicyRuntimeReader` 는 Load/Runtime 만 가짐(`a216_common_policy.go:25-37`). 확인함.
- §4 P2-4 비활성 이유 글: 있음(N2 는 그 개선 제안).
- §4 P1-1 행 단위 단언: 확인함. 다만 S2 · S3 의 두 갈래는 그 수리 범위 밖에 남음.
- issues I1(commit 실패 창) · I2(audit best-effort) · I3(HTTP API) · I4(fsync) · I6(`?notice=`) · I7(typed-nil Optimization) · I9 · I10 · I11(M5b): 코드와 일치함. N6 은 I9 의 서술 보강.

## Specialist / 적대 패스

```
SPECIALIST REVIEW: 5 findings (0 critical, 5 informational) from 5 specialists
[INFORMATIONAL] (confidence: 8/10, specialist: testing) a216_common_policy.go:168 — 두 단계 안내 cfg=="" 갈래 미시험(S3)
[INFORMATIONAL] (confidence: 8/10, specialist: design) templates_optimization.go:88 — role=status on ul(N1)
[INFORMATIONAL] (confidence: 7/10, specialist: testing) a216_common_policy.go:138 — floor-only 꺼짐 · Load 오류 갈래 미시험(S2)
[INFORMATIONAL] (confidence: 6/10, specialist: design) templates_optimization.go:104 — 비활성 이유 중복 · describedby 없음(N2)
[INFORMATIONAL] (confidence: 6/10, specialist: maintainability) templates_optimization.go:68 — legacy effective 문구(N3)
PR Quality Score: 7.5/10
```
- Dispatched: testing(2) · maintainability(1) · security(NO FINDINGS) · performance(NO FINDINGS) · design(2).
- 건너뜀: simplification · state-machines · data-migration · api-contract(범위를 제품 Go · 템플릿으로 한정함, migration 없음). Red Team 은 별도로 띄우지 않고 always-on 적대 패스에 합침.
- ADVERSARIAL REVIEW (Claude subagent): F1(Medium) → S1, F2 → N4, F3 → N5, F4 → N6. 전부 `Blocks: no`. 원문 결론: 「merge without a blocking fix because … F1 … only produces a misleading message」. 시험 파일은 요약 모드로만 읽었다고 밝힘.
- Codex 외부 패스: 실행 안 함(호출자가 「한 번의 gstack 리뷰」로 범위를 정함 — 외부 전송 없음). 선택 coverage 가 빠짐.

## QA (Step 4.7)
- smoke(기능): 격리 실행 — `HOME`·`XDG_CONFIG_HOME`·`TOSSOS_DATA_DIR` 를 임시 디렉터리로 두고 `go test -count=1 ./internal/optimization ./internal/console ./internal/positionpolicyrpc ./internal/positionpolicy ./internal/config` → 전부 `ok`(console 59.2s). `go test -count=1 -run 'A216|PositionPolicy|Runtime' ./internal/app/engine` → `ok`. 실행 뒤 worktree `git status` 깨끗, HEAD `6b0a80086` 그대로.
- **실행 안 함**: 브라우저 실측 재실행(구현자 4.3 의 CDP 증거 `analysis/verify/` 를 다시 돌리지 않음), 전체 스위트, `make gate`, `make test-seams`, `make test-race`(호출자 제약). 그래서 이 리뷰는 INCOMPLETE 로 표기함.

## Gate edits
Gate edits: 1 listed, 1 read, 1 finding — 0 kept, 0 restored, 1 open
- `[6bde4a50768c]` untagged `internal/console/a175_optimization_runtime_matrix_test.go @@ -178` (`TestExitPresetsCompareInOneTable`). 템플릿 조각 단언을 새 형태(`.Disabled` · `.ButtonLabel`)로 바꿈. 느슨해진 것이 아니라 같은 수준으로 맞바꾼 것으로 보인다. 라벨 · 비활성 기준은 a216 시험이 따로 고정한다(원장 M7 · R9 CAUGHT). 처분은 사람 몫이라 `open`(서브에이전트는 처분하지 않음). 초안 사유: 「Keep — 템플릿 계약을 새 필드로 옮김, 행동은 a216 시험이 고정(검증됨: 원장 M7 · R9)」.

## 미확인 · 남은 위험
- 운영 DB · config 가 S1 의 상태(이력 키 없음 + config 설정됨)인지는 보지 않았다(운영 파일 접근 금지). tasks 5.2 의 Manager 대조에서 확인할 것.
- 브라우저에서 접근성(N1 · N2)을 실측하지 않았다. 판단 근거는 코드 · ARIA 규칙이다.
