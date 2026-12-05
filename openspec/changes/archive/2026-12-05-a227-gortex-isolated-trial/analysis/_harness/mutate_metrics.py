#!/usr/bin/env python3
"""a227 v4 metrics.py 변이 시험(통과는 증거가 아님 — 보강 시험이 v4 갈래마다 실제로 무는지 잼). 표준 라이브러리만.
metrics.py · test_metrics.py 를 사본(<루트>/<변이>/)에 복사해 한 곳만 바꾸고 unittest 를 돌림. 저장소 파일은 건드리지 않음.
사용: python3 -I -B mutate_metrics.py <사본 루트(빈 디렉터리)>
변이마다: 바꾼 자리 수(1 이어야 닿음) · rc · 실패한 시험 이름. 무변이 대조군이 GREEN 이 아니면 멈춤(rc 3),
변이 자리 수가 1 이 아니면 UNREACHED 를 찍고 멈춤(rc 4 — gstack v4 P3-6: 조용히 안 닿은 변이를 CAUGHT/SURVIVED 로 세지 않음).
판정: CAUGHT = rc != 0, SURVIVED = rc 0(동등 변이면 사유를 표에 적음)."""
import os, re, shutil, subprocess, sys

SRC = os.path.dirname(os.path.abspath(__file__))
MUTANTS = [  # (이름, 옛 문자열, 새 문자열) — 모두 metrics.py
    ("M0-control", None, None),
    ("M1-abs-path-not-normfail", 'if file.startswith("/"):  # v4 X5', 'if False:  # v4 X5'),
    ("M2-non-go-not-fp", "tp, fp = 0, len(non_go)", "tp, fp = 0, 0"),
    ("M3-controls-self-recursion", "if g in meta and g != c and", "if g in meta and"),
    ("M4-nar-keeps-out-of-config", "set(base_go or ()) - set(self.by_file) - self.out_of_config", "set(base_go or ()) - set(self.by_file)"),
    ("M5-axisA-A2-none-flipped", 'ax["A2"] = cp is not None and gp is not None and gp >= cp', 'ax["A2"] = cp is None or (gp is not None and gp >= cp)'),
    ("M6-cgc-no-defline-fallback", 'else (cline if lc == "Function" else None)', "else None"),
    ("M7-cgc-callee-uses-call-line", "            line = cline\n", "            line = rline\n"),
    ("M8-strip-fail-not-counted", 'status["strip_fail"] += 1', "pass"),
    ("M9-calls-only-filter-off", 'lambda i: i.get("label") == "CALLS"', "lambda i: True"),
    ("M10-deflines-keeps-var-init", 'if not lines[r["start"] - 1].startswith("func"):', 'if False:'),
    ("M11-nonGo-fp-for-all-tools", 'if tool == "cgc" and st == "outside"', 'if st == "outside"'),
    # gstack v4 P2-2: 판정을 정하는 갈래 — A1 두 문턱의 양쪽 경계 · norm_fail 5 % 경계 · W2.2 완료 대조 · CodeGraph 미탐
    ("M12-A1-edges-ge9", 'ax["cgc"]["gortex_only_edges"] >= 10', 'ax["cgc"]["gortex_only_edges"] >= 9'),
    ("M13-A1-edges-gt10", 'ax["cgc"]["gortex_only_edges"] >= 10', 'ax["cgc"]["gortex_only_edges"] > 10'),
    ("M14-A1-callees-ge2", 'ax["cgc"]["distinct_callees"] >= 3', 'ax["cgc"]["distinct_callees"] >= 2'),
    ("M15-A1-callees-gt3", 'ax["cgc"]["distinct_callees"] >= 3', 'ax["cgc"]["distinct_callees"] > 3'),
    ("M16-normfail-lt5pct", '["norm_fail_ratio"] <= 0.05', '["norm_fail_ratio"] < 0.05'),
    ("M17-normfail-le5-not-ratio", '["norm_fail_ratio"] <= 0.05', '["norm_fail_ratio"] <= 5'),
    ("M18-judgment-no-callsite-files", 'files |= {f for f, _, _, _ in ans.static_sites.get(r["key"], ())}', 'pass'),
    ("M19-completion-compare-off", 'for f in files if want[f] != cg.get(f, set())}', 'for f in files if False}'),
    ("M20-completion-whole-missing-off", '"whole_file_missing": not cg.get(f)}', '"whole_file_missing": False}'),
    ("M21-cgmissed-not-subtracted", 'missed = truth - found["codegraph" + J]', 'missed = truth'),
    ("M22-cgmissed-found-by-ignores-tool", 'cm["found_by_" + t] = len(missed & found[t + J])', 'cm["found_by_" + t] = len(missed)'),
    # gstack v3 P2-1 · P3-8: 질의 실패 → 판정 칸 미완료, 모르는 도구 이름 거부
    ("M23-judgment-incomplete-off", 'jinc = {k: v for k, v in query_fail.items() if k.endswith("|callers") and v}', "jinc = {}"),
    ("M24-qf-error-off", 'if row.get("is_error") or row.get("error"):', "if False:"),
    ("M25-qf-rc-off", 'if row.get("rc") not in (None, 0):', "if False:"),
    ("M26-qf-pick-off", 'if row.get("pick", "ok") != "ok":', "if False:"),
    ("M27-qf-not-json-off", 'if tool == "gortex" and first_json(row.get("resp") or "") is None:', "if False:"),
    ("M28-qf-missing-row-off", 'qf.update({fn: "missing_row" for fn in expect[rel] - set(rows)})', "pass"),
    ("M29-unknown-tool-allowed", "    if unknown:\n        sys.exit(", "    if False:\n        sys.exit("),
    ("M30-incomplete-exit-off", "        sys.exit(3)", "        pass"),
    ("M31-A2-gortex-none-unguarded", "cp is not None and gp is not None and gp >= cp", "cp is not None and gp >= cp"),
]


def main():
    root = sys.argv[1]
    os.makedirs(root, exist_ok=True)
    env = dict(os.environ, PYTHONDONTWRITEBYTECODE="1")
    for name, old, new in MUTANTS:
        d = os.path.join(root, name)
        shutil.rmtree(d, ignore_errors=True)
        os.makedirs(d)
        for f in ("metrics.py", "test_metrics.py", "cgc_prefix.txt"):
            shutil.copy(os.path.join(SRC, f), d)
        n = 0
        if old is not None:
            p = os.path.join(d, "metrics.py")
            s = open(p).read()
            n = s.count(old)
            if n != 1:
                print("%s\tsites=%d\trc=-\tUNREACHED\t자리가 정확히 1 이 아님 — 멈춤" % (name, n))
                sys.exit(4)
            open(p, "w").write(s.replace(old, new))
        r = subprocess.run([sys.executable, "-I", "-B", "-m", "unittest", "discover", "-s", d, "-p", "test_metrics.py"],
                           capture_output=True, text=True, env=env)
        failed = sorted(set(re.findall(r"^(?:FAIL|ERROR): (test_\w+)", r.stderr, re.M)))
        verdict = "control" if old is None else ("CAUGHT" if r.returncode else "SURVIVED")
        print("%s\tsites=%d\trc=%d\t%s\tfailed=[%s]" % (name, n, r.returncode, verdict, " ".join(failed)))
        if old is None and r.returncode:
            print("무변이 대조군 실패 — 사본 하네스가 깨짐, 멈춤\n" + r.stderr[-2000:])
            sys.exit(3)


if __name__ == "__main__":
    main()
