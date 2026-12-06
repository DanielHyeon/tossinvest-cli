#!/usr/bin/env python3
"""a232 1.2 · 2.2 — `renderProfileComparison` FLM/BTM 번들(a226 harness/btm_coverage.py · gen_flm.py 를 옮겨 대상 · 문장만 바꿈).

  coverage pre|post : 시험 바이너리를 `-cover -covermode=set` 로 한 번 빌드, 후보 시험 함수를 하나씩 돌려 분기별 taken/reached 를 잼
                      → analysis/harness/btm-coverage-<mode>.json · .log (전용 GOCACHE, -trimpath 안 씀 — static_test 가 깨짐)
  render pre|post   : ast.json · 소스 원문 · 커버리지 · (post 면) analysis/tdd/red.txt 로 function-logic-map.md · branch-test-map.md 를 씀
좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 기계 산출. 손으로 적는 것은 역할 · 편집 · 입력 · 불변식 · 안전 결론 문장뿐(design D1 · D2).
사용: python3 -I -B flm.py coverage <scratch-dir> pre|post
      python3 -I -B flm.py render pre|post
"""
import json
import os
import re
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = Path(subprocess.run(["git", "-C", str(HERE), "rev-parse", "--show-toplevel"], capture_output=True, text=True,
                           check=True).stdout.strip())
CHANGE = "a232-profile-comparisons-split-by-state-rev"
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
BUNDLE = BASE / "function-logic/tools-a128-jev-shadow-probe--renderprofilecomparison"
FILE = "tools/a128-jev-shadow-probe/compare_report.go"
PKG = "./tools/a128-jev-shadow-probe"
MODULE = "github.com/JungHoonGhae/tossinvest-cli"
# 후보 = renderProfileComparison 에 닿는 시험 파일(rg: renderProfileComparison · reportCommand · "report") + post 의 a232 새 시험
CANDIDATES = {"pre": ["profile_cycle_test.go", "report_test.go", "s4_test.go"],
              "post": ["profile_cycle_test.go", "report_test.go", "s4_test.go", "a232_state_rev_split_test.go"]}
DECL = re.compile(r"^func (Test\w+)\(t \*testing\.T\)")
PROFILE = re.compile(r"^(.+):(\d+)\.(\d+),(\d+)\.(\d+) (\d+) (\d+)$")
LABEL = {"pre": "편집 전 판(대상 파일 = base `d540d652b` 와 같은 바이트)",
         "post": "편집 후 판(a232 2.1 RED · 2.2 GREEN)"}
ROLE = ("프로브 `report --compare`(및 기본 원장 report 끝)의 「입력 프로필 비교」 절을 만듦. current ↔ initial 판단을 같은 조건 열쇠"
        "(L37 fmt.Sprintf — 12 필드, `StateRev` 없음: initial 행은 `initial-fields-v1` 이므로 넣으면 짝이 안 됨)로 묶고, 정확히 한 쌍인 묶음만 "
        "paired · J2 delta · 0.6 crossings 로 셈. 행 계수(프로필별 judgments · realized · label gaps · pending · failed) · 관측 실패(both · one)는 "
        "짝과 따로 셈. 호출 자리 2(main.go reportCommand L278 · L285 — rg), 둘 다 `verifyComparisonStates` 를 거친 원장.")
