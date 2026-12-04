# AST 산출물(*.ast.json)에서 분기 · 반환 · 관심 호출 자리를 줄 번호로 열거함(손 읽기 아님 — 이 표가 evidence.md 의 분기 근거).
import json, glob
WATCH = ("Prices", "adaptPrices", "parseDecimal", "observe", "quoteUsable", "judge", "adoptionCurrency", "EqualFold",
         "IsNaN", "IsInf", "decimalOf", "Query", "workingSet", "noteUnobservedCause", "get", "ParseFloat",
         "NewEvidenceInvalidError", "judgeLadder", "judgeRatchet", "alertRefused")
print("# AST 색인 (tools/logic-map 산출물에서 생성 — ast_index.py)\n")
for f in sorted(glob.glob("*.ast.json")):
    d = json.load(open(f))
    print(f"## {d['package']}.{d.get('receiver','') + '.' if d.get('receiver') else ''}{d['function']} — `{d['file']}` L{d['start']['line']}-{d['end']['line']}, source_sha256 `{d['source_sha256'][:16]}…`\n")
    print("- 분기: " + (", ".join(f"{b['id']} {b['kind']} L{b['at']['line']}" for b in d['branches']) or "없음"))
    print("- 반환: " + (", ".join(f"L{r['at']['line']}" for r in d['returns']) or "없음"))
    hits = [c for c in d['calls'] if c['text'].split('.')[-1] in WATCH]
    if hits:
        print("- 관심 호출 자리: " + ", ".join(f"`{c['text']}` L{c['at']['line']}" for c in hits))
    print()
