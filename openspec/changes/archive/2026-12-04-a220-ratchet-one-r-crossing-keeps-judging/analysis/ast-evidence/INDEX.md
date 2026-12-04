# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)

## engine.ExitObserver.judge — `internal/app/engine/exitloop.go` L1034-1081, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1036, B2 if L1043, B3 if L1046, B4 if L1050, B5 if L1060, B6 if L1068, B7 switch L1075, B8 case L1076, B9 case L1078
- 반환: L1037, L1044, L1048, L1062, L1070, L1077, L1079
- 관심 호출 자리: `o.alertRefused` L1047, `o.opts.Journal.StampExitSnapshotQuarantineSelector` L1060, `o.alertRefused` L1069, `o.judgeLadder` L1077, `o.judgeRatchet` L1079

## engine.ExitObserver.judgeRatchet — `internal/app/engine/exitloop.go` L1102-1159, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1105, B2 if L1106, B3 if L1116, B4 if L1136, B5 if L1142, B6 if L1149, B7 if L1152
- 반환: L1113, L1118, L1138, L1143, L1150, L1153, L1156
- 관심 호출 자리: `o.alertRefused` L1112, `o.alertRefused` L1117, `exitpolicy.EvaluateRatchetSnapshot` L1135, `o.alertRefused` L1137, `o.trailingFloorMustYield` L1142, `o.judgeRatchet` L1143, `o.requiresFullJudgement` L1152, `o.refreshObservation` L1153, `o.record` L1156

## engine.ExitObserver.record — `internal/app/engine/exitloop.go` L1375-1518, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1378, B2 if L1401, B3 if L1402, B4 else L1404, B5 if L1425, B6 else L1430, B7 if L1430, B8 if L1431, B9 else L1453, B10 if L1455, B11 if L1459, B12 if L1462, B13 else L1469, B14 if L1477, B15 if L1479, B16 if L1491, B17 if L1492, B18 if L1498, B19 if L1511
- 반환: L1379, L1460, L1496, L1509, L1512, L1516
- 관심 호출 자리: `o.opts.Journal.RecordExitJudgementResult` L1490, `o.announceQuarantineFromLedger` L1507

## engine.ExitObserver.requiresFullJudgement — `internal/app/engine/exitloop.go` L1237-1242, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L1238
- 반환: L1239, L1241

## engine.ExitObserver.trailingFloorMustYield — `internal/app/engine/a218_trailing_floor.go` L157-171, source_sha256 `2854ca039a2bd3b2…`

- 분기: B1 if L158, B2 if L161, B3 if L165
- 반환: L159, L162, L170
- 관심 호출 자리: `exitpolicy.SelectRecoverySnapshot` L169

## engine.ExitObserver.workingSet — `internal/app/engine/exitloop.go` L620-780, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L622, B2 if L626, B3 range L630, B4 range L635, B5 if L636, B6 if L639, B7 if L653, B8 if L656, B9 if L659, B10 if L662, B11 if L663, B12 if L668, B13 if L672, B14 if L679, B15 if L681, B16 if L682, B17 if L687, B18 if L698, B19 if L701, B20 if L702, B21 if L712, B22 else L717, B23 if L713, B24 if L717, B25 else L721, B26 if L721, B27 if L745, B28 if L748, B29 if L749, B30 if L763, B31 if L764
- 반환: L623, L627, L779
- 관심 호출 자리: `o.opts.Journal.ActiveExitSnapshotQuarantine` L712, `q.NeedsReJudgement` L717

## exitpolicy.EvaluateRatchetSnapshot — `internal/exitpolicy/snapshot.go` L176-239, source_sha256 `5aaed0f721c2931c…`

- 분기: B1 if L178, B2 if L182, B3 if L186, B4 if L190, B5 if L194, B6 if L203, B7 if L205, B8 if L212, B9 if L216, B10 if L218
- 반환: L183, L187, L191, L195, L206, L213, L219, L238
- 관심 호출 자리: `nextRatchetLine` L211

## exitpolicy.SelectRecoverySnapshot — `internal/exitpolicy/recovery.go` L134-172, source_sha256 `292a78a44ead7910…`

- 분기: B1 if L135, B2 if L138, B3 if L141, B4 if L144, B5 if L151, B6 if L155, B7 if L159, B8 if L162, B9 if L165, B10 if L168
- 반환: L136, L139, L142, L148, L152, L156, L160, L163, L166, L169, L171
- 관심 호출 자리: `compareRecoveryStage` L158

## exitpolicy.ValidateRecoveryDerivation — `internal/exitpolicy/recovery.go` L99-130, source_sha256 `292a78a44ead7910…`

- 분기: B1 if L100, B2 if L103, B3 if L108, B4 else L114, B5 if L110, B6 if L117, B7 if L123, B8 if L126
- 반환: L101, L104, L124, L127, L129
- 관심 호출 자리: `EvaluateRatchetSnapshot` L109

## exitpolicy.compareRecoveryStage — `internal/exitpolicy/recovery.go` L284-316, source_sha256 `292a78a44ead7910…`

