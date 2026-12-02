#!/usr/bin/env python3
"""a216 1.3b · 1.4.1 — r1 편집 표면의 편집 전(pre-edit) FLM/BTM 번들 산문 생성(시험 인용은 analysis/coverage/*.json).

좌표(분기 앵커 · 범위 · 분기 수 · 반환 좌표)는 ast.json 에서 기계적으로 읽고,
조건 · 부작용 · 시험 인용만 손으로 적는다(손으로 적은 좌표 0).
사용: python3 -I gen_flm.py <worktree>
"""
import json
import sys
from pathlib import Path

ROOT = Path(sys.argv[1])
BASE = ROOT / "openspec/changes/a216-common-exit-policy-selection-reaches-the-engine/analysis/function-logic"
NOTEST = "시험 없음"

B = {}  # dir -> spec
GREEN = "PASS(편집 전 HEAD `7b95cf4e4`, 시험별 `-coverprofile` 실행 — `analysis/coverage/runs.txt`)"
COV = BASE.parent / "coverage"


def cited(cov_file, bid, override=None):
    """시험별 커버리지(분기 본문 블록을 실행한 시험)에서 이름을 최대 둘 인용함."""
    if override is not None:
        return override
    names = json.loads((COV / cov_file).read_text())[bid]
    if not names:
        return f"시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage/runs.txt`, 블록 `analysis/coverage/{cov_file}`)"
    shown = " · ".join(f"`{n}`" for n in names[:2])
    more = f" 외 {len(names) - 2}" if len(names) > 2 else ""
    return shown + more


