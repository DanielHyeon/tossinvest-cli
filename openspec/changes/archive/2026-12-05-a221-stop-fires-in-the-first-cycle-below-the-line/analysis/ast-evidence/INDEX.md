# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)

## engine.ExitObserver.ObserveOnce — `internal/app/engine/exitloop.go` L515-594, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L528, B2 if L538, B3 if L543, B4 if L556, B5 range L565, B6 if L567, B7 if L575, B8 if L584
- 반환: L534, L540, L553, L559, L593
- 관심 호출 자리: `o.endExitOrderCycle` L521, `o.workingSet` L537, `o.judge` L584

## engine.ExitObserver.clearTheSymbol — `internal/app/engine/exitloop.go` L1722-1824, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1725, B2 if L1729, B3 if L1732, B4 range L1738, B5 if L1744, B6 if L1751, B7 if L1752, B8 if L1757, B9 if L1762, B10 if L1780, B11 if L1796, B12 if L1802, B13 if L1807, B14 if L1810, B15 if L1811, B16 if L1816, B17 if L1819
- 반환: L1726, L1730, L1735, L1808, L1813, L1817, L1820, L1823
- 관심 호출 자리: `o.opts.Journal.LiveOrdersForSymbol` L1723, `o.opts.Submit.UnsettledOnSymbol` L1728, `onlyEngineCancelsInFlight` L1735, `clearTargets` L1735, `o.opts.Journal.ConfirmedCancelOf` L1743, `IssueReduction` L1770, `o.opts.Submit.Cancel` L1785, `o.noteClearCancelConfirmed` L1801, `o.opts.Journal.ReleaseClearedExitProposal` L1815

## engine.ExitObserver.judge — `internal/app/engine/exitloop.go` L1034-1081, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1036, B2 if L1043, B3 if L1046, B4 if L1050, B5 if L1060, B6 if L1068, B7 switch L1075, B8 case L1076, B9 case L1078
- 반환: L1037, L1044, L1048, L1062, L1070, L1077, L1079
- 관심 호출 자리: `dropBreachedAdmittedFloor` L1066, `o.raiseTrailingFloor` L1073, `o.judgeLadder` L1077, `o.judgeRatchet` L1079

## engine.ExitObserver.judgeLadder — `internal/app/engine/exitloop.go` L1161-1232, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1164, B2 if L1168, B3 if L1173, B4 if L1178, B5 if L1179, B6 if L1207, B7 if L1212, B8 if L1224, B9 if L1227
- 반환: L1166, L1170, L1175, L1209, L1213, L1225, L1228, L1230
- 관심 호출 자리: `exitpolicy.EvaluateLadderSnapshot` L1206, `o.trailingFloorMustYield` L1212, `o.judgeLadder` L1213, `o.requiresFullJudgement` L1227, `o.refreshObservation` L1228, `o.record` L1230

## engine.ExitObserver.judgeRatchet — `internal/app/engine/exitloop.go` L1102-1159, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1105, B2 if L1106, B3 if L1116, B4 if L1136, B5 if L1142, B6 if L1149, B7 if L1152
- 반환: L1113, L1118, L1138, L1143, L1150, L1153, L1156
- 관심 호출 자리: `exitpolicy.EvaluateRatchetSnapshot` L1135, `o.trailingFloorMustYield` L1142, `o.judgeRatchet` L1143, `o.requiresFullJudgement` L1152, `o.refreshObservation` L1153, `o.record` L1156

## engine.ExitObserver.raiseTrailingFloor — `internal/app/engine/a218_trailing_floor.go` L74-119, source_sha256 `0e8cbddf9733e9dc…`

- 분기: B1 if L76, B2 if L81, B3 if L85, B4 if L89, B5 if L94, B6 if L98, B7 if L102, B8 if L106, B9 if L110
- 반환: L77, L82, L86, L90, L95, L99, L103, L107, L118

## engine.ExitObserver.record — `internal/app/engine/exitloop.go` L1375-1518, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1378, B2 if L1401, B3 if L1402, B4 else L1404, B5 if L1425, B6 else L1430, B7 if L1430, B8 if L1431, B9 else L1453, B10 if L1455, B11 if L1459, B12 if L1462, B13 else L1469, B14 if L1477, B15 if L1479, B16 if L1491, B17 if L1492, B18 if L1498, B19 if L1511
- 반환: L1379, L1460, L1496, L1509, L1512, L1516
- 관심 호출 자리: `snapshot.ExecutableProposal` L1381, `isFullExit` L1430, `isProtective` L1431, `isProtective` L1455, `o.clearTheSymbol` L1458, `o.noteDelay` L1465, `o.noteClearFailure` L1466, `o.clearDelay` L1470, `o.endClearStreak` L1471, `o.opts.Journal.RecordExitJudgementResult` L1490, `o.submit` L1516

