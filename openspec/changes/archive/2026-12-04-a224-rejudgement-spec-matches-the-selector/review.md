# a224 review

## 비례 원칙 처분

생산 코드 · 시험 diff 0(spec 문장만) → 변이 원장 · 다중 적대 리뷰는 not-applicable(docs/WORKFLOW.md 「비례 원칙」, High-risk 경로 · 게이트 판정을 바꾸지 않음).
적대 리뷰 1회(spec ↔ 코드 대조) + gstack review 를 한다.

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(생산 · 시험 모두, base 412636f8d..HEAD 의 diff 는 `openspec/` · `docs/pm/` 뿐). gate ⑤ `check_analysis.py` 실측 「required 0 function(s)」(HEAD a70f365ce). `revision: current` 번들 0 이라 `--record-landing` 은 도구가 거절(「no `revision: current` evidence pins a landing」, rc 1) — WORKFLOW 「착지 지점」 의 받을 수 없는 경우(번들 0), 창은 워킹트리. `analysis/ast-evidence/` 는 spec 문장 근거용 AST 이고 FLM 번들이 아님.

## a220 I2 처분

아카이브된 a218 design D3 (b) 문장은 편집하지 않는다 — 아카이브는 당시 결정의 기록. 현재 동작의 정본은 main spec(a220 이 더한 요구사항 ·
시나리오 「1.0R 을 넘는 BREAKEVEN 포지션」)과 `trailingFloorMustYield` doc(a220 4.3 에서 고침).

## 적대 리뷰 1회차 (spec ↔ 코드, 2026-12-04) — BLOCKER 0 · P1 1 · P2 3 · P3 4

| # | 발견 | Manager 확인 | 처분 |
|---|---|---|---|
| P1 | 「재판정 거부 시 기존 격리를 닫고 현재 개정으로 새 격리를 연다」는 코드에 없음 — `quarantineExitSnapshotTx`(exit_snapshot.go 552-565)는 활성 행이 있으면 그대로 반환(주석: 개정 1 의 닫고-새로-열기는 각인(D8)으로 대체되어 도달 불가) | 코드 읽어 확인 | **수용** — 문장 · 시나리오 「원인이 아직 남아 있다」를 「기존 행은 현재 개정으로 각인된 채 활성, 새 행 없음」으로 |
| P2-1 | 「복구 선택을 한 번 다시 수행해야 한다」는 코드보다 강함 — 재시도는 가격을 얻은 주기에 `StampExitSnapshotQuarantineSelector`(exitloop.go judge, 각인)로 소진, 선택 전 조기 반환에도 소진(`TestTheReJudgementRetryIsSpentByTheAttempt`, internal/app/engine/a084b_rejudge_bound_test.go:47) | 코드 읽어 확인 | **수용** — 「재판정을 한 번 시도」+ 소진 시점 문장 + 시나리오 「재판정 시도가 복구 선택 전에 끝난다」 추가 |
| P2-2 | 선택기 밖 사유의 SHALL NOT 이 예시 목록(「등」)에 기댐 — 코드는 허용 목록(`ambiguous_recovery` 만) | `NeedsReJudgement` 첫 항 | **수용** — 「사유가 `ambiguous_recovery` 가 아닌 격리」로, 운영자 해제에 SHALL |
| P2-3 | (f) 같은 개정 두 번 재판정 금지를 DB 가 원자적으로 강제하지 않음 — 각인 UPDATE 에 `selector_revision < ?` 조건 없음, 병행 관측자 둘이 같은 주기에 둘 다 각인 가능(대체로 무해, 미실측) | 각인 UPDATE(exit_snapshot.go 956-959) 확인 | 기존 결함 · 문서 change 범위 밖 → `issues.md` |
| P3-1 | archive 병합에서 요구사항 뒤 `---` 구분선 1개가 사라짐(사본 실측, strict 이슈 목록 불변) | — | 수용(외형) — archive 뒤 main spec diff 에서 확인만 |
| P3-2 | 거부로 끝나는 재판정 주기에도 보호 발의의 broker 취소가 선택보다 먼저 나갈 수 있음(D9 의도된 비대칭) — 기존 문장 「주문도 준비해서는 안 된다」는 거짓 아님 | — | `issues.md` |
| P3-3 | 롤백(높은 개정) · 비선택기 사유 시나리오는 술어 단위 시험만, 엔진 수준 시험 없음 | — | `issues.md` |
| P3-4 | 「해제만 되고 판정이 실패한다」 시험 없음 — 같은 tx 구조로만 보장 | — | `issues.md` |

