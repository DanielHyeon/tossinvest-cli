#!/usr/bin/env python3
# a233 r1e5 구현자 변이 — 확인 단위 규칙(가 + 접수일 조건) · 보류 종목 수리 · 덮임 수 · 리포트 셈 줄(브리프 r1e5 순서 4 · 닫는 기준).
# 틀은 r1e_mutation/mutate.py 와 같음(공용 하네스 w2c_mutation/mutate.py — 메모리 상한 6G · 사본에서만 변이 · 무변이 대조군 앞뒤 GREEN ·
# 앵커 1회 일치 단언(아니면 NOT_APPLIED) · 원본 sha256 불변(testdata/ · rules/ 하위까지) · 빌드 실패 · 메모리 상한 죽음은 CAUGHT 로 세지 않음).
# 더한 것: panic 으로 죽은 변이는 OK 로 세지 않음(브리프 「panic 으로 죽은 것은 잡힌 것이 아님」) — 잡은 목록에 PANIC 이 있으면 BAD.
# 묶음:
#   u  — 새 코드(cvbdUnits · cvbdRowCmp · 보류 검사 · 덮임 수 · 리포트 줄) 가드마다 없앤 변이(U1~U22).
#   c  — 옛 r1e2/r1e3 cb 묶음(C1~C15)을 새 꼴로 옮긴 것(수 대조를 대체했으므로 옛 앵커가 없는 것은 같은 뜻의 새 자리로 — 대응표는 r1e5-mutations.txt).
#   k  — r1e4 K3 · K4(opendart.go — 앵커 그대로).
# 실행: python3 -I <this> <워크트리 루트> [--dry] [묶음 이름 · 변이 id ...]   (실호출 0 — 시험은 지어낸 입력만 씀)
import hashlib, os, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
args = [a for a in sys.argv[2:] if a != "--dry"]
sys.argv = [HARN, ROOT]
ns = {"__name__": "r1e5_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1e5-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1e5-mut-"
PKG = ns["PKG"]


def digest():
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


ns["digest"] = digest
_base_run = ns["run"]


def run_with_at():
    # 표의 「어느 단언」 칸을 채우려고 공용 run 을 그대로 부르지 않고 같은 명령 · 같은 판정에 실패 단언 줄(파일:줄)만 더함 — 판정 규칙은 공용과 같음.
    import re, subprocess
    r = subprocess.run(ns["MEMCAP"] + ["rtk", "proxy", "go", "test", "-count=1", "-v", "."], cwd=ns["MUT"],
                       capture_output=True, text=True, timeout=900)
    out = r.stdout + r.stderr
    if "signal: killed" in out:
        return "KILLED", ["memory cap " + ns["MEMCAP_MAX"]]
    if "[build failed]" in out or "[setup failed]" in out:
        return "BUILD-FAIL", [l for l in out.splitlines() if l.startswith("./")][:5]
    fails = sorted(set(re.findall(r"^\s*--- FAIL: (\S+)", out, re.M)))
    panic = re.findall(r"^panic: .*", out, re.M)
    if r.returncode == 0:
        return "SURVIVED", []
    # 단언 줄은 실패한 최상위 시험의 출력 덩어리 안에서만 셈(=== RUN/CONT/NAME 으로 현재 시험을 따라감) —
    # 3판은 출력 전체에서 첫 파일:줄을 잡아 통과한 시험의 t.Log(l1_assemble_test.go:155 등)가 섞였음.
    cur, by = None, {}
    for line in out.splitlines():
        m = re.match(r"^=== (?:RUN|CONT|NAME)\s+(\S+)", line)
        if m:
            cur = m.group(1).split("/")[0]
            continue
        m = re.match(r"^\s+(\w+_test\.go:\d+): (.{0,70})", line)
        if m and cur:
            by.setdefault(cur, []).append(m.group(1) + " " + m.group(2).strip())
    at = []
    for t in fails:
        if "/" in t:
            continue
        seen = []
        for a in by.get(t, []):
            if a.split(" ", 1)[0] not in seen:
                seen.append(a.split(" ", 1)[0])
                at.append("AT " + t + " " + a)
            if len(seen) == 2:
                break
    return "CAUGHT", fails + (["PANIC " + panic[0]] if panic else []) + at


ns["run"] = run_with_at

LB, OD, ST, RC = "assemble_laneb.go", "opendart.go", "state.go", "report_cvbd.go"
# 시험 이름
UR, SD, LA5, UD, RP = "TestR1e5CBUnitRule", "TestR1e5SameDay", "TestR1e5LaneA", "TestR1e5UnitsDirect", "TestR1e5ReportCounts"
DOC = "TestAssembleLaneBLogicStopFromDocuments"
CLB, CLA, CCA = "TestR1e2CBDetailIncompleteLaneB", "TestR1e2CBDetailIncompleteLaneA", "TestR1e2CBDetailIncompleteCached"
R3, K3T, K4T = "TestR1e3CBDistinctFilingIDs", "TestR1e4CBWindowMergeAppends", "TestR1e4CBBracketHeadNotOriginal"
# 앵커
LOOP = ("\tavail := 0\n\tfor _, r := range rows {\n\t\tif !r.detail {\n\t\t\tif avail == 0 {\n\t\t\t\treturn 0, false\n\t\t\t}\n\t\t\tavail--\n\t\t\tcovered++\n\t\t}\n"
        "\t\tif r.head {\n\t\t\tavail++\n\t\t}\n\t}\n\treturn covered, true\n")
GROUP = ("\tavail := 0\n\tfor i := 0; i < len(rows); {\n\t\tj := i\n\t\tfor j < len(rows) && rows[j].date == rows[i].date {\n\t\t\tif rows[j].head {\n\t\t\t\tavail++\n\t\t\t}\n\t\t\tj++\n\t\t}\n"
         "\t\tfor ; i < j; i++ {\n\t\t\tif !rows[i].detail {\n\t\t\t\tif avail == 0 {\n\t\t\t\t\treturn 0, false\n\t\t\t\t}\n\t\t\t\tavail--\n\t\t\t\tcovered++\n\t\t\t}\n\t\t}\n\t}\n\treturn covered, true\n")
SELF = ("\t\tif !r.detail {\n\t\t\tif avail == 0 {\n\t\t\t\treturn 0, false\n\t\t\t}\n\t\t\tavail--\n\t\t\tcovered++\n\t\t}\n\t\tif r.head {\n\t\t\tavail++\n\t\t}\n")
SELFM = ("\t\tif r.head {\n\t\t\tavail++\n\t\t}\n\t\tif !r.detail {\n\t\t\tif avail == 0 {\n\t\t\t\treturn 0, false\n\t\t\t}\n\t\t\tavail--\n\t\t\tcovered++\n\t\t}\n")
PARSE = "\t\tif err != nil {\n\t\t\treturn 0, false\n\t\t}\n\t\trows = append(rows"
HELDM = "\tif !heldOK {\n\t\tsl.d.missing = append(sl.d.missing, cvbdHeldUnconfirmed)\n\t}\n"
UNM = "\tif listed && (noData || len(sl.cb) == 0) {\n"
UNIT = "\tcovered, ok := cvbdUnits(cb.Filings[sym], cb.Originals[sym], got, day)\n\tif !ok {\n\t\tsl.d.missing = append(sl.d.missing, cvbdDetailIncomplete)\n\t\treturn nil\n\t}\n"
RLINE = "pre, \"cvbd_covered_by_amendment\", covered, cvbdDetailIncomplete, incomplete, cvbdHeldUnconfirmed, held, laneBOnlyUS)"

# (id, 묶음, 파일, [(옛, 새)], 설명, need, deny)
M = [
    # ── u: 새 코드 가드 ──
    ("U1", "u", LB, [("\t\t\tavail--\n", "")], "덮개 소진 뺌(머리 행 하나가 여러 행을 덮음)", [UR], []),
    ("U2", "u", LB, [("\t\tif r.head {\n\t\t\tavail++\n", "\t\tif true {\n\t\t\tavail++\n")], "원 공시도 덮개로 셈", [UR], []),
    ("U3", "u", LB, [("return cvbdRowCmp(b, a) })", "return cvbdRowCmp(a, b) })")], "순서 뒤집기(이른 것부터 훑음 — 옛 정정본이 새 원 공시를 덮음)", [UR], []),
    ("U4", "u", LB, [("\treturn cmp.Compare(a.num, b.num)\n", "\treturn cmp.Compare(a.num, a.num)\n")], "같은 날 접수번호 가름 뺌(입력 순서대로 — 1판 `return 0` 은 cmp 미사용 BUILD-FAIL, 2판에서 다시 앉힘)", [SD], []),
    ("U4b", "u", LB, [(LOOP, GROUP)], "같은 날은 서로 덮음(접수일 묶음마다 머리 행을 먼저 덮개로 셈 — 「같거나 늦어야」 를 접수일만으로)", [SD], []),
    ("U5", "u", LB, [(SELF, SELFM)], "두 줄 순서 바꿈(머리 행이 자기를 덮음)", [UR], []),
    ("U6", "u", LB, [(" || seen[f.FilingID] {", " {")], "접수번호 중복 걷기 뺌", [UD], []),
    ("U7", "u", LB, [("\t\tif !krFiledOnOrBefore(f.FilingID, day) || seen[f.FilingID] {\n", "\t\tif seen[f.FilingID] {\n")], "단계 날짜 거름 뺌(옛 C4 와 같은 뜻)", [UR, CLB], []),
    ("U8", "u", LB, [("\t\t\theldOK = false\n", "\t\t\theldOK = true\n")], "보류 검사 뺌", [UR, LA5, DOC], []),
    ("U9", "u", LB, [("\tif !heldOK {\n", "\tif !heldOK && !listed {\n"), ("\tsl.cbOK = heldOK\n", "\tsl.cbOK = heldOK || listed\n")], "보류 검사를 발행결정 없는 종목에만", [UR], []),
    ("U9b", "u", LB, [("\t\tif krFiledOnOrBefore(id, day) && !got[id] {\n", "\t\tif !got[id] {\n")], "보류 행의 단계 날짜 거름 뺌", [UR], []),
    ("U10", "u", ST, [('cvbdDetailIncomplete = "cvbd_detail_incomplete"\n\tcvbdHeldUnconfirmed  = "cvbd_held_unconfirmed"',
                       'cvbdDetailIncomplete = "cvbd_held_unconfirmed"\n\tcvbdHeldUnconfirmed  = "cvbd_detail_incomplete"')], "두 사유 글자 맞바꿈", [UR, LA5, CLB], []),
    ("U11", "u", LB, [("\tsl.covered = covered\n", "\tsl.covered = 0\n\t_ = covered\n")], "덮임 수 0 고정(1판은 covered 미사용 BUILD-FAIL — 2판에서 _ = covered 로 다시 앉힘)", [UR], []),
    ("U12", "u", LB, [("\treturn covered, true\n}\n", "\treturn len(rows), true\n}\n")], "덮임 수를 행 수로", [UR], []),
    ("U13", "u", LB, [("\trec.CBCovered = sl.covered\n", "")], "기록에 덮임 수를 안 실음", [UR], []),
    ("U14", "u", LB, [("\treturn cmp.Compare(a.num, b.num)\n", "\treturn cmp.Compare(a.id, b.id)\n")], "접수번호 숫자 비교 → 문자열 비교(1판 strings.Compare 는 cmp 미사용 BUILD-FAIL — 2판에서 cmp.Compare(문자열) 로)", [UD], []),
    ("U15", "u", LB, [(PARSE, "\t\tif err != nil {\n\t\t\tcontinue\n\t\t}\n\t\trows = append(rows")], "숫자로 못 읽는 접수번호를 건너뜀(조용히 통과)", [UD], []),
    ("U16", "u", LB, [("strings.Compare(a.date, b.date)", "strings.Compare(a.date, a.date)")], "접수일 열쇠 뺌(접수번호만으로 순서 — 1판 줄 삭제는 strings 미사용 BUILD-FAIL, 2판에서 a.date 자기 비교로)", [SD], []),
    ("U17", "u", LB, [(HELDM, ""), ("\tsl.covered = covered\n", HELDM + "\tsl.covered = covered\n")], "보류 사유를 단위 확인 뒤에만 실음(두 사유 동시 · 상세 0건 옆 보류가 가려짐)", [UR], []),
    ("U18", "u", LB, [("\tsl.cbOK = heldOK\n", "\tsl.cbOK = true\n")], "보류 미확인이어도 cbOK 세움(사유는 싣고 판정은 됨)", [UR], []),
    ("U19", "u", RC, [(RLINE, "pre, \"cvbd_covered_by_amendment\", covered, cvbdDetailIncomplete, held, cvbdHeldUnconfirmed, incomplete, laneBOnlyUS)")], "리포트 줄 미확인 · 보류 두 수 맞바꿈", [RP], []),
    ("U20", "u", RC, [(RLINE, "pre, \"cvbd_covered_by_amendment\", incomplete, cvbdDetailIncomplete, covered, cvbdHeldUnconfirmed, held, laneBOnlyUS)")], "리포트 줄 덮임 · 미확인 두 수 맞바꿈", [RP], []),
    ("U21", "u", RC, [("\t\t\tcovered += rec.CBCovered\n", "\t\t\tif rec.CBCovered > 0 {\n\t\t\t\tcovered++\n\t\t\t}\n")], "리포트 덮임을 행 합이 아니라 기록 수로", [RP], []),
    ("U22", "u", RC, [("\tif !r.laneBRecorded() {\n", "\tif false {\n")], "기록 없는 기간을 0 으로 찍음", [RP], []),
    # U23~U26 — 분기 대조표(r1e5--branch-test-map.txt)를 쓰다가 「없앤 변이」 가 직접 없던 가드 넷을 찾아 더함(3판 시작 뒤 → 4판에서 돎).
    ("U23", "u", LB, [("\t\t\tif avail == 0 {\n", "\t\t\tif avail < 0 {\n")], "덮개 없음 가드 뺌(cvbdUnits B7 — 덮개가 없어도 덮인 셈)", [UR, SD], []),
    ("U24", "u", LB, [("\t\tif !r.detail {\n", "\t\tif false {\n")], "상세 없는 행 가드 뺌(cvbdUnits B6 — 상세 없는 행을 덮개 없이 통과)", [UR, SD], []),
    ("U25", "u", RC, [("\t\t\tif slices.Contains(rec.Missing, cvbdDetailIncomplete) {\n", "\t\t\tif true {\n")], "리포트 미확인 셈 조건 뺌(cvbdCountLine B4 — 모든 기록을 셈)", [RP], []),
    ("U26", "u", RC, [("\t\t\tif slices.Contains(rec.Missing, cvbdHeldUnconfirmed) {\n", "\t\t\tif true {\n")], "리포트 보류 셈 조건 뺌(cvbdCountLine B5 — 모든 기록을 셈)", [RP], []),
    # ── c: 옛 cb 묶음을 새 꼴로(대응표 r1e5-mutations.txt) ──
    ("C1", "c", LB, [("\tif !ok {\n\t\tsl.d.missing = append(sl.d.missing, cvbdDetailIncomplete)\n", "\tif !ok && false {\n\t\tsl.d.missing = append(sl.d.missing, cvbdDetailIncomplete)\n")], "단위 규칙 가드 제거(1판 `if false` 는 ok 미사용 BUILD-FAIL — 2판에서 !ok && false 로)", [CLB, CLA, CCA, UR], []),
    ("C2", "c", LB, [("\t\t\tif avail == 0 {\n\t\t\t\treturn 0, false\n", "\t\t\tif avail <= 1 {\n\t\t\t\treturn 0, false\n")], "경계 한 칸(덮개 하나로 덮인 정상 정정 거부 — 옛 < → <=)", [CLB, CLA, K4T], []),
    ("C3", "c", LB, [("head: !orig[f.FilingID]", "head: false")], "머리 행도 원 공시로 셈(정상 정정 거부 — 옛 N 을 전체 행으로)", [CLB, CLA], []),
    ("C5", "c", LB, [("\tfor _, x := range sl.cb {\n\t\tgot[x.FilingID] = true\n", "\tfor _, x := range decs {\n\t\tgot[x.FilingID] = true\n")], "상세 쪽을 단계 날짜 거름 전으로 — 새 꼴에서는 동등 변이(1판 SURVIVED): got 은 접수번호 거름을 지난 id 로만 조회되고 상세와 행이 같은 접수번호라 더해지는 키는 조회되지 않음. 지키는 것은 U7 · U9b 거름(대응표)", [CLB], []),
    ("C6", "c", ST, [('cvbdDetailIncomplete = "cvbd_detail_incomplete"', 'cvbdDetailIncomplete = "cvbd_detail_incomplet"')], "사유 글자 값 바꿈", [CLB, CLA, CCA, UR], []),
    ("C7", "c", LB, [(UNIT, ""), (UNM, UNIT + UNM)], "두 사유 순서 뒤집기(상세 0건이 새 사유로)", [CLB], []),
    ("C8", "c", OD, [("\t\tfor k, v := range part.Originals { // 안 옮기면 세션 경로에서 원 공시 수가 0 이 되어 상세 전건 대조가 조용히 꺼짐\n\t\t\tout.Originals[k] = append(out.Originals[k], v...)\n\t\t}\n", "")],
     "창 합치기에서 원 공시 칸을 안 옮김(세션 경로에서 원 공시가 전부 머리 행으로 보임)", [UR], []),
    ("C9", "c", OD, [("\t\t\t\tm.Originals[r.StockCode] = append(m.Originals[r.StockCode], r.RceptNo)\n", "")], "목록에서 원 공시 칸을 안 채움", [UR], []),
    ("C10", "c", LB, [("\t\tsl.d.missing = append(sl.d.missing, cvbdDetailIncomplete)\n", "\t\tsl.d.missing = append(sl.d.missing, cvbdDetailIncomplete)\n\t\tsl.cbOK = true\n")], "판정 불가에서도 cbOK 를 세움", [CLB, CLA, CCA, UR], []),
    ("C11", "c", OD, [("\t\t\tif !strings.HasPrefix(r.ReportName, \"[\") {\n", "\t\t\tif true {\n")], "대괄호 머리 행도 원 공시로 분류(정상 정정 거부)", [CLB, CLA], []),
    ("C12", "c", LB, [(" || seen[f.FilingID] {", " {")], "(= U6) 중복 걷기 뺌 — 옛 「원 공시 쪽 행 수」 의 새 꼴", [UD], []),
    ("C13", "c", LB, [("detail: got[f.FilingID]}", "detail: len(got) > 0}")], "상세가 하나라도 있으면 모든 행 확인(한 공시의 상세가 다른 공시 빠짐을 가림 — 옛 「상세 쪽 행 수」 의 새 꼴)", [R3, CLB], []),
    ("C14", "c", LB, [("\t\torig[id] = true\n", "\t\t_ = id\n")], "원 공시를 집합에 안 넣음(전부 머리 행 — 덮개가 늘어남)", [UR], []),
    ("C15", "c", LB, [("\t\tgot[x.FilingID] = true\n", "\t\tgot[x.FilingID[:0]] = true\n")], "상세 접수번호를 한 값으로 뭉갬(정상 입력 거부)", [CLB, R3], []),
    # ── k: r1e4 ──
    ("K3", "k", OD, [("out.Originals[k] = append(out.Originals[k], v...)", "out.Originals[k] = v")], "창 합치기가 원 공시를 덮어씀", [K3T], []),
    ("K4", "k", OD, [('if !strings.HasPrefix(r.ReportName, "[") {', 'if !strings.HasPrefix(r.ReportName, "[기재정정]") {')], "[기재정정] 아닌 머리 행을 원 공시로", [K4T], []),
]


def groups_of(sel):
    names = {g for _, g, *_ in M}
    ids = set()
    for a in sel:
        if a in names:
            ids |= {mid for mid, g, *_ in M if g == a}
        else:
            ids.add(a)
    return ids


def run_all(only):
    start = digest()
    print(f"SOURCE sha256 {start}", flush=True)
    ns["fresh"]()
    v, d = ns["run"]()
    print(f"CONTROL (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("control not GREEN — stop")
    tally, bad = {}, 0
    for mid, g, f, pairs, desc, need, deny in M:
        if only and mid not in only:
            continue
        ns["fresh"]()
        miss = ns["apply"]((mid, f, pairs, desc))
        if miss:
            v, d = "NOT_APPLIED", [miss]
        else:
            v, d = ns["run"]()
        panic = any(x.startswith("PANIC") for x in d)
        ok = v == "CAUGHT" and not panic and all(n in d for n in need) and not any(n in d for n in deny)
        bad += not ok
        tally[v + (" (PANIC)" if panic else "")] = tally.get(v + (" (PANIC)" if panic else ""), 0) + 1
        print(f"{mid} [{g}] {v}{' PANIC' if panic else ''} {'OK' if ok else 'BAD'} | {desc} | {f} | need {need} deny {deny} | 잡은 시험: {', '.join(d) if d else '-'}", flush=True)
    ns["fresh"]()
    v, d = ns["run"]()
    print(f"CONTROL-END (무변이) {v} {d}", flush=True)
    if v != "SURVIVED":
        sys.exit("end control not GREEN — results invalid")
    end = digest()
    print(f"SOURCE sha256 {end} {'unchanged' if end == start else 'CHANGED — results invalid'}", flush=True)
    if end != start:
        sys.exit("source package changed during the run")
    print("합계", " · ".join(f"{k} {v}" for k, v in sorted(tally.items())), "· need/deny/panic 어긋남", bad)


ns["run_all"] = run_all
only = groups_of(args)

if DRY:
    bad = n = 0
    for mid, g, f, reps, *_ in M:
        if only and mid not in only:
            continue
        n += 1
        s = open(os.path.join(PKG, f), encoding="utf-8").read()
        for old, new in reps:
            c = s.count(old)
            if c != 1 or old == new:
                bad += 1
                print("ANCHOR", mid, c, repr(old[:70]))
            s = s.replace(old, new, 1)
    print("dry: 변이", n, "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
sys.argv = [HARN, ROOT] + sorted(only)
ns["main"]()
