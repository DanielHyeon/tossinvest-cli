# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)

## engine.Context.ExitObserver — `internal/app/engine/exitwiring.go` L319-373, source_sha256 `54b2313c09c44479…`

- 분기: B1 if L320, B2 if L323, B3 if L327, B4 if L344, B5 if L349, B6 if L369
- 반환: L321, L324, L328, L372
- 관심 호출 자리: `exitSideFloor` L370

## engine.ExitObserver.endExitOrderCycle — `internal/app/engine/exit_order_log.go` L235-259, source_sha256 `4de225c5bc26ecbf…`

- 분기: B1 if L240, B2 range L245, B3 range L250, B4 if L251
- 반환: L241
- 관심 호출 자리: `o.runExternalBuyStage` L237

## engine.ExitObserver.handleExternalBuy — `internal/app/engine/a197_external_opposite_buy.go` L135-226, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L140, B2 if L144, B3 if L149, B4 if L154, B5 if L162, B6 if L167, B7 if L171, B8 if L196, B9 switch L211, B10 case L212, B11 case L215, B12 case L217, B13 case L222
- 반환: L142, L146, L152, L156, L164, L169, L173, L198
- 관심 호출 자리: `o.readExternalBuyRows` L161, `o.pickExternalBuyTarget` L166, `IssueReduction` L186, `o.opts.Submit.Cancel` L200

## engine.ExitObserver.noteExternalBuyBlock — `internal/app/engine/a197_external_opposite_buy.go` L73-88, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L74, B2 range L77, B3 if L78
- 반환: L75, L79

## engine.ExitObserver.readExternalBuyRows — `internal/app/engine/a197_external_opposite_buy.go` L259-294, source_sha256 `3c2ca81b82547798…`

- 분기: B1 for L266, B2 if L268, B3 if L272, B4 if L276, B5 if L282, B6 range L286, B7 if L288
- 반환: L269, L277, L283, L289, L293
- 관심 호출 자리: `o.opts.OpenOrders.OrdersPageRaw` L267, `parseExternalBuyRow` L287

## engine.ExitObserver.runExternalBuyStage — `internal/app/engine/a197_external_opposite_buy.go` L104-118, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L108, B2 if L113
- 반환: L109
- 관심 호출 자리: `o.handleExternalBuy` L117

## engine.ReconcileDriver.RunOnce — `internal/app/engine/reconcileloop.go` L430-492, source_sha256 `a47a346fb26f1f0d…`

- 분기: B1 if L434, B2 if L442, B3 if L453, B4 if L459, B5 if L465, B6 if L466, B7 if L479, B8 if L480
- 반환: L435, L444, L471, L483, L491
- 관심 호출 자리: `d.stabilise` L433, `Compare` L446, `d.ingest.IngestExternalPositions` L452, `d.opts.Converge.ConvergeQuantities` L458, `d.opts.Tracker.Observe` L473

## engine.externalBuyOpens — `internal/app/engine/a197_external_opposite_buy.go` L68-70, source_sha256 `3c2ca81b82547798…`

- 분기: 없음
- 반환: L69
- 관심 호출 자리: `isProtective` L69

## engine.parseExternalBuyRow — `internal/app/engine/a197_external_opposite_buy.go` L298-351, source_sha256 `3c2ca81b82547798…`

- 분기: B1 if L310, B2 if L313, B3 switch L317, B4 case L318, B5 case L320, B6 case L321, B7 if L324, B8 if L329, B9 if L333, B10 if L337, B11 if L341
- 반환: L311, L314, L319, L322, L326, L330, L334, L342, L344

## engine.reconcileFloor.localOpenSells — `internal/app/engine/exitwiring.go` L265-281, source_sha256 `54b2313c09c44479…`

- 분기: B1 if L267, B2 range L271, B3 if L272, B4 if L276
- 반환: L268, L277, L280
- 관심 호출 자리: `f.journal.LiveOrdersForSymbol` L266

## official.Client.SellableQuantity — `internal/official/sellable_qty_reads.go` L22-30, source_sha256 `167805462a26c8f3…`

- 분기: B1 if L26
- 반환: L27, L29

## reconcile.Comparer.Compare — `internal/reconcile/compare.go` L359-491, source_sha256 `87956731b132e32c…`

- 분기: B1 if L361, B2 range L367, B3 range L373, B4 if L374, B5 range L379, B6 if L381, B7 range L388, B8 if L394, B9 switch L407, B10 case L408, B11 case L410, B12 case L418, B13 case L426, B14 case L430, B15 range L440, B16 range L441, B17 if L443, B18 range L456, B19 if L457, B20 if L461, B21 range L468, B22 if L469, B23 range L477, B24 if L478, B25 if L483
- 반환: L482, L487, L490

## reconcile.Diff.BlocksEntry — `internal/reconcile/compare.go` L312-314, source_sha256 `87956731b132e32c…`

- 분기: 없음
- 반환: L313

## riskcalc.ConfirmedFloorQuantity — `internal/riskcalc/confirmed_floor.go` L129-195, source_sha256 `05cd90fe5dece3e1…`

- 분기: B1 if L130, B2 if L142, B3 if L147, B4 if L150, B5 if L154, B6 if L157, B7 if L165, B8 if L169, B9 if L174, B10 if L181, B11 if L184
- 반환: L131, L143, L148, L151, L155, L158, L166, L175, L182, L188
- 관심 호출 자리: `MinDecimal` L164, `SubDecimal` L173, `MaxDecimal` L180

