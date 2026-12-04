# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)

## costs.Model.BreakEvenSellPrice — `internal/costs/costs.go` L534-536, source_sha256 `73239c460436dc0c…`

- 분기: 없음
- 반환: L535
- 관심 호출 자리: `m.BreakEvenSellPriceWithFloor` L535

## costs.Model.BreakEvenSellPriceWithFloor — `internal/costs/costs.go` L552-586, source_sha256 `73239c460436dc0c…`

- 분기: B1 if L554, B2 if L558, B3 if L562, B4 if L567, B5 if L571, B6 if L575, B7 if L581
- 반환: L555, L559, L563, L568, L572, L576, L582, L585
- 관심 호출 자리: `m.EstimateTradeCost` L566, `formatAmount` L566, `m.SellSideRate` L574, `formatAmount` L585

## costs.Model.EstimateTradeCost — `internal/costs/costs.go` L485-514, source_sha256 `73239c460436dc0c…`

- 분기: B1 if L487, B2 if L491, B3 if L495, B4 if L499, B5 if L501
- 반환: L488, L492, L496, L502, L508
- 관심 호출 자리: `formatAmount` L509, `formatAmount` L510, `formatAmount` L511, `formatAmount` L512

## costs.Model.SellSideRate — `internal/costs/costs.go` L447-461, source_sha256 `73239c460436dc0c…`

- 분기: B1 if L449, B2 if L453, B3 if L457
- 반환: L450, L454, L458, L460

## costs.formatAmount — `internal/costs/costs.go` L670-670, source_sha256 `73239c460436dc0c…`

- 분기: 없음
- 반환: L670

## engine.ExitObserver.breakEven — `internal/app/engine/exitloop.go` L1090-1100, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1092, B2 if L1096
- 반환: L1093, L1097, L1099
- 관심 호출 자리: `o.opts.Costs.BreakEvenSellPrice` L1099

## engine.ExitObserver.judge — `internal/app/engine/exitloop.go` L1034-1081, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1036, B2 if L1043, B3 if L1046, B4 if L1050, B5 if L1060, B6 if L1068, B7 switch L1075, B8 case L1076, B9 case L1078
- 반환: L1037, L1044, L1048, L1062, L1070, L1077, L1079
- 관심 호출 자리: `o.breakEven` L1067, `o.raiseTrailingFloor` L1073, `o.judgeLadder` L1077, `o.judgeRatchet` L1079

## engine.ExitObserver.judgeLadder — `internal/app/engine/exitloop.go` L1161-1232, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1164, B2 if L1168, B3 if L1173, B4 if L1178, B5 if L1179, B6 if L1207, B7 if L1212, B8 if L1224, B9 if L1227
- 반환: L1166, L1170, L1175, L1209, L1213, L1225, L1228, L1230
- 관심 호출 자리: `o.trailingFloorMustYield` L1212, `o.judgeLadder` L1213

## engine.ExitObserver.judgeRatchet — `internal/app/engine/exitloop.go` L1102-1159, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1105, B2 if L1106, B3 if L1116, B4 if L1136, B5 if L1142, B6 if L1149, B7 if L1152
- 반환: L1113, L1118, L1138, L1143, L1150, L1153, L1156
- 관심 호출 자리: `exitpolicy.EvaluateRatchetSnapshot` L1135, `o.trailingFloorMustYield` L1142, `o.judgeRatchet` L1143

## engine.ExitObserver.raiseTrailingFloor — `internal/app/engine/a218_trailing_floor.go` L74-119, source_sha256 `0e8cbddf9733e9dc…`

- 분기: B1 if L76, B2 if L81, B3 if L85, B4 if L89, B5 if L94, B6 if L98, B7 if L102, B8 if L106, B9 if L110
- 반환: L77, L82, L86, L90, L95, L99, L103, L107, L118
- 관심 호출 자리: `trailingFloorWatermark` L84, `exitpolicy.ScaledPrice` L88, `exitpolicy.ScaledPrice` L93

## engine.ExitObserver.recordGivebackMarks — `internal/app/engine/a218_giveback.go` L73-128, source_sha256 `7d7066d7dab2ac9b…`

- 분기: B1 if L74, B2 if L78, B3 if L82, B4 range L87, B5 if L91, B6 if L95, B7 if L101, B8 if L102, B9 range L106, B10 if L107, B11 range L112, B12 if L113, B13 if L117, B14 if L120, B15 range L125
- 반환: L75, L118, L122
- 관심 호출 자리: `o.breakEven` L102, `givebackMarksFor` L106

## engine.ExitObserver.trailingFloorMustYield — `internal/app/engine/a218_trailing_floor.go` L157-171, source_sha256 `0e8cbddf9733e9dc…`

- 분기: B1 if L158, B2 if L161, B3 if L165
- 반환: L159, L162, L170
- 관심 호출 자리: `exitpolicy.SelectRecoverySnapshot` L169

