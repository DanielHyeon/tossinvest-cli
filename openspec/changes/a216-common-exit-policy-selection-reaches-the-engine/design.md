# a216 Design — 공통 익절 정책 선택이 엔진에 닿는다

> 작성: Manager(2026-12-02). 근거는 `analysis/evidence.md`(§ 번호로 인용)와 `analysis/ast-evidence/`. 이 문서의 분기 주장은 그 AST 열거를 인용한다 — 구현 1.2 에서 현재 HEAD 로 재대조.

## 1. 현재 구조 (evidence §2~§6)

```
콘솔 /optimization  ──apply──▶ optimization.Store (optimization-control.db, desired 만)   ✗ 엔진 미소비
                     ──(a050 이전) ExitPolicySettings.Save ──▶ config.json engine.exit_policy.common_policy
엔진 기동  ──NewOrderPath(engine.go:377)──▶ config 1회 로드 ──▶ c.Config.Engine.ExitPolicy.CommonPolicy
                                                         ├─ exitwiring.go:343 (관측기 → openState)
                                                         ├─ reconcileloop.go:386 · strategy_entry_supervisor.go:366
                                                         └─ PositionPolicyCommandService.commonPolicy (READOPT)
```

config seam(`cmd/tossctl/exitpolicysettings.go`)은 validate → flock → splice → 원자 rename(`installBytes`, fsync 없음) → best-effort audit(`exit_policy.common`, Old/New). 생산 호출자 0(evidence §5).

## 2. 결정

### D1. 저장의 권위는 config 하나다 — 스냅숏은 이력이다

엔진이 읽는 것은 config 뿐이고 정본도 config 저장을 요구한다. 엔진이 스냅숏을 읽게 바꾸는 안(a050 주석의 방향)은 엔진 기동 경로(`NewOrderPath` — a166 census 고정)를 만지고 새 의존(엔진 → optimization DB)을 만든다. 기각(KISS · a166). 스냅숏은 preview·확인·rollback·이력 UI 를 위해 그대로 둔다.

### D2. 적용 순서: 스냅숏 적용 성공 → config seam 1 회

