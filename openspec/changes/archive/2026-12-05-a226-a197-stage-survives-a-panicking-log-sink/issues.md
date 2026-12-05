# a226 issues — 이 change 가 고치지 않고 남기는 것

각 항목은 근거 자리와 함께 적는다. 수리는 별도 change(사용자 · Manager 결정). 근거 줄 번호는 base `c7fec3694`(census.md · ast-evidence).

1. **[다음 후보 1순위] `noteQuoteCurrency` 무보호 쓰기 — 판정 순회 안**(`exit_quote_currency.go:115`, 호출 ObserveOnce 판정 순회 L609 — AST).
   같은 생산 싱크(`cmd/tossctl/engine.go:220` 로거 하나)라 싱크가 패닉하면 같은 주기 **뒤 포지션의 손절 판정 · 제출 앞에서** 패닉이 ObserveOnce 밖으로 나감 —
   a197 · a218 (주기 끝)보다 위험 순위가 높음(design D5, r1 P3-7). 원문 근거만 · 탐침 안 함.
2. **a090 `logUnobserved` 같은 싱크 무보호 — 탐침 (e) 로 재현**(`exit_unobserved.go:318` · `:321`, settleUnobserved L180 · L195 ← ObserveOnce **본문** L565 · L625, defer 아님).
   시세가 한 종목만 비는 주기면 언제나 쓰이고 토글 없음. 탐침 원문 `analysis/probe.txt` (e) FAIL(양성 대조로 줄이 쓰임 확인). 정식 스위트에서는 뺌(빨간 시험을 커밋하지 않음).
3. `logZeroFloor`(`exit_stop_sold_nothing.go:210`, `ZeroFloorLog.Error`, 호출 L113 · L198) — 나감 추정(원문 근거, 사슬 미추적 · 탐침 안 함).
4. 공용 엔진 로거 `c.Log` 를 넘겨받는 부품 **12 자리**(census §3 — 직접 쓰기 2 `exitwiring.go:437` · `:442` + 넘김 10) — 넘겨받은 쪽 쓰기의 보호 여부는 안 봤음.
   대사 · 편입 · 런타임 루프 쓰기(census §3 표 마지막 줄)는 관측 루프 밖이나 감독 루프면 프로세스 종료로 손절이 사라질 수 있음(판정 불가).
5. 인증 기한 감시 `attestation_watch.go:356` 같은 모양(관측 루프 밖 보조 실행자 — 패닉하면 그 실행자가 조용히 멈춤).
6. **막힌(멈춘) 쓰기의 시한 없음** — recover 로 닫히지 않는 별도 성질(a129 줄과 같음). 특히 `recordExternalBuyCritical` 의 알림 꺼짐 줄(`a197_external_opposite_buy.go:430`)은
   취소 결정 앞이라 막히면 취소 · 다음 주기 손절이 늦음(종전 그대로).
7. **SIGPIPE 정지(추정)** — stderr 끊긴 파이프의 쓰기는 프로세스 신호로 끝날 수 있어 recover 로 못 막음.
8. **운영 싱크 패닉 이력 미측정** — 현실성은 코드만 봤음(`analysis/realism.md`: 지금 생산 싱크에서 패닉 경로 미발견, 잠복 결함). 운영 로그 · 저널은 안 봤음(접근 금지).
9. 회수 뒤 로거 상태의 전제(r1 P3-6): 생산 사슬은 패닉 때 잠금을 푸나(slog `JSONHandler` 의 `defer Unlock`), 잠금을 쥔 채 패닉하는 싱크라면 회수가
   「프로세스 정지」 를 「다음 쓰기에서 관측 루프 무기한 정지」 로 바꿈 — 그런 싱크는 지금 생산에 없음(코드 확인, design 남는 위험).
10. 싱크가 패닉하는 동안 a197 · a218 의 해당 줄은 유실됨 — 운영자가 이 줄로는 그 사실을 알 수 없음(다른 줄도 같은 싱크라 같은 처지). a198 처럼 「다음 주기 다시 씀」 보충은 하지 않음(design D3).
11. (tasks 4.5 목록 밖 — census §2.1a 기록을 옮김) `givebackMarksHandle` 의 `c.Log.Warn`(`a218_giveback.go:168`)은 같은 이벤트(`exit.giveback_mark_failed`)를 무보호로 씀 — 기동 경로(관측자 조립, census §2.1a)라
    ObserveOnce 밖으로 나가는 결함은 아니고 이 change 범위 밖. 패닉하면 engineRuntime 조립 실패 쪽(호출 사슬 미추적).
