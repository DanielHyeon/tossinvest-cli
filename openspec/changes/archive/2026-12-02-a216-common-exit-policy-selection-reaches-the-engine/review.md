# a216 Review

## 1. Proposal-freeze 적대 리뷰 1회차 (2026-12-02, 다른 컨텍스트 Opus, HEAD `4c1453713`)

판정: FIX-THEN-FREEZE — P0 1 · P1 9 · P2 9. 전제(엔진 기동 1회 config 로드, 콘솔 apply 의 config 미도달, HTTP API 원격 apply 는 이 키 403)는 리뷰어가 현재 HEAD 로 재확인함.

### Manager 처분 (2026-12-02) — design r1

| # | 지적 | 처분 |
|---|---|---|
| P0-1 | Replayed 갈래(`store.go:766-772`, 만료·확인·CAS 앞)의 옛 결과로 config 를 쓰면 되돌린 정책이 부활 | **수용 — 설계 변경.** config 저장을 `Store.apply` 의 commit 직전 훅으로(D2). Replayed 는 훅에 닿지 않음. 시나리오·변이 추가 |
| P1-1 | 선택 표시(config)와 버튼 비활성이 한 필드라 정렬 경로가 막힘 | 수용 — 선택 표시 = config, 비활성 = 스냅숏 desired(D3), delta 에 명시 |
| P1-2 | D5 가 운영자가 고른 적 없는 빈 초기 스냅숏을 config 에 씀 | **D5 삭제로 소멸**(새 가드 불필요) |
| P1-3 | D5·D2 가 「위험 설정 before/after 확인」 위반, preview 의 before 가 실제와 다름 | D5 삭제로 (a) 소멸. (b) 수용 — preview 에 실제 before(config) 표시(D4). 체크박스 추가 안 함(사용자 「확인 문구 금지」·정본 MUST NOT) |
| P1-4 | delta 가 D3 와 모순, 정본 1512-1514 와 충돌인데 ADDED 만 | 수용 — 훅 설계로 「저장 실패 = 적용 실패」가 되어 SHALL 문장과 일치. 「정상 저장」 시나리오 MODIFIED |
| P1-5 | 거짓 effective 가 새 엔진 값 옆에 남음 | 수용 — 기존 필드 행 재사용, effective = 엔진 값(D3) |
| P1-6 | 모르는 값의 진리표 없음 | 수용 — D3 표와 시험 8 |
| P1-7 | D5 의 본 적 없는 값, D2 의 Load-비교-Save 경합 | D5 삭제 + 훅이 SQLite 쓰기 tx 안 → 직렬화·CAS 로 해소. 잠금 시점은 1.3b(나)에서 확인. 새 mutex 불필요 |
| P1-8 | 정책 변경이 a208 floor-only 를 조용히 켜고 끔 | 수용(읽기 전용 표시만, 규칙 불변) — preview·결과·카드(D4) |
| P1-9 | 실측·시험이 운영 audit 오염 | 수용 — `TOSSOS_DATA_DIR`·임시 config dir 필수, mtime 확인(§3, tasks 4.3) |
| P2-1 | 도달 불가 분기 | 수용 — 삭제 |
| P2-2 | D4 trim | 수용 — 시험 7 은 공백 든 파일을 직접 씀 |
| P2-3 | JSON 태그 고정·옛 엔진 JSON 시험 | 수용 — `common_policy`·`common_policy_known`, 시험 9 |
| P2-4 | 최적화 핸들러가 PositionPolicies 전체 사용 | 수용 — Runtime 만 가진 지역 인터페이스 |
| P2-5 | audit best-effort | issues(4.6) |
| P2-6 | 재기동 안내가 자동 재시작·배포를 말하지 않음 | 수용 — 문구(D3) |
| P2-7 | HTTP API 의 낡은 effective | issues(범위 밖) |
| P2-8 | tasks 3.1 문구·issues 담당 task 없음 | 수용 — 3.1 정정, 4.6 추가 |
| P2-9 | `?notice=` 가짜 안내 | issues. 화면 상태(D3)를 진실로 둠 |
| 미확인 | 엔진 자식 프로세스의 `--config-dir` | 1.3b(다) — 다르면 전제 붕괴, Manager 보고 |

2회차(마지막) proposal-freeze 리뷰는 1.3b 결과와 r1 문서로 받는다.

### 1.3b 보고 처분 (Manager, 2026-12-02)

