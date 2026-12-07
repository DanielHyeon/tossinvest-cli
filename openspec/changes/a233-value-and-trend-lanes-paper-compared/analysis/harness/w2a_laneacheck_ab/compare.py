# compare.py 는 laneACheck 순서 변경 전후 A/B 비교임(W2a, 사람 결정 2026-12-07).
# 입력: 사본 두 벌(HEAD 8eee29015 의 도구 디렉터리 · 그 사본에 새 lanea.go 만 바꿔 넣은 것)에 ab_capture.go.txt 를 ab_capture.go 로 넣고
# evalLaneA 의 판정 직후 abCapture(abHash(c.in), cand, sig) 한 줄을 끼운 뒤 A233_AB_OUT=<tsv> go test -count=1 . 로 기존 시험 전부를 돌려 얻은 tsv 둘.
# 열쇠 = (그날 DayInput JSON 지문, 후보 JSON) — 같은 입력이면 같은 판정이라 두 판의 열쇠 집합이 같아야 함.
import json, sys

PRICE = {'daily_invalid', 'daily_missing', 'daily_bar_missing', 'history_short', 'no_entry_setup', 'near_resistance'}


def load(p):
    rows, order, n = {}, [], 0
    for line in open(p):
        n += 1
        h, c, s, u = line.rstrip('\n').split('\t')
        k = h + '|' + c
        v = (json.loads(s), u)
        if k in rows and rows[k] != v:
            sys.exit('nondeterministic verdict for one key: ' + k[:80])
        if k not in rows:
            order.append(k)
        rows[k] = v
    return rows, order, n


b, bo, bn = load(sys.argv[1])
a, ao, an = load(sys.argv[2])
print(f'evaluations before {bn} after {an}; unique candidate inputs before {len(b)} after {len(a)}; key sets equal {set(b) == set(a)}')
passchg = [k for k in bo if b[k][0]['pass'] != a[k][0]['pass']]
print('pass (매수 후보 여부) changed:', len(passchg))
rc = [(k, b[k][0].get('reason'), a[k][0].get('reason')) for k in bo if b[k][0].get('reason') != a[k][0].get('reason')]
print('reason changed:', len(rc), '(all before=input_missing and after in price reasons:',
      all(x == 'input_missing' and y in PRICE for _, x, y in rc), ')')
for k, x, y in rc:
    print(f'  {json.loads(k.split("|", 1)[1])["symbol"]:8} {x} -> {y}  day={k[:12]}')
groups = {}
for k in bo:
    (sb, ub), (sa, ua) = b[k], a[k]
    diffs = [f for f in sorted(set(sb) | set(sa)) if f not in ('reason', 'pass') and sb.get(f) != sa.get(f)]
    if ub != ua:
        diffs.append('unexported(mcap/sector/high52)')
    if diffs:
        groups.setdefault((sb.get('reason'), sa.get('reason'), sb['pass'], tuple(diffs)), []).append(k)
print('record-field differences (reason before, reason after, pass, fields): count')
for t, ks in sorted(groups.items(), key=lambda x: -len(x[1])):
    print('  ', t, len(ks))
print('any differing field on a passing candidate:', any(t[2] for t in groups))
