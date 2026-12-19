#!/usr/bin/env python3
# a233 r1j A/B — 시작 커밋 ↔ 끝 커밋(둘 다 git archive — 작업 트리가 아님). 틀은 r1m_ab/ab.py(같은 계측 앵커 — state.go trace · report.go Report)를 따르되
# r1j 판정을 위해 단독 스크립트로 씀(r1i_ab 처럼 r1m 소스를 고쳐 끼우면 분류가 너무 많아짐).
#   - 두 쪽 모두 같은 계측: 단계가 rename 으로 공개될 때마다 세 파일 + REL(days/… 경로) + TEST(그 단계를 쓴 시험 함수 이름 — 호출 스택의 Test… 프레임) + ROOT(상태 루트),
#     리포트(drawReport 를 지나는 것 전부)는 R<순번> + R<순번>.test. 새 쪽에만 있는 시험 파일은 뺌(두 쪽이 같은 시험 집합 — 고친 시험 파일은 새 쪽 것).
#   - 분류(브리프 r1j 할 일 3):
#       inputs: 새 칸 셋(day.calendar_checked_from · calendar_window_gaps · calendar_window_end)을 빼고, 출처 기록은 새 쪽에만 더 있는 것이 전부 official/market-calendar 이면
#               그 더한 것을 뺀 뒤 JSON 이 같아야 함(trading_days 포함 — 창 확인이 걸은 날을 목록에 넣지 않음). 아니면 BAD.
#       signals · accounts: 바이트 같음 → same. accounts 의 inputs_sha256 은 새 쪽 inputs 바이트(판 멤버 제외)의 sha256 이어야 함(검산). 해시를 가리고
#               국면 기록의 새 칸(index_gap_count · index_recent_gap_count · index_bar_missing_last · calendar_checked_from · window_oldest · index_bar_missing_dates)을
#               빼서 같으면 record_only(기록 칸만 더함), 아니면 verdict_changed — 그 단계의 옛 / 새 국면 코드 · k 를 표로. 같은 상태 루트의 뒤 단계는
#               downstream(앞 단계의 판정이 바뀌어 원장이 갈림)으로 셈. verdict_changed 가운데 설명 규칙(옛 index_bar_missing · 새 판정됨 · k ≥ 1 · 마지막 봉 바로 앞 구멍 아님)
#               밖은 unexplained → 하나라도 있으면 rc 1. 설명 규칙 ②: 메우는 지난 날 단계가 창 확인 전 X 로 미완료(걷기는 D 단계에서만).
#       맵 순회로 순번이 섞인 시험은 그 시험의 단계 · 리포트를 다중집합으로 견줘 같으면 permuted_same_multiset(r1m 관례).
#       리포트: 새 줄(창 확인 일수 · 지수 봉 구멍 · 보유 초과 · 매도 안 함과 그 하위 줄 · 리포트 맨 첫 줄의 「창 끝 날짜에 답하지 않음」)을 지우면 같음 → new_lines_only,
#               판정이 바뀐 시험의 리포트면 with_verdict_change(따로 셈), 그 밖은 BAD.
# 실행: python3 -I <this> <워크트리 루트> <시작 커밋> <끝 커밋>   — 메모리 상한 6G, 실호출 0. 사본은 <워크트리>/tools/a233-r1j-ab-{old,new}-<pid>, 끝에 지움.
import collections, hashlib, json, os, re, shutil, subprocess, sys, tempfile

WT, BASE, NEW = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
MEM = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0", "-p", "OOMPolicy=continue"]
ANCHOR = "func trace(op, path string) {\n"
HOOK = "\tif abTrace != nil {\n\t\tabTrace(op, path)\n\t}\n"
DECL = "\n// abTrace 는 A/B 계측 전용(사본에만 있음).\nvar abTrace func(op, path string)\n"
# 리포트 계측: r1i6 부터 생산 Report 가 없음(시험 진입점 Report 는 report_test.go) — 그리는 함수 drawReport 를 감쌈(r1i6_ab 와 같은 손짓).
RANCHOR = "func drawReport(s heldState, asOf string) (string, error) {\n"
RWRAP = ("func drawReport(s heldState, asOf string) (string, error) {\n\tout, err := drawABInner(s, asOf)\n\tif abReport != nil && err == nil {\n"
         "\t\tabReport(out)\n\t}\n\treturn out, err\n}\n\n// abReport 는 A/B 계측 전용(사본에만 있음).\nvar abReport func(string)\n\n"
         "func drawABInner(s heldState, asOf string) (string, error) {\n")
