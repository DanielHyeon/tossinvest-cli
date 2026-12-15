#!/usr/bin/env python3
# a233 로트 D 둘째 묶음 A/B(브리프 r1d2 「증명 · 기록」): 경계 ③↔④ · ④↔⑤ · ⑤↔⑥. 옛 쪽 · 새 쪽 둘 다 인자로 준 커밋(git archive) — 작업 트리를 안 씀.
# r1m_ab/ab.py 를 고치지 않고 읽어 그 안의 prep · run · stamp · 계측(TESTF)만 씀(r1d_ab 와 같은 방법). 새 쪽에만 있는 시험 파일은 뺌(두 쪽이 같은 시험 집합).
# 두 쪽에 다 있지만 바이트가 다른 시험 파일(픽스처 · 기대 문자열 고침)은 새 바이트로 돎 — 그 이름을 찍음.
# 판정(경계마다):
#   c4(③ ↔ ④): 판 같음 · signals · inputs · accounts · 리포트 전부 바이트 동일(④ 는 전송 층 · 클라이언트 설정만 — 단계 산출물 불변).
#   c5(④ ↔ ⑤): signals · inputs · accounts 바이트 동일. 리포트는 「개장 지연(open_delayed)」 줄 하나만 다름 — 옛 줄의 시장별 A 수를 읽어 새 줄 꼴
#     (「KR A n · US A n (레인 B …)」)로 바꾸면 바이트 동일이어야 하고, 옛 줄의 B · B-noavg 수는 전부 0 이어야 함(구조상 늘 0 이라는 주장을 실측).
#   c6(⑤ ↔ ⑥): signals · inputs 바이트 동일. accounts 가 다른 단계는 새 사건(exit_unavailable · bar_malformed_no_valid_bar)과 그 보류 집계
#     (hold_counts 의 「<시장>:bar_malformed_no_valid_bar」)만 더해진 것이어야 함 — 새 쪽에서 그 둘을 빼면 옛 쪽과 같아야 함(그 밖은 BAD).
#     리포트는 「지연 손절」 줄(옛 꼴 → 새 꼴, 지연 손절 수는 같아야 함)과, 새 사건이 있는 시험이면 「청산 판정 불가」 줄만 다를 수 있음.
#     고가 < 저가 봉이 든 기존 시험은 0(r1d2-barscan.txt) — 그러므로 위 밖의 차이는 전부 BAD.
#   공통: 맵 순회로 순번이 섞인 묶음은 정규화한 바이트의 다중집합이 같으면 「순서만 다름」.
#   (r1d2 판 1 뒤 고침) 「순서만 다름」 을 c4 만이 아니라 모든 경계에 적용 — 리포트는 한쪽 정규형(norm_side)의 다중집합으로. 판 1 에서 c5 · c6 의
#     TestW3cbBadRecordValuesFailReport 단계 6 개(c4 에서 순서만 다름으로 판정된 바로 그 순번)와 c5 리포트 4 개가 이 이유로 BAD 였음.
#   c5 의 TestR1dReportOpenDelayedLine 은 커밋 ⑤ 가 픽스처의 B 사건 하나를 뺐으므로, 옛 쪽에서 그 사건(과 B 의 보류 집계 한 칸)을 빼면 새 쪽과
#     같아야 하고(strip_fixture5), 리포트는 옛 줄의 B 칸을 버린 정규형이 같아야 함 — 그 시험만, 그 사건만 귀속.
# 실행: python3 -I <this> <워크트리 루트> <옛 커밋> <새 커밋> <c4|c5|c6>   — 사본 <워크트리>/tools/a233-r1m-ab-{old,new}-<pid>, 끝에 지움. 메모리 상한 6G(r1m_ab run).
import json, os, re, shutil, sys, tempfile
from collections import Counter

HERE = os.path.dirname(os.path.abspath(__file__))
BASEH = os.path.join(HERE, "..", "r1m_ab", "ab.py")
WT, OLD, NEW, STEP = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3], sys.argv[4]
assert STEP in ("c4", "c5", "c6"), STEP
sys.argv = [BASEH, WT, OLD, "extract"]
src = open(BASEH, encoding="utf-8").read()
assert src.rstrip().endswith("\nmain()"), "r1m_ab tail changed"
ns = {"__name__": "r1d2_ab", "__file__": BASEH}
exec(compile(src.rstrip()[: -len("main()")], BASEH, "exec"), ns)