A = "store.apply.json"
APPLY = {
    "B1": ("capability 또는 actor 빈 값", "—", "return(710) `ErrCapabilityInvalid`"),
    "B2": ("`BeginTx` 오류", "—", "return(714)"),
    "B3": ("후보 행 Scan 실패", "—", "(B4 로)"),
    "B4": ("행 없음", "—", "return(728) `ErrCapabilityInvalid`(아니면 730 원 오류)"),
    "B5": ("changes JSON 깨짐", "—", "return(734) `ErrCapabilityInvalid`"),
    "B6": ("evidence JSON 깨짐", "—", "return(738)"),
    "B7": ("notBefore 파싱 실패", "—", "return(742)"),
    "B8": ("expires 파싱 실패 또는 notBefore 이후 아님", "—", "return(746)"),
    "B9": ("createdAt 파싱 실패", "—", "return(750)"),
    "B10": ("저장된 0/1 플래그 이상", "—", "return(754)"),
    "B11": ("actor 불일치 또는 payload MAC 불일치", "—", "return(760) `ErrCapabilityInvalid`"),
    "B12": ("현재 스냅숏 읽기 실패", "—", "return(764)"),
    "B13": ("**이미 적용된 capability(Replayed)** — 만료 · 확인 · CAS 검사 전", "읽기 tx commit", "return(771) `Replayed: true`(스냅숏 읽기 실패면 769) — **a216 훅이 닿으면 안 되는 갈래**"),
    "B14": ("Replayed 스냅숏 읽기 실패", "—", "return(769)"),
    "B15": ("risk 후보", "expectedNotBefore += riskWait", "—"),
    "B16": ("notBefore · expires 가 생성 규칙과 다름", "—", "return(778) `ErrCapabilityInvalid`"),
    "B17": ("3초 대기 전", "—", "return(782) `ErrCapabilityTooEarly`"),
    "B18": ("만료", "—", "return(785) `ErrCapabilityExpired`"),
    "B19": ("risk 인데 미확인", "—", "return(788) `ErrConfirmationRequired`"),
    "B20": ("CAS: 현재 버전 ≠ 후보 base", "—", "return(791) `ErrVersionConflict`"),
    "B21": ("카테고리 · 출처 · 사유 무효", "—", "return(798)"),
    "B22": ("변경 0", "—", "return(801)"),
    "B23": ("evidence 출처 후보", "현재 evidence 다시 읽음", "—"),
    "B24": ("evidence 가 바뀌었거나 불완전", "—", "return(807) `ErrInsufficientEvidence`"),
    "B25": ("변경 검증 순회", "seen 갱신", "—"),
    "B26": ("중복 · 미등록 · 카테고리 · 읽기전용 · before≠현재 desired · timing/safety 불일치 · option 무효", "—", "return(820) `ErrCapabilityInvalid`"),
    "B27": ("safety ≠ neutral", "riskDerived", "—"),
    "B28": ("next-engine-start · new-position-only", "restartDerived", "—"),
    "B29": ("유도한 risk/restart/entry 가 저장값과 다름", "—", "return(832)"),
    "B30": ("다음 desired/effective 조립 순회", "—", "—"),
    "B31": ("rollback 으로 미승인 복귀", "desired 에서 키 삭제", "—"),
    "B32": ("그 밖의 변경", "`desired[key] = after`", "—"),
    "B33": ("immediate · neutral 키", "effective 도 갱신", "—"),
    "B34": ("그 키가 rollback 미승인 복귀이고 effective 기본이 값 아님", "effective 에서 삭제", "—"),
    "B35": ("그 밖", "`effective[key] = after`", "—"),
    "B36": ("audit ID 생성 실패", "—", "return(855)"),
    "B37": ("risk 후보", "manifest digest 비움 · EffectiveEntry false", "—"),
    "B38": ("immediate+neutral 전부인지 순회", "—", "—"),
    "B39": ("하나라도 아님", "allImmediateNeutral=false, break", "—"),
    "B40": ("전부 immediate+neutral", "EffectiveVersion = Version", "—"),
    "B41": ("CAS `UPDATE optimization_control` 오류(**첫 쓰기 — 여기서 쓰기 잠금을 잡음**)", "—", "(B42 로) 아니면 return(885)"),
    "B42": ("오류 문구에 locked/busy", "—", "return(883) `ErrVersionConflict`"),
    "B43": ("영향 행 ≠ 1", "—", "return(889) `ErrVersionConflict`"),
    "B44": ("스냅숏 insert 실패", "—", "return(892)"),
    "B45": ("audit id 조회 실패", "—", "return(896)"),
    "B46": ("audit 행 순회", "optimization_audit insert", "—"),
    "B47": ("audit insert 실패", "—", "return(907)"),
    "B48": ("application insert 실패", "—", "return(913)"),
    "B49": ("`tx.Commit` 실패 — **a216 훅은 이 바로 앞(915 전)에 들어감**", "—", "return(916)(성공이면 918)"),
}
OVR = {
    "B32": "`TestApplyIsVersionBoundOneShotCASAndAppendOnly`(블록 경계상 커버리지 도구는 다음 문장 블록으로 셈 — 일반 적용은 늘 이 갈래)",
    "B35": "시험 없음(B33 본문을 실행한 시험 0 — 등록 키가 contextual 뿐)",
}

