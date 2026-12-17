#!/usr/bin/env python3
# a233 r1i A/B — 「바뀌는 것은 멈추는 조건뿐」(브리프 증명 · 기록). 틀은 r1m_ab/ab.py 를 그대로 읽어 몇 군데만 바꿔 돌림(소스 사본 없음):
#   - 옛 쪽 = <시작 커밋>(git archive), 새 쪽 = <끝 커밋>(git archive — 작업 트리가 아님, 측정 순간 고정). 새 쪽에만 있는 시험 파일은 뺌(r1m 관례).
#   - 모드 r1i: signals · inputs · accounts 전부 바이트 동일(extract 와 같음), 리포트는 새 쪽에서 「- 지수 봉 결손으로 국면 판정 불가」 줄 하나를
#     지우면 옛 쪽과 바이트 동일일 때만 reports_new_line_only 로 셈(그 밖은 BAD). 순번이 섞인 묶음의 다중집합 대조도 같은 줄 지우기를 씀.
#   - A233_AB_KEEP=1 이면 산출을 남겨 리포트 이전 / 이후 diff 를 따로 뜸.
#   - 끝을 「<커밋>+<A>..<B>+…」 로 주면 새 쪽 = <커밋> 의 패키지에 git diff A B(도구 폴더)를 차례로 patch -p3 로 얹은 트리(r1i 이어 하기 —
#     r1h 병합을 빼고 r1i 코드 끝만 재려고: f52a38144 + 4216df11e^..4216df11e + f068a01f3..<⑤ 커밋>). 얹기가 하나라도 어긋나면 멈춤.
# 실행: python3 -I <this> <워크트리 루트> <시작 커밋> <끝 커밋 | 커밋+A..B+…>   — 메모리 상한 6G(r1m 틀), 실호출 0.
import os, shutil, subprocess, sys, tempfile

WT, BASE, NEW = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
SRC = os.path.join(WT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1m_ab/ab.py")
s = open(SRC, encoding="utf-8").read()


def sub(old, new):
    global s
    assert s.count(old) == 1, ("anchor", old[:60])
    s = s.replace(old, new)


sub('assert MODE in ("extract", "hash", "mirror"), MODE', 'assert MODE in ("extract", "hash", "mirror", "r1i"), MODE')
sub('f"a233-r1m-ab-{tag}-{os.getpid()}"', 'f"a233-r1i-ab-{tag}-{os.getpid()}"')
sub('        if MODE in ("extract", "hash"):\n', '        if MODE in ("extract", "hash", "r1i"):\n')
sub("            if xa == xb:\n                cnt[\"reports_same\"] += 1\n",
    "            if xa == xb:\n                cnt[\"reports_same\"] += 1\n"
    "            elif MODE == \"r1i\" and xb != r1i_strip(xb) and xa == r1i_strip(xb):\n                cnt[\"reports_new_line_only\"] = cnt.get(\"reports_new_line_only\", 0) + 1\n")
sub("                    return x\n                def acc", "                    if MODE == \"r1i\" and not is_old and n == \"R\":\n                        x = r1i_strip(x)\n                    return x\n                def acc")
sub("\nmain()", "\n")
sys.argv = [SRC, WT, BASE, "r1i"]
ns = {"__name__": "r1i_ab"}
exec(compile(s, SRC, "exec"), ns)

LINE = "- 지수 봉 결손으로 국면 판정 불가(".encode()


def r1i_strip(x):
    # 새 줄 하나만 지움 — 두 줄 이상이면 지우지 않아(그대로 BAD) 「한 줄만」 을 같이 잼.
    lines = x.split(b"\n")
    hit = [i for i, l in enumerate(lines) if l.startswith(LINE)]
    return b"\n".join(lines[:hit[0]] + lines[hit[0] + 1:]) if len(hit) == 1 else x


ns["r1i_strip"] = r1i_strip
tmp = tempfile.mkdtemp(prefix="r1iab-new-", dir=os.environ.get("TMPDIR"))
try:
    pkg = os.path.join(tmp, "pkg")
    os.makedirs(pkg)
    parts = NEW.split("+")
    subprocess.run(["tar", "-x", "--strip-components=2", "-C", pkg],
                   input=subprocess.run(["git", "-C", WT, "archive", parts[0], "tools/a233-lane-paper-compare"], capture_output=True, check=True).stdout, check=True)
    for rng in parts[1:]:
        a, b = rng.split("..")
        diff = subprocess.run(["git", "-C", WT, "diff", a, b, "--", "tools/a233-lane-paper-compare"], capture_output=True, check=True).stdout
        subprocess.run(["patch", "-p3", "-s", "--no-backup-if-mismatch", "--forward", "-d", pkg], input=diff, check=True)
        print("얹음", rng, len(diff), "B")
    ns["PKG"] = pkg
    print("끝 커밋", NEW)
    ns["main"]()
finally:
    shutil.rmtree(tmp, ignore_errors=True)