## engine.ExitObserver.workingSet — `internal/app/engine/exitloop.go` L620-780, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L622, B2 if L626, B3 range L630, B4 range L635, B5 if L636, B6 if L639, B7 if L653, B8 if L656, B9 if L659, B10 if L662, B11 if L663, B12 if L668, B13 if L672, B14 if L679, B15 if L681, B16 if L682, B17 if L687, B18 if L698, B19 if L701, B20 if L702, B21 if L712, B22 else L717, B23 if L713, B24 if L717, B25 else L721, B26 if L721, B27 if L745, B28 if L748, B29 if L749, B30 if L763, B31 if L764
- 반환: L623, L627, L779

## engine.givebackMarksFor — `internal/app/engine/a218_giveback.go` L36-59, source_sha256 `7d7066d7dab2ac9b…`

- 분기: B1 if L38, B2 if L42, B3 range L46, B4 if L48, B5 if L51
- 반환: L39, L43, L49, L58
- 관심 호출 자리: `trailingFloorWatermark` L41, `exitpolicy.ScaledPrice` L47

## engine.trailingFloorWatermark — `internal/app/engine/a218_trailing_floor.go` L124-150, source_sha256 `0e8cbddf9733e9dc…`

- 분기: B1 if L126, B2 if L130, B3 if L134, B4 if L138, B5 if L142, B6 if L146
- 반환: L127, L131, L135, L139, L143, L147, L149
- 관심 호출 자리: `exitpolicy.ScaledPrice` L129, `exitpolicy.ScaledPrice` L141

## exitpolicy.EvaluateRatchet — `internal/exitpolicy/ratchet.go` L335-453, source_sha256 `9aaa342d5ff8f142…`

- 분기: B1 if L337, B2 if L340, B3 if L344, B4 if L348, B5 if L352, B6 if L356, B7 if L360, B8 if L364, B9 if L371, B10 if L378, B11 if L394, B12 if L400, B13 if L405, B14 if L409, B15 if L419, B16 if L422, B17 if L423, B18 if L438, B19 switch L439, B20 case L440, B21 case L442, B22 case L444
- 반환: L341, L345, L349, L353, L357, L361, L365, L379, L406, L410, L420, L425, L433, L452
- 관심 호출 자리: `ratchetCandidate` L377, `ComputeProtectedStop` L403, `BuildCandidates` L404

## exitpolicy.EvaluateRatchetSnapshot — `internal/exitpolicy/snapshot.go` L176-239, source_sha256 `5aaed0f721c2931c…`

- 분기: B1 if L178, B2 if L182, B3 if L186, B4 if L190, B5 if L194, B6 if L203, B7 if L205, B8 if L212, B9 if L216, B10 if L218
- 반환: L183, L187, L191, L195, L206, L213, L219, L238
- 관심 호출 자리: `EvaluateRatchet` L189, `canonicalRatchetInput` L193, `digestFields` L197, `nextRatchetLine` L211

## exitpolicy.SelectRecoverySnapshot — `internal/exitpolicy/recovery.go` L141-184, source_sha256 `2c534800de584319…`

- 분기: B1 if L142, B2 if L145, B3 if L148, B4 if L151, B5 if L158, B6 if L162, B7 if L166, B8 if L173, B9 if L177, B10 if L180
- 반환: L143, L146, L149, L155, L159, L163, L167, L175, L178, L181, L183

## exitpolicy.ValidateRecoveryDerivation — `internal/exitpolicy/recovery.go` L106-137, source_sha256 `2c534800de584319…`

- 분기: B1 if L107, B2 if L110, B3 if L115, B4 else L121, B5 if L117, B6 if L124, B7 if L130, B8 if L133
- 반환: L108, L111, L131, L134, L136
- 관심 호출 자리: `EvaluateRatchetSnapshot` L116

## exitpolicy.canonicalRatchetInput — `internal/exitpolicy/snapshot.go` L291-307, source_sha256 `5aaed0f721c2931c…`

- 분기: B1 range L295, B2 if L296, B3 if L300
- 반환: L301, L306

## exitpolicy.compareRecoveryStage — `internal/exitpolicy/recovery.go` L296-344, source_sha256 `2c534800de584319…`

- 분기: B1 if L297, B2 switch L298, B3 case L299, B4 case L301, B5 case L303, B6 range L308, B7 if L309, B8 if L317, B9 switch L320, B10 case L321, B11 case L323, B12 if L329, B13 switch L333, B14 case L334, B15 case L336, B16 case L339
- 반환: L300, L302, L304, L310, L313, L318, L322, L324, L330, L335, L338, L340, L343

## exitpolicy.nextRatchetLine — `internal/exitpolicy/snapshot.go` L353-403, source_sha256 `5aaed0f721c2931c…`

- 분기: B1 if L355, B2 if L359, B3 if L363, B4 range L377, B5 if L379, B6 if L382, B7 if L385, B8 switch L390, B9 case L391, B10 case L393, B11 if L395
- 반환: L356, L360, L364, L380, L396, L400, L402

