# a211 review

## §1 proposal-freeze 1회차 (2026-12-01)

리뷰어: 적대적(Opus, 별도 에이전트) · gstack(Opus — `plan-eng-review` 는 이 세션에 없고, `review` 는 PR diff 전제 · Fix-First 라
읽기 전용 계획 리뷰에 맞지 않아 CRITICAL 체크리스트만 수동 적용 — **gstack 계약 미충족**으로 기록). 판정: 둘 다 freeze-ready no.

| 출처 | 지적 | 처분 |
|---|---|---|
| 적대적 P2-1 · gstack P2-2 | 「지금 attempt 가 다 해소」 · 「attempt 0」은 앞으로의 연결을 증명하지 못함(전칭 판정이 빈 표본에서 통과). exit intent id 는 결정적이고 `Prepare` 는 같은 intent 에 새 attempt 를 붙임 | 수용 — **전제 P 로 수용, (나)는 방어 조건**(2회차 정정). 「닫힌 · 완료 포지션의 proposed_intent_id 에 새 intent · attempt 없음」을 **미검증 전제 P** 로 명시, design D2 에 (나) 「intent 행 있고 attempt 0 → 제외」(선례 `risk_bucket_owner.go:1050`, 실측 0 행) 추가, tasks 2.1 이 RED 전에 AST 로 증명 · 실패 시 정지. Manager 실측: intent id 있고 attempt 0 인 닫힌 포지션 행 26,022, 그 중 intents 행 있는 것 0(FK on — `schema.go:226`, `journal.go:214-223`) |
| 적대적 P2-2 · gstack P2-3 | 끝 줄을 백업 있을 때만 쓰면 짝 없는 시작 줄이 두 뜻(백업 전 깨끗한 실패 / VACUUM 중 크래시), spec SHALL 과 D3 불일치, chmod 실패 누수 | 수용. D3: 시작 줄 뒤 모든 반환 경로에서 끝 줄. spec 요구 본문 · 시나리오 「백업 전에 실패한다」 추가, T8 · M7b |
| 적대적 P2-3 · gstack P2-4 | T7 이 M6(시작 줄을 Open 뒤로)을 못 잡음 — 최신 스키마 저널은 Open 이 바이트를 안 바꿈 | 수용. `open` seam(호출 0 단언), audit 경로 = 디렉터리로 쓰기 불가 재현, 디렉터리 상태 비교에서 그 경로 제외 |
| gstack P2-1 · 적대적 P3-3 | 기존 픽스처 U 가 RECORDED 를 대상으로 박아 둠 | 수용. D4 — U 를 NOT_DISPATCHED 로(회귀 T4), RECORDED 는 T1, 공유 `insertAttempt` 불변, 번들 대상 명시 |
| gstack P2-5 | T5 가 유도 함수와 같은 계산 = 순환 | 수용. 리터럴 목록(저장소 관례) + T5 「리터럴 == nil 간선 집합」. 유도 함수 없앰 |
| gstack P2-6 · 적대적 P3-6 | runbook 창 숫자가 정본(05:00~09:00)과 다르고 EST 기간에 틀림, SchemaVersion 대조 필요 | 수용. D6 — 숫자 대신 정본 절 인용 + 실행 직전 두 시장 닫힘 확인, SchemaVersion 대조 단계, `vcs.revision` 확인 |
| 적대적 P3-1 · gstack P3-7 | proposal 「`broker_order_id` 는 확정 때 채워진다(lineage.go:158)」 부정확(ACK · 해소 경로도) | 수용. 문장 정정, 열거는 리뷰 인용(결론 불변) |
| 적대적 P3-2 | CodeGraph 생략 사유는 고칠 수 있음, CodeGraphContext 무사유 | 수용. primary `codegraph sync` 뒤 재실행 기록, CodeGraphContext not-applicable 사유 기록 |
| 적대적 P3-4 | 도움말 `Long` · SQL 주석이 새 술어와 어긋남 | 수용. 고친다 + `newEngineExitEvidenceCompactCmdWithDeps` 번들 |
| 적대적 P3-5 | 같은 분류가 `exitIntentAttemptsQ` 에 손 목록으로 있음 | 수용. D1 에 기록, T5 가 가능하면 일치 단언 |
| 적대적 P3-7 | 이미 비운 7 행은 해소 뒤 증거 없는 행에 연결됨 | 수용. runbook 8 |
| 적대적 P3-8 | spec 「미발송 기록」이 NOT_DISPATCHED 와 혼동 | 수용. 「기록됨(미전송)」 |
| gstack P3-8 | M8(`OR`→`AND`) · T3 빈 문자열 | 수용. D4 · D5 |
| gstack P3-9 | 유도 함수 새 파일 필수 | 해당 없음(유도 함수 없앰) |
| gstack P3-10 | 종단 시험(정비 → CONFIRMED → linkage) | 미채택(선택 — T1 바이트 불변으로 충분, 리뷰도 선택이라 함) |
| gstack P3-11 | `vcs.revision` 확인법 | 수용. D6-1 |
| gstack 범위 | dry-run 「제외된 미해소 행 수」 카운터 | 미채택(YAGNI, 리뷰 권고와 같음) |