확인됨(문제없음): (a) `<` · NULL→0 · 개정 3, (b) 사유 첫 항, (c) 롤백 대상 a218 · a219 의 같은 `<` 가드, (d) 해제 · 판정 같은 tx + 버전 가드, (g) 생산 해제 호출자는 HUMAN_REPAIR 하나.

## gstack review (2026-12-04, HEAD `47cf32fa9`, base `412636f8d`) — CRITICAL 0 · INFORMATIONAL 8

실행: gstack `review` 스킬(core pass + Testing · Maintainability · Simplification 전문가 + Claude 적대 패스, Codex 미사용 — `codex_reviews` unset).
Simplification: NO FINDINGS. Gate edits: none detected (0 listed, 0 read; patterns RH-1,3,4,12,13,14,15,16 — 시험 · CI hunk 없음, 26 파일 전부 문서 · 증거).
코드는 직접 읽어 대조했다(`exit_snapshot.go` 552-566 · 783-786 · 876-903 · 949-976, `exit_state.go` 545-570, `exitloop.go` 711-743 · 1034-1063 · 1425-1458).
검증 갱신: `analysis/verify/review-tests.txt` — engine 1 · journal 4(+ 하위 2) PASS, `openspec validate --strict` 재측정 valid, 커버리지 블록.

확인됨(spec ↔ 코드 일치): 「한 번 시도」의 방향 `<` · NULL→0 · 사유 허용 목록(`NeedsReJudgement` L784-785, 해제 쪽 재확인 L890),
각인이 복구 선택보다 앞(`judge` L1050-1063 각인 → `record` → `recordExitJudgementTx` L548 선택), 거부 시 활성 행 반환(L554-566)으로 새 행 없음,
선택 거부 전에는 저널 쓰기 없음(L≤548), 해제 · 판정 같은 tx(L566-569), admitted floor 거부는 새 행 없이 `ErrExitObservationConflict`(L550-552).