전제 (다) 참 — 콘솔이 띄우는 엔진 자식은 `engineArgs(root)` 로 같은 `--config-dir` 를 받는다(`engineproc.go:291-300`, 시험 `engineproc_test.go:122`), 운영 compose 도 같은 경로. (나) 훅은 877 CAS UPDATE 로 잡힌 SQLite 쓰기 잠금 안에서 돈다(코드·SQLite 의미론 근거, 관찰 아님). (라) `validateOptimizationForm` 편집 불필요 — 번들 제거.

| # | 보고 | 처분 |
|---|---|---|
| 1 | floor-only 판정 함수가 비공개 | 새 파일의 공개 감싸개(기존 본문 무편집) |
| 2 | 훅 성공 뒤 commit 실패 문구를 고를 수단 없음 | store 가 `ErrCommitAfterExternal` 로 감싸 돌려줌 |
| 3 | `ErrExternalCommitFailed` 문구·상태 | 둘 다 500, 문구는 design D2 |
| 4 | typed-nil `*Store` 기존 결함 | 범위 밖 — issues(4.6) |
| 권고 | 동시 적용 시험은 패자 갈래까지 단언하지 말 것 | 수용 — 「하나만 성공 · Save 1 회」만 단언 |

## 2. Proposal-freeze 적대 리뷰 2회차(마지막) (2026-12-02, 다른 컨텍스트 Opus, HEAD `e25b4f0f1`)

판정: FIX-THEN-FREEZE — P0 0 · P1 3 · P2 11. 훅 위치(모든 검사·Replayed 반환 뒤, 쓰기 잠금 안), 오류 둘의 구분 가능성, 「훅 오류면 config 불변」, 옛/새 엔진·콘솔 조합, MODIFIED 헤더·본문 일치, a166 적중 0 을 리뷰어가 HEAD 코드로 확인.

### Manager 처분 (2026-12-02)

| # | 지적 | 처분 |
|---|---|---|
| P1-1 | 안내 억제 범위(세 값 vs 쌍)가 문서 간 불일치 | 수용 — spec·design 쌍 단위로 통일 |
| P1-2 | 이력 값을 config 로 보내는 한 번짜리 경로 없음 | 두 단계 수용(store 변경 없음) — 안내·버튼 라벨 2×2·spec 시나리오에 경로 명시, 5.2 보고에 포함 |
| P1-3 | 동시 적용 시험이 타이밍 의존 | 수용 — 결정적 시험 5b, 변이 추가 |
| P2-1 | ctx 취소도 commit-after 오류 | 수용 — §4b, 시험 3b 주입 방식 |
| P2-2 | seam nil 과 SHALL 충돌 | 수용 — spec 단서 한 줄 |
| P2-3 | MODIFIED 와 Replayed | 수용 — 「새로 이루어질 때」, Replayed 안내 시험 |
| P2-4 | adoption Save 노출 | 수용 — Load 전용 지역 인터페이스 |
| P2-5 | floor-only verdict·Enabled | 수용 |
| P2-6 | 미등록 ID 행 | 수용 — spec·design |
| P2-7 | 훅 불변식 고정 | 수용 |
| P2-8 | 「아래」 문구 | 수용 — 링크 |
| P2-9 | 가짜 commander 공허 | 수용 — 실제 Store |
| P2-10 | 변이·표시 추가 | 수용 |
| P2-11 | 새 가드 (a)(b) | (a) `shortcut:` 주석만, (b) 기각(YAGNI) |

남은 위험(수용·issues): audit best-effort 와 commit 실패가 겹치면 config 변경 흔적이 optimization_audit 에만 없음, HTTP API 낡은 effective, 훅의 flock 대기 중 다른 쓰기 busy.

### Freeze (Manager, 2026-12-02)

리뷰 2회 상한 도달. P0 0, P1 은 위 처분으로 문서 반영, P2 는 design §4b 로 구현 중 반영. **1단계 freeze** — 구현(2.1 Pre-Edit → 3 RED/GREEN) 착수 허가.

## 3. Pre-Edit Gate (task 2.1 — 구현자 Opus, 2026-12-02, HEAD `d21ef93ca`)

