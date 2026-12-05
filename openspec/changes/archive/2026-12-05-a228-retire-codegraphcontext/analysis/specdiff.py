#!/usr/bin/env python3
"""a228 archive 뒤 main spec 대조 — 사용법: specdiff.py <옛 main spec> <새 main spec> <delta spec>."""
import sys


def blocks(text):
    """머리말(첫 요구 앞)과 [(이름, 본문)] 목록 — 요구 블록은 다음 요구 · '## ' 절 머리 앞에서 끝남, 끝 빈 줄 제거."""
    head, out, cur = [], [], None
    for line in text.split("\n"):
        if line.startswith("### Requirement:"):
            if cur:
                out.append(cur)
            cur = [line.split(":", 1)[1].strip(), [line]]
        elif line.startswith("## ") and cur is not None:
            out.append(cur)
            cur = None
            head.append(line)  # 블록 뒤 절 머리(델타용)
        elif cur is not None:
            cur[1].append(line)
        else:
            head.append(line)
    if cur:
        out.append(cur)
    return "\n".join(head), [(n, "\n".join(b).rstrip("\n")) for n, b in out]


def delta_sections(text):
    sec, res = None, {"MODIFIED": [], "ADDED": [], "REMOVED": []}
    cur = None
    for line in text.split("\n"):
        if line.startswith("## "):
            if cur:
                res[sec].append(cur)
                cur = None
            sec = line.split()[1]
        elif line.startswith("### Requirement:"):
            if cur:
                res[sec].append(cur)
            cur = [line.split(":", 1)[1].strip(), [line]]
        elif cur is not None:
            cur[1].append(line)
    if cur:
        res[sec].append(cur)
    return {k: [(n, "\n".join(b).rstrip("\n")) for n, b in v] for k, v in res.items()}


old_head, old = blocks(open(sys.argv[1], encoding="utf-8").read())
new_head, new = blocks(open(sys.argv[2], encoding="utf-8").read())
delta = delta_sections(open(sys.argv[3], encoding="utf-8").read())
newd = dict(new)
ok = True


def say(cond, msg):
    global ok
    ok &= cond
    print(("OK   " if cond else "FAIL ") + msg)


say(old_head == new_head, "머리말 바이트 동일")
for name, body in delta["MODIFIED"]:
    say(newd.get(name) == body, f"MODIFIED 「{name}」 = delta 본문 그대로")
for name, body in delta["ADDED"]:
    say(newd.get(name) == body, f"ADDED 「{name}」 존재 · delta 본문 그대로")
for name, _ in delta["REMOVED"]:
    say(name not in newd, f"REMOVED 「{name}」 없음")
touched = {n for k in delta for n, _ in delta[k]}
rest_old = [(n, b) for n, b in old if n not in touched]
rest_new = [(n, b) for n, b in new if n not in touched]
say(rest_old == rest_new, f"나머지 {len(rest_old)} 블록 바이트 동일 · 순서 유지(새 쪽 {len(rest_new)})")
order_old = [n for n, _ in old if n not in {x for x, _ in delta['REMOVED']}]
order_new = [n for n, _ in new if n not in {x for x, _ in delta['ADDED']}]
say(order_old == order_new, "MODIFIED 포함 기존 블록 순서 유지(REMOVED 뺀 옛 순서 = ADDED 뺀 새 순서)")
print(f"블록 수: 옛 {len(old)} → 새 {len(new)} (MODIFIED {len(delta['MODIFIED'])} · ADDED {len(delta['ADDED'])} · REMOVED {len(delta['REMOVED'])})")
print("RESULT", "PASS" if ok else "FAIL")
sys.exit(0 if ok else 1)
