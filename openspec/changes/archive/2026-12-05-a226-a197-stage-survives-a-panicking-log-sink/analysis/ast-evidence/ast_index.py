# AST 산출물(*.ast.json, tools/logic-map — base c7fec3694)에서 분기 · 반환 · defer · 관심 호출 자리를 줄 번호로 열거함(손 읽기 아님 — census.md 의 분기 근거).
# a225 analysis/ast-evidence-r2/ast_index.py 와 같은 모양에 defer 열거를 더하고 WATCH 를 로그 쓰기 · recover 처리기 호출 자리로 바꿈.
# 실행: 이 디렉터리에서 python3 ast_index.py > INDEX.md
import json, glob
WATCH = ("recover", "externalBuyLog", "Warn", "Event", "givebackFailed", "recordExternalBuyCritical", "recordEpisodeCritical",
         "episodeLatched", "recordExternalBuyUncleared", "parkExternalBuyCancel", "handleExternalBuy", "runExternalBuyStage",
         "runSellableStage", "flushUnblockNotices", "writeExitOrder", "flushClearCancelFailures", "followExitFills", "Record",
         "ObserveOnce", "reportCycle", "cycleComplete", "Sleep", "readExternalBuyRows", "pickExternalBuyTarget", "engineOrderParkedOn",
         "IssueReduction", "Cancel", "Positions", "recordGivebackMarks", "endExitOrderCycle", "flushStrategyProtectionAlerts",
         "settleUnobserved", "logUnobserved", "noteQuoteCurrency", "givebackMarksHandle", "OpenGivebackMarks")
print("# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)\n")
for f in sorted(glob.glob("*.ast.json")):
    d = json.load(open(f))
    print(f"## {d['package']}.{d.get('receiver','') + '.' if d.get('receiver') else ''}{d['function']} — `{d['file']}` L{d['start']['line']}-{d['end']['line']}, source_sha256 `{d['source_sha256'][:16]}…`\n")
    print("- 분기: " + (", ".join(f"{b['id']} {b['kind']} L{b['at']['line']}" for b in (d['branches'] or [])) or "없음"))
    print("- 반환: " + (", ".join(f"L{r['at']['line']}" for r in (d['returns'] or [])) or "없음"))
    print("- defer: " + (", ".join(f"L{x['at']['line']}" for x in (d.get('defers') or [])) or "없음"))
    hits = [c for c in (d['calls'] or []) if c.get('text', '').split('.')[-1] in WATCH]
    if hits:
        print("- 관심 호출 자리: " + ", ".join(f"`{c['text']}` L{c['at']['line']}" for c in hits))
    print()
