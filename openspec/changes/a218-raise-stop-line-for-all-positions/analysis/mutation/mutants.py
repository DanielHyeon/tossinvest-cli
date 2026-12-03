"""a218 4.1 변이 목록 — design 「변이 원장」 전부 + 보강(M27b · M31~M34). 각 자리의 old 는 사본 파일에서 정확히 한 번 나와야 함(하네스가 단언).

구조상 표현할 수 없는 둘(M14 recovery policy 만 따로 넘김 · M21 주기 재읽기)은 목록에 없고 ledger.md 에 not-applicable 사유를 적음.
"""

ENGINE = ["./internal/app/engine"]
JOURNAL = ["./internal/journal"]
RUN_E = "TestA218|TestA150|TestA163"
RUN_J = "TestA218"
TF = "internal/app/engine/a218_trailing_floor.go"
GB = "internal/app/engine/a218_giveback.go"
EL = "internal/app/engine/exitloop.go"
EG = "internal/app/engine/engine.go"
JG = "internal/journal/a218_giveback.go"


def m(id_, what, sites, pkgs=ENGINE, run=RUN_E, expect="CAUGHT"):
    return {"id": id_, "what": what, "sites": sites, "pkgs": pkgs, "run": run, "expect": expect}


MUTANTS = [
    m("M01", "트리거 경계 ≥ → >", [(TF, "return watermark, cmp >= 0, nil", "return watermark, cmp > 0, nil")]),
    m("M02", "watermark 에서 관측가 빼기(저장 고점만)", [(TF, "watermark, err := riskcalc.MaxDecimal(m.state.HighWater, quote.Price)",
                                                    "watermark, err := riskcalc.MaxDecimal(m.state.HighWater, m.state.HighWater)")]),
    m("M03", "armed 를 관측가 기준으로", [(TF, "cmp, err := riskcalc.CompareDecimal(watermark, trigger)",
                                     "cmp, err := riskcalc.CompareDecimal(quote.Price, trigger)")]),
    m("M04", "floor < quote 조건 제거", [(TF, "if below, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil || below >= 0 {",
                                      "if _, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil {")]),
    m("M05", "floor > baseline 조건 제거", [(TF, "if above, err := riskcalc.CompareDecimal(floor, m.state.Baseline); err != nil || above <= 0 {",
                                         "if _, err := riskcalc.CompareDecimal(floor, m.state.Baseline); err != nil {")]),
    m("M06", "floorExpectedState(울타리)를 안 세움", [(TF, "\t\tm.floorExpectedState = &previous\n", "\t\t_ = &previous\n")]),
    m("M07", "KR 조건 제거", [(TF, "if market, err := clock.ParseMarket(m.position.Market); err != nil || market != clock.MarketKR {\n\t\treturn m\n",
                             "if _, err := clock.ParseMarket(m.position.Market); err != nil {\n\t\treturn m\n")]),
    m("M08", "W 를 본전만으로(고점 추적 없음)", [(TF, "floor, err := riskcalc.MaxDecimal(floorBreakEven, trail)",
                                         "floor, err := riskcalc.MaxDecimal(floorBreakEven, floorBreakEven)")]),
    m("M09", "본전 대신 진입가", [(TF, "floorBreakEven, err := exitpolicy.ScaledPrice(breakEven, \"1\")",
                              "floorBreakEven, err := exitpolicy.ScaledPrice(m.state.EntryPrice, \"1\")")]),
    m("M10", "D3 (a) 발의 검사 제거", [(TF, "if !snapshot.ExecutableProposal().Zero() {", "if false && !snapshot.ExecutableProposal().Zero() {")]),
    m("M11", "D3 (b) 복구 사전 검사 제거", [(TF, "\treturn err != nil\n}", "\treturn false && err != nil\n}")]),
    m("M12", "D3 되돌림 누락(보호선을 하한 그대로 둔 채 표지만 지움)", [(TF, "\tm.state.Baseline = m.trailing.fitBaseline\n", "\t_ = m.trailing.fitBaseline\n")]),
    m("M13", "되돌린 뒤 하한 판 평가 · 복구 정책으로 계속(재평가 없음)", [
        (EL, "\t\treturn o.judgeLadder(ctx, m.withoutTrailingFloor(), quote, observation, breakEven, cycle)\n",
         "\t\tm = m.withoutTrailingFloor()\n"),
        (EL, "\t\treturn o.judgeRatchet(ctx, m.withoutTrailingFloor(), quote, observation, breakEven, cycle)\n",
         "\t\tm = m.withoutTrailingFloor()\n")]),
    m("M15", "D3 되돌림이 a150 값 · 울타리까지 지움", [(TF, "\tm.state.Baseline = m.trailing.fitBaseline\n\tif m.trailing.ownsFence {\n\t\tm.floorExpectedState = nil\n\t}\n",
                                               "\tm.state.Baseline = m.trailing.fitBaseline\n\tif m.floorExpectedState != nil {\n\t\tm.state.Baseline = m.floorExpectedState.Baseline\n\t}\n\tm.floorExpectedState = nil\n")]),
    m("M16", "reJudge 생략 제거", [(TF, "if !o.opts.TrailingFloor || m.reJudge {", "if !o.opts.TrailingFloor {")]),
    m("M17", "D4 가격 조건 제거(a150 하한을 늘 뺌)", [(TF, "if below, err := riskcalc.CompareDecimal(quote.Price, m.floorExpectedState.Baseline); err != nil || below >= 0 {",
                                              "if _, err := riskcalc.CompareDecimal(quote.Price, m.floorExpectedState.Baseline); err != nil {")]),
    m("M18", "D4 를 원래대로(호출 제거)", [(EL, "\tm = dropBreachedAdmittedFloor(m, quote)\n", "\t_ = dropBreachedAdmittedFloor\n")]),
    m("M19", "D4 를 D1 뒤로 옮김", [(EL, "\tm = dropBreachedAdmittedFloor(m, quote)\n", ""),
                              (EL, "\tm = o.raiseTrailingFloor(m, quote, breakEven)\n",
                               "\tm = o.raiseTrailingFloor(m, quote, breakEven)\n\tm = dropBreachedAdmittedFloor(m, quote)\n")],
       expect="EQUIVALENT? — D4 가 서는 주기는 관측가 < 저장 보호선 ≤ 판정 입력이라 D1 의 「하한 < 관측가 ∧ 하한 > 보호선」 이 거짓"),
    m("M20", "토글 무시(항상 참)", [(TF, "if !o.opts.TrailingFloor || m.reJudge {", "if m.reJudge {")]),
    m("M22", "기록을 판정 경로 안으로(judge 에서 부름)", [
        (EL, "\tdefer o.recordGivebackMarks(ctx, giveback)\n", ""),
        (EL, "\tm = o.raiseTrailingFloor(m, quote, breakEven)\n",
         "\tm = o.raiseTrailingFloor(m, quote, breakEven)\n\to.recordGivebackMarks(ctx, &givebackCycle{states: []managed{m}, judged: map[string]observedQuote{m.position.ID: quote}, at: observation.at})\n")]),
    m("M23", "기록을 settleUnobserved 앞으로", [
        (EL, "\tdefer o.recordGivebackMarks(ctx, giveback)\n", ""),
        (EL, "\to.settleUnobserved(ctx, &cycle)\n\treturn cycle\n}\n\n// managed is one position",
         "\to.recordGivebackMarks(ctx, giveback)\n\to.settleUnobserved(ctx, &cycle)\n\treturn cycle\n}\n\n// managed is one position")]),
    m("M24", "전용 핸들 대신 판정 busy(5 s)", [(JG, "dsn(path, GivebackBusyTimeout)", "dsn(path, DefaultBusyTimeout)")], pkgs=JOURNAL, run=RUN_J),
    m("M25", "기록 tx 롤백 누락", [(JG, "\t\tif !committed {\n\t\t\t_ = tx.Rollback()\n\t\t}\n", "\t\t_ = committed\n")], pkgs=JOURNAL, run=RUN_J),
    m("M26", "커밋 전 메모리 집합 갱신", [(GB, "\tif err := o.opts.GivebackMarks.Record(ctx, fresh); err != nil {",
                                     "\tfor _, mark := range fresh {\n\t\to.givebackMarked[givebackKeyOf(mark)] = true\n\t}\n\tif err := o.opts.GivebackMarks.Record(ctx, fresh); err != nil {")]),
    m("M27", "PK 의 lifecycle_generation 제거", [(JG, "PRIMARY KEY (position_id, instance_seq, lifecycle_generation, threshold_bp)",
                                             "PRIMARY KEY (position_id, instance_seq, threshold_bp)")], pkgs=JOURNAL, run=RUN_J),
    m("M27b", "엔진 메모리 키의 lifecycle_generation 제거", [(GB, "gen: m.LifecycleGeneration,", "gen: 1,")]),
    m("M28", "표 교체 방어에 하한 값", [(EL, "cmp, err := riskcalc.CompareDecimal(lock, m.ladderFitBaseline())",
                                   "cmp, err := riskcalc.CompareDecimal(lock, m.state.Baseline)")]),
    m("M29", "표 교체 방어에 a150 상향 전 값(저장 보호선)", [(EL, "cmp, err := riskcalc.CompareDecimal(lock, m.ladderFitBaseline())",
                                                  "cmp, err := riskcalc.CompareDecimal(lock, func() string {\n\t\tif m.floorExpectedState != nil {\n\t\t\treturn m.floorExpectedState.Baseline\n\t\t}\n\t\treturn m.ladderFitBaseline()\n\t}())")]),
    m("M30", "기동 audit 행 제거", [(EG, "\tif _, err := auditLog.RecordChange(audit.ActionExitTrailingFloor, \"engine.exit_trailing_floor\",\n"
                                     "\t\tstrconv.FormatBool(cfg.Engine.ExitTrailingFloor), \"\"); err != nil {\n"
                                     "\t\treturn nil, fmt.Errorf(\"engine: recording the engine.exit_trailing_floor audit row: %w\", err)\n\t}\n", "")]),
    m("M31", "토글 거짓에도 전용 핸들을 엶", [(GB, "if !on || c.Journal == nil {", "if c.Journal == nil {")]),
    m("M32", "Context.Close 가 전용 핸들을 안 닫음", [(EG, "\t\t_ = marks.Close()\n", "\t\t_ = marks\n")]),
    m("M33", "D4 가 표 교체 방어 비교값(a150 값)을 안 남김", [(TF, "\tm.trailing.fitBaseline = m.state.Baseline\n\tm.state = *m.floorExpectedState\n",
                                                   "\tm.state = *m.floorExpectedState\n")]),
    m("M34", "a218 이 a150 울타리를 덮어씀", [(TF, "\tm.trailing.fitBaseline = m.state.Baseline\n\tif m.floorExpectedState == nil {\n",
                                         "\tm.trailing.fitBaseline = m.state.Baseline\n\tif true {\n")]),
]

