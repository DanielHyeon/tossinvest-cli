# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)

## engine.ExitObserver.applyFloor — `internal/app/engine/exitloop.go` L1853-1905, source_sha256 `6d6d35fe1d9f80d1…`

- 분기: B1 if L1854, B2 if L1858, B3 if L1867, B4 if L1871, B5 if L1874, B6 if L1878, B7 if L1881
- 반환: L1855, L1865, L1868, L1872, L1875, L1879, L1886, L1904
- 관심 호출 자리: `o.opts.Floor.ConfirmedFloor` L1857

## engine.ExitObserver.clearTheSymbol — `internal/app/engine/exitloop.go` L1738-1840, source_sha256 `6d6d35fe1d9f80d1…`

- 분기: B1 if L1741, B2 if L1745, B3 if L1748, B4 range L1754, B5 if L1760, B6 if L1767, B7 if L1768, B8 if L1773, B9 if L1778, B10 if L1796, B11 if L1812, B12 if L1818, B13 if L1823, B14 if L1826, B15 if L1827, B16 if L1832, B17 if L1835
- 반환: L1742, L1746, L1751, L1824, L1829, L1833, L1836, L1839
- 관심 호출 자리: `o.opts.Journal.LiveOrdersForSymbol` L1739, `o.opts.Submit.UnsettledOnSymbol` L1744, `onlyEngineCancelsInFlight` L1751, `clearTargets` L1751, `o.opts.Journal.ConfirmedCancelOf` L1759, `IssueReduction` L1786, `o.opts.Submit.Cancel` L1801, `o.opts.Journal.ReleaseClearedExitProposal` L1831

## engine.ExitObserver.record — `internal/app/engine/exitloop.go` L1391-1534, source_sha256 `6d6d35fe1d9f80d1…`

- 분기: B1 if L1394, B2 if L1417, B3 if L1418, B4 else L1420, B5 if L1441, B6 else L1446, B7 if L1446, B8 if L1447, B9 else L1469, B10 if L1471, B11 if L1475, B12 if L1478, B13 else L1485, B14 if L1493, B15 if L1495, B16 if L1507, B17 if L1508, B18 if L1514, B19 if L1527
- 반환: L1395, L1476, L1512, L1525, L1528, L1532
- 관심 호출 자리: `snapshot.ExecutableProposal` L1397, `isFullExit` L1446, `isProtective` L1447, `isProtective` L1471, `o.clearTheSymbol` L1474, `o.noteDelay` L1481, `o.opts.Journal.RecordExitJudgementResult` L1506

## engine.ExitObserver.submit — `internal/app/engine/exitloop.go` L1574-1700, source_sha256 `6d6d35fe1d9f80d1…`

- 분기: B1 if L1579, B2 if L1586, B3 if L1608, B4 if L1619, B5 if L1625, B6 if L1632, B7 if L1641, B8 switch L1646, B9 case L1647, B10 case L1657, B11 if L1662, B12 case L1667, B13 case L1672, B14 if L1676, B15 case L1682, B16 if L1684, B17 if L1689, B18 if L1693
- 반환: L1583, L1593, L1612, L1621, L1629, L1656, L1666, L1671, L1680, L1698
- 관심 호출 자리: `o.applyFloor` L1578, `isProtective` L1578, `o.release` L1591, `o.opts.Issuer.IssueReduction` L1596, `o.alertProposalRefused` L1609, `o.release` L1610, `o.release` L1627, `isProtective` L1632, `o.opts.Submit.Place` L1635, `isProtective` L1641, `o.noteDelay` L1668, `o.release` L1669, `o.alertProposalRefused` L1687, `o.release` L1696

## engine.clearTargets — `internal/app/engine/exit_held_proposal.go` L90-98, source_sha256 `bc7a564eb8b1e5ea…`

- 분기: B1 range L92, B2 if L93
- 반환: L97

## engine.isFullExit — `internal/app/engine/exitloop.go` L1545-1548, source_sha256 `6d6d35fe1d9f80d1…`

- 분기: 없음
- 반환: L1546

## engine.isProtective — `internal/app/engine/exitloop.go` L1554-1556, source_sha256 `6d6d35fe1d9f80d1…`

- 분기: 없음
- 반환: L1555

## engine.reconcileFloor.ConfirmedFloor — `internal/app/engine/exitwiring.go` L192-258, source_sha256 `54b2313c09c44479…`

- 분기: B1 if L194, B2 if L197, B3 if L207, B4 if L209, B5 range L212, B6 if L213, B7 if L220, B8 if L231, B9 if L233, B10 if L244, B11 if L254
- 반환: L195, L200, L210, L225, L227, L234, L237, L239, L245, L255, L257
- 관심 호출 자리: `f.tracker.EntryAllowed` L197, `f.tracker.Permanent` L197, `f.official.SellableQuantity` L232, `f.localOpenSells` L243, `riskcalc.ConfirmedFloorQuantity` L247