PLAN = {"pre": "design D1 · D2: 짝 열쇠는 그대로 두고, 짝이 된 묶음을 current 행의 `StateRev` 로 나눠 세는 집계를 새 파일의 새 함수로 뺌. "
               "판본(paired 묶음의 current StateRev)이 하나 이하면 머리 줄 · J2 줄을 지금과 바이트 같게, 둘 이상이면 판본 이름 순 블록(합계 없음). "
               "행 계수 · 관측 실패 · invalid 계수 루프 무편집.",
        "post": "2.2: paired 루프(L51-69)의 paired · delta · nJ2 · crossings 누적을 `byRev.add(current, initial)`(새 파일 "
                "`a232_state_rev_split.go` 의 `pairedByStateRev`)로 바꾸고, 머리 줄의 paired 와 J2 줄을 `byRev.single()` · "
                "`writePairedByStateRev` 로 냄. 묶음 열쇠는 (current, initial) state_rev 짝(적대 리뷰 1차 F1 — 새 파일만 바뀜, 이 함수 무편집). "
                "gstack 리뷰 #3 · #4: 나눈 머리 줄 문구를 「split by state_rev combination (current, initial)」 로, L50 주석을 판본 짝으로(분기 · 계산 무편집). "
                "판본 짝 하나 이하면 형식 문자열 · 숫자 그대로. duplicate · unpaired 분기 · 행 계수 · 관측 실패 루프 무편집."}
INPUTS = [("`c.Judgments`", "판단 행(InputProfile current · initial · 빈 값)", "readLedger → verifyComparisonStates(digest 불일치면 StateDigest 비움)",
           "프로필 밖 행은 짝 루프에서 continue, 잘못된 행은 invalid++"),
          ("`row.StateRev`", "current: 프로브 stateRev(a128-s3 · 재빌드 뒤 a128-s5) · 옛 행 빈 값 / initial: `initial-fields-v1`",
           "collect.go L562 · L566", "짝 열쇠에 없음 — (current, initial) 짝이 묶음 열쇠(post)"),
          ("`c.Labels` · `c.Gaps`", "라벨 · 수집 실패 행", "readLedger", "—")]
INVARIANT = ("불변식: 짝 판정(열쇠 · 정확히 한 쌍)은 판본과 무관함. paired 묶음의 (current, initial) StateRev 짝이 하나 이하이면 출력 바이트가 편집 전과 같음"
             "(실 compare 원장 sha 대조 — analysis/harness/invariance.py). 둘 이상이면 paired · J2 수치를 판본마다 따로만 냄(합계 줄 없음).")
SAFETY = ("- Safe edit boundary: paired 누적과 그 출력 두 줄만. 짝 열쇠 · duplicate/unpaired 분기 · 행 계수 · 관측 실패 무편집.\n"
          "- High-risk impact: no — 오프라인 측정 도구의 보고서 출력(주문 · 엔진 · internal/ 무관).")


def tests_in(path: Path) -> list[str]:
    return [m.group(1) for line in path.read_text(encoding="utf-8").splitlines() if (m := DECL.match(line))]


