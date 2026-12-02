# a214 gstack review (읽기 전용) — 2026-12-03

- 대상: worktree `/home/daniel/tossos-work/a214`, 브랜치 `chore/a214-gbrain-removal`, base `dace86eac`(= origin/main = merge-base), 리뷰 HEAD `c21383391`(rev-parse 확인)
- 리뷰어: Opus, gstack `review` 스킬(v1.98.0.0 — 1.106.4.0 업그레이드 안내는 전역 변경이라 따르지 않음). 읽기 전용: Fix-First 자동 수정 · 커밋 · push · PR 없음
- diff 원문: `/tmp/claude-1000/-mnt-D-Axipient-workspace-TossOS/301659bc-5238-4fe8-bdaf-873fdfb91f01/scratchpad/a214-gstack.diff` (5,079줄)
- PR type: mixed (Python 도구 · 셸 · 설정 · 문서 · OpenSpec). Go diff 0.

## 판정

**Pre-Landing Review: 4 issues (0 critical, 4 informational) — INCOMPLETE.**
INCOMPLETE 인 이유: 선택 항목인 Codex 외부 리뷰를 돌리지 않았다(외부 커버리지 없음). 또 RH-1 게이트 처분 4건은 사람 처분을 기다리는 open 상태다.
차단 결함은 없다. 생산 동작 결함도 없다. CodeGraph stale → `make sdd-check` FAIL 불변식은 그대로이며 변이로 확인했다.

- Scope Check: 범위 내다. 변경 파일 58개는 모두 proposal 「What Changes」 1~4 · PM 등록 · analysis 증거로 설명된다. scope creep 0, 빠진 요구 0(tasks 3.3 · 3.4 · 4.1 은 미완료로 정직하게 표시돼 있음).
- Specialists: testing · maintainability · security · performance+simplification · red-team 을 dispatch 했다. 건너뛴 것(scope 아님): data-migration · api-contract · design · state-machines.
- SPECIALIST REVIEW: 3 findings (0 critical, 3 informational). PR Quality Score 8.5/10. Simplification 은 군더더기 없음 — 줄일 것 없음.

## 발견 (모두 INFORMATIONAL · 비차단)

1. **[INFORMATIONAL] (confidence 9/10) `.claude/CLAUDE.md:262` — 줄 번호 인용이 낡았다.**
   - 근거: 원문은 「`.codegraph/` 가 없으면 그 명령이 `init` 을 부른다, `tools/sdd/sdd_sync.py:148-153`」이다. base 의 148-153 은 `def sync` 부터 `init` 갈래까지다. 이번 change 가 GBrain 헬퍼 약 110줄을 지워서 그 부분은 지금 37-44행에 있고(`init` 은 42행), 파일은 111줄뿐이다.
   - census(2.4)는 `rg -il gbrain` 으로 찾았는데 이 줄에는 「gbrain」 글자가 없어서 빠졌다.
   - 이 줄은 SDD_SHARED 밖(「하네스 주석」)이라 `.codex/agents.md` 미러는 영향이 없다.
   - 수리: `:148-153` → `:37-44`.
   - 출처: adversarial F1, 부모가 재확인.
2. **[INFORMATIONAL] (confidence 8/10) `docs/WORKFLOW.md:39` · `:55` — 이번 diff 가 넣은 「Hindsight … 장기 정본」이 같은 문서의 정본 규정과 충돌한다.**
   - 같은 파일 「두 계층 기억」(349)은 「정본: `docs/memory/ledger.jsonl`」이라고 한다.
   - 이 change 의 spec delta 도 「파일 기반 episodic memory를 primary 정본으로 사용해야 한다(SHALL)」이고, `docs/memory/README.md:3` 은 「파일 기반 memory가 정본」이다.
   - `:39` 는 한 칸 안에서 「장기 정본」과 「모두 advisory」를 같이 말한다.
   - `docs/frameworks/sdd.md:14` 는 「file memory」만 남아 세 번째 표기가 됐다(red-team).
   - 수리: Hindsight 칸에서 「정본」을 빼고 「장기 retain 대상(advisory)」로 쓰거나, 반대로 spec · §두 계층 기억을 고친다. 어느 쪽이 정본인지는 **Manager 결정**이다.
   - 출처: maintainability + red-team (MULTI-SOURCE).