## execgw.Gateway.UnsettledOnSymbol — `internal/execgw/a094_shared_judgements.go` L21-26, source_sha256 `ccc2c9efa6c13ad9…`

- 분기: 없음
- 반환: L22
- 관심 호출 자리: `g.unsettledFor` L22

## execgw.Gateway.checkSymbolFree — `internal/execgw/gateway.go` L802-838, source_sha256 `c304e32a62e42759…`

- 분기: B1 if L805, B2 if L808, B3 if L814, B4 if L818, B5 range L821, B6 if L823, B7 if L826, B8 if L832, B9 else L834, B10 if L834
- 반환: L806, L810, L815, L819, L824, L827, L833, L835, L837
- 관심 호출 자리: `g.unsettledFor` L804, `g.journal.UnresolvedAttempts` L817, `g.attemptTargets` L822, `g.cancelRefusalLatch` L832

## execgw.Gateway.unsettledFor — `internal/execgw/a094_shared_judgements.go` L30-46, source_sha256 `ccc2c9efa6c13ad9…`

- 분기: B1 if L32, B2 range L36, B3 if L38, B4 if L41
- 반환: L33, L39, L45
- 관심 호출 자리: `g.journal.PendingAttempts` L31, `g.attemptTargets` L37

## execgw.classifyMutation — `internal/execgw/classify.go` L21-99, source_sha256 `020dba811b666e94…`

- 분기: B1 if L22, B2 if L32, B3 switch L44, B4 case L45, B5 case L52, B6 if L66, B7 if L69, B8 if L84, B9 if L87, B10 else L89
- 반환: L23, L33, L46, L53, L74, L93, L98
- 관심 호출 자리: `classifyRefusalCode` L44, `ClassifyBrokerRefusal` L66, `statusOf` L84, `journal.ClassifyHTTPMutation` L85, `journal.ClassifyHTTPMutation` L96

## execgw.classifyRefusalCode — `internal/execgw/refusal_code.go` L53-78, source_sha256 `4e885e54a90205d2…`

- 분기: B1 if L55, B2 if L59, B3 if L63, B4 if L67, B5 if L70, B6 if L74
- 반환: L56, L60, L64, L71, L75, L77

## exitpolicy.EvaluateLadder — `internal/exitpolicy/ladder.go` L307-481, source_sha256 `ee9c91aa8a5d8f51…`

- 분기: B1 if L308, B2 if L311, B3 if L318, B4 if L321, B5 if L325, B6 if L330, B7 if L334, B8 if L338, B9 if L342, B10 if L345, B11 if L348, B12 if L355, B13 range L374, B14 if L376, B15 if L379, B16 if L386, B17 if L388, B18 if L392, B19 if L394, B20 if L404, B21 if L408, B22 if L420, B23 if L427, B24 if L436, B25 if L439, B26 if L441, B27 if L453, B28 switch L457, B29 case L458, B30 case L461, B31 case L466, B32 if L475
- 반환: L309, L314, L319, L322, L326, L331, L335, L339, L343, L346, L349, L377, L389, L395, L405, L409, L430, L437, L443, L448, L454, L469, L480

## exitpolicy.EvaluateRatchet — `internal/exitpolicy/ratchet.go` L335-453, source_sha256 `9aaa342d5ff8f142…`

- 분기: B1 if L337, B2 if L340, B3 if L344, B4 if L348, B5 if L352, B6 if L356, B7 if L360, B8 if L364, B9 if L371, B10 if L378, B11 if L394, B12 if L400, B13 if L405, B14 if L409, B15 if L419, B16 if L422, B17 if L423, B18 if L438, B19 switch L439, B20 case L440, B21 case L442, B22 case L444
- 반환: L341, L345, L349, L353, L357, L361, L365, L379, L406, L410, L420, L425, L433, L452

## journal.ApplyExitFill — `internal/journal/apply_hook.go` L976-1046, source_sha256 `7673c93c0d021fe3…`

- 분기: B1 if L978, B2 if L981, B3 if L988, B4 if L993, B5 if L997, B6 if L1000, B7 if L1004, B8 else L1007, B9 if L1007, B10 if L1008, B11 if L1014, B12 if L1016, B13 if L1019, B14 if L1028, B15 if L1029, B16 if L1041
- 반환: L979, L984, L991, L994, L1001, L1005, L1009, L1017, L1024, L1030, L1045
- 관심 호출 자리: `tx.ResolvePending` L1016

## risk.evaluateReduction — `internal/risk/chain.go` L227-247, source_sha256 `43b2ef76b276cc56…`

- 분기: B1 if L229, B2 if L232, B3 if L237, B4 if L241
- 반환: L230, L233, L238, L242, L246

