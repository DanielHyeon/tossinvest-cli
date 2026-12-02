# a216 — 공통 익절 정책 선택이 엔진에 닿는다

> **상태: 1단계(계약·증거), High-risk(익절·보호선 정책 선택 경로).** Story `STORY-TOS-a216`(FEAT-TOS-009). 작성: Manager(2026-12-02).
> 증거: `analysis/evidence.md`(Opus 증거 수집, 커밋 `d935fa0ec`, 분기 주장은 `analysis/ast-evidence/*.ast.json` 열거 근거). Manager 가 핵심 줄을 직접 다시 읽음(아래 표 「직접 읽음」).
> 사용자 승인: 2026-12-02 「권장대로」(StockOS 비교 뒤 후보 1 → 종목별 재적용 → 장기 보유 순서), a216 요지 「진행하세요」.

## Why

운영자가 콘솔 `/optimization` 의 「공통 익절·보호 정책」에서 정책을 골라 적용해도 **엔진은 그 선택을 한 번도 쓰지 않는다.** 정본은 저장이 config 에 닿을 것을 요구한다.

| 사실 | 근거 |
|---|---|
| 정본: 운영자가 HYBRID_50 을 승인하면 ID 가 config 에 저장되고 변경 전후가 audit 에 남고 다음 엔진 기동부터 적용된다 | `openspec/specs/common-exit-policy/spec.md:24-26`(직접 읽음) |
| 정본: 정상 저장은 config seam 을 정확히 한 번 호출한다 | `openspec/specs/operator-console/spec.md:1512-1514`(직접 읽음) |
| 콘솔 적용(`action=apply`)은 최적화 스냅숏 DB(`optimization-control.db`)에만 쓰고 config seam 을 부르지 않는다 | `Console.handleOptimizationSave` `optimization.go:199-210`(직접 읽음), AST `console--Console.handleOptimizationSave.ast.json` 11 갈래에 `ExitPolicies.Save` 0 |
| 엔진은 config 의 `engine.exit_policy.common_policy` 만 읽는다 — 기동 때 한 번, 재로드 없음 | `exitwiring.go:343`(직접 읽음), `NewOrderPath` `engine.go:377`, 재로드·fsnotify·SIGHUP 검색 0(evidence §2) |
| `internal/app/engine` 은 `internal/optimization` 에 의존하지 않는다 | `go list -deps ./internal/app/engine \| grep -c internal/optimization` = 0(evidence §3) |
| config seam `consoleExitPolicySettings.Save` 의 생산 호출자는 0 이다 — a050(`a5c34f235`, 2026-08-01)이 호출을 지웠고 「엔진이 스냅숏을 소비할 때까지」라는 주석만 남았다 | `optimization_view.go:29-31`(직접 읽음), `git log -S`(evidence §1) |
| seam 을 배선한 채 적용 성공을 지나는 시험이 없다 — `saves` 를 단언하는 8 곳은 전부 preview·CSRF 누락·미배선·가설 계산 경로라 「저장 0 회」가 정본 위반을 잡지 못했다 | `analysis/edit-surface.md` 「뒤집힐 기존 시험」(구현 1.3 실측). (Manager 초안의 「시험이 정본과 반대 방향을 고정한다」는 틀렸다 — 정정 2026-12-02) |
| 화면의 「현재 선택」은 스냅숏을 먼저 보고 비면 config 를 본다 — 스냅숏이 X, config 가 Y 이면 화면은 X, 엔진은 Y | `handleOptimization` `optimization.go:108-115`(직접 읽음), AST B10·B11 |
| 화면의 effective 는 이 키에 대해 늘 descriptor 대체값(「기존 RATCHET 유지」)이고, 엔진이 실제로 로드한 값을 콘솔이 읽는 경로가 없다 | evidence §3(apply B33)·§6 |

정정(Manager, 2026-12-02): 앞서 사용자에게 「적용하면 신규 진입이 꺼질 수 있다」고 보고했으나 증거상 엔진 진입과 무관하다 — 스냅숏의 `EffectiveEntry` 는 엔진이 읽지 않는다(evidence §3).

## What Changes

(개정 r1 2026-12-02 — proposal-freeze 리뷰 1회차 반영, design D1~D5)

