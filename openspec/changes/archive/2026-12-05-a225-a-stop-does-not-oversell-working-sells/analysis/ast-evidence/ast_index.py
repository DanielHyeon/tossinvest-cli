# AST 산출물(*.ast.json)에서 분기 · 반환 · 관심 호출 자리를 줄 번호로 열거함(손 읽기 아님 — evidence.md 의 분기 근거).
# a223 ast_index.py 에서 WATCH 만 손절 무장 · 제출 · 게이트웨이 허용 경로의 호출 자리로 바꿈. 실행: 이 디렉터리에서 python3 ast_index.py > INDEX.md
import json, glob
WATCH = ("LiveOrdersForSymbol", "UnsettledOnSymbol", "unsettledFor", "ConfirmedCancelOf", "onlyEngineCancelsInFlight",
         "clearTargets", "clearTheSymbol", "isFullExit", "isProtective", "applyFloor", "ConfirmedFloor", "ConfirmedFloorQuantity",
         "IssueReduction", "Place", "Cancel", "release", "ReleaseClearedExitProposal", "RecordExitJudgementResult",
         "ExecutableProposal", "alertProposalRefused", "noteDelay", "checkSymbolFree", "PendingAttempts", "attemptTargets",
         "UnresolvedAttempts", "cancelRefusalLatch", "classifyRefusalCode", "ClassifyBrokerRefusal", "ClassifyHTTPMutation",
         "statusOf", "ResolvePending", "localOpenSells", "EntryAllowed", "Permanent", "SellableQuantity")
print("# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)\n")
for f in sorted(glob.glob("*.ast.json")):
    d = json.load(open(f))
    print(f"## {d['package']}.{d.get('receiver','') + '.' if d.get('receiver') else ''}{d['function']} — `{d['file']}` L{d['start']['line']}-{d['end']['line']}, source_sha256 `{d['source_sha256'][:16]}…`\n")
    print("- 분기: " + (", ".join(f"{b['id']} {b['kind']} L{b['at']['line']}" for b in (d['branches'] or [])) or "없음"))
    print("- 반환: " + (", ".join(f"L{r['at']['line']}" for r in (d['returns'] or [])) or "없음"))
    hits = [c for c in (d['calls'] or []) if c.get('text','').split('.')[-1] in WATCH]
    if hits:
        print("- 관심 호출 자리: " + ", ".join(f"`{c['text']}` L{c['at']['line']}" for c in hits))
    print()
