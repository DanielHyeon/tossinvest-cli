# Manager 가 2026-11-30 08:15:29 KST 에 인라인으로 돌린 cadence 스크립트 원문(전사). 집계만 출력.
# 창: 쉘 시작 08:15:29 · 폴링 루프 40초 · 종료 08:16:18(연결·출력 포함 약 49초).
import sqlite3,os,time,statistics
p='file:'+os.path.expanduser('~/.config/tossctl/journal.db')+'?mode=ro'
cols=None
seen={};chg={}
t0=time.time()
while time.time()-t0<40:
    c=sqlite3.connect(p,uri=True,timeout=2)
    if cols is None:
        cols=[r[1] for r in c.execute("PRAGMA table_info(exit_states)")]
        print('has last_observed_at:', 'last_observed_at' in cols)
    for rid,v in c.execute("SELECT rowid,last_observed_at FROM exit_states WHERE last_observed_at IS NOT NULL"):
        if seen.get(rid)!=v:
            if rid in seen: chg.setdefault(rid,[]).append(v)
            seen[rid]=v
    c.close(); time.sleep(0.25)
from datetime import datetime
def ts(s):
    s=s.replace('Z','+00:00'); return datetime.fromisoformat(s).timestamp()
iv=[]
for rid,vs in chg.items():
    xs=[ts(v) for v in vs]
    iv+= [b-a for a,b in zip(xs,xs[1:])]
print('rows with last_observed_at:',len(seen),' rows updating in 40s:',len(chg))
if iv:
    iv.sort(); print('intervals n=%d min=%.2f p50=%.2f p90=%.2f max=%.2f'%(len(iv),iv[0],statistics.median(iv),iv[int(len(iv)*0.9)],iv[-1]))
print('latest last_observed_at overall:', max(seen.values()) if seen else None)