```text
- change id / task id: a216-common-exit-policy-selection-reaches-the-engine / 2.1 → 3.x
- 편집할 기존 함수(본문): optimization.Store.apply(store.go:706-919 — 915 의 commit 한 줄을 새 파일의 commit 함수 호출로),
  console.Console.handleOptimizationSave(optimization.go:187-245 — apply 갈래만), console.Console.handleOptimization
  (optimization.go:66-127 — 타일 루프 108-116 을 새 함수 호출로), console.Console.commonPolicySummary · selectedCommonPolicy
  (settings_tabs.go:231-264 — config 한 함수), console.Console.renderOptimizationPreview(optimization_view.go:159-161 — D4 값),
  engine.PositionPolicyCommandService.Runtime(position_policy_command.go:121-139 — 두 필드), 시험
  console.TestExitPresetsCompareInOneTable(a175 — 버튼 조각 문구)
- 편집 안 함(계획에서 빠짐 — 번들 3.3 에서 삭제): Console.previewPage · Console.writeOptimizationError · optimizationFieldViews
  (새 함수로 후처리 · 새 오류 갈래는 handleOptimizationSave 의 새 함수 호출로), optimizationPage.PresetMatrix(템플릿에서
  `index $.Policies $i` 로 새 필드를 읽음 — 함수 무편집)
- 선언: ApplyRequest.BeforeCommit · ErrExternalCommitFailed · ErrCommitAfterExternal(model.go), ManagementRuntime 두 필드,
  optimizationPolicyView · optimizationFieldView · optimizationPage · optimizationPreviewPage 필드, optimizationTemplates 상수
- 새 파일: internal/optimization/a216_before_commit.go, internal/console/a216_common_policy.go,
  internal/config/a216_floor_only_reason.go(비공개 규칙의 공개 감싸개)
- 편집 금지 확인: engine.go NewContext · NewOrderPath, engine_assembly.go assembleEngine, 주문 · 손절 · 익절 판정 경로 무편집
- 불변식: (1) 훅은 Store.apply 의 모든 검사와 쓰기(CAS UPDATE 877 = 쓰기 잠금) 뒤 · commit 앞에서만, Replayed(766-772)는
  훅 앞 반환 (2) 훅 오류 = rollback + ErrExternalCommitFailed, 훅 성공 뒤 commit 실패 = ErrCommitAfterExternal (3) 훅은
  ExitPolicies.Save 한 번 뒤 아무것도 안 함 (4) seam nil 이면 훅 없음 + 미배선 안내 (5) 화면 선택 = config(trim),
  버튼 비활성 = 이력 desired (6) 모르는 값이 낀 비교 안내 없음 (7) config 비어 있음 = RATCHET(토글 OFF = 이전 동작)
- CodeGraph / CGC: analysis/evidence.md(1.6.7 CLI) · edit-surface §9. CodeGraphContext: not-applicable: CGC 미가동(2026-12-02)
- FLM/BTM: analysis/function-logic/(편집 전 판, 1.4 · 1.3b · 1.4.1) → 3.3 재생성
- 실패 시험 선행: yes — analysis/tdd/red.txt(3.1)
- 설정 · DB · journal 변경: 스키마 변경 없음. config 쓰기는 기존 seam(잠금 · 원자 교체 · audit). rollback = 커밋 revert
  (배포 뒤 되돌리면 config 에 남은 값은 엔진이 다음 기동에 그대로 읽음 — 값은 운영자가 승인한 정책 ID 뿐)
- §0 안전 불변식: 통과 — 엔진 판정 · 주문 · 손절 무편집, LIVE 주문 시험 0, 운영 config · audit · DB 무접촉(시험은 임시 경로)
```

## 4. 구현 적대 리뷰 1회차 (2026-12-02, 다른 컨텍스트) — 판정 FIX-THEN-APPROVE(P0 없음)

### 리뷰어 발견 요약 (Manager 전달 문구 기준 — 리뷰어 원문은 이 저장소에 없음)