TESTF = '''package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// A/B 계측(사본 전용 — 저장소에 없음).
var abSeq, abRep int

var abTestRe = regexp.MustCompile(`\\.(Test[A-Za-z0-9_]+)`)

// abTest 는 호출 스택에서 가장 바깥 Test… 함수 이름임(하위 시험 클로저는 그 시험 이름으로).
func abTest() string {
	pcs := make([]uintptr, 64)
	n := runtime.Callers(2, pcs)
	fr := runtime.CallersFrames(pcs[:n])
	name := "?"
	for {
		f, more := fr.Next()
		if m := abTestRe.FindStringSubmatch(f.Function); m != nil {
			name = m[1]
		}
		if !more {
			break
		}
	}
	return name
}

func abWrite(p string, b []byte) {
	if err := os.WriteFile(p, b, 0o600); err != nil {
		panic(err)
	}
}

func init() {
	out := os.Getenv("A233_AB_OUT")
	if out == "" {
		panic("A233_AB_OUT unset")
	}
	abReport = func(s string) {
		abRep++
		p := filepath.Join(out, fmt.Sprintf("R%06d", abRep))
		abWrite(p, []byte(s))
		abWrite(p+".test", []byte(abTest()))
	}
	abTrace = func(op, path string) {
		if op != "rename" {
			return
		}
		i := strings.LastIndex(path, string(filepath.Separator)+"days"+string(filepath.Separator))
		if i < 0 {
			return
		}
		abSeq++
		dst := filepath.Join(out, fmt.Sprintf("%06d", abSeq))
		if err := os.MkdirAll(dst, 0o700); err != nil {
			panic(err)
		}
		abWrite(filepath.Join(dst, "REL"), []byte(path[i+1:]))
		abWrite(filepath.Join(dst, "ROOT"), []byte(path[:i]))
		abWrite(filepath.Join(dst, "TEST"), []byte(abTest()))
		for _, n := range []string{"inputs.json", "signals.json", "accounts.json"} {
			b, err := os.ReadFile(filepath.Join(path, n))
			if err != nil {
				panic(err)
			}
			abWrite(filepath.Join(dst, n), b)
		}
	}
}
'''
CLEAN = []
NEW_DAY_KEYS = ("calendar_checked_from", "calendar_window_gaps", "calendar_window_end")
NEW_REGIME_KEYS = ("index_gap_count", "index_recent_gap_count", "index_bar_missing_last", "calendar_checked_from", "window_oldest", "index_bar_missing_dates")
NEW_REPORT_LINES = ("- 창 확인 · 지수 봉 구멍 수로 국면 판정 불가(", "- 지수 봉 구멍(200봉 창", "- 보유 초과 · 매도 안 함(gap_cap_excess_held")


def git(*a):
    return subprocess.run(["git", "-C", WT] + list(a), capture_output=True, check=True).stdout


def prep(tag, rev, old_tests=None):
    d = os.path.join(WT, "tools", f"a233-r1j-ab-{tag}-{os.getpid()}")
    os.makedirs(d)
    CLEAN.append(d)  # 앵커 실패로 prep 가 멈춰도 사본을 지움
    subprocess.run(["tar", "-x", "--strip-components=2", "-C", d], input=git("archive", rev, "tools/a233-lane-paper-compare"), check=True)
    for f, anc, rep in (("state.go", ANCHOR, ANCHOR + HOOK), ("report.go", RANCHOR, RWRAP)):
        p = os.path.join(d, f)
        s = open(p, encoding="utf-8").read()
        assert s.count(anc) == 1, (tag, f, "anchor")
        s = s.replace(anc, rep)
        if f == "state.go":
            s += DECL
        open(p, "w", encoding="utf-8").write(s)
    dropped = []
    if old_tests is not None:
        for n in sorted(os.listdir(d)):
            if n.endswith("_test.go") and n not in old_tests:
                os.remove(os.path.join(d, n))
                dropped.append(n)
    open(os.path.join(d, "zz_r1jab_test.go"), "w", encoding="utf-8").write(TESTF)
    return d, dropped


