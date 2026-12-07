# compare.py 는 laneBCheck 순서 변경 전후 A/B 비교임(W3a, 사람 결정 D10 70). run.py 가 부름.
# 입력: before · after 사본에서 기존 시험 전부를 돌려 얻은 tsv 둘(ab_capture.go.txt 형식).
# SIG 열쇠 = (그날 DayInput JSON 지문, 후보 JSON) — 같은 입력이면 같은 판정이라 두 판의 열쇠 집합이 같아야 함.
# ACC 열쇠 = (그날 DayInput 지문, 계좌 id, 신호 전 계좌 JSON) → (신호 뒤 계좌 JSON — 주문 포함, 새 사건 JSON).
import json, sys

PRICE = {'daily_invalid', 'daily_missing', 'daily_bar_missing', 'history_short', 'chart_range_ratio', 'chart_not_sideways', 'chart_above_mid'}


def load(p):
    sig, acc, n = {}, {}, {'SIG': 0, 'ACC': 0}
    order = []
    for line in open(p):
        kind, h, k, v1, v2 = line.rstrip('\n').split('\t')
        n[kind] += 1
        key = h + '|' + k
        val = (v1, v2)
        d = sig if kind == 'SIG' else acc
        if key in d and d[key] != val:
            sys.exit(f'nondeterministic {kind} for one key: ' + key[:80])
        if kind == 'SIG' and key not in d:
            order.append(key)
        d[key] = val
    return sig, acc, n, order


bs, ba, bn, bo = load(sys.argv[1])
as_, aa, an, _ = load(sys.argv[2])
print(f'signal evaluations before {bn["SIG"]} after {an["SIG"]}; unique candidate inputs before {len(bs)} after {len(as_)}; key sets equal {set(bs) == set(as_)}')
print(f'lane B account signal runs before {bn["ACC"]} after {an["ACC"]}; unique (input, account, prior state) before {len(ba)} after {len(aa)}; key sets equal {set(ba) == set(aa)}')
pc = [k for k in bo if json.loads(bs[k][0])['pass'] != json.loads(as_[k][0])['pass']]
print('pass (매수 후보 여부) changed:', len(pc))
rc = []
for k in bo:
    x, y = json.loads(bs[k][0]).get('reason'), json.loads(as_[k][0]).get('reason')
    if x != y:
        rc.append((k, x, y))
print('reason changed:', len(rc), '| all after in price reasons:', all(y in PRICE for _, _, y in rc),
      '| all before not price reasons:', all(x not in PRICE for _, x, _ in rc))
tally = {}
for k, x, y in rc:
    tally[(x, y)] = tally.get((x, y), 0) + 1
for (x, y), c in sorted(tally.items()):
    print(f'  {x} -> {y}: {c}')
for k, x, y in rc:
    print(f'    {json.loads(k.split("|", 1)[1])["symbol"]:8} {x} -> {y}  day={k[:12]}')
groups = {}
for k in bo:
    sb, sa = json.loads(bs[k][0]), json.loads(as_[k][0])
    diffs = [f for f in sorted(set(sb) | set(sa)) if f not in ('reason', 'pass') and sb.get(f) != sa.get(f)]
    if bs[k][1] != as_[k][1]:
        diffs.append('unexported(mcap/upside/sector)')
    if diffs:
        groups.setdefault((sb.get('reason'), sa.get('reason'), tuple(diffs)), []).append(k)
print('signal record field differences other than reason/pass (reason before, reason after, fields): count =', sum(len(v) for v in groups.values()))
for t, ks in sorted(groups.items(), key=lambda x: -len(x[1])):
    print('  ', t, len(ks))
ad = [k for k in ba if ba[k] != aa.get(k)]
print('lane B account after-state (orders · positions · cash) or events differ:', len(ad))
for k in ad[:20]:
    print('   ', k[:100])
