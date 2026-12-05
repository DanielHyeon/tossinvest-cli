# a218 구현 적대 리뷰 r1 (다른 컨텍스트, 2026-12-03)

대상: worktree `/home/daniel/tossos-work/a218` HEAD `3002b47fc`, diff `314dbfed8..3002b47fc`. 읽기 전용, 실험은 스크래치 사본
(`git archive` → `scratchpad/r/{head,base,mut}`)에서만 함. 운영 config · 저널 · 자격 증명에 손대지 않음.

## 판정

**고친 뒤 머지 가능**. P0 · P1 은 없음. P2 1 개는 시험 공백이고(현재 코드는 맞음) 시험 하나로 닫힘.

## 결함 (심각한 것부터)

### P2-1 D4 경계(관측가 = 저장 보호선)를 고정하는 시험이 없음 — 「확인함」(변이 생존)
- 자리: `internal/app/engine/a218_trailing_floor.go` `dropBreachedAdmittedFloor` — `riskcalc.CompareDecimal(quote.Price, m.floorExpectedState.Baseline); err != nil || below >= 0`.
- 변이 `below >= 0` → `below > 0`(관측가가 저장 보호선과 **같아도** a150 하한을 뺌)을 사본에 넣고 `go test -tags tossos_testseams -run 'TestA218|TestA150' ./internal/app/engine`
  을 돌림 → **rc 0, SURVIVED**.
- 실패 시나리오: 저장 보호선 B = 90, admitted stop A = 95, 관측가 q = 90. 지금 코드: q < B 가 아니라 a150 하한을 남김 → 95 돌파 → 한 주기 보류 → 다음 주기 무장(기존 동작).
  변이 코드: a150 하한을 뺌 → 평가기의 엄격 `<` 로 90 은 돌파가 아님 → 발의 없음. a150 하한도 커밋되지 않음. 그래서 **가격이 B 에 머무는 동안 매 주기 admitted stop 손절이 안 나감**.
  안전 불변식(손절 지연 금지)이 걸린 비교인데 회귀를 잡는 시험이 없음.
- 고침: 시험 6 의 짝을 하나 더 둠 — q = 저장 보호선(예: 90) → a150 하한 유지 · `ArmSuppressedFloorReconciliation` 한 주기 · 다음 주기 무장.

### P3-1 D1 「하한 < 관측가」 경계(하한 = 관측가)를 고정하는 시험이 없음 — 「확인함」(변이 생존)
- 변이 `raiseTrailingFloor` 의 `below >= 0` → `below > 0`(하한 = 관측가도 적용) → 같은 시험 묶음이 **rc 0, SURVIVED**.
- 영향: 하한이 관측가와 같은 값으로 커밋됨. 그 주기에는 돌파가 아니지만(엄격 `<`), 다음 틱이 조금만 내려가도 바로 매도됨. 결정 ② 와 spec 의
  「하한이 이번 관측가 **이상**이면 적용하지 않는다」 경계를 아무 시험도 못 박지 않음(M04 는 조건을 통째로 지운 변이라 경계 등호를 못 봄).
- 고침: 함수 수준 단언 하나 — 예: HW 72100 · 관측가 70658(= 72100 × 0.98) → 무동작.

### P3-2 눌림 기록이 판정에 쓰이지 않은 시세도 기록함(design D5 와 다름) — 「확인함」(코드 읽기)
- `recordGivebackMarks` 는 주기의 `quotes` 맵 전체를 읽고 `quoteUsable` · 판정 진입 여부를 보지 않음. 만료된 시세(`unobservedQuoteExpired` 로 판정을 건너뛴 포지션)와
  `checkLadderPolicyStillFits` · 정책 identity 에서 거절된 포지션도 기록됨. design D5 는 「판정이 쓰는 관측가를 순회 중 메모리에 모으고」 라고 적음.
- 안전 영향은 없음(정보성 표). W 재조정의 근거 데이터에 판정하지 않은 관측이 섞임. 고치거나 design 문구를 실제 동작에 맞춰 적을 것.

