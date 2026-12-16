#!/usr/bin/env python3
# a233 r1e6 A/B — 「판정 불변」 의 증거(브리프 r1e6 5번). r1e5_ab/ab.py 를 고치지 않고 읽어 계측(시험 이름 · prep · run · stamp)만 씀.
# 옛 쪽 = 인자로 준 커밋, 새 쪽 = 인자로 준 커밋(git archive) 또는 「worktree」.
# 판정(r1e5 판보다 좁힘):
#   - 단계 수 · REL 같음. signals · accounts 는 바이트 동일(아니면 BAD).
#     단 accounts.json 의 inputs_sha256 은 inputs.json 바이트의 해시(state.go stageInputsHash)라 새 칸이 0 이 아닌 단계에서는 반드시 갈림 —
#     그 단계에서 inputs 가 새 칸만 다르고 accounts 가 inputs_sha256 만 다르면 BAD 가 아니라 「accounts_sha_follows_new_field」 로 따로 셈(본 판의 기대값 0).
#   - inputs 가 다르면 JSON 으로 풀어, 레인 A 논리 손절 기록(lane_a_logic_stops)의 새 칸 cvbd_covered_by_amendment 만 다를 때만 「새 칸 자리」 로 셈.
#     레인 B 기록 · missing · logic_stop · 후보 logic_stop 이 다르면 BAD(r1e6 은 판정 · 기록 규칙을 안 바꿈).
#   - 리포트: 옛 쪽에서 옛 셈 줄 한 줄(「(레인 B — 종목·일 기록)」), 새 쪽에서 새 셈 줄 두 줄(레인 B · 레인 A 논리 손절)을 지우면 바이트 동일이어야 함.
#   - 맵 순회로 순번이 섞인 묶음은 r1e5 판과 같은 다중집합 비교(정규화한 바이트).
# 새 쪽에만 있는 시험 파일은 빼되, r1e6_report_test.go 는 남기고 그 Test 함수만 이름을 바꿔 안 돌게 함
# (바뀐 r1e5_cb_test.go 의 TestR1e5ReportCounts 가 그 파일의 도우미 r1e6Line 을 씀 — 빼면 새 쪽이 빌드 안 됨).
# 양성 대조군 둘:
#   A233_AB_PERTURB=1 — 새 쪽 사본의 레인 A 덮임 기록을 sl.covered+1 로 바꿈. 첫 판(r1e6-ab-positive-control.txt)에서 자리 0 —
#     스위트의 단계 산출물 중 laneALogicKR 을 지나 공개된 단계가 하나도 없음(레인 A 기록이 든 19 단계는 시험이 합성해 쓴 것)을 드러냄(계측의 맹점).
#   A233_AB_SCENE=1 — 두 사본 모두에 같은 장면 시험(zz_r1e6ab_scene_test.go, 사본 전용)을 넣음: 원 공시 + 정정본(상세 = 정정본)을 레인 A 조립기
#     (assembleLaneALogic — l1tLogicKR)로 조립한 StageInput 을 writeSynth 로 공개. 옛 쪽은 새 칸이 없고 새 쪽은 덮임 1 → 자리 1 이 떠야 함.
# 실행: python3 -I <this> <워크트리 루트> <옛 커밋> <새 커밋|worktree>
import collections, json, os, re, subprocess, sys, tempfile, shutil

HERE = os.path.dirname(os.path.abspath(__file__))
R5 = os.path.join(HERE, "..", "r1e5_ab", "ab.py")
WT, OLD, NEW = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
src5 = open(R5, encoding="utf-8").read()
assert src5.rstrip().endswith("\nmain()"), "r1e5_ab tail changed"
g5 = {"__name__": "r1e6_ab", "__file__": os.path.abspath(R5)}
exec(compile(src5.rstrip()[: -len("main()")], R5, "exec"), g5)
ns = g5["ns"]

OLDLINE = re.compile(r"^- 전환사채 발행결정 확인\(레인 B — 종목·일 기록\): .*\n", re.M)
NEWLINES = re.compile(r"^- 전환사채 발행결정 확인\(레인 (B|A 논리 손절) — 종목·일 합 / 서로 다른 종목 수\): .*\n", re.M)
NEWFIELD = "cvbd_covered_by_amendment"
KEEP = "r1e6_report_test.go"
PERTURB = os.environ.get("A233_AB_PERTURB") == "1"
PANCHOR = "\trec.CBCovered = sl.covered //"
SCENE = os.environ.get("A233_AB_SCENE") == "1"
SCENEF = """package main

import "testing"

// 사본 전용 A/B 장면(r1e6 양성 대조군): 레인 A 조립기를 지난 단계 하나를 공개함 — 지어낸 값뿐.
func TestZZR1e6ABScene(t *testing.T) {
	d := l1tKRDocs(t, [2]string{l1tCorpS, l1tSymS})
	d.docs["list 1"] = laneBCBPage(t, laneBCBUnrelated,
		[4]string{l1tCorpS, l1tSymS, laneBCBName, "20260520000007"}, [4]string{l1tCorpS, l1tSymS, "[기재정정]" + laneBCBName, "20260521000007"})
	d.docs["cvbd "+l1tCorpS] = laneBCvbd(t, l1tCorpS, [2]string{"20260521000007", r1e5Small})
	in := l1tLogicKR(t, d)
	root := t.TempDir()
	writeSynth(t, root, MarketKR, "2027-01-04", StageFills, synthStage{})
	writeSynth(t, root, MarketKR, "2027-01-04", stageSignals, synthStage{in: in})
}
"""


