#!/usr/bin/env python3
"""a221 3.3 — 편집 뒤(post-edit) FLM/BTM 번들 재생성(gen_flm_preedit.py 를 옮겨 판 표지 · 편집 문장만 바꿈).

  ast    : 대상 함수마다 tools/logic-map 으로 ast.json, risk_pattern_report.py 로 risk-pattern-report.md 를 다시 만듦(편집 뒤 소스)
  render : ast.json · 소스 원문 · btm-coverage.json(편집 뒤 커버리지 재측정)으로 FLM · BTM 을 씀

좌표 · 조건 원문 · 반환 좌표 · 시험 대응은 전부 기계 산출(손으로 적은 좌표 · 시험 대응 0). 손으로 적는 것은 역할 · 입력 · 불변식 ·
안전 결론(편집 전 판 문장 그대로) + 「a221 편집(실제)」 문장뿐 — 그 문장은 GREEN ed3696411 · 3.3 diff 를 옮긴 것임.
대상: 편집 전 판과 같은 일곱(gate ⑤ 가 요구하는 수정 기존 함수 — 새 함수는 새 파일 exit_after_clear.go · exit_proposal_clears.go).
사용: python3 -I gen_flm_postedit.py ast <worktree> <logicmap-binary>
      python3 -I gen_flm_postedit.py render <worktree>
"""
import json
import re
import subprocess
import sys
from pathlib import Path

CHANGE = "a221-stop-fires-in-the-first-cycle-below-the-line"
ROOT = Path(sys.argv[2]).resolve()
BASE = ROOT / "openspec/changes" / CHANGE / "analysis"
FLM = BASE / "function-logic"
PRE = "편집 뒤 판(a221 3.3 작업 트리 — GREEN ed3696411 + 계약 시험 갱신)"

