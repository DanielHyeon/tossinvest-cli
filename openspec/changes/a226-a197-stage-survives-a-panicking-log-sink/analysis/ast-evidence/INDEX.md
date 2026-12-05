# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)

## engine.Context.givebackMarksHandle — `internal/app/engine/a218_giveback.go` L159-174, source_sha256 `08f06f2ab7f5c15d…`

- 분기: B1 if L160, B2 if L163, B3 if L167
- 반환: L161, L164, L170, L173
- defer: 없음
- 관심 호출 자리: `journal.OpenGivebackMarks` L166, `c.Log.Warn` L168

## engine.ExitObserver.ObserveOnce — `internal/app/engine/exitloop.go` L535-627, source_sha256 `74a7d712cbd43445…`

- 분기: B1 if L548, B2 if L558, B3 if L563, B4 if L576, B5 range L585, B6 if L587, B7 if L598, B8 if L602, B9 if L613
- 반환: L554, L560, L573, L579, L626
- defer: L539, L541, L544
- 관심 호출 자리: `o.recordGivebackMarks` L539, `o.endExitOrderCycle` L541, `o.flushStrategyProtectionAlerts` L544, `o.settleUnobserved` L565, `o.noteQuoteCurrency` L609, `o.settleUnobserved` L625

## engine.ExitObserver.Run — `internal/app/engine/exitloop.go` L472-483, source_sha256 `74a7d712cbd43445…`

- 분기: B1 for L473, B2 if L474, B3 if L479
- 반환: L475, L480
- defer: 없음
- 관심 호출 자리: `o.reportCycle` L477, `o.ObserveOnce` L477, `o.opts.lowerLimitBoard.cycleComplete` L478, `o.clk.Sleep` L479

## engine.ExitObserver.endExitOrderCycle — `internal/app/engine/exit_order_log.go` L235-263, source_sha256 `94bad31f75f709d7…`

- 분기: B1 if L244, B2 range L249, B3 range L254, B4 if L255
- 반환: L245
- defer: L261
- 관심 호출 자리: `o.runExternalBuyStage` L239, `o.runSellableStage` L241, `o.flushUnblockNotices` L243, `o.writeExitOrder` L250, `o.flushClearCancelFailures` L252, `o.followExitFills` L262

## engine.ExitObserver.externalBuyLog — `internal/app/engine/a197_external_opposite_buy.go` L440-450, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L441, B2 if L445
- 반환: L442, L447
- defer: 없음
- 관심 호출 자리: `o.opts.ExitOrderLog.Warn` L446, `o.opts.ExitOrderLog.Event` L449

## engine.ExitObserver.givebackFailed — `internal/app/engine/a218_giveback.go` L141-155, source_sha256 `08f06f2ab7f5c15d…`

- 분기: B1 if L143, B2 if L150
- 반환: L147
- defer: 없음
- 관심 호출 자리: `o.opts.GivebackLog.Warn` L145, `o.opts.GivebackLog.Warn` L151

## engine.ExitObserver.handleExternalBuy — `internal/app/engine/a197_external_opposite_buy.go` L135-226, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L140, B2 if L144, B3 if L149, B4 if L154, B5 if L162, B6 if L167, B7 if L171, B8 if L196, B9 switch L211, B10 case L212, B11 case L215, B12 case L217, B13 case L222
- 반환: L142, L146, L152, L156, L164, L169, L173, L198
- defer: 없음
- 관심 호출 자리: `o.opts.Journal.Positions` L139, `o.externalBuyLog` L141, `o.engineOrderParkedOn` L148, `o.externalBuyLog` L151, `o.externalBuyLog` L155, `o.readExternalBuyRows` L161, `o.externalBuyLog` L163, `o.pickExternalBuyTarget` L166, `o.externalBuyLog` L168, `o.externalBuyLog` L172, `o.recordExternalBuyCritical` L177, `IssueReduction` L186, `o.recordExternalBuyUncleared` L197, `o.opts.Submit.Cancel` L200, `o.externalBuyLog` L214, `o.parkExternalBuyCancel` L216, `o.recordExternalBuyUncleared` L220, `o.recordExternalBuyUncleared` L223

## engine.ExitObserver.logUnobserved — `internal/app/engine/exit_unobserved.go` L313-322, source_sha256 `8509cf2f94236ee7…`

- 분기: B1 if L314, B2 if L317
- 반환: L315, L319
- defer: 없음
- 관심 호출 자리: `o.opts.UnobservedLog.Warn` L318, `o.opts.UnobservedLog.Event` L321

## engine.ExitObserver.noteExternalBuyBlock — `internal/app/engine/a197_external_opposite_buy.go` L73-88, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L74, B2 range L77, B3 if L78
- 반환: L75, L79
- defer: 없음

## engine.ExitObserver.recordExternalBuyCritical — `internal/app/engine/a197_external_opposite_buy.go` L426-437, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L429, B2 if L433
- 반환: L431, L434
- defer: 없음
- 관심 호출 자리: `o.externalBuyLog` L430, `o.episodeLatched` L433, `o.recordEpisodeCritical` L436

## engine.ExitObserver.recordGivebackMarks — `internal/app/engine/a218_giveback.go` L73-128, source_sha256 `08f06f2ab7f5c15d…`

- 분기: B1 if L74, B2 if L78, B3 if L82, B4 range L87, B5 if L91, B6 if L95, B7 if L101, B8 if L102, B9 range L106, B10 if L107, B11 range L112, B12 if L113, B13 if L117, B14 if L120, B15 range L125
- 반환: L75, L118, L122
- defer: L77
- 관심 호출 자리: `recover` L78, `o.givebackFailed` L79, `o.opts.GivebackMarks.Record` L120, `o.givebackFailed` L121

## engine.ExitObserver.runExternalBuyStage — `internal/app/engine/a197_external_opposite_buy.go` L104-118, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L108, B2 if L113
- 반환: L109
- defer: L112
- 관심 호출 자리: `recover` L113, `o.externalBuyLog` L114, `o.handleExternalBuy` L117

## engine.ExitObserver.settleUnobserved — `internal/app/engine/exit_unobserved.go` L142-207, source_sha256 `8509cf2f94236ee7…`

- 분기: B1 if L147, B2 if L150, B3 range L156, B4 if L157, B5 range L163, B6 range L167, B7 if L170, B8 if L176, B9 if L177, B10 if L190, B11 if L193, B12 if L202
- 반환: L153
- defer: 없음
- 관심 호출 자리: `o.logUnobserved` L180, `o.logUnobserved` L195

