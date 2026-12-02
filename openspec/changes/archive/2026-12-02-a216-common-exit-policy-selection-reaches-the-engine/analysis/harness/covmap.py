"""ast.json 분기 → 그 분기 본문 커버리지 블록(분기 좌표 바로 뒤에서 시작하는 첫 블록)을 덮은 시험 이름."""
import json,glob,sys,os,collections
S,astp,src=sys.argv[1],sys.argv[2],sys.argv[3]
ast=json.load(open(astp))
blocks=set(); cov=collections.defaultdict(set)
for p in glob.glob(S+'/*.out'):
    t=os.path.basename(p)[:-4]
    for line in open(p):
        if src+':' not in line: continue
        loc,n,c=line.rsplit(' ',2)
        a,b=loc.split(':',1)[1].split(',')
        k=tuple(map(int,a.split('.'))); blocks.add(k)
        if int(c)>0: cov[k].add(t)
s,e=ast['start']['line'],ast['end']['line']
fb=sorted(k for k in blocks if s<=k[0]<=e)
out={}
for br in ast['branches'] or []:
    pos=(br['at']['line'],br['at']['column'])
    nxt=[k for k in fb if k>pos]
    body=nxt[0] if nxt else None
    out[br['id']]=sorted(cov.get(body,()))
    print(br['id'], pos, body, len(out[br['id']]), out[br['id']][:4])
json.dump(out,open(sys.argv[4],'w'),ensure_ascii=False,indent=1)
