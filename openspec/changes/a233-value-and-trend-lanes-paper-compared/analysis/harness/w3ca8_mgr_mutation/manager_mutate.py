#!/usr/bin/env python3
# a233 W3c-A8 Manager 독립 변이 — 생산 diff(opendart_audit.go, d676fc3c5..03771f882)를 읽어 구현자 목록(X01~X31)과 다른 축을 고름.
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED · 원본 sha256 불변.
# 실행: python3 -I <this> <로트 워크트리 루트> [--dry] [변이 id ...]
import os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "w3ca8_mgr"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca8mgr-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca8mgr-mut-"
A = "opendart_audit.go"
LBL = "\t\t\tlabels = append(labels, dartAuditSquash(r.Period))\n"
SAME = "\tif !slices.ContainsFunc(labels, func(l string) bool { return l != labels[0] }) {\n\t\treturn latest, 1, true\n"
RET = "\treturn out, len(subs), true\n"
TERM = '\t\tcase strings.HasPrefix(rest, "기") || strings.HasPrefix(rest, dartAuditCurrentMarkSplit):\n'
PICK = "\tcase len(terms) == 1:\n\t\tk.n = terms[0]\n\tcase len(terms) == 0 && len(years) == 1:\n\t\tk.year, k.n = true, years[0]\n"
SUBC = "\t\tif s, seen := subs[k.n]; k.year != keys[0].year || seen && s != k.sub {\n"
KSQ = "\ts := dartAuditSquash(period)\n\tvar terms, years []int\n"
LB = "\tcase blank == current && groups > 1: "
# 기수 차 가드(D10 102, 로트 a59075c61) — 구현자 G01~G06(삭제 · >2 · >=1 · 맨 위 둘만 · 정렬 삭제 · 연도 제외)과 다른 축
GFOR = "\tfor i := 1; i < len(ns); i++ {\n\t\tif ns[i]-ns[i-1] > 1 {\n\t\t\treturn nil, 0, false\n"
M = [
    ("g1", A, [(LBL, "\t\t\tlabels = append(labels, r.Period)\n")], "같은 글 판단을 공백을 지우지 않은 원문으로(띄어쓰기만 다른 같은 라벨이 기수 읽기로 감)"),
    ("g2", A, [(SAME, SAME.replace("if !slices", "if len(labels) == 2 || !slices"))], "당기 행이 둘이면 라벨이 달라도 한 묶음"),
    ("g4", A, [(RET, "\treturn out, len(keys), true\n")], "묶음 수를 기수 수가 아니라 당기 행 수로 셈(같은 기수의 다른 표기 둘이 전부 빈 칸 → 최신 공란 코드)"),
    ("g4b", A, [(SAME, SAME.replace("return latest, 1, true", "return latest, len(latest), true"))], "같은 글 한 묶음의 묶음 수를 행 수로(묶음 하나 전부 빈 칸 → 최신 공란 코드)"),
    ("g8", A, [(TERM, TERM.replace('strings.HasPrefix(rest, "기")', 'strings.Contains(rest, "기")'))], "뒤 어딘가에 「기」 가 있으면 기 번호(연도 숫자가 기 번호로 섞임)"),
    ("g9", A, [(PICK, "\tcase len(years) == 1:\n\t\tk.year, k.n = true, years[0]\n\tcase len(terms) == 1:\n\t\tk.n = terms[0]\n")], "연도가 있으면 기 번호보다 연도를 먼저 씀"),
    ("g12", A, [(SUBC, SUBC.replace("s != k.sub", "s == k.sub"))], "같은 기 번호 · 같은 표지를 못 읽음으로(뒤집음)"),
    ("g21", A, [(KSQ, "\ts := period\n\tvar terms, years []int\n")], "기수 읽기에서 공백 지우기 · NFKC 를 뺌(「제 57 기」 · 전각 숫자)"),
    ("g33", A, [(LB, "\tcase blank > 0 && groups > 1: ")], "최신 묶음에 빈 칸이 하나라도 있으면 최신 공란(실제 9곳 구성 (적정, 빈 칸) → 확인 불가)"),
    ("h1", A, [(GFOR, GFOR.replace("i < len(ns)", "i < 2 && i < len(ns)"))], "가장 작은 두 기수 사이만 봄(위쪽이 건너뛴 57·55·54 가 샘)"),
    ("h2", A, [(GFOR, GFOR.replace("return nil, 0, false", "return latest, len(subs), true"))], "건너뛰면 못 읽음이 아니라 당기 행 전부로 판정(A7 행동으로 되돌림 — 확인 불가가 아니라 비적정 · 통과가 나옴)"),
    ("h4", A, [(GFOR, GFOR.replace("if ns[i]-ns[i-1] > 1 {", "if keys[0].year && ns[i]-ns[i-1] > 1 {"))], "기 번호 꼴에는 가드를 안 걸고 연도 꼴에만"),
]
ns["M"] = M
if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        s = open(os.path.join(ROOT, "tools/a233-lane-paper-compare", f), encoding="utf-8").read()
        for a, b in reps:
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