미확인(리뷰어 보고): a207 압축(`a207_compact_evidence.go`)에 같은 「지금 기준」 술어가 있는지 · 미국 장외시간 거래 여부 · T8 busy 재현성.

## §2 proposal-freeze 2회차 (2026-12-01)

판정: 적대적 **yes**(P1 0 · P2 0 · P3 5), gstack **yes 조건부**(새 P2 1 — spec 한 줄, 재리뷰 불요 · P3 3 · INFO 2).

| 출처 | 지적 | 처분 |
|---|---|---|
| gstack P2 · 적대적 P3-3 | 「백업 전에 실패한다」의 「저널 데이터는 바뀌지 않는다」가 비목표(마이그레이션 선행)와 충돌 | 수용. 「exit_events 의 행과 증거 열은 바뀌지 않는다(마이그레이션은 범위 밖)」 |
| 적대적 P3-1 · gstack INFO | (나)의 표본은 생산 코드로 못 만듦(`Prepare` 한 트랜잭션), 실제 노출의 안전은 P | 수용. design D2 (나) = 방어 조건, §1 표 문구 정정, T10 원시 INSERT, M9 비고 |
| gstack INFO | P 증명 범위는 「쓰는 곳 전수」부터, 대상은 proposed_intent_id 가 가리키는 id | 수용. design 전제 P 제목 · 증명 범위 |
| 적대적 P3-2 | 끝 줄 쓰기 실패 · 시작 줄 fsync 실패 때 「짝 없는 시작 줄 = 중단」이 거짓 | 수용. spec 시나리오 문구, runbook 5 「또는 audit 쓰기 실패 — 명령 출력 확인」 |
| gstack P3 · 적대적 P3-4 | 배선 검사에 `deps.open == nil` | 수용. D3-5 |
| gstack P3 | `exitIntentAttemptsQ` 는 Go switch 라 「해소 집합」 없음 | 수용. T5 비교 대상에서 뺌, D1 에 기록만 |
| gstack P3 | runbook SchemaVersion 대조의 구체 명령 | 수용. D6-2 — 구현자가 명령을 적음(새 출력 기능은 안 만듦) |
| 적대적 P3-5 | gstack 「계약 미충족」의 수용 여부를 Manager 가 명시 | 아래 판정 |

a207 압축의 같은 결함 여부(1회차 미확인): 적대적 2회차가 확인 — **없음**. `repeatsARefusedArmTx`(`a207_compact_evidence.go:25-47`)는 append-only
행의 존재만 보아 판정이 뒤집히지 않고, 압축 행의 나중 연결은 a207 의 의도된 설계(시험 `a207_compact_evidence_test.go:262-272`).

### Manager 판정 — proposal-freeze

- **freeze.** 두 리뷰 yes, 지적 전부 반영(`openspec validate --strict` valid).
- gstack 「계약 미충족」 수용: `plan-eng-review` 가 이 세션에 없고 `review` 는 코드 diff · Fix-First 전제라, 계획 문서에는 그 CRITICAL
  체크리스트의 수동 적용이 할 수 있는 최선이었음. 구현 뒤 2.8 의 gstack review 는 코드 diff 가 있으므로 `review` 스킬로 정상 수행한다.
