# a226 Review

## proposal-freeze 적대 리뷰 r1 (2026-12-05, HEAD 176e539f8) — 원문

# a226 proposal-freeze 적대 리뷰 r1

대상: worktree `/home/daniel/tossos-work/a226`, HEAD `176e539f8`(base `c7fec3694`), 리뷰 뒤 `git status` 깨끗함(수정 0).
측정: 탐침 `go test ./internal/app/engine/ -run '^TestA226' -count=1 -v` → 주장대로 (a)·(b)×2·(c)×2·(e) FAIL, (d) PASS(로그 `scratchpad/a226/r1-probe.log`).
변이 실측은 `go test -overlay`(worktree 무변, 사본 파일은 `scratchpad/a226/ov/`)로 함.

## 1. 판정

- BLOCKER 0 · P1 1 · P2 3 · P3 7
- **지금 freeze 불가.** P1 과 P2 는 문서(design · spec)만 고치면 됨(코드 0). 고친 뒤 r2 는 P1·P2 반영만 확인하면 됨.

## 2. 발견

### P1-1 변이 M2 는 설계된 시험 1 을 통과함(원장 주장이 거짓)
- 자리: `design.md` 「변이」 M2 행(「`Event` 갈래 무보호 → 시험 1 의 빈 목록 줄 FAIL」), 시험 1.
- 결함: 빈 목록 줄(L172, `Event`)의 쓰기가 패닉하면 단계 recover(L113)가 받고, 처리기 줄 L114 는 `warn=true` 라서 M2 에서도 **보호되는** `Warn` 갈래를 지남. 그래서 패닉이 주기 안에서 거둬짐. 「ObserveOnce 밖으로 안 나감」 단언으로는 M2 를 못 잡음.
- 근거(실측): M2 overlay(Warn 갈래만 회수, Event 무보호)로 탐침 (b) `empty open-order list (L172 event)` → **PASS**(`scratchpad/a226/r1-ov-m2.log`, rc 0). 코드는 `a197_external_opposite_buy.go:114` `o.externalBuyLog(item, true, …)` 와 AST `externalBuyLog` B2 if L445(warn) → L446.
- 처분: 시험 1 에 「한 번만 패닉하는 싱크」(또는 쓰기 시도 수를 세는 싱크)를 쓰고, 그 주기에 처리기 줄(`the external-buy stage panicked and was contained`)이 **없음**을 단언함. 쓰기 시도도 1 회여야 함. M2 행의 예상 실패 근거를 이 단언으로 고침.

### P2-1 M4 와 「givebackFailed 함수 전체 defer」 구현도 「미유출」 단언으로는 살아남음 — 시험 5 를 어떻게 잴지 정해 둘 것
- 자리: `design.md` D2, 시험 5, M4 · M5 행. spec 시나리오 「같은 실패가 이어진 반복 줄에서 싱크가 패닉한다」.
- 결함:
  - M4(B2 무보호)에서는 B2 패닉을 recover(L77)가 받음. 처리기 L79 `givebackFailed("panic")` 은 종류가 `io`→`panic` 으로 바뀌므로 **보호된** B1 으로 감. 그래서 패닉은 밖으로 나가지 않음.
  - D2 의 「회수돼도 B2 반복 집계 초기화」는 쓰기만 감싸면 저절로 지켜짐. 그런데 a129 선례(`writeExitOrder`)처럼 함수 전체에 `defer recover` 를 걸면 L153 초기화를 건너뜀. 그러면 다음 주기에 반복 줄을 곧바로 다시 씀. 초기화를 쓰기 앞으로 옮기면 줄의 `repeats` 필드가 0 이 되어 「정상 싱크 바이트 동일」을 깸.