`handleOptimizationSave` 의 `apply` 갈래에서 `Optimization.Apply` 가 성공한 뒤에만, 결과 스냅숏의 `Desired["exit.common-policy"]`(없으면 빈 값 = RATCHET)가 **현재 config 값과 다를 때** `ExitPolicies.Save(config.ExitPolicy{CommonPolicy: v})` 를 한 번 부른다.
- 순서 이유: 확인 체크·capability·CAS 검사는 `Apply` 안에 있다 — config 를 먼저 쓰면 확인 안 한 요청이 config 를 바꿀 수 있다.
- `Replayed`(같은 capability 재전송)여도 값 비교로 판단한다 — 이미 같으면 쓰지 않음(audit 중복 방지), 이전 시도가 config 쓰기에서 실패했다면 이번에 쓴다.
- 이 키가 바뀌지 않은 적용(다른 카테고리 키 — 현재는 없음)은 seam 을 부르지 않는다.
- rollback 적용도 `apply` 갈래로 오므로 같은 규칙. 빈 값 저장은 `ExitPolicy.validate` 가 받는다(`config/engine.go:76-80`, 직접 읽음).
- 값 비교는 양쪽 `strings.TrimSpace` 뒤에 한다 — `LoadRawEngineExitPolicy` 는 trim 하지 않는다(edit-surface 전제 (c)).
- (Manager 결정 2026-12-02, 1.3 보고 #4) `ExitPolicies` 가 nil 이거나 `Load` 가 실패하면 적용을 거절하지 않는다 — 스냅숏 적용은 그대로 성공시키고 D3 와 같은 「config 반영 안 됨(사유)」 안내를 낸다. 기존 seam 없는 apply 시험 3 개(`optimization_review_block_test.go:71`·`:181`, `optimization_lifecycle_test.go:177`)는 안내 문구 단언만 늘 수 있고 성공 기대는 유지.

### D3. config 쓰기 실패는 숨기지 않는다

D2 의 Save 가 실패하면 redirect 안내가 「스냅숏 적용됨 · config 반영 실패(사유) — 엔진에 닿지 않음, 아래 『config 에 다시 쓰기』」를 말한다. 적용을 되돌리지 않는다(스냅숏 쓰기는 이미 확정, 되돌리기 쓰기도 실패할 수 있다).

### D4. 화면의 현재 선택 = config 값, 세 값 표시

- 정책 타일 `Selected` 와 설정 요약(`settings_tabs.go` `commonPolicySummary` → `selectedCommonPolicy`)이 **한 함수**로 config 값(`ExitPolicies.Load`)을 쓴다. 지금 `handleOptimization` 은 그 식을 인라인 복사하고 스냅숏을 먼저 본다(evidence §6) — 그 복사를 없앤다.
- 화면 문구 「현재 desired」(템플릿)는 config 값을 가리키게 되므로 「현재 선택(config · 다음 기동 값)」으로 바꾼다(Manager 결정 2026-12-02, 1.3 보고 #5). 그 문구를 고정한 a175 시험 `TestExitPresetsCompareInOneTable` 의 본문 편집은 시험 함수 FLM 번들을 먼저 만든다.
- 정책 카드에 세 값: 「콘솔 선택(스냅숏)」 · 「다음 기동 값(config)」 · 「실행 중 엔진 값」. 읽지 못한 값은 「알 수 없음 — 사유」(빈칸·영값 금지 — a177 교훈).
- 안내 두 개(동시 가능): config ≠ 엔진 → 「엔진 재기동 후 적용 — 엔진 정지 동안 손절 없음, 두 시장 닫힌 창에서」, 스냅숏 ≠ config → 「콘솔 선택이 config 에 반영되지 않음」 + D5 버튼.

### D5. 「config 에 다시 쓰기」 — 사람 버튼

`/optimization/exit-policy` 의 새 `action=sync-config`(같은 `session0(mutating(...))` 체인, CSRF): 서버가 현재 스냅숏 desired 값을 읽어 다를 때만 seam 으로 한 번 저장(audit 은 seam 이 남김). 브라우저는 값을 보내지 않는다(서버가 정한 값만 — 기존 「서버가 그린 단일 값 필드」 원칙). 폼 검사 `validateOptimizationForm` 이 이 action 의 허용 필드(`action` · CSRF 뿐)를 정하고, 그 밖의 필드(값 필드 포함)는 기존 폼 계약대로 **400 으로 거절**한다(Manager 결정 2026-12-02, 1.3 보고 #1·#2 — `TestOptimizationRejectsUnexpectedAndDuplicateFields` 와 같은 규칙). 확인 체크·대기·타이핑 문구 없음(사용자 지시 「확인 문구 금지」; 이 버튼은 이미 확인된 선택을 config 에 옮길 뿐이고 효과는 다음 기동부터). 기동·배포가 자동으로 부르지 않는다(정본 「기동만으로 채우지 않는다」).

### D6. 실행 중 엔진 값은 기존 읽기 RPC 로

`positionpolicy.ManagementRuntime` 에 `CommonPolicy string` 과 `CommonPolicyKnown bool` 두 필드, `PositionPolicyCommandService.Runtime` 이 이미 가진 `s.commonPolicy` 를 채우고 Known=true(evidence §4 — 서비스는 기동 때 config 값으로 만들어진다). 엔진이 꺼져 있거나 RPC 가 미배선·오류이거나 **Known 이 false(이 필드를 모르는 옛 엔진 — 이미지 교체 뒤 엔진 재기동 전)** 이면 「알 수 없음」 — 빈 문자열을 RATCHET 로 읽어 엉뚱한 재기동 안내를 띄우지 않는다(Manager 결정 2026-12-02, 1.3 보고 #3). 엔진 값이 「알 수 없음」이면 config≠엔진 안내도 내지 않는다. `/optimization` 은 이 RPC 를 지금 부르지 않으므로 새로 부른다(호출마다 dial — 기존 `position_policy.go:240` 과 같은 방식). `NewContext`·`NewOrderPath`·`assembleEngine` 무편집(a166).

## 3. 안전

- 엔진의 판정·주문·손절 경로 무편집. 엔진은 지금처럼 기동 때 config 를 읽는다. 기본(config 비어 있음) = RATCHET 불변 → 토글 OFF 동작 = 이전 동작.
- 정책 변경이 기존 활성 포지션을 바꾸지 않는다(정본 — 열린 포지션은 동결된 exit snapshot).
- config 쓰기는 기존 seam 의 잠금·원자 교체·audit 그대로 — runtime config 변경이 audit 로 추적된다(안전 부트스트랩).
- 재기동 안내 문구는 엔진 정지 = 손절 공백을 말한다. 콘솔은 재기동하지 않는다.

## 4. 시험 (RED 먼저)

1. 적용 성공 + 값 변경 → seam Save 정확히 1 회, 인자 = 스냅숏 desired(새 시험 — seam 배선 apply 성공을 지나는 기존 시험 0, edit-surface 실측). preview 단계는 여전히 0. seam nil·Load 실패 → 적용 성공 + 「config 반영 안 됨」 안내, Save 0.
2. 적용 실패(capability 만료·미확인·CAS 충돌)·CSRF 누락·GET → Save 0 회.
3. 적용 성공 + config 이미 같은 값 / Replayed → Save 0 회.
4. rollback 으로 키 제거 → Save 1 회, 빈 값.
5. Save 오류 → 안내에 실패 문구, 화면에 불일치 안내와 D5 버튼.
6. `sync-config`: 다를 때 1 회·같을 때 0 회·CSRF 누락 403·브라우저가 값 필드를 보내면 400(Save 0).
7. 타일 선택 표시 = config 값(스냅숏 X·config Y → Y 선택), 설정 요약도 같은 값(한 함수 — 인라인 복사 재발 방지 구조 시험).
8. `Runtime` 이 기동 config 의 공통 정책과 Known=true 를 돌려준다(빈 값 포함), 엔진 미배선·오류·Known=false(옛 엔진 응답 JSON 에 필드 없음) → 화면 「알 수 없음」, 재기동 안내 없음.
9. 세 값·두 안내의 렌더(불일치 0/1/2 개) — 빈칸·영값 없음.
변이: D2 의 Save 호출 삭제 · 순서 뒤집기(Apply 전 Save) · 값 비교 삭제 · trim 삭제 · D4 가 스냅숏 우선으로 되돌림 · D6 필드 미채움 · Known 무시(빈 값을 RATCHET 로) · sync-config 가 요청 값을 씀 — 각각 위 시험이 잡는지.

## 5. 남은 위험 / 열린 질문

- 배포 직후 화면의 「현재 선택」이 스냅숏 값에서 config 값으로 바뀌어 보일 수 있다(엔진 동작 불변). 배포 전 Manager 가 두 값을 대조해 사용자에게 보고.
- `installBytes` 에 fsync 가 없다(evidence §5) — 기존 seam 의 성질, 이 change 범위 밖(issues 에 기록).
- 스냅숏의 「Effective entry OFF」 표시는 엔진과 무관하다(evidence §3) — 의미 정리는 후속 후보.
