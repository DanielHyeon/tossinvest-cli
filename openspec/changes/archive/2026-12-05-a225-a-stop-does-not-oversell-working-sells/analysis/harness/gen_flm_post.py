#!/usr/bin/env python3
"""a225 3.3 — 편집 후(post-edit) FLM/BTM 번들 재생성(gen_flm_preedit.py 를 a222 gen_flm_post.py 와 같은 방식으로 판 표기 · 편집 결과 문장 · 커버리지 입력 · RED 열만 바꿈).
(원래 머리) a225 1.4 — 편집 전(pre-edit) FLM/BTM 번들 생성(a223 harness/gen_flm_preedit.py 를 옮겨 대상 · 문장만 바꿈).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 만듦
  render : ast.json · 소스 원문 · btm-coverage.json(커버리지로 잰 분기별 시험)으로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · a225 편집 예정 ·
입력 · 불변식 · 안전 결론 문장뿐. 편집 예정 문장은 design D1~D8 과 edit-surface.md 판정을 옮긴 것이며 design v2(8ed17867a) 기준 · Manager freeze 전이다.
대상: edit-surface §1 의 기존 함수 셋 + Manager r2 Q1(b) 로 더한 `ExitObserver.applyFloor` — `ExitObserver.submit`(D1 · D3 · D5 · D6) · `ExitObserver.endExitOrderCycle`(D2) ·
`Context.ExitObserver`(판독기 배선 — edit-surface 질문 Q1 이 W1 일 때만 편집).
사용: python3 -I gen_flm_preedit.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_preedit.py render <worktree>
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a225-a-stop-does-not-oversell-working-sells"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
PRE = "편집 후 판(a225 3.1 RED · 3.2 GREEN — freeze `8924b229e` 기준)"

# (파일, 함수, 역할, a225 편집 예정, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/app/engine/exitloop.go", "ExitObserver.submit",
     "무장된 청산 발의를 브로커에 냄(호출자 `record` L1532 하나 — CodeGraph 1.6.7 「1 caller」). 순서: 지정가 고르기(L1577 `exitLimitPrice`) → "
     "RECONCILE 확정 하한(L1578 `applyFloor`, B1 산술 실패면 해제 없이 오류) → 0 주면 해제(B2 L1586, `release(ProposalRefused)` · a129 줄 `confirmed_floor_zero`) → "
     "Guardian 발행(B3 L1608 거절이면 critical `exit.proposal_refused` · 해제) → intent 부착(B4) → 주문 의도(B5) → `Place`(L1635, 보호면 Critical 예산 B6) → "
     "보호면 하한가 시도 표시(B7) → 결과 switch(B8): 확정(B9) · 모호(B10 — 무장 유지) · 종목 진행 중(B12 — 지연 · 취소 해제) · 기록 미종결(B13 — 무장 유지 · 오류) · "
     "그 밖(B15 default — `alertProposalRefused` · a197 대기열(B17 `externalBuyOpens`) · 해제).",
     "D1(design v2): B15(default) 안, a197 대기열(B17) 뒤에 「`isProtective` ∧ `FAILED_CONFIRMED` ∧ `out.Reason == journal.ReasonDispatchRejected` 이면 a225 대기열에 넣기」 한 갈래(판정 경로 — 브로커 호출 · 원장 쓰기 0; `ClassifyBrokerRefusal` 사유 · 반대 미체결 제외). "
     "D3 · D5 · D6: B1 블록 끝(L1584) 뒤 · L1585 `exitOrderLineFor` 앞(= `applyFloor` 뒤 · `IssueReduction` 앞)에 상한 한 줄(새 파일 함수 호출) — 보호 손절이면 기억을 소비(한 번 쓰기)하고, 새것(판독 요청 시작 `o.clk` 뒤 5 초 이내 · 같은 세대)이며 `1 ≤ floor(매도가능) < submitQuantity` 일 때만 줄임 — "
     "줄 · Guardian · 주문 의도가 상한 뒤 수량을 씀, 확정 하한과의 min 은 순서 무관. "
     "a225 는 0 주 · 억제를 만들지 않으므로 B2(0 주 → 해제) 무편집, 새 release · 새 critical 0. 상한이 걸리면 `capped=true` 로 a129 줄 · 확정 로그에 실음(edit-surface Q1 제안). "
     "a087 구조 핀(`exitLimitPrice` < `applyFloor`, `exitOrderLineFor` 6번째 인자 `choice`, `Place` < `markProtectiveAttempt`)을 지킴. a163 렌더 해시 대상 아님(`record` 무편집).",
     [("`quantity`", "양의 평문 십진(`snapshot.ProjectedQuantity` = `ProjectWholeShares(보유, 비율)` — 손절은 비율 1 · 내림)", "호출자 `record` L1398(평가기 스냅숏)", "B1 산술 실패 → 오류 반환(해제 없음)"),
      ("`proposal`", "`exitpolicy.Proposal` — `isProtective` = BASELINE_BREACH_EXIT · LADDER_STOP", "`snapshot.ExecutableProposal()`(record L1397)", "—"),
      ("`o.opts.Floor`", "nil(캡 없음) 또는 FloorSource", "ExitObserverOptions.Floor(생산: `exitSideFloor`)", "오류면 `applyFloor` 가 \"0\" 반환(0 주 · critical a091)"),
      ("`o.opts.Submit.Place` 결과 `out`", "`execgw.Outcome`(State · Reason · AttemptID · Detail)", "게이트웨이(분류 `classifyMutation` — 422 = FAILED_CONFIRMED `dispatch_rejected_by_broker`)", "B8 switch 갈래별"),
      ("(a225 새) 포지션별 매도가능 기억", "{세대, floor(매도가능) ≥ 1, 판독 요청 시작 시각(`o.clk`)}", "주기 끝 a225 단계(새 파일)", "없음 · 5 초 초과 · 다른 세대 · 판정 수량 이상이면 상한 없음(D3 · D5)")],
     "불변식: 보호 손절의 첫 제출 앞 브로커 조회 0(main spec exit-policy 「보호 손절의 첫 제출 앞에 브로커 조회를 더해서는 안 된다」) — a225 상한은 메모리만 읽음. "
     "모호(B10) · 미종결(B13)은 발의 무장 유지(이중 매도 금지), 그 밖 비수용은 해제(재발의). 제출 수량 ≤ 판정 수량(applyFloor · a225 상한 모두 줄이는 쪽만).",
     "- Safe edit boundary: L1584 뒤 · L1585 앞 상한 한 줄 · B15 안 대기열 넣기 한 갈래. B1~B14 · B16~B18 조건 무편집.\n"
     "- High-risk impact: yes(보호 손절의 제출 수량 · 제출 여부)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.applyFloor",
     "RECONCILE 확정 하한으로 청산 수량을 줄임(호출자 `submit` L1578 하나 — rg 실측). Floor nil 이면 그대로(B1) → `ConfirmedFloor` 오류면 \"0\" · capped(B2, a091 0 주 보고) → "
     "하한이 적용되지 않으면 그대로(B3) → 비교 산술 실패(B4) → 하한 ≥ 수량이면 그대로(B5) → 잔여 산술 실패(B6) → 하한 0 이면 0 주 보고(B7) → 부분 캡 경보(normal `exit.proposal_capped`) 후 하한.",
     "Manager r2 Q1(b) · design D6: 「확정 하한이 적용된(`applies`) 제출에서는 a225 상한을 쓰지 않고 기억만 지운다」 — 지금 반환값 (수량, capped, err) 로는 "
     "「적용됐지만 하한 ≥ 수량」(B5 갈래)을 「적용 안 됨」(B1 · B3)과 가를 수 없음. 그래서 반환값에 `applies bool` 하나를 더함(반환 문장만 바꿈 — 분기 · 조건 · 부작용 무편집). "
     "applies = ConfirmedFloor 가 적용을 말했거나 오류였음(B2 — 하한을 세우지 못한 RECONCILE 도 적용으로 봄, 「0」 을 돌려주므로 a225 와 무관).",
     [("`quantity`", "판정 수량(평문 십진)", "submit 인자", "—"),
      ("`o.opts.Floor`", "nil 또는 FloorSource", "ExitObserverOptions.Floor(생산: `exitSideFloor`)", "nil 이면 applies=false")],
     "불변식: 반환 수량 · capped · 경보 · 0 주 보고는 편집 전과 같음(a091 「applyFloor 의 반환값은 이 파일이 생기기 전과 같음」 문장과 같은 규칙). 새 반환값은 판독만.",
     "- Safe edit boundary: 시그니처의 반환값 하나 · return 문장 8 곳의 값 하나. 분기 조건 무편집.\n- High-risk impact: 간접(a225 상한을 쓸지 가르는 신호)."),
    ("internal/app/engine/exit_order_log.go", "ExitObserver.endExitOrderCycle",
     "ObserveOnce 의 defer(L524, 호출자 하나) — 모든 return 경로에서 그 주기의 판정 · 제출 뒤에 돎. 순서: a197 외부 매수 단계(L237) → a207 해소 알림(L239) → "
     "전용 로거 없으면 반환(B1 L240) → a129 줄 쓰기(B2) · a198 취소 실패 줄 → 거절 래치 정리(B3 · B4) → 체결 따라가기(시한 `exitFillReadBudget`).",
     "D2: L237 `o.runExternalBuyStage(ctx)` 바로 뒤(L239 앞)에 a225 단계 호출 한 줄(`B1` 조기 반환 앞 — 전용 로거 유무와 무관, a197 · a207 과 같은 규칙). a197 먼저(D2). "
     "그 주기에 a197 단계가 브로커 판독을 했으면 a225 는 건너뜀(D2) — 판별은 edit-surface Q2((가) a197 호출 전 대기열 길이를 읽는 한 줄 권고). 주기당 한 포지션 · 포지션당 10 초 이상 간격 · 판독 직전 원장 재확인. "
     "분기 · 반환 무편집. 판독 시한 1.5 초만큼 다음 주기 시작이 밀릴 수 있음(design D8 공시).",
     [("`o.externalBuyQueue` 등 주기 대기열", "이 주기에 판정 경로가 넣은 것", "submit(같은 goroutine)", "단계가 비움"),
      ("`o.opts.ExitOrderLog`", "nil 또는 로거", "ExitObserverOptions(생산 배선 engineRuntime)", "nil 이면 B1 return — a197 · a207 · (a225) 단계는 그 앞")],
     "불변식: 판정 · 제출 뒤에만 돎(같은 주기 판정을 늦추지 않음). 반환값 없음 — 주기 결과(cycle)를 바꾸지 않음.",
     "- Safe edit boundary: L237 과 L239 사이 단계 호출 한 줄(+ Q2 (가)면 L237 앞 판별 한 줄).\n- High-risk impact: 간접(손절 경로의 브로커 판독 시점 · 다음 주기 시작 지연)."),
    ("internal/app/engine/exitwiring.go", "Context.ExitObserver",
     "생산 exit 관측기 조립: 자동화 게이트(B2) · Guardian 발행 가능(B3) 검사 → 기록 전용 알림기 · exit Retrier → 판독기 · 토글을 로드된 설정으로 호출자 값과 무관하게 덮음 "
     "(a091 · a163 · a197 · a218 줄) → Floor 가 비면 `exitSideFloor(c.exitFloor, exitRetrier)`(B6) → `NewExitObserver`.",
     "design v2 시험 10: L361 근처에 매도가능 판독기 배선 한 줄 `opts.<새 필드> = c.Official`(호출자 값과 무관하게 덮음 — a197 `OpenOrders` 와 같은 규칙). "
     "판독은 이미 무조건 덮는 기록 전용 `opts.Retrier`(L338)의 `Query(ctx 1.5 s, QueryHoldings, …)` 로 감쌈(D2) — 새 retrier 배선 없음. 분기 무편집.",
     [("`c.Automation` · `c.Guardian`", "검증된 게이트 · ReductionIssuer", "엔진 조립(NewContext)", "B1~B3 → `ErrExitObserverUnavailable`"),
      ("`c.exitFloor`", "`*reconcileFloor`(생산: gateway.go L383 — official · tracker · journal · retrier)", "engineWiring.floor", "nil 이면 typed-nil 포인터(ConfirmedFloor 가 nil 수신자 처리)"),
      ("`opts`", "호출자 값(engineRuntime 리터럴)", "cmd/tossctl engine.go L677", "판독기 · 토글 · 알림 필드는 덮어씀")],
     "불변식: 알림 경로는 기록 전용(a092 C1), 브로커 판독의 401 은 exit Retrier(기록 전용 통지)를 탐(a092 k3 과 같은 원칙).",
     "- Safe edit boundary: 배선 한 줄. 분기 · 반환 무편집.\n- High-risk impact: 간접(손절 경로 판독기의 유무 — nil 이면 a225 상한 없음 = 종전 동작)."),
]


POST_PLAN = {
    "ExitObserver.submit": "3.2: ① `applyFloor` 반환값 넷째(`floorApplies`)를 받고, B1(하한 산술 실패) 뒤 · `line :=` 앞에 "
        "`submitQuantity, capped = o.capAtSellable(m, proposal, submitQuantity, capped, floorApplies)` 한 줄(분기 없음 — 상한 · 소비 · 대기열 지움 · warn 은 새 파일 "
        "a225_sellable_cap.go). 그래서 `line` · `capped` · Guardian 수량 · 주문 의도 · Place 가 상한 뒤 값을 씀(D6). ② B15 default 안 a197 갈래(B17) 뒤에 새 갈래 "
        "`if sellableCapOpens(proposal, out) { o.noteSellableRefusal(m) }`(B18 — 옛 B18 은 B19). B1~B17 조건 무편집.",
    "ExitObserver.applyFloor": "3.2: 반환값에 `applies bool`(넷째)을 더함 — return 8 곳의 값만: Floor nil · 적용 안 됨 → false, ConfirmedFloor 오류 · 적용 이후 갈래 → true. "
        "분기 · 조건 · 경보 · 0 주 보고 무편집. 호출자 submit 하나.",
    "ExitObserver.endExitOrderCycle": "3.2: 첫 문장 앞에 `a197Reads := len(o.externalBuyQueue) > 0`(Manager Q2 가 — a197 이 대기열을 비우기 전에 잼), "
        "`runExternalBuyStage` 뒤 · `flushUnblockNotices` 앞에 `o.runSellableStage(ctx, a197Reads)` 한 줄. 분기 · 반환 무편집(B1 조기 반환 앞).",
    "Context.ExitObserver": "3.2: `opts.OpenOrders` 배선 뒤에 `opts.Sellable = c.Official` 한 줄(호출자 값과 무관하게 덮음). 판독은 이미 덮은 기록 전용 `opts.Retrier` 를 탐. 분기 무편집.",
}
T = [(f, fn, role, POST_PLAN[fn], inputs, inv, safety) for f, fn, role, _plan, inputs, inv, safety in T]


def slug(value: str) -> str:
    return re.sub(r"[^a-z0-9._-]+", "-", value.lower()).strip("-")


def bundle_dir(file: str, func: str) -> Path:
    return FLM / f"{slug(Path(file).parent.as_posix().replace('/', '-'))}--{slug(func)}"


def do_ast(logicmap: str) -> None:
    for file, func, *_ in T:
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


def do_render() -> None:
    cov = json.loads((BASE / "harness/btm-coverage-post.json").read_text())
    red_failed = set(re.findall(r"--- FAIL: (Test\w+)", (BASE / "tdd/red.txt").read_text()))
    for file, func, role, plan, inputs, invariant, safety in T:
        d = bundle_dir(file, func)
        ast = json.loads((d / "ast.json").read_text())
        src = (ROOT / file).read_text(encoding="utf-8").splitlines()
        q = f"{ast['receiver']}.{ast['function']}" if ast.get("receiver") else ast["function"]
        s, e = ast["start"]["line"], ast["end"]["line"]
        brs = ast.get("branches") or []
        rets = ast.get("returns") or []
        calls = ast.get("calls") or []
        test_fn = file.endswith("_test.go")
        rows = cov.get(d.name, {})
        lines_sorted = sorted(b["at"]["line"] for b in brs)

        def ret_after(line: int) -> str:
            nxt = [x for x in lines_sorted if x > line]
            bound = nxt[0] if nxt else e + 1
            found = [r["at"]["line"] for r in rets if line <= r["at"]["line"] < bound]
            return f"return(L{found[0]})" if found else "—"

        def tests_for(bid: str) -> tuple[str, str]:
            if test_fn:
                return ("자기 자신(시험 함수) — 실패 갈래는 통과 실행에서 안 탐", "해당 없음(시험 함수)")
            r = rows.get(bid, {"taken": [], "reached": []})
            if r["taken"]:
                names = ", ".join(short(k) for k in r["taken"][:2])
                more = f" 외 {len(r['taken']) - 2}" if len(r["taken"]) > 2 else ""
                return (f"taken: {names}{more}", "PASS · taken(커버리지)")
            if r["reached"]:
                names = ", ".join(short(k) for k in r["reached"][:2])
                return (f"시험 없음(본문 미실행) — 조건만 평가: {names}", "—")
            return ("시험 없음(후보 시험 중 이 분기에 닿는 것 0)", "—")

        def red_of(bid: str) -> str:
            taken = [k.split(":", 1)[1] for k in rows.get(bid, {}).get("taken", [])]
            failed = sorted(t for t in taken if t in red_failed)
            if failed:
                return "FAIL(red.txt): " + ", ".join(f"`{t}`" for t in failed[:2]) + (f" 외 {len(failed) - 2}" if len(failed) > 2 else "")
            return "RED 없음 — 이 분기를 탄 시험이 RED 에서 실패하지 않음(a225 이전부터 있던 분기 또는 불변식 고정 — red.txt 머리 분류)"

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {PRE}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`",
               "- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "", f"**a225 편집 결과(3.1 · 3.2).** {plan}", "",
               "## Inputs and invariants", "",
               "| Input/state | Valid range | Source of truth | Failure behavior |", "|---|---|---|---|"]
        flm += [f"| {a} | {b} | {c} | {x} |" for a, b, c, x in inputs]
        flm += ["", invariant, "", "## Branches and early returns", "",
                "Exact AST return positions: " + ", ".join(f"{r['at']['line']}:{r['at']['column']}" for r in rets), "",
                "| Branch | Anchor | Condition(소스 원문) | Mutation/side effect | Return/error | Required test |",
                "|---|---|---|---|---|---|"]
        for b in brs:
            cond = esc(src[b["at"]["line"] - 1].strip())
            test, _ = tests_for(b["id"])
            flm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{cond}` | 원문 참조 | {ret_after(b['at']['line'])} | {test} |")
        if not brs:
            flm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | — | " + (f"return(L{rets[0]['at']['line']})" if rets else "—") + " | "
                       + tests_for("B1")[0] + " |")
        flm += ["", "## Calls and live bindings", "",
                "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        seen = {}
        for c in calls:
            # 함수 리터럴 즉시 호출(`defer func(){…}()`)은 text 가 없음 — 종류로 적음(a219 에서 처음 만남).
            seen.setdefault(c.get("text") or f"<{c.get('kind', 'call')}: 함수 리터럴>", c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거(post-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임(편집 전 판은 git 역사의 1.4 커밋 06ad0d814 · 2.1 커밋 1c64bc1e3).", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed: 그 분기를 탄(taken) 시험 중 `analysis/tdd/red.txt` 에서 FAIL 한 것. GREEN: 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).", "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            test, green = tests_for(b["id"])
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | {test} | {red_of(b['id'])} | {green} |")
        if not brs:
            test, green = tests_for("B1")
            btm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | {test} | {red_of('B1')} | {green} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")

        risk = (d / "risk-pattern-report.md").read_text(encoding="utf-8")
        found = [int(m.group(1)) for m in re.finditer(rf"`{re.escape(file)}:(\d+)`", risk)]
        inside = sorted({n for n in found if s <= n <= e})
        note = (f"\n분류(a225 3.3, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 검토 후보 — 편집 후 소스 기준" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a225 3.3" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
