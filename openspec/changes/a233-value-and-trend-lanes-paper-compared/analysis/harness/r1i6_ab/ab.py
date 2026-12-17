#!/usr/bin/env python3
# a233 r1i 셋째 지시(r1i6) A/B — 「signals · inputs · accounts · 리포트 전부 바이트 동일」(브리프 증명 · 기록). 틀은 r1m_ab/ab.py 를 읽어 몇 군데만 바꿔 돌림:
#   - 모드 extract(전부 바이트 동일) 그대로. 옛 쪽 = <시작 커밋>(git archive), 새 쪽 = <끝 커밋>(git archive — 측정 순간 고정). 새 쪽에만 있는 시험 파일은 뺌(r1m 관례).
#   - 리포트 계측 앵커: r1i6 부터 생산 Report 가 없음(시험 진입점 Report 는 report_test.go, 생산의 그리는 함수는 drawReport).
#     그 쪽 report.go 에 옛 앵커(func Report(root, asOf string))가 있으면 옛 감싸개, 없으면 drawReport(s heldState, asOf string) 를 같은 모양으로 감쌈
#     — 새 쪽에서 리포트를 그리는 길(명령 reportCommand · 시험 진입점 Report)이 둘 다 drawReport 를 지나므로 옛 쪽 Report 감싸개와 같은 리포트 집합을 뜸.
#   - A233_AB_KEEP=1 이면 산출을 남김(r1m 틀).
# 실행: python3 -I <this> <워크트리 루트> <시작 커밋> <끝 커밋>   — 메모리 상한 6G(r1m 틀), 실호출 0.
import os, shutil, subprocess, sys, tempfile

WT, BASE, NEW = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
SRC = os.path.join(WT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1m_ab/ab.py")
s = open(SRC, encoding="utf-8").read()


def sub(old, new):
    global s
    assert s.count(old) == 1, ("anchor", old[:60])
    s = s.replace(old, new)


sub('f"a233-r1m-ab-{tag}-{os.getpid()}"', 'f"a233-r1i6-ab-{tag}-{os.getpid()}"')
sub('    for f, anc, rep in (("state.go", ANCHOR, ANCHOR + HOOK), ("report.go", RANCHOR, RWRAP)):\n',
    '    rr = (RANCHOR, RWRAP) if RANCHOR in open(os.path.join(d, "report.go"), encoding="utf-8").read() else (DANCHOR, DWRAP)\n'
    '    print(tag, "리포트 계측 앵커", rr[0].strip())\n'
    '    for f, anc, rep in (("state.go", ANCHOR, ANCHOR + HOOK), ("report.go",) + rr):\n')
sub("\nmain()", "\n")
sys.argv = [SRC, WT, BASE, "extract"]
ns = {"__name__": "r1i6_ab"}
exec(compile(s, SRC, "exec"), ns)
ns["DANCHOR"] = "func drawReport(s heldState, asOf string) (string, error) {\n"
ns["DWRAP"] = ("func drawReport(s heldState, asOf string) (string, error) {\n\tout, err := drawABInner(s, asOf)\n\tif abReport != nil && err == nil {\n"
               "\t\tabReport(out)\n\t}\n\treturn out, err\n}\n\n// abReport 는 A/B 계측 전용(사본에만 있음).\nvar abReport func(string)\n\n"
               "func drawABInner(s heldState, asOf string) (string, error) {\n")
tmp = tempfile.mkdtemp(prefix="r1i6ab-new-", dir=os.environ.get("TMPDIR"))
try:
    pkg = os.path.join(tmp, "pkg")
    os.makedirs(pkg)
    subprocess.run(["tar", "-x", "--strip-components=2", "-C", pkg],
                   input=subprocess.run(["git", "-C", WT, "archive", NEW, "tools/a233-lane-paper-compare"], capture_output=True, check=True).stdout, check=True)
    ns["PKG"] = pkg
    print("끝 커밋", NEW)
    ns["main"]()
finally:
    shutil.rmtree(tmp, ignore_errors=True)