- 근거(실측, `-tags tossos_testseams` overlay, 시험은 scratch 파일): 영구 io 실패 50 주기 → 10 분 경과 → 그 B2 쓰기에서만 한 번 패닉 → 그 뒤 5 초 주기 3 회를 돌림.
  - 정상 수리 `tfix`: escaped=nil, 새 줄 0.
  - M4 `tm4`: escaped=nil, 새 줄 1(종류 바뀜 줄).
  - 함수 전체 defer `tm5`: escaped=nil, 새 줄 1(반복 줄을 즉시 씀).
  - 로그 `scratchpad/a226/r1-ov-t{fix,m4,m5}.log`.
- 처분 세 가지:
  - 시험 5 의 단언을 「패닉 뒤 싱크를 회복시키고, 반복 간격 안에는 줄 0, 간격 뒤에는 회수 시점부터 센 repeats 한 줄」로 못 박음.
  - D2 에 「givebackFailed 는 함수 전체 defer 금지 — B2 초기화가 쓰기 뒤에 있고 줄이 repeats 를 실음」을 명시함.
  - 원장에 M5′(함수 전체 defer)를 더함.
  - spec 의 「시도된다」는 관측할 수 없으므로 「쓰인다」로 바꿈.

### P2-2 시험 1 과 spec 시나리오 1 의 「같은 주기 다른 포지션 손절 제출 그대로」는 공허함
- 자리: `design.md` 시험 1, `specs/exit-policy/spec.md` 시나리오 「치우기 단계의 줄 쓰기에서 싱크가 패닉한다」 THEN.
- 결함: a197 단계는 `ObserveOnce` defer L541 → `endExitOrderCycle` L239 에서 돎(AST). 즉 그 주기의 모든 판정·제출 **뒤**임. 기존 spec L975 요구도 그렇게 고정함. 수리 전에도 같은 주기 제출은 이미 끝나 있으므로, 이 단언은 수리 전후 모두 참이고 어떤 변이도 못 잡음. 「다음 주기가 정상으로 돈다」도 무엇을 정상으로 볼지 정해져 있지 않음.
- 처분: THEN 을 둘로 바꿈. ① 다음 주기에 그 포지션의 보호 손절이 다시 제출됨(places +1). ② 같은 주기 a197 뒤 단계가 그대로 돎 — 예: 거절 래치 정리, 또는 a129 줄 대기열 비움의 관측. 거슬러 넓힌 회수(예: `endExitOrderCycle` 에서 a197 을 감싸 조기 반환)를 잡을 단언이 필요함.

### P2-3 「같은 줄을 다시 쓰지 않는다(SHALL NOT)」는 모호하고 선례끼리 충돌함
- 자리: spec ADDED 본문, `design.md` D3(「sourceAgeRecovered 선례」).
- 결함:
  - a197 줄에는 래치가 없음. 다음 거절 주기에는 같은 조건이면 같은 줄을 정당하게 다시 씀. 문자 그대로 읽으면 현행 동작이 SHALL NOT 을 어김.
  - proposal 이 a129 규칙의 선례로 든 a198 은 반대로 정함. `a198_clear_cancel_log.go:88` 이 「쓰기가 패닉해 삼켜지면 표시가 남지 않아 다음 주기에 다시 씀」이라고 적고 있음. 반면 `sourceAgeRecovered`(exit_source_age.go:234-238)는 표시를 먼저 세워 다시 쓰지 않음.
- 처분: 「그 회수 안에서 재시도하지 않는다. 다음 주기의 동작은 그 줄이 정상으로 쓰였을 때와 같다(a218 래치 포함)」로 바꿈. D3 은 a198 과 다른 선택임을 한 줄로 밝힘.

### P3-1 a197 토글 OFF 주장에 AST 가 없음
- 자리: `design.md` D4, `proposal.md` Impact(「a197 토글 거짓이면 단계가 열리지 않고」).
- 근거: 이 주장은 `noteExternalBuyBlock` 의 `if !o.opts.ExternalBuyCancel { return }`(a197:74-76, 원문)에 기댐. 그런데 ast-evidence 12 함수에 `noteExternalBuyBlock` 이 없음. 주장 자체는 참임(원문 확인).
- 처분: 그 함수의 AST 를 더하거나, AST 가 있는 `runExternalBuyStage` B1 if L108 + 「대기열에 넣는 자리 하나」를 rg 로 인용함.

