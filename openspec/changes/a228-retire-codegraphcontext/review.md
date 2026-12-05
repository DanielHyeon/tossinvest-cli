# a228 review

## proposal-freeze (2026-12-05) — 경량 리뷰(WORKFLOW 「리뷰 게이트」: 도구 · 문서 change = validate + Manager 셀프리뷰 + 기록)

- 보이스: Manager 셀프리뷰. `openspec validate a228-retire-codegraphcontext --strict` → valid.
- spec delta 생성 방식: main spec 의 두 요구 블록을 스크립트로 그대로 뽑아 CGC 문구만 치환(`count == 1` 단언, 치환 뒤 `CodeGraphContext` 0).
  difflib 대조: 「Full SDD 권위 계층」 434 줄 중 바뀐 줄 2(본문 1 · 시나리오 WHEN 1), 「Full SDD 단계의 완전한 실행」 14 줄 중 2.
- 셀프리뷰 발견과 처분:
  1. `check_agent_config_sync.py` 의 `Bash(codegraphcontext *)` 는 금지 목록이라 지우면 보호가 줄어듦 → Non-goal 로 남김(수용).
  2. 도구에서 CGC 를 빼면 doctor `OPTIONAL_TOOLS` · freshness `ADVISORY_INDEXES` 가 빈 장치가 될 수 있음 → 소비자 재고 뒤 삭제하고 `analysis/dead-code.md` 에 근거(tasks 3.2).
  3. Python 함수 본문 편집의 분기 근거: `tools/logic-map` 은 Go 전용 → AST `not-applicable`, 지운 갈래 · 남은 갈래를 시험으로 잼(Acceptance 2·3). 이 proposal 은 함수 안 분기를 근거로 주장하지 않고 `rg` 로 센 호출 자리만 인용함.
  4. 진행 중 change(a087 · a100 · a166 · a169)의 CGC 산출물은 이력 → 손대지 않음(Non-goal).
  5. 게이트 · 검사기가 CGC 문구(`미가동` · `codegraphcontext-context.md`)를 강제하는지 `rg` 로 확인 → 강제 0(`test_workflow_contract.py` 는 `evidence-reconciliation.md` 만 요구, 유지).
- 변이 원장 · 다중 적대 리뷰: `not-applicable — 도구 · 문서 변경, 게이트 판정 불변(비례 원칙)`. 구현 적대 리뷰 1 + gstack 1 + Manager 검증은 사용자 상시 지시대로 함.

## 구현 적대 리뷰 r1 (2026-12-05) — BLOCKER 0 · P1 1 · P2 2 · P3 7, Manager 처분 「모두 수용」

리뷰 산출물: `/tmp/claude-1000/a228-review/`(diff.patch · mut.py · specdiff.py · acc1.txt). spec delta 는 Manager 가 고침(`764ae82b3`), 구현자는 손대지 않음.

