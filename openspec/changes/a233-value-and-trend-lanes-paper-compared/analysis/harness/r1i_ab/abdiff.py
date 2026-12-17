#!/usr/bin/env python3
# a233 r1i 이어 하기 — A/B 산출(A233_AB_KEEP=1 로 남긴 <dir>/old · <dir>/new 순번 폴더)을 갈래별로 셈. 실행: python3 -I abdiff.py <남긴 산출 폴더>
# A/B 산출(old/new 순번 폴더)의 차이를 갈래별로 셈 — 판정 칸(신호 · 원장의 sha 밖) · 거래일 목록(앞쪽 늘어남 · 안쪽 추가) · 출처 기록 · 공시 기록.
import os,json,collections,sys
R=sys.argv[1]; O,N=R+'/old',R+'/new'
def walk(a,b,p,out):
    if isinstance(a,dict) and isinstance(b,dict):
        for k in sorted(set(a)|set(b)):
            if k not in a or k not in b: out.append(p+'.'+k); continue
            walk(a[k],b[k],p+'.'+k,out)
    elif isinstance(a,list) and isinstance(b,list) and len(a)==len(b):
        for x,y in zip(a,b): walk(x,y,p+'[]',out)
    elif a!=b: out.append(p)
acc=collections.Counter(); inp=collections.Counter(); inner=collections.Counter(); front=0; removed=0; sig=0; n=0
for s in sorted(os.listdir(O)):
    if s.startswith('R'): continue
    n+=1
    rel=open(os.path.join(O,s,'REL')).read()
    if open(os.path.join(O,s,'signals.json'),'rb').read()!=open(os.path.join(N,s,'signals.json'),'rb').read(): sig+=1
    a=json.load(open(os.path.join(O,s,'accounts.json'))); b=json.load(open(os.path.join(N,s,'accounts.json')))
    if a!=b:
        out=[]; walk(a,b,'',out); acc[tuple(sorted(set(out)))]+=1
    ia=json.load(open(os.path.join(O,s,'inputs.json'))); ib=json.load(open(os.path.join(N,s,'inputs.json')))
    if ia!=ib:
        out=[]; walk(ia,ib,'',out); inp[tuple(sorted(set(out)))]+=1
    da=(ia.get('day') or {}).get('trading_days') or []; db=(ib.get('day') or {}).get('trading_days') or []
    if da and da!=db:
        add=set(db)-set(da)
        if set(da)-set(db): removed+=1
        i=[d for d in add if d>min(da)]
        if i: inner[(rel,tuple(sorted(i)))]+=1
        if any(d<min(da) for d in add): front+=1
print('stages',n,'signals differ',sig)
print('accounts diff kinds:'); [print(' ',v,k) for k,v in acc.most_common()]
print('inputs diff kinds:'); [print(' ',v,k) for k,v in inp.most_common()]
print('trading_days: front-grown stages',front,'· removed',removed,'· inner additions',dict(inner))
