#!/usr/bin/env python3
"""a218 3.3 — 편집 후(post-edit) FLM/BTM 번들 재생성(gen_flm_preedit.py 를 기계 변환한 판 — 역할 · 입력 · 불변식 문장은 같은 T 표,
「편집 예정」 문장은 아래 POST 표의 「편집(반영)」 문장으로 바꿈, record 번들은 무편집이라 지움).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 만듦
  render : ast.json · 소스 원문 · btm-coverage-post.json(편집 후 커버리지)로 FLM · BTM 을 씀. RED 열 = analysis/tdd/red.txt 의 FAIL 이름.

좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0).
사용: python3 -I gen_flm_post.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_post.py render <worktree>
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a218-raise-stop-line-for-all-positions"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
PRE = "편집 후 판(a218 GREEN, HEAD `" + subprocess.run(["git", "rev-parse", "--short", "HEAD"], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip() + "` + 작업 트리)"
RED = {m.group(1) for m in re.finditer(r"--- FAIL: (Test\w+)", (BASE / "tdd/red.txt").read_text(encoding="utf-8"))}

# (파일, 함수, 역할, a218 편집 예정, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/app/engine/exitloop.go", "ExitObserver.judge",
     "포지션 하나의 판정 진입: 시세 사용 가능 확인 → 보류 발의 정리(noteHeldProposal) → 신원 오류 거절 → 재판정 표지 스탬프 → 비용 포함 본전 계산 → 정책 kind 로 judgeLadder / judgeRatchet 분기.",
     "B6(L1042) 뒤 · B7 switch(L1047) 앞: D4 — `floorExpectedState != nil ∧ quote < floorExpectedState.Baseline` 이면 a150 하한을 뺌(`m.state = *floorExpectedState`, 울타리 nil — 토글 무관); D1 — 그 뒤 KR 추적 하한 overlay 호출 한 줄(새 파일 `a218_trailing_floor.go`, 토글 거짓 · `m.reJudge`(B4 L1026) 이면 첫 줄 반환 — D3 reJudge 제외).",
     [("`quote`", "quoteUsable 참", "observe 일괄 시세", "B1 → 판정 없음"),
      ("`m.state`", "workingSet 이 읽은 행(a150 floor 가 이미 올렸을 수 있음)", "journal OpenExitStateResults", "B3 → alertRefused"),
      ("`breakEven`", "양의 decimal", "o.breakEven(Costs 모형)", "B6 → alertRefused, 판정 없음")],
     "불변식: overlay 는 본전이 계산된 뒤에만(B6 통과), 정책 identity · 진입가 · 초기 손절 · 고점 · rung · 익절 비율 · generation 무편집.",
     "- Safe edit boundary: B6 와 B7 사이 한 줄(+ D3 (ii) 면 switch 반환값 처리).\n- High-risk impact: yes(손절 판정 입력 보호선)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.record",
     "판정 스냅숏으로 ExitJudgement 를 만들고(Provenance · LifecycleGeneration · LifecycleVersion · ExpectedFloorState) floor 보류 / 정리 갈래 / 무장 결정 뒤 RecordExitJudgementResult → 무장되면 submit.",
     "개정 design 에서는 **편집 예정 없음** — D4 가 B5 대신 judge 에서 a150 하한을 빼는 것으로 바뀌었고(record B5 유지), D3 재평가 자리는 judgeLadder · judgeRatchet. Manager 지시 목록에 있어 pre-edit 판을 남김(3.3 에서 무편집이면 지움).",
     [("`snapshot`", "평가기 출력(ObservedPrice = quote.Price)", "judgeLadder / judgeRatchet", "—"),
      ("`m.floorExpectedState`", "nil 또는 상향 전 행 사본", "workingSet B31(a150) · D1 overlay(a218)", "저널 울타리 B12-B17 → ErrExitObservationConflict")],
     "불변식: 기록이 제출보다 먼저(크래시 계약). 기록 실패면 제출 없음. 보호 발의는 B5 외 어떤 갈래도 보류하지 않음.",
     "- Safe edit boundary: B5 조건식.\n- High-risk impact: yes(손절 · 익절 발의 무장 시점)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.ObserveOnce",
     "청산 주기 하나: SLO 양보 → workingSet → 일괄 시세 → 포지션별 judge → reportSourceAge → settleUnobserved.",
     "D5: settleUnobserved(L570) 뒤 · return(L571) 앞에 눌림 기록 호출 한 줄(새 파일 함수 — 토글 판단 · recover · 로그는 그 함수 안). 쓰기 기한 방식은 edit-surface (바)-D5 탐침 결과로 Manager 결정 대기(context 기한이 busy 대기를 못 끊음).",
     [("`states`", "workingSet 결과", "journal", "B2 → cycle.Err"),
      ("`quotes`", "symbol → observedQuote", "o.observe", "B4 → checkOutage")],
     "불변식: 판정 · 제출이 모든 보고 · 기록보다 먼저, 기록 실패가 판정을 막지 않음.",
     "- Safe edit boundary: L570 뒤 호출 한 줄.\n- High-risk impact: 간접(주기 끝 — 판정 뒤, 단 저널 잠금 대기가 다음 주기 손절을 늦출 수 있음 — 탐침 참조)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.checkLadderPolicyStillFits",
     "정책 ID 해소 뒤 심층 방어: 저장 rung 이 표에 있고 그 rung 의 lock 이 행 보호선보다 강하지 않은지(표 교체 탐지).",
     "D2: L1301 의 비교 대상을 a218 하한 전 보호선으로(edit-surface (나) 권고 — design 문구의 `floorExpectedState.Baseline` 은 a150 까지 바꿔 개정 design 의 「a150 은 보고만」 과 충돌, Manager 결정).",
     [("`m.state.ActiveRung`", "NoRung 또는 표 안 index", "exit_states.active_rung", "B2 → 오류"),
      ("`m.state.Baseline`", "판정 입력 보호선(overlay 뒤 값)", "workingSet / judge", "B5 → 오류(alertRefused, 판정 없음)")],
     "불변식: 순수 판정(쓰기 없음).",
     "- Safe edit boundary: L1301 의 비교 대상 값.\n- High-risk impact: yes(거절이면 그 포지션 손절 판정 없음)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.judgeLadder",
     "LADDER 판정: ladderFor → checkLadderPolicyStillFits → snapshotContext → EvaluateLadderSnapshot → ChangedFromState → requiresFullJudgement 로 refresh / record.",
     "D3: 평가(L1173) · B6(L1174) 뒤 · ChangedFromState(L1180) 앞에서 a218 하한이 섰으면 (a) `snapshot.ExecutableProposal()` 이 비지 않음 또는 (b) `exitpolicy.SelectRecoverySnapshot(저장 line, snapshot)` 오류일 때 a218 이 바꾼 값만 되돌려 같은 관측가로 재평가(또는 두 judgeX 가 부르는 새 헬퍼).",
     [("`m.state.Baseline`", "overlay 뒤 값", "judge", "—")],
     "불변식: 평가 실패는 alertRefused 뒤 nil(다음 주기 재시도).",
     "- Safe edit boundary: L1174 와 L1180 사이.\n- High-risk impact: yes(LADDER 손절 · 익절 판정)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.judgeRatchet",
     "RATCHET 판정: 정책 identity 확인 → snapshotContext → EvaluateRatchetSnapshot → ChangedFromState → requiresFullJudgement 로 refresh / record.",
     "D3: 평가(L1107) · B4(L1108) 뒤 · ChangedFromState(L1114) 앞에서 judgeLadder 와 같은 (a) · (b) 판정과 되돌림 · 재평가.",
     [("`m.state.Baseline`", "overlay 뒤 값", "judge", "—")],
     "불변식: 평가 실패는 alertRefused 뒤 nil.",
     "- Safe edit boundary: L1108 와 L1114 사이.\n- High-risk impact: yes(RATCHET 손절 · 익절 판정)."),
    ("internal/config/engine.go", "mergeEngine",
     "설정 파일의 engine 블록(raw 포인터)을 기본값 위에 병합: autostart · adoption · exit_policy · notifications · a163/a197 토글 → automation_gate 조기 반환 → 게이트 값.",
     "D6: a197 토글 병합(L374-376) 뒤 · automation_gate 조기 반환(L377) 앞에 `raw.ExitTrailingFloor != nil` 갈래 하나(a163 · a197 과 같은 모양).",
     [("`raw`", "nil 또는 파싱된 engine 블록", "config.json", "B1 → 기본값 그대로")],
     "불변식: 조기 반환 앞의 키는 automation_gate 없는 파일에서도 병합됨.",
     "- Safe edit boundary: L376 와 L377 사이 if 하나.\n- High-risk impact: 간접(토글 값 해석)."),
    ("internal/app/engine/exitwiring.go", "Context.ExitObserver",
     "생산 청산 관측기 조립: 저널 · 시세 · Retrier · 발급기 · 게이트웨이 · 기록 전용 알림기 · 로드된 설정 토글(호출자 값 덮음) · floor 판독기 → NewExitObserver.",
     "D6: L360 근처에 `opts.<추적 하한 토글> = c.Config.Engine.ExitTrailingFloor` 한 줄(기동 때 고정, 호출자 값과 무관하게 덮음 — a163 · a197 과 같은 규칙).",
     [("`c.Config`", "기동 때 로드된 설정", "NewContext", "—")],
     "불변식: 토글은 로드된 설정에서만 옴(cmd/tossctl a163 census 가 engineRuntime 리터럴의 SourceAgeReport 키 금지 — 새 키도 같은 규칙).",
     "- Safe edit boundary: 대입 한 줄.\n- High-risk impact: 간접(토글 배선)."),
    ("internal/app/engine/engine.go", "NewContext",
     "엔진 기동: 주문 경로 · audit 로그 · 게이트 상태 · 알림 해석 → 기동 audit(recordGateSettings + a197 행) → 계좌 · 저널 · 훅 · 게이트웨이 · Guardian · 인터록 → Context.",
     "D6(개정 — a197 선례): a197 RecordChange(L496-499) 뒤에 같은 모양 · 같은 실패 의미(기록 못 하면 기동 거절, 문구는 그 행 이름 — r1 P3-5)의 `engine.exit_trailing_floor` RecordChange 한 갈래. a166 shapes.json 의 NewContext 값 갱신 필요.",
     [("`cfg`", "로드된 설정", "NewOrderPath", "audit 실패 → 기동 거절")],
     "불변식: audit 은 어떤 거절보다 먼저 기록, 기록 실패면 기동 거절.",
     "- Safe edit boundary: L499 와 계좌 해석(L507) 사이.\n- High-risk impact: 간접(기동 audit)."),
    # 2.1(구현자, 2026-12-03) 추가 — D5 「핸들 수명은 엔진 저널과 같고 종료에 닫음」 의 닫는 자리. 1.3 편집 표면에 없던 함수라 편집 전에 번들을 만듦.
    ("internal/app/engine/engine.go", "Context.Close",
     "엔진 Context 의 종료: 저널 핸들을 떼어 내고(c.Journal = nil) 닫음.",
     "D5: 저널을 닫기 전에 눌림 기록 전용 핸들(토글 참일 때만 열림, Context 필드)을 닫고 nil 로 비우는 갈래 하나. 저널 닫기 갈래는 무편집.",
     [("`c`", "nil 또는 NewContext 결과", "NewContext", "B1 → nil 반환")],
     "불변식: 여러 번 불러도 안전(필드를 nil 로 비운 뒤 닫음), 저널 닫기 오류만 반환.",
     "- Safe edit boundary: B1 뒤 · `j := c.Journal` 앞.\n- High-risk impact: 간접(종료 순서 — 판정 경로 아님)."),
    ("internal/journal/schema_test.go", "TestSchemaTablesAndColumns",
     "저널의 모든 표 이름 · 주요 열을 고정하는 schema census 시험.",
     "D5(v38): 표 목록 `wantTables` 에 `exit_giveback_marks` 한 줄(사전순 자리).",
     [("새 저널", "현재 SchemaVersion", "openTestJournal", "—")],
     "불변식: 시험 함수.",
     "- Safe edit boundary: 표 이름 목록.\n- High-risk impact: no."),
    ("internal/journal/a217_reapply_test.go", "TestA217MigrationV36ToV37AddsOnlyTheCompanionTable",
     "v36 → v37 마이그레이션이 동반 표만 더하고 기존 표 정의 · 행을 보존함을 고정. L644 가 상수 `SchemaVersion != 37` 도 단언함.",
     "D5(v38): L644 의 상수 단언 `SchemaVersion != 37` 이 v38 에서 깨짐 → 그 항을 빼거나 `openJournalAtSchema(…, 37)` 의 버전 단언만 남김(마이그레이션 의미 무변).",
     [("v36 저널", "openJournalAtSchema(36)", "시험 픽스처", "—")],
     "불변식: 시험 함수.",
     "- Safe edit boundary: L644 상수 단언 한 항.\n- High-risk impact: no."),
]


# 편집(반영) 문장 — 3.2 GREEN 의 실제 편집(design 근거). record 는 편집하지 않아 번들을 지움(Pre-Edit 선언).
POST = {
    "ExitObserver.judge": "B6 본전 계산 앞에 D4 `m = dropBreachedAdmittedFloor(m, quote)`(토글 무관 — 울타리 있고 관측가 < 저장 보호선이면 a150 하한 · 울타리를 빼고 표 교체 방어 비교값은 a150 값으로 남김), 본전 뒤 · switch 앞에 D1 `m = o.raiseTrailingFloor(m, quote, breakEven)`(a218_trailing_floor.go — 토글 거짓 · reJudge · KR 아님 · 무장 전 · 하한 ≤ 보호선 · 하한 ≥ 관측가면 무동작). 그 밖 갈래 무편집 — 렌더 diff `analysis/render-hash/judge-diff.txt`.",
    "ExitObserver.ObserveOnce": "D5(구현 리뷰 r1 P3-2 · P3-4 처분 반영): 함수 첫머리에 `giveback := &givebackCycle{…}` · `defer o.recordGivebackMarks(ctx, giveback)`(맨 먼저 등록 → settleUnobserved · 주문 줄 · 보호 경보 defer 뒤 맨 마지막에 돎), `giveback.at = observation.at`, 작업 집합 성공 뒤 `giveback.states = states`, 순회의 판정 진입 자리에 `giveback.judged[id] = quote`(시세 없음 · 만료로 건너뛴 포지션은 안 넣음). 토글 · 핸들 판단 · 거절(refused) 제외 · recover · 실패 로그 · 커밋 뒤 메모리 갱신은 a218_giveback.go. 자리는 구조 시험 TestA218GivebackRecordingRunsAfterTheCycleSettles 가 고정.",
    "ExitObserver.checkLadderPolicyStillFits": "D2: 비교값 · 오류 문구의 보호선을 `m.ladderFitBaseline()` 으로 — a218 하한 전 값(a150 이 올렸으면 그 값, D4 로 a150 을 뺀 주기에도 a150 값), 비면 m.state.Baseline(편집 전과 같음). 시험 15 (가)(나)(다).",
    "ExitObserver.judgeLadder": "D3: 평가 실패 갈래 뒤 · clearRefused 앞에 `if o.trailingFloorMustYield(m, snapshot) { return o.judgeLadder(ctx, m.withoutTrailingFloor(), …) }` — 하한을 넣은 평가에 (a) 실행 가능한 발의 또는 (b) SelectRecoverySnapshot(저장 line, 평가) 거부면 a218 이 바꾼 것만 되돌린 m 으로 처음부터 다시 판정(평가 입력 · 복구 정책을 새로 만듦, 되돌린 m 은 a218 표지가 없어 재귀 깊이 1).",
    "ExitObserver.judgeRatchet": "D3: judgeLadder 와 같은 갈래 하나(평가 실패 뒤 · clearRefused 앞, 재귀 깊이 1).",
    "mergeEngine": "D6: a197 갈래 뒤 · automation_gate 조기 반환 앞에 `raw.ExitTrailingFloor != nil` 갈래 하나(a163 · a197 과 같은 모양).",
    "Context.ExitObserver": "D6 · D5: `opts.TrailingFloor = c.Config.Engine.ExitTrailingFloor`, `opts.GivebackMarks = c.givebackMarksHandle(opts.TrailingFloor)`(토글 참일 때만 한 번 엶 · 실패면 로그 뒤 nil), `opts.GivebackLog = c.Log` — 호출자 값과 무관하게 덮음(기동 때 bool 사본, 주기 재읽기 없음).",
    "NewContext": "D6: a197 RecordChange 뒤 같은 모양 · 같은 실패 의미(기록 못 하면 기동 거절, 문구는 그 행 이름 — r1 P3-5)의 `engine.exit_trailing_floor` RecordChange 한 갈래. a166 shapes.json 갱신(`analysis/render-hash/newcontext-shape-diff.txt`).",
    "Context.Close": "D5: 저널 닫기 전에 전용 핸들을 필드에서 떼어 닫는 갈래 하나(토글 참으로 열렸을 때만). 저널 닫기 갈래 무편집.",
    "TestSchemaTablesAndColumns": "D5(v38): 표 목록 `wantTables` 에 `exit_giveback_marks` 한 줄(주석 포함, 사전순 자리).",
    "TestA217MigrationV36ToV37AddsOnlyTheCompanionTable": "v38: 상수 단언 `SchemaVersion != 37` 항 삭제(열린 저널 버전 37 단언 유지 — 이 시험은 v37 단계만 잼).",
}
T = [(f, fn, role, POST[fn], inputs, inv, safety) for (f, fn, role, _plan, inputs, inv, safety) in T if fn != "ExitObserver.record"]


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

        def red_for(bid: str) -> str:
            if test_fn:
                return "해당 없음(시험 함수)"
            names = [k.split(":", 1)[1] for k in rows.get(bid, {"taken": []})["taken"]]
            hit = [n for n in names if n in RED]
            return f"FAIL(red.txt): `{hit[0]}`" + (f" 외 {len(hit) - 1}" if len(hit) > 1 else "") if hit else "—(기존 동작 · RED 대상 아님)"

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

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {PRE}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`",
               "- 시험 대응: `analysis/harness/btm-coverage-post.json`(편집 후 분기별 커버리지 실측, `harness/btm_coverage_post.py`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "", f"**a218 편집(반영 — design 근거).** {plan}", "",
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
            flm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{cond}` | 원문 참조(편집 후) | {ret_after(b['at']['line'])} | {test} |")
        if not brs:
            flm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | — | " + (f"return(L{rets[0]['at']['line']})" if rets else "—") + " | "
                       + tests_for("B1")[0] + " |")
        flm += ["", "## Calls and live bindings", "",
                "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        seen = {}
        for c in calls:
            seen.setdefault(c["text"], c["at"]["line"])
        flm += [f"| `{esc(name)}` | 기계 열거(post-edit) | 원문 L{line} 참조 | AST L{line} |" for name, line in seen.items()] or \
               ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "",
                "- 이 번들은 편집 후 판 — 상태 변경은 위 분기 원문 · 호출 표와 소스의 a218 한글 주석이 정본. 편집 전 판은 git 이력(커밋 dc5a1e737).", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed: 그 분기를 타는 시험 중 `analysis/tdd/red.txt` 에 FAIL 로 적힌 a218 시험이 있으면 그 이름, 없으면 기존 동작(RED 대상 아님). GREEN 은 편집 후 커버리지 실측(`analysis/harness/btm-coverage-post.json` · `.log`).", "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            test, green = tests_for(b["id"])
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | {test} | {red_for(b['id'])} | {green} |")
        if not brs:
            test, green = tests_for("B1")
            btm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | {test} | {red_for('B1')} | {green} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")

        risk = (d / "risk-pattern-report.md").read_text(encoding="utf-8")
        found = [int(m.group(1)) for m in re.finditer(rf"`{re.escape(file)}:(\d+)`", risk)]
        inside = sorted({n for n in found if s <= n <= e})
        note = (f"\n분류(a218 3.3, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 편집 후 판 기준, 검토 후보" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a218 3.3" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
