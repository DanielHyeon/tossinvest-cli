#!/usr/bin/env python3
# a233 R1 2부(판 표기, D10 111 · 「정정」) 구현자 변이. 2부 브리프 「FLM · 변이」 최소 목록 + 「정정」 의 꼴:
#   S Run 의 판 채움(안 채움 · 메우기만 안 채움 · 상수 글자 · 고정 sha · 오류 삼킴) · rulesStamp(sha 를 다른 바이트에서) · omitempty
#   C 모양 검사 가드 하나씩(nil · 빈 판 · 길이 · 글자 · sha 길이 · sha 16진 · checkStageInput 이 안 부름)
#   P 리포트 줄(삭제 · 한 묶음으로 뭉침 · 「섞임」 조건 >1 → ≥1 · >2 · 판 없는 묶음 안 셈 · 판 없는 단계 안 셈 · 정렬 뒤집기 · 판 없음 조각 삭제)
#   V verify 덧붙임(두 자리 삭제 · 판 없는데 덧붙임) · O stdout 줄(삭제 · 단계 줄 뒤로 · 단계마다 · 다른 판) · L label 자릿수
#   R 적대 리뷰 처분 가드(리포트 모양 검사 · 덧붙임 모양 검사 · 판 만드는 자리 census)
# 틀은 공용 하네스(w2c_mutation/mutate.py — 메모리 상한 6G): 사본에서만 변이 · 무변이 대조군 앞뒤 · 앵커 1회 일치 아니면 NOT_APPLIED ·
# 원본 sha256 불변. 바꾼 것: digest 가 rules/ 하위까지 셈 · 파일 삭제 변이 · 실패 메시지 앞 몇 줄(키 이름 · 「파일 없음」)을 결과에 실음.
# 실행: python3 -I <this> <워크트리 루트> [--dry] [변이 id ...]   (실호출 0 — 시험은 가짜 전송 · 가짜 시계만 씀)
import hashlib, os, re, subprocess, sys

ROOT = os.path.abspath(sys.argv[1])
HARN = os.path.join(ROOT, "openspec/changes/a233-value-and-trend-lanes-paper-compared/analysis/harness/w2c_mutation/mutate.py")
src = open(HARN, encoding="utf-8").read()
assert "MEMCAP" in src and "MemoryMax=" in src, "base harness has no memory cap — refuse to run"
assert src.rstrip().endswith("\nmain()"), "harness tail changed"
DRY = "--dry" in sys.argv
sys.argv = [HARN, ROOT] + [a for a in sys.argv[2:] if a != "--dry"]
ns = {"__name__": "r1_mut"}
exec(compile(src.rstrip()[: -len("main()")], HARN, "exec"), ns)
ns["MUT"] = os.path.join(ROOT, "tools", f"a233-r1p2-mut-{os.getpid()}")
ns["STALE_PREFIX"] = "a233-r1p2-mut-"
PKG = ns["PKG"]
RULES = "rules/rules-2026-12-13.json"
DELETE = "DELETE"


def digest():
    # 원본 패키지 무변이 확인 — rules/ 하위 파일까지(공용 틀은 맨 위 파일만 셈).
    h = hashlib.sha256()
    for dp, dns, fns in sorted(os.walk(PKG)):
        dns.sort()
        for n in sorted(fns):
            fp = os.path.join(dp, n)
            h.update(os.path.relpath(fp, PKG).encode()); h.update(open(fp, "rb").read())
    return h.hexdigest()


base_apply = ns["apply"]


def apply(m):
    # 파일 삭제 변이(F06)만 따로 — 나머지는 공용 앵커 규칙(정확히 한 번).
    # 쌍 가운데 세 칸짜리 (파일, 옛, 새) 는 다른 파일에 넣음(G12 — 두 파일에 걸친 변이).
    if m[2] != DELETE and any(len(p) == 3 for p in m[2]):
        for p in m[2]:
            f, old, new = p if len(p) == 3 else (m[1],) + tuple(p)
            bad = base_apply((m[0], f, [(old, new)], m[3]))
            if bad:
                return bad
        return None
    if m[2] == DELETE:
        p = os.path.join(ns["MUT"], m[1])
        if not os.path.isfile(p):
            return f"{m[0]}: {m[1]} not in copy"
        os.remove(p)
        return None
    return base_apply(m)


MSG = re.compile(r"(rules|규칙 판|섞임|want|got|stdout)")