# 보강 — M08 은 `trail` 미사용 컴파일 오류로만 잡혔음(동작 아님). 같은 변이를 컴파일되게 다시 냄.
MUTANTS += [
    m("M08b", "W 를 본전만으로(컴파일되는 판)", [(TF, "floor, err := riskcalc.MaxDecimal(floorBreakEven, trail)",
                                          "floor, err := riskcalc.MaxDecimal(floorBreakEven, floorBreakEven)\n\t_ = trail")]),
]

# 구현 리뷰 r1 처분(Manager 2026-12-03) — P2-1 · P3-1 경계 등호, P3-2 판정한 것만, P3-3 CHECK 드러내기, P3-4 defer 순서.
MUTANTS += [
    m("M35", "D4 경계: 관측가 = 저장 보호선에서도 a150 하한을 뺌(>= → >)", [(TF,
        "if below, err := riskcalc.CompareDecimal(quote.Price, m.floorExpectedState.Baseline); err != nil || below >= 0 {",
        "if below, err := riskcalc.CompareDecimal(quote.Price, m.floorExpectedState.Baseline); err != nil || below > 0 {")]),
    m("M36", "D1 경계: 하한 = 관측가도 적용(>= → >)", [(TF,
        "if below, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil || below >= 0 {",
        "if below, err := riskcalc.CompareDecimal(floor, quote.Price); err != nil || below > 0 {")]),
    m("M37", "이번 판정이 거절된 포지션도 기록", [(GB, "if !judged || m.identityErr != nil || o.refused[m.position.ID] {",
                                         "if !judged || m.identityErr != nil {")]),
    m("M39", "PK 충돌만이 아니라 CHECK 위반까지 조용히 버림(INSERT OR IGNORE)", [
        (JG, "`INSERT INTO exit_giveback_marks", "`INSERT OR IGNORE INTO exit_giveback_marks"),
        (JG, "\n\t\t\tON CONFLICT(position_id, instance_seq, lifecycle_generation, threshold_bp) DO NOTHING`", "`")], pkgs=JOURNAL, run=RUN_J),
    m("M23b", "기록 defer 를 마지막에 등록(다른 주기 끝 defer 보다 먼저 돎)", [
        (EL, "\tdefer o.recordGivebackMarks(ctx, giveback)\n", ""),
        (EL, "\tdefer o.flushStrategyProtectionAlerts(ctx)\n", "\tdefer o.flushStrategyProtectionAlerts(ctx)\n\tdefer o.recordGivebackMarks(ctx, giveback)\n")]),
]