def rec_diff(a, b):
    """새 칸(레인 A 기록의 덮임 수)만 다른지 — (자리 목록, 그 밖도 다른가)."""
    ja, jb = json.loads(a), json.loads(b)
    sites = []
    ra, rb = ja.get("lane_a_logic_stops") or [], jb.get("lane_a_logic_stops") or []
    if len(ra) != len(rb):
        return sites, True
    for x, y in zip(ra, rb):
        if x.get(NEWFIELD, 0) != y.get(NEWFIELD, 0):
            sites.append(f"lane_a_logic_stops {x.get('symbol')}: {NEWFIELD} {x.get(NEWFIELD, 0)} → {y.get(NEWFIELD, 0)}")
        xx, yy = dict(x), dict(y)
        xx.pop(NEWFIELD, None); yy.pop(NEWFIELD, None)
        if xx != yy:
            return sites, True
    ja.pop("lane_a_logic_stops", None); jb.pop("lane_a_logic_stops", None)
    return sites, ja != jb


def keep_helpers(new):
    """새 쪽에 r1e6_report_test.go 를 되살리되 Test 함수는 돌지 않게 이름만 바꿈."""
    if NEW == "worktree":
        s = open(os.path.join(ns["PKG"], KEEP), encoding="utf-8").read()
    else:
        s = ns["git"]("show", f"{NEW}:tools/a233-lane-paper-compare/{KEEP}").decode()
    n = len(re.findall(r"^func Test", s, re.M))
    s = re.sub(r"^func Test", "func abOffTest", s, flags=re.M)
    open(os.path.join(new, KEEP), "w", encoding="utf-8").write(s)
    return n


def perturb(new):
    p = os.path.join(new, "assemble_lanea_logic.go")
    s = open(p, encoding="utf-8").read()
    assert s.count(PANCHOR) == 1, "perturb anchor"
    open(p, "w", encoding="utf-8").write(s.replace(PANCHOR, "\trec.CBCovered = sl.covered + 1 //"))


