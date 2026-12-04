# AST 산출물(*.ast.json)에서 분기 · 반환 · 관심 호출 자리를 줄 번호로 열거함(손 읽기 아님 — 이 표가 evidence.md 의 분기 근거).
# a220 의 같은 이름 스크립트를 a221 관심 호출 목록으로 바꾼 것. 실행: 이 폴더에서 python3 ast_index.py > INDEX.md
import json, glob
WATCH = ("clearTheSymbol", "ReleaseClearedExitProposal", "releaseExitProposal", "exitIntentAttemptsQ", "LiveOrdersForSymbol",
         "UnsettledOnSymbol", "ConfirmedCancelOf", "Cancel", "IssueReduction", "noteClearCancelConfirmed", "noteDelay",
         "noteClearFailure", "clearDelay", "endClearStreak", "RecordExitJudgementResult", "submit", "isProtective",
         "isFullExit", "ExecutableProposal", "judge", "judgeRatchet", "judgeLadder", "record", "workingSet",
         "trailingFloorMustYield", "dropBreachedAdmittedFloor", "raiseTrailingFloor", "requiresFullJudgement",
         "refreshObservation", "EvaluateRatchetSnapshot", "EvaluateLadderSnapshot", "SelectRecoverySnapshot",
         "quarantineExitSnapshotTx", "armExitProposalTx", "clearExitProposalTx", "allows", "endExitOrderCycle",
         "intentOrdersAwaitingCloseQ", "ResolvePending", "MoveTakenRatioTotal", "TakenAfterFill", "appendExitEventFromHook", "RecordFill", "onlyEngineCancelsInFlight", "clearTargets", "Commit")
print("# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)\n")
for f in sorted(glob.glob("*.ast.json")):
    d = json.load(open(f))
    recv = d['receiver'] + '.' if d.get('receiver') else ''
    print(f"## {d['package']}.{recv}{d['function']} — `{d['file']}` L{d['start']['line']}-{d['end']['line']}, source_sha256 `{d['source_sha256'][:16]}…`\n")
    print("- 분기: " + (", ".join(f"{b['id']} {b['kind']} L{b['at']['line']}" for b in (d['branches'] or [])) or "없음"))
    print("- 반환: " + (", ".join(f"L{r['at']['line']}" for r in (d['returns'] or [])) or "없음"))
    hits = [c for c in (d['calls'] or []) if c['text'].split('.')[-1] in WATCH]
    if hits:
        print("- 관심 호출 자리: " + ", ".join(f"`{c['text']}` L{c['at']['line']}" for c in hits))
    print()
