# a222 탐침 원문(go test -v)을 시나리오 × 토글 × 정책별 한 줄 판정으로 요약함 — 판정 근거는 원문 줄 그대로(손 집계 아님).
# 열: 잘못된/특이 시세 주기 판정(judged) · 그 이후 발의된 매도(수량@가격) · 마지막 고점 · 최대 보호선 · 눌림 기록 수.
import re, sys
for path in sys.argv[1:]:
    t = open(path).read()
    print(f"## {path.rsplit('/',1)[-1]}")
    print("| 시나리오 | 토글 | 정책 | 매도 발의(주기:수량@가격) | 마지막 hw | 마지막 baseline | 눌림 기록 |")
    print("|---|---|---|---|---|---|---|")
    for blk in re.split(r"\n\s*=== ", t)[1:]:
        head, _, body = blk.partition("\n")
        m = re.match(r"(.*) \(market=(\w+) toggle=(\w+) policy=(\w+)\)", head)
        if not m: continue
        name, _, tog, pol = m.groups()
        sells, hw, base, marks = [], "", "", "0"
        for line in body.splitlines():
            c = re.search(r"cycle (\d+) .*places=\[([^\]]*)\].*baseline=(\S+) hw=(\S+).*marks=(\d+)", line)
            if c:
                if c.group(2): sells.append(f"c{c.group(1)}:" + c.group(2).replace("sell x", "").replace(" limit", ""))
                base, hw, marks = c.group(3), c.group(4), c.group(5)
        print(f"| {name} | {tog} | {pol} | {', '.join(sells) or '0'} | {hw} | {base} | {marks} |")
    print()