| # | 등급(확신) | 발견 | 근거 | 처분 제안 |
|---|---|---|---|---|
| G1 | INFORMATIONAL(9) | 새 시나리오 「재판정 시도가 복구 선택 전에 끝난다」와 고친 「원인이 아직 남아 있다」를 **고정하는 시험이 없다**. 인용 시험 `TestTheReJudgementRetryIsSpentByTheAttempt` 는 단언 없이 통과한다 | 커버리지 실측(`review-tests.txt`): 각인 `exitloop.go:1050-1061` 1회 → 선택 성공 → `SELECTOR_REVISED` 해제 `exit_snapshot.go:901-903` 1회, 거부 `exit_state.go:549` 0회 → 시험은 `a084b_rejudge_bound_test.go:71-73` `if !active { return }` 로 빠진다. 시험 주석의 「같은 시세라 기록 전에 반환」은 현재 HEAD 에서 일어나지 않는다. 다음 주기 미재판정도 재지 않는다 | **Manager 결정 필요** — (a) 시험 보강(각인 뒤 · 선택 전 끝남, 예: `breakEven` 실패 L1068-1071 로 강제 → 행 활성 · 각인 = 현재 · 다음 주기 미재판정 단언, `!active` 탈출 제거; 거부 경로 행 1개 · 새 행 없음 단언) — 이 change 의 「시험 diff 0」 범위를 넓히거나 후속 change, 또는 (b) issues.md J3 에 더하고 README 한계로 둠. README 대조표는 「고정 못 함」으로 고쳐 적었다 |
| G2 | INFORMATIONAL(8) | 새 시나리오 WHEN 의 「오류로」 끝난다가 코드보다 좁다 — 각인 뒤 · 선택 전에 `nil` 로 끝나는 경로도 재시도를 소진한다 | 각인(L1060) 뒤 `alertRefused` + `return nil`(breakEven L1069, ratchet/ladder 정체성 · 평가 거부), 시세 lease 만료 무음 반환(L1149 · L1224 · L1247 · L1378), `ErrProposalPending` → nil(L1492, 저널 중복 결정 L513 은 선택 L548 앞). 요구사항 본문 「…끝나도」는 이것을 포괄하므로 SHALL 문장은 맞고 시나리오만 좁다 | **Manager 결정 필요**(spec 문구) — 예: 「오류 · 거부 경보 · 무음 반환(시세 만료 · 중복 결정)으로 끝난다」 또는 「오류로」 삭제 |
| G3 | INFORMATIONAL(7) | 「그 행은 … 이미 현재 개정으로 각인되어 있으므로 새 격리 행을 열지 않는다」의 **이유가 틀렸고**, 각인과 판정 tx 사이 운영자 해제가 끼면 새 행이 열린다 | 새 행이 없는 이유는 각인이 아니라 `quarantineExitSnapshotTx` 의 활성 행 멱등 반환(L554-566, 개정과 무관). 각인은 별도 autocommit UPDATE(L956-958)라, 그 사이 `ReleaseExitSnapshotQuarantine`(L906-) 으로 풀리면 거부가 version+1 · 현재 개정의 새 행을 INSERT(L567-578). 결과는 보수 방향(격리 유지) | **Manager 결정 필요**(spec 문구) — 예: 「활성 격리 행이 있으면 그 행을 그대로 두므로 새 행을 열지 않는다(그 사이 운영자가 해제했으면 현재 개정의 새 행)」, 각인은 「소진」에만 |
| G4 | INFORMATIONAL(6) | 「재판정을 한 번 시도해야 한다(SHALL)」는 시도가 일어남을 약속하지만, 각인 앞 조기 반환이 시도를 기한 없이 미룬다. 그동안 「re-judged once」 로그가 주기마다 반복된다 | `judge` L1036 `!quoteUsable` · L1043 `noteHeldProposal` 은 각인(L1060) 앞에서 `return nil` → 재시도 보존, `workingSet` L735-743 로그는 매 주기. 보호는 평상 경로보다 나쁘지 않음 | **Manager 결정 필요**(spec 문구 「최대 한 번 시도」 여부), 로그 반복은 issues 후보 |
| G5 | INFORMATIONAL(6) | 「개정이 다른 엔진들이 같은 행을 번갈아 고쳐 써서도 안 된다(SHALL NOT)」는 저널이 아니라 엔진 flock 과 읽기 쪽 `<` 로만 성립 — 각인 UPDATE 에 개정 조건이 없어 동시 엔진이면 새 개정 각인을 옛 개정이 낮출 수 있다 | `StampExitSnapshotQuarantineSelector` L956-958 `SET selector_revision=? WHERE … AND released_at IS NULL`. 동시 엔진은 `cmd/tossctl/engine.go:14` journal flock(기동 첫 단계)으로 도달 불가, 순차 롤백은 L785 `<` 가 막음 | issues.md J1 에 「하향 각인」 각도 추가 제안(코드 방어 깊이 `AND coalesce(selector_revision,0) < ?`) — 문서 change 범위 밖 |
| G6 | INFORMATIONAL(9) | README 대조표가 리뷰 1회차 뒤 spec 과 어긋남 — 「원인이 아직 남아 있다」 행이 옛 의미(「기존 격리 닫고 새 격리」), 새 시나리오 행 없음(8 시나리오 · 7 행) | `analysis/verify/README.md` 옛 25행, spec.md 「원인이 아직 남아 있다」 · 「재판정 시도가 복구 선택 전에 끝난다」 | **AUTO-FIXED**(2.2 범위) — 두 행을 고쳐 적고 새 시나리오 행 추가, 한계(G1) 명시 |
| G7 | INFORMATIONAL(8) | `validate.txt` 는 `6aa81a380`(리뷰 1회차 spec 재작성 `47cf32fa9` 전) 측정 | README 3행 · validate.txt | **AUTO-FIXED** — `47cf32fa9` 에서 `openspec validate --strict` 재측정 valid, `review-tests.txt` 에 기록(validate.txt 는 2.1 원본으로 둠) |
| G8 | INFORMATIONAL(6) | design D5(리뷰 1회차 처분)는 `quarantineExitSnapshotTx` 활성 행 갈래 · `judge` 각인 위치(early return)를 근거로 쓰지만 a224 AST 산출물에 그 함수가 없다 | 같은 sha 의 AST 가 a220 아카이브에 있음: `journal--quarantineExitSnapshotTx`(54122a55…) · `engine--ExitObserver_judge`(4d7dd783…) · `journal--Journal_recordExitJudgementTx`(95e8789d…) = 현재 파일 sha | **Manager 결정 필요** — `design-vs-ast.md` 에 a220 아카이브 AST 인용 한 줄(또는 a224 에서 재생성) |