B["internal-optimization--store.apply"] = dict(
    role="최적화 적용 capability 를 한 SQLite tx(`BeginTx(ctx, nil)` = modernc `begin` = DEFERRED) 안에서 검증하고 다음 스냅숏 · audit · application 행을 쓰고 commit. "
         "읽기(후보 · 현재 스냅숏) → Replayed 조기 반환 → 대기 · 만료 · 확인 · CAS · 후보 검사 → CAS `UPDATE`(첫 쓰기) → insert 들 → commit.",
    a216="D2: `ApplyRequest.BeforeCommit` 훅을 B48 뒤 · B49(`tx.Commit`, 915) 앞에서 부르고, 오류면 rollback(defer) 하고 `ErrExternalCommitFailed` 를 돌려줌. "
         "Replayed(B13, 771)는 훅 앞에서 반환 — 훅 무접촉.",
    inputs=[
        ("`req.Capability`", "preview 가 발급한 opaque 토큰", "브라우저 폼 · HTTP API", "B1 · B4 · B11 → `ErrCapabilityInvalid`"),
        ("`req.Confirmed`", "risk 후보면 참", "폼 `confirm=yes`", "B19 → `ErrConfirmationRequired`"),
        ("`actor`", "후보를 만든 actor 와 같음", "`Store.Apply`(s.actor) · `actorCommander.Apply`", "B11"),
        ("현재 스냅숏", "후보 base 와 같은 버전", "`optimization_control` · `optimization_snapshots`", "B20 · B42 · B43 → `ErrVersionConflict`"),
        ("시각", "notBefore ≤ now ≤ expires", "`s.clock`", "B17 · B18"),
    ],
    invariants="불변식: (1) 상태 변경(쓰기)은 모든 검사(B1~B29) 통과 뒤에만 — 첫 쓰기는 877 의 CAS `UPDATE`. (2) DEFERRED tx 라 쓰기 잠금은 그 `UPDATE` 에서 잡히고 commit/rollback 까지 유지됨 — "
               "그 사이(877~915)는 다른 연결의 쓰기가 막힘(busy_timeout 5s, store.go:113-120). 동시 적용의 패자는 B42(locked/busy) · B43 · B20 중 하나로 `ErrVersionConflict`(시험 `TestConcurrentCandidatesAcrossConnectionsHaveOneCASWinner`). "
               "(3) 같은 capability 재전송은 B13 에서 쓰기 없이 당시 결과를 돌려줌.",
    branches={k: (v[0], v[1], v[2], cited(A, k, OVR.get(k))) for k, v in APPLY.items()},
    calls=[
        ("`s.db.BeginTx(ctx, nil)`", "DEFERRED tx(modernc v1.54.0 `tx.go:22-25` — `_txlock` 없으면 `begin`)", "오류 = B2", "AST 712"),
        ("`verifyCandidatePayloadMAC`", "후보 위변조 검사", "거짓 = B11", "AST 759"),
        ("`s.currentSnapshot(ctx, tx)` · `s.snapshot`", "현재 · Replayed 스냅숏", "오류 그대로", "AST 762 · 767"),
        ("`s.readEvidence`", "evidence 출처 재검증(tx 밖 provider)", "B24", "AST 804"),
        ("`tx.ExecContext(UPDATE optimization_control …)`", "CAS 포인터 이동 = **첫 쓰기 · 쓰기 잠금**", "locked/busy = 충돌(B42)", "AST 877"),
        ("`insertSnapshot` · audit · application insert", "append-only 행", "오류 = 반환(rollback)", "AST 891 · 902 · 911"),
        ("`tx.Commit`", "확정", "오류 = B49 반환", "AST 915"),
    ],
    mutations="- 쓰기: `optimization_control`(CAS) · `optimization_snapshots` · `optimization_audit` · `optimization_applications` — 한 tx. 오류 반환은 전부 `defer tx.Rollback()`(713 뒤)으로 되돌림.\n"
              "- 파일 · config · 엔진 쓰기 0(현재). a216 뒤에는 훅이 config 파일을 씀 — tx 가 쓰기 잠금을 쥔 동안.",
    safety="- Safe edit boundary: B48 뒤 · B49 앞에 훅 호출 하나와 그 오류 반환. 검사 · 쓰기 순서 · Replayed 갈래 무변경.\n"
           "- High-risk impact: yes(공통 익절 정책이 config 에 닿는 유일 경로의 원자성). 잠금 순서는 SQLite 쓰기 잠금 → config flock(`acquireConfigLock`) 한 방향 — 역순 경로 없음(adoption 저장은 flock 만).\n"
           "- 남는 창: 훅 성공 뒤 B49 commit 실패 — config 는 바뀌고 스냅숏은 롤백(design D2 수용).",
)