- 남은 위험: 전제 P 는 미증명 — tasks 2.1 이 RED 전에 증명하고, 못 하면 구현을 멈춘다.

## §3 구현 기록 (Opus 구현자, 2026-12-01)

### Pre-Edit Gate

```text
- change id / task id: a211-compaction-spares-unsettled-attempts / 2.3
- 대상 심볼: journal.a206TargetSQL(변수 · 주석), main.runEngineExitEvidenceCompact, main.productionExitEvidenceCompactDeps,
  main.newEngineExitEvidenceCompactCmdWithDeps(Long), main.exitEvidenceCompactDeps(open 필드); 시험 journal.newA206Fixture,
  main.TestA206CompactApplyBacksUpEmptiesAndAudits
- CodeGraph: analysis/code-context/evidence-reconciliation.md(1.2) — 생산 호출 경로는 명령 하나, 자동 경로 0. 전제 P 는
  analysis/ast-evidence/premise-p.md(2.1, CodeGraph 1.6.0 primary 색인 + AST 10 개)
- CodeGraphContext: not-applicable(evidence-reconciliation.md 사유 그대로)
- 기존 동작 근거: analysis/ast-evidence/claims.md C1~C7(base AST), 기존 시험 a206 두 파일
- Function Logic Map / Branch Test Map: tasks 2.4(analysis/function-logic/)
- upstream 상속 시험 영향: no — tossctl engine 하위 명령과 journal 정비 질의뿐
- 실패 시험 선행: yes — analysis/red.out.txt
- 설정 · DB · journal 변경: 스키마 변경 없음. 정비 대상 술어만 좁힘(대상이 줄기만 함), rollback = 커밋 revert
- §0 안전 불변식: 통과 — 엔진 · 콘솔 · 주문 · 손절 경로 무변경, 사람이 실행하는 mutating 명령의 대상 축소와 audit 선기록뿐
```

### RED 기록의 한계

- journal T1 · T2 · T3 · T9 · T10 과 cmd T6 은 base 에서 **단언으로** 실패(red.out.txt).
- cmd T7 · T8(백업 전)은 base 에서 **컴파일 실패**(`d.open undefined`)로만 RED 다 — 두 시험은 새 계약인 `open` seam 을 통해서만
  「시작 줄 전 열기 0 회」 · 「열기 실패 경로」를 잴 수 있어, base 동작을 단언 수준으로 보이는 판은 만들지 않았다. 대신 변이 M5 · M6 ·
  M7b(analysis/mutation-ledger.md)가 GREEN 코드에서 이 두 시험이 그 결함을 잡는지 잰다.

### T8 busy 갈래

재현됨(unsupported 아님): `open` seam 안에서 생산 `journal.Open` 직후 같은 파일에 읽기 트랜잭션을 연 연결을 쥐면 VACUUM 뒤
`PRAGMA wal_checkpoint(TRUNCATE)` 가 busy=1 을 돌려줌(`BusyTimeout` 50 ms 로 대기만 줄임). 시험
`TestA211ABusyCheckpointAfterTheBackupStillWritesTheEndLine`, `-count=3` 안정.

### 남은 위험 (구현자 기록 — 새 가드 · 정책은 만들지 않았음)

1. **전제 P 는 오늘의 코드에 대한 증명이다.** 쓰는 곳 전수(`Prepare` 하나)와 `Prepare` 호출자(`Gateway.submit` 하나)를 고정하는 기계
   검사는 없다. 새 `INSERT INTO intents|mutation_attempts` 나 새 `Prepare` 호출자가 생기면 premise-p.md 를 다시 해야 하고, 그때 (나)는
   「intent 행 있고 attempt 0」만 막는다 — intent 행이 **없는** 행(2026-12-01 실측 26,022)의 안전은 P 에만 달려 있다. 고정 시험(census)이
   필요한지는 Manager 결정 사항으로 남김.