### P3-2 시험 8 이 인용하려는 기존 a197 시험이 없음, 「넓은 회수」 변이도 없음
- 근거: `rg -i panic a197_external_opposite_buy*_test.go` → 0. 단계 처리기(L112-116)는 지금까지 시험된 적 없음.
- 처분:
  - 시험 8 은 새로 씀.
  - 원장에 M7 을 더함 — 회수를 `handleExternalBuy` 함수 전체 또는 `runExternalBuyStage` 본문으로 넓힘. 그러면 판독기 패닉의 처리기 줄이 사라져 시험 8 이 FAIL 함.
  - spec 의 「쓰기 밖 패닉을 삼키지 않는다」는 이 변이로만 반증됨.

### P3-3 spec 의 구조 SHALL(「그 쓰기만 감싼 회수」)은 externalBuyLog 에서 시험으로 갈리지 않음
- 근거: `externalBuyLog` 는 쓰기 뒤에 아무 일이 없음(AST 반환 L447, 끝 L449). 그래서 함수 전체 defer 와 좁은 회수가 행동상 같음. D1 의 「인자 조립 · nil 판정은 회수 밖」도 선례 `writeExitOrder`(exit_order_log.go:272-277) · `writeSellableLine`(a225:277-279)과 다름 — 두 선례는 인자 조립을 회수 안에 둠.
- 처분: spec 은 성질(패닉 미유출 · 다른 패닉 비삼킴 · 상태 갱신)만 말하고, 범위 모양은 design 에만 남김. 또는 시험할 수 없다고 명시함.

### P3-4 기존 a218 요구가 이미 약속했고 지금 깨져 있음
- 근거: spec L1255 「그 실패 · 패닉은 판정과 발의에 영향을 주어서는 안 된다 (MUST NOT)」. 싱크 패닉이 프로세스를 내리면 다음 주기 판정·발의가 없어지므로 이 약속이 깨짐. a197 코드 주석 L102-103 도 「단계 안의 패닉은 거둬 관측 루프를 내리지 않음」이라고 약속함.
- 처분: ADDED 는 둬도 됨. proposal Why 에 「기존 요구 위반의 수리」임을 한 줄 적음. 필요하면 a218 요구에 MODIFIED 로 시나리오 하나를 더하는 쪽도 검토함(판정이 둘로 갈리지 않게 문장을 상호 참조).

### P3-5 a129Sink 로는 한 번만 패닉 · 시도 수 세기를 못 함 — 고치면 FLM 대상
- 근거: `a129_exit_order_log_test.go:41-44`. `panics` 를 검사하는 자리가 `onWrite` 보다 앞이라, 패닉 갈래에서는 시도 수를 셀 수 없음. 기존 시험 메서드 본문을 고치면 gate ⑤ 가 FLM 번들을 요구함.
- 처분: P1-1 · P2-1 용 싱크는 새 시험 파일의 새 타입으로 둠.

### P3-6 회수 뒤 로거 상태의 전제를 적을 것
- 근거:
  - 생산 사슬은 패닉 때 잠금을 풂 — `slog` handler.go:320-321 `h.mu.Lock(); defer h.mu.Unlock()` (Go 1.26.5), `redact.writer` 는 잠금 없음(sinks.go:160-168).
  - 잠금을 쥔 채 패닉하는 싱크라면 회수 뒤 다음 쓰기가 영구히 막힘. 그러면 「프로세스 정지(재시작될 수 있음)」가 「관측 루프 정지(재시작 없음)」로 바뀜. 컨테이너 재시작 정책은 운영 설정이라 안 봤음.
- 처분: 「남는 위험」에 한 줄 적음.

### P3-7 범위·표기
- design 시험 목록에 RED(1~5)와 수리 전에도 PASS 인 시험(6 양성 대조, 7 대조, 8 회귀)을 표시함. tasks 3.1 에만 있음.
- 범위 제안(P3 로만): 범위 밖 무보호 쓰기 중 `noteQuoteCurrency`(exitloop L609, 판정 순회 **안**)는 같은 주기 뒤 포지션의 손절 판정·제출 **앞**에서 패닉함. 주기 끝에 도는 a197 · a218 보다 위험 순위가 높음. issues 에서 우선순위로 적을 것.