B["internal-console--console.previewpage"] = dict(
    role="preview 결과를 preview 화면 page 로: 남은 대기 초 · 대기 여부 · notBefore(ms).",
    a216="D4: preview 화면에 실제 before(config 의 공통 정책)와 floor-only 유효/무시 한 줄을 넣음 — page 필드를 채우는 자리(이 함수 또는 호출자 `renderOptimizationPreview`).",
    inputs=[("`preview`", "store preview 결과", "`Optimization.Preview` · `PreviewRollback`", "—"),
            ("`c.now()`", "콘솔 시계", "Options.Now", "—")],
    invariants="불변식: 대기 표시는 risk 후보이고 notBefore 가 남았을 때만. 확인은 체크박스 · 대기뿐(확인 문구 입력 없음).",
    branches={"B1": ("대기 중(risk · 남은 시간 > 0)", "waitSecs = 올림 초", "return(155) page", cited("internal-console--console.previewpage.json", "B1"))},
    calls=[("`c.chromeOnRequest`", "공통 chrome", "—", "AST 154"), ("`preview.NotBefore.UnixMilli`", "스크립트 기준 시각", "—", "AST 155")],
    mutations="- 상태 변경 없음.",
    safety="- Safe edit boundary: page 에 읽기 전용 값 추가. 스크립트(`optimizationPreviewScript`)를 바꾸면 CSP 해시 핀(`optimization_review_block_test.go:139`)이 따라 바뀌어야 함 — 바꾸지 말 것.\n- High-risk impact: 표시(사람의 before/after 확인 근거).",
)

B["internal-console--console.renderoptimizationpreview"] = dict(
    role="preview 화면 렌더(CSP 는 preview 스크립트 해시 포함).",
    a216="D4: config before · floor-only 를 읽어 page 에 넘기는 자리로 쓰일 수 있음(`previewPage` 시그니처를 바꾸지 않는 선택) — 구현 선택에 따라 편집.",
    inputs=[("`preview`", "store preview 결과", "`handleOptimizationSave` B6 · B9 갈래", "—")],
    invariants="불변식: 상태 200 · `optimizationPreviewCSP` 고정.",
    branches={},
    calls=[("`c.renderHTML`", "렌더", "—", "AST 160"), ("`c.previewPage`", "page 조립", "—", "AST 160")],
    mutations="- 상태 변경 없음.",
    safety="- Safe edit boundary: page 조립 입력 추가.\n- High-risk impact: 표시.",
    happy=("분기 없음 — preview 렌더", "`TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`"),
)

E = "internal-console--console.writeoptimizationerror.json"
B["internal-console--console.writeoptimizationerror"] = dict(
    role="store 오류를 거절 화면(상태 코드 · 문구)으로. 기본 갈래 문구는 「아무것도 변경되지 않았다」.",
    a216="D2: 새 `ErrExternalCommitFailed`(훅 실패 — 적용 롤백, config 무변경)에 맞는 문구 case 가 필요하고, 훅 성공 뒤 commit 실패(원 SQLite 오류 — B8 기본 갈래로 옴)는 "
         "「아무것도 변경되지 않았다」가 **거짓**(config 는 저장됐을 수 있음)이 되므로 기본 갈래 앞에서 갈라야 함(콘솔이 훅 실행 여부를 아는 방식은 구현 선택 — edit-surface §7b).",
    inputs=[("`err`", "store 오류(감싼 것 포함)", "`Optimization.Apply` · `Preview` · `PreviewRollback`", "—")],
    invariants="불변식: 모든 갈래가 거절 화면 — 자동 재시도 · 재적용 없음.",
    branches={
        "B1": ("오류 종류 선택", "—", "—", cited(E, "B2")),
        "B2": ("`ErrVersionConflict`", "412", "—", cited(E, "B2")),
        "B3": ("`ErrCapabilityTooEarly`", "425", "—", cited(E, "B3")),
        "B4": ("`ErrCapabilityExpired`", "410", "—", cited(E, "B4")),
        "B5": ("`ErrCapabilityInvalid`", "403", "—", cited(E, "B5")),
        "B6": ("`ErrConfirmationRequired`", "400", "—", cited(E, "B6")),
        "B7": ("`ErrInsufficientEvidence`", "409", "—", cited(E, "B7")),
        "B8": ("그 밖 — 「아무것도 변경되지 않았다」", "400", "—", cited(E, "B8")),
    },
    calls=[("`errors.Is`", "오류 분류", "—", "AST 285-295"), ("`c.refuse`", "거절 화면", "—", "AST 286-298")],
    mutations="- 상태 변경 없음.",
    safety="- Safe edit boundary: case 추가 · 기본 문구 앞 분기.\n- High-risk impact: 표시(적용 결과를 운영자가 오인하지 않게).",
)