2. premise-p.md §5(해소 상태 attempt 의 `state` · `broker_order_id` 불변)는 rg + 소스 인용이고 UPDATE 함수들의 AST 번들은 없다(P 본문 근거 아님).
3. `exitIntentAttemptsQ` 의 Go `switch` 분류와 이 술어의 리터럴 목록은 따로 산다(design D1 기록 그대로). T5 는 리터럴과 전이 표만 묶는다.
4. cmd T7 · T8(백업 전)의 RED 는 컴파일 실패뿐이다(§3 「RED 기록의 한계」). 변이 M5 · M6 · M7b 가 GREEN 에서 대신 잰다.
5. `runEngineExitEvidenceCompact` 의 시험 없는 갈래: B5(ctx nil) · B6 · B9~B11(a206 이래, a211 무변경) · B17(정비 성공 뒤 Close 오류 — 주입 seam 없음).
6. 비목표 그대로: `journal.Open` 의 마이그레이션이 백업보다 먼저 돎(runbook 2 의 SchemaVersion 대조가 완화), 실패 경로 summary 의 미측정 0 값.
7. 정본 창 09:00 과 NXT 08:00 불일치 — 사람 결정. `docs/operations.md` 정본 문단(「KR/US 4-가족 활성화」 절, 「두 시장이 모두 닫힌 창(KST 05:00~09:00)」)은
   KR NXT 프리마켓(08:00 KST)보다 늦게 끝남. runbook 3 에 「08:00 전에 끝낼 것」을 적었고 정본 숫자는 고치지 않음.
8. gstack 1회차 3 · 4 · 6(signal 중단 · 실행 id 없음 · Stat~Open 틈)은 Manager 결정으로 가드 없이 남김 — 아래 「gstack review 1회차」 표.

### 2.6 검증 결과 (2026-12-01, HEAD b25a86efd 의 워킹트리)

| 명령 | 결과 |
|---|---|
| `go test ./internal/journal/ ./cmd/tossctl/ -run 'A206\|A211' -count=1 -v` | rc 0 — `--- PASS` 22 · `--- FAIL` 0 |
| `go test ./internal/journal/ ./cmd/tossctl/ -count=1`(기본 10 분 시한) | cmd/tossctl ok 77.5s · internal/journal **FAIL — 시한 초과**(`panic: test timed out after 10m0s`, 실행 중 `TestDispatchStrategyVerifiedRequiresOfficialVerifierBeforeMutationPairedKRUS/KR`, 단언 실패 0 — 부하 평균 ~9) |
| `go test -timeout 30m ./internal/journal/ -count=1`(`make test` 와 같은 시한) | ok 688.5s, rc 0 |
| `make lint`(gofmt -l · `go vet ./...` · `go vet -tags tossos_testseams ./...`) | rc 0 |
| `go test -timeout 45m -tags tossos_testseams ./internal/journal/ ./cmd/tossctl/ -count=1`(`make test-seams` 의 두 패키지) | journal ok 709.5s · cmd/tossctl ok 77.1s, rc 0 |
| `python3 tools/logic-map/check_analysis.py --change a211-…` | rc 0(「evidence complete」) |

실행 안 함: `make test`(전체) · `make test-seams`(전체) · `make test-race` · `make gate` · `make sdd-sync` · `make sdd-check` — 지시 범위 밖.

### 구현 적대적 리뷰 1회차: P3 3 반영 (2026-12-01)

판정은 merge-ready yes(P1 · P2 0)이고, 문서 P3 셋을 반영함. (1) runbook 3 이 가리키는 정본 창을 「절 끝 문단」에서 재발급 4단계 목록 바로 뒤
문단(「2와 3 사이에는…」, 현재 `docs/operations.md:344-345`)으로 바로잡음. (2) 같은 단계에 「KR 은 NXT 프리마켓이 08:00 KST 에 열림 — 엔진
정지 작업은 08:00 전에 끝냄」 한 줄을 넣고, 정본 숫자는 고치지 않은 채 남은 위험 7 에 기록함. (3) 「짝 없는 시작 줄」의 뜻에 「시작 줄 write
는 됐지만 fsync 실패로 거절됨(아무것도 안 바뀜, `internal/audit/audit.go:209-220`)」을 더함 — proposal.md · runbook 5 · 코드 주석
(`cmd/tossctl/a206_exit_evidence_compact.go:169`, 줄 수 불변). 주석 편집으로 파일 sha 가 바뀌어 같은 파일의 번들 셋
(`runEngineExitEvidenceCompact` · `productionExitEvidenceCompactDeps` · `newEngineExitEvidenceCompactCmdWithDeps`)의 `ast.json` 을 다시
만들었고, 분기 · 반환 · 호출은 그대로이며 `source_sha256` 만 바뀜(e73ba74e… → 87b1d7aa…, 지도 문서의 sha 표기도 갱신).