def run():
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
    # 실패 메시지 앞 네 줄(TestRules* 출력에서) — 키 이름을 찍었는지 결과에 남김.
    msgs = []
    for l in out.splitlines():
        s = l.strip()
        if s.startswith(("rules_stamp_test.go:", "rules_dump_test.go:")) and MSG.search(s):
            msgs.append("MSG " + s[:170])
        if len(msgs) == 4:
            break
    return "CAUGHT", fails + (["PANIC " + panic[0]] if panic else []) + msgs


ns["digest"], ns["apply"], ns["run"] = digest, apply, run

ST = "state.go"
RS = "rules_stamp.go"
RP = "report.go"
VF = "verify.go"
RC = "run_cmd.go"
FILL = "in.Rules = &stamp //"
CK = "checkRulesStamp"
M = [
    # --- S: Run 의 판 채움 · rulesStamp · omitempty ---
    ("S01", ST, [(FILL, "_ = &stamp //")], "Run 이 판을 안 채움"),
    ("S02", ST, [(FILL, "if r.day == day { in.Rules = &stamp }; _ = 0 //")], "메우기 단계만 안 채움(목표 날짜만 채움)"),
    ("S03", ST, [(FILL, "in.Rules = &RulesStamp{Edition: stamp.Edition} //")], "판 글자만(sha 빈 값)"),
    ("S04", ST, [(FILL, 'in.Rules = &RulesStamp{Edition: stamp.Edition, SHA256: strings.Repeat("0", 64)} //')], "판 글자 + 고정 sha"),
    ("S05", RS, [("sum := sha256.Sum256(b)", "sum := sha256.Sum256([]byte(rulesMirrorEdition + string(b[:0])))")], "sha 를 판 글자 바이트에서 계산"),
    ("S06", ST, [("\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n\tfor _, r := range todo {", "\tstamp, _ := stageRulesStamp()\n\tfor _, r := range todo {")], "Run 이 판 오류를 삼킴"),
    ("S07", ST, [('`json:"rules,omitempty"`', '`json:"rules"`')], "omitempty 제거"),
    ("S08", RC, [("\tstamp, err := stageRulesStamp()\n\tif err != nil {\n\t\treturn err\n\t}\n", "\tstamp, _ := stageRulesStamp()\n")], "runCommand 가 판 오류를 삼킴(Run 이 먼저 같은 오류로 멈춤 — 동등 예상)"),
    # --- C: 모양 검사 가드 ---
    ("C01", RS, [("\tif s == nil {\n\t\treturn nil\n\t}\n\tswitch {\n\tcase s.Edition == \"\":", "\tswitch {\n\tcase s.Edition == \"\":")], "nil(옛 기록) 통과 가드 제거"),
    ("C02", RS, [('case s.Edition == "":', 'case false && s.Edition == "":')], "빈 판 글자 가드 제거"),
    ("C03", RS, [("case len(s.Edition) > rulesEditionMax:", "case false && len(s.Edition) > rulesEditionMax:")], "판 글자 길이 가드 제거"),
    ("C04", RS, [('case strings.Trim(s.Edition, ', 'case false && strings.Trim(s.Edition, ')], "판 글자 글자 가드 제거"),
    ("C05", RS, [("case len(s.SHA256) != sha256.Size*2:", "case false && len(s.SHA256) != sha256.Size*2:")], "sha 길이 가드 제거"),
    ("C06", RS, [('case strings.Trim(s.SHA256, ', 'case false && strings.Trim(s.SHA256, ')], "sha 16진 가드 제거"),
    ("C07", ST, [("return checkRulesStamp(in.Rules, m, day, stage)", "return nil")], "checkStageInput 이 판 모양을 안 봄"),
    ("C08", RS, [("const rulesEditionMax = 32", "const rulesEditionMax = 33")], "판 글자 상한 32 → 33"),
    # --- P: 리포트 줄 ---
    ("P01", RP, [('%d주)\\n%s\\n\\n", asOf, r.start, r.last, weeks/7, rulesLine)', '%d주)\\n\\n", asOf, r.start, r.last, weeks/7)\n\t_ = rulesLine')], "리포트 판 줄 삭제"),
    ("P02", RS, [("\t\tcount[*s]++\n", "\t\tcount[RulesStamp{}]++\n")], "판별 수를 한 묶음으로 뭉침"),
    ("P03", RS, [("if len(parts) > 1 {", "if len(parts) >= 1 {")], "섞임 조건 > 1 → ≥ 1"),
    ("P04", RS, [("if len(parts) > 1 {", "if len(parts) > 2 {")], "섞임 조건 > 1 → > 2"),
    ("P05", RS, [("if len(parts) > 1 {", "if len(keys) > 1 {")], "섞임에서 판 없는 묶음을 안 셈"),
    ("P06", RS, [("\t\t\tnone++\n\t\t\tcontinue", "\t\t\tcontinue")], "판 없는 단계를 안 셈"),
    ("P07", RS, [("return strings.Compare(a.SHA256, b.SHA256)", "return strings.Compare(b.SHA256, a.SHA256)")], "같은 판 글자에서 sha 정렬 뒤집기"),
    ("P08", RS, [("if c := strings.Compare(a.Edition, b.Edition); c != 0 {", "if c := strings.Compare(b.Edition, a.Edition); c != 0 {")], "판 글자 정렬 뒤집기"),
    ("P09", RS, [("\tif none > 0 {\n\t\tparts = append(parts,", "\tif false && none > 0 {\n\t\tparts = append(parts,")], "판 기록 없음 조각 삭제"),
    # --- V: verify 덧붙임 ---
    ("V01", VF, [("firstDiff(i, got[i], stored[i]), rulesStampNote(stored[0]))", 'firstDiff(i, got[i], stored[i]), "")')], "verify 덧붙임 삭제(바이트 다름)"),
    ("V02", VF, [("err, rulesStampNote(stored[0]))", 'err, "")')], "verify 덧붙임 삭제(다시 계산 실패)"),
    ("V03", RS, [('\tif json.Unmarshal(inRaw, &in) != nil || in.Rules == nil || checkRulesStamp(', '\tif json.Unmarshal(inRaw, &in) == nil && in.Rules == nil {\n\t\treturn " — 이 단계에 찍힌 규칙 판 없음"\n\t}\n\tif json.Unmarshal(inRaw, &in) != nil || in.Rules == nil || checkRulesStamp(')], "판이 없는데 덧붙임"),
    # --- O: stdout 줄 ---
    ("O01", RC, [('fmt.Fprintf(stdout, "run: 규칙 판 %s\\n", stamp.label())', "_ = stamp.label()")], "stdout 판 줄 삭제"),
    ("O02", RC, [('\t\tif i == 0 {\n\t\t\tfmt.Fprintf(stdout, "run: 규칙 판 %s\\n", stamp.label())\n\t\t}\n\t\tfmt.Fprintf(stdout, "run: %s %s %s 씀\\n", m, day, st)\n',
                  '\t\tfmt.Fprintf(stdout, "run: %s %s %s 씀\\n", m, day, st)\n\t\tif i == 0 {\n\t\t\tfmt.Fprintf(stdout, "run: 규칙 판 %s\\n", stamp.label())\n\t\t}\n')], "판 줄을 단계 줄 뒤로"),
    ("O03", RC, [("\t\tif i == 0 {\n", "\t\tif i >= 0 {\n")], "판 줄을 단계마다"),
    ("O04", RC, [("stamp.label())", 'RulesStamp{Edition: stamp.Edition, SHA256: strings.Repeat("0", 64)}.label())')], "stdout 판이 쓴 판과 다름"),
    # --- R: 적대 리뷰 처분으로 더한 가드 ---
    ("R01", RP, [("checkRulesStamp(l.in.Rules, m, l.ref.day, l.ref.stage)", "checkRulesStamp(nil, m, l.ref.day, l.ref.stage)")], "리포트가 판 모양을 안 봄(줄바꿈 판 글자가 리포트에 실림)"),
    ("R02", RS, [(' || checkRulesStamp(in.Rules, "", "", "") != nil {', " {")], "verify 덧붙임이 모양 틀린 판을 옮겨 적음"),
    ("R03", "universe.go", [("const (\n\t// universeBatch", "var _ = stageRulesStamp\n\nconst (\n\t// universeBatch")], "판을 만드는 이름을 Run · runCommand 밖에서 씀"),
    # --- L: label ---
    ("L01", RS, [("if len(h) > 12 {\n\t\th = h[:12]", "if len(h) > 11 {\n\t\th = h[:11]")], "label sha 앞 12 → 11 자"),
]
F01 = None
ns["M"] = M
if DRY:
    bad = 0
    for mid, f, reps, _ in M:
        p = os.path.join(PKG, f)
        if reps == DELETE:
            if not os.path.isfile(p):
                bad += 1
                print("MISSING", mid, f)
            continue
        for r in reps:
            f2, a, b = r if len(r) == 3 else (f,) + tuple(r)
            s = open(os.path.join(PKG, f2), encoding="utf-8").read()
            if s.count(a) != 1 or a == b:
                bad += 1
                print("ANCHOR", mid, s.count(a), repr(a[:70]))
    print("dry: 변이", len(M), "· 앵커 어긋남", bad)
    sys.exit(1 if bad else 0)
ns["main"]()
