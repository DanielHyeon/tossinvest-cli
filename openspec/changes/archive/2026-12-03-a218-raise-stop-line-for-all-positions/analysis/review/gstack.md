# a218 gstack 리뷰 (`review` 스킬, 리뷰 전용)

- 대상: `feat/a218-raise-stop-line-for-all-positions`, worktree `/home/daniel/tossos-work/a218`, HEAD `8ed7a81d2`
- 기준: `origin/main` `bad2ba5f5`(merge-base 같음)
- diff 원문: `scratchpad/a218.diff`(34,890줄 — 대부분 openspec analysis), 코드만 `scratchpad/a218-src.diff`(859줄)
- 지킨 범위: 편집 · 커밋 · push · GitHub 게시 · 자동 수정 0. 운영 config · 저널 · 자격 증명 접근 0. GBrain sync 0. Codex 외부 리뷰는 돌리지 않음(외부 전송 승인 없음).

## 판정

**머지 가능(차단 결함 없음). 단, 토글을 켜기 전에 P2-1 을 사용자에게 알리고 결정받을 것.**
손절을 늦추거나 약하게 하는 경로는 찾지 못함(확인함 — 아래 「배제한 것」).

## 결함 (심각한 것부터)

### P0 · P1 — 없음

### P2-1 한 번의 튀는 고가 · 배당락 갭이 전량 청산으로 이어짐 — 「추정」(코드로 확인, 실제 시세 재현은 안 함)

**자리**
- `internal/app/engine/a218_trailing_floor.go:115-128`(`trailingFloorWatermark`): watermark = max(저장 고점, 이번 관측가).
- 같은 파일 `:98`: 「하한 < 관측가」 조건. 튀는 가격 그 주기에는 하한 = 0.98 × 튄 가격 < 튄 가격이라 늘 참임.
- 시세 거름은 `internal/app/engine/exitloop.go:933` 하나뿐: `q.Last <= 0`, NaN, Inf 만 버림. 이상치 검사도, 여러 주기에 걸친 확인도 없음.
- 고점 · 하한을 배당락 · 권리락에 맞춰 고치는 코드가 없음. engine · exitpolicy 에서 `배당|dividend|권리락` 을 rg 로 찾아 0건.

**실패 시나리오 1 — 튀는 가격**
1. KR 포지션, 진입가 10,000, 저장 고점 10,300, 실제 가격 10,250.
2. 한 주기에 NXT 장전 · 장후 체결이나 VI 직후의 얇은 체결로 10,800 이 들어옴.
3. watermark 가 10,800, 하한은 10,584 가 됨. 하한 < 10,800 이고 그 주기에 발의가 없으면 커밋됨(D3).
4. 다음 주기 정상 가격 10,250 < 10,584 → 전량 손절(`ActionLadderStop` · `ActionBaselineBreach`) 무장 · 제출.

**실패 시나리오 2 — 배당락**
- 하한이 관측가 바로 아래(최대 2%)에 있는 포지션이 배당락일에 배당만큼 갭하락하면, 시가에 전량 청산됨.
- 실제 손실은 아님(배당을 받음). 그래도 되돌릴 수 없는 매도가 남.
- 12월 말 결산 배당락이 약 4주 뒤임.

**OFF 와의 차이**
- OFF 에서는 rung lock(진입가 기준 고정 %)과 runner trail 6.5% 만 고점을 따라감.
- 2% 폭의 추적은 a218 이 새로 들여오는 노출임.
- 손절을 늦추는 결함이 아니라 「불필요한 매도」 쪽 위험이라 안전 불변식 위반은 아님.
- design D8 의 사용자 고지 목록에 이 두 경우가 없음.

**권고**
- 토글을 켜기 전에 D8 고지에 두 경우를 넣고 사용자 결정을 받음.
- 코드 수리(예: 하한 커밋은 고점이 두 주기 연속 관측된 뒤에만, 배당락일 처리)는 별도 change 의 issues 후보.

### P3-1 눌림 기록 실패를 진단할 수 없고, 영구 실패면 매 주기 경고 줄이 무한히 남음 — 「확인함」(코드 읽기)

**오류를 버리는 자리**
- `internal/app/engine/a218_giveback.go:110-111`: `Record` 의 `err` 를 버리고 고정 문구 한 줄만 씀.
- `:77`: 거둔 패닉도 같음.
- `:137-141`: 핸들 열기 실패도 같음.
- 그래서 busy, 닫힌 DB, 취소된 ctx, 디스크 가득 참, CHECK 위반이 로그에서 구별되지 않음.
- 구현 리뷰 r1 P3-3 처분의 근거(「CHECK 위반이 오류 → 실패 로그로 드러남」)는 절반만 맞음. 줄은 남지만 원인이 안 보임.