F = "internal-console--optimizationfieldviews.json"
B["internal-console--optimizationfieldviews"] = dict(
    role="레지스트리 필드를 화면 행으로: 기본값 · Desired(스냅숏) · Effective(스냅숏 effective, 없으면 descriptor 대체값 — 이 키는 늘 「기존 RATCHET 유지」).",
    a216="D3: 이 키의 Effective 를 엔진 값(D5 RPC)으로, 새 줄 「다음 기동 값(config)」 — 이 함수에서 하거나 `handleOptimization` 에서 후처리(구현 선택, 편집 시에만 필요한 번들).",
    inputs=[("`fields`", "카테고리 필드", "`view.Registry.Fields`", "—"), ("`snapshot`", "현재 스냅숏", "`Optimization.Read`", "—")],
    invariants="불변식: 표시 값은 descriptor option 의 Display — 서버 정의 값만.",
    branches={"B1": ("필드 순회", "행 추가", "return(245)", cited(F, "B1"))},
    calls=[("`displayOption`", "option ID → 표시", "—", "AST 239-240")],
    mutations="- 상태 변경 없음.",
    safety="- Safe edit boundary: Effective · 새 줄의 값 출처.\n- High-risk impact: 표시(엔진 값으로 오인되던 대체값을 실제 값으로).",
)

T = "`TestExitPresetsCompareInOneTable`"
B["internal-console--testexitpresetscompareinonetable"] = dict(
    role="a175 정책 비교 표의 구조 핀: 표 1개 · 열 수 · 폼 수 == 정책 수 · 폼마다 hidden 다섯 · 템플릿 원문 조각 7개 · runner 999 미노출 · 읽기 전용 하네스의 폼 0.",
    a216="1.4.1 · D3: 버튼 조각 `현재 desired · 선택됨`(L181) → 「현재 선택(config · 다음 기동 값)」, 버튼 `disabled` 조건이 선택 표시(config)와 갈라짐(스냅숏 desired 기준 새 필드) — B7 · B8 이 보는 조각 목록 편집.",
    inputs=[("`optimizationTemplates`", "템플릿 원문 상수", "`templates_optimization.go`", "조각 없으면 B8 실패"),
            ("하네스 페이지", "Optimization 배선 · ExitPolicies 미배선", "`newDashboardHarness`", "—")],
    invariants="불변식: 이 시험은 통과 실행에서 분기 본문(실패 보고)을 실행하지 않음 — 분기는 단언.",
    branches={
        "B1": ("표 수 ≠ 1", "—", "`t.Fatalf`", T), "B2": ("열 수 ≠ 정책+1", "—", "`t.Errorf`", T),
        "B3": ("폼 수 ≠ 정책 수", "—", "`t.Fatalf`", T), "B4": ("폼 순회", "—", "—", T),
        "B5": ("hidden 다섯 순회", "—", "—", T), "B6": ("hidden 개수 ≠ 1", "—", "`t.Errorf`", T),
        "B7": ("템플릿 조각 순회(7)", "—", "—", T), "B8": ("조각이 템플릿에 없음", "—", "`t.Errorf` — a216 문구 변경이 여기서 걸림", T),
        "B9": ("999 노출", "—", "`t.Error`", T), "B10": ("「고정 목표 없음」 ≠ 1", "—", "`t.Errorf`", T),
        "B11": ("읽기 전용 하네스의 폼 ≠ 0", "—", "`t.Errorf`", T), "B12": ("읽기 전용 라벨 수 ≠ 정책 수", "—", "`t.Errorf`", T),
    },
    calls=[("`h.page` · `a175HTML` · `a175FormsForAction`", "렌더 · 파싱", "—", "AST 153-163"), ("`strings.Contains(optimizationTemplates, …)`", "원문 조각 핀", "—", "AST 183")],
    mutations="- 상태 변경 없음(시험).",
    safety="- Safe edit boundary: 조각 문구(B7 목록)만. 폼 수 · hidden 다섯 단언 유지 — D5 옛 버튼은 r1 에서 없어져 폼 수 불변.\n- High-risk impact: 아님(시험) — gate ⑤ 가 시험 함수 본문 편집에도 번들을 요구함.",
)