### gstack review 1회차 (2026-12-01) — merge-ready no → 처분

gstack 은 INCOMPLETE 로 끝남: QA probe · Codex 를 돌리지 않았고 specialist 3 을 생략함. 지적 8 건의 처분:

| # | 지적 | 처분 |
|---|---|---|
| 1 | 브로커 절을 지키는 시험이 없음 — 절을 지워도 전부 통과(L 픽스처의 RECORDED `l1b` 가 상태 절에 먼저 걸림) | **수리.** `TestA211ASettledAttemptWithABrokerOrderKeepsItsEvidence`(해소 상태 셋 + 주문 번호, 증거 바이트 그대로 · dry-run 미집계). a206 시험 · `newA206Fixture` · 공유 헬퍼 무변경. 변이 M11 추가 → CAUGHT(그 시험 하나만) |
| 2 | T7 이 거절 사유를 특정하지 않음 | **수리.** `"recording the start audit line"` 단언 추가(a211 새 파일 — base 에 같은 함수 없어 번들 불요, check_analysis rc 0 확인) |
| 3 | Ctrl-C · signal 로 끝 줄 없이 끝남 | **Manager 결정: 새 가드 없이 남은 위험.** 사유: 엔진 잠금 중 운영자가 혼자 돌리는 명령이고, runbook 5 가 짝 없는 시작 줄을 명령 출력과 함께 보게 함 |
| 4 | 시작 줄 · 끝 줄을 묶는 실행 id 가 없음 — 짝 없는 시작 줄 뒤 **순차 재실행**이면 audit 가 「시작, 시작, 끝」이 됨 | **Manager 결정: 남은 위험.** 사유: 운영자가 엔진 잠금 중 혼자 돌리는 명령이고, runbook 4 · 5 가 적용 직전 audit 줄 수를 적어 그 뒤의 action 줄 **전부**를 보게 함(`tail -2` 아님) — 고아 시작 줄은 이전 실행의 것으로 구분됨. (2회차에서 사유 정정 — 처음엔 동시 실행으로 잘못 적음) |
| 5 | 실패 경로 summary 의 미측정 0 값 | **비목표**(proposal 「비목표」 — 끝 줄 `outcome=failed: …` 가 실패를 말함) |
| 6 | `os.Stat` ~ `deps.open` 사이 틈(파일이 그 사이 사라지면 `journal.Open` 이 빈 원장을 만듦) — a206 부터 있던 문제 | **Manager 결정: 남은 위험.** 사유: 엔진 잠금 중 운영자 단독 명령이라 그 틈에 저널을 지울 주체가 없음. 그래도 생기면 끝 줄은 `rows=0 … outcome=ok` 라 **스스로 드러나지 않고**, dry-run 의 `rows=` 와 끝 줄 `rows=` 를 대조해야 보임 — runbook 5 에 그 대조를 넣음. (2회차에서 사유 정정 — 처음엔 「끝 줄 · 명령 출력에 드러남」으로 잘못 적음) |
| 7 · 8 | 문서 — runbook 정본 창 인용의 절대 줄 번호, ROADMAP 「a206 이월」 의 옛 줄 인용(`:53-54`) | **수리.** runbook 은 문구 앵커만(「2와 3 사이에는…」으로 시작하는 문단), ROADMAP 은 `a206TargetSQL` 심볼 + base `26c0603c7` 줄 + a211 수리 사실 |

검증(이 처분 뒤): `go test ./internal/journal/ ./cmd/tossctl/ -run 'A206|A211' -count=1` ok · `go vet ./internal/journal/ ./cmd/tossctl/` rc 0 ·
`check_analysis.py --change a211-…` rc 0 · `openspec validate --strict` valid · PM `--check` current. journal 패키지 전체는 다시 돌리지 않음(시험 파일만 추가).