## 확인한 사실(맞음)

- 호출 자리 수: `externalBuyLog` 9(L114 · 141 · 151 · 155 · 163 · 168 · 172 · 214 · 430), `givebackFailed` 2(L79 · L121). 비시험 rg 와 AST 가 일치함.
- 운영 `ExitOrderLog` 무보호 쓰기는 a197:446 · 449 뿐임. 나머지 쓰기 자리(exit_order_log:268, a198:92→111, a225:273→277)는 recover 를 거침. 199 · 244 · a198:44 는 nil 검사임.
- AST 줄 일치: `externalBuyLog` B1 L441 · B2 L445 · Warn L446 · Event L449. `givebackFailed` B1 L143 · Warn L145 · B2 L150 · Warn L151. `recordGivebackMarks` B1 L74 → L75 · defer L77 · L79 · L121.
- D2 와 「정상 싱크 바이트 동일」은 모순 아님. B1 은 이미 쓰기 전에 갱신하고, B2 는 쓰기만 감싸면 그 뒤 초기화가 그대로 돎. 단 P2-1 의 조건이 붙음.
- 쓰기 밖 패닉 원천: `externalBuyLog` 에는 없음(문자열 인자 · nil 검사). `givebackFailed` 에는 `o.clk.Now()` 하나가 있음(생산 system clock, map 없음). 처리기 L79 가 같은 함수를 부르므로 시계가 패닉하면 재패닉함 — 범위 밖, 시험 하네스만 해당함.
- 불변식 4: 브로커 호출 · 대기를 더하지 않음. 회수는 패닉 때만 동작함. 막힌 쓰기를 「바뀌지 않음」으로 둔 처분은 맞음(recover 로는 막을 수 없음, a129 줄과 같은 성질).
- 불변식 3: 두 함수 모두 토글이 거짓이면 불리지 않음(a197 L74 원문, a218 AST L74).
- 탐침 (e)(a090)를 스위트에서 빼는 처분에 동의함. 빨간 시험을 커밋하지 않고 issues 와 probe.txt 에 원문을 남김.
- 현실성: 생산 사슬(redact → slog JSON → redact.writer → os.Stderr)에서 패닉 경로를 찾지 못한다는 판단에 동의함(추정). 위험이 낮고 diff 가 작아 가치 대비 위험의 균형은 맞음.
- `openspec validate … --strict` → valid. 탐침 결과도 문서와 일치함.

## 3. 안 본 것

- 운영 로그 · config · 컨테이너 재시작 정책(금지). 실제 싱크 패닉 이력.
- `noteQuoteCurrency` · `logZeroFloor` · `c.Log` 를 넘겨받는 부품의 쓰기 보호 여부(범위 밖).
- a198 · a225 의 spec 문장과 이 ADDED 의 상호 참조 문구. `docs/WORKFLOW.md` 전문은 다시 읽지 않았음.
- M2 를 한 번만 패닉하는 싱크로 잡는 것은 추론임(실측 안 함). M1 · M3 · M6 은 실측 안 함(추론으로 잡힘).
- 무태그 빌드에서 M4 · tm5 를 돌리지 않았음 — tossos_testseams 태그로만 돌림.

### r1 처분 (Manager, design v2)

