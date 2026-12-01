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