### gstack review 2회차 (2026-12-01) — merge-ready yes, 지적 3 처분

| # | 지적 | 처분 |
|---|---|---|
| 1 | 살아남은 변이 — 브로커 절을 집계형(모든 attempt 가 번호를 가질 때만)으로 바꿔도 통과. `a211Case.order` 가 모든 attempt 에 번호를 붙여 섞인 intent 를 못 만듦 | **수리.** 번호를 attempt 별(`orders []string`)로 주게 a211 시험 파일만 고치고 섞인 case(`mixed-order`: 번호 있는 CONFIRMED + 번호 없는 NOT_DISPATCHED — 증거 바이트 그대로 · dry-run 미집계)를 `TestA211ASettledAttemptWithABrokerOrderKeepsItsEvidence` 에 넣음. 변이 M12 추가 → CAUGHT, M11 재확인 CAUGHT(대조군 GREEN 먼저, HEAD `0fa078e94`) |
| 2 | 1회차 4번 사유가 틀림 — 지적은 동시 실행이 아니라 **순차 재실행**(고아 시작 줄 뒤 재실행이면 「시작, 시작, 끝」) | **수리.** 1회차 표 4번 사유 정정. runbook 4 · 5: 적용 직전 audit 줄 수(`wc -l`)를 적고 그 뒤의 이 action 줄 **전부**를 봄(`tail -2` 폐기, 명령은 임시 파일로 동작 확인) |
| 3 | 1회차 6번 사유가 틀림 — 빈 원장이면 끝 줄이 `rows=0 … outcome=ok` 라 스스로 드러나지 않음 | **수리.** 1회차 표 6번 사유를 「dry-run rows 와 끝 줄 rows 를 대조해야 보임」으로 정정, runbook 5 에 「끝 줄 `rows=` 가 dry-run `rows=` 와 같은지 확인」 추가 |

기록: 2회차 review-log 기록은 실패함(`--fix-range` 토큰, rc 1) — 판정과 지적은 Manager 전달 내용으로 이 표에 적음.

검증(이 처분 뒤): `go test ./internal/journal/ ./cmd/tossctl/ -run 'A206|A211' -count=1` ok · `go vet ./internal/journal/ ./cmd/tossctl/` rc 0 ·
`check_analysis.py --change a211-…` rc 0 · `openspec validate --strict` valid · PM `--check` current.

## 완료 게이트 (2026-12-01, 사용자 「게이트 승인」 — a211)

- 선행: 2.8 · 2.9 체크(`956279aa5`) → `--record-landing` = `62a76889f`(커밋 `de8d41a31`, `check_analysis` required 5 evidence complete) →
  `git fetch origin && git merge origin/main` = Already up to date(origin/main = base `26c0603c7`, rebase 아님) →
  3.1 · 3.2 체크 · tracker 재생성(`b288e0860`, Story 파생 상태 in_progress → implemented; 게이트 2단계가 자기 change 의 미완료 줄도 세므로 gate 전 체크 — a206 3.3 선례)
  → `UV_OFFLINE=1 make sdd-infra` rc 0(워크트리 venv 없음).
- 로그는 워크트리 밖(`/home/daniel/tossos-work/close-a211-gatelogs/`)에 쓰고 gate 뒤 이 change 의 `analysis/gate/` 로 옮김(a206 선례).
- `make sdd-sync` rc 2(advisory 둘 시한 초과: codegraphcontext update 300s · GBrain sync 1800s — a206 · a208 · a210 선례와 같음, CodeGraph 단계는 실패 목록에 없음),
  HEAD `b288e0860` 무변(전진 없음, `head-before-sync.txt` · `head-after-sync.txt`), `make sdd-check` rc 0(`CodeGraph hard-evidence index matches the worktree`,
  advisory 둘 stale WARN). codegraph status 워밍업 1.39s · 1.39s.
- **1 회차 — HEAD `b288e0860`, rc 0, `GATE PASS`(11/11)** — 원문 `analysis/gate/gate-1.log` · `gate-1.rc`(11:00:33Z → 11:44:55Z, 끝난 뒤 HEAD 무변 · 미커밋 0):