**영구 실패 시 로그 폭주**
- 메모리 집합은 커밋이 성공한 뒤에만 갱신됨(`:115-117`).
- 그래서 영구 실패(예: 저널 읽기 전용 · 디스크 가득 참)면 같은 기록을 매 주기 다시 시도하고, 매 주기 경고 한 줄을 씀. 상한이 없음.
- 엔진 로그는 json-file 10 MB × 3 회전임(design D5 가 인용한 compose.yaml:81-85).
- 그 줄이 쌓이면 a129 청산 주문 줄 같은 증거 줄을 밀어냄. 2026-10-07 손절 줄 0 사례와 같은 계열의 손실임.

**그 밖의 경로**
- 종료 신호가 주기 중간에 오면, 맨 먼저 등록한 defer 가 취소된 ctx 로 `Record` 를 부르므로 실패 줄이 한 번 남음(소음).
- 기동 때 핸들 열기가 한 번 실패하면 다시 시도하지 않음. 그 엔진 수명 내내 기록이 0 이고, 줄은 한 줄뿐임(`:131-142`, 캐시는 성공할 때만).

**고침**
- 오류의 종류(가격 · 수량 없는 sqlite 코드나 `errors.Is` 분류)를 필드로 남기고, 같은 실패의 반복 줄을 한 번이나 시간 간격으로 묶음.

### P3-2 주석 · 설계 문구가 옛 `INSERT OR IGNORE` 를 말함 — 「확인함」

**옛 문구가 남은 자리**
- `internal/app/engine/exitloop.go:346`: 「재시작하면 비고 INSERT OR IGNORE 가 중복을 막음」.
- `openspec/changes/a218-raise-stop-line-for-all-positions/design.md:96`, `:99`도 같은 문구임.

**실제 코드**
- r1 P3-3 수리 뒤 `internal/journal/a218_giveback.go:88-91` 은 `ON CONFLICT(position_id, instance_seq, lifecycle_generation, threshold_bp) DO NOTHING` 임.
- 일부러 CHECK 위반은 오류로 남게 한 것임.
- 주석을 믿고 `OR IGNORE` 로 「되돌리는」 편집이 나오면 그 수리가 조용히 사라짐.

**고침**: 문구 두 곳을 `ON CONFLICT … DO NOTHING` 으로 바꿈.

### P3-3 a218 울타리가 선 주기에 다른 쓰기가 끼면 그 포지션 주기가 실패 줄이 됨 — 「추정」

**자리**
- a218 이 세운 울타리(`floorExpectedState`)는 `internal/journal/exit_state.go:448-466` 에서 대조됨.
- 대조하는 값: snapshot id · 보호선 · 고점 · level · rung · `positions.quantity` · taken · pending.

**실패 시나리오**
- 걸어 둔 부분익절 주문이 workingSet 읽기와 판정 tx 사이에 부분 체결되면 quantity 가 바뀜.
- 콘솔 REAPPLY 커밋이 그 사이에 끼어도 마찬가지임.
- 그러면 `ErrExitObservationConflict` → `exit.cycle_failed` 줄이 남고, 그 주기 고점 · state-only rung 승격이 저장되지 않음.
- OFF 는 같은 경우 복구 선택을 거쳐 커밋함.

**영향**
- 발의가 없는 주기만이라 손절 지연은 0임(D3 가 발의 주기를 OFF 로 돌림).
- 활발한 체결 중 실패 줄이 늘어나는 소음 정도임.
- 운영 고지나 issues 후보로 충분함.

### P3-4 (배포 주의 — 결함 아님) v38 은 토글과 무관하게 적용됨 — 「확인함」

**자리**: `internal/journal/schema.go:6`(`SchemaVersion = 38`)과 `:178` 은 토글을 보지 않고 기동마다 적용됨.

**영향**
- 이 이미지가 한 번이라도 뜨면, v37 이하 롤백 이미지는 저널을 `ErrSchemaTooNew` 로 거부함.
- 그러면 엔진이 안 떠서 손절도 없음.
- 롤백하려면 마이그레이션 전 백업을 복원해야 하고, 그 사이에 쓴 원장 행은 사라짐.
- STORY limits 에 적혀 있음. 「토글 OFF 로 배포하면 롤백도 안전하다」 로 읽히지 않게 배포 고지에 반복할 것.
- 콘솔 · 엔진 이미지는 같은 판이어야 함(`internal/journal/readonly.go:37-63`).

## 배제한 것 (확인함)

**동시성 · 패닉**
- 전용 핸들의 수명: `Context.Close` 가 저널보다 먼저 닫음(`engine.go:652-659`).
- 관측 루프는 Close 전에 끝남: `runtime.go:347-348` 의 `wg.Wait()`, `cmd/tossctl/engine.go:232` 의 `defer ectx.Close()`.
- 생산에서 `ExitObserver` 를 부르는 곳은 하나(`cmd/tossctl/engine.go:677`)이고, `ObserveOnce` 는 단일 goroutine 이 부름.
- `givebackMarked` · `refused` 맵에는 경합이 없음.
- defer 로 등록한 `recordGivebackMarks` 안의 recover 가 `judge` 의 패닉을 삼키지 않음. 스크래치 Go 탐침으로 확인함(바깥 패닉이 그대로 전파됨). 기록 실패가 판정 패닉을 가리는 경로는 없음.