# ── 계측: 단계 · 리포트마다 만든 시험 이름(r1d_ab 와 같은 runtime.Callers 방식) ──
T = ns["TESTF"]
IMP = 'import (\n\t"fmt"\n'
RHOOK = "\tabReport = func(s string) {\n\t\tabRep++\n"
SHOOK = "\t\tabSeq++\n\t\tdst := filepath.Join(out, fmt.Sprintf(\"%06d\", abSeq))\n\t\tif err := os.MkdirAll(dst, 0o700); err != nil {\n\t\t\tpanic(err)\n\t\t}\n"
assert T.count(IMP) == 1 and T.count(RHOOK) == 1 and T.count(SHOOK) == 1, "TESTF anchors changed"
NAMEFN = '''
// abTestName 은 호출 사슬에서 맨 바깥 TestX 이름임(시험 고루틴 밖이면 「?」).
func abTestName() string {
	name := "?"
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	for {
		f, more := fr.Next()
		fn := f.Function[strings.LastIndex(f.Function, "/")+1:]
		if parts := strings.SplitN(fn, ".", 3); len(parts) >= 2 && strings.HasPrefix(parts[1], "Test") {
			name = parts[1]
		}
		if !more {
			break
		}
	}
	return name
}
'''
RNAME = '''\t\tif err := os.MkdirAll(out+"-rnames", 0o700); err != nil {
\t\t\tpanic(err)
\t\t}
\t\tif err := os.WriteFile(filepath.Join(out+"-rnames", fmt.Sprintf("R%06d", abRep)), []byte(abTestName()), 0o600); err != nil {
\t\t\tpanic(err)
\t\t}
'''
SNAME = '''\t\tif err := os.WriteFile(filepath.Join(dst, "NAME"), []byte(abTestName()), 0o600); err != nil {
\t\t\tpanic(err)
\t\t}
'''
ns["TESTF"] = (T.replace(IMP, 'import (\n\t"fmt"\n\t"runtime"\n').replace(RHOOK, RHOOK + RNAME).replace(SHOOK, SHOOK + SNAME)) + NAMEFN

NR = "이 기간 기록 없음"
# ⑤ 옛 줄 · 새 줄(수만 자리표시)
OLD5 = re.compile(r"^- 개장 지연\(open_delayed\): KR (A (\d+) · B (\d+) · B-noavg (\d+)|" + NR + r") · US (A (\d+) · B (\d+) · B-noavg (\d+)|" + NR + r")$", re.M)
TAIL5 = " (레인 B 지정가 주문은 지연 개장일에도 개장 뒤 봉에서 그대로 잼 — 이 줄에 세지 않음)"
# ⑥ 옛 줄 · 새 줄
OLD6 = re.compile(r"^- 지연 손절 (\d+)건 \((KR (?:\d+|" + NR + r") · US (?:\d+|" + NR + r"))\) — 분봉 결손 구간의 손절은 잡지 못한다 \(값이 깨진 분봉을 버린 기록 minute_invalid \d+건\)$", re.M)
NEW6 = re.compile(r"^- 지연 손절 (\d+)건 \((KR (?:\d+|" + NR + r") · US (?:\d+|" + NR + r"))\) — stop_delayed\(기록 코드 delayed_stop\) — 분봉 결손 구간의 손절은 잡지 못한다 · "
                  r"결함 봉\(bar_malformed — 기록 코드 minute_invalid, 시장 · 날 · 종목마다 한 번\): .* · 결함 봉 뒤 그날 유효 봉 없이 끝난 보유\(bar_malformed_no_valid_bar\): .*$", re.M)
EXIT6 = re.compile(r"^- 청산 판정 불가\(exit_unavailable — .*$", re.M)
NOVALID = "bar_malformed_no_valid_bar"


def norm_side(x, old_side, cnt, name, fixture_b_ok=False):
    """리포트 한쪽을 그 경계가 허용한 차이를 지운 꼴로 — 허용 꼴이 어긋나면 None. 짝 비교 · 다중집합 비교가 같이 씀."""
    t = x.decode()
    if STEP == "c5":
        if not old_side:
            return t if t.count("- 개장 지연(open_delayed)") == 1 else None
        ms = OLD5.findall(t)
        if len(ms) != 1:
            return None
        m = ms[0]
        if any(v not in ("", "0") for v in (m[2], m[3], m[6], m[7])):
            cnt["old_open_delayed_B_nonzero"] += 1
            cnt["old_open_delayed_B_nonzero_in:" + name] += 1
            if not fixture_b_ok:
                return None
        if any(v not in ("", "0") for v in (m[1], m[5])):
            cnt["open_delayed_A_nonzero"] += 1
        kr = NR if m[0] == NR else "A " + m[1]
        us = NR if m[4] == NR else "A " + m[5]
        return OLD5.sub(lambda _: f"- 개장 지연(open_delayed): KR {kr} · US {us}{TAIL5}", t)
    if STEP == "c6":
        rx = OLD6 if old_side else NEW6
        ms = rx.findall(t)
        if len(ms) != 1:
            return None
        if not old_side and re.search(r"KR 봉 [1-9]|US 봉 [1-9]|계좌·종목·날 [1-9]", t):
            cnt["report_defect_line_nonzero"] += 1
            cnt["report_defect_line_nonzero_in:" + name] += 1
        # 지연 손절 수 · 시장 칸은 자리표시에 남겨 옛 · 새가 같아야 함
        return rx.sub(lambda m: f"<DELAYED {m.group(1)} {m.group(2)}>", t)
    return t


