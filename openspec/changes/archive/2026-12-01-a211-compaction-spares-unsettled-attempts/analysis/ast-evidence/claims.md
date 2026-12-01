# a211 분기 주장의 AST 근거

산출: `go run ./tools/logic-map`(base `26c0603c7`), 이 폴더의 `*.ast.json` 셋. proposal · design 이 함수 분기를 근거로 쓰는 문장은
아래 열거만 인용한다.

| # | 주장 | 근거(ast) |
|---|---|---|
| C1 | `runEngineExitEvidenceCompact` 는 `--apply` 가 아니면 읽기 전용 연결로 집계만 하고 돌아간다 | `cmd-tossctl--runEngineExitEvidenceCompact.ast.json` B8(123) · return 138, 호출 `journal.OpenReadOnly`(125) |
| C2 | `--apply` 는 저널 파일이 없으면 열기 전에 거절한다 | 같은 ast B12(142) · return 143, 호출 `os.Stat`(142) 가 `journal.Open`(145) 보다 앞 |
| C3 | audit 줄은 `j.CompactClosedExitEvidence`(149) **뒤**에만, 그리고 `report.Backup` 이 있을 때만 쓴다 | 같은 ast B15(159) 안의 `audit.Open`(164) · `log.RecordAction`(167). 그 앞에는 audit 호출 0 |
| C4 | audit 쓰기 실패는 정비 결과와 `errors.Join` 으로 합쳐 돌아간다 — 정비는 이미 끝난 뒤다 | 같은 ast B18(171) · return 172, 호출 `errors.Join`(172) |
| C5 | 백업(`VACUUM INTO`)은 집계 뒤 · UPDATE 앞이고, 백업이 실패하면 아무것도 안 바뀐 채 돌아간다 | `journal--Journal.CompactClosedExitEvidence.ast.json` 호출 `j.db.ExecContext`(143) · B3(143) · return 144, `j.emptyClosedExitEvidenceTx`(153) 보다 앞 |
| C6 | VACUUM 실패 · checkpoint 오류 · checkpoint busy 는 커밋 뒤 실패로 각각 돌아간다 | 같은 ast B6(158) · B7(163) · B8(167), return 159 · 164 · 168 |
| C7 | 집계 함수는 질의 하나 · 오류 분기 하나뿐이다 — 술어는 SQL 문자열 안에 있고 Go 분기가 아니다 | `journal--exitEvidenceCompactionPlanQ.ast.json` B1(90) 하나, 호출 `q.QueryRowContext`(82) |

C3 · C4 가 선기록이 필요한 이유다: 지금은 커밋 뒤 VACUUM 중 프로세스가 죽으면 audit 줄이 0 이고, audit 를 못 쓰는 환경에서도 정비가
먼저 끝난다.