### P3-3 `INSERT OR IGNORE` 가 CHECK 위반을 오류 없이 버림 — 「확인함」(구현자 기록과 같음, 시험이 이 동작을 고정)
- 엔진은 네 임계만 만들어서 지금 실제 피해는 없음. 다만 나중에 임계 목록을 고치면 그 행이 조용히 사라짐. PK 충돌만 무시하는
  `ON CONFLICT(position_id, instance_seq, lifecycle_generation, threshold_bp) DO NOTHING` 을 쓰면 CHECK 위반이 오류 → 실패 로그로 드러남. Manager 판단.

### P3-4 눌림 기록이 주기 끝 defer(보호 경보 flush)보다 먼저 돎 — 「확인함」(코드 읽기)
- `ObserveOnce` 의 `defer o.flushStrategyProtectionAlerts(ctx)` · `defer o.endExitOrderCycle(ctx)` 는 return 때 돎. 그래서 `recordGivebackMarks`(busy 최대 50 ms
  + INSERT · fsync FULL) 뒤로 밀림. 손절 판정 · 제출은 이미 끝난 뒤라 손절 지연은 0. 보호 경보 · 주문 줄 쓰기만 ms 단위로 늦어짐. design 은 settleUnobserved 뒤만
  정했고 defer 와의 순서는 정하지 않음. 문서화하거나 받아들일 것.

### P3-5 기동 audit 실패 문구를 a197 것에서 그대로 복사함 — 「확인함」
- `engine.go` 의 a218 갈래가 `"engine: recording the automation-gate audit trail: %w"` 를 씀. 실패했을 때 어느 행인지 구분되지 않음. 문구만 고치면 됨.

## 공격 항목별 확인 결과(결함 아님)

1. **judge · judgeLadder · judgeRatchet**
   - D3 재귀는 깊이 1 임(되돌린 m 은 `trailing.raised=false`). 첫 평가 앞에 있는 것은 `ladderFor` · `checkLadderPolicyStillFits` · `snapshotContext` ·
     `Evaluate*Snapshot`(순수 함수)과 오류 갈래의 `alertRefused`+return 뿐임. `noteHeldProposal` · `StampExitSnapshotQuarantineSelector` 는 `judge` 안에서
     재귀 앞에 있어 한 번만 돎. 저널 쓰기는 `record` · `refresh` 에만 있고 재귀 뒤에 있음. 부작용이 두 번 돌지 않음 — 「확인함」.
   - 되돌림은 정확함: Baseline 은 fitBaseline(a150 반영 값)으로, 울타리는 ownsFence 일 때만 nil 로 돌림.
     사본 변이로 확인: ownsFence 무시 → 4 시험 CAUGHT, 재귀를 `return nil` 로 → CAUGHT(7 · 8).
   - 발의가 있는 주기에 하한이 커밋되는 경로를 찾지 못함. 이유: floor < q 이므로 「하한 판 돌파 ⇔ OFF 판 돌파」. rung · partial 판정은 baseline 과 무관함
     (ladder.go 3~6, ratchet.go 3~5 읽음). 그래서 D3 (a) 가 하한 판 스냅숏만 봐도 충분함.
   - OFF golden 은 의미 있음. 시험 파일 + golden 을 base `314dbfed8` 사본에 넣어 돌리면 **PASS**(golden = 편집 전 출력).
     토글을 항상 참으로 바꾼 변이는 golden 시험 자신이 CAUGHT 함(S2 RATCHET c1 에서 하한 70658 이 섬).
2. **D4**
   - 조건 `q < floorExpectedState.Baseline`(저장 보호선)은 spec 과 맞음. D4 주기의 표 교체 방어 비교값은 a150 값임.
   - 변이로 확인: D4 호출 제거 → 시험 6 · 6p · 15(다)가 **동작으로** CAUGHT(a163 핀 없이 `-run 'TestA218|TestA150'`).
     가격 조건 제거 → a150 시험 5 개 + a218 3 개 CAUGHT. 장부의 M17 · M18 은 진짜임.
   - 경계 등호는 P2-1 참고.
3. **D1 수치**
   - 트리거는 경계 포함 `>=` 임. watermark 는 `max(HW, q)`.
   - KR 판별은 `clock.ParseMarket`.
   - `ScaledPrice` 는 evaluator 의 `formatPrice` 를 그대로 부름. 본전은 costs 의 `'f'` 표기 → parseRat 이 받음.
   - 모든 비교는 `riskcalc.CompareDecimal`/`MaxDecimal`.
   - 본전 오류는 D1 앞에서 return 함.
   - 재상향 고리 없음: 커밋된 HW = probe = watermark 라 다음 주기 floor 와 같고, `> baseline` 이 거짓이 됨.