# c5 에서 시험 픽스처가 바뀐 시험(r1d_gap_test.go — B 계좌 open_delayed 보류 사건 하나를 뺌, 커밋 ⑤). 그 시험만 그 사건으로 귀속함.
FIXTURE5 = {"TestR1dReportOpenDelayedLine"}


def strip_fixture5(raw):
    """옛 accounts.json 에서 ⑤ 픽스처가 뺀 사건(B · KR · Q · held · open_delayed)과 B 의 그 보류 집계 한 칸을 뺀 정규형."""
    v = json.loads(raw)
    gone = 0

    def walk(x):
        nonlocal gone
        if isinstance(x, dict):
            for k, w in list(x.items()):
                if isinstance(w, list):
                    keep = []
                    for e in w:
                        if isinstance(e, dict) and e.get("account") == "B" and e.get("symbol") == "Q" and e.get("kind") == "held" and e.get("reason") == "open_delayed":
                            gone += 1
                            continue
                        keep.append(e)
                    x[k] = keep
                walk(x[k])
        elif isinstance(x, list):
            for w in x:
                walk(w)
    walk(v)
    for a in v.get("accounts", []) if isinstance(v, dict) else []:
        hc = a.get("hold_counts") if isinstance(a, dict) else None
        if a.get("id") == "B" and isinstance(hc, dict) and "KR:open_delayed" in hc:
            hc["KR:open_delayed"] -= 1
            if hc["KR:open_delayed"] == 0:
                del hc["KR:open_delayed"]
    return json.dumps(v, sort_keys=True) if gone == 1 else None


def strip_new_events(raw):
    """accounts.json 에서 새 사건과 그 보류 집계를 뺀 정규형 + 뺀 수."""
    v = json.loads(raw)
    n = 0

    def walk(x):
        nonlocal n
        if isinstance(x, dict):
            hc = x.get("hold_counts")
            if isinstance(hc, dict):
                for k in [k for k in hc if k.endswith(":" + NOVALID)]:
                    del hc[k]
            for k, w in list(x.items()):
                if isinstance(w, list):
                    keep = []
                    for e in w:
                        if isinstance(e, dict) and e.get("kind") == "exit_unavailable" and e.get("reason") == NOVALID:
                            n += 1
                            continue
                        keep.append(e)
                    x[k] = keep
                walk(x[k])
        elif isinstance(x, list):
            for w in x:
                walk(w)
    walk(v)
    return json.dumps(v, sort_keys=True), n