| 발견 | 처분 | 커밋 |
| --- | --- | --- |
| P1-1 WORKFLOW 은퇴 절 「a228 이전 worktree 는 플래그=1 이면 cgc 를 부름」 이 틀림 — a212 이전 코드는 플래그 없이도 부름 | 수용: 「a212 이전은 플래그와 무관(저장 훅 · post-commit `update`, sync stats 실패 시 `index .`), a212~a227 은 `TOSSOS_CGC_ENABLED=1` 일 때 — merge 또는 정리(사람 결정)」 로 정정, 아래 목록 재측정 | `26754182a` |
| P2-1 spec 새 시나리오 「남아 있는 옛 신선도 기록」 의 시험 | 수용: 기존 `test_recorded_hard_index_passes_and_prints_no_warning` 가 이미 단언(옛 `codegraphcontext` 기록 → `check()==[]` · rc 0 · WARN 없음). 옛 키 삭제 코드는 YAGNI 로 넣지 않음 | (기존 시험, `da6fa8de5`) |
| P2-2 a227 경로가 이 브랜치에 없음 | 수용: 인용 유지, tasks 5.3 에 merge 뒤 archive 경로로 교체 줄 | 이 커밋 |
| P3-1 루트 `.cgcignore`(CGC 자동 생성, 추적) 잔여 · Acceptance-1 rg 가 루트 dotfile 을 안 봄 | 수용: `git rm .cgcignore`, residue 머리에 범위 구멍 기록, `rg --hidden` 루트 · 루트 dot 경로 → 0 건 | `26754182a` |
| P3-2 ROADMAP 의 지워진 절 포인터 | 수용(보류): a227 종결분과 충돌 → tasks 5.3 에 merge 뒤 교체 줄 | 이 커밋 |
| P3-3 `test_workflow_contract.py:13` docstring 「5단계(증거 조정)」 | 수용: 「4단계(증거 조정)」 | `26754182a` |
| P3-4 Story acceptance[0] 에 (라) spec 범주 없음 | 수용: proposal Acceptance 1 과 같게 추가 | `26754182a` |
| P3-5 `check_index_freshness.py:17` 고아 주석 | 수용: `check()` 의 HARD_INDEX 판정 줄 위로 이동(CGC 토큰 없음) | `26754182a` |
| P3-6 M6(Popen) · M9(끈 갈래 안) · M11(키 `cgc`) 변이가 행동 시험을 통과 | 수용: 생산 4 파일 원문 토큰 0 시험 추가, 사본 재측정 셋 다 CAUGHT(`analysis/mutants-r1.txt`, 하네스 `analysis/mut_r1.py`) | `26754182a` |
| P3-7 PM generated 병합 충돌 가능 | 수용: 종결 때 처리, 지금 할 일 없음 | — |

### 연결 worktree CGC 분류 재측정(P1-1, 2026-12-05, 읽기만)

방법: `git worktree list --porcelain` 19 개, 각 체크아웃의 `tools/sdd-history/refresh_indexes.py` 에서 `TOSSOS_CGC_ENABLED` · `codegraphcontext` 첫 줄, `tools/sdd/sdd_sync.py` 의 플래그 줄 또는 `codegraphcontext` 토큰 수.
UNGATED = 플래그 없이 cgc 를 부름(a212 이전) · GATED = 플래그=1 일 때만(a212~a227) · RETIRED = cgc 토큰 0(a228).
결과: **UNGATED 15 · GATED 3 · RETIRED 1**(리뷰 실측 UNGATED 15 · GATED 3 과 일치).

| 분류 | 경로 | 근거 줄 |
| --- | --- | --- |
| GATED | `/mnt/D/Axipient/workspace/TossOS` | refresh `177: if os.environ.get("TOSSOS_CGC_ENABLED") == "1":` · sync `57: if os.environ.get("TOSSOS_CGC_ENABLED") != "1":` |
| UNGATED | `/home/daniel/tossos-work/a087-impl` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a100-ma-prep` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a166-remaining-callers` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a166-runtime` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a181-d2-compare-ledger` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a182-impl` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a184-prereg` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a185-commissions-header` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a186-canary-prop` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a187-quote-symbols` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a188-us-gainers` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/home/daniel/tossos-work/a204` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| GATED | `/home/daniel/tossos-work/a226` | refresh `177: if os.environ.get("TOSSOS_CGC_ENABLED") == "1":` · sync `57: if os.environ.get("TOSSOS_CGC_ENABLED") != "1":` |
| GATED | `/home/daniel/tossos-work/a227` | refresh `177: if os.environ.get("TOSSOS_CGC_ENABLED") == "1":` · sync `57: if os.environ.get("TOSSOS_CGC_ENABLED") != "1":` |
| RETIRED | `/home/daniel/tossos-work/a228` | refresh `토큰 0` · sync `codegraphcontext 토큰 0` |
| UNGATED | `/mnt/D/Axipient/workspace/TossOS.worktrees/a166-design` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/mnt/D/Axipient/workspace/TossOS.worktrees/a169-docs` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
| UNGATED | `/mnt/D/Axipient/workspace/TossOS.worktrees/docs-a087` | refresh `176: run_command(["codegraphcontext", "update", ".", "--quiet"], 300)` · sync `codegraphcontext 토큰 10` |
