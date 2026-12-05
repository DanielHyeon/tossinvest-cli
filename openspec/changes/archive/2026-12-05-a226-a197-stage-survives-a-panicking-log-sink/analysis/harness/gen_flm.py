#!/usr/bin/env python3
"""a226 1.4 · 3.3 — FLM/BTM 번들 생성(a225 harness/gen_flm_preedit.py 를 옮겨 대상 · 문장만 바꾸고, 편집 전 · 뒤를 한 스크립트로).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 만듦
  render : ast.json · 소스 원문 · btm-coverage-<mode>.json(커버리지로 잰 분기별 시험) · (post 면) tdd/red.txt 로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · a226 편집 ·
입력 · 불변식 · 안전 결론 문장뿐이며 design v2 + r2 처분(Manager freeze 5d8cf023d) D1 · D2 · D3 를 옮긴 것.
대상: edit-surface §1 의 기존 함수 둘 — `ExitObserver.externalBuyLog`(D1) · `ExitObserver.givebackFailed`(D2).
대상 셋째(Manager 추가 결정): 시험 파일의 기존 함수 `a225OpsQueries`(base 결함 — archive 로 옮긴 ops-queries.sql 을 옛 경로로 읽음).
사용: python3 -I gen_flm.py ast <worktree> <logicmap-binary> [<함수 이름>]
      python3 -I gen_flm.py render <worktree> pre|post [<함수 이름>]
마지막 인자를 주면 그 함수 번들만 만듦(다른 번들의 판을 덮지 않게).
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a226-a197-stage-survives-a-panicking-log-sink"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
MODE = sys.argv[3] if sys.argv[1] == "render" else "pre"
ONLY = sys.argv[4] if len(sys.argv) > 4 else None
LABEL = {
    "pre": "편집 전 판(대상 파일 = base `c7fec3694` 와 같은 바이트)",
    "post": "편집 후 판(a226 3.1 RED · 3.2 GREEN — freeze `5d8cf023d` 기준)",
}[MODE]

# (파일, 함수, 역할, a226 편집(예정 · 결과), 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/app/engine/a197_external_opposite_buy.go", "ExitObserver.externalBuyLog",
     "a197 외부 반대 매수 치우기 단계의 결과 줄을 전용 청산 로거 `ExitOrderLog` 에 씀. 호출 자리 9(AST — `runExternalBuyStage` 처리기 L114, "
     "`handleExternalBuy` L141 · L151 · L155 · L163 · L168 · L172 · L214, `recordExternalBuyCritical` L430). 로거 nil 이면 반환(B1), "
     "warn 이면 `Warn`(B2 L446) 아니면 `Event`(L449). 편집 전에는 recover 가 없어 싱크 패닉이 호출자로 올라가고, 처리기 L114 가 같은 함수로 "
     "다시 써 재패닉 → `endExitOrderCycle` → `ObserveOnce` 밖(probe (a)(b)).",
     {"pre": "D1: 로거 nil 반환(B1) 뒤에 그 쓰기만 감싼 회수 한 줄(`defer func() { _ = recover() }()` — 선례 `writeExitOrder` · `writeSellableLine` 과 같은 모양) — "
             "두 갈래(Warn · Event) 모두 회수 안. 함수 본문이 인자 조립과 쓰기뿐이라 함수 전체 defer 와 쓰기 헬퍼의 행동이 같음(design D1 r1 P3-3). "
             "호출 자리 9 · 처리기(L112-116) · 호출자 본문 무편집(넓히면 판독기 · 취소 패닉을 삼킴 — M7). 분기 · 반환 · 인자 무편집.",
      "post": "3.2: B1 반환 뒤 · 인자 조립 앞에 `defer func() { _ = recover() }()` 한 줄 + 한글 주석(a129 규칙 · 처리기 재패닉 사슬). "
              "분기 B1 · B2 · 반환 · 인자 · 문구 무편집, 호출 자리 9 무편집."}[MODE],
     [("`o.opts.ExitOrderLog`", "nil 또는 `*obs.Logger`", "ExitObserverOptions(생산 배선 engineRuntime — 같은 생산 싱크)", "nil 이면 B1 return(쓰기 0)"),
      ("`item`", "`externalBuyItem`(positionID · symbol — 계좌 필드 없음)", "주기 대기열(noteExternalBuyBlock)", "—"),
      ("`warn` · `detail`", "호출 자리의 고정 문구(처리기 L114 · L430 은 알림 제목)", "호출자", "—")],
     "불변식: 싱크가 정상이면 줄의 문구 · 필드 · 갈래(Warn/Event)가 편집 전과 바이트 같음. 회수는 이 함수의 쓰기에만 — 판독기 · 취소 · 원장 패닉은 "
     "종전대로 `runExternalBuyStage` 처리기가 회수(그 처리기 줄도 이 함수를 지나 회수). 회수 안에서 같은 줄을 다시 쓰지 않음(D3).",
     "- Safe edit boundary: B1 반환 뒤 회수 한 줄. 분기 · 반환 · 호출 자리 무편집.\n"
     "- High-risk impact: 간접(청산 관측 루프 생존 — 싱크 패닉이 손절 루프를 내리지 않음). 브로커 호출 · 대기 0."),
    ("internal/app/engine/a218_giveback.go", "ExitObserver.givebackFailed",
     "a218 눌림 기록 실패 줄을 `GivebackLog`(엔진 로거, nil-safe)에 씀. 호출 자리 2(AST — `recordGivebackMarks` 처리기 L79 · 본문 L121). "
     "종류가 바뀌면(B1 L143) 래치(class · repeats 0 · loggedAt)를 쓰기 앞에서 갱신하고 첫 줄(L145); 같은 종류면 repeats++ 뒤 간격 "
     "`givebackRepeatEvery`(10 분)를 넘겼을 때(B2 L150) 반복 줄(L151) → 쓰기 시도 뒤 L153 에서 repeats · loggedAt 초기화. "
     "편집 전에는 recover 가 없어 싱크 패닉이 `recordGivebackMarks` 의 recover(L77)로 가고, 처리기 L79 가 같은 함수로 다시 써(B1) 재패닉 → "
     "`ObserveOnce` 의 마지막 defer 밖(probe (c)).",
     {"pre": "D2: 두 쓰기(L145 · L151)를 각각 그 쓰기만 감싼 회수 헬퍼(새 파일의 새 함수 — gate ⑤ 범위를 늘리지 않음)로 바꿈. "
             "래치 갱신 순서 · 값 무편집 — B1 은 쓰기 앞 갱신, B2 는 헬퍼가 돌아온 뒤 L153 초기화(회수돼도 돎). 함수 전체 defer 금지(M5′ — L153 을 건너뜀), "
             "초기화를 쓰기 앞으로 옮기기 금지(반복 줄의 repeats 가 0 이 됨). 분기 · 반환 무편집.",
      "post": "3.2: L145 · L151 의 `o.opts.GivebackLog.Warn(obs.EventExitGivebackMarkFailed, …)` 두 호출을 새 파일 `a226_log_write_recover.go` 의 "
              "`o.givebackWarn(…)`(그 쓰기만 감싼 recover) 로 바꿈 — 인자 · 문구 그대로. L153 초기화는 헬퍼 호출 뒤 그대로. 분기 · 반환 · 래치 무편집."}[MODE],
     [("`class`", "busy · check · io · panic · canceled(`journal.GivebackFailureClass` 또는 처리기의 \"panic\")", "호출자 L79 · L121", "—"),
      ("`o.givebackFailClass` · `o.givebackFailRepeats` · `o.givebackFailLoggedAt`", "래치(같은 goroutine)", "이 함수 · 성공 시 recordGivebackMarks L123", "—"),
      ("`o.opts.GivebackLog`", "nil(버림 — obs.Logger nil-safe) 또는 `*obs.Logger`", "ExitObserverOptions(생산 배선 Context.ExitObserver — 엔진 로거)", "—"),
      ("`o.clk`", "관측기 시계", "ExitObserverOptions.Clock", "—")],
     "불변식: 싱크가 정상이면 줄 · 래치가 편집 전과 바이트 같음. 회수된 쓰기 뒤의 래치는 정상 쓰기 뒤와 같음(다음 반복 줄은 회수 시점부터 10 분 뒤, repeats 는 회수 시점부터 셈). "
     "`GivebackMarks.Record` 의 패닉은 종전대로 `recordGivebackMarks` 의 recover(L77)가 회수.",
     "- Safe edit boundary: 두 쓰기 호출의 받는 쪽만(헬퍼). 래치 대입 · 분기 · 반환 무편집.\n"
     "- High-risk impact: 간접(청산 관측 루프 생존). 판정 · 발의 무관(기록은 ObserveOnce 의 맨 마지막 defer)."),
    ("internal/app/engine/a225_evidence_probe_test.go", "a225OpsQueries",
     "a225 증거 시험 `TestA225EvidenceOpsQueries`(호출 자리 L307 하나 — rg)의 헬퍼: a225 change 의 `analysis/ops-queries.sql` 을 읽어 「-- Qn:」 머리 단위로 나눔. "
     "편집 전에는 활성 change 경로 하나만 읽어, a225 archive(`8c7b20451`)가 파일을 `openspec/changes/archive/2026-12-05-a225-…/` 로 옮긴 뒤 base `c7fec3694` 에서 "
     "「no such file or directory」 로 FAIL(a225 게이트는 archive 전에 돌아 못 봄).",
     {"pre": "Manager 결정: 읽기 앞에 활성 경로 · archive glob(`openspec/changes/archive/*-a225-…/analysis/ops-queries.sql`) 두 패턴으로 찾고 일치가 정확히 하나가 아니면 "
             "`t.Fatalf`(선례 `internal/journal/a087_exit_slippage_query_test.go:22`). 나누기 루프 무편집.",
      "post": "3.x(Manager 추가): 읽기 앞에 두 패턴 glob 루프 + 「일치 정확히 하나」 검사(0 · 2 이상이면 t.Fatalf) — a087 선례와 같은 모양. 나누기 루프 무편집."}[MODE],
     [("ops-queries.sql 위치", "활성 change 또는 archive 아래 정확히 하나", "openspec/changes(작업 트리, 시험 cwd = 패키지 디렉터리)", "0 · 2 이상이면 t.Fatalf(post)")],
     "불변식: 생산 코드 무관(시험 헬퍼). 나눈 질의 · 라벨은 파일 내용이 같으면 편집 전과 같음.",
     "- Safe edit boundary: 파일을 찾는 앞부분만. 나누기 분기 무편집.\n- High-risk impact: 없음(시험 헬퍼 — gate ⑤ 대상이라 번들).",
     "`TestA225EvidenceOpsQueries`(호출 자리 base L307 · 편집 뒤 L323 — rg; 시험 파일은 커버리지 계측 밖이라 분기별 커버리지 없음)"),
]


def slug(value: str) -> str:
    return re.sub(r"[^a-z0-9._-]+", "-", value.lower()).strip("-")


def bundle_dir(file: str, func: str) -> Path:
    return FLM / f"{slug(Path(file).parent.as_posix().replace('/', '-'))}--{slug(func)}"


def do_ast(logicmap: str) -> None:
    for file, func, *_ in T:
        if ONLY and func.split(".")[-1] != ONLY:
            continue
        d = bundle_dir(file, func)
        d.mkdir(parents=True, exist_ok=True)
        out = subprocess.run([logicmap, "--file", file, "--func", func], cwd=ROOT, capture_output=True, text=True, check=True)
        (d / "ast.json").write_text(out.stdout, encoding="utf-8")
        subprocess.run([sys.executable, "-I", "tools/logic-map/risk_pattern_report.py", file, "--output", str(d / "risk-pattern-report.md")],
                       cwd=ROOT, check=True)
        print(d.name)


def esc(text: str) -> str:
    return text.replace("|", "\\|").replace("`", "'")


def short(key: str) -> str:
    return "`" + key.split(":", 1)[1] + "`"


def red_failures() -> set[str]:
    # post 판: red.txt 의 「--- FAIL: 이름」(최상위 · subtest 의 최상위 이름)을 모음 — BTM 의 RED observed 칸.
    path = BASE / "tdd/red.txt"
    if MODE != "post" or not path.exists():
        return set()
    return {m.group(1).split("/")[0] for m in re.finditer(r"--- FAIL: (\S+)", path.read_text(encoding="utf-8"))}


def do_render() -> None:
    cov_path = BASE / f"harness/btm-coverage-{MODE}.json"
    cov = json.loads(cov_path.read_text()) if cov_path.exists() else {}
    red = red_failures()
    for file, func, role, plan, inputs, invariant, safety, *callers in T:
        if ONLY and func.split(".")[-1] != ONLY:
            continue
        d = bundle_dir(file, func)
        ast = json.loads((d / "ast.json").read_text())
        src = (ROOT / file).read_text(encoding="utf-8").splitlines()
        q = f"{ast['receiver']}.{ast['function']}" if ast.get("receiver") else ast["function"]
        s, e = ast["start"]["line"], ast["end"]["line"]
        brs = ast.get("branches") or []
        rets = ast.get("returns") or []
        calls = ast.get("calls") or []
        rows = cov.get(d.name, {})
        lines_sorted = sorted(b["at"]["line"] for b in brs)

        def ret_after(line: int) -> str:
            nxt = [x for x in lines_sorted if x > line]
            bound = nxt[0] if nxt else e + 1
            found = [r["at"]["line"] for r in rets if line <= r["at"]["line"] < bound]
            return f"return(L{found[0]})" if found else "—"

        def tests_for(bid: str) -> tuple[str, str, str]:
            if callers:  # 시험 파일의 함수 — 커버리지 계측 밖이라 호출 시험으로 적음
                red_cell = "해당 없음(편집 전)" if MODE == "pre" else "FAIL(red-a225-path.txt): `TestA225EvidenceOpsQueries`(편집 전 파일 못 찾음)"
                return (f"호출 시험: {callers[0]}", "PASS(selected 시험)" if MODE == "post" else "base 에서 FAIL(파일 없음 — red-a225-path.txt)", red_cell)
            r = rows.get(bid, {"taken": [], "reached": []})
            if r["taken"]:
                names = ", ".join(short(k) for k in r["taken"][:2])
                more = f" 외 {len(r['taken']) - 2}" if len(r["taken"]) > 2 else ""
                failed = sorted({k.split(":", 1)[1] for k in r["taken"]} & red)
                red_cell = ("FAIL(red.txt): " + ", ".join(f"`{n}`" for n in failed[:2]) + (f" 외 {len(failed) - 2}" if len(failed) > 2 else "")) \
                    if failed else ("해당 없음(편집 전)" if MODE == "pre" else "red.txt FAIL 시험 중 이 분기를 탄 것 0(대조 · 회귀)")
                return (f"taken: {names}{more}", "PASS · taken(커버리지)", red_cell)
            if r["reached"]:
                names = ", ".join(short(k) for k in r["reached"][:2])
                return (f"시험 없음(본문 미실행) — 조건만 평가: {names}", "—", "—")
            return ("시험 없음(후보 시험 중 이 분기에 닿는 것 0)", "—", "—")

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {LABEL}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`",
               f"- 시험 대응: `analysis/harness/btm-coverage-{MODE}.json`(분기별 커버리지 실측, `harness/btm_coverage.py {MODE}`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "",
               f"**a226 편집 {'예정(design)' if MODE == 'pre' else '결과(3.1 · 3.2)'}.** {plan}", "",
               "## Inputs and invariants", "",
               "| Input/state | Valid range | Source of truth | Failure behavior |", "|---|---|---|---|"]
        flm += [f"| {a} | {b} | {c} | {x} |" for a, b, c, x in inputs]
        flm += ["", invariant, "", "## Branches and early returns", "",
                "Exact AST return positions: " + (", ".join(f"{r['at']['line']}:{r['at']['column']}" for r in rets) or "없음"), "",
                "| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |",
                "|---|---|---|---|---|---|"]
        for b in brs:
            cond = esc(src[b["at"]["line"] - 1].strip())
            flm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{cond}` | 원문 참조 | {ret_after(b['at']['line'])} | {tests_for(b['id'])[0]} |")
        flm += ["", "## Calls and live bindings", "",
                "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        seen = {}
        for c in calls:
            seen.setdefault(c.get("text") or f"<{c.get('kind', 'call')}: 함수 리터럴>", c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거({MODE}-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 상태 변경은 위 분기 원문과 호출 표가 전부임." + (" a226 편집 뒤(3.3) 다시 만듦." if MODE == "pre" else
                                                     " 편집 전 판은 git 역사의 1.4 커밋."), "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {LABEL}. AST branches {len(brs)}.",
               ("- RED observed 는 편집 전이라 해당 없음. GREEN 은 커버리지 실측(`analysis/harness/btm-coverage-pre.json` · `.log`, 편집 전 HEAD).\n"
                "- a226 의 새 시험(design 「시험」 1~8)은 3.1 RED 뒤 post 판에서 이 표에 들어감.") if MODE == "pre" else
               "- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).",
               "", "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            test, green, red_cell = tests_for(b["id"])
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | {test} | {red_cell} | {green} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")

        risk = (d / "risk-pattern-report.md").read_text(encoding="utf-8")
        found = [int(m.group(1)) for m in re.finditer(rf"`{re.escape(file)}:(\d+)`", risk)]
        inside = sorted({n for n in found if s <= n <= e})
        tag = f"분류(a226 {'1.4' if MODE == 'pre' else '3.3'}"
        note = (f"\n{tag}, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 검토 후보" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if tag not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