| 발견 | 처분 | 반영 |
|---|---|---|
| P1-1 M2 가 시험 1 통과 | 수용 — 한 번만 패닉 · 시도 수 세는 싱크, 시도 1 회 · 처리기 줄 없음 단언 | design 시험 1 (나) · 변이 M2 |
| P2-1 M4 · 함수 전체 defer 가 미유출 단언 통과 | 수용 — 시험 5 를 회복 뒤 간격 안 0 줄 · 간격 뒤 회수 시점부터 센 repeats 한 줄로, 함수 전체 defer · 초기화 앞당김 금지, M5′ 추가, spec 「시도된다」→「쓰인다」 | design D2 · 시험 5 · 변이, spec 반복 줄 시나리오 |
| P2-2 「같은 주기 다른 포지션 제출」 공허 | 수용 — a197 뒤 주기 끝 단계가 돎 · 다음 주기 그 포지션 보호 손절 재제출로 교체 | design 시험 1 (다)(라), spec 시나리오 1 |
| P2-3 「다시 쓰지 않는다」 모호 · a198 선례 충돌 | 수용 — 「회수 안에서 재시도 없음, 다음 주기는 정상 쓰기 뒤와 같음」, a198 과 다른 선택 D3 에 명시 | design D3, spec 두 번째 요구 |
| P3-1 a197 토글 OFF 근거 AST 없음 | 수용 — 원문 인용, AST 는 1.3 에서 `noteExternalBuyBlock` 보탬 | design D4 |
| P3-2 시험 8 인용 대상 없음 · M7 | 수용 — 시험 8 새로 씀, M7 추가, spec 시나리오 추가 | design 시험 8 · 변이 M7, spec |
| P3-3 「그 쓰기만 감싼」 구조 SHALL 시험 불가 | 수용 — spec 은 성질(그 줄의 쓰기에서 회수)만, 모양은 design D1 에서 구현 선택 | spec 첫 요구, design D1 |
| P3-4 기존 a218 약속이 깨져 있음 | 수용 — proposal 에 「기존 약속의 수리」 명시. MODIFIED 는 하지 않음(ADDED 시나리오로 충분, 기존 요구 문장 무변) | proposal Why, design D4 |
| P3-5 `a129Sink` 시도 수 못 셈 | 수용 — 새 싱크 타입은 새 시험 파일 | design 시험 머리 |
| P3-6 회수 뒤 로거 잠금 전제 | 수용 — 남는 위험에 기재 | design 남는 위험 |
| P3-7 RED/PASS 표시 · `noteQuoteCurrency` 우선순위 | 수용 — 시험 목록을 RED · 대조로 나눔, D5 · proposal 에 다음 후보 1순위로 | design 시험 · D5, proposal Non-goals |
| (strict) 요구 본문 > 500 자 | 요구를 둘로 나눔(루프 생존 · 회수 성질) | spec |

## proposal-freeze 적대 리뷰 r2 (최종, 2026-12-05, HEAD 1ac0a374c) — 원문

# a226 proposal-freeze 적대 리뷰 r2 (최종)

- 대상: HEAD `1ac0a374c`. 코드는 base 와 같고 탐침 시험 파일만 더해졌음(`git diff c7fec3694 HEAD -- internal/ cmd/` = 탐침 파일 1개).
- 리뷰 뒤 `git status` 깨끗함(worktree 수정 0).
- `openspec validate … --strict` → valid.
- 실측 방법: 수리안을 overlay 로 만들고, 그 위에 변이를 얹어 `go test -tags tossos_testseams -overlay` 로 돌림.
  - 실측 시험(scratch): design 시험 1 (가)(나)(라) + (다) 대안, 시험 5, 시험 8.
  - 판본: 수리 없음(base) · 수리안(fix) · M2 · M4 · M5 · M5′ · M7, 그리고 원장 밖의 M9(처리기 줄만 감싼 수리).
  - 사본: `scratchpad/a226/ov2/`
  - 로그: `scratchpad/a226/r2-ov-{base,fix,m2,m4,m5,m5p,m7,m9}.log`

## 1. 판정

- BLOCKER 0 · P1 0 · P2 1 · P3 3
- **freeze 가능.** P2 는 design 시험 1 · 5 의 문장 보강(문서 몇 줄)이라, freeze 와 함께 반영하거나 RED 작성(3.1)의 조건으로 넘겨도 됨. 그 뒤 리뷰 회차는 필요 없음.

## 실측 결과