12. **[a226 에서 수리 — Manager 결정 2026-12-05] `TestA225EvidenceOpsQueries` 가 base 에서 FAIL** — a225 archive(`8c7b20451`)가 `analysis/ops-queries.sql` 을
    `openspec/changes/archive/2026-12-05-a225-…/` 로 옮겼는데 시험 헬퍼 `a225OpsQueries` 는 옛 활성 경로만 읽음(base `c7fec3694` 에 그 경로 없음 — `git cat-file -e` 실패, RED `analysis/tdd/red-a225-path.txt`).
    a226 게이트 ⑦ 을 막으므로 a226 에서 활성 · archive 두 glob + 「정확히 하나」 검사로 고침(커밋 `f89a7085f`, 변이 P1 CAUGHT · P2 SURVIVED 사유는 `analysis/mutation/ledger.md`).
    **교훈**: 게이트 → archive 순서라, change 디렉터리를 읽는 시험은 archive 뒤에 깨져도 게이트가 못 본다 — 그런 시험은 처음부터 활성 · archive 둘 다 찾게 쓸 것.
13. **같은 함정 자리 세기(2026-12-05, HEAD `f89a7085f`, Go 시험 · `internal` `cmd` `tools`, 수리 없음 — 개수 · 자리만)**:
    - Manager 패턴 `rg -n '"openspec", "changes", "a2[0-9][0-9]-|openspec/changes/a2[0-9][0-9]-' --glob '*_test.go'` → 5 줄, **전부 주석**(파일 읽기 0):
      `a226_panicking_sink_test.go:5` · `a225_evidence_probe_test.go:4` · `a163_judgement_pin_test.go:45` · `:51` · `:56`(a163 셋은 a217 · a218 · a221 의 옛 활성 경로를 근거 문장으로 인용 — 읽지 않음, 문장만 낡음).
      이 패턴은 `"changes",` 줄바꿈 `"a225-…"` 처럼 두 줄로 나뉜 Join 을 못 잡음(a225 원래 모양이 그랬음).
    - 넓힌 검색(`"openspec"` · `openspec/changes` 를 쓰는 주석 아닌 Go 시험 줄 전수): **활성 경로만 읽는 시험 0**(a225 가 유일했고 고침).
      두 경로 다 찾음 3 — `internal/journal/a087_exit_slippage_query_test.go:21-22` · `internal/app/engine/a225_evidence_probe_test.go:253-254` · `internal/strategyflow/seal_census_test.go:388`(`*/review.md` 두 glob).
      archive 경로를 고정해 읽음 8 줄 / 7 파일(a112 goldens — 이미 archive 라 이 함정 아님): `strategyprojection/a112_lane_coordinator_children_test.go:19` · `strategyworker/golden_contract_test.go:17` ·
      `breakoutlane/guard_test.go:18` · `:37` · `breakoutlane/a112_rvol_counterfactual_edges_test.go:87` · `breakoutlane/a112_transition_producer_census_test.go:66` · `strategyarbiter/golden_contract_test.go:12` · `strategycoordinator/golden_contract_test.go:13`.
      Python 시험(`tools/`)의 change 경로는 임시 디렉터리 고정물뿐(실제 change 디렉터리 읽기 0).
14. **시험 밖 도구 기본값의 같은 함정(gstack 리뷰 P3-3, 2026-12-05 · 수리 없음, 별도 change 후보)**: 13 은 `_test.go` 만 셌다. 시험이 아닌 도구에도 archive 된 change 의 활성 경로를 기본값으로 둔 곳이 있다.
    - `tools/a140-breakout-signal-shadow/main.go:45` 의 `defaultLedgerDir = "openspec/changes/a140-…/analysis/shadow-ledger"`: a140 은 `archive/2026-10-22-a140-…` 로 옮겨졌다. 같은 도구의 `a203_replay.go:47` 은 archive 경로를 쓴다.
    - 아직 활성인 a087 · a128 도구 기본값(`tools/a087-market-sell-probe/main.go:45`, `tools/a128-*`)은 archive 되면 같은 처지가 된다.
    - 기본값으로 실행했을 때의 동작(없는 경로 읽기, 유령 디렉터리 생성)은 실행하지 않아 추정이다.