- 분기: B1 if L285, B2 switch L286, B3 case L287, B4 case L289, B5 case L291, B6 range L296, B7 if L297, B8 if L305, B9 switch L308, B10 case L309, B11 case L311, B12 case L313
- 반환: L288, L290, L292, L298, L301, L306, L310, L312, L314

## exitpolicy.nextLadderLine — `internal/exitpolicy/snapshot.go` L327-351, source_sha256 `5aaed0f721c2931c…`

- 분기: B1 if L329, B2 if L332, B3 if L337, B4 if L339, B5 if L343
- 반환: L333, L340, L344, L350

## exitpolicy.nextRatchetLine — `internal/exitpolicy/snapshot.go` L353-403, source_sha256 `5aaed0f721c2931c…`

- 분기: B1 if L355, B2 if L359, B3 if L363, B4 range L377, B5 if L379, B6 if L382, B7 if L385, B8 switch L390, B9 case L391, B10 case L393, B11 if L395
- 반환: L356, L360, L364, L380, L396, L400, L402

## journal.ApplyExitFill — `internal/journal/apply_hook.go` L976-1046, source_sha256 `7673c93c0d021fe3…`

- 분기: B1 if L978, B2 if L981, B3 if L988, B4 if L993, B5 if L997, B6 if L1000, B7 if L1004, B8 else L1007, B9 if L1007, B10 if L1008, B11 if L1014, B12 if L1016, B13 if L1019, B14 if L1028, B15 if L1029, B16 if L1041
- 반환: L979, L984, L991, L994, L1001, L1005, L1009, L1017, L1024, L1030, L1045
- 관심 호출 자리: `exitpolicy.TakenAfterFill` L998, `tx.MoveTakenRatioTotal` L1008

## journal.Journal.recordExitJudgementTx — `internal/journal/exit_state.go` L401-666, source_sha256 `95e8789d74f8f295…`

- 분기: B1 if L404, B2 if L407, B3 if L410, B4 if L413, B5 if L414, B6 if L417, B7 if L420, B8 if L427, B9 if L431, B10 if L439, B11 if L445, B12 if L448, B13 if L450, B14 if L453, B15 if L457, B16 if L461, B17 if L464, B18 if L468, B19 if L472, B20 if L475, B21 if L484, B22 else L487, B23 if L487, B24 if L490, B25 if L496, B26 if L500, B27 if L504, B28 if L508, B29 if L515, B30 if L523, B31 if L524, B32 if L527, B33 if L532, B34 if L538, B35 if L542, B36 if L544, B37 if L549, B38 if L550, B39 if L553, B40 if L557, B41 if L566, B42 if L570, B43 else L573, B44 if L583, B45 if L596, B46 if L598, B47 if L614, B48 if L617, B49 if L623, B50 if L625, B51 if L628, B52 if L639, B53 if L642, B54 if L645, B55 if L648, B56 switch L652, B57 case L653, B58 case L655, B59 case L659, B60 case L661
- 반환: L405, L408, L411, L415, L418, L423, L432, L440, L446, L458, L462, L465, L469, L476, L488, L491, L497, L501, L513, L516, L525, L528, L551, L555, L558, L560, L568, L599, L615, L618, L626, L629, L643, L646, L649, L665
- 관심 호출 자리: `exitpolicy.SelectRecoverySnapshot` L548, `quarantineExitSnapshotTx` L553, `tx.Commit` L557, `releaseReJudgedQuarantineTx` L566, `tx.Commit` L648

## journal.StoredExitSnapshot.validate — `internal/journal/exit_snapshot.go` L178-201, source_sha256 `54122a55c1258c1e…`

- 분기: B1 if L179, B2 if L182, B3 if L185, B4 if L188, B5 if L191, B6 if L193, B7 if L196
- 반환: L180, L183, L186, L189, L194, L197, L200
- 관심 호출 자리: `exitpolicy.SelectRecoverySnapshot` L179

## journal.quarantineExitSnapshotTx — `internal/journal/exit_snapshot.go` L552-579, source_sha256 `54122a55c1258c1e…`

- 분기: B1 if L554, B2 else L556, B3 if L556, B4 if L568
- 반환: L555, L565, L570, L578

## journal.validateExitEventArmSuppression — `internal/journal/exit_snapshot.go` L460-536, source_sha256 `54122a55c1258c1e…`

- 분기: B1 if L466, B2 if L467, B3 if L473, B4 if L476, B5 switch L481, B6 case L482, B7 if L483, B8 case L488, B9 if L489, B10 case L494, B11 if L498, B12 if L503, B13 if L507, B14 if L511, B15 if L514, B16 if L515, B17 if L520, B18 if L521, B19 if L527, B20 if L531
- 반환: L468, L471, L474, L478, L484, L490, L495, L504, L508, L512, L516, L518, L522, L525, L528, L532, L535
- 관심 호출 자리: `exitpolicy.SelectRecoverySnapshot` L502