## exitpolicy.ratchetCandidate — `internal/exitpolicy/ratchet.go` L462-511, source_sha256 `9aaa342d5ff8f142…`

- 분기: B1 if L466, B2 if L473, B3 if L480, B4 if L484, B5 else L486, B6 if L486, B7 if L490, B8 else L492, B9 if L492, B10 if L496, B11 else L498, B12 if L498, B13 if L501, B14 else L503, B15 if L503
- 반환: L467, L469, L474, L476, L481, L485, L488, L491, L494, L497, L499, L502, L505, L510

## exitpolicy.ratchetLevelAtPreviousHigh — `internal/exitpolicy/snapshot.go` L309-325, source_sha256 `5aaed0f721c2931c…`

- 분기: B1 if L311, B2 if L315, B3 if L319
- 반환: L312, L316, L320, L324
- 관심 호출 자리: `ratchetCandidate` L323

## journal.Journal.recordExitJudgementTx — `internal/journal/exit_state.go` L401-666, source_sha256 `95e8789d74f8f295…`

- 분기: B1 if L404, B2 if L407, B3 if L410, B4 if L413, B5 if L414, B6 if L417, B7 if L420, B8 if L427, B9 if L431, B10 if L439, B11 if L445, B12 if L448, B13 if L450, B14 if L453, B15 if L457, B16 if L461, B17 if L464, B18 if L468, B19 if L472, B20 if L475, B21 if L484, B22 else L487, B23 if L487, B24 if L490, B25 if L496, B26 if L500, B27 if L504, B28 if L508, B29 if L515, B30 if L523, B31 if L524, B32 if L527, B33 if L532, B34 if L538, B35 if L542, B36 if L544, B37 if L549, B38 if L550, B39 if L553, B40 if L557, B41 if L566, B42 if L570, B43 else L573, B44 if L583, B45 if L596, B46 if L598, B47 if L614, B48 if L617, B49 if L623, B50 if L625, B51 if L628, B52 if L639, B53 if L642, B54 if L645, B55 if L648, B56 switch L652, B57 case L653, B58 case L655, B59 case L659, B60 case L661
- 반환: L405, L408, L411, L415, L418, L423, L432, L440, L446, L458, L462, L465, L469, L476, L488, L491, L497, L501, L513, L516, L525, L528, L551, L555, L558, L560, L568, L599, L615, L618, L626, L629, L643, L646, L649, L665
- 관심 호출 자리: `judgement.Provenance.validate` L407, `judgement.Proposal.Provenance.validate` L417, `exitpolicy.SelectRecoverySnapshot` L548, `quarantineExitSnapshotTx` L553

## journal.StoredExitSnapshot.validate — `internal/journal/exit_snapshot.go` L178-201, source_sha256 `54122a55c1258c1e…`

- 분기: B1 if L179, B2 if L182, B3 if L185, B4 if L188, B5 if L191, B6 if L193, B7 if L196
- 반환: L180, L183, L186, L189, L194, L197, L200
- 관심 호출 자리: `exitpolicy.SelectRecoverySnapshot` L179, `exitpolicy.ValidateRecoveryDerivation` L182

## journal.validateExitEventArmSuppression — `internal/journal/exit_snapshot.go` L460-536, source_sha256 `54122a55c1258c1e…`

- 분기: B1 if L466, B2 if L467, B3 if L473, B4 if L476, B5 switch L481, B6 case L482, B7 if L483, B8 case L488, B9 if L489, B10 case L494, B11 if L498, B12 if L503, B13 if L507, B14 if L511, B15 if L514, B16 if L515, B17 if L520, B18 if L521, B19 if L527, B20 if L531
- 반환: L468, L471, L474, L478, L484, L490, L495, L504, L508, L512, L516, L518, L522, L525, L528, L532, L535
- 관심 호출 자리: `exitpolicy.SelectRecoverySnapshot` L502

## risk.MeasureEntry — `internal/risk/netrr.go` L145-159, source_sha256 `f768b1eb5fa42412…`

- 분기: B1 if L149, B2 if L152, B3 if L155
- 반환: L158
- 관심 호출 자리: `NetBreakEven` L149

## risk.NetBreakEven — `internal/risk/netrr.go` L94-103, source_sha256 `f768b1eb5fa42412…`

- 분기: B1 if L95, B2 if L99
- 반환: L96, L100, L102
- 관심 호출 자리: `model.BreakEvenSellPrice` L98

## risk.checkStopContract — `internal/risk/contract.go` L181-237, source_sha256 `c813561935d2aefa…`

- 분기: B1 if L182, B2 if L187, B3 if L191, B4 if L194, B5 if L199, B6 if L202, B7 if L206, B8 if L211, B9 if L223, B10 if L227, B11 if L230
- 반환: L183, L188, L192, L195, L200, L203, L207, L212, L224, L228, L231, L236
- 관심 호출 자리: `in.Costs.BreakEvenSellPrice` L222