## engine.ExitObserver.requiresFullJudgement — `internal/app/engine/exitloop.go` L1237-1242, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1238
- 반환: L1239, L1241

## engine.ExitObserver.trailingFloorMustYield — `internal/app/engine/a218_trailing_floor.go` L157-171, source_sha256 `0e8cbddf9733e9dc…`

- 분기: B1 if L158, B2 if L161, B3 if L165
- 반환: L159, L162, L170
- 관심 호출 자리: `snapshot.ExecutableProposal` L161, `exitpolicy.SelectRecoverySnapshot` L169

## engine.ExitObserver.workingSet — `internal/app/engine/exitloop.go` L620-780, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L622, B2 if L626, B3 range L630, B4 range L635, B5 if L636, B6 if L639, B7 if L653, B8 if L656, B9 if L659, B10 if L662, B11 if L663, B12 if L668, B13 if L672, B14 if L679, B15 if L681, B16 if L682, B17 if L687, B18 if L698, B19 if L701, B20 if L702, B21 if L712, B22 else L717, B23 if L713, B24 if L717, B25 else L721, B26 if L721, B27 if L745, B28 if L748, B29 if L749, B30 if L763, B31 if L764
- 반환: L623, L627, L779

## engine.dropBreachedAdmittedFloor — `internal/app/engine/a218_trailing_floor.go` L56-70, source_sha256 `0e8cbddf9733e9dc…`

- 분기: B1 if L57, B2 if L61
- 반환: L58, L62, L69

## execgw.Gateway.Cancel — `internal/execgw/gateway.go` L407-426, source_sha256 `c304e32a62e42759…`

- 분기: 없음
- 반환: L423, L425
- 관심 호출 자리: `g.trading.Cancel` L423, `g.submit` L425

## exitpolicy.EvaluateLadder — `internal/exitpolicy/ladder.go` L307-481, source_sha256 `ee9c91aa8a5d8f51…`

- 분기: B1 if L308, B2 if L311, B3 if L318, B4 if L321, B5 if L325, B6 if L330, B7 if L334, B8 if L338, B9 if L342, B10 if L345, B11 if L348, B12 if L355, B13 range L374, B14 if L376, B15 if L379, B16 if L386, B17 if L388, B18 if L392, B19 if L394, B20 if L404, B21 if L408, B22 if L420, B23 if L427, B24 if L436, B25 if L439, B26 if L441, B27 if L453, B28 switch L457, B29 case L458, B30 case L461, B31 case L466, B32 if L475
- 반환: L309, L314, L319, L322, L326, L331, L335, L339, L343, L346, L349, L377, L389, L395, L405, L409, L430, L437, L443, L448, L454, L469, L480

## exitpolicy.EvaluateRatchet — `internal/exitpolicy/ratchet.go` L335-453, source_sha256 `9aaa342d5ff8f142…`

- 분기: B1 if L337, B2 if L340, B3 if L344, B4 if L348, B5 if L352, B6 if L356, B7 if L360, B8 if L364, B9 if L371, B10 if L378, B11 if L394, B12 if L400, B13 if L405, B14 if L409, B15 if L419, B16 if L422, B17 if L423, B18 if L438, B19 switch L439, B20 case L440, B21 case L442, B22 case L444
- 반환: L341, L345, L349, L353, L357, L361, L365, L379, L406, L410, L420, L425, L433, L452

## journal.ApplyExitFill — `internal/journal/apply_hook.go` L976-1046, source_sha256 `7673c93c0d021fe3…`

- 분기: B1 if L978, B2 if L981, B3 if L988, B4 if L993, B5 if L997, B6 if L1000, B7 if L1004, B8 else L1007, B9 if L1007, B10 if L1008, B11 if L1014, B12 if L1016, B13 if L1019, B14 if L1028, B15 if L1029, B16 if L1041
- 반환: L979, L984, L991, L994, L1001, L1005, L1009, L1017, L1024, L1030, L1045
- 관심 호출 자리: `exitpolicy.TakenAfterFill` L998, `tx.MoveTakenRatioTotal` L1008, `tx.ResolvePending` L1016, `appendExitEventFromHook` L1019

