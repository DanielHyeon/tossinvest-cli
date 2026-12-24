# engine.log · soak.log 의 한도(429) 줄을 KST 창별로 셈 — 줄 수와 시각만 찍음(본문 · 토큰 · 계좌 정보 출력 없음). 읽기 전용.
import sys, re, json, datetime
KST = datetime.timezone(datetime.timedelta(hours=9))
eng, soak, day = sys.argv[1], sys.argv[2], sys.argv[3]
wins = [tuple(w.split("-")) for w in sys.argv[4:]]          # "HH:MM-HH:MM" KST
def kst(ts):
    ts = ts.replace("Z", "+00:00")
    m = re.match(r"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(\.\d+)?([+-]\d\d:\d\d)?", ts)
    if not m: return None
    t = datetime.datetime.fromisoformat(m.group(1) + (m.group(3) or "+00:00"))
    return t.astimezone(KST)
def inwin(t, w):
    a = datetime.datetime.fromisoformat(f"{day}T{w[0]}:00+09:00"); b = datetime.datetime.fromisoformat(f"{day}T{w[1]}:00+09:00")
    return a <= t < b
res = {w: {"eng_all": 0, "eng_rate": [], "eng_lvl": {}, "soak_all": 0, "soak_rate": []} for w in wins}
last = {"eng": None, "soak": None}; unparsed = {"eng": 0, "soak": 0}
with open(eng, "rb") as f:
    for raw in f:
        try: o = json.loads(raw)
        except ValueError: unparsed["eng"] += 1; continue
        t = kst(str(o.get("time", "")))
        if t is None: unparsed["eng"] += 1; continue
        last["eng"] = t
        for w in wins:
            if inwin(t, w):
                r = res[w]; r["eng_all"] += 1; lv = str(o.get("level")); r["eng_lvl"][lv] = r["eng_lvl"].get(lv, 0) + 1
                low = raw.decode("utf-8", "replace").lower()
                if "rate limit" in low or "429" in low: r["eng_rate"].append(t.strftime("%H:%M:%S"))
with open(soak, "rb") as f:
    for raw in f:
        s = raw.decode("utf-8", "replace")
        m = re.match(r"\s*\[?(\d{4}-\d\d-\d\d[T ]\d\d:\d\d:\d\d(?:\.\d+)?(?:Z|[+-]\d\d:\d\d)?)", s)
        if not m: unparsed["soak"] += 1; continue
        t = kst(m.group(1).replace(" ", "T"))
        if t is None: unparsed["soak"] += 1; continue
        last["soak"] = t
        for w in wins:
            if inwin(t, w):
                r = res[w]; r["soak_all"] += 1
                if "rate limited" in s.lower() or "429" in s: r["soak_rate"].append(t.strftime("%H:%M:%S"))
print("마지막 줄 시각(KST) engine", last["eng"] and last["eng"].strftime("%F %T"), "· soak", last["soak"] and last["soak"].strftime("%F %T"), "· 시각 못 읽은 줄", unparsed)
for w in wins:
    r = res[w]
    print(f"[{w[0]}~{w[1]} KST] engine 줄 {r['eng_all']} 수준 {r['eng_lvl']} 한도 줄 {len(r['eng_rate'])} {r['eng_rate']} | soak 줄 {r['soak_all']} 한도 줄 {len(r['soak_rate'])} {r['soak_rate']}")