3. **[INFORMATIONAL] (confidence 8/10) `openspec/changes/a214-gbrain-removal/proposal.md` 「이 change 가 하지 않는 것」 · `review.md` Pre-Edit — 유지한 거부 목록이 지키는 범위를 실제보다 넓게 적었다.**
   - 문서는 「GBrain 등록이 Codex 설정에 다시 들어오는 것을 막는 가드」라고 적는다.
   - 실제 `check_agent_config_sync.check()`(`tools/sdd/check_agent_config_sync.py:106-118`)는 `.claude/settings.json` 의 `permissions.allow` 만 정확한 문자열 일치로 본다. `.mcp.json` 과 `.codex/config.toml` 은 보지 않는다.
   - 실제 재등록 가드는 `tools/sdd/test_sdd_without_gbrain.py::AgentConfigWithoutGBrainTest`(CI `sdd-check-ci` 에서 돈다)다.
   - 수리: 문구를 「Claude 자동 승인 거부 목록 — MCP 재등록 가드는 `AgentConfigWithoutGBrainTest`」로 고친다.
   - 출처: adversarial F2, 부모가 재확인.
4. **[INFORMATIONAL] (confidence 8/10) 저장소 밖 Claude 파일 기억 `tossos-fresh-worktree-gate-pitfalls.md:168` · `:175` — 종결 절차가 `sdd_sync.py --no-gbrain` 을 쓴다.**
   - a214 뒤에는 이 명령이 argparse rc 2 로 끝나고 fingerprint 가 기록되지 않는다. 그래서 다음 `make sdd-check`(gate ⑥)가 stale 로 FAIL 한다. a214 자신의 종결도 이 기억을 따르면 걸린다.
   - 시끄럽게 실패하므로 판정이 조용히 틀리지는 않는다. 다만 게이트 한 회차를 잃고 원인을 잘못 짚을 수 있다.
   - 기억 `sdd-sync-gbrain-fast-forwards-worktree.md` 도 이제 없는 단계를 서술한다.
   - 수리: 종결 때 두 기억을 정정한다(`make sdd-sync` / `python3 tools/sdd/sdd_sync.py`). 기억 쓰기라서 종결자가 할 일이다.
   - 출처: red-team, 부모가 168 · 175 줄을 재확인.

## Gate edits

Gate edits: 13 listed, 12 read, 4 findings — 0 kept, 0 restored, 4 open

- 4건 모두 RH-1(시험 삭제)이다.
  - `[75209a3b77c5]` `tools/sdd/test_codex_gbrain_registration.py` 전체
  - `[0203878b42f3]` `tools/sdd/test_gbrain_project.py` 전체
  - `[fa5cd3615882]` `tools/sdd/test_sdd_sync.py` `SourceProbeTest` 의 GBrain 9건
  - `[e2d1932d1340]` `tools/sdd/test_sdd_sync.py` `SourcePathDriftTest` 4건
- 삭제된 시험은 모두 삭제된 코드(`gbrain_project.py`, sync 의 GBrain 블록, Codex GBrain 등록)만 고정했다. 이 시험들이 지키던 spec 요구 5개는 delta 에서 REMOVED 다.
- GBrain 과 무관한 시험 1개(CGC stats timeout)는 `CodeGraphContextFlagTest` 로 옮겨 보존했다. 삭제된 Codex 등록 시험에 codegraph 등록을 지키는 단언은 없었다.
- 권고: B) Keep — 정당함(검증됨: 대상 코드와 spec 요구가 함께 제거됨). 처분은 사람 몫이라 open 으로 둔다.
- 나머지 untagged 8 hunk(`test_memory_scripts` · `test_index_freshness` 경고 수 2→1 · `test_sdd_doctor` · `test_ci_runs_portable_sdd_checks` 주석 · `test_sdd_sync` 인자)는 완화가 아니다.
  - `test_index_freshness` 는 `len == 2` 를 정확한 문장 비교로 바꿔서 오히려 조였다.
  - `test_memory_scripts` 는 가짜 gbrain 이 호출을 기록하게 해 강화했다(M4 변이를 잡는다).

## TossOS 관점 체크