def run(d, out):
    env = dict(os.environ, A233_AB_OUT=out)
    # TestR1iReportDrawReadsNoDisk 는 drawReport 폐포에 함수형 변수가 없음을 세는 구조 시험이라 계측(abReport)이 그것을 깸 — 두 쪽 모두 같은 하나만 뺌
    # (그 시험은 단계를 쓰지 않음 · 리포트는 폐포 걷기라 순번에 닿지 않음). 그 시험은 전건 시험(계측 없는 트리)에서 따로 돎.
    r = subprocess.run(MEM + ["rtk", "proxy", "go", "test", "-count=1", "-p", "1", "-skip", "^TestR1iReportDrawReadsNoDisk$", "."], cwd=d, env=env, capture_output=True, text=True, timeout=3600)
    return r.returncode, (r.stdout + r.stderr)[-1500:]


def rd(p, n):
    return open(os.path.join(p, n), "rb").read()


def strip_inputs(old_b, new_b):
    # 새 칸 셋을 빼고, 새 쪽에만 더 있는 출처 기록이 전부 달력이면 그것을 뺀 뒤 견줌. (같음 여부, 더한 달력 기록 수, 사유)
    o, n = json.loads(old_b), json.loads(new_b)
    for k in NEW_DAY_KEYS:
        n["day"].pop(k, None)
    os_, ns = o.get("sources") or [], n.get("sources") or []
    key = lambda r: json.dumps(r, sort_keys=True)
    cnt = collections.Counter(key(r) for r in ns)
    cnt.subtract(collections.Counter(key(r) for r in os_))
    if any(v < 0 for v in cnt.values()):
        return False, 0, "old source missing on the new side"
    extra = [json.loads(k) for k, v in cnt.items() for _ in range(v)]
    if any(r.get("endpoint") != "official/market-calendar" for r in extra):
        return False, len(extra), "extra non-calendar source"
    n["sources"], o["sources"] = None, None
    return json.dumps(o, sort_keys=True) == json.dumps(n, sort_keys=True), len(extra), "body differs"


def strip_regime_fields(acc_b):
    a = json.loads(acc_b)
    a["inputs_sha256"] = "X"
    for prog in (a.get("ledger", {}).get("progress") or {}).values():
        for r in ("regime", "last_judged"):
            for k in NEW_REGIME_KEYS:
                (prog.get(r) or {}).pop(k, None)
    return json.dumps(a, sort_keys=True)


def regime_of(acc_b, rel):
    m = rel.split("/")[1]
    r = json.loads(acc_b)["ledger"]["progress"].get(m, {}).get("regime", {})
    return r.get("code", ""), r.get("index_gap_count", 0), r.get("index_bar_missing_last", ""), r.get("index_bar_missing_dates", "")


def strip_report(x):
    lines = x.decode().split("\n")
    out, skip = [], False
    for i, l in enumerate(lines):
        if skip and l.startswith("  - "):
            continue
        skip = False
        if l.startswith(NEW_REPORT_LINES[2]):
            skip = True
            continue
        if l.startswith(NEW_REPORT_LINES[:2]):
            continue
        if "공식 달력이 창 끝 날짜에 답하지 않음 — 창 확인 미완료 · 새 매수 0" in l and not out:
            continue
        out.append(l)
    return "\n".join(out)