def main():
    git = ns["git"]
    head0 = git("rev-parse", "HEAD").strip()
    tmp = tempfile.mkdtemp(prefix="r1e6ab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        ns["BASE"] = OLD
        old, _ = ns["prep"]("old", None); dirs.append(old)
        old_tests = {n for n in os.listdir(old) if n.endswith("_test.go")}
        if NEW == "worktree":
            new, dropped = ns["prep"]("new", ns["PKG"], old_tests)
        else:
            ns["BASE"] = NEW
            new, dropped = ns["prep"]("new", None, old_tests)
        dirs.append(new)
        off = keep_helpers(new)
        if SCENE:
            for d in (old, new):
                open(os.path.join(d, "zz_r1e6ab_scene_test.go"), "w", encoding="utf-8").write(SCENEF)
        if PERTURB:
            perturb(new)
        print("old", OLD, "· new", NEW, "· HEAD", head0.decode(), "· 새 쪽에서 뺀 시험 파일", dropped, f"· {KEEP} 는 도우미로 되살림(Test {off}개 끔)",
              "· 양성 대조군(덮임 +1)" if PERTURB else "", "· 장면 시험(레인 A 조립 단계 하나)" if SCENE else "")
        changed = [n for n in sorted(old_tests) if n not in ("zz_r1mab_test.go", "zz_r1e6ab_scene_test.go") and open(os.path.join(old, n), "rb").read() != open(os.path.join(new, n), "rb").read()]
        print("두 쪽이 바이트가 다른 시험 파일(새 쪽은 새 바이트로 돎):", changed)
        (oed, osha), (ned, nsha) = ns["stamp"](old), ns["stamp"](new)
        print(f"판 옛 {oed} {osha[:12]} · 새 {ned} {nsha[:12]}")
        assert (oed, osha) == (ned, nsha), "stamp differs — no mirror change in this lot"
        res = {}
        for tag, d in (("old", old), ("new", new)):
            o = os.path.join(tmp, tag); os.makedirs(o)
            rc, tail = ns["run"](d, o)
            print(f"{tag}: go test rc {rc}")
            if rc != 0:
                print(tail)
                sys.exit(f"{tag} go test failed — results invalid")
            res[tag] = o
        rd = lambda p, n: open(os.path.join(p, n), "rb").read()
        a, b = sorted(os.listdir(res["old"])), sorted(os.listdir(res["new"]))
        sa, sb = [x for x in a if x[0].isdigit()], [x for x in b if x[0].isdigit()]
        ra, rb = [x for x in a if x.startswith("R") and "-" not in x], [x for x in b if x.startswith("R") and "-" not in x]
        print("stages old", len(sa), "new", len(sb), "· reports old", len(ra), "new", len(rb))
        assert sa == sb and ra == rb, "stage/report count differs"
        cnt = collections.Counter()
        bad, sites = [], collections.defaultdict(list)
        for k in sa:
            pa, pb = os.path.join(res["old"], k), os.path.join(res["new"], k)
            cnt["stages"] += 1
            name = rd(pb, "NAME").decode()
            if rd(pa, "REL") != rd(pb, "REL"):
                bad.append((k, "REL", name)); continue
            ia, ib = rd(pa, "inputs.json"), rd(pb, "inputs.json")
            field_only = False
            if ia == ib:
                cnt["inputs_same"] += 1
            else:
                s, other = rec_diff(ia, ib)
                if other:
                    bad.append((k, "inputs(other)", name, rd(pa, "REL").decode()))
                else:
                    field_only = True
                    cnt["inputs_new_field_only"] += 1
                    sites[name] += s
            for f in ("signals.json", "accounts.json"):
                if rd(pa, f) == rd(pb, f):
                    cnt[f + "_same"] += 1
                    continue
                if f == "accounts.json" and field_only:
                    xa, xb = json.loads(rd(pa, f)), json.loads(rd(pb, f))
                    xa.pop("inputs_sha256"); xb.pop("inputs_sha256")
                    if xa == xb:
                        cnt["accounts_sha_follows_new_field"] += 1
                        continue
                bad.append((k, f, name, rd(pa, "REL").decode()))
            if b'"lane_a_logic_stops":[' in ib:
                cnt["stages_with_lane_a_records"] += 1
        rnames = os.path.join(res["new"] + "-rnames")
        for k in ra:
            cnt["reports"] += 1
            xa, xb = rd(res["old"], k).decode(), rd(res["new"], k).decode()
            mo, mn = OLDLINE.findall(xa), NEWLINES.findall(xb)
            if len(mo) != 1 or len(mn) != 2:
                bad.append((k, "report: line count old %d new %d" % (len(mo), len(mn)))); continue
            for ln in NEWLINES.finditer(xb):
                lane = "B" if ln.group(1) == "B" else "A"
                if "이 기간 기록 없음" not in ln.group(0):
                    cnt[f"reports_lane{lane}_values"] += 1
                    if re.search(r"\) [1-9]\d*(행|건)", ln.group(0)):
                        cnt[f"reports_lane{lane}_nonzero"] += 1
                        cnt[f"reports_lane{lane}_nonzero_in:" + open(os.path.join(rnames, k)).read()] += 1
            if NEWLINES.sub("", xb) == OLDLINE.sub("", xa):
                cnt["reports_same_without_count_lines"] += 1
            else:
                bad.append((k, "report", open(os.path.join(rnames, k)).read()))
        if bad:
            def bag(root, is_new):
                out = []
                for x in bad:
                    k = x[0]
                    if k.startswith("R"):
                        t = rd(root, k).decode()
                        out.append(((NEWLINES if is_new else OLDLINE).sub("", t),))
                    else:
                        out.append(tuple(rd(os.path.join(root, k), n) for n in ("REL", "inputs.json", "signals.json", "accounts.json")))
                return sorted(out)
            if all(x[1] in ("REL", "report", "inputs(other)", "signals.json", "accounts.json") for x in bad) and bag(res["old"], False) == bag(res["new"], True):
                cnt["permuted_same_bytes"] = len(bad)
                print("갈린 순번(맵 순회 순서 — 다중집합 동일):", " ".join(x[0] for x in bad), "· 시험", sorted({x[2] for x in bad if len(x) > 2}))
                bad = []
        cnt["BAD"] = len(bad)
        print(json.dumps(dict(sorted(cnt.items())), ensure_ascii=False))
        print("새 칸이 바꾼 inputs 자리(시험 · 자리):")
        for n in sorted(sites):
            for s in sites[n]:
                print("   ", n, "·", s)
        for x in bad[:30]:
            print("BAD", x)
        head1 = git("rev-parse", "HEAD").strip()
        print("HEAD 시작 = 끝:", head0 == head1)
        sys.exit(1 if bad or head0 != head1 else 0)
    finally:
        for d in dirs:
            shutil.rmtree(d, ignore_errors=True)
        shutil.rmtree(tmp, ignore_errors=True)


main()