# (파일, 함수, 역할, a221 편집 예정, 입력 행들, 불변식, 안전 결론)
T = [
    ("internal/app/engine/exitloop.go", "ExitObserver.ObserveOnce",
     "관측 한 주기: 체결 감지 뒤처짐이면 양보(B1) → 작업 집합(B2 오류 · B3 빈 목록) → 시세 한 묶음(B4 오류) → 포지션 순회(B5): 시세 없음(B6) · 임대 만료(B7)는 미관측 원인만 적고, 나머지는 cycle.Judged · giveback · noteJudged 뒤 judge(B8 첫 오류 보존) → reportSourceAge → settleUnobserved.",
     "D2 · D5: B8 의 judge 반환에서 「같은 주기 재판정 대상」 표시를 받아 모으고, 순회(B5)가 끝난 뒤 · reportSourceAge · settleUnobserved 앞에서(design D2) 표시된 포지션만 그 포지션 상태를 원장에서 새로 읽어(design D3 — workingSet 전체 재호출 금지, 같은 자격 유도 재사용) **같은 시세**로 judge 를 한 번 더 부름. 재판정은 cycle.Judged · noteJudged · giveback.judged 를 다시 세지 않음(D5). 재판정 안에서는 재확인 · 표시 없음(최대 한 번). a222 가 같은 함수의 B6 · B7 사이(L573/575)에 갈래를 더함 — 겹치는 함수, 늦게 착지하는 쪽이 번들 재생성(edit-surface §6).",
     [("`o.opts.SLO`", "nil 또는 체결 감지 SLO", "엔진 배선", "B1 → 주기 양보"),
      ("`states`(workingSet)", "보유 · exit 대상 포지션(격리 행은 뒤)", "원장 Positions · OpenExitStateResults", "B2 → cycle.Err · return"),
      ("`quotes`(observe)", "기호 → observedQuote", "공식 시세 한 묶음(Retrier)", "B4 → cycle.Err · checkOutage · return"),
      ("`observation`", "주기 시각", "o.clk", "—")],
     "불변식: 포지션당 주기마다 judge 한 번(지금) — a221 뒤 표시된 포지션만 최대 두 번. 판정 순서는 states 순서(격리 행 뒤). 미관측 집계(a090)는 o.cycleUnobserved 의 owner 가 이 주기의 &cycle 일 때만 정산됨(exit_unobserved.go L93-103 · L142-146).",
     "- Safe edit boundary: B8 의 반환 처리 + 순회 뒤 · reportSourceAge 앞의 새 블록(새 헬퍼는 새 파일).\n- High-risk impact: yes(손절 판정 시점)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.record",
     "판정 기록 + 무장 시 제출: 임대(B1) → 관측 출처(B2~B4) → 무장 억제 갈래: a150 울타리(B5) / 치우기 필요(B6 · B7 orderable && (CancelPendingFirst || 전량 청산)) 안에서 재판정 익절 보류(B8) 또는 clearTheSymbol(B9 · B10 우선순위 · B11 오류) — 치움 아님(B12 → noteDelay · noteClearFailure · orderable=false · working_order_not_cleared) / 치움(B13 → clearDelay · endClearStreak) → 발의(B14 · B15) → RecordExitJudgementResult(B16~B18 오류 갈래) → 무장 아님이면 return(B19) → submit.",
     "D2 · D4: B12(치움 아님) 갈래에서 clearTheSymbol 이 「이 주기 매도 취소만이 원인이고 원장 재확인이 치움을 확인함」 을 알리면 그 판정은 무장 · 제출하지 않고(후보 A 기각) 호출자에게 같은 주기 재판정을 요청함. 첫 판정은 HEAD 보류 갈래 그대로 기록 · 커밋(design D2 · D4 확정, 격리 재판정 포지션이면 같은 tx 의 격리 해제 포함)한 뒤에만 재판정 표시(cycle 의 비공개 필드 — cycle.Err 로 새지 않음, r1 P3-3). 재판정 판(managed 표지)에서는 표시하지 않음. 나머지 갈래 무편집. A163 렌더 핀 대상 함수(a163_judgement_pin_test.go L58).",
     [("`m`(managed)", "workingSet 이 만든 포지션 · 상태 · 정책 신원 · floorExpectedState · reJudge", "원장 읽기(workingSet)", "—"),
      ("`snapshot`", "평가기 출력 line", "EvaluateRatchet/LadderSnapshot", "—"),
      ("`quote`", "observedQuote", "observe", "B1 임대 만료 → nil"),
      ("`cleared`(clearTheSymbol)", "clearResult{cleared, countable, awaitingClose}", "원장 + 취소 전송", "B11 오류 → return err")],
     "불변식: 치움은 무장 앞(L1409-1424 주석). 치우지 못한 충돌 위에는 무장 · 제출 없음(a094). 재판정(격리 재판정 m.reJudge)은 보호 청산을 보류하지 않음(B8 — isProtective 제외). 발의 무장 · 제출은 RecordExitJudgementResult 커밋 뒤.",
     "- Safe edit boundary: B12 갈래 안(치움 아님 처리)만.\n- High-risk impact: yes(손절 무장 · 제출)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.clearTheSymbol",
     "청산 앞 길 치우기: 작업 중 주문(B1 오류) · 미종결 mutation(B2 오류 · B3 있으면 치움 아님) → 작업 중 주문마다(B4): 엔진 취소 접수 조회 실패(B5) · 이미 접수(B6 — 매도면 B7 종결 대기) · 매도이고 발의 치우기 아님(B8 건너뜀) · 읽을 수 없음(B9) · 취소 결정 실패(B10) · 취소 실패(B11) · 성공 → noteClearCancelConfirmed, 매도면 B12 L1804 치움 아님(종결 증거 대기) → 치움 아님이면 return(B13) → 발의 해제(B14~B17 ReleaseClearedExitProposal).",
     "D1: 순회(B4) 안에서 이 주기에 취소 접수 확정된 매도(B12)와 그 밖의 원인(B5 · B7 앞 주기 취소 대기 · B9 · B10 · B11)을 구분해 두고, 끝(B13 앞)에서 원인이 이 주기 매도 취소뿐이면 원장만 다시 읽음(`LiveOrdersForSymbol` · `UnsettledOnSymbol` — 브로커 호출 0). 그 매도들이 모두 작업 중 목록에서 빠졌고 미종결 0 이면 재판정 요청 표시를 실은 결과를 돌려줌(새 clearResult 필드 — exit_held_proposal.go 타입). 종결 적용 훅이 이미 발의를 풀었으면 B16 ReleaseClearedExitProposal 이 released=false · ORDERS_CLOSED 를 돌려줌(증거 §5 「1차 시도 효과 0」) — design D2b: 재확인은 읽기만(해제 없음) — 해제는 재판정 판의 clearTheSymbol 이 HEAD 경로(B13 뒤 B14~B17 ReleaseClearedExitProposal, 주문 번호별 종결 증거)로 함(edit-surface §4). 재판정 판에서는 재확인 안 함.",
     [("`live`", "접수 확정 · 종결 증거 없는 PLACE/AMEND 주문", "Journal.LiveOrdersForSymbol(fills.go — confirmedOrderTerminalEvidence 없는 것)", "B1 → 오류"),
      ("`unsettled`", "같은 종목 미종결 attempt", "Submit.UnsettledOnSymbol(주문 경로와 같은 판정)", "B2 → 오류, B3 → 치움 아님"),
      ("`withPending`", "snapshot.CancelPendingFirst", "평가기", "거짓이면 매도 건너뜀(B8)"),
      ("`m.state.Pending()` · `PendingIntentID`", "무장된 발의", "원장 exit_states", "B15 intent 없음 → 치움 아님")],
     "불변식: 매도의 취소 접수는 치움 아님(a094 D−4.3 — 종결 체결 기록 전에는 손절 수량을 정할 수 없음). 엔진 취소가 이미 접수된 주문은 다시 취소하지 않음. 해제는 마지막 · 성공일 때만. 이 경로의 mutation 은 취소뿐.",
     "- Safe edit boundary: 순회 안 B12 갈래의 표시 + 순회 뒤 · B13 앞의 재확인 블록(+ B16/B17 의 이미-풀림 처리, Pre-Edit 결정).\n- High-risk impact: yes(치움 판정 → 손절 무장 여부 · 과매도 방지)."),
    ("internal/app/engine/exitloop.go", "ExitObserver.workingSet",
     "주기 작업 집합: 원장 Positions · OpenExitStateResults(오류 → return) → 포지션마다: 닫힘 · 수량 0(B5) · 미관리(B6 → Unmanaged · 알림) → markHeld(a090) → 전략 보호 대조(미채택 — 불일치면 진입 차단 래치 · 경보, 상태 없고 정책 없으면 continue) → 상태 없음이면 openState(실패 · 완료 → continue) → 손상(격리 쓰기 · refused) → 활성 격리(읽기 실패 continue · 재판정 대상 아님 → refused · 재판정 대상 → reJudge 표시 · 로그) → 정책 신원(오류 → 격리 쓰기 · refused) → a150 admitted floor 덮어쓰기(L759-769) → out. refused 는 뒤.",
     "design D3(529e7d7ba): 전체 재호출 금지, 그 포지션만 읽되 자격 유도는 같은 것을 재사용. edit-surface §3 권고 D3-i: 부수효과 없는 a150 덮어쓰기 블록(L759-769)만 순수 헬퍼로 빼서 workingSet 과 새 단일 포지션 읽기가 함께 부름 — workingSet 편집은 그 블록 한 곳(continue · markHeld · unmarkHeld 위치 무변 → a090 census 키 무변). 나머지 자격 판정은 이미 함수(isZeroQuantity · ExitEligible · strategyProtectionMatchesExit · NeedsReJudgement · managedPolicyIdentity)라 그대로 재사용. Manager 가 D3-ii(포지션 본문 전체 판정/행동 분리)를 고르면 이 번들의 편집 범위가 루프 전체로 커지고 a090 census 가 깨짐(edit-surface §3).",
     [("`positions`", "계좌의 저널 포지션", "Journal.Positions", "오류 → return nil, err"),
      ("`stateResults`", "열린 exit 상태(+ Corruption)", "Journal.OpenExitStateResults", "오류 → return nil, err"),
      ("`protection`", "전략 보호(a150) 정책 · 위험 · 세대", "Journal.StrategyProtectionForPosition(미채택만)", "오류 · 불일치 → cycle.Err · 래치 · 경보"),
      ("`q, active`", "활성 격리 · 선택기 개정", "Journal.ActiveExitSnapshotQuarantine", "오류 → cycle.Err · continue")],
     "불변식: exit 대상 포지션은 markHeld 뒤 모든 탈락이 a090 미관측으로 세어짐(a090 census 고정). 격리 행은 판정 행 뒤(경보 지연이 손절을 늦추지 않음). admitted floor 덮어쓰기는 메모리뿐(원장 무변).",
     "- Safe edit boundary: L759-769 덮어쓰기 블록을 같은 의미의 헬퍼 호출로 바꾸는 것만(D3-i).\n- High-risk impact: yes(손절 판정 입력 — 보호선 baseline)."),
    ("internal/journal/exit_proposal_release.go", "Journal.ReleaseClearedExitProposal",
     "청소(clearTheSymbol)의 발의 해제: releaseExitProposal 에 허용식 `v.releasesUnaccepted() || v == ExitIntentOrdersClosed`(익명 함수)를 넘김 — 판정 읽기와 해제 쓰기가 한 BEGIN IMMEDIATE 트랜잭션(releaseExitProposal). 분기 없음.",
     "design D2b(9051e4beb freeze): 허용식을 journal 의 이름 붙인 판정 하나(ExitIntentVerdict 메서드, 새 파일)로 빼고 이 함수와 엔진의 첫 판 읽기 전용 재확인이 함께 부름(판정 둘 금지). 이 함수의 편집은 익명 함수를 그 메서드 값으로 바꾸는 것뿐 — 해제 tx · 결과 · 오류 무변.",
     [("`positionID` · `intentID`", "발의가 무장된 포지션과 그 intent", "엔진 m.state.PendingIntentID", "빈 intent → ErrInvalidRequest(releaseExitProposal)"),
      ("`facts.Verdict`", "ExitIntentVerdict", "exitIntentAttemptsQ(같은 tx)", "허용식 거짓 → released=false, 쓰기 0")],
     "불변식: 매도의 취소 접수만으로는 해제하지 않음(a094 D−4.3) — 접수 확정 주문 전부가 종결 증거를 가져야 ORDERS_CLOSED. 판정과 쓰기는 한 트랜잭션.",
     "- Safe edit boundary: 허용식 인자 하나(같은 식의 이름 붙인 판정으로).\n- High-risk impact: yes(익절 발의 해제 → 손절 무장 경로)."),
    ("internal/app/engine/exitloop_test.go", "TestABreachDisplacesAnOutstandingTakeProfit",
     "§0-3 계약 시험: 부분익절 무장 · 제출(72000) → 보호선 아래(68500) 주기에 익절 취소가 나가고(B2 L853), 그 주기 places 1(B3 L858 — 지금 계약: 취소 주기 손절 없음, 가짜 제출자는 취소와 함께 종결 스냅숏 기록), 다음 주기 places 2(B5) · 발의 = 손절(B6) · intent 일치(B7).",
     "design 11 · proposal: B3(L858) 「취소 주기 places == 1」 → 새 규칙(같은 주기 종결 증거 → 같은 주기 재판정 손절)으로 취소 주기 places 2 · 다음 주기 추가 제출 없음으로 재정의. 정확한 새 기대값은 3.3 에서 GREEN 실측으로 정함(후보 B 실측: 취소 주기 places 2 — 증거 §5.1). 주석 L855-856 의 a094 D−4.3 문장도 갱신. B1 · B2 · B6 · B7 의 의미 무편집.",
     [("`newExitHarness`", "실제 저널 · 가짜 시세 · 가짜 제출(취소 시 종결 스냅숏 동시 기록)", "exitloop_test.go 하네스", "—")],
     "불변식: 시험 함수 — 생산 상태 · 외부 호출 없음(가짜 전송).",
     "- Safe edit boundary: B3 · B5 의 기대 수와 주석.\n- High-risk impact: 간접(손절 즉시성 계약 고정 시험)."),
    ("internal/app/engine/a220_same_stage_recovery_test.go", "TestA220OneRCrossingKeepsJudging",
     "a220 시험 9: N2(71700 · 71800 · 72100 · 69000 · 69000)에서 격리 0 · 3 주기 sell x4 · 4 주기 빈 목록(C6 와 같은 한 주기 지연) · 5 주기 sell x10 · 발의 = 손절, 대조 C6(72100 · 69000 · 69000)에서 1 주기 sell x4 · 2 주기 빈 목록 · 3 주기 sell x10 — 토글 OFF · ON.",
     "design 11 · proposal: N2 c4 · C6 c2 의 「빈 목록(한 주기 지연)」 을 새 규칙(같은 주기 손절 sell x10)으로, N2 c5 · C6 c3 은 추가 제출 없음으로 재정의. 발의 확인(pending == BASELINE_BREACH_EXIT)의 주기 색인도 함께 옮김. 정확한 값은 3.3 GREEN 실측(후보 B: N2 c4 sell x10 — 증거 §5.1). 주석의 「한 주기 지연」 문장 갱신. a223 이 같은 파일의 다른 시험(TestA220ScaleInBreakEvenRise…)을 바꿈 — 같은 파일 · 다른 함수(edit-surface §6).",
     [("`a220Run`", "합성 RATCHET 10 주 · 진입 70000 · 초기 손절 68000", "같은 파일 하네스", "—")],
     "불변식: 시험 함수 — 생산 상태 · 외부 호출 없음(가짜 전송).",
     "- Safe edit boundary: placedAt 의 주기 · 기대 목록과 pending 확인 색인, 주석.\n- High-risk impact: 간접(손절 시점 계약 고정 시험)."),
]


