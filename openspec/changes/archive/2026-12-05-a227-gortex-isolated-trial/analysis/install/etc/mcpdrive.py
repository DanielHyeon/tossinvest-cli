#!/usr/bin/env python3
"""a227 MCP 드라이버(표준 라이브러리만, 래퍼 밖에서 python3 -I 로 실행).

sandbox.sh 안의 `gortex mcp`(embedded, stdio)를 자식으로 띄우고 JSON-RPC 를 stdin/stdout 으로 주고받음.
- stdio 는 파이프(close_fds=True → 자식에게 0 1 2 만 넘어감; 래퍼 머리 검사가 다시 확인).
- stderr 는 원문 그대로 <ctl>/stderr.log 에 적고, 「[gortex] indexed」 · 「semantic enrichment」 줄 시각을 timeline 에 적음.
- 요청은 <ctl>/req-<n>.json({"name":…, "arguments":…} 또는 {"method":…, "params":…}) 파일로 받고
  응답을 <ctl>/resp-<n>.json 에 씀. <ctl>/quit 파일이 생기면 stdin 을 닫고 종료를 기다림.
사용: mcpdrive.py <ctl디렉터리> <gortex 인자…>   예: mcpdrive.py $ISO/log/ctl-typecheck mcp
"""
import json, os, subprocess, sys, threading, time

ISO = os.environ.get("A227_ISO", "/home/daniel/a227-gortex")  # gstack v3 P3-9
ctl = sys.argv[1]
gargs = sys.argv[2:]
os.makedirs(ctl, exist_ok=True)
cmd = [ISO + "/etc/sandbox.sh", "/usr/bin/time", "-v", "gortex"] + gargs
t0 = time.time()
tl = open(os.path.join(ctl, "timeline.txt"), "a", buffering=1)
def mark(msg):
    tl.write("%.3f %s\n" % (time.time() - t0, msg))
mark("start " + json.dumps(cmd))
p = subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, close_fds=True)
resp = {}
cond = threading.Condition()

def read_err():
    with open(os.path.join(ctl, "stderr.log"), "ab", buffering=0) as f:
        for line in p.stderr:
            f.write(line)
            s = line.decode("utf-8", "replace")
            if "[gortex] indexed" in s or "semantic enrichment" in s or "MCP server ready" in s or "indexing" in s[:40]:
                mark("stderr " + s.strip()[:300])

def read_out():
    with open(os.path.join(ctl, "stdout-notifications.log"), "ab", buffering=0) as nf:
        for line in p.stdout:
            try:
                m = json.loads(line)
            except ValueError:
                nf.write(b"NONJSON " + line); continue
            if "id" in m and ("result" in m or "error" in m):
                with cond:
                    resp[m["id"]] = m; cond.notify_all()
            else:
                nf.write(line)

threading.Thread(target=read_err, daemon=True).start()
threading.Thread(target=read_out, daemon=True).start()
nid = [0]
def call(method, params, timeout=900):
    nid[0] += 1; i = nid[0]
    p.stdin.write((json.dumps({"jsonrpc": "2.0", "id": i, "method": method, "params": params}) + "\n").encode()); p.stdin.flush()
    end = time.time() + timeout
    with cond:
        while i not in resp:
            left = end - time.time()
            if left <= 0 or p.poll() is not None:
                return {"error": {"message": "a227 driver: no response (timeout or exit)", "returncode": p.poll()}}
            cond.wait(min(left, 1.0))
        return resp.pop(i)

r = call("initialize", {"protocolVersion": "2024-11-05", "capabilities": {}, "clientInfo": {"name": "a227-driver", "version": "0"}})
json.dump(r, open(os.path.join(ctl, "initialize.json"), "w"), ensure_ascii=False, indent=1)
p.stdin.write((json.dumps({"jsonrpc": "2.0", "method": "notifications/initialized"}) + "\n").encode()); p.stdin.flush()
r = call("tools/list", {})
json.dump(r, open(os.path.join(ctl, "tools-list.json"), "w"), ensure_ascii=False, indent=1)
mark("tools/list done")
done = set()
while True:
    if p.poll() is not None:
        mark("child exited early rc=%s" % p.returncode); break
    if os.path.exists(os.path.join(ctl, "quit")):
        break
    reqs = sorted(f for f in os.listdir(ctl) if f.startswith("req-") and f.endswith(".json") and f not in done)
    if not reqs:
        time.sleep(0.5); continue
    for f in reqs:
        done.add(f)
        try:
            q = json.load(open(os.path.join(ctl, f)))
        except ValueError as e:
            q = None; out = {"error": {"message": "bad request file: %s" % e}}
        if q is not None:
            ts = time.time()
            if "method" in q:
                out = call(q["method"], q.get("params", {}))
            else:
                out = call("tools/call", {"name": q["name"], "arguments": q.get("arguments", {})})
            out["_a227_elapsed_s"] = round(time.time() - ts, 3)
        tmp = os.path.join(ctl, "." + f.replace("req-", "resp-"))
        json.dump(out, open(tmp, "w"), ensure_ascii=False)
        os.rename(tmp, os.path.join(ctl, f.replace("req-", "resp-")))
mark("quit requested")
try:
    p.stdin.close()
except OSError:
    pass
try:
    rc = p.wait(timeout=180)
except subprocess.TimeoutExpired:
    p.terminate(); rc = p.wait(timeout=30); mark("terminated")
time.sleep(1)
mark("exit rc=%s" % rc)