| 판본 | 시험 1 (나) 읽기 실패 / 빈 목록 | 시험 5 | 시험 8 | 결론 |
|---|---|---|---|---|
| fix | PASS / PASS(a197 시도 1, 처리기 0) | PASS(간격 안 0, 간격 뒤 `repeats` 120) | PASS(처리기 줄 1) | GREEN 대조군 |
| base(수리 없음) | FAIL / FAIL(시도 2, 처리기 1) | FAIL(간격 안 1) | PASS | RED 확인 |
| M2 | PASS / **FAIL**(시도 2, 처리기 1) | PASS | PASS | 잡힘(시험 1 빈 목록) |
| M4 | PASS / PASS | **FAIL**(패닉 주기에 class panic 줄, 간격 안 1) | PASS | 잡힘(시험 5) |
| M5 | PASS / PASS | **FAIL**(간격 안 1, `repeats` 51) | PASS | 잡힘(시험 5) |
| M5′ | PASS / PASS | **FAIL**(간격 안 1, `repeats` 51) | PASS | 잡힘(시험 5) |
| M7 | PASS / PASS | PASS | **FAIL**(처리기 줄 0) | 잡힘(시험 8) |
| M9(원장 밖) | **FAIL** / **FAIL** | PASS | PASS | 잡힘(시험 1 (나)) |

r1 발견 11건은 모두 닫혔음. 특히 P1-1(M2)·P2-1(M4·M5·M5′)·P3-2(M7·시험 8)를 실측으로 확인함.

## 2. 발견

### P2-1 한 번만 패닉하는 싱크로 바꾸자 시험 1 (가)와 시험 5 의 「미유출」이 공허해짐 — 정작 고치려는 결함(ObserveOnce 밖으로 나감)을 RED 가 더는 재현하지 않음
- 자리: `design.md` 시험 1 (가) · 시험 5 「미유출」.
- 근거(실측, base 에 한 번만 패닉하는 싱크):
  - 시험 1: 두 갈래 모두 `escaped=<nil>`. 첫 쓰기만 패닉하므로 처리기 L114 의 재쓰기는 성공하고, 패닉이 밖으로 안 나감.
  - 시험 5: base 에서도 `escaped` 가 nil.
  - 시험 1 은 base 에서 (나)(시도 2, 처리기 1)로, 시험 5 는 줄 수로 FAIL 함. 즉 RED 는 되지만 「패닉 미유출」 단언은 수리 전후 모두 참임.
  - 결함의 실제 모양 — 계속 패닉하는 싱크에서 L163/L155/L172 → 단계 recover → L114 재패닉 → 유출 — 을 재는 시험은 이제 없음. 탐침 (a)·(b) 가 재던 것이고, 그 탐침은 정식 시험으로 옮기면서 정리됨. 시험 2 는 판독기 패닉 갈래만 봄.
  - a218 쪽은 시험 3·4 가 「싱크 패닉」(한 번만이라고 적지 않음)이라 계속 패닉하는 싱크로 쓰면 유출을 잼. 하지만 시험 5 의 B2 → 처리기 L79 → B1 재패닉 유출 사슬은 어디서도 안 잼.
- 처분: 시험 1 은 두 모드로 나눔.
  - (가)는 계속 패닉하는 싱크로 「미유출」을 잼 — 탐침 (a)·(b) 승계, base 에서 FAIL.
  - (나)는 한 번만 패닉하는 싱크로 「시도 1 회 · 처리기 줄 없음」을 잼.
  - 시험 5 도 「계속 패닉 → 미유출」과 「한 번만 패닉 → 회복 뒤 간격 안 0 줄 · 간격 뒤 `repeats`」 둘로 나눔.
  - 시험 3·4 는 「계속 패닉」을 명시함.

