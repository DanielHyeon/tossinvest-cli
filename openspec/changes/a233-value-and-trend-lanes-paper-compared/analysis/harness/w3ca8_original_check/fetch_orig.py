#!/usr/bin/env python3
"""D10 101 조건 ⑶ — 공개 공시 열람 화면에서 사업보고서의 감사의견 절 원문을 받아 저장소 밖에 둠(키 없음 · 조회 전용).
사용: python3 -I fetch_orig.py <41곳 표의 줄 번호> …   출력에는 식별자를 내지 않음."""
import json, os, re, subprocess, sys, time, datetime
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "w3ca8_premeasure"))  # 시제품의 읽기 함수를 다시 씀(경로는 유도)
from proto import SRC
S = os.path.expanduser("~/.local/share/tossos-a233-w3cd/"); D = S + "a8-originals/"
os.makedirs(D, mode=0o700, exist_ok=True)
multi = [l.split("\t")[0] for l in open(S + "w3ca8-premeasure-multi-term.tsv", encoding="utf-8").read().splitlines()[1:]]
last = {}
for line in open(SRC, encoding="utf-8"):
    d = json.loads(line); last[d["corp"]] = d
UA = "Mozilla/5.0 (X11; Linux x86_64) research-reader"
def get(url, dst):
    r = subprocess.run(["curl", "-sS", "--max-time", "40", "-A", UA, "-o", dst, "-w", "%{http_code} %{size_download}", url], capture_output=True, text=True)
    os.chmod(dst, 0o600) if os.path.exists(dst) else None
    return r.stdout.strip(), r.stderr.strip()[:120]
log = open(D + "fetch-log.jsonl", "a", encoding="utf-8"); os.chmod(D + "fetch-log.jsonl", 0o600)
for a in sys.argv[1:]:
    i = int(a); corp = multi[i]; fid = last[corp]["audit"]["filing_id"]
    main = D + f"{i:02d}-main.html"
    u = "https://dart.fss.or.kr/dsaf001/main.do?rcpNo=" + fid
    if os.path.exists(main) and os.path.exists(D + f"{i:02d}-sec0.html"):
        print(f"#{i} 이미 받음 — 다시 받지 않음"); continue
    st, err = get(u, main)
    log.write(json.dumps({"n": i, "corp": corp, "filing_id": fid, "url": u, "at": datetime.datetime.now().astimezone().isoformat(timespec="seconds"), "status": st}) + "\n")
    print(f"#{i} main: {st} {err}")
    if not st.startswith("200"): continue
    t = open(main, encoding="utf-8", errors="replace").read()
    # 목차 노드: node['text'] · ['dcmNo'] · ['eleId'] · ['offset'] · ['length'] · ['dtd']
    nodes = re.findall(r"\['text'\]\s*=\s*\"([^\"]*)\";.*?\['rcpNo'\]\s*=\s*\"(\d+)\";.*?\['dcmNo'\]\s*=\s*\"(\d+)\";.*?\['eleId'\]\s*=\s*\"(\d+)\";.*?\['offset'\]\s*=\s*\"(\d+)\";.*?\['length'\]\s*=\s*\"(\d+)\";.*?\['dtd'\]\s*=\s*\"([^\"]*)\";", t, re.S)
    hit = [n for n in nodes if "감사의견" in n[0]]
    print(f"   목차 노드 {len(nodes)} · 「감사의견」 든 노드 {len(hit)}: {[n[0] for n in hit]}")
    for j, n in enumerate(hit):
        v = f"https://dart.fss.or.kr/report/viewer.do?rcpNo={n[1]}&dcmNo={n[2]}&eleId={n[3]}&offset={n[4]}&length={n[5]}&dtd={n[6]}"
        time.sleep(1.5)
        st2, err2 = get(v, D + f"{i:02d}-sec{j}.html")
        log.write(json.dumps({"n": i, "corp": corp, "filing_id": fid, "url": v, "at": datetime.datetime.now().astimezone().isoformat(timespec="seconds"), "status": st2}) + "\n")
        print(f"   sec{j}: {st2} {err2}")
    time.sleep(1.5)
