#!/usr/bin/env python3
"""a216 3.3 — 편집 뒤(post-edit) FLM/BTM 번들 산문 생성. 시험 인용은 편집 뒤 시험별 커버리지(analysis/coverage-post/*.json).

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
GREEN = "PASS(편집 뒤, 시험별 `-coverprofile` 실행 — `analysis/coverage-post/runs.txt`)"
COV = BASE.parent / "coverage-post"
A216_TESTS = ("TestA216",)


def cited(cov_file, bid, override=None):
    """시험별 커버리지(분기 본문 블록을 실행한 시험)에서 이름을 최대 둘 인용함."""
    if override is not None:
        return override
    names = json.loads((COV / cov_file).read_text())[bid]
    if not names:
        return f"시험 없음(측정한 시험 중 분기 본문을 실행한 것 0 — 범위 `analysis/coverage-post/runs.txt`, 블록 `analysis/coverage-post/{cov_file}`)"
    names = sorted(names, key=lambda n: (not n.startswith(A216_TESTS), n))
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
    "B49": ("`commitApply`(a216_before_commit.go) 실패 — 훅 오류 = `ErrExternalCommitFailed`, 훅 뒤 commit 실패 = `ErrCommitAfterExternal`, 훅 없으면 원 commit 오류", "훅(config 저장) → commit — 쓰기 잠금 안", "return(917)(성공이면 919)"),
}
OVR = {
    "B32": "`TestApplyIsVersionBoundOneShotCASAndAppendOnly`(블록 경계상 커버리지 도구는 다음 문장 블록으로 셈 — 일반 적용은 늘 이 갈래)",
    "B35": "시험 없음(B33 본문을 실행한 시험 0 — 등록 키가 contextual 뿐)",
}

B["internal-optimization--store.apply"] = dict(
    role="최적화 적용 capability 를 한 SQLite tx(`BeginTx(ctx, nil)` = modernc `begin` = DEFERRED) 안에서 검증하고 다음 스냅숏 · audit · application 행을 쓰고 commit. "
         "읽기(후보 · 현재 스냅숏) → Replayed 조기 반환 → 대기 · 만료 · 확인 · CAS · 후보 검사 → CAS `UPDATE`(첫 쓰기) → insert 들 → commit.",
    a216="편집함(D2): 915 의 `tx.Commit` 을 `commitApply(tx, req.BeforeCommit, next)` 로 — 훅은 B48 뒤 · commit 앞, 오류면 defer rollback. "
         "Replayed(B13, 771)는 훅 앞에서 반환 — 훅 무접촉(시험 `TestA216RefusedAndReplayedAppliesNeverReachTheHook`).",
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
        ("`commitApply`", "훅 → commit(a216_before_commit.go)", "오류 = B49 반환(두 오류 구분)", "AST 916"),
    ],
    mutations="- 쓰기: `optimization_control`(CAS) · `optimization_snapshots` · `optimization_audit` · `optimization_applications` — 한 tx. 오류 반환은 전부 `defer tx.Rollback()`(713 뒤)으로 되돌림.\n"
              "- 파일 · config · 엔진 쓰기 0(현재). a216 뒤에는 훅이 config 파일을 씀 — tx 가 쓰기 잠금을 쥔 동안.",
    safety="- Safe edit boundary: B48 뒤 · B49 앞에 훅 호출 하나와 그 오류 반환. 검사 · 쓰기 순서 · Replayed 갈래 무변경.\n"
           "- High-risk impact: yes(공통 익절 정책이 config 에 닿는 유일 경로의 원자성). 잠금 순서는 SQLite 쓰기 잠금 → config flock(`acquireConfigLock`) 한 방향 — 역순 경로 없음(adoption 저장은 flock 만).\n"
           "- 남는 창: 훅 성공 뒤 B49 commit 실패 — config 는 바뀌고 스냅숏은 롤백(design D2 수용).",
)


B["internal-console--console.renderoptimizationpreview"] = dict(
    role="preview 화면 렌더(CSP 는 preview 스크립트 해시 포함).",
    a216="편집함(D4): `previewPage` 결과에 `commonPolicyPreviewFor(preview)`(실제 before · config 불변 · after floor-only)를 붙여 렌더.",
    inputs=[("`preview`", "store preview 결과", "`handleOptimizationSave` B6 · B9 갈래", "—")],
    invariants="불변식: 상태 200 · `optimizationPreviewCSP` 고정.",
    branches={},
    calls=[("`c.renderHTML`", "렌더", "—", "AST 160"), ("`c.previewPage`", "page 조립", "—", "AST 160")],
    mutations="- 상태 변경 없음.",
    safety="- Safe edit boundary: page 조립 입력 추가.\n- High-risk impact: 표시.",
    happy=("분기 없음 — preview 렌더(공통 정책 줄 포함)", "`TestA216PreviewShowsTheRealBeforeAndFloorOnly` · `TestRiskPreviewWaitsThreeSecondsAndAppliesSameCapabilityExactlyOnce`"),
)



T = "`TestExitPresetsCompareInOneTable`"
B["internal-console--testexitpresetscompareinonetable"] = dict(
    role="a175 정책 비교 표의 구조 핀: 표 1개 · 열 수 · 폼 수 == 정책 수 · 폼마다 hidden 다섯 · 템플릿 원문 조각 7개 · runner 999 미노출 · 읽기 전용 하네스의 폼 0.",
    a216="편집함(D3 · gstack N2): B7 조각 목록의 버튼 조각을 `{{if .Disabled}}disabled aria-disabled=\"true\" aria-describedby=\"policy-reason-{{.ID}}\"{{end}}>{{.ButtonLabel}}` 로 — 비활성(이력 desired) · 문구(2×2) · 이유 글 연결을 Go 와 템플릿이 정함.",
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


H = "internal-console--console.handleoptimization.json"
B["internal-console--console.handleoptimization"] = dict(
    role="`GET /optimization` 화면 조립: 카테고리 → config 원문 읽기(`ExitPolicies.Load`) → 이력 스냅숏(`Optimization.Read`) → "
         "공통 정책 세 값 채우기(`fillCommonPolicy`) → 보호 상태 → 렌더. 읽기 전용.",
    a216="편집함(D3): 인라인 선택 식(옛 B10 · B11 — 이력 desired 우선)을 지우고 `c.fillCommonPolicy(r.Context(), &page)` 한 줄로 — 타일 선택 = config, "
         "버튼 비활성 = 이력 desired, 필드 행의 다음 기동 값 · 엔진 값, 쌍 단위 안내, floor-only 한 줄.",
    inputs=[
        ("`r.Method`", "GET · HEAD", "HTTP", "B1 → 405"),
        ("`category`", "등록 카테고리 또는 빈 값", "질의", "B3 → 개요 + 경고"),
        ("`c.opts.ExitPolicies`", "nil 또는 seam", "Options", "nil → fillCommonPolicy 가 「알 수 없음 — config seam 미배선」"),
        ("`c.opts.Optimization`", "nil 또는 commander", "Options", "Read 오류 → `LifecycleErr`, 이력 desired 모름"),
        ("`c.opts.PositionPolicies`", "nil 또는 commander(Runtime 만 씀)", "Options", "nil → 엔진 값 「알 수 없음」"),
    ],
    invariants="불변식: 쓰기 seam 호출 0. 선택 표시의 출처는 config 하나(`selectedCommonPolicy`), 이력 desired 는 버튼 비활성에만.",
    branches={
        "B1": ("GET·HEAD 아님", "Allow 헤더", "return(70) 405", cited(H, "B1")),
        "B2": ("category 빈 값", "known=true", "—", cited(H, "B2")),
        "B3": ("모르는 카테고리", "Warning", "—", cited(H, "B3")),
        "B4": ("ExitPolicies 배선됨", "Load", "—", cited(H, "B4")),
        "B5": ("Load 오류", "LegacyLoadErr", "—", cited(H, "B5")),
        "B6": ("Load 성공", "LegacyCurrent", "—", '`TestA216TilesSelectTheConfigAndDisableTheHistoryChoice`(else 갈래 — 커버리지 블록 경계상 다음 문장으로 셈, 손으로 정정)'),
        "B7": ("Optimization 배선됨", "Read", "—", cited(H, "B7")),
        "B8": ("Read 오류", "LifecycleErr", "—", cited(H, "B8")),
        "B9": ("Read 성공", "Snapshot · Fields …", "—", '`TestA216TilesSelectTheConfigAndDisableTheHistoryChoice`(else 갈래 — 손으로 정정)'),
        "B10": ("Protections 배선됨", "List", "—", cited(H, "B10")),
        "B11": ("List 오류", "ProtectionLoadErr", "—", cited(H, "B11")),
        "B12": ("List 성공", "Protections", "—", '`TestExitProtectionCurrentRowUsesOnlyOpaqueActionAndCheckbox`(else 갈래 — 손으로 정정)'),
    },
    calls=[
        ("`c.opts.ExitPolicies.Load`", "config 원문(trim 은 fillCommonPolicy)", "오류 = LegacyLoadErr", "AST 87"),
        ("`c.opts.Optimization.Read`", "이력", "오류 = LifecycleErr", "AST 95"),
        ("`c.fillCommonPolicy`", "a216 세 값 · 타일 · 안내(엔진 Runtime 읽기 포함)", "모름은 「알 수 없음」 문구", "AST 108"),
        ("`c.opts.Protections.List`", "보호 행", "오류 = ProtectionLoadErr", "AST 111"),
    ],
    mutations="- 상태 변경 없음(읽기). 엔진 Runtime 읽기는 DB 무접촉(a081 캐시 문서).",
    safety="- 경계: 선택 식 한 곳만 교체.\n- High-risk impact: 표시(운영자가 엔진 값으로 오인하던 이력 desired 를 config · 엔진 값과 구분).",
)

S = "internal-console--console.handleoptimizationsave.json"
B["internal-console--console.handleoptimizationsave"] = dict(
    role="`POST /optimization/exit-policy` 본체: 폼 검증 → commander 배선 → apply · rollback-preview · preview 갈래.",
    a216="편집함(D2 · 구현 리뷰 P2-1): apply 를 `context.WithoutCancel(r.Context())` 로 부르고(요청 취소가 tx 를 비동기 rollback 해 훅이 잠금 밖에서 도는 길 제거), 요청에 `BeforeCommit: commonPolicyCommitHook(c.opts.ExitPolicies)`, 오류면 먼저 `writeCommonPolicyCommitError`(500 두 갈래, B6), "
         "결과 안내는 `commonPolicyApplyNotice`(저장됨 · 재전송 · 미배선 · floor-only).",
    inputs=[
        ("폼", "허용 필드만", "브라우저", "B1 → 400"),
        ("`c.opts.Optimization`", "non-nil", "Options", "B2 → 501"),
        ("`c.opts.ExitPolicies`", "nil 또는 seam", "Options", "nil → 훅 없음 + 미배선 안내"),
    ],
    invariants="불변식: config 저장은 store 의 commit 직전 훅에서만(이 함수는 훅을 넘길 뿐) — preview · rollback-preview 갈래는 Save 0.",
    branches={
        "B1": ("폼 검증 실패", "—", "return(183) 400", cited(S, "B1")),
        "B2": ("Optimization nil", "—", "return(188) 501", cited(S, "B2")),
        "B3": ("action 갈래", "—", "—", cited(S, "B4")),
        "B4": ("apply", "Apply(훅 포함) → 303 + a216 안내", "—", cited(S, "B4")),
        "B5": ("Apply 오류", "—", "(B6 또는 writeOptimizationApplyError, return 204)", cited(S, "B5")),
        "B6": ("훅 실패 · 훅 뒤 commit 실패", "500 거절 화면", "return(201)", cited(S, "B6")),
        "B7": ("rollback-preview", "PreviewRollback → preview", "—", cited(S, "B7")),
        "B8": ("rollback 파싱 실패", "—", "return(213)", cited(S, "B8")),
        "B9": ("PreviewRollback 오류", "—", "return(220)", cited(S, "B9")),
        "B10": ("preview", "Preview → preview", "—", cited(S, "B10")),
        "B11": ("preview 필드 파싱 실패", "—", "return(230)", cited(S, "B11")),
        "B12": ("Preview 오류", "—", "return(238)", cited(S, "B12")),
    },
    calls=[
        ("`commonPolicyCommitHook`", "seam 의 Save 를 한 번 부르는 훅(nil seam → nil)", "—", "AST 196"),
        ("`c.opts.Optimization.Apply`", "적용(훅은 store 안 commit 직전), ctx 는 WithoutCancel", "오류 분류는 B5 · B6", "AST 193"),
        ("`c.writeCommonPolicyCommitError`", "ErrExternalCommitFailed · ErrCommitAfterExternal → 500", "그 밖 false", "AST 200"),
        ("`c.commonPolicyApplyNotice`", "결과 안내", "—", "AST 206"),
    ],
    mutations="- 쓰기는 `Optimization.Apply` 한 곳(이력 tx + 훅의 config Save).",
    safety="- 경계: apply 갈래만. rollback · preview 갈래 무변경.\n- High-risk impact: yes — 콘솔 적용이 config(다음 엔진 기동의 공통 정책)에 닿는 유일한 경로.",
)

P = "internal-console--console.commonpolicysummary.json"
B["internal-console--console.commonpolicysummary"] = dict(
    role="설정 「전략」 탭 진입점의 최적화 요약 한 줄 — 화면 타일과 같은 한 함수(`selectedCommonPolicy`)로 config 값.",
    a216="편집함(D3): 이력 desired 읽기를 지우고 config(`loadConfigCommonPolicy`)만 — 모르면 「알 수 없음 — 사유」, 거부면 거부 문구.",
    inputs=[("`c.opts.ExitPolicies`", "nil 또는 seam", "Options", "nil · 오류 → 「알 수 없음 — 사유」")],
    invariants="불변식: 요약의 선택 = 타일의 선택(같은 함수).",
    branches={
        "B1": ("값 상태 분기", "—", "—", cited(P, "B2")),
        "B2": ("config 모름", "—", "return(234) 「알 수 없음 — …」", cited(P, "B2")),
        "B3": ("config 거부", "—", "return(236) 거부 문구", cited(P, "B3")),
        "B4": ("선택 있음", "—", "return(239) 「공통 익절 정책 <ID>」(없으면 241 미지정)", cited(P, "B4")),
    },
    calls=[("`loadConfigCommonPolicy`", "config 읽기 · trim", "모름 = 사유", "AST 231"), ("`selectedCommonPolicy`", "선택 한 함수", "—", "AST 238")],
    mutations="- 상태 변경 없음.",
    safety="- 표시 전용.",
)

Q = "internal-console--selectedcommonpolicy.json"
B["internal-console--selectedcommonpolicy"] = dict(
    role="현재 선택의 한 함수: config 값(trim)만, 모르거나 거부된 값은 선택 없음.",
    a216="편집함(D3): 인자를 (이력 desired 사전, legacy) → config 값 하나로 — 이력 우선 갈래 삭제.",
    inputs=[("`cfg`", "commonPolicyValue", "config seam", "비교 불가 → 빈 값")],
    invariants="불변식: 이력 desired 는 이 함수의 입력이 아님.",
    branches={"B1": ("모름 · 거부", "—", "return(247) 빈 값(아니면 249 cfg.ID)", cited(Q, "B1"))},
    calls=[("`cfg.comparable`", "비교 가능 여부", "—", "AST 246")],
    mutations="- 순수 함수.",
    safety="- 표시 전용. 생산 호출자 2(`commonPolicySummary` · `fillCommonPolicy`).",
)

R = "internal-app-engine--positionpolicycommandservice.runtime.json"
B["internal-app-engine--positionpolicycommandservice.runtime"] = dict(
    role="엔진 읽기 RPC `/v1/runtime` 의 값: 기동 adoption 설정 · 차단 목록 · (a216) 기동 공통 정책.",
    a216="편집함(D5): 반환 리터럴에 `CommonPolicy: s.commonPolicy, CommonPolicyKnown: true` 두 필드.",
    inputs=[("`s.commonPolicy`", "기동 config 의 공통 정책(trim)", "`NewPositionPolicyCommandService`", "빈 값 = RATCHET, Known 은 늘 참"),
            ("`s.blocks`", "nil 또는 tracker", "`ectx.Reconcile`", "nil → 빈 목록")],
    invariants="불변식: 계좌 식별자 · capability 미노출. 값은 엔진 인스턴스 수명 동안 불변.",
    branches={"B1": ("blocks nil", "—", "return(133)", cited(R, "B1")),
              "B2": ("차단 목록 순회", "sanitize 행", "return(140)", cited(R, "B2"))},
    calls=[("`positionpolicy.NewAdoptionSettings`", "정규화", "—", "AST 123"), ("`s.blocks.Blocks`", "목록 사본", "—", "AST 135")],
    mutations="- 상태 변경 없음.",
    safety="- 읽기 노출만, 판정 · 주문 · 손절 경로 무접촉.",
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
               f"- Revision: `current`(편집 뒤 판, `source_sha256` {ast['source_sha256'][:16]}…). 편집 전 판은 이 번들의 git 이력(커밋 3a84d9cd0 · 06fba27bc · cb92585fe)",
               f"- AST evidence: `ast.json` — AST branches {len(brs)} · returns {len(ast.get('returns') or [])} · calls {len(ast.get('calls') or [])}",
               "- Risk scan: `risk-pattern-report.md`", "",
               f"**역할.** {spec['role']}", "",
               f"**a216 편집.** {spec['a216']}", "",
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
               f"- Source: `{src}` ({s}-{e}) — 편집 뒤 판. AST branches {len(brs)}.",
               "- RED observed: 인용에 a216 시험이 있으면 그 시험의 편집 전 실패 원문 `analysis/tdd/red.txt`(커밋 29d0e6b32), 아니면 해당 없음(a216 이전 시험). GREEN 은 편집 뒤 시험별 실행(`analysis/coverage-post/runs.txt`), 인용 이름은 그 분기 본문 블록을 실행한 시험(`analysis/coverage-post/*.json`, `analysis/harness/covmap.py`).",
               "",
               "| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |", "|---|---|---|---|---|---|"]
        for b in brs:
            cond, _, _, test = spec["branches"][b["id"]]
            has = "`Test" in test
            red = "yes — `analysis/tdd/red.txt`" if "`TestA216" in test else "해당 없음(a216 이전 시험)"
            btm.append(f"| {b['id']} | `{anchors[b['id']]}` | {cond} | {test} | {red if has else '—'} | {GREEN if has else '—'} |")
        if not brs:
            btm.append(f"| B1 | — | {spec['happy'][0]} | {spec['happy'][1]} | yes — `analysis/tdd/red.txt` | {GREEN} |")
        btm.append("")
        (d / "branch-test-map.md").write_text("\n".join(btm), encoding="utf-8")
        print(name, len(brs))


if __name__ == "__main__":
    main()