def main() -> None:
    for name, spec in B.items():
        d = BASE / name
        ast = json.loads((d / "ast.json").read_text())
        src = ast["file"]
        q = f"{ast['receiver']}.{ast['function']}" if ast.get("receiver") else ast["function"]
        s, e = ast["start"]["line"], ast["end"]["line"]
        brs = ast.get("branches") or []
        rets = ", ".join(f"{r['at']['line']}:{r['at']['column']}" for r in (ast.get("returns") or []))
        anchors = {b["id"]: f"{b['kind']} at {b['at']['line']}:{b['at']['column']}" for b in brs}
        assert set(anchors) == set(spec["branches"]), (name, set(anchors) ^ set(spec["branches"]))
        flm = [f"# Function Logic Map: `{q}`", "",
               f"- Source: `{src}` ({s}-{e})",
               f"- Qualified: `{q}`",
               f"- Revision: `current`(편집 전 판 — HEAD `7b95cf4e4` 워킹트리 = base `4552d55d9` 와 같은 Go 바이트, `source_sha256` {ast['source_sha256'][:16]}…)",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(ast.get('returns') or [])} · calls {len(ast.get('calls') or [])}",
               "- Risk scan: `risk-pattern-report.md`", "",
               f"**역할.** {spec['role']}", "",
               f"**a216 편집 예정(design).** {spec['a216']}", "",
               "## Inputs and invariants", "",
               "| Input/state | Valid range | Source of truth | Failure behavior |", "|---|---|---|---|"]
        flm += [f"| {a} | {b} | {c} | {x} |" for a, b, c, x in spec["inputs"]]
        flm += ["", spec["invariants"], "", "## Branches and early returns", "",
                f"Exact AST return positions: {rets}", "",
                "| Branch | Anchor | Condition | Mutation/side effect | Return/error | Required test |",
                "|---|---|---|---|---|---|"]
        for b in brs:
            cond, mut, ret, test = spec["branches"][b["id"]]
            flm.append(f"| {b['id']} | `{anchors[b['id']]}` | {cond} | {mut} | {ret} | {test} |")
        if not brs:
            flm.append(f"| B1 | — | {spec['happy'][0]} | — | — | {spec['happy'][1]} |")
        flm += ["", "## Calls and live bindings", "",
                "| Callee | Why called | Error/timeout/retry contract | Evidence |", "|---|---|---|---|"]
        flm += [f"| {a} | {b} | {c} | {x} |" for a, b, c, x in spec["calls"]] or ["| (호출 없음) | — | — | AST calls 0 |"]
        flm += ["", "## State mutations and fallbacks", "", spec["mutations"], "",
                "## Safety conclusion", "", spec["safety"], ""]
        (d / "function-logic-map.md").write_text("\n".join(flm), encoding="utf-8")

        btm = [f"# Branch Test Map: `{q}`", "",
               f"- Source: `{src}` ({s}-{e}) — 편집 전 판. AST branches {len(brs)}.",
               "- RED observed 는 편집 전이라 해당 없음. GREEN 은 인용 시험을 편집 전 HEAD 에서 시험별로 돌린 결과(`analysis/coverage/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage/*.json`, `analysis/harness/covmap.py`).",
               "- a216 의 새 시험(design r1 §4 의 1~10)은 3.1 RED 에서 이 표에 더한다.", "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            cond, _, _, test = spec["branches"][b["id"]]
            has = "`Test" in test
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | {cond} | {test} | 해당 없음(편집 전) | {GREEN if has else '—'} |")
        if not brs:
            btm.append(f"| B1 | — | {spec['happy'][0]} | {spec['happy'][1]} | 해당 없음(편집 전) | {GREEN} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")
        print(name, len(brs))


if __name__ == "__main__":
    main()
