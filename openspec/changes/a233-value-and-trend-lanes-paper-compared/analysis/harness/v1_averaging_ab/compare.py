# compare.py 는 V1 물타기 ATR 전환(사람 결정 D10 77 · 78) 전후 A/B 비교임. run.py 가 부름.
# 입력: before · after 사본에서 기존 시험 전부를 돌려 얻은 tsv 둘(ab_capture.go.txt 형식).
# ACC 열쇠 = (그날 입력 · 국면 · sigs 지문, 계좌 id, 신호 전 계좌 JSON) → (신호 뒤 계좌 JSON, 새 사건, 보유 종목 정보).
# 두 판 모두에 있는 열쇠는 같은 입력 · 같은 전 상태라 규칙 차이만 봄. 한쪽에만 있는 열쇠는 앞선 날의 물타기 차이로 전 상태가 갈린 2차 효과.
import json, sys
from fractions import Fraction


RAW = {}


def load(p):
    d, n = {}, 0
    for line in open(p, encoding='utf-8'):
        kind, h, k, after, ev, info = line.rstrip('\n').split('\t')
        n += 1
        r = RAW.setdefault(p, {})
        acc = k.split('|', 1)[0]
        r[acc] = r.get(acc, 0) + sum(1 for o in json.loads(after).get('orders') or [] if o.get('averaging_tranche'))
        key = h + '|' + k
        val = (after, ev, info)
        if key in d and d[key] != val:
            sys.exit('nondeterministic ACC for one key: ' + key[:80])
        d[key] = val
    return d, n


def acc_id(key):
    return key.split('|', 2)[1]


def avg_orders(after):
    return {o['symbol']: o for o in json.loads(after).get('orders') or [] if o.get('averaging_tranche')}


def rest(after, ev):
    a = json.loads(after)
    orders = [o for o in a.get('orders') or [] if not o.get('averaging_tranche')]
    events = [e for e in json.loads(ev) or [] if not e['kind'].startswith('averaging_')]
    return json.dumps([orders, a.get('positions'), a.get('cash'), a.get('stops'), a.get('hold_counts'), events], sort_keys=True)


def avg_events(ev):
    return sorted((e.get('symbol', ''), e['kind'], e.get('reason', '')) for e in json.loads(ev) or [] if e['kind'].startswith('averaging_'))


def half_even(x):
    f = x.numerator // x.denominator
    r = x - f
    if r > Fraction(1, 2) or (r == Fraction(1, 2) and f % 2 == 1):
        f += 1
    return f


b, bn = load(sys.argv[1])
a, an = load(sys.argv[2])
for name, d, n in (('before', b, bn), ('after', a, an)):
    ids = {}
    for k in d:
        ids[acc_id(k)] = ids.get(acc_id(k), 0) + 1
    print(f'{name}: laneBSignals evaluations {n}, unique (input, account, prior state) {len(d)} by account {dict(sorted(ids.items()))}')
print('averaging orders over all evaluations (raw, not deduplicated): before', RAW[sys.argv[1]], '-> after', RAW[sys.argv[2]])
for name, d in (('before', b), ('after', a)):
    t = {}
    for k, v in d.items():
        for i in json.loads(v[2]) or []:
            st = 'series_' + i['Series'] if i['Series'] else ('atr_missing' if i['ATR'] == '' else 'atr_ok')
            t[(acc_id(k), st)] = t.get((acc_id(k), st), 0) + 1
    print(f'{name}: held-position evaluations by ATR availability (unique keys):', dict(sorted(t.items())))
common = set(b) & set(a)
print(f'common keys {len(common)}; only before {len(set(b) - set(a))} (by account {sorted({acc_id(k) for k in set(b) - set(a)})}); only after {len(set(a) - set(b))} (by account {sorted({acc_id(k) for k in set(a) - set(b)})})')


def tally_avg(d, acc):
    keys = [k for k in d if acc_id(k) == acc]
    return sum(len(avg_orders(d[k][0])) for k in keys), sum(1 for k in keys if avg_orders(d[k][0]))


for acc in ('B', 'B-noavg'):
    tb, kb = tally_avg(b, acc)
    ta, ka = tally_avg(a, acc)
    print(f'{acc} averaging orders (unique keys): before {tb} orders in {kb} keys -> after {ta} orders in {ka} keys')

cls = {'appeared': [], 'disappeared': [], 'qty_only': [], 'limit_only': [], 'qty_and_limit': [], 'same': []}
why_gone = {}
rest_diff = {'B': 0, 'B-noavg': 0}
ev_diff = []
for k in sorted(common):
    acc = acc_id(k)
    ob, oa = avg_orders(b[k][0]), avg_orders(a[k][0])
    for sym in sorted(set(ob) | set(oa)):
        x, y = ob.get(sym), oa.get(sym)
        if x and not y:
            cls['disappeared'].append((k, sym))
            info = {i['Symbol']: i for i in json.loads(a[k][2]) or []}[sym]
            if info['ATR'] == '':
                r = 'atr_unavailable'
            else:
                trig = half_even(Fraction(info['LastBuyPrice']) - Fraction(3, 2) * Fraction(info['ATR']))
                r = 'drop_below_1.5ATR' if Fraction(info['Close']) > trig else 'OTHER(close<=trigger)'
            why_gone[r] = why_gone.get(r, 0) + 1
        elif y and not x:
            cls['appeared'].append((k, sym))
        else:
            q, l = x['qty'] != y['qty'], x['limit'] != y['limit']
            cls['qty_and_limit' if q and l else 'qty_only' if q else 'limit_only' if l else 'same'].append((k, sym))
    if rest(*b[k][:2]) != rest(*a[k][:2]):
        rest_diff[acc] += 1
    if avg_events(b[k][1]) != avg_events(a[k][1]):
        ev_diff.append((acc, avg_events(b[k][1]), avg_events(a[k][1])))
print('averaging orders on common keys (same input and prior state):', {c: len(v) for c, v in cls.items()})
print('  disappeared because (independent ATR from the captured series):', why_gone)
for c in ('appeared', 'disappeared', 'qty_only', 'limit_only', 'qty_and_limit', 'same'):
    for k, sym in cls[c][:12]:
        x, y = avg_orders(b[k][0]).get(sym), avg_orders(a[k][0]).get(sym)
        info = {i['Symbol']: i for i in json.loads(a[k][2]) or []}.get(sym, {})
        print(f'    {c:13} {acc_id(k):7} {sym:6} before qty={x and x["qty"]} limit={x and x["limit"]} | after qty={y and y["qty"]} limit={y and y["limit"]} | close={info.get("Close")} last_buy={info.get("LastBuyPrice")} last_qty={info.get("LastBuyQty")} atr={info.get("ATR")} key={k[:12]}')
print('non-averaging after-state (orders without averaging_tranche, positions, cash, stops, hold_counts, non-averaging events) differ on common keys:', rest_diff)
print('averaging_* events differ on common keys:', len(ev_diff))
tally = {}
for acc, x, y in ev_diff:
    t = (acc, tuple(e[1:] for e in x), tuple(e[1:] for e in y))
    tally[t] = tally.get(t, 0) + 1
for t, c in sorted(tally.items(), key=lambda z: -z[1]):
    print('   ', c, t)
# 2차 효과: 한쪽에만 있는 열쇠(앞선 물타기 차이로 전 상태가 갈림) — B-noavg 에 있으면 물타기 밖 차이라 멈춰야 할 신호.
only = sorted((set(b) ^ set(a)))
noavg_only = [k for k in only if acc_id(k) == 'B-noavg']
print('B-noavg keys present on only one side (must be 0):', len(noavg_only))