| 항목 | 결과 | 근거 |
|---|---|---|
| gate ⑥ 이 CodeGraph stale 을 여전히 FAIL | **예** | `check_index_freshness.check()` 의 hard 판정은 무변경이다(`ADVISORY_INDEXES` 는 warnings 에만 쓰임). 시험 `FreshnessWithoutGBrainTest.test_a_stale_hard_index_still_fails` 가 있다. adversarial 이 사본에서 변이 `if False and hard.get(...)` 를 넣자 FAIL 로 잡혔다. 구현자 실측 `analysis/verify/stale-still-fails.txt` 도 같다. `tools/gate.sh` 6단계 = `make sdd-check` |
| doctor 필수 도구 목록 변경의 부작용 | 의도 밖 변화 없음 | 빠진 것은 `TOOLS` 의 gbrain 하나와 `FILES` 의 `.gbrain-source` · wrapper 둘이다. 다른 소비자 중 doctor JSON 의 `gbrain` 키를 읽는 곳은 0(rg). 변이(재추가)는 시험이 잡는다 |
| `.claude/CLAUDE.md` 안전 부트스트랩 · SDD_SHARED 미러 | 무결 | 안전 부트스트랩 1~8 무편집. SDD_SHARED 안의 변경은 1줄(「CodeGraphContext/GBrain」→「CodeGraphContext」)이고 `.codex/agents.md` 에 똑같이 반영됐다. `python3 tools/sdd/check_agent_config_sync.py` 검사 모드 rc 0. 낡은 인용 1건은 발견 1 |
| 역사 기록 무편집 | 지켜짐 | diff 에 `docs/handoff/` · `docs/memory/episodes` · ledger · 다른 change 의 analysis · archive 는 없다. PM 은 registry · FEAT · Story 신설과 generated 재생성뿐이다 |
| 데이터 · 전역 설정 무접촉 | 지켜짐 | diff 는 추적 파일뿐이다. `.gitignore:76`(`/.sdd/gbrain-home/`)은 유지된다. 전역 `~/.claude.json` · `~/.codex/config.toml` 에 gbrain MCP 이름이 없다(adversarial 이 키만 읽음) → 프로젝트 항목 제거 뒤 같은 이름의 전역 서버가 대신 잡힐 위험이 없다 |
| 한글 주석 「~함/~음」 | 준수 | 새 주석 · docstring 13개 모두 명사형 · 「~함」 · 「~음」 종결이다(`check_index_freshness.py:17`, `test_sdd_doctor.py:309`, `test_memory_scripts.py:15,25`, `test_sdd_without_gbrain.py` 전반) |
| OpenSpec archive | 통과(사본) | red-team 이 `git archive HEAD openspec` 사본에서 openspec 1.16.0 `archive -y` 실행: sdd-workflow ~1 · -3, `gbrain-codex-mcp-startup` 폐기. REMOVED 머리말이 정본과 정확히 같다 |

## Manager 결정 필요 (새 가드 · 정책 — 구현하지 말 것)

1. **정본 표기**(발견 2): 기억 정본이 파일 ledger 인지 Hindsight 인지를 정하고, WORKFLOW 39 · 55 · 349, spec delta, `docs/memory/README.md`, `docs/frameworks/sdd.md:14` 를 한 가지 표기로 맞출지 정한다.
2. **gstack 이 GBrain 으로 되돌리는 안내**: 이 worktree 에서 gstack 서문이 「GBrain configured but this worktree isn't pinned yet. Run `/sync-gbrain --full`」을 냈다(실측). 전역 gstack 설정이라 a214 범위 밖이다. 에이전트가 이 안내를 따라 TossOS 에 GBrain 데이터를 다시 만들 수 있다. 프로젝트 지침에 한 줄 둘지, 전역 gstack 설정을 바꿀지는 사람이 정한다.
3. **`scripts/memory-recall.sh:10` 의 `|| true`**(기존 결함, adversarial F4): 이제 유일한 recall 경로인데 색인 결함을 삼켜 「기억 없음」과 구별되지 않는다. 실패를 알릴지 정한다.
4. **병합 전 worktree · 데이터 정리**(adversarial F3): busy 복구 runbook 이 삭제됐는데 main 을 병합하지 않은 worktree 는 옛 wrapper 를 띄울 수 있다. `.sdd/gbrain-home/`(약 3.7 G) 삭제 시점을 issues.md 에 한 줄로 올릴지 정한다(지금은 tasks.md 평문뿐).
5. `.claude/CLAUDE.md:212` 의 affected 측정(`sdd_sync.py` 기본 2건)은 날짜가 붙은 측정값이라 틀리지 않다. 다만 importer 가 3개가 됐으므로(`test_sdd_without_gbrain`) 다음 재측정 때 3건이 나와도 회귀가 아니라고 메모할지 정한다.

## 커버리지

- 실행한 것: Step 0~1.5, checklist, gate scan, banned terms(목록 없음), specialist 5종 + red-team, Claude 적대적 서브에이전트(필수). 결과: testing · security · perf/simplification 은 NO FINDINGS, maintainability 1, red-team 2, adversarial F1~F5 · 차단 0.
- QA smoke(브라우저 N/A, 기능 probe 만):
  - 표적 unittest — `tools/sdd` 의 without_gbrain · sdd_sync · sdd_doctor · index_freshness · agent_config_sync · ci_portable 48 OK, `scripts/test_memory_scripts` 1 OK.
  - 편집된 문서를 읽는 계약 시험 — `test_workflow_contract` · `test_agent_config_sync` · `test_sdd_history` · `test_check_analysis` OK.
  - `check_agent_config_sync.py` rc 0.
- 안 한 것:
  - Codex 외부 adversarial · structured 리뷰(외부 커버리지 없음).
  - Aside/web research(해당 없음).
  - 전체 `go test` · `make gate` · `make sdd-sync` · gbrain 명령(금지).
  - review bot 코멘트(PR 없음).
- worktree status: 시작 · 종료 모두 `git status --porcelain` 빈 출력.
