# a216 Design — 공통 익절 정책 선택이 엔진에 닿는다

> 작성: Manager(2026-12-02). 개정 r1(2026-12-02): proposal-freeze 적대 리뷰 1회차(P0 1 · P1 9 · P2 9, `review.md`) 반영 — config 쓰기를 적용 트랜잭션 안으로 옮기고 「config 에 다시 쓰기」(옛 D5)를 없앴다.
> 근거는 `analysis/evidence.md`(§ 번호)·`analysis/edit-surface.md`·`analysis/ast-evidence/`. 분기 주장은 그 AST 열거 인용 — 구현 단계에서 현재 HEAD 로 재대조.

## 1. 현재 구조 (evidence §2~§6)

```
콘솔 /optimization ──apply──▶ optimization.Store.apply (optimization-control.db tx: desired 만)   ✗ 엔진 미소비
엔진 기동 ──NewOrderPath(engine.go:377)──▶ config.json 1회 로드 ──▶ Engine.ExitPolicy.CommonPolicy
                                                     ├ exitwiring.go:343 · reconcileloop.go:386 · strategy_entry_supervisor.go:366
                                                     └ PositionPolicyCommandService.commonPolicy (READOPT · Runtime)
config seam (cmd/tossctl/exitpolicysettings.go): validate → flock → splice → 원자 rename → best-effort audit. 생산 호출자 0.
```

`Store.apply`(`store.go:712-`)는 한 SQLite tx 안에서 capability 를 읽고, **이미 적용된 capability 면 만료·확인·CAS 검사 전에 그 당시 결과 스냅숏을 `Replayed` 로 돌려준다**(`:766-772`, 직접 읽음). 그 뒤 순서: notBefore/만료 → 확인 → CAS(`:790`) → 후보 검사 → 쓰기 → commit.

## 2. 결정

### D1. 엔진이 읽는 권위는 config 하나다 — 스냅숏은 preview·확인·이력이다

엔진이 스냅숏을 읽게 하는 안은 엔진 기동 경로(a166 고정 `NewOrderPath`)를 만지고 엔진→optimization DB 의존을 만든다. 기각.

### D2. config 저장은 적용 트랜잭션 안, commit 직전 — 실패하면 적용 전체가 실패한다