적대 패스의 나머지: 재판정 주기 보호 발의의 broker 취소가 선택보다 앞(`exitloop.go:1431` `m.reJudge && !isProtective` 만 보류, 손절은 L1458 `clearTheSymbol`)은 D9 의도된 비대칭으로 issues.md J2 와 같다.
추가로 `workingSet` 주석 L729-730 「never cancels a working order before the transaction that may still refuse it」는 손절 발의에서 거짓 — J2 에 함께 묶을 후보(생산 코드 주석이라 이 change 에서 고치지 않음).

## gstack review 처분 (Manager, 2026-12-04)

| # | 처분 |
|---|---|
| G1 | 수용 → issues J3(시험 공백, 이 change 는 시험 diff 0 범위 유지) |
| G2 | 수용 — 새 시나리오 WHEN 을 「이유 무관」으로 넓힘 |
| G3 | 수용 — 새 행을 열지 않는 이유를 「활성 행이 있는 한」으로, 각인과 판정 사이 운영자 해제 시 새 격리(보수) 명시 |
| G4 | 수용 — 「한 번 시도해야 한다」 → 「제외해서는 안 되며 최대 한 번 시도, 가격을 쓸 수 없는 주기에는 미룸」 |
| G5 | 수용 → issues J1 확장 |
| G6 · G7 | AUTO-FIXED 확인 |
| G8 | 수용 — design D5 에 a220 아카이브 같은 sha AST 인용 |
| 기타(workingSet 주석) | issues J2 |

리뷰 2회 상한 — 이 처분 뒤 추가 리뷰 없이 Manager 검증(2.3)으로 간다.

## 2.3 Manager 검증 (2026-12-04, HEAD 9ea6e953d) — PASS

- base 412636f8d 대비 diff: change 디렉터리 · docs/pm 만(생산 코드 · 시험 · main spec 0 파일).
- MODIFIED 요구사항 본문을 다시 읽어 적대 리뷰 P1 · P2-1 · P2-2 와 gstack G2~G4 처분이 반영됐는지 확인. `openspec validate --strict` valid.
- 근거 시험(engine 1 · journal 4) PASS 는 `analysis/verify/review-tests.txt`(gstack 에이전트 실행) 인용. 새 시나리오 2 개의 시험 공백은 issues J3 로 남김.