def coverage(scratch: Path, mode: str) -> None:
    scratch.mkdir(parents=True, exist_ok=True)
    assert ROOT not in scratch.resolve().parents, f"scratch 가 저장소 안: {scratch}"
    env = {**os.environ, "GOFLAGS": "-buildvcs=false", "GOCACHE": str(scratch / "gocache")}
    binary = scratch / f"probe.{mode}.cover.test"
    cmd = ["go", "test", "-c", "-cover", "-covermode=set", "-coverpkg=" + PKG, "-o", str(binary), PKG]
    proc = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True, env=env)
    log = [f"$ {' '.join(cmd)}\nrc={proc.returncode}\n{proc.stderr.strip()}".replace(str(scratch), "<scratch>")]
    if proc.returncode != 0:
        raise SystemExit("\n".join(log))
    pkgdir = ROOT / PKG
    hits = {}
    for file in CANDIDATES[mode]:
        for test in tests_in(pkgdir / file):
            prof = scratch / f"{mode}.{test}.cov"
            run = subprocess.run([str(binary), "-test.run", f"^{test}$", "-test.count=1", f"-test.coverprofile={prof}"],
                                 cwd=pkgdir, capture_output=True, text=True, timeout=600, env={**os.environ, "TMPDIR": str(scratch)})
            log.append(f"{test} rc={run.returncode} {(run.stdout.strip().splitlines() or [''])[-1]}")
            blocks = []
            if prof.exists():
                for line in prof.read_text().splitlines()[1:]:
                    m = PROFILE.match(line)
                    if m and int(m.group(7)) > 0:
                        blocks.append((m.group(1).replace(MODULE + "/", ""), *map(int, m.group(2, 3, 4, 5))))
            hits[f"{file}:{test}"] = blocks if run.returncode == 0 else []
    a = json.loads((BUNDLE / "ast.json").read_text())
    src = (ROOT / FILE).read_text(encoding="utf-8").splitlines()
    rows = {}
    for b in a.get("branches") or []:
        line, col = b["at"]["line"], b["at"]["column"]
        brace = line
        if b["kind"] == "if":
            n = line
            while n < len(src) and src[n - 1].split("//")[0].rstrip().endswith(("||", "&&", ",", "(")):
                n += 1
            if n > line and src[n - 1].split("//")[0].rstrip().endswith("{"):
                brace = n
        taken, reached = [], []
        for key, blocks in hits.items():
            mine = [x for x in blocks if x[0] == FILE]
            # AST else 좌표는 `{` 의 열이고, 커버 블록은 그보다 한 열 앞(`{` 앞 공백, 예 `\t\t} else {` 에서 AST 45:10 · 블록 45.9)에서
            # 시작함 — a226 판은 `> col` 만 봐서 else 를 「본문 미실행」 으로 적었음
            lo = col - 1 if b["kind"] == "else" else col + 1
            if any((x[1] == line and x[2] >= lo) or (brace > line and x[1] == brace) for x in mine):
                taken.append(key)
            elif any((x[1], x[2]) <= (line, col) <= (x[3], x[4]) for x in mine):
                reached.append(key)
        rows[b["id"]] = {"taken": taken, "reached": reached}
    (HERE / f"btm-coverage-{mode}.json").write_text(json.dumps({BUNDLE.name: rows}, ensure_ascii=False, indent=1) + "\n")
    (HERE / f"btm-coverage-{mode}.log").write_text("\n".join(log) + "\n")
    print("ok", len(hits), "tests")


def esc(text: str) -> str:
    return text.replace("|", "\\|").replace("`", "'")


def short(key: str) -> str:
    return "`" + key.split(":", 1)[1] + "`"