def main():
    head0 = git("rev-parse", "HEAD").strip()
    tmp = tempfile.mkdtemp(prefix="r1jab-", dir=os.environ.get("TMPDIR"))
    dirs = []
    try:
        old, _ = prep("old", BASE)
        dirs.append(old)
        old_tests = {n for n in os.listdir(old) if n.endswith("_test.go")}
        new, dropped = prep("new", NEW, old_tests)
        dirs.append(new)
        print("base", BASE, "· new", NEW, "· HEAD", head0.decode(), "· 새 쪽에서 뺀 시험 파일", dropped)
        res = {}
        for tag, d in (("old", old), ("new", new)):
            o = os.path.join(tmp, tag)
            os.makedirs(o)
            rc, tail = run(d, o)
            print(f"{tag}: go test rc {rc}")
            if rc != 0:
                print(tail)
                sys.exit(f"{tag} go test failed — results invalid")
            res[tag] = o
        a, b = sorted(os.listdir(res["old"])), sorted(os.listdir(res["new"]))
        sa, sb = [x for x in a if not x.startswith("R")], [x for x in b if not x.startswith("R")]
        ra = [x for x in a if x.startswith("R") and not x.endswith(".test")]
        rb = [x for x in b if x.startswith("R") and not x.endswith(".test")]
        print("stages old", len(sa), "new", len(sb), "· reports old", len(ra), "new", len(rb))
        # 순번 짝: 시험 이름 + 그 시험 안 순번(시험 순서가 같으면 전체 순번과 같음 — 다르면 이 짝이 맞춤).
        def keyed(root, names):
            seen, out = collections.Counter(), {}
            for k in names:
                t = rd(os.path.join(root, k), "TEST").decode()
                seen[t] += 1
                out[(t, seen[t])] = k
            return out
        ka, kb = keyed(res["old"], sa), keyed(res["new"], sb)
        cnt = collections.Counter()
        bad, verdict, downstream_rows, unexplained = [], [], collections.Counter(), []
        diverged = set()  # (side new) 상태 루트 — 판정이 바뀐 단계가 나온 루트
        only_old, only_new = sorted(set(ka) - set(kb)), sorted(set(kb) - set(ka))
        if only_old or only_new:
            print("짝 없는 단계 — 옛 쪽만", only_old[:10], "· 새 쪽만", only_new[:10])
            bad.append(("unpaired", len(only_old), len(only_new)))
        extra_cal = 0
        for key in sorted(set(ka) & set(kb), key=lambda k: kb[k]):
            pa, pb = os.path.join(res["old"], ka[key]), os.path.join(res["new"], kb[key])
            rel = rd(pb, "REL").decode()
            cnt["stages"] += 1
            if rd(pa, "REL") != rd(pb, "REL"):
                bad.append((key, "REL", rd(pa, "REL").decode(), rel))
                continue
            ia, ib = rd(pa, "inputs.json"), rd(pb, "inputs.json")
            if ia == ib:
                cnt["inputs_same"] += 1
            else:
                ok, n_extra, why = strip_inputs(ia, ib)
                if ok:
                    cnt["inputs_new_fields_and_calendar_sources_only"] += 1
                    extra_cal += n_extra
                else:
                    bad.append((key, "inputs", rel, why))
            # 새 쪽 inputs_sha256 검산(판 멤버 제외 바이트).
            ab_ = rd(pb, "accounts.json")
            if not (ab_.startswith(b'{"inputs_sha256":"",') or ab_ == b"{}\n"):
                body = ib[: ib.index(b',"rules":{')] + b"}\n" if ib.count(b',"rules":{') == 1 else ib
                if not ab_.startswith(b'{"inputs_sha256":"%s"' % hashlib.sha256(body).hexdigest().encode()):
                    bad.append((key, "new inputs_sha256", rel))
            sig_same = rd(pa, "signals.json") == rd(pb, "signals.json")
            aa = rd(pa, "accounts.json")
            acc_same = aa == ab_ or (aa.startswith(b'{"inputs_sha256":"') and re.sub(rb'^\{"inputs_sha256":"[0-9a-f]*"', b"X", aa) == re.sub(rb'^\{"inputs_sha256":"[0-9a-f]*"', b"X", ab_))
            root = rd(pb, "ROOT").decode()
            if sig_same and acc_same:
                cnt["signals_accounts_same"] += 1
                continue
            if sig_same and aa.startswith(b"{\"inputs") and strip_regime_fields(aa) == strip_regime_fields(ab_):
                cnt["record_only"] += 1
                continue
            if root in diverged:
                cnt["downstream"] += 1
                downstream_rows[key[0]] += 1
                continue
            diverged.add(root)
            cnt["verdict_changed"] += 1
            try:
                oc, ok_, _, od = regime_of(aa, rel)
                nc, nk, nlast, nd = regime_of(ab_, rel)
            except Exception as e:  # noqa: BLE001 — 손으로 쓴 픽스처 원장 등
                oc = nc = f"?({e.__class__.__name__})"
                nk, nlast, nd, od = -1, "", "", ""
            row = (key[0], rel, oc or "(판정됨)", nc or "(판정됨)", nk, nd)
            verdict.append(row)
            # 설명 규칙 둘: ① 가운데 구멍(옛 index_bar_missing) → 새 규칙에서 k 로 세어 판정됨(마지막 봉 바로 앞 구멍 아님) ·
            # ② 메우는 지난 날 단계(창 끝 물음 칸 없음 — 걷기 자리 아님)가 창 확인 전 저장된 X 로 미완료 — 걷기는 그 실행의 D 단계에서만(브리프 5번).
            nin = json.loads(ib)["day"]
            explained = (oc == "index_bar_missing" and nc == "" and nk >= 1 and nlast == "") or \
                (oc == "" and nc == "index_window_unverified" and nin.get("calendar_checked_from") and "calendar_window_end" not in nin)
            if not explained:
                unexplained.append(row)
        for k in rb:
            cnt["reports"] += 1
            t = rd(res["new"], k + ".test").decode()
            if k not in ra:
                bad.append((k, "report only on new side"))
                continue
            xa, xb = rd(res["old"], k), rd(res["new"], k)
            if xa == xb:
                cnt["reports_same"] += 1
            elif strip_report(xa) == strip_report(xb):
                cnt["reports_new_lines_only"] += 1
            elif t in {r[0] for r in verdict} or t in downstream_rows:
                cnt["reports_with_verdict_change"] += 1
            else:
                bad.append((k, "report", t))
        # 맵 순회로 순번이 섞이는 시험(r1m 관례): 갈린 항목이 나온 시험은 그 시험의 단계 · 리포트를 다중집합으로 견줌 — 같으면 「순서만 다름」.
        def norm_stage(root, k, is_new):
            p = os.path.join(root, k)
            i = json.loads(rd(p, "inputs.json"))
            if is_new:
                for kk in NEW_DAY_KEYS:
                    i["day"].pop(kk, None)
            i["sources"] = sorted(json.dumps(r, sort_keys=True) for r in (i.get("sources") or []) if r.get("endpoint") != "official/market-calendar")
            acc = re.sub(rb'^\{"inputs_sha256":"[0-9a-f]*"', b"X", rd(p, "accounts.json"))
            return (rd(p, "REL"), json.dumps(i, sort_keys=True), rd(p, "signals.json"), acc)
        bad_tests = {x[0][0] for x in bad if isinstance(x[0], tuple)} | {x[2] for x in bad if len(x) > 2 and x[1] == "report"}
        keep = []
        permuted = collections.Counter()
        for x in bad:
            t = x[0][0] if isinstance(x[0], tuple) else (x[2] if len(x) > 2 and x[1] == "report" else None)
            if t is None:
                keep.append(x)
                continue
            if x[1] == "report":
                ga = sorted(strip_report(rd(res["old"], r)) for r in ra if rd(res["old"], r + ".test").decode() == t)
                gb = sorted(strip_report(rd(res["new"], r)) for r in rb if rd(res["new"], r + ".test").decode() == t)
            else:
                ga = sorted(norm_stage(res["old"], ka[k], False) for k in ka if k[0] == t)
                gb = sorted(norm_stage(res["new"], kb[k], True) for k in kb if k[0] == t)
            if ga == gb:
                permuted[t] += 1
            else:
                keep.append(x)
        bad = keep
        if permuted:
            print("순서만 다름(맵 순회 — 시험별 다중집합 동일):", dict(permuted))
        cnt["permuted_same_multiset"] = sum(permuted.values())
        cnt["extra_calendar_sources"] = extra_cal
        cnt["BAD"] = len(bad)
        cnt["unexplained"] = len(unexplained)
        print(json.dumps(cnt, ensure_ascii=False, sort_keys=True))
        print("판정이 바뀐 단계(시험 · 단계 · 옛 사유 → 새 사유 · k · 새 구멍 날짜):")
        for r in verdict:
            print("  ", " | ".join(str(x) for x in r))
        print("뒤따라 갈린 단계(시험별 수):", dict(downstream_rows))
        for x in unexplained:
            print("UNEXPLAINED", x)
        for x in bad[:30]:
            print("BAD", x)
        head1 = git("rev-parse", "HEAD").strip()
        print("HEAD 시작 = 끝:", head0 == head1)
        sys.exit(1 if bad or unexplained or head0 != head1 else 0)
    finally:
        for d in dirs + CLEAN:
            shutil.rmtree(d, ignore_errors=True)
        if os.environ.get("A233_AB_KEEP") == "1":
            print("남긴 산출:", tmp)
        else:
            shutil.rmtree(tmp, ignore_errors=True)


main()