### P3-1 시험 1 (다)의 관측 대상(a225 매도가능 단계 · 해소 알림)은 이 고정물에서 아무 일도 안 해 관측할 수 없음
- 근거:
  - `endExitOrderCycle` L237 `a197Reads := len(o.externalBuyQueue) > 0` 은 시험 1 에서 참임. 그래서 `runSellableStage` 는 L156 `if a197Read || …` 에서 판독 없이 돌아감. 기억 만료 줄도 이전 기억이 없어 0 임.
  - `flushUnblockNotices` 는 해소 알림 목록이 비어 있음.
  - 대신 같은 주기에 a197 뒤에 쓰이는 **a129 거절 줄**(`writeExitOrder` L250)은 관측됨. 실측: fix 와 모든 변이에서 `a129LinesSameCycle=1`.
- 처분: (다)의 관측 대상을 「같은 주기 a129 거절 줄 1 개가 쓰임」으로 바꿈. 이 단언은 「`endExitOrderCycle` 에서 a197 을 감싸고 일찍 돌아가는」 넓은 회수를 잡음.

### P3-2 spec 두 번째 요구의 제목이 범위를 밝히지 않음
- 자리: `specs/exit-policy/spec.md` 「로그 쓰기 회수는 그 줄만 잃고 다른 패닉과 정상 쓰기를 바꾸지 않는다」.
- 근거: 본문 첫머리는 「외부 반대 매수 치우기 단계 · 눌림 기록의 쓰기가」로 범위를 한정함. 그런데 제목만 보면 모든 로그 쓰기 회수의 규칙으로 읽힘. 그렇게 읽으면 a198(`a198_clear_cancel_log.go:88` 「삼켜지면 다음 주기에 다시 씀」)과 충돌함.
- 처분: 제목에 「외부 반대 매수 치우기와 눌림 기록의」를 붙임.

### P3-3 spec 시나리오 「눌림 기록 실패 줄에서 싱크가 패닉한다」의 THEN 「그 주기의 판정 · 발의 결과는 실패가 없을 때와 같다」는 공허함(r1 에서 못 짚은 것)
- 근거: 기록은 `ObserveOnce` 의 맨 마지막 defer(L539, AST)에서 돎. 그 주기의 판정 · 발의는 이미 끝나 있음 — r1 P2-2 와 같은 구조.
- 처분: 「다음 주기의 판정 · 발의가 실패가 없을 때와 같다」로 바꿈.

## D2 · D3 · spec 두 번째 요구의 정합 — 모순 없음

- D2 의 「쓰기 헬퍼가 돌아온 뒤 L153 초기화」를 실측함. fix 에서 회수된 B2 뒤 간격 안 새 줄 0, 간격 뒤 `repeats` 120(회수 시점부터 셈)이 나왔고, 정상 쓰기 뒤와 같음. spec 의 「다음 주기 쓰기 동작은 정상 쓰기 뒤와 같다」를 만족함.
- B1 은 쓰기 앞에서 갱신하므로, 회수 뒤 같은 종류의 실패는 정상과 같이 줄 0 임.
- D3 의 「a197 은 다음 거절 주기에 같은 줄을 다시 씀」은 a197 에 래치가 없으니 정상 쓰기 뒤의 동작 그 자체임. 「회수 안에서 같은 줄을 다시 쓰지 않는다」와도 충돌하지 않음 — 다시 쓰는 것은 다음 주기의 새 시도이기 때문.
- 실측으로 (라) 다음 주기 손절 재제출 = 1 을 fix 와 모든 변이에서 확인함.
- spec 두 요구의 문장은 P3-2 · P3-3 을 빼면 모두 시험 가능함:
  - 시도 수 → 시험 1 (나)
  - 회복 뒤 간격 → 시험 5
  - 처리기 줄 → 시험 8
  - 정상 싱크 문구 → 시험 6

## 3. 안 본 것

- 무태그 빌드로는 돌리지 않음(전부 `-tags tossos_testseams`).
- M1 · M3 · M6 은 다시 실측하지 않음.
- 시험 2 · 3 · 4 · 6 · 7 의 실제 시험 코드(아직 없음).
- `tasks.md` 의 v2 반영 여부.
- 운영 config · 로그(금지).

### r2 처분 (Manager)