- **P1-1** 시험의 단언이 약함 — 화면 시험이 페이지 전체 substring 으로 판정해 행 값(엔진 빈 값 → 「기존 RATCHET 유지」, HYBRID_50 표시값, config seam 미배선 사유)과 config Load 오류 · 설정 요약의 「알 수 없음」을 고정하지 못함.
- **P2-1** 요청 ctx 취소(탭 닫기)가 적용 tx 를 비동기 rollback 해, 훅이 쓰기 잠금 밖에서 도는 경로가 남음(design D2 「훅은 쓰기 tx 안에서 직렬화」 위반 가능).
- **P2-2** 이력 Read 실패 케이스, config 거부 + 편입 설정 배선 케이스가 시험에 없음.
- **P2-3** 읽기 경로가 Save 를 가진 넓은 seam(`ExitPolicySettings`)을 받음, `commonPolicyRuntime()` · `adoptionReader()` 의 중복 nil 분기.
- **P2-4** 비활성 버튼의 이유가 버튼 글뿐이라 키보드 · 스크린리더가 닿기 어려움.
- 살아남은 변이(리뷰어): X1, X2, X4, X5, X7, X9, X10. 리뷰어 재실행에서 CAUGHT: M2, M4b, M7, M14, M2r, X3, X6, X8.

### Manager 처분 (2026-12-02)

| # | 처분 |
|---|---|
| P1-1 | 수용 — 시험만 수리: `a216FieldText` 행 값을 정확히 단언(엔진 "" → 「실행 중 엔진 값 · Effective」 == 「기존 RATCHET 유지」, HYBRID_50 케이스 표시값; config seam nil → 「다음 기동 값(config)」 행이 「알 수 없음 — config seam 미배선」로 시작; Load 오류 케이스 추가(잘못된 JSON → 그 행 「알 수 없음 —」, 재기동·두 단계 안내 0); config 모름일 때 /settings/strategy 요약 「알 수 없음 —」). 페이지 전체 substring 단언을 행 단위로 바꿈. 수리 뒤 X9·X10·X2·X7 을 변이 원장에 추가해 CAUGHT 확인. |
| P2-1 | 수용 — 설계 D2 의 「훅은 쓰기 tx 안에서 직렬화」를 지키는 수리(새 정책 아님): 콘솔 apply 가 `Optimization.Apply(context.WithoutCancel(r.Context()), …)` 로 부른다(탭 닫기로 tx 가 비동기 rollback 되어 잠금 밖에서 훅이 도는 경로 제거). 시험: 요청 ctx 를 취소한 콘솔 apply 가 여전히 Save 1 회 + 이력 commit(갈림 없음). store 의 3b 시험(ctx cancel 주입)은 store 수준 계약으로 유지. 변이 「WithoutCancel 제거」 추가 → CAUGHT. design §4b 의 「요청 취소도 원인」 문장 옆에 「a216 r1: 콘솔은 WithoutCancel 로 이 원인을 제거, 남은 원인은 commit 자체 실패」 주석은 Manager 가 단다(너는 design 을 고치지 마라). |
| P2-2 | 수용 — Optimization Read 실패 케이스(X1), config 거부 + Settings 배선 케이스(X4·X5)를 추가하고 X1·X4·X5 CAUGHT 확인. |
| P2-3 | 수용 — 읽기 경로의 `loadConfigCommonPolicy` 등 config 읽기 파라미터를 `interface{ Load() (config.ExitPolicy, error) }` 로 좁힘. `commonPolicyRuntime()`·`adoptionReader()` 의 중복 nil 분기 제거(한 줄). 메서드 수신자 구조(`*Console`)는 그대로 — 지역 인터페이스로 받는 것으로 충분. |
| P2-4 | 수용(최소) — 비활성 버튼의 설명 문구를 버튼 옆 텍스트로도 둔다(키보드·스크린리더 도달). 기존 preview 계약(checkbox 1 · button 1)과 폼·버튼 수 계약을 깨지 않는지 확인. |

### 구현자 반영 (2026-12-02)