def main():
    git = ns["git"]
    head0 = git("rev-parse", "HEAD").strip()
    tmp = tempfile.mkdtemp(prefix="r1d2ab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        ns["BASE"] = OLD
        old, _ = ns["prep"]("old", None); dirs.append(old)
        old_tests = {n for n in os.listdir(old) if n.endswith("_test.go")}
        ns["BASE"] = NEW
        new, dropped = ns["prep"]("new", None, old_tests); dirs.append(new)
        print("step", STEP, "· old", OLD, "· new", NEW, "· HEAD", head0.decode(), "· 새 쪽에서 뺀 시험 파일", dropped)
        changed = [n for n in sorted(old_tests) if n != "zz_r1mab_test.go" and open(os.path.join(old, n), "rb").read() != open(os.path.join(new, n), "rb").read()]
        print("두 쪽이 바이트가 다른 시험 파일(새 쪽은 새 바이트로 돎):", changed)
        (oed, osha), (ned, nsha) = ns["stamp"](old), ns["stamp"](new)
        print(f"판 옛 {oed} {osha[:12]} · 새 {ned} {nsha[:12]}")
        assert (oed, osha) == (ned, nsha), "stamp differs — no mirror change in this batch"
        res = {}
        for tag, d in (("old", old), ("new", new)):
            o = os.path.join(tmp, tag); os.makedirs(o)
            rc, tail = ns["run"](d, o)
            print(f"{tag}: go test rc {rc}")
            if rc != 0:
                print(tail)
                sys.exit(f"{tag} go test failed — results invalid")
            res[tag] = o
        rd = lambda *p: open(os.path.join(*p), "rb").read()
        a, b = sorted(os.listdir(res["old"])), sorted(os.listdir(res["new"]))
        sa, sb = [x for x in a if not x.startswith("R")], [x for x in b if not x.startswith("R")]
        ra, rb = [x for x in a if x.startswith("R")], [x for x in b if x.startswith("R")]
        print("stages old", len(sa), "new", len(sb), "· reports old", len(ra), "new", len(rb))
        assert sa == sb and ra == rb, "stage/report count differs"
        cnt = Counter()
        bad, attributed = [], []
        novalid_tests = set()
        for k in sa:
            pa, pb = os.path.join(res["old"], k), os.path.join(res["new"], k)
            cnt["stages"] += 1
            name = rd(pb, "NAME").decode()
            if rd(pa, "REL") != rd(pb, "REL"):
                bad.append((k, "REL", name)); continue
            for f in ("inputs.json", "signals.json"):
                if rd(pa, f) == rd(pb, f):
                    cnt[f + "_same"] += 1
                else:
                    bad.append((k, f, rd(pa, "REL").decode(), name))
            aa, ab = rd(pa, "accounts.json"), rd(pb, "accounts.json")
            if aa == ab:
                cnt["accounts_same"] += 1
            elif STEP == "c5" and name in FIXTURE5 and strip_fixture5(aa) == json.dumps(json.loads(ab), sort_keys=True):
                cnt["accounts_fixture5_attributed"] += 1
                attributed.append((k, "accounts — 픽스처에서 뺀 B 사건", rd(pa, "REL").decode(), name))
            elif STEP == "c6":
                na, _ = strip_new_events(aa)
                nb, nn = strip_new_events(ab)
                if na == nb and nn > 0:
                    cnt["accounts_novalid_attributed"] += 1
                    cnt["novalid_events"] += nn
                    novalid_tests.add(name)
                    attributed.append((k, "accounts", rd(pa, "REL").decode(), name, nn))
                else:
                    bad.append((k, "accounts", rd(pa, "REL").decode(), name))
            else:
                bad.append((k, "accounts", rd(pa, "REL").decode(), name))
        for k in ra:
            cnt["reports"] += 1
            xa, xb = rd(res["old"], k), rd(res["new"], k)
            name = rd(res["new"] + "-rnames", k).decode()
            if STEP == "c4":
                if xa == xb:
                    cnt["reports_same"] += 1
                else:
                    bad.append((k, "report", name))
                continue
            fx = STEP == "c5" and name in FIXTURE5
            na, nb = norm_side(xa, True, cnt, name, fx), norm_side(xb, False, cnt, name)
            if na is None or nb is None:
                bad.append((k, "report: changed line missing / misplaced / count differs", name)); continue
            if na == nb:
                cnt["reports_same_after_line"] += 1
                if fx:
                    attributed.append((k, "report — 픽스처에서 뺀 B 사건(옛 줄 B 칸만)", name))
            elif STEP == "c6" and name in novalid_tests and EXIT6.sub("", na) == EXIT6.sub("", nb):
                cnt["reports_exit_line_attributed"] += 1
                attributed.append((k, "report 청산 판정 불가 줄", name))
            else:
                bad.append((k, "report", name))
        if bad:
            # 맵 순회로 순번이 섞인 묶음 — 정규화 바이트의 다중집합이 같으면 순서만 다름(r1m_ab 와 같은 허용).
            keys = [x[0] for x in bad]

            def bag(root, is_old):
                out = []
                for k in keys:
                    if k.startswith("R"):
                        nm = rd(res["new"] + "-rnames", k).decode()
                        out.append((str(norm_side(rd(root, k), is_old, Counter(), nm, STEP == "c5" and nm in FIXTURE5)).encode(),))
                    else:
                        out.append(tuple(rd(root, k, n) for n in ("REL", "inputs.json", "signals.json", "accounts.json")))
                return sorted(out)
            # 픽스처 귀속이 못 되는 accounts 차이가 섞이면 다중집합 비교를 안 함(순서 문제가 아닌 차이를 가리지 않게).
            if all(x[1] in ("inputs.json", "report") for x in bad) and bag(res["old"], True) == bag(res["new"], False):
                cnt["permuted_same_bytes"] = len(bad)
                print("갈린 순번(맵 순회 순서 — 다중집합 동일):", " ".join(keys))
                bad = []
        cnt["BAD"] = len(bad)
        print(json.dumps(dict(sorted(cnt.items())), ensure_ascii=False))
        print("귀속한 차이:", len(attributed), "· 새 사건이 나온 시험:", sorted(novalid_tests))
        for x in attributed[:40]:
            print("  ATTR", x)
        for x in bad[:30]:
            print("BAD", x)
        head1 = git("rev-parse", "HEAD").strip()
        print("HEAD 시작 = 끝:", head0 == head1)
        sys.exit(1 if bad or head0 != head1 else 0)
    finally:
        for d in dirs:
            shutil.rmtree(d, ignore_errors=True)
        if os.environ.get("A233_AB_KEEP") == "1":
            print("남긴 산출:", tmp)
        else:
            shutil.rmtree(tmp, ignore_errors=True)


main()