| 발견 | 처분 | 반영 |
|---|---|---|
| P2-1 한 번만 패닉 싱크로는 유출 사슬을 RED 가 재지 않음 | 수용 — 시험 1 · 5 를 두 모드로: (가) 계속 패닉 싱크 미유출(수리 전 FAIL) · (나) 한 번만 패닉 싱크 시도 수 · 줄 수. 시험 3 · 4 는 계속 패닉 명시 | design 시험 1 · 3 · 4 · 5 |
| P3-1 시험 1 (다) 관측 대상이 할 일 없음 | 수용 — 같은 주기 a129 거절 줄 1 개가 쓰임으로 교체 | design 시험 1 (다) |
| P3-2 둘째 요구 제목 범위 없음 | 수용 — 제목에 「외부 반대 매수 치우기와 눌림 기록의」 | spec |
| P3-3 눌림 기록 실패 시나리오 THEN 공허 | 수용 — 「다음 관측 주기의 판정 · 발의」 로 | spec |
| (r2 실측) 원장 밖 M9 | 원장에 추가 | design 변이 M9 |

**Manager freeze(2026-12-05)**: r2 가 최종 회차. BLOCKER · P1 0, P2 · P3 는 문구 · 시험 모드로 처분 — 재설계 없음. r2 가 수리안 overlay 에서 M2 · M4 · M5 · M5′ · M7 · M9 를 실측으로 잡음. `openspec validate --strict` valid. 구현은 design v2 + r2 처분 기준.

## 구현 적대 리뷰 r1 (2026-12-05, 원문 `analysis/review/impl-review-r1.md`)

판정 BLOCKER 0 · P1 0 · P2 0 · P3 3. 사본에서 M5′ · M7 · M9 · M2 와 추가 변이 3 을 다시 실측했고 모두 CAUGHT 였다. 엔진 무태그 · 태그 ok, 소스를 읽는 바깥 14 패키지 ok, `-race -count=3` ok, a225 경로 세 상태도 실측했다. 원장의 P2 SURVIVED 처분은 타당하다고 판정했다.

| 발견 | 처분 | 반영 |
|---|---|---|
| P3-1 알림 꺼짐 모드에서 취소 시도 줄이 유실돼도 취소가 나감(design 에 미기술) | 수용 — 문서화. Manager 가 `:177` · `:186-207` · `:430` 을 직접 확인함. 새 가드 없음(손절 막힘 지속은 불변식 4 와 충돌) | design 「남는 위험」 |
| P3-2 생산 주석의 절대 줄 번호(「처리기(L79)」) | 수용 — 함수 이름으로 가리키도록 | 구현자 수리 |
| P3-3 `externalBuyLog` 주석이 「이 줄만 감싼」 이라 실제 defer 범위(nil 판정 뒤 함수 나머지)보다 좁게 말함 | 수용 — 주석을 실제 범위로 정정 | 구현자 수리 |

## gstack 리뷰 (2026-12-05, 원문 `analysis/review/gstack-review.md`)

판정 BLOCKER 0 · P1 0 · P2 0 · P3 3. 운영 배선(redact → slog JSONHandler 의 `defer Unlock`)에서도 같은 효과를 내고, `panic(nil)` · `Goexit` 은 선례와 같은 성질이다. 시험은 무태그 `-race` rc 0, 태그 `-count=5` rc 0 이다.

| 발견 | 처분 | 반영 |
|---|---|---|
| P3-1 시험 하위 이름 · 주석의 절대 줄 번호(L163 · L114 · L79 · L121) | 수용 — 갈래 · 함수 이름으로 | 구현자 수리 |
| P3-2 시험 머리 주석 · design 이 삭제된 탐침 파일을 현재형으로 가리킴 | 수용 | design 「시험」 절(Manager, `62792fd17`), 시험 머리 주석(구현자) |
| P3-3 시험 밖 도구 기본값의 archive 경로 함정(`tools/a140-…/main.go:45`, Manager 가 경로 부재를 직접 확인함) | 수용 — 기록만, 수리는 별도 change | issues 14 |