# 함수 → a221 이 실제로 바꾼 것(GREEN ed3696411 · 3.3 diff 를 옮김).
DONE = {
    "ExitObserver.ObserveOnce": "D2 · D5: 포지션 순회 뒤 · a163 reportSourceAge 앞에 `o.judgeAfterClear(ctx, states, quotes, observation, &cycle)` 한 줄(새 파일 exit_after_clear.go). 순회 안 B1~B8 무편집 — cycle.Judged · noteJudged · giveback 은 재판정이 다시 세지 않음.",
    "ExitObserver.record": "D2 · D2d: `afterClear := false` 선언, B12(치움 아님) 갈래에서 noteClearFailure 를 `if !o.judgingAfterClear` 로 감싸고 `afterClear = cleared.closedOnReread`, RecordExitJudgementResult 성공 뒤 `if afterClear { o.markAfterClear(...) }`(보류 행 커밋 뒤에만 표시). 나머지 갈래 무편집. A163 렌더 핀 갱신(analysis/render-hash/record-diff.txt).",
    "ExitObserver.clearTheSymbol": "D1 · D2b: 순회 전 `cancelledSells` 맵, 매도 취소 접수 확정 갈래에서 `res.cleared=false` 대신 그 주문을 맵에 적음, 순회 뒤 맵이 비지 않으면 `res.closedOnReread = res.cleared && !o.judgingAfterClear && o.closedOnReread(...)` 후 `res.cleared, res.awaitingClose = false, true`(HEAD 와 같은 보류 결과). 재확인은 읽기 전용(원장 · 미종결 판정, 허용식 ClearsTheProposal).",
    "ExitObserver.workingSet": "D3-i: a150 admitted floor 덮어쓰기 블록(편집 전 L759-769)을 같은 의미의 `state, floorExpectedState := admittedFloorOverlay(p, state, protection)` 한 줄로 바꿈. continue · markHeld · unmarkHeld 위치 무변(a090 census 통과).",
    "Journal.ReleaseClearedExitProposal": "D2b: 익명 허용식을 이름 붙인 판정 `ExitIntentVerdict.ClearsTheProposal`(새 파일 exit_proposal_clears.go — 같은 식)의 method value 로 바꿈. 해제 tx · 결과 · 오류 무변.",
    "TestABreachDisplacesAnOutstandingTakeProfit": "design 11: 취소 주기 places 1 → 2(같은 주기 손절), 다음 주기는 places 2 그대로(두 번째 손절 없음). 주석의 a094 D−4.3 문장에 a221 갱신 이유 한 가지를 더함.",
    "TestA220OneRCrossingKeepsJudging": "design 11: N2 4 주기 빈 목록 → sell x10, 5 주기 sell x10 → 빈 목록, 발의 확인 색인 cycles[4] → cycles[3]; C6 2 주기 빈 목록 → sell x10, 3 주기 → 빈 목록, cycles[2] → cycles[1]. 주석 · 실패 문구의 「두 번째 69000」 → 「첫 69000」.",
}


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
    cov = json.loads((BASE / "harness/btm-coverage.json").read_text())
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

        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e})", f"- Qualified: `{q}`",
               f"- Revision: `current` — {PRE}, `source_sha256` {ast['source_sha256'][:16]}…",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(rets)} · calls {len(calls)}",
               "- Risk scan: `risk-pattern-report.md`",
               "- 시험 대응: `analysis/harness/btm-coverage.json`(분기별 커버리지 실측, `harness/btm_coverage.py`). 손으로 고른 대응 0.", "",
               f"**역할.** {role}", "", f"**a221 편집(실제 — GREEN · 3.3 diff).** {DONE[func]}", "",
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
                "- 이 번들은 편집 뒤 판 — 상태 변경은 위 분기 원문과 호출 표가 전부임. a221 이 더한 것은 위 「a221 편집(실제)」 문단.", "",
                "## Safety conclusion", "", safety, ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{file}` ({s}-{e}) — {PRE}. AST branches {len(brs)}.",
               "- RED observed: 분기 단위 RED 없음 — a221 의 RED 는 시험 단위(`analysis/tdd/red.txt`), GREEN 은 `analysis/tdd/green.txt`. 아래 GREEN 열은 편집 뒤 커버리지 실측(`analysis/harness/btm-coverage.json` · `.log`).", "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            test, green = tests_for(b["id"])
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | `{esc(src[b['at']['line'] - 1].strip())}` | {test} | 해당 없음(시험 단위 red.txt) | {green} |")
        if not brs:
            test, green = tests_for("B1")
            btm.append(f"| B1 | `branchless happy path at {s}:1` | 분기 없음 | {test} | 해당 없음(시험 단위 red.txt) | {green} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")

        risk = (d / "risk-pattern-report.md").read_text(encoding="utf-8")
        found = [int(m.group(1)) for m in re.finditer(rf"`{re.escape(file)}:(\d+)`", risk)]
        inside = sorted({n for n in found if s <= n <= e})
        note = (f"\n분류(a221 3.3, 기계): 보고 {len(found)} 건 중 대상 함수 범위({s}-{e}) 안 {len(inside)} 건"
                + (f"(줄 {', '.join(map(str, inside))}) — 편집 뒤 코드, 검토 후보(a221 이 더한 줄은 4.3 리뷰 대상)" if inside else "")
                + f", 범위 밖 {len(found) - len(inside)} 건은 이 번들에 not-applicable.\n")
        if "분류(a221 3.3" not in risk:
            (d / "risk-pattern-report.md").write_text(risk.rstrip("\n") + "\n" + note, encoding="utf-8")
        print(d.name, len(brs))


if __name__ == "__main__":
    if sys.argv[1] == "ast":
        do_ast(sys.argv[3])
    else:
        do_render()
