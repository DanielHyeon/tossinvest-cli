# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)

## engine.ExitObserver.workingSet — `internal/app/engine/exitloop.go` L620-780, source_sha256 `4d7dd7832ada25a3…`

- 분기: B1 if L622, B2 if L626, B3 range L630, B4 range L635, B5 if L636, B6 if L639, B7 if L653, B8 if L656, B9 if L659, B10 if L662, B11 if L663, B12 if L668, B13 if L672, B14 if L679, B15 if L681, B16 if L682, B17 if L687, B18 if L698, B19 if L701, B20 if L702, B21 if L712, B22 else L717, B23 if L713, B24 if L717, B25 else L721, B26 if L721, B27 if L745, B28 if L748, B29 if L749, B30 if L763, B31 if L764
- 반환: L623, L627, L779
- 관심 호출 자리: `o.opts.Journal.QuarantineExitSnapshot` L699, `o.announceQuarantine` L709, `o.opts.Journal.ActiveExitSnapshotQuarantine` L712, `q.NeedsReJudgement` L717, `o.opts.Journal.QuarantineExitSnapshot` L746, `o.announceQuarantine` L756

## journal.ExitSnapshotQuarantine.NeedsReJudgement — `internal/journal/exit_snapshot.go` L783-786, source_sha256 `54122a55c1258c1e…`

- 분기: 없음(0)
- 반환: L784

## journal.activeExitSnapshotQuarantineTx — `internal/journal/exit_snapshot.go` L826-841, source_sha256 `54122a55c1258c1e…`

- 분기: B1 if L834
- 반환: L835, L840

