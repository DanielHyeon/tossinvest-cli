# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)

## engine.ExitObserver.ObserveOnce — `internal/app/engine/exitloop.go` L515-594, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L528, B2 if L538, B3 if L543, B4 if L556, B5 range L565, B6 if L567, B7 if L575, B8 if L584
- 반환: L534, L540, L553, L559, L593
- 관심 호출 자리: `o.workingSet` L537, `o.observe` L555, `o.noteUnobservedCause` L572, `o.quoteUsable` L575, `o.noteUnobservedCause` L578, `o.judge` L584

## engine.ExitObserver.judge — `internal/app/engine/exitloop.go` L1034-1081, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1036, B2 if L1043, B3 if L1046, B4 if L1050, B5 if L1060, B6 if L1068, B7 switch L1075, B8 case L1076, B9 case L1078
- 반환: L1037, L1044, L1048, L1062, L1070, L1077, L1079
- 관심 호출 자리: `o.quoteUsable` L1036, `o.alertRefused` L1047, `o.alertRefused` L1069, `o.judgeLadder` L1077, `o.judgeRatchet` L1079

## engine.ExitObserver.observe — `internal/app/engine/exitloop.go` L915-986, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L922, B2 range L931, B3 range L935, B4 if L937, B5 if L941, B6 else L944, B7 if L944, B8 if L951, B9 if L957, B10 if L960, B11 if L966, B12 for L969, B13 if L971, B14 range L977, B15 if L978
- 반환: L923, L952, L955, L958, L967, L985
- 관심 호출 자리: `o.opts.Retrier.Query` L919, `o.opts.Prices.Prices` L921, `math.IsNaN` L937, `math.IsInf` L937, `decimalOf` L948, `execgw.NewEvidenceInvalidError` L952

## engine.ExitObserver.quoteUsable — `internal/app/engine/exitloop.go` L1265-1274, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1270
- 반환: L1271, L1273

## engine.ReconcileDriver.observeCandidates — `internal/app/engine/adoption.go` L276-347, source_sha256 `7257fb1da22174fe…`

- 분기: B1 range L280, B2 if L283, B3 if L287, B4 if L312, B5 else L314, B6 if L317, B7 range L323, B8 if L324, B9 if L331, B10 range L337, B11 if L341
- 반환: L309, L318, L346
- 관심 호출 자리: `d.opts.Prices.Prices` L308, `d.opts.Retrier.Query` L313, `adoptionCurrency` L340, `strings.EqualFold` L341, `decimalOf` L344

## engine.adoptionCurrency — `internal/app/engine/adoption.go` L354-363, source_sha256 `7257fb1da22174fe…`

- 분기: B1 switch L355, B2 case L356, B3 case L358, B4 case L360
- 반환: L357, L359, L361

## official.Client.Prices — `internal/official/market_reads.go` L142-150, source_sha256 `a2c2f01619e0b2a1…`

- 분기: B1 if L146
- 반환: L147, L149
- 관심 호출 자리: `c.get` L146, `adaptPrices` L149

## official.adaptPrices — `internal/official/market_reads.go` L168-183, source_sha256 `a2c2f01619e0b2a1…`

- 분기: B1 range L170
- 반환: L182
- 관심 호출 자리: `parseDecimal` L173

## official.parseDecimal — `internal/official/market_reads.go` L15-24, source_sha256 `a2c2f01619e0b2a1…`

- 분기: B1 if L16, B2 if L20
- 반환: L17, L21, L23
- 관심 호출 자리: `strconv.ParseFloat` L19