`optimization.ApplyRequest` 에 선택적 훅 `BeforeCommit func(next Snapshot) error` 를 둔다. `Store.apply` 는 **모든 검사(만료·확인·CAS·후보)와 스냅숏 쓰기가 끝난 뒤, `tx.Commit()` 직전에만** 훅을 부르고, 훅이 오류면 tx 를 rollback 하고 적용 실패(새 오류 `ErrExternalCommitFailed`, 원인 포함)를 돌려준다.
- **Replayed 갈래는 훅에 닿지 않는다**(`:766-772` 가 훅보다 앞에서 반환) — 재전송·만료·미확인 요청은 config 를 쓰지 않는다(리뷰 P0-1).
- 콘솔 `apply` 갈래가 훅을 넘긴다: `next.Desired["exit.common-policy"]` 를 `strings.TrimSpace` 한 값(없으면 빈 값 = RATCHET)으로 `ExitPolicies.Save` 를 **정확히 한 번**. 값 비교·`Load` 없음 — preview 가 같은 값을 거절하므로(store preview B12) 적용은 늘 값을 바꾼다. config 가 이미 같은 값이어도 저장(audit 의 Old=New 한 줄 — 수용).
- 직렬화: 훅은 SQLite 쓰기 tx 가 열린 동안 돈다 — 두 탭의 적용은 tx 단위로 직렬화되고, 늦은 쪽은 CAS(`:790`)에서 거절된다(리뷰 P1-7 의 경합 창 제거). 구현 1.x 에서 `BeginTx(ctx, nil)` 의 SQLite 잠금 시점(쓰기 시작 시 RESERVED)을 확인해 훅이 쓰기 잠금 뒤에 있음을 시험으로 고정한다.
- 남는 창: 훅(Save) 성공 뒤 `tx.Commit()` 이 실패하면 config 는 바뀌고 스냅숏은 그대로다. 화면은 config 를 진실로 보여 준다(D3). 발생 조건은 SQLite commit 실패(디스크) — 수용, issues 에 기록.
- 오류 두 개를 store 가 구분해 돌려준다(Manager 결정 2026-12-02, 1.3b 보고 #2·#3 — 콘솔 플래그가 아니라 store 가 안다):
  - `ErrExternalCommitFailed` — 훅이 실패해 rollback 함(원인 감쌈). 콘솔: **500**, 「config 저장 실패 — 적용되지 않음(최적화 이력 불변, 엔진에 닿지 않음). 사유: … 다시 시도하라.」
  - `ErrCommitAfterExternal` — 훅은 성공했고 그 뒤 `tx.Commit()` 이 실패함(원인 감쌈). 콘솔: **500**, 「config 는 저장되었을 수 있음 — 최적화 이력 확정 실패. 아래 『다음 기동 값』을 확인하라.」(기본 갈래의 「아무것도 변경되지 않았다」를 쓰지 않는다.)
  - 훅이 없을 때 `tx.Commit()` 실패는 기존 그대로.
- `ExitPolicies` 가 nil(생산에선 없음 — edit-surface 전제 (a), 시험·개발 조립)이면 훅 없이 적용하고 결과 안내가 「config seam 미배선 — 엔진에 닿지 않음」을 말한다. 기존 seam 없는 apply 시험 3 개의 성공 기대 유지.
- 되돌리기 적용도 같은 `apply` 갈래 — 빈 값 저장은 `ExitPolicy.validate` 가 받는다(`config/engine.go:76-80`).

### D3. 카드의 값은 기존 필드 행에 — 진리표대로

새 블록을 만들지 않고 기존 필드 행(리뷰 P1-5)을 쓴다:

| 라벨 | 값의 출처 | 모를 때 |
|---|---|---|
| 콘솔 선택(desired) | 스냅숏 desired | 스냅숏 Read 실패 — 기존 fail-closed(폼·버튼 0, `TestOptimizationLoadingModelIsServerBlockingAndReadFailureIsFailClosed`) |
| 다음 기동 값(config) — 새 줄 | `ExitPolicies.Load` 를 trim | 「알 수 없음 — 사유」 |
| 실행 중 엔진 값(effective) | D5 RPC | 「알 수 없음 — 사유」 |

- 이 키의 effective 는 지금 늘 descriptor 대체값(「기존 RATCHET 유지」)이다 — 그것을 엔진 값으로 바꾼다(정본 「현재 desired·현재 effective 구분」의 effective 가 엔진의 실제 값이 된다).
- 정책 타일의 **선택 표시는 config 값**, 적용 **버튼 비활성은 스냅숏 desired 와 같을 때**(preview 거절 규칙과 같은 기준) — 두 필드로 나눈다(리뷰 P1-1). 그래서 스냅숏 X·config Y 일 때 Y 타일은 「선택됨」이지만 눌러서 적용할 수 있고, 그 적용이 둘을 맞춘다.
- 설정 요약(`commonPolicySummary` → `selectedCommonPolicy`)도 같은 한 함수로 config 값을 쓴다 — `handleOptimization` 의 인라인 복사를 없앤다. config 를 모르면 요약도 「알 수 없음」.
- 문구 「현재 desired · 선택됨」(템플릿)은 「현재 선택(config · 다음 기동 값)」으로 — a175 시험 `TestExitPresetsCompareInOneTable` 본문 편집, 번들 1.4.1.
- 안내(비교에 낀 **두 값**을 알 때만 — 리뷰 r2 P1-1, 쌍 단위):
  - config ≠ 엔진 → 「다음 엔진 기동부터 적용 — 사람의 재기동뿐 아니라 자동 재시작·이미지 배포도 기동이다. 엔진 정지 동안 손절 없음, 사람이 재기동한다면 두 시장 닫힌 창에서」(리뷰 P2-6).
  - 스냅숏 ≠ config → 「콘솔 선택(X)과 다음 기동 값(Y)이 다름 — X 를 엔진에 넣으려면 먼저 Y 를 적용해 맞춘 뒤 X 를 적용(두 단계)」. Y 가 빈 값이면 첫 단계는 공통 정책 없는 버전으로의 되돌리기. 중간 단계는 config 를 바꾸지 않는다(이미 Y). store 변경 없음(리뷰 r2 P1-2, Manager 결정: 두 단계 수용). 별도 버튼 없음.
  - 버튼 라벨 2×2(선택 표시 × 비활성): 선택·활성 = 「다음 기동 값 — 콘솔 선택과 맞추기 위해 적용」, 선택·비활성 = 「현재 적용됨」, 비선택·비활성 = 「이미 콘솔 선택 — 엔진에 넣으려면 먼저 다음 기동 값을 적용」, 비선택·활성 = 기존 「이 preset 선택 · 미리보기」.
  - config 값이 미등록 ID(`LoadRawEngineExitPolicy` 의 `Rejected`, `exit_policy_io.go:28`)면 선택 표시 없이 「거부됨 — 사유」, 엔진 Runtime 이 미등록 ID 를 돌려주면 그 값 그대로 「미등록 정책」 표시(리뷰 r2 P2-6).
  - 어느 값이든 「알 수 없음」이면 그 값이 낀 비교 안내를 내지 않는다.

### D4. preview 는 실제 before 를 보여 준다

정본 「위험 설정은 before/after 확인을 요구한다」(operator-console:556-557, contextual 키)를 지키기 위해, preview 화면에 스냅숏 기준 before 와 함께 **「다음 기동 값(config) = 실제로 바뀌는 before」** 를 표시하고, 편입 floor-only 토글이 그 after 에서 유효/무시인지(리뷰 P1-8)를 읽기 전용으로 표시한다. 확인 방식은 기존 그대로(체크·대기, 확인 문구 입력 없음 — 정본 MUST NOT · 사용자 지시).
- floor-only 판정은 기존 `config` 의 규칙(`a208_floor_only_ignored.go:13-24` 의 비공개 `floorOnlyIgnoredReason`)을 **새 파일의 공개 감싸개**로 부른다 — 기존 본문 무편집, 새 규칙 없음(Manager 결정 2026-12-02, 1.3b 보고 #1). 값은 기존 adoption 설정 seam(`c.opts.Settings.Load` — `FloorOnlyExit` 는 채워지고 `FloorOnlyIgnored` 는 기동 때만 채워지므로 감싸개로 다시 판정)으로 읽고, 모르면 「알 수 없음」.
- 결과 안내와 카드에도 같은 floor-only 한 줄.

### D5. 실행 중 엔진 값은 기존 읽기 RPC 로

`positionpolicy.ManagementRuntime` 에 `CommonPolicy string \`json:"common_policy"\`` 와 `CommonPolicyKnown bool \`json:"common_policy_known"\`` 두 필드. `PositionPolicyCommandService.Runtime` 이 이미 가진 `s.commonPolicy` 와 Known=true 를 채운다. 엔진 꺼짐·미배선·오류·Known=false(필드를 모르는 옛 엔진)는 「알 수 없음」. `/optimization` 핸들러는 `c.opts.PositionPolicies` 를 Runtime 만 가진 좁은 지역 인터페이스로 받아 쓴다(정본 「최적화 화면은 최소 권한 seam 만」, 리뷰 P2-4). `NewContext`·`NewOrderPath`·`assembleEngine` 무편집(a166).

## 3. 안전

- 엔진 판정·주문·손절 경로 무편집. 엔진은 지금처럼 기동 때 config 를 읽는다. config 비어 있음 = RATCHET 불변 → 토글 OFF = 이전 동작.
- 정책 변경은 열린 포지션을 바꾸지 않는다(동결 exit snapshot, `openState` B5).
- **편입 부수효과**: 공통 정책을 BALANCED·빈 값으로 바꾸면 `floor_only_exit=true` 가 무시되어 다음 기동부터 새 편입이 부분익절을 포함한다(a208). 이 change 는 그 규칙을 바꾸지 않고 D4 로 보이게만 한다.
- config 쓰기는 기존 seam(잠금·원자 교체·audit). audit 은 best-effort — 실패가 화면에 안 보인다(기존 성질, issues).
- 콘솔은 엔진을 재기동하지 않는다.
- 시험과 실측은 운영 audit·config·DB 를 건드리지 않는다: cmd/tossctl 시험과 4.3 실측은 `TOSSOS_DATA_DIR`·임시 `--config-dir` 필수, 실행 뒤 운영 audit 파일 mtime 불변 확인(리뷰 P1-9).

## 4. 시험 (RED 먼저)

1. 적용 성공 → 훅에서 Save 정확히 1 회, 인자 = trim 된 결과 desired. preview 단계 Save 0.
2. 재전송(Replayed)·만료·notBefore 전·미확인·CAS 충돌·CSRF 누락·GET → Save 0, config·audit 불변.
3. 훅 오류(Save 실패) → `ErrExternalCommitFailed`·500·스냅숏 버전 불변(rollback)·안내 문구; 훅 성공 뒤 commit 실패(시험용 실패 주입) → `ErrCommitAfterExternal`·500·「config 는 저장되었을 수 있음」 문구.
4. rollback 으로 키 제거 → Save 1 회, 빈 값.
5. 두 적용 동시 → 하나만 성공(CAS), Save 1 회 — 훅이 쓰기 잠금 뒤에서 돈다.
6. seam nil → 적용 성공 + 「config seam 미배선」 안내.
7. 타일: 스냅숏 X·config Y → Y 선택 표시, Y 버튼 활성, X 버튼 비활성; 설정 요약 = Y; config 에 공백 든 값(`" HYBRID_50 "`, 픽스처 파일을 직접 씀 — Save 경유 금지)도 Y 로 인식.
8. 진리표: 세 값 × {같음 · 다름 · 모름} 의 안내 유무, 「알 수 없음」 문구, 빈칸·영값 없음.
9. `Runtime` 이 Known=true 와 기동 config 값(빈 값 포함)을 돌려준다; 옛 엔진 응답 JSON 리터럴(필드 없음)을 `positionpolicyrpc` 디코더로 풀면 Known=false → 화면 「알 수 없음」, 재기동 안내 없음.
10. preview 에 실제 before(config)와 floor-only 유효/무시 표시.
변이: 훅 호출 삭제 · 훅을 Replayed 갈래 앞으로 이동 · 훅 오류 무시(commit 강행) · 훅을 검사 앞으로 이동 · trim 삭제 · 선택 표시를 스냅숏 우선으로 · 버튼 비활성을 config 기준으로 · Known 무시 · floor-only 표시를 고정값으로 — 각각 위 시험이 잡는지.

## 4b. r2 보강 (proposal-freeze 리뷰 2회차, Manager 결정 2026-12-02 — 구현 중 반영)

- 시험 1~6 은 **실제 `*optimization.Store`**(임시 DB)로 돈다 — `fakeOptimizationCommander.Apply` 는 훅을 부르지 않아 공허하다(r2 P2-9).
- 시험 5b(결정적, r2 P1-3): 훅 안에서 둘째 Store(짧은 busy_timeout)로 다른 capability 를 Apply → `ErrVersionConflict`·그 훅 0 회. 변이 「훅을 검사 뒤·CAS UPDATE(877) 앞으로」를 추가.
- 시험 3b: 훅 성공 뒤 commit 실패는 **훅 안에서 ctx cancel** 로 주입(생산 seam 불필요). 그 경우의 원인에는 디스크뿐 아니라 요청 취소(탭 닫기 — `BeginTx(r.Context())`)도 있다 — config 만 바뀌고 이력 불변, 카드가 진실을 보여 주고 같은 값 적용으로 맞춘다(수용, r2 P2-1). **구현 리뷰 r1 P2-1(2026-12-02, 실측)**: 요청 취소는 tx 를 비동기 rollback 해 잠금을 풀므로 훅이 잠금 밖에서 돌 수 있었다 — 콘솔은 `context.WithoutCancel` 로 Apply 를 불러 이 원인을 없앤다. 남은 원인은 commit 자체의 실패뿐.
- Replayed 결과 안내는 「config 저장됨」을 말하지 않는다(「이미 적용된 요청 — 다시 저장하지 않음」), 시험으로 고정(r2 P2-3).
- 최소 권한: D4 의 adoption 읽기는 `Load` 만 가진 지역 인터페이스로(정본 operator-console:1520-1521, r2 P2-4).
- floor-only 표시: adoption 판정 거부(verdict 비어 있지 않음 — 엔진이 블록을 0 으로 둠, `engine.go:317-318`)면 「편입 설정 거부 — 토글 무효」, `Enabled=false` 면 「편입 꺼짐 — 해당 없음」; after 정책으로 판정(변이 「before 로 판정」 추가)(r2 P2-5).
- 훅 불변식: 훅은 Save 한 번 뒤 아무것도 하지 않는다(주석 + 시험 — 「훅 오류면 config 불변」은 Save 가 rename 전에만 실패한다는 사실에 기댐, `installBytes` rename 마지막)(r2 P2-7).
- `ErrCommitAfterExternal` 문구는 「아래」 대신 `/optimization` 링크(r2 P2-8).
- preview 에서 config 가 이미 after 와 같으면 「config 불변 — 이력만 맞춤」 표시. 변이 추가: preview 실제 before 를 스냅숏 값으로, Replayed 안내 문구(r2 P2-10).
- 훅 건너뛰기(변경 집합에 키 없음)는 `shortcut:` 주석만, 훅 nil 거절 가드는 넣지 않음(YAGNI — HTTP 403 시험이 고정, r2 P2-11).
- 훅이 flock 에서 오래 막히면 같은 DB 의 다른 preview·apply 가 busy_timeout 5 초 뒤 실패(조회 GET·엔진·손절 무관) — 수용, issues.

## 5. 남은 위험 / 열린 질문

- 훅 성공 뒤 commit 실패의 창(D2) — 수용, issues.
- 콘솔이 띄우는 엔진 자식 프로세스가 같은 `--config-dir` 를 받는지(spawn 인자)는 미확인 — 구현 1.3b 에서 확인, 다르면 이 change 의 전제가 깨지므로 Manager 에게 보고.
- HTTP API `/api/v1/optimization` 은 계속 스냅숏 desired 와 거짓 effective 를 낸다(`httpapi_reader.go:478`) — 범위 밖, issues.
- 최적화 DB 열기 실패 시 타입만 있는 nil `*Store` 가 `Options.Optimization` 에 들어가 nil 판정이 거짓이 됨(`cmd/tossctl/console.go:262-265,433`, 기존 결함, 1.3b 보고 #4), 사람이 `--config-dir` 없이 `docker exec … engine run` 하면 다른 config 를 읽음(이미지 `XDG_CONFIG_HOME`) — issues.
- `installBytes` fsync 없음, 스냅숏 `EffectiveEntry` 표시는 엔진과 무관, `?notice=` 쿼리 렌더(가짜 안내 가능 — 화면 상태가 진실) — issues.
