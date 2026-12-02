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

1. **적용이 config 에 닿는다**: 콘솔 최적화 적용(`apply`)이 성공해 `exit.common-policy` 의 desired 값이 바뀌면, 기존 config seam(`ExitPolicySettings.Save` — 잠금·원자 교체·audit)을 **정확히 한 번** 부른다. 되돌리기 적용도 같은 경로(빈 값 = 기존 RATCHET). 효과는 정본대로 **다음 엔진 기동부터 신규 관리 포지션**.
2. **화면의 「현재 선택」은 config 값이다**: 정책 타일의 선택 표시와 설정 요약(`selectedCommonPolicy`)이 같은 한 식으로 config 값을 쓴다 — 엔진이 다음 기동에 읽을 값과 화면이 같아진다.
3. **세 값을 함께 보여 준다**: 콘솔 선택(스냅숏 desired) · 다음 기동 값(config) · 실행 중 엔진 값. 엔진 값은 기존 읽기 RPC `PositionPolicyCommandService.Runtime` 에 공통 정책 ID 필드를 더해 읽는다. config ≠ 엔진이면 「엔진 재기동 후 적용(엔진 정지 = 손절 공백, 두 시장 닫힌 창에서)」, 스냅숏 ≠ config 이면 「config 에 반영되지 않음」을 표시한다.
4. **반영 실패의 회복**: config 쓰기가 실패하면 적용 결과 안내가 그 실패를 말하고(스냅숏은 이미 기록됨), 화면은 3 의 불일치를 보여 주며, 운영자가 누르는 「config 에 다시 쓰기」(세션·CSRF·audit, 스냅숏 desired 값을 seam 으로 한 번 저장)를 제공한다.
5. **시험**: seam 을 배선한 채 적용 성공을 지나는 새 시험(적용 성공 시 정확히 1 회, 실패·미확인·CSRF 누락 시 0 회)과 세 값 표시·불일치 안내·회복 동작·엔진 값 RPC 시험을 둔다.

## 이 change 가 하지 않는 것

- 엔진 자동 재기동·실행 중 재로드. 재기동은 사람이 안전한 창에서 한다(손절 공백).
- 스냅숏에 이미 남은 선택을 config 로 자동 복사(정본 `common-exit-policy` 「migration, 설치 또는 기동만으로 공통 정책을 채우거나 변경해서는 안 된다」). 배포 뒤 불일치는 3 의 안내와 4 의 사람 버튼으로만 해소.
- 이미 열린 포지션의 정책 재적용(다음 change), 장기 보유(그다음 change), ladder 값·추적 % 변경, 엔진 진입 손절 % 설정화.
- 스냅숏의 `EffectiveEntry`·activation manifest 표시의 의미 정리(엔진과 무관한 표시 — 후속 후보로 issues 에 기록).
- 다른 최적화 키의 엔진 연결(현재 등록 키는 `exit.common-policy` 하나뿐, evidence §4).

## Capabilities

### Modified Capabilities

- `operator-console`: 최적화 화면이 공통 정책의 세 값(콘솔 선택·다음 기동 값·실행 중 엔진 값)과 불일치 안내를 보여 주고, config 반영 실패를 사람이 다시 쓰는 경로를 가진다는 요구 추가.
- `common-exit-policy`: 최적화 적용이 config seam 을 거쳐 저장되어야 하고 화면의 현재 선택은 config 값이어야 한다는 요구 추가(기존 「운영자가 HYBRID_50 승인」 시나리오의 기전 고정).

## Impact

- 기존 함수 본문 편집(gate ⑤ FLM 대상, `analysis/edit-surface.md` 확정): `Console.handleOptimizationSave`, `validateOptimizationForm`(D5 의 새 action), `Console.handleOptimization`, `Console.commonPolicySummary`, `selectedCommonPolicy`, `PositionPolicyCommandService.Runtime`, 그리고 화면 문구를 고정한 a175 시험 함수 `TestExitPresetsCompareInOneTable`(D4 문구 변경 — 시험 함수 번들 필요). `engine.go` `NewContext`·`NewOrderPath`, `engine_assembly.go` `assembleEngine` 는 a166 census 고정 — **편집 금지**(evidence §7).
- 선언 편집: `positionpolicy.ManagementRuntime` 필드 2(`CommonPolicy` · `CommonPolicyKnown`), `optimizationPage` 필드, `ExitPolicySettings` 주석, 최적화 템플릿. `PositionPolicyCommandService` 는 이미 `commonPolicy` 를 가짐(evidence §4).
- 엔진 동작: 주문·손절·익절 판정 경로 무편집. 엔진은 지금처럼 기동 때 config 를 읽는다. 기본(config 비어 있음 = RATCHET) 동작 불변.
- 브로커 호출·원장 스키마 변경 없음. 설정 토글 없음 — 정본 요구의 수리.
- 운영 반영: 이미지 교체(`make image CHANGE=a216-…`) 뒤, 실제 정책 변경 효과는 운영자가 적용하고 엔진을 재기동했을 때만. 배포 전 운영 config 값과 스냅숏 desired 값을 Manager 가 대조해 사용자에게 보고(값 종류만, 계좌 정보 없음).
- 진행 중 change 와의 겹침: 없음(콘솔 `optimization.go` · `position_policy_command.go` 를 만지는 활성 change 0 — 구현 1.1 에서 재확인).