1. **적용이 config 에 닿는다 — 같은 트랜잭션에서**: 최적화 적용이 모든 검사(만료·확인·버전)를 통과하고 스냅숏을 쓴 뒤 commit 직전에, 기존 config seam(`ExitPolicySettings.Save` — 잠금·원자 교체·audit)으로 결과 공통 정책을 **정확히 한 번** 저장한다. 저장이 실패하면 적용 전체가 실패한다(스냅숏 rollback). 재전송·만료·미확인 요청은 config 를 쓰지 않는다. 되돌리기도 같은 경로(빈 값 = 기존 RATCHET). 효과는 정본대로 **다음 엔진 기동부터 신규 관리 포지션**.
2. **카드는 세 값을 기존 필드 행에**: 콘솔 선택(스냅숏 desired) · 다음 기동 값(config, 새 줄) · 실행 중 엔진 값(effective — 지금은 늘 「기존 RATCHET 유지」라는 대체값). 정책 타일의 선택 표시와 설정 요약은 한 함수로 config 값을 쓰고, 적용 버튼 비활성은 스냅숏 기준(preview 규칙과 같음). 값이 다르면 안내(재기동 안내는 자동 재시작·배포도 기동임을 말한다), 모르는 값이 끼면 안내하지 않는다.
3. **실행 중 엔진 값**: 기존 읽기 RPC `PositionPolicyCommandService.Runtime` 에 공통 정책 ID 와 「알려 줌」 표지 두 필드(옛 엔진이면 「알 수 없음」).
4. **preview 가 실제 before 를 보여 준다**: 스냅숏 기준 before 와 함께 「다음 기동 값(config)」(실제로 바뀌는 값)과, 그 after 에서 편입 floor-only 토글이 유효/무시인지를 읽기 전용으로 표시한다(정본 「위험 설정은 before/after 확인」).
5. **시험**: seam 을 배선한 채 적용을 지나는 새 시험(성공 1 회 · 재전송·만료·미확인·충돌·CSRF 0 회 · 저장 실패 시 적용 실패) — 기존에는 0 개였다. 진리표 렌더, 옛 엔진 JSON, 동시 적용.

## 이 change 가 하지 않는 것

- 「config 에 다시 쓰기」 같은 별도 동기화 버튼(r1 에서 삭제 — 불일치는 원하는 정책을 다시 적용해 맞춘다).
- 엔진 자동 재기동·실행 중 재로드. 재기동은 사람이 안전한 창에서 한다(손절 공백).
- 스냅숏에 이미 남은 선택을 config 로 자동 복사(정본 `common-exit-policy` 「migration, 설치 또는 기동만으로 공통 정책을 채우거나 변경해서는 안 된다」). 배포 뒤 불일치는 2 의 안내를 보고 운영자가 다시 적용해서만 해소.
- 이미 열린 포지션의 정책 재적용(다음 change), 장기 보유(그다음 change), ladder 값·추적 % 변경, 엔진 진입 손절 % 설정화.
- 스냅숏의 `EffectiveEntry`·activation manifest 표시의 의미 정리(엔진과 무관한 표시 — 후속 후보로 issues 에 기록).
- 다른 최적화 키의 엔진 연결(현재 등록 키는 `exit.common-policy` 하나뿐, evidence §4).

## Capabilities

### Modified Capabilities

- `common-exit-policy`: 최적화 적용은 같은 트랜잭션에서 config 에 저장되어야 하고(실패하면 적용 실패, 재전송·만료·미확인은 쓰지 않음) 화면의 현재 선택은 config 값이어야 한다는 요구 추가.
- `operator-console`: 정본 「정책 변경은 세션과 CSRF를 통과한 사람의 POST다」의 「정상 저장」 시나리오를 「적용 성공 때 정확히 한 번」으로 수정(MODIFIED — preview POST 는 seam 0 회), 공통 정책 카드의 세 값·진리표 안내, preview 의 실제 before·floor-only 표시 요구 추가.

## Impact

- 기존 함수 본문 편집(gate ⑤ FLM 대상, `analysis/edit-surface.md` + r1 추가): `Store.apply`(internal/optimization — commit 직전 훅), preview 렌더 경로(실제 before·floor-only, 구현 1.3b 에서 함수 확정), `Console.handleOptimizationSave`, `Console.handleOptimization`, `Console.commonPolicySummary`, `selectedCommonPolicy`, `PositionPolicyCommandService.Runtime`, 그리고 화면 문구를 고정한 a175 시험 함수 `TestExitPresetsCompareInOneTable`(D4 문구 변경 — 시험 함수 번들 필요). `engine.go` `NewContext`·`NewOrderPath`, `engine_assembly.go` `assembleEngine` 는 a166 census 고정 — **편집 금지**(evidence §7).
- 선언 편집: `positionpolicy.ManagementRuntime` 필드 2(`CommonPolicy` · `CommonPolicyKnown`), `optimizationPage` 필드, `ExitPolicySettings` 주석, 최적화 템플릿. `PositionPolicyCommandService` 는 이미 `commonPolicy` 를 가짐(evidence §4).
- 엔진 동작: 주문·손절·익절 판정 경로 무편집. 엔진은 지금처럼 기동 때 config 를 읽는다. 기본(config 비어 있음 = RATCHET) 동작 불변.
- 브로커 호출·원장 스키마 변경 없음. 설정 토글 없음 — 정본 요구의 수리.
- 운영 반영: 이미지 교체(`make image CHANGE=a216-…`) 뒤, 실제 정책 변경 효과는 운영자가 적용하고 엔진을 재기동했을 때만. 배포 전 운영 config 값과 스냅숏 desired 값을 Manager 가 대조해 사용자에게 보고(값 종류만, 계좌 정보 없음).
- 진행 중 change 와의 겹침: 없음(콘솔 `optimization.go` · `position_policy_command.go` 를 만지는 활성 change 0 — 구현 1.1 에서 재확인).