## journal.Journal.ConfirmedCancelOf — `internal/journal/exit_proposal_release.go` L150-174, source_sha256 `6f3fe938b9dfe7c9…`

- 분기: B1 if L152, B2 if L163, B3 if L164, B4 if L170
- 반환: L153, L165, L167, L171, L173

## journal.Journal.LiveOrdersForSymbol — `internal/journal/fills.go` L1854-1919, source_sha256 `92bc44f947eead2a…`

- 분기: B1 if L1856, B2 if L1886, B3 for L1892, B4 if L1894, B5 if L1901, B6 range L1905, B7 if L1913
- 반환: L1857, L1887, L1897, L1902, L1914, L1918

## journal.Journal.ReleaseClearedExitProposal — `internal/journal/exit_proposal_release.go` L90-94, source_sha256 `6f3fe938b9dfe7c9…`

- 분기: 없음
- 반환: L91, L92
- 관심 호출 자리: `j.releaseExitProposal` L91

## journal.Journal.recordExitJudgementTx — `internal/journal/exit_state.go` L401-666, source_sha256 `95e8789d74f8f295…`

- 분기: B1 if L404, B2 if L407, B3 if L410, B4 if L413, B5 if L414, B6 if L417, B7 if L420, B8 if L427, B9 if L431, B10 if L439, B11 if L445, B12 if L448, B13 if L450, B14 if L453, B15 if L457, B16 if L461, B17 if L464, B18 if L468, B19 if L472, B20 if L475, B21 if L484, B22 else L487, B23 if L487, B24 if L490, B25 if L496, B26 if L500, B27 if L504, B28 if L508, B29 if L515, B30 if L523, B31 if L524, B32 if L527, B33 if L532, B34 if L538, B35 if L542, B36 if L544, B37 if L549, B38 if L550, B39 if L553, B40 if L557, B41 if L566, B42 if L570, B43 else L573, B44 if L583, B45 if L596, B46 if L598, B47 if L614, B48 if L617, B49 if L623, B50 if L625, B51 if L628, B52 if L639, B53 if L642, B54 if L645, B55 if L648, B56 switch L652, B57 case L653, B58 case L655, B59 case L659, B60 case L661
- 반환: L405, L408, L411, L415, L418, L423, L432, L440, L446, L458, L462, L465, L469, L476, L488, L491, L497, L501, L513, L516, L525, L528, L551, L555, L558, L560, L568, L599, L615, L618, L626, L629, L643, L646, L649, L665
- 관심 호출 자리: `exitpolicy.SelectRecoverySnapshot` L548, `quarantineExitSnapshotTx` L553, `tx.Commit` L557, `armExitProposalTx` L625, `tx.Commit` L648

## journal.Journal.releaseExitProposal — `internal/journal/exit_proposal_release.go` L96-131, source_sha256 `6f3fe938b9dfe7c9…`

- 분기: B1 if L100, B2 if L104, B3 if L108, B4 if L114, B5 if L117, B6 if L121, B7 if L124, B8 if L127
- 반환: L101, L105, L109, L115, L118, L122, L125, L128, L130
- 관심 호출 자리: `exitIntentAttemptsQ` L113, `allows` L117, `clearExitProposalTx` L120, `tx.Commit` L127

## journal.clearExitProposalTx — `internal/journal/apply_hook.go` L873-913, source_sha256 `7673c93c0d021fe3…`

- 분기: B1 if L880, B2 if L883, B3 if L886, B4 if L889, B5 if L893, B6 if L899, B7 if L900, B8 if L901, B9 if L906
- 반환: L881, L884, L887, L891, L897, L902, L910, L912

## journal.exitIntentAttemptsQ — `internal/journal/exit_proposal_release.go` L182-241, source_sha256 `6f3fe938b9dfe7c9…`

- 분기: B1 if L185, B2 for L189, B3 if L191, B4 if L197, B5 if L204, B6 range L209, B7 switch L210, B8 case L211, B9 case L212, B10 case L214, B11 case L216, B12 if L221, B13 if L223, B14 switch L228, B15 case L229, B16 case L231, B17 case L233, B18 case L235, B19 case L237
- 반환: L186, L193, L199, L206, L224, L240
- 관심 호출 자리: `intentOrdersAwaitingCloseQ` L222

