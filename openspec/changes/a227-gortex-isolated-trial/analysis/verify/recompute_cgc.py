# Manager 독립 재계산: metrics.py 를 쓰지 않고 정답 · cgc.jsonl 만으로 판정 칸 TP/FN/FP 를 셈
import json, sys, collections, bisect
A = '/home/daniel/a227-gortex/answers/A'
W = '/home/daniel/tossos-work/a227/openspec/changes/a227-gortex-isolated-trial/analysis/measure'
PFX = '/home/daniel/a227-gortex/cgc/snap/TossOS/'
sample = {r['key'] for r in json.load(open(W + '/sample.json'))['rows']}
truth = collections.defaultdict(set); other = collections.defaultdict(set)
for l in open(A + '/edges.jsonl'):
    j = json.loads(l)
    if j['callee'] in sample:
        (truth if j['kind'] == 'static' else other)[j['callee']].add(j['caller'])
byfile = collections.defaultdict(list)
for l in open(A + '/funcs.jsonl'):
    j = json.loads(l); byfile[j['file']].append((j['start'], j['end'], j['key']))
def enclose(f, line):
    best = None
    for s, e, k in byfile.get(f, ()):
        if s <= line <= e and (best is None or e - s < best[0]): best = (e - s, k)
    return best and best[1]
tp = fn = fp = expl = unmapped = 0; fpl = []
seen = set()
for l in open(W + '/cgc.jsonl'):
    j = json.loads(l)
    if j['q'] != 'callers' or j['fn'] not in sample or j['fn'] in seen: continue
    seen.add(j['fn']); got = set()
    for r in j['rows']:
        path, defl, calll = r[2], r[3], r[4]
        if not path.startswith(PFX): unmapped += 1; continue
        f = path[len(PFX):]
        k = enclose(f, calll) if calll and calll > 0 else (enclose(f, defl) if defl else None)
        if k is None: unmapped += 1; continue
        got.add(k)
    T = truth[j['fn']]
    tp += len(got & T); fn += len(T - got)
    for k in got - T:
        if k in other[j['fn']]: expl += 1
        else: fp += 1; fpl.append((j['fn'].rsplit('/',1)[-1], k.rsplit('/',1)[-1]))
print('sample', len(sample), 'queried', len(seen), 'truth', sum(len(truth[k]) for k in sample))
print('tp', tp, 'fn', fn, 'fp', fp, 'explained', expl, 'unmapped_rows', unmapped)
print('recall', tp/(tp+fn), 'precision', tp/(tp+fp))
for x in fpl[:12]: print(' FP', x)