- P1-1: `TestA216UnknownAndRejectedValuesNeverDriveANotice` 를 행 · 요소 단위로 다시 씀(config 행 · 엔진 행 접두 정확 단언, 「config load error」 · 「config rejected with adoption wired」 케이스 추가, 재기동 · 두 단계 안내 0, 설정 요약 접두). `TestA216NoticesFollowThePairwiseTruthTable` 은 엔진 행 · config 행을 정확한 값으로 단언.
- P2-1: `handleOptimizationSave` apply 갈래가 `context.WithoutCancel(r.Context())`. 시험 `TestA216CanceledRequestStillCommitsTheSavedApply`(취소된 요청 ctx 로 핸들러 직접 호출 → 303 · 이력 v2 · Save 1 · config 저장). store 3b 시험 유지.
- P2-2: `TestA216HistoryReadFailureSuppressesOnlyTheHistoryNotice`(이력 Read 실패 → 두 단계 안내 없음 · config≠엔진 재기동 안내는 남음), 거부 + 편입 배선 케이스는 위 P1-1 시험 안.
- P2-3: 새 지역 인터페이스 `exitPolicyReader`(Load 만) — `loadConfigCommonPolicy` 가 받음. `commonPolicyRuntime()` · `adoptionReader()` 는 한 줄(nil 인터페이스는 nil 로 바뀜).
- P2-4: 비활성 버튼 바로 뒤 `<p class="muted policy-disabled-reason">`(같은 문구). 폼 · 버튼 수와 preview 계약(checkbox 1 · button 1)은 그대로 — `TestExitPresetsCompareInOneTable` · `TestRiskPreviewWaits…` · a216 시험 통과.
- 리뷰어 X 번호의 변이 정의는 저장소에 없어, 처분 문구에 맞춰 같은 결함을 내는 변이 R1~R10 을 원장에 새로 정의함(대응은 「추정」으로 표기) — `analysis/mutation/ledger.md`.

## 5. gstack 리뷰 1회 (2026-12-02, HEAD `6b0a80086`) — 판정 APPROVE-WITH-NITS(blocker 0)

원문: `analysis/review/gstack-review-r1.md`. 요약: gstack `/review` 는 읽기 전용으로 돌았고 「Pre-Landing Review: 9 issues (0 critical, 9 informational)」로 끝났다. 브라우저 QA 를 다시 돌리지 않아 INCOMPLETE 로 표기했다. 안전 점검표(토글 OFF · 엔진 판정/주문/손절 무편집 · a166 census 무편집 · audit · 사람 승인 없는 config 쓰기 경로 0 · 훅 오류 = config 불변 · 생산 Commander 가 훅을 버리지 않음 · 운영 파일 무접촉)는 모두 통과였다. specialist 5(testing · maintainability · security · performance · design) 중 security 와 performance 는 NO FINDINGS 였다. 나머지 셋이 낸 발견은 S2 · S3(testing), N1 · N2(design), N3(maintainability)이다. always-on 적대 패스는 F1→S1, F2→N4, F3→N5, F4→N6 의 넷을 냈고 전부 `Blocks: no` 였다. 이와 별도로 Gate edit 1(a175 시험 단언 교체)이 open 으로 남았다.

### gstack 리뷰 처분 (Manager, 2026-12-02)

| # | 처분 |
|---|---|
| S1 | 수용 — 이력에 `exit.common-policy` 키가 **없는** 상태(`_, ok := Desired[key]` false)를 빈 값으로 되돌린 상태와 구분한다. 키 없음이면 콘솔 선택 행은 「콘솔에서 선택한 적 없음」으로 표시하고 콘솔 선택↔config 불일치(두 단계) 안내를 내지 않는다(config 가 엔진의 권위 — D1). 키가 있고 값이 "" 이면 지금처럼 「없음(기존 RATCHET)」 + 쌍 안내. 버튼 비활성 기준은 그대로(이력 desired — 키 없음이면 어느 타일도 이력 기준 비활성 아님). 시험: 키 없음 + config Y → 두 단계 안내 0, 행 문구; 키 있음 "" + config Y → 안내 1. 변이 「키 부재를 빈 값으로 취급」 → CAUGHT. |
| S2 | 수용 — floor-only `Enabled=true · FloorOnlyExit=false`(「floor-only 꺼짐」 갈래) 와 adoption Load `err != nil` 갈래 시험 추가, 각 갈래 삭제 변이 → CAUGHT. |
| S3 | 수용 — 두 단계 안내의 config="" 갈래(「먼저 공통 정책 없는 버전으로 되돌리기」)와 ID 순서를 정확한 문장으로 단언, 갈래 삭제·순서 뒤바꿈 변이 → CAUGHT. |
| N1 | 수용 — `<ul role="status">` 의 role 을 감싸는 div 로 옮김(목록 의미 유지). |
| N2 | 수용 — 비활성 버튼에 `aria-describedby` 로 옆 이유 글(id) 연결. 이유 글 문구는 라벨 반복이 아니라 「왜 막혔는지」 한 문장으로(예: 「이 정책은 이미 콘솔 선택이다 — 엔진에 넣으려면 먼저 다음 기동 값을 적용」은 유지하되 라벨은 짧게 「이미 콘솔 선택」). 폼·버튼 수 계약 유지 확인. |
| N3 | 수용 — 배너의 「legacy effective config」 문구를 「다음 기동 값(config)」으로 통일. |
| N4 | 수용 — config 거부(미등록 ID) 행에 「다른 정책을 적용하면 config 가 덮어써진다」 한 줄. |
| N5 | issues 에 기록(범위 밖 config 손편집 때 preview before 가 적용 시점에 묶이지 않음 — D2 선택, 사람이 결정할 후속 후보). 코드 변경 없음. |
| N6 | issues I9 에 「flock LOCK_EX 시한 없음 — 보유자가 멈추면 적용 요청이 끝나지 않고 SQLite 쓰기 tx 도 쥔다; WithoutCancel 은 이를 악화시키지 않음」 한 줄 추가. |
| Gate edit (a175 시험 단언 교체) | Manager 결정: 유지 — 같은 수준의 교체이고 라벨·비활성 기준은 M7·R9 가 고정. review.md 에 「closed (Manager)」로 기록. |