**SQLite**
- `dsn()`(`journal.go:219-227`)은 WAL · `_txlock=immediate` 를 씀. 그래서 두 번째 연결의 쓰기는 판정 tx(busy 5 s) 앞에서 50 ms + fsync 동안만 잠금을 쥠.
- 롤백은 defer 로 하므로 패닉 중에도 잠금이 풀림.

**v37 → v38 마이그레이션**
- 표를 하나 추가만 함. STRICT 는 기존 선례가 있음.
- 데이터가 든 저널은 마이그레이션 전에 백업됨(`journal.go:258-298`).
- `lifecycle_generation` 은 `coalesce(…,1)` 로 읽어서(`apply_hook.go:600`) CHECK ≥ 1 이 한 주기 묶음 전체를 깨뜨리지 않음.

**설정 호환**
- 설정 로더에 `DisallowUnknownFields` 가 없음. 그래서 옛 이미지도 새 키가 든 설정을 읽음(키는 무시됨).
- raw 포인터 병합은 automation_gate 조기 반환보다 앞에 있음.
- schema.json 에 키가 있음.

**로그 내용**: 새 줄 3종(`exit.giveback_mark_failed`)은 고정 문구라 가격 · 수량 · 계좌가 없음.

**손절 지연 · 약화 없음**
- D1 하한은 관측가보다 낮을 때만 섬. 그래서 「하한을 넣은 돌파 ⇔ OFF 돌파」 이고, D3 가 발의 주기를 OFF 입력으로 다시 판정함.
- 평가기(ladder.go:320-440, ratchet.go:340-420)에는 보호선 ≤ 고점 같은 거절 검사가 없음. 하한 때문에 판정이 거절돼 손절이 멈추는 경로가 없음.
- `initial_stop` 은 NOT NULL(`core_domain.go:207`)이라 `initialStopFrom` 이 하한을 초기 손절로 쓰는 일이 없음.
- D4 와 D1 은 한 주기에 함께 설 수 없음(조건이 모순임).

**죽은 코드**: 없음(새 기호는 전부 생산 경로에서 쓰임).

## Gate edits

`Gate edits: 6 listed, 6 read, 0 findings — 0 kept, 0 restored, 0 open`. (GATE_SUMMARY: listed=13 eligible=6 inspected=6 unread=0 tagged={RH-1:1,RH-3?:2,RH-13:1})

| 자리 | 판정 |
|---|---|
| a166 `shapes.json` NewContext | RecordChange 갈래 하나만 바뀜. 근거 diff 는 `analysis/render-hash/newcontext-shape-diff.txt` |
| a163 렌더 해시 3 | 근거는 `judge-diff.txt`, 바뀐 것은 다섯 줄 |
| 새 OFF 골든 | base 에서 생성됐고, 이전 리뷰가 base 사본에서 PASS 로 확인함 |
| a217 시험의 `SchemaVersion != 37` 상수 단언 삭제 | v38 에서 불가피함. 측정 대상(v37 단계 저널의 버전)은 유지됨 |
| 변이 하네스 | 분석 산출물이라 게이트 완화가 아님 |

완화는 없음.

## 실행한 것 · 실행하지 않은 것

**실행한 것**
- 스크래치 사본(`git archive 8ed7a81d2`, `GOFLAGS=-trimpath`, 전용 GOCACHE)에서 다음을 돌림.
  - `go test -count=1 -run 'TestA218' ./internal/app/engine/ ./internal/journal/ ./internal/config/ ./internal/exitpolicy/` → **36 passed / 4 packages**
  - `-tags tossos_testseams -run 'TestA218' ./internal/app/engine/` → **39 passed**
  - `-race -tags tossos_testseams -run 'TestA218' ./internal/app/engine/ ./internal/journal/` → **rc 0**(engine ok 266.1 s · journal ok 30.9 s, 경합 보고 없음)
- Go 탐침 1개: 중첩 recover 가 바깥 패닉을 삼키는지 확인함.
- 적대 서브에이전트 1회(Claude, 다른 컨텍스트). 시험 파일은 요약 모드로만 봄. 결과를 이 보고에 합침.

**실행하지 않은 것**
- 전체 `go test ./...`, `make gate` · `make test-seams` · `make test-race` 전체, 변이 재실행. 전체 시험 요청이 없었음.
- Codex 외부 리뷰. 외부 전송 승인이 없었음.
- gstack Review Army 전문가 분산(specialists 0), gstack review-log 기록.
- 실제 시세 피드로 P2-1 을 재현하지 않음.
