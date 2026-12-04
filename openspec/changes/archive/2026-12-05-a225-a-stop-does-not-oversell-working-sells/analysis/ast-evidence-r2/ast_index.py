# AST 산출물(*.ast.json)에서 분기 · 반환 · 관심 호출 자리를 줄 번호로 열거함(손 읽기 아님 — evidence.md 의 분기 근거).
# r2: ../ast-evidence/ast_index.py 와 같고 WATCH 만 원장 밖 매도 경로(a197 미체결 판독 · 대사 비교 · 확정 하한)의 호출 자리로 바꿈. 실행: 이 디렉터리에서 python3 ast_index.py > INDEX.md
import json, glob
WATCH = ("OrdersPageRaw", "noteExternalBuyBlock", "runExternalBuyStage", "handleExternalBuy", "readExternalBuyRows",
         "parseExternalBuyRow", "pickExternalBuyTarget", "externalBuyOpens", "isProtective", "Cancel", "IssueReduction",
         "Holdings", "SellableQuantity", "localOpenSells", "LiveOrdersForSymbol", "ConfirmedFloorQuantity", "MinDecimal",
         "SubDecimal", "MaxDecimal", "Compare", "BlocksEntry", "Observe", "IngestExternalPositions", "ConvergeQuantities",
         "stabilise", "EntryAllowed", "Permanent", "exitSideFloor", "OfficialOrders", "Floor", "get", "getJSON")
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