Gate edit `[6bde4a50768c]` a175 `TestExitPresetsCompareInOneTable` 단언 교체: **closed (Manager)**.

### 구현자 반영 (2026-12-02)

- S1: `commonPolicyValue.Absent` 를 두었다(`id, ok := Desired[key]`). 키가 없으면 콘솔 선택 행이 「콘솔에서 선택한 적 없음 — 이력에 이 키 없음(처음이거나 공통 정책 없는 버전으로 되돌린 뒤)」이 되고, 두 단계 안내는 `!desired.Absent` 일 때만 낸다. 버튼 비활성 기준은 그대로다.
  - **구현자 관찰(전제)**: 실제 store 에서는 「키 있음 + 빈 값」이 생기지 않는다. 되돌리기 적용이 미승인으로 돌아갈 때 키를 **지운다**(`store.go` apply 의 `rollbackToUnapproved` → `delete(desired, key)`). 빈 값은 `ValidateOption` 도 거절한다. 그래서 「되돌린 뒤」도 키 없음과 같은 상태가 된다. 처분의 「콘솔에서 선택한 적 없음」이 되돌린 경우에 틀린 말이 되지 않도록 문구에 괄호 설명을 붙였다(처분의 문구로 시작함). 「키 있음 "" → 안내 1」 시험은 이 상태를 만들 수 있는 가짜 commander 로 고정했다.
- S2: preview 시험에 「floor-only 꺼짐 — 해당 없음」(Enabled · !FloorOnlyExit)과 「floor-only 알 수 없음 — <Load 오류>」 단계를 넣었다. 둘 다 「floor-only 유효」가 없음을 함께 단언한다.
- S3: 두 단계 안내를 정확한 문장으로 단언한다 — 이력 BALANCED · config HYBRID_50, 이력 HYBRID_50 · config ""(「먼저 공통 정책 없는 버전으로 되돌리기를 적용해 맞춘 뒤」), 이력 "" (가짜).
- N1: `<div role="status"><ul class="notice common-policy-notices">`.
- N2: 라벨 「이미 콘솔 선택」 · 「현재 적용됨」, 버튼 `aria-describedby="policy-reason-{{.ID}}"` → `<p id="policy-reason-…" class="policy-disabled-reason">` 에 이유 한 문장(`DisabledReason`). a175 시험의 버튼 조각을 새 태그로 다시 맞췄다(같은 수준의 교체, Gate edit 처분과 같은 성격 — 번들 재생성).
- N3 · N4: 배너 문구와 거부 행의 덮어쓰기 안내.
- N5 · N6: issues I12 · I9.

## 6. Manager 독립 검증 (4.5, 2026-12-02, HEAD `e6464559a`) — 통과
- diff 범위: 코드 17 파일 + 문서·PM. `engine.go`·`engine_assembly.go` diff 0줄(a166 census 무편집). 금지 패턴 일치는 합성 `analysis/verify/harness/temp-config.json`(146 B) 하나뿐.
- 선택 시험 Manager 재실행: console · optimization · config · positionpolicy · positionpolicyrpc · app/engine(-run 'A216|Runtime|PositionPolicy') 전부 ok.
- `check_analysis` required 8 evidence complete, `openspec validate --strict` valid.
- 4.3 r2 운영 파일 mtime 전후 동일, 콘솔 로그 세션 토큰 가림. 스크린샷 B 직접 확인(세 값 · 두 단계 안내 · 비활성 라벨 · 이유 문장).
- S1 문구 보정(괄호 설명) 수용 — store 가 되돌릴 때 키를 지우므로 「선택한 적 없음」 단독은 틀린 말.
- 미실행(게이트에 맡김): 전체 `go test ./...` · `make test-seams` · `make test-race`.

