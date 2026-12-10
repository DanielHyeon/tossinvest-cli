#!/usr/bin/env python3
# a233 W3c-A8 자기 변이 하네스 — 공용 틀(W2c 하네스 ../w2c_mutation/mutate.py)을 그대로 씀(W3c-A7 하네스 ../w3ca7_mutation/mutate.py 와 같은 감쌈):
# 사본 tools/a233-w3ca8-mut-<pid>/ 에서만 변이 · 무변이 대조군 처음과 끝 GREEN · 앵커가 정확히 한 곳이 아니면 NOT_APPLIED ·
# 원본 패키지 sha256 전후 대조 · 한 번에 한 판 · 끝나면 사본 삭제 · 시험은 메모리 상한 6G cgroup(MEMCAP — 공용 틀에 들어 있음, 올리지 않음).
# 대상: opendart_audit.go 의 dartAuditIsCurrent · dartAuditCurrentVerdict 와 새 도우미 dartAuditPeriodKey · dartAuditLatest(D10 100 · 101).
# 실행: python3 -I <this> <저장소 루트> [변이 id ...] [--dry]
# 실호출 0: 시험은 코드로 만든 입력 · testdata 만 씀.
# 첫 판(2026-12-10)에서 X03 · X08 은 「선언하고 안 씀」 BUILD-FAIL — 변이 뜻은 그대로 두고 컴파일되게 고친 뒤 그 둘만 다시 돌림(결과 문서에 두 판 다 적음).
import os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
HARN = os.path.join(HERE, "..", "w2c_mutation", "mutate.py")
ROOT = os.path.abspath(sys.argv[1])
rest = [a for a in sys.argv[2:] if a != "--dry"]
DRY = "--dry" in sys.argv[2:]
src = open(HARN, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
sys.argv = [HARN, ROOT] + rest
ns = {"__name__": "w3ca8"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-w3ca8-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-w3ca8-mut-"

AU = "opendart_audit.go"
ISC = "\treturn strings.Contains(s, dartAuditCurrentMark) || strings.HasSuffix(s, dartAuditCurrentMarkSplit)\n"
TOP = "\t\ttop = max(top, k.n)\n"
TOPINIT = "\ttop := keys[0].n\n"
PICK = "\t\tif keys[i].n == top {\n"
SAME = "\tif !slices.ContainsFunc(labels, func(l string) bool { return l != labels[0] }) {\n"
UNREAD_KEY = "\t\tif !ok {\n\t\t\treturn nil, 0, false\n\t\t}\n\t\tkeys[i] = k\n"
MIX = "\t\tif s, seen := subs[k.n]; k.year != keys[0].year || seen && s != k.sub {\n"
LB_CASE = "\tcase blank == current && groups > 1: // 최신 묶음이 전부 빈 칸 — 옛 묶음으로 안 내려감\n\t\tv.Unconfirmed = dartAuditLatestBlank\n"
UNREAD_V = "\tif !ok {\n\t\tv.Unconfirmed = dartAuditPeriodUnreadable\n\t\treturn v\n\t}\n"
TERM = '\t\tcase strings.HasPrefix(rest, "기") || strings.HasPrefix(rest, dartAuditCurrentMarkSplit):\n'
YEAR = '\t\tcase j-i == 4 && (s[i:i+2] == "19" || s[i:i+2] == "20"):\n'
TERMS1 = "\tcase len(terms) == 1:\n\t\tk.n = terms[0]\n"
YEARS1 = "\tcase len(terms) == 0 && len(years) == 1:\n"
SUBQ = '\t\t\tk.sub += strconv.Itoa(n) + "분기"\n'
SUBH = '\t\tk.sub += "반기"\n'
GROUPS = "\treturn out, len(subs), true\n"
# 최신 공란이면 옛 묶음으로 내려감(가장 큰 기수를 고를 때 빈 칸 행의 기수를 빼고 고름)
BLANKROW = "(latest[i].Opinion == nil || strings.TrimSpace(*latest[i].Opinion) == \"\") && dartAuditBlankAuditor(latest[i].Auditor)"
GAP = "\t\tif ns[i]-ns[i-1] > 1 {\n"
GAPLOOP = "\tfor i := 1; i < len(ns); i++ {\n"
GAPSORT = "\tns := slices.Sorted(maps.Keys(subs))\n"

M = [
    # --- ⑶ 가장 큰 기수 묶음만 ---
    ("X01", AU, [(TOP, "\t\ttop = min(top, k.n)\n")], "가장 큰 묶음 대신 가장 작은 묶음 → 사전 측정 구성 · 방향 걸쇠 · 정수 비교"),
    ("X02", AU, [(TOP, "")], "문서 맨 앞 묶음(맨 앞 행의 기수) → 방향 걸쇠(최신 묶음이 뒤) · 정수 비교 순서 둘"),
    ("X03", AU, [(PICK, "\t\tif keys[i].n == top || true {\n")], "모든 묶음(= 편집 전) → 사전 측정 발동→미발동 1 · 방향 걸쇠"),
    ("X04", AU, [(TOP, "\t\tif strconv.Itoa(k.n) > strconv.Itoa(top) {\n\t\t\ttop = k.n\n\t\t}\n")], "정수 비교를 문자열 비교로 → 「제9기」/「제10기」 · 「제99기」/「제100기」"),
    # --- ⑷ 최신 공란 ---
    ("X05", AU, [(TOPINIT, "\ttop := -1\n"), ("\tfor _, k := range keys {\n", "\tfor i, k := range keys {\n"),
                 (TOP, "\t\tif !(" + BLANKROW + ") {\n\t\t\ttop = max(top, k.n)\n\t\t}\n")],
     "최신 묶음이 전부 빈 칸이면 옛 묶음으로 내려감 → ⑷ 구멍(옛 묶음 적정 → 통과 · 비적정 → 비적정)"),
    ("X06", AU, [(LB_CASE, "\tcase blank == current && groups > 1:\n\t\tv.Outcome = DartAuditPass\n")], "최신 공란을 통과로 → ⑷ 구멍 · 사전 측정 전부 빈 칸 구성"),
    ("X07", AU, [(LB_CASE, "\tcase blank == current && groups >= 1:\n\t\tv.Unconfirmed = dartAuditLatestBlank\n")], "최신 공란 코드를 묶음 하나에도 → 결정 2(묶음 하나 = audit_opinion_absent)"),
    ("X08", AU, [(LB_CASE, ""), ("\trows, groups, ok := dartAuditLatest(a.Rows)\n", "\trows, groups, ok := dartAuditLatest(a.Rows)\n\t_ = groups\n")], "최신 공란 갈래 삭제(옛 사유 audit_opinion_absent) → 사전 측정 전부 빈 칸 구성 · ⑷ 구멍"),
    ("X09", AU, [(GROUPS, "\treturn out, len(subs) - 1, true\n")], "묶음 수를 하나 적게 셈 → 두 묶음 최신 공란이 audit_opinion_absent 로"),
    # --- ⑸ 못 읽음 ---
    ("X10", AU, [(UNREAD_KEY, "\t\tif !ok {\n\t\t\tk.n = -1\n\t\t}\n\t\tkeys[i] = k\n")], "못 읽는 라벨을 건너뛰고 읽힌 라벨만으로 → 「제××기(당기)」 + 「제57기(당기)」"),
    ("X11", AU, [(UNREAD_V, "\tif !ok {\n\t\tfor _, r := range a.Rows {\n\t\t\tif o, w, _ := dartAuditClassify(r.Opinion); dartAuditIsCurrent(r.Period) && o == DartAuditNonClean {\n"
                            "\t\t\t\tv.Outcome, v.NonCleanWord, v.OpinionRaw = o, w, *r.Opinion\n\t\t\t\treturn v\n\t\t\t}\n\t\t}\n"
                            "\t\tv.Unconfirmed = dartAuditPeriodUnreadable\n\t\treturn v\n\t}\n")],
     "못 읽음보다 비적정을 먼저 → 못 읽음 표의 비적정 행"),
    ("X12", AU, [(UNREAD_V, "\tif !ok {\n\t\tv.Unconfirmed = dartAuditOpinionAbsent\n\t\treturn v\n\t}\n")], "못 읽음 사유를 옛 코드(audit_opinion_absent)로 → 사유 코드 고정"),
    ("X13", AU, [(SAME, "\tif false {\n")], "「같은 글 = 한 묶음」 빼기 → 실제 모양 셋(「제××기(당기)」 ×2 · 「제57기1분기(당기)」 ×2 · 「…(당반기)」 ×2)"),
    ("X14", AU, [(PICK, "\t\tif keys[i].n == top && dartAuditSquash(r.Period) == dartAuditSquash(latest[slices.IndexFunc(keys, func(k dartAuditPeriod) bool { return k.n == top })].Period) {\n")],
     "같은 기 번호의 다른 표기를 다른 묶음으로(첫 표기만) → 「제57기(당기)」 + 「제57기(당기)(주1)」 뒤 표기 비적정"),
    ("X15", AU, [(MIX, "\t\tif s, seen := subs[k.n]; seen && s != k.sub {\n")], "기 번호 꼴과 연도 꼴 섞임 허용 → 「제57기(당기)」 + 「2025년(당기)」"),
    ("X16", AU, [(MIX, "\t\tif k.year != keys[0].year {\n\t\t\treturn nil, 0, false\n\t\t}\n\t\tif false {\n")], "같은 기 번호에 분기 · 반기 표지만 다름을 허용 → 「1분기」/「2분기」 · 「(당반기)」"),
    # --- ⑴ 기수 읽기 ---
    ("X17", AU, [(YEAR, "\t\tcase s[i:i+2] == \"19\" || s[i:i+2] == \"20\":\n")], "연도의 앞뒤 숫자 경계 빼기(4자리 아닌 숫자열도 연도) → 「20251231(당기)」 · 「120250(당기)」"),
    ("X18", AU, [(YEAR, "\t\tcase j-i >= 4 && (s[i:i+2] == \"19\" || s[i:i+2] == \"20\"):\n")], "연도 숫자열 길이를 4 이상으로 → 「20251231(당기)」"),
    ("X19", AU, [(YEAR, "\t\tcase j-i == 4:\n")], "연도의 19 · 20 시작 조건 빼기 → 「3025년(당기)」"),
    ("X20", AU, [(TERM, "\t\tcase strings.HasPrefix(rest, \"기\"):\n")], "「(당)기」 앞 숫자를 기 번호로 안 읽음 → 「제57(당)기」/「제56(당)기」"),
    ("X21", AU, [(TERMS1, "\tcase len(terms) >= 1:\n\t\tk.n = terms[0]\n")], "기 번호 둘 이상이면 첫(작은) 값 → 「제57기(당기)제56기(당반기)」"),
    ("X22", AU, [(YEARS1, "\tcase len(terms) == 0 && len(years) >= 1:\n")], "연도 둘 이상이면 첫 값 → 「2024년~2025년(당기)」"),
    ("X23", AU, [(SUBQ, "")], "분기 표지를 안 뽑음 → 「1분기」/「2분기」"),
    ("X24", AU, [(SUBH, "")], "반기 표지를 안 뽑음 → 「제57기(당기)」/「…(당반기)」"),
    ("X25", AU, [("\t\t\treturn dartAuditPeriod{}, false // 정수 범위를 넘는 숫자열 — 크기를 못 읽음\n", "\t\t\tn = 0\n")], "정수 범위를 넘는 숫자열을 0 으로 → 키 표 「제9999…기」"),
    ("X26", AU, [("\tterms, years = slices.Compact(slices.Sorted(slices.Values(terms))), slices.Compact(slices.Sorted(slices.Values(years)))\n", "")],
     "같은 기 번호 · 연도 겹침을 안 지움 → 「제57기(당기)제57기(당반기)」(첫 판 설명의 「(2025년1월1일~…)」 은 기 번호가 있어 연도를 안 읽음 — 자기 리뷰 testing 이 정정)"),
    # --- 자기 리뷰(gstack review testing 지적 셋)로 더한 시험이 잡아야 하는 변이 ---
    ("X29", AU, [(MIX, "\t\tif s, seen := subs[k.n]; k.year != keys[0].year || (seen || !seen) && s != k.sub {\n")],
     "표지 비교를 같은 기 번호에 한정하지 않음(seen 빼기) → 「제57기1분기(당기)」 + 「제56기(당기)」 는 읽혀야 함"),
    ("X30", AU, [("\tterms, years = slices.Compact(slices.Sorted(slices.Values(terms))), slices.Compact(slices.Sorted(slices.Values(years)))\n",
                  "\tterms = slices.Compact(slices.Sorted(slices.Values(terms)))\n")],
     "연도 겹침만 안 지움 → 키 표 「2025년(당기)(2025.1.1~2025.12.31)」"),
    ("X31", AU, [("\t\t\treturn dartAuditPeriod{}, false // 정수 범위를 넘는 숫자열 — 크기를 못 읽음\n", "\t\t\ti = j\n\t\t\tcontinue\n")],
     "넘치는 숫자열을 건너뜀 → 키 표 「제57기(당기)99999…」"),
    # --- ⑵ 당기 표지 ---
    ("X27", AU, [(ISC, "\treturn strings.Contains(s, dartAuditCurrentMark) || strings.Contains(s, dartAuditCurrentMarkSplit)\n")], "「(당)기」 끝 규칙을 「들어 있음」 으로(편집 전) → 「제57(당)기(주1)」 · 「제57(당)기\\n(2025년)」"),
    ("X28", AU, [(ISC, "\treturn strings.HasSuffix(s, dartAuditCurrentMark) || strings.HasSuffix(s, dartAuditCurrentMarkSplit)\n")], "「(당기)」 에도 끝 규칙 → 「(당기)」 뒤 글 실제 모양 여섯"),
    # --- 보강(D10 102): 서로 다른 기수의 이웃 차 > 1 → 못 읽음. 앞 31 과 따로 셈(w3ca8-gap-guard-mutations.txt) ---
    ("G01", AU, [(GAP, "\t\tif false {\n")], "가드 삭제(조건을 거짓으로 — 괄호 짝 유지) → 오타 큰 기수 적정 + 진짜 비적정이 통과"),
    ("G02", AU, [(GAP, GAP.replace("> 1", "> 2"))], "> 1 → > 2 → 차 2 가 정상으로"),
    ("G03", AU, [(GAP, GAP.replace("> 1", ">= 1"))], "> 1 → >= 1 → 차 1(정상 문서)도 못 읽음 — 기존 행동 보호"),
    ("G04", AU, [(GAPLOOP, "\tfor i := max(1, len(ns)-1); i < len(ns); i++ {\n")], "맨 위 두 값만 검사 → 위 둘 차 1 · 아래 차 2 가 통과"),
    ("G05", AU, [(GAPSORT, "\t_ = maps.Keys(subs)\n\tvar ns []int\n\tfor _, k := range keys {\n\t\tns = append(ns, k.n)\n\t}\n\tns = slices.Compact(ns)\n"),
                 (GAP, GAP.replace("ns[i]-ns[i-1] > 1", "max(ns[i]-ns[i-1], ns[i-1]-ns[i]) > 1"))],
     "정렬 삭제 — 문서 순서 이웃(절댓값 차) → 섞인 행 순서의 정상 문서가 못 읽음"),
    ("G06", AU, [(GAP, GAP.replace("ns[i]-ns[i-1] > 1", "ns[i]-ns[i-1] > 1 && !keys[0].year"))], "연도 꼴에는 안 걸게 → 2025 · 2023 이 통과"),
]

ns["M"] = M

if DRY:
    bad = 0
    for mid, f, pairs, _ in M:
        s = open(os.path.join(ns["PKG"], f), encoding="utf-8").read()
        for old, _new in pairs:
            n = s.count(old)
            if n != 1:
                bad += 1
                print(f"NOT_APPLIED {mid}: {n} matches in {f}: {old[:70]!r}")
    print(f"dry: {len(M)} mutants, bad {bad}")
    sys.exit(1 if bad else 0)

# --show <시험 정규식> <변이 id ...>: 새 시험 줄이 변이 코드에서 실패하고 원본에서 통과하는 출력을 남김(D10 100 「새 시험 줄은 변이 코드에 대고 돌려 실패하는 것까지」).
# 변이마다 사본에 그 변이만 넣고 정규식에 맞는 시험만 -v 로 돌려 단언 줄을 찍은 뒤, 무변이 사본에서 같은 시험을 돌려 PASS 줄을 찍음. 사본 · 메모리 상한 · 원본 sha 대조는 위와 같음.
if "--show" in rest:
    import re, shutil, subprocess
    pat, ids = rest[rest.index("--show") + 1], [a for a in rest[rest.index("--show") + 2:]]
    start = ns["digest"]()

    def go(label):
        r = subprocess.run(ns["MEMCAP"] + ["rtk", "proxy", "go", "test", "-count=1", "-v", "-run", pat, "."], cwd=ns["MUT"], capture_output=True, text=True, timeout=900)
        lines = [l for l in (r.stdout + r.stderr).splitlines() if re.match(r"^(--- (FAIL|PASS)|\s+w3ca[78]_test\.go:\d+:|ok|FAIL)", l)]
        print(f"### {label} rc={r.returncode}")
        for l in lines[:14]:
            print(l[:260])
        if len(lines) > 14:
            print(f"… (줄 {len(lines)} 중 14 만)")

    try:
        for mid in ids:
            m = next(x for x in M if x[0] == mid)
            ns["fresh"]()
            bad = ns["apply"](m)
            if bad:
                sys.exit("NOT_APPLIED " + bad)
            go(f"{mid} 변이 코드 — {m[3]}")
        ns["fresh"]()
        go("원본(무변이) 코드")
    finally:
        shutil.rmtree(ns["MUT"], ignore_errors=True)
    if ns["digest"]() != start:
        sys.exit("source package changed during --show")
    sys.exit(0)

ns["main"]()
