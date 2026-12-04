# a222 시세 응답 통화 모양 집계 — 저장소 추적 파일 전수에서 "lastPrice" 를 담은 가장 가까운 JSON 객체를 잘라 통화 · 심볼 모양을 셈.
# 입력: git ls-files(인자로 받은 저장소 루트). 출력: 파일별 행 + 합계. 네트워크 · 운영 파일 접근 없음.
import subprocess, sys, re, collections
root = sys.argv[1]
files = subprocess.run(["git", "-C", root, "ls-files", "-z"], capture_output=True, check=True).stdout.split(b"\0")
# Go 문자열 안의 \" 이스케이프도 같이 잡도록 따옴표 앞 역슬래시를 허용함
Q = r'\\?"'
key_last = re.compile(Q + r'lastPrice' + Q + r'\s*:\s*' + Q + r'([^"\\]*)' + Q)
key_cur = re.compile(Q + r'currency' + Q + r'\s*:\s*(null|' + Q + r'([^"\\]*)' + Q + r')')
key_sym = re.compile(Q + r'symbol' + Q + r'\s*:\s*' + Q + r'([^"\\]*)' + Q)
rows = []
for f in files:
    if not f: continue
    p = f.decode()
    if p.startswith("openspec/changes/archive/") and p.endswith(".patch"):
        continue  # 리뷰 diff 사본은 원본 시험과 중복이라 뺌
    try:
        text = open(f"{root}/{p}", encoding="utf-8").read()
    except Exception:
        continue
    if "lastPrice" not in text: continue
    for m in key_last.finditer(text):
        # 가장 가까운 여는 { 와 닫는 } 로 객체 범위를 잡음(중첩 없는 PriceResponse 모양 가정 — 넘치면 표시)
        s = text.rfind("{", 0, m.start()); e = text.find("}", m.end())
        obj = text[s:e+1] if s >= 0 and e >= 0 else ""
        cm = key_cur.search(obj); sm = key_sym.search(obj)
        if cm is None: cur = "<키 없음>"
        elif cm.group(1) == "null": cur = "<null>"
        else: cur = cm.group(2) if cm.group(2) != "" else "<빈 문자열>"
        sym = sm.group(1) if sm else "<심볼 없음>"
        kind = "KR형" if re.fullmatch(r"[0-9A-Z][0-9A-Z]{5}", sym) and any(c.isdigit() for c in sym) else ("US형" if re.fullmatch(r"[A-Z][A-Z.\-]{0,9}", sym) else "기타")
        line = text.count("\n", 0, m.start()) + 1
        # 응답이 어느 끝점의 것인지: Go 시험은 앞 1500 자 안의 가장 가까운 "/api/v1/…" 경로, 없으면 apiPrice 해독 · strictQuotePriceRow
        # 조립 표지로 /prices 로 봄. openapi.latest.json 은 앞쪽 가장 가까운 경로 키("/api/v1/…": {)를 씀(예시는 그 경로 아래에 있음).
        window = text[max(0, m.start() - 1500):m.start()]
        paths = re.findall(r'"?(/api/v1/[a-z\-]+)', window)
        if p.endswith(".json"):
            keys = re.findall(r'\n    "(/api/v1/[^"]+)": \{', text[:m.start()])
            endpoint = keys[-1] if keys else "?"
        elif paths:
            endpoint = paths[-1]
        elif "[]apiPrice" in text[m.start():m.start() + 1500] or "strictQuotePriceRow" in text[max(0, m.start() - 200):m.end() + 50]:
            endpoint = "/api/v1/prices(직접 해독)"
        else:
            endpoint = "?"
        rows.append((p, line, sym, kind, cur, m.group(1), endpoint))
by = collections.Counter((r[3], r[4]) for r in rows)
for r in rows: print(f"{r[0]}:{r[1]}\tendpoint={r[6]}\tsymbol={r[2]}\t{r[3]}\tcurrency={r[4]}\tlastPrice={r[5]}")
pr = [r for r in rows if r[6].startswith("/api/v1/prices")]
print("\n# /api/v1/prices 응답 행만(심볼 모양, 통화)")
for k, v in sorted(collections.Counter((r[3], r[4]) for r in pr).items()): print(f"{k[0]}\t{k[1]}\t{v}")
print(f"/prices 행 {len(pr)}, 파일 {len(set(r[0] for r in pr))}")
print("\n# 끝점별 행 수")
for k, v in sorted(collections.Counter(r[6] for r in rows).items()): print(f"{k}\t{v}")
print("\n# 합계(심볼 모양, 통화)")
for k, v in sorted(by.items()): print(f"{k[0]}\t{k[1]}\t{v}")
print(f"총 {len(rows)} 객체, 파일 {len(set(r[0] for r in rows))}")
mism = [r for r in rows if (r[3]=="KR형" and r[4]=="USD") or (r[3]=="US형" and r[4]=="KRW")]
print(f"심볼 모양과 통화가 어긋난 객체: {len(mism)}")
for r in mism: print("  ", r)
