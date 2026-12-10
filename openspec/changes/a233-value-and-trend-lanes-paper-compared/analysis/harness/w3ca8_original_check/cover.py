#!/usr/bin/env python3
"""조건 ⑶ 보강 — 사업보고서 표지의 기수가 감사의견 표의 가장 큰 기수(c)와 같은지. 출력은 익명."""
import json, os, re, subprocess, sys, time, datetime, html
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "w3ca8_premeasure"))  # 시제품의 읽기 함수를 다시 씀(경로는 유도)
from proto import SRC, strip, key, cur_a8
S = os.path.expanduser("~/.local/share/tossos-a233-w3cd/"); D = S + "a8-originals/"
multi = [l.split("\t")[0] for l in open(S + "w3ca8-premeasure-multi-term.tsv", encoding="utf-8").read().splitlines()[1:]]
last = {}
for line in open(SRC, encoding="utf-8"):
    d = json.loads(line); last[d["corp"]] = d
log = open(D + "fetch-log.jsonl", "a", encoding="utf-8")
for a in sys.argv[1:]:
    i = int(a); d = last[multi[i]]; fid = d["audit"]["filing_id"]
    t = open(D + f"{i:02d}-main.html", encoding="utf-8", errors="replace").read()
    nodes = re.findall(r"\['text'\]\s*=\s*\"([^\"]*)\";.*?\['rcpNo'\]\s*=\s*\"(\d+)\";.*?\['dcmNo'\]\s*=\s*\"(\d+)\";.*?\['eleId'\]\s*=\s*\"(\d+)\";.*?\['offset'\]\s*=\s*\"(\d+)\";.*?\['length'\]\s*=\s*\"(\d+)\";.*?\['dtd'\]\s*=\s*\"([^\"]*)\";", t, re.S)
    n = next(x for x in nodes if strip(x[0]) == '사업보고서'); dst = D + f"{i:02d}-cover.html"
    v = f"https://dart.fss.or.kr/report/viewer.do?rcpNo={n[1]}&dcmNo={n[2]}&eleId={n[3]}&offset={n[4]}&length={n[5]}&dtd={n[6]}"
    if not os.path.exists(dst):  # 이미 받은 원문은 다시 받지 않음
        r = subprocess.run(["curl", "-sS", "--max-time", "40", "-A", "Mozilla/5.0 (X11; Linux x86_64) research-reader", "-o", dst, "-w", "%{http_code} %{size_download}", v], capture_output=True, text=True)
        os.chmod(dst, 0o600)
        log.write(json.dumps({"n": i, "corp": multi[i], "filing_id": fid, "url": v, "at": datetime.datetime.now().astimezone().isoformat(timespec="seconds"), "status": r.stdout.strip()}) + "\n")
        time.sleep(1.5)
    txt = strip(html.unescape(re.sub(r"<[^>]+>", " ", open(dst, encoding="utf-8", errors="replace").read())))
    m = re.search(r"\(제(\d+)기\)", txt); y = re.search(r"사업연도(\d{4})년(\d{2})월(\d{2})일부터(\d{4})년(\d{2})월(\d{2})일까지", txt)
    rows = d["audit"]["rows"]; top = max(key(r["period"]) for r in rows if cur_a8(r["period"]))
    print(f"#{i}: 표지 노드 「{strip(n[0])[:12]}」 · 표지 기수 == 감사의견 표의 가장 큰 기수(c): {bool(m) and int(m.group(1)) == top[1]} · 표지 사업연도 끝 == 수집 결산일: {bool(y) and (y.group(4)+y.group(5)+y.group(6)) == re.sub(r'[^0-9]', '', str(d['audit']['settlement_date']))[:8]} · 결산일 꼴 {re.sub(r'[0-9]', 'N', str(d['audit']['settlement_date']))!r} · 표지 사업연도 끝 연도 2025: {bool(y) and y.group(4) == '2025'} (표지에서 읽힘: 기수 {bool(m)} · 사업연도 {bool(y)})")
