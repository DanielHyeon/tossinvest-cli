# a228 review

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(생산 · 시험 모두, `git diff --stat c8d5f7908..HEAD -- '*.go'` 의 a228 자기 몫 0). 편집한 함수는 Python(`tools/sdd` · `tools/sdd-history`)뿐이고 `tools/logic-map` 은 Go 전용. base `c8d5f7908` 에서 gate ⑤ `check_analysis.py` 실측 「required 0 function(s) — judged at HEAD 91cd8b40fa87」(병합한 a227 Go 는 archive 된 `analysis/_harness/` 새 파일뿐).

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

## gstack r1 (2026-12-05, `analysis/review/gstack-r1.md` 1bcbb2e96) — not mergeable, P1 1 · P2 0 · P3 4, Manager 처분

| 발견 | 처분 | 커밋 |
| --- | --- | --- |
| P1-1 `analysis/mut_r1.py` 가 인자로 받은 기존 디렉터리와 형제 `shim` 을 통째로 지움(거부는 `assert` 뿐 — `-O` 에서 사라짐), `REPO = parents[4]` 는 archive 뒤 깨짐 | 수용: 비어 있지 않은 기존 경로 · 작업 트리 접두 경로를 `SystemExit` 로 거부, `rmtree` 0, shim 을 사본 안 `.shim/` 로, REPO 는 `git rev-parse --show-toplevel`, 닻 · 원복 검사도 `SystemExit`. 새 경로 재실행 판정 r1 과 같음(M6 · M9 · M11 CAUGHT), 거부 4 경우 rc 1 · 항목 수 불변(`analysis/mutants-r2.txt`) | `1c5468253` |
| P3-1 부트스트랩 실행 순서에서 교차검증 단계가 대체 없이 빠짐 — WORKFLOW 실행 순서 · spec 「완전한 실행」 과 어긋남 | 수용: `.claude/CLAUDE.md` · `.codex/agents.md` 4 = 「CodeGraph ↔ 현재 HEAD 증거 조정(evidence reconciliation — `analysis/code-context/evidence-reconciliation.md`)」, 1~10 재번호, config sync rc 0 | `1c5468253` |
| P3-2 재번호로 ROADMAP 321 · 330 행의 「4단계」 가 증거 조정을 「선택 슬롯」 으로 읽히게 함 | 수용(보류): a227 종결분과 충돌 → tasks 5.3 의 ROADMAP 줄 범위를 단계 번호까지 넓힘 | 이 커밋 |
| P3-3 자동 허용 금지 목록이 `cgc` 별칭을 막지 않음(호스트에 `cgc` · `codegraphcontext` 둘 다 있음) | 수용: `Bash(cgc *)` 추가 + 시험 `test_retired_codegraphcontext_cli_and_alias_are_not_auto_approved`(그 줄을 뺀 판에서 FAIL 확인), residue (나) = 금지 목록 두 줄. proposal Acceptance 1 문구는 Manager 몫 | `1c5468253` |
| P3-4 저장소 밖 기억(Hindsight a212 사실 · 파일 기억)이 옛 사실을 돌려줌 | 수용: tasks 5.3 에 종결 때 Manager 정정 · retain 줄 | 이 커밋 |
| RH-1 지운 시험 덩어리 3(`test_sdd_sync.py` · `test_sdd_doctor.py` · `test_sdd_history.py`) | Manager 판단 「정당(Keep)」 — 지운 시험은 은퇴한 CGC 갈래만 고정했고, 은퇴 시험(`CodeGraphContextRetiredTest` 4) · 원문 토큰 시험(`CodeGraphContextAbsentFromSourceTest`) · `test_refresh_never_sends_codegraphcontext_even_with_the_old_flag` · `test_doctor_does_not_probe_codegraphcontext` 가 대체 | — |

재실행 원문 `analysis/green-r2.out.txt`(HEAD `1c5468253`): `tools/sdd` Ran 103 OK · `tools/sdd-history` Ran 47 OK · workflow_contract Ran 4 OK · config sync rc 0 · PM `--check` rc 0 · strict valid rc 0 ·
Acceptance-1 rg 67 줄(residue 집합 일치, 분류 밖 0) · 루트 `--hidden` 두 번 rc 1 · Go diff 빈 출력.

## Manager 독립 검증 (2026-12-05, HEAD 4c761248f) — PASS

Manager 가 a228 worktree 에서 직접 실행(원문은 세션 스크래치, 요약만 여기):

| 검사 | 결과 |
|---|---|
| `python3 -m unittest discover -s tools/sdd -p 'test_*.py'` | Ran 103 · OK · rc 0 |
| `python3 -m unittest discover -s tools/sdd-history -p 'test_*.py'` | Ran 47 · OK · rc 0 |
| `python3 -m unittest tools.sdd.test_workflow_contract` | OK · rc 0 |
| `python3 tools/sdd/check_agent_config_sync.py` | rc 0 |
| `openspec validate a228-retire-codegraphcontext --strict` | valid · rc 0 |
| `git diff --stat c8d5f7908..HEAD -- '*.go'` | 0 줄 |
| SDD_SHARED 블록 `.claude/CLAUDE.md` 대 `.codex/agents.md` | 빈 줄 2 개 차이뿐(base 에도 같은 차이 — 적대 리뷰 r1 확인) |
| 살아 있는 호출 자리 `rg -i --hidden 'codegraphcontext\|\bcgc\b\|TOSSOS_CGC_ENABLED'` (tools · Makefile · .githooks · .github · scripts · `.claude/settings.json` · `.codex/hooks.json` · `.mcp.json`, 시험 제외) | 금지 목록 두 줄(`check_agent_config_sync.py:111-112`)뿐 |

- 정본 지시 diff(`CLAUDE.md` · `.claude/CLAUDE.md` · `AGENTS.md` · `docs/frameworks/sdd.md`)와 WORKFLOW 「CodeGraphContext 은퇴」 절을 읽음 — proposal What Changes 1 과 일치, 안전 불변식 · 비례 원칙 문구 불변.
- 리뷰 처분: 구현 적대 리뷰 r1(BLOCKER 0 · P1 1 · P2 2 · P3 7) 전부 처리, gstack r1(P1 1 · P3 4) 전부 처리 — 각 처분 표 참고.
- 남은 위험(사람 결정): a212 이전 코드를 가진 연결 worktree 15 곳(위 r1 처분 목록)은 a228 과 무관하게 저장 · 커밋 때 cgc 를 부름 — 정리 · merge 는 사람 결정.
