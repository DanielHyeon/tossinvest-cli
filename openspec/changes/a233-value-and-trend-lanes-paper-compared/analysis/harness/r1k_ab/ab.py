#!/usr/bin/env python3
# a233 r1k(규칙 거울 판 2026-12-15 → 2026-12-20) A/B — r1m_ab/ab.py 의 mirror 판정 그대로(signals · accounts 바이트 동일 · inputs 는 rules 멤버 값만 ·
# 리포트는 판 표시만). r1i6 부터 생산 Report 가 없어 r1m_ab 의 리포트 앵커가 안 맞으므로, 그 앵커를 drawReport 로 옮긴 r1i6_ab/ab.py 를
# 고치지 않고 읽어 셋만 바꿔 돌림(판정 코드는 한 글자도 안 바꿈):
#   - 모드 extract → mirror · 사본 이름 접두 r1k.
#   - 두 쪽 go test 에 -skip ^TestR1iReportDrawReadsNoDisk$ — drawReport 폐포에 함수형 변수가 없음을 세는 구조 시험이라 계측(abReport)이 그것을 깸
#     (r1j_ab 와 같은 처분 — 두 쪽 모두 같은 하나만 뺌. 첫 판에서 옛 쪽이 이 시험 하나로 rc 1, measurements/r1k-ab.txt).
# 실행: python3 -I <this> <워크트리 루트> <시작 커밋> <끝 커밋>   — 옛 · 새 둘 다 git archive, 메모리 상한 6G(r1m 틀), 실호출 0.
import os, sys

WT = os.path.abspath(sys.argv[1])
SRC = os.path.join(WT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1i6_ab/ab.py")
s = open(SRC, encoding="utf-8").read()
for old, new in (('sys.argv = [SRC, WT, BASE, "extract"]', 'sys.argv = [SRC, WT, BASE, "mirror"]'),
                 ('\'f"a233-r1i6-ab-{tag}-{os.getpid()}"\'', '\'f"a233-r1k-ab-{tag}-{os.getpid()}"\''),
                 ('prefix="r1i6ab-new-"', 'prefix="r1k-ab-new-"'),
                 ('sub("\\nmain()", "\\n")\n',
                  'sub("\\nmain()", "\\n")\nsub(\'"-p", "1", "."]\', \'"-p", "1", "-skip", "^TestR1iReportDrawReadsNoDisk$", "."]\')\n')):
    assert s.count(old) == 1, ("anchor", old)
    s = s.replace(old, new)
exec(compile(s, SRC, "exec"), {"__name__": "r1k_ab"})