def render(mode: str) -> None:
    cov = json.loads((HERE / f"btm-coverage-{mode}.json").read_text()).get(BUNDLE.name, {})
    red_path = BASE / "tdd/red.txt"
    red = ({m.group(1).split("/")[0] for m in re.finditer(r"--- FAIL: (\S+)", red_path.read_text(encoding="utf-8"))}
           if mode == "post" and red_path.exists() else set())
    a = json.loads((BUNDLE / "ast.json").read_text())
    src = (ROOT / FILE).read_text(encoding="utf-8").splitlines()
    q = a["function"]
    s, e = a["start"]["line"], a["end"]["line"]
    brs, rets, calls = a.get("branches") or [], a.get("returns") or [], a.get("calls") or []
    lines_sorted = sorted(b["at"]["line"] for b in brs)

    def ret_after(line):
        nxt = [x for x in lines_sorted if x > line]
        bound = nxt[0] if nxt else e + 1
        found = [r["at"]["line"] for r in rets if line <= r["at"]["line"] < bound]
        return f"return(L{found[0]})" if found else "—"

    def tests_for(bid):
        r = cov.get(bid, {"taken": [], "reached": []})
        if r["taken"]:
            names = ", ".join(short(k) for k in r["taken"][:2]) + (f" 외 {len(r['taken']) - 2}" if len(r["taken"]) > 2 else "")
            failed = sorted({k.split(":", 1)[1] for k in r["taken"]} & red)
            red_cell = ("FAIL(red.txt): " + ", ".join(f"`{n}`" for n in failed[:2]) + (f" 외 {len(failed) - 2}" if len(failed) > 2 else "")) \
                if failed else ("해당 없음(편집 전)" if mode == "pre" else "red.txt FAIL 시험 중 이 분기를 탄 것 0(대조 · 회귀)")
            return f"taken: {names}", "PASS · taken(커버리지)", red_cell
        if r["reached"]:
            return "시험 없음(본문 미실행) — 조건만 평가: " + ", ".join(short(k) for k in r["reached"][:2]), "—", "—"
        return "시험 없음(후보 시험 중 이 분기에 닿는 것 0)", "—", "—"

    anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
    flm = [f"# Function Logic Map: `{q}`", "", f"- Source: `{FILE}` ({s}-{e})", f"- Qualified: `{q}`",
           f"- Revision: `current` — {LABEL[mode]}, `source_sha256` {a['source_sha256'][:16]}…",
           f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
           "- Risk scan: `risk-pattern-report.md`",
           f"- 시험 대응: `analysis/harness/btm-coverage-{mode}.json`(분기별 커버리지 실측, `harness/flm.py coverage`). 손으로 고른 대응 0.", "",
           f"**역할.** {ROLE}", "", f"**a232 편집 {'예정(design)' if mode == 'pre' else '결과(2.1 · 2.2)'}.** {PLAN[mode]}", "",
           "## Inputs and invariants", "", "| Input/state | Valid range | Source of truth | Failure behavior |", "|---|---|---|---|"]
    flm += [f"| {x} | {y} | {z} | {w} |" for x, y, z, w in INPUTS]
    flm += ["", INVARIANT, "", "## Branches and early returns", "",
            "Exact AST return positions: " + (", ".join(f"{r['at']['line']}:{r['at']['column']}" for r in rets) or "없음"), "",
            "| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |", "|---|---|---|---|---|---|"]
    for b in brs:
        flm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | 원문 참조 | "
                   f"{ret_after(b['at']['line'])} | {tests_for(b['id'])[0]} |")
    flm += ["", "## Calls and live bindings", "", "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
    seen = {}
    for c in calls:
        seen.setdefault(c.get("text") or f"<{c.get('kind', 'call')}: 함수 리터럴>", c["at"]["line"])
    flm += [f"| `{esc(n)}` | 기계 열거({mode}-edit) | 원문 L{ln} 참조 | AST L{ln} |" for n, ln in seen.items()] or ["| (호출 없음) | — | — | AST calls 0 |"]
    flm += ["", "## State mutations and fallbacks", "",
            "- 상태 변경은 위 분기 원문과 호출 표가 전부임(지역 맵 · 문자열 빌더만, 원장 · 파일 쓰기 0)."
            + (" a232 편집 뒤(2.2) 다시 만듦." if mode == "pre" else " 편집 전 판은 git 역사의 1.2 커밋."), "",
            "## Safety conclusion", "", SAFETY, ""]
    (BUNDLE / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")
    btm = [f"# Branch Test Map: `{q}`", "", f"- Source: `{FILE}` ({s}-{e}) — {LABEL[mode]}. AST branches {len(brs)}.",
           ("- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage-pre.json` · `.log`, 편집 전 HEAD).\n"
            "- a232 새 시험은 2.1 RED 뒤 post 판에서 이 표에 들어감.") if mode == "pre" else
           "- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).",
           "", "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
    for b in brs:
        test, green, red_cell = tests_for(b["id"])
        btm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | {test} | {red_cell} | {green} |")
    btm.append("")
    (BUNDLE / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")
    risk = (BUNDLE / "risk-pattern-report.md").read_text(encoding="utf-8")
    found = [int(m.group(1)) for m in re.finditer(rf"`{re.escape(FILE)}:(\d+)`", risk)]
    inside = sorted({n for n in found if s <= n <= e})
    tag = f"분류(a232 {'1.2' if mode == 'pre' else '2.2'}"
    if tag not in risk:
        note = (f"\n{tag}, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — J2 평균의 float64 나눗셈(돈 · 수량 아님, 보고서 수치)" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        (BUNDLE / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
    print(BUNDLE.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "coverage":
        coverage(Path(sys.argv[2]), sys.argv[3])
    else:
        render(sys.argv[2])