4. **D5**
   - 전용 핸들: 같은 `dsn()`, busy 50, `SetMaxOpenConns(1)`.
   - defer 롤백과 엔진 recover 가 있음. `Context.Close` 가 저널보다 먼저 닫음. 토글이 거짓이면 열지 않음.
   - 메모리 집합은 커밋 뒤에만 갱신하고, 관리 목록에 없는 키는 지움.
   - PK 에 `lifecycle_generation` 이 있음. v38 은 추가만 함. v37→v38 시험이 있음.
   - 시간 시험(500 ms 상한)은 M24(5 s)를 가를 만큼 의미 있음.
5. **설정 · 배선**
   - raw 포인터 병합이 automation_gate 조기 반환 앞에 있음. 기본값 false.
   - 콘솔 저장 뒤에도 키가 보존됨(시험 있음). schema 에 키가 있음.
   - exitwiring 이 기동 때 bool 사본을 덮어씀. `NewContext` 에 RecordChange 가 있음.
   - a163 렌더 diff(judge-diff.txt)는 추가된 다섯 줄뿐임. a166 NewContext diff 는 RecordChange 갈래 하나뿐임. 숨은 변경은 없음 — 「확인함」(diff 원문 대조).

## 실행 원문

- 시험 명령(사본 `scratchpad/r/head`, `GOCACHE` 전용, **`-trimpath` 없이**):
  - 무태그: `go test -count=1 -timeout 50m ./internal/app/engine/ ./internal/journal/` → **rc 0**(engine ok 965.6 s · journal ok 1187.1 s)
  - 태그: `go test -count=1 -timeout 50m -tags tossos_testseams ./internal/app/engine/` → **rc 0**(ok 557.8 s)
  - 작은 패키지: `go test -count=1 ./internal/obs/ ./internal/audit/ ./internal/config/ ./internal/exitpolicy/ ./internal/accountbudgetruntime/` → **rc 0**
- 첫 시도는 `GOFLAGS=-trimpath` · 기본 10 분 timeout 으로 돌렸고 실패했음. 원인은 둘이고 결함이 아님:
  - a087 · a111 이 소스 파일을 직접 여는 시험이라 trimpath 에서 「no such file」.
  - 병행 변이 실행 부하로 fsync 가 느려져 timeout.
- 변이(사본 `scratchpad/r/mut`, 대조군 `-run 'TestA218|TestA150'` 무변이 rc 0 GREEN, 자리마다 정확히 1 회 치환 단언, 실행 뒤 원복 — 하네스 `scratchpad/r/mut.py`):

| 변이 | 결과 |
|---|---|
| D3 (a) 발의 검사 제거 | CAUGHT(7 · 8 · 11) |
| D4 가격 조건 제거 | CAUGHT(a150 5 + a218 3) |
| D4 호출 제거 | CAUGHT(6 · 6p · 15(다) — a163 핀 없이) |
| ownsFence 무시(a218 울타리 남김) | CAUGHT(7 · 8 · 10b · 11) |
| 재평가 대신 `return nil`(ladder) | CAUGHT(7 · 8) |
| 토글 항상 참 → OFF golden | CAUGHT(golden) |
| **D4 `below >= 0` → `> 0`** | **SURVIVED** → P2-1 |
| **D1 `floor < q` → `floor <= q`** | **SURVIVED** → P3-1 |

## 보지 않은 것

- `make gate` · `make test-race` 전체 · `make test-seams` 전체 · cmd/tossctl · execgw 태그 시험은 돌리지 않음.
- 장부 34 개 중 위 6 개만 다시 잼. 나머지는 장부 원문을 믿음.
- 구현자의 `test-seams-relevant.txt`(17:35)는 GREEN 커밋(17:53) 이전 작업 트리 기준이고, 로그 머리에 HEAD 가 없음. 이 리뷰의 재실행이 HEAD `3002b47fc` 를 독립으로 잼.
