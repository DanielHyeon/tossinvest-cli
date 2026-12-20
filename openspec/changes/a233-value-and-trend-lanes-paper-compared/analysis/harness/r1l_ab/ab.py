#!/usr/bin/env python3
# a233 r1l(규칙 거울 판 2026-12-20 → 2026-12-20b, 거울 키 여섯 더함 — D10 142) A/B. r1k_ab/ab.py 와 같은 틀: r1i6_ab/ab.py 를 고치지 않고 읽어
# (그 안에서 r1m_ab/ab.py 를 읽음) 모드 mirror · 사본 접두 r1l · 두 쪽 go test 에 -skip ^TestR1iReportDrawReadsNoDisk$(r1k-ab.txt 첫 판 무효의 까닭과 같은 처분 —
# 계측 abReport 가 drawReport 폐포의 함수형 변수로 잡혀 그 구조 시험만 실패) 만 바꿈. 판정 코드는 한 글자도 안 바꿈.
# 더한 셈 하나(사람 조건 ③ 「판을 한 번 더 올려도 판은 입력 해시 밖」): 단계마다 accounts.json 의 inputs_sha256 값을 옛 · 새 따로 뽑아
#   같음(값 있음) · 같음(빈 값 — 시험 픽스처) · 둘 다 필드 없음 · 다름 을 셈. 다름이 나오면 그 순번을 적고 (REL, 해시) 다중집합이 같은지 따로 봄
#   (맵 순회로 순번이 섞인 묶음) — 판정(BAD)에는 넣지 않고 기록만(판정은 기존 accounts 바이트 동일 규칙이 이미 함).
# 바꾸기는 r1i6 의 sub 목록 끝(r1m 소스에 적용되는 자리)에 R1L_SUBS 를 돌리는 줄 하나를 끼워 넣어 함 — 바꿀 글자는 이 파일의 보통 문자열(겹 따옴표 풀기 없음).
# 실행: TMPDIR=<스크래치> python3 -I <this> <워크트리 루트> <시작 커밋> <끝 커밋>   — 옛 · 새 둘 다 git archive, 메모리 상한 6G(r1m 틀), 실호출 0.
import os, sys

WT = os.path.abspath(sys.argv[1])
SRC = os.path.join(WT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/r1i6_ab/ab.py")
s = open(SRC, encoding="utf-8").read()

R1L_SUBS = [
    # r1k 와 같은 처분: 두 쪽 모두 같은 구조 시험 하나만 뺌.
    ('"-p", "1", "."]', '"-p", "1", "-skip", "^TestR1iReportDrawReadsNoDisk$", "."]'),
    # 조건 ③ 셈 — 단계마다 inputs_sha256 옛 · 새.
    ('            aa, ab = rd(pa, "accounts.json"), rd(pb, "accounts.json")\n',
     '            aa, ab = rd(pa, "accounts.json"), rd(pb, "accounts.json")\n'
     '            _ha, _hb = SHA.match(aa), SHA.match(ab)\n'
     '            if _ha is None and _hb is None:\n'
     '                cnt["acc_inputs_sha_no_field"] = cnt.get("acc_inputs_sha_no_field", 0) + 1\n'
     '            elif _ha is not None and _hb is not None and _ha.group(0) == _hb.group(0):\n'
     '                _kk = "acc_inputs_sha_same_empty" if _ha.group(0).endswith(b\'""\') else "acc_inputs_sha_same"\n'
     '                cnt[_kk] = cnt.get(_kk, 0) + 1\n'
     '            else:\n'
     '                cnt["acc_inputs_sha_diff"] = cnt.get("acc_inputs_sha_diff", 0) + 1\n'
     '                cnt.setdefault("_sha_diff", []).append(k)\n'),
    ('        cnt["BAD"] = len(bad)\n',
     '        _sd = cnt.pop("_sha_diff", [])\n'
     '        for _x in ("acc_inputs_sha_same", "acc_inputs_sha_same_empty", "acc_inputs_sha_no_field", "acc_inputs_sha_diff"):\n'
     '            cnt.setdefault(_x, 0)\n'
     '        if _sd:\n'
     '            print("inputs_sha256 다른 순번:", " ".join(_sd))\n'
     '            _h = lambda root, q: (rd(os.path.join(root, q), "REL"), (SHA.match(rd(os.path.join(root, q), "accounts.json")) or [b""])[0])\n'
     '            print("그 순번들의 (REL, inputs_sha256) 다중집합 옛 = 새:", sorted(_h(res["old"], q) for q in _sd) == sorted(_h(res["new"], q) for q in _sd))\n'
     '        cnt["BAD"] = len(bad)\n'),
]

for old, new in (('sys.argv = [SRC, WT, BASE, "extract"]', 'sys.argv = [SRC, WT, BASE, "mirror"]'),
                 ('\'f"a233-r1i6-ab-{tag}-{os.getpid()}"\'', '\'f"a233-r1l-ab-{tag}-{os.getpid()}"\''),
                 ('prefix="r1i6ab-new-"', 'prefix="r1l-ab-new-"'),
                 ('sub("\\nmain()", "\\n")\n', 'sub("\\nmain()", "\\n")\nfor _o, _n in R1L_SUBS:\n    sub(_o, _n)\n')):
    assert s.count(old) == 1, ("anchor", old)
    s = s.replace(old, new)
exec(compile(s, SRC, "exec"), {"__name__": "r1l_ab", "R1L_SUBS": R1L_SUBS})