| 단계 | 결과 |
|---|---|
| ① tasks.md | OK |
| ② 미완료 태스크 | OK(0건) |
| ③ 짝 change | OK(선언 없음) |
| ④ review.md | OK |
| ⑤ Function Logic Map | OK — base `26c0603c742e` → landed `62a76889f` required 5, evidence complete or diff-proven exempt |
| ⑥ make sdd-check | OK(codegraphcontext · gbrain advisory stale WARN — 판정 아님) |
| ⑦ make test | OK(internal/app/engine 886.0s) |
| ⑧ make test-seams | OK(internal/app/engine 1084.4s) |
| ⑨ make test-race | OK(engine 이름 목록 231.2s) |
| ⑩ make vet | OK |
| ⑪ openspec validate | OK — (가) a211 strict valid · (나) 저장소 전체 오류 0; advisory 저장소 strict 5 passed / 49 failed(54) |

- 게이트 로그의 `ok` 패키지 줄 254, `FAIL` 줄 0. 운영 저널 · audit · 컨테이너는 이 종결에서 열거나 만지지 않음.

## 종결 리뷰 (2026-12-01)

### 적대적 리뷰(종결 구간 `1ddaa1c6f..2d1b20833`) — P1 0 · P2 0 · P3 3, 병합 가능

- 확인한 것: 게이트 로그 · rc · HEAD `b288e0860` 일치, 게이트 뒤 Go · tools 변경 없음, MODIFIED 요구 2 가 main spec 에 EXACT 로 반영됨,
  로그에 시크릿 · 계좌 · 종목 · 주문 번호 없음(홈 경로 개수는 a206 선례와 같음), 착지 `62a76889f` 정당(그 뒤 Go 커밋은 이 change 에서 새로 만든 시험 파일 둘만 만짐).

### gstack review — CRITICAL · HIGH · MEDIUM 0, 새 P3 2, 병합 가능, INCOMPLETE

- INCOMPLETE 사유: Review Army specialist 0, QA · Codex 없음 — 독립 적대적 리뷰(위)로 대신함.

### 처분

| 항목 | 내용 | 처분 |
|---|---|---|
| P3-1 | main spec 요구 「정비는 닫힌 포지션의 미연결 행…」 583자 → strict 의 >500자 WARNING +1(base 가 이미 [0] · [10] 으로 strict 실패, gate ⑪ 영향 없음) | 기록만, 이월 — 요구 분할은 다음에 이 요구를 고칠 때. `docs/ROADMAP.md` 「a211 이월」 |
| P3-2 | a206 시나리오 THEN 「나머지 미연결 행만 … NULL」 오독 위험. a211 시나리오와 SHALL 본문이 대상을 정의하므로 규범 충돌 없음 | 이월 — 다음 수정 때 「해소된 미연결 행」으로 다듬기. `docs/ROADMAP.md` 「a211 이월」 |
| P3-3 | tasks 3.2 가 main 병합 전인데 체크됨(본문이 그렇다고 밝힘, a206 선례) | 수용(현행 유지) — main 병합은 이 기록 커밋 뒤 Manager |
| P3-A | archive 된 `analysis/mutation_harness.py:25` 의 `ROOT = Path(__file__).resolve().parents[4]` 가 archive 뒤 `<repo>/openspec` 로 풀림 → 재실행이 `git archive … go.mod` 에서 죽음(rc 128, fail-closed, 거짓 CAUGHT 없음). `analysis/mutation-ledger.md:5` 명령도 archive 전 경로를 인용함. 기록된 M1–M12 결과는 archive 전에 잰 것이라 유효함. 같은 `parents[4]` 패턴이 archive 된 a203 스크립트 `a140-ledger-quote-stats.py` 에도 있음(미검증) | 이월 — `docs/ROADMAP.md` 「a211 이월」: 두 스크립트를 함께 `git rev-parse --show-toplevel` 유도로 고치고, 고친 뒤 실제로 돌려 볼 것 |
| P3-B | `docs/operations.md` runbook 1단계의 자리표시자 `<a211 착지 커밋>` 에 구체 sha 없음 | 지금 수정 — `landed-commit.txt` 의 `62a76889fe5473650a105f413a63897f52110397`(`62a76889f`) 기입 |