## 7. 완료 게이트 (2026-12-02, 사용자 「네 돌리세요」 — a216)

- 선행: 4.4 · 4.5 체크 · Manager 검증 기록(`bcb428c5a`) → 착지 기록 `f7346787c`(`c0284ab7e`, `check_analysis` required 8 evidence complete) →
  `git fetch` · `git merge origin/main` **Already up to date**(origin/main = base `4552d55d9`, rebase 아님) → 5.1 체크 · 5.2 평문 · tracker 재생성(`8181de686`).
- `make sdd-sync` rc 2 — CodeGraph 는 이 worktree 에 처음 `codegraph init .` 으로 색인(fingerprint head `8181de686`, `.sdd/index-state.json`),
  **GBrain `gbrain_project.py sync` 가 1800 초 시한 초과**로 「[sdd-sync] incomplete: gbrain project sync」. GBrain 은 advisory 라 gate ⑥ 판정 아님(아래 WARN).
  sync 전후 HEAD `8181de686` 같음(fast-forward 없음). 원문 `analysis/gate/sdd-sync.log`.
- 로그는 워크트리 밖(`/home/daniel/tossos-work/logs/a216/`)에 쓰고 gate 뒤 `analysis/gate/` 로 옮김(a211 · a212 · a213 선례 — 워크트리 안 untracked 파일이 판정에 끼지 않게).
- **1 회차 — HEAD `8181de686`, rc 2, `GATE FAIL: a216-common-exit-policy-selection-reaches-the-engine — make sdd-check 실패`** — 원문 `analysis/gate/gate-r1.{log,rc,meta}`
  (2026-12-02T13:33:54Z → 13:34:00Z, loadavg 시작 `3.62 3.77 3.79`). ①~⑤ OK, ⑥ `sdd-doctor` 의
  `FAIL typedb-driver: mode=local raw=/home/daniel/tossos-work/a216/.sdd/.venv/bin/python resolved=unresolved ([Errno 2] No such file or directory: '/home/daniel/tossos-work/a216/.sdd/.venv'); run \`make sdd-infra\``.
  새 worktree 의 worktree-로컬 venv 가 없었던 환경 결함(코드 · 시험 무관). `make sdd-infra`(uv venv 3.13 + `tools/sdd/requirements.txt` 의 typedb-driver==3.11.5 · parse 1.18.0) 뒤 재실행. 코드 · 시험 변경 0.
- **2 회차 — HEAD `8181de686`, rc 0, `GATE PASS: a216-common-exit-policy-selection-reaches-the-engine`(11/11)** — 원문 `analysis/gate/gate-r2.{log,rc,meta}`
  (2026-12-02T13:34:23Z → 14:15:49Z, loadavg 시작 `4.06 3.87 3.83` · 끝 `4.60 5.04 6.52`, 끝난 뒤 HEAD 무변 · 미커밋 0):

| 단계 | 결과 |
|---|---|
| ① tasks.md | OK |
| ② 미완료 태스크 | OK(0건) |
| ③ 짝 change | OK(짝 선언 없음) |
| ④ review.md | OK |
| ⑤ Function Logic Map | OK — base `4552d55d92b7` → landed-commit `f7346787c` required 8, evidence complete or diff-proven exempt |
| ⑥ make sdd-check | OK — `CodeGraph hard-evidence index matches the worktree`(codegraphcontext · gbrain advisory stale WARN — 판정 아님) |
| ⑦ make test | OK(internal/app/engine 843.0s · internal/console 163.8s) |
| ⑧ make test-seams | OK(internal/app/engine 1040.4s — a124 · a112 부하 민감 시험 포함) |
| ⑨ make test-race | OK(engine 이름 목록 210.3s) |
| ⑩ make vet | OK |
| ⑪ openspec validate | OK — (가) a216 strict valid · (나) 저장소 전체 오류 0; advisory 저장소 strict 5 passed / 49 failed(54) |

- 게이트 2 로그의 `ok` 패키지 줄 254, `FAIL` 줄 0.
