# a240 review

Function Logic Map: not-applicable — 생산 Go 변경 0(이 change 가 고친 Go 함수 0개). 바뀐 것은 change 디렉터리의 Python 시험 하네스 · 문서 · PM 등록뿐이다.
변이 원장 · 다중 적대 리뷰: not-applicable — 생산 Go 변경 0, 판정 경로 불변(`docs/WORKFLOW.md` 「비례 원칙」). 하네스는 구현자 자기 리뷰 + 소규모 변이 + Manager 독립 변이로 봄.
CodeGraph hard evidence: not-applicable — 기존 코드의 호출 사슬을 근거로 삼는 주장이 없음(새 Python 파일만).

## 1. 범위 확인(Manager, 2026-12-10)

- `git diff --name-only main...HEAD` 의 `.go` 파일 0. change 디렉터리 밖 변경은 PM 등록(`docs/pm/` tracker · registry · Story)뿐.
- 사람이 건 경계(회신 1): 「별도 change, 생산 판정 경로 0줄. `logic_stop_check`·`account`·리포트 판정에 이 모델 출력이 닿으면 안 된다.」 → 하네스는 `tools/` · `internal/` · `cmd/` 를 import 하지도 읽지도 않음(표준 라이브러리만, 입력은 라벨 파일 하나).
- 저장소에 원문 없음: 익명 결과(`analysis/runs/*.anon.json`)에는 id · 층 · 판정 · 표시 · 지연뿐. 원문 포함 판은 저장소 밖(0600)에만 두고 사람에게 파일로 전달. 하네스가 `--out-raw` 가 git 작업 트리 안이면 거부(시험 있음).

## 2. 하네스(구현 에이전트 둘 — 커밋 `f953b6e0a` · `0748742e5`)

- 첫 판(`f953b6e0a`, sha256 앞 16자 `8b296f5660b5b066`): 시험 53. 자기 리뷰 `analysis/measurements/harness-self-review.txt`. 구현자 변이 넷(인용 강등 · 두 글자 문턱 · 호스트 가드 · 「같으면 불채택」) 변이에서 실패 · 원본 통과.
- 건당 시한 판(`0748742e5`, `e6f6abdf83c39cf5`): 시험 60. 자기 리뷰 `harness-deadline-self-review.txt`(고친 함수의 갈래를 `ast` 로 열거 — 손으로 읽은 갈래 주장 없음). 구현자 변이 6/6(`harness-deadline-mutations.txt`, 스크립트 `analysis/harness/deadline_mutation/mutate.py` — 저장소로 옮긴 뒤 다시 돌려 6/6). Manager 독립 변이 3/3.
- Manager 재실행: `python3 -m unittest discover` 60/0, 5초 시한 진짜 프로세스 시험 5.13초 · rc 3 · 뒤 건 요청 0. 사전 등록 값(프롬프트 · 스키마 · 생성 설정 · `TIMEOUT_S = 180` · 인용 강등 · 등급)이 든 diff 줄 0.
- 외부 리뷰 수리 판(`fbf7ce186`): 시험 70. 구현자 변이 — F1 · F2a~F2e · F3a~F3d · F3f~F3h CAUGHT, **F3e SURVIVED**(정리 구간에서 SIGALRM 까지 무시 — 요청마다 처리기를 다시 걸어서 지금 구조에서는 동작이 같음. 그 동등성이 기대는 배치를 `test_request_sets_alarm_handler_itself_even_if_ignored_beforehand` 로 고정했고, 그 배치를 깨는 변이 F2e 가 이 시험에 잡힘 — `analysis/measurements/harness-review-fix-mutations.txt`). F2b 첫 판은 빈 `finally` 의 문법 오류로 「잡힘」 이 찍혀 무효 — `pass` 로 고쳐 다시 돌림. Manager 재실행 70/0, Manager 독립 변이 5/5(`harness-review-fix-mgr-mutations.txt`, 스크립트 `analysis/harness/review_fix_mgr_mutation/mutate.py` — 첫 실행은 사본에 `design.md` 가 없어 무변이 대조군이 깨져 멈췄고, 사본을 원래 폴더 모양으로 고친 뒤 대조군 GREEN). 사전 등록 이름이 든 diff 줄 0.
- 처분한 지적: (시한 판 R7) 모델 내림 경고의 문구가 시간 초과 때 비어 찍힘 — 원래 있던 표시 결함, 채점과 무관, 고치지 않음(잔여). (R1 · R2) 정리 구간의 신호 · 조금씩 흘리는 서버 — 잔여로 기록.

## 3. 실행과 결과(Manager)

- 순서 증빙: 사전 등록 커밋 `3e63c643f` → 하네스 커밋 → 표본 첫 호출 2026-12-10T11:58:49(`analysis/results.md` 「순서 증빙」).
- 생각 끔 둘: 사전 등록 채점 18/28 · 오탐 0 · 놓침 0 → **불채택(문턱 미달)**, 반복 일치 30/30.
- 생각 켬: CPU 서버에서는 배관 점검이 180초를 넘겨 표본 미접촉 → 사람 승인으로 GPU 임시 서버 실행 → 표본 4번째 건이 180초 초과 → **이 환경에서 미측정**(`analysis/measurements/thinking-on-gpu-unmeasured.txt`).
- **Manager 실수(기록)**: 바깥 감시의 SIGINT 를 하네스가 받지 않아 멈춤이 15분 늦었고, 표본 글 7건이 멈춤 지점 뒤에 모델로 더 들어갔다. 그 줄은 버림(결과 파일 · 채점 없음). 사람 처분: 영향 없음, 대신 하네스 안에 시한을 넣을 것 → 2절의 시한 판.
- HyperCLOVAX: 미측정(보류 — 게이트 동의 전).

## 4. 사람 판단(2026-12-10)

- 「이 환경에서 미측정」 + 「모델은 경보기로도 채택하지 않음」. 근거: 키워드 보강 규칙 27/28(오탐 1 · 놓침 0)을 이기는 사례가 없고 생산 판정 경로는 0줄.
- 표본 확대(100건) 없음. 「생산에 강조사항 키워드 규칙을 넣는 change」 는 사용자 승인 뒤 별도 번호 — 이 change 에서 열지 않음.
- archive · 리뷰 기록은 지금, **main 병합은 아직**(외부 리뷰 1회 뒤, a233 의 V4 · 사유 코드 로트가 끝난 시점에 한 번에 승인 여부를 정함).

## 5. 외부 리뷰 1회(archive 전)

Codex(`codex-cli 0.165.0`, 읽기 전용 샌드박스) 1회, 대상 `main...7a41fcd2c`(2026-12-10). 지적 5 — Manager 가 코드와 대조해 다섯 다 사실로 확인. 리뷰는 읽기 전용이라 시험을 직접 돌리지 못했고 원문을 열지 않았다(인용 일치 표시는 재검증 안 함).

| # | 리뷰의 심각도 | 지적 | 처분 |
|---|---|---|---|
| 1 | 막음 | `make_results.py raw` 가 원문 포함 판을 저장소 안 경로에도 씀(경로 검사 없음) | 고침(`fbf7ce186`) — `run_trial.inside_git_worktree` 를 재사용해 파일을 만들기 전에 거절(rc 1) |
| 2 | 막음 | 건당 시한이 「응답이 끝난 뒤에 재는 검사」 — 서버가 조금씩 계속 보내면 180초를 넘겨도 안 끝남 | 고침 — 요청 전체에 SIGALRM 벽시계 시한(`_request` 한 곳 · 모든 요청). 0.15초마다 1바이트를 끝없이 보내는 가짜 서버 · 시한 1초 → 1.01초에 스스로 끝남 · rc 3 · 뒤 건 요청 0 |
| 3 | 고칠 것 | 모델 내림 · 결과 저장 중에 온 SIGINT/SIGTERM 이 결과를 잃거나 반쪽 파일을 남김 | 고침 — 정리 ~ 저장 구간에서 두 신호를 무시(SIGALRM 은 그대로). 원자적 쓰기는 넣지 않음(남는 것은 SIGKILL 뿐) |
| 4 | 고칠 것 | 결과 문서의 「원리적으로 못 잰다」 가 제시한 수치로 입증되지 않음(3,600 ÷ 22 = 164초) | 문서 정정(`6479b17aa`) — 근거를 생성 상한 기준으로 좁힘(4,096 ÷ 19~22 = 186~216초), 3,600 토큰대는 경계, 「다시 돌려도 같은 건에서 멈춘다」 는 미측정으로 |
| 5 | 고칠 것 | 결과 문서가 「거래정리」 를 보강 낱말처럼 적음 — 실제 보강 낱말은 「상장적격성」 · 「심사대상」 | 문서 정정(`6479b17aa`) |

리뷰가 다시 세어 확인한 것: `.go` 변경 0 · 사전 등록 뒤 프롬프트 · 스키마 · 생성 설정 · 채점 · 집계 · 시한 · 키워드의 AST 같음 · 사전 등록 커밋 11:11:18 < 실행 시작 11:58:49 · 익명 결과 30행과 문서 표 불일치 0 · 반복 일치 30/30 · 원문 · 식별자 유출 없음.

## 6. 잔여

- 하네스 R7(2절 — 모델 내림 경고 문구). R1 · R2 는 외부 리뷰 수리 판에서 닫힘.
- 수리 판의 남은 틈(자기 리뷰): 예외 처리 도중 · `finally` 첫 줄 전 몇 바이트코드 사이에 온 신호는 여전히 샘 · SIGKILL 은 못 막음 · `write_new` 가 실패하면 신호 처리기를 안 되돌림(CLI 는 그 자리에서 끝남) · 시한은 주 스레드 전용.
- gstack `/review` 스킬 자체는 돌리지 않음 — 구현자 자기 리뷰 셋 + Manager 검증 · 독립 변이 + 외부 리뷰 1회로 갈음(생산 Go 변경 0 · 사용자 지시 2026-12-07 「간단한 것은 리뷰 생략」).
- design D2 의 「6 GB」 전제는 사전 등록이라 고치지 않음 — 실제 환경은 결과 문서 「환경」 절.
- 키워드 보강 규칙의 27/28 은 표본을 본 뒤 낱말을 더한 값(결과 문서에 적음).

## 7. 종결(2026-12-10)

- 완료 게이트: r1 은 6단계에서 실패(이 워크트리에 `.sdd/.venv` 없음 — 환경, 코드 아님) → `make sdd-infra` 뒤 r2 `GATE_RC=0`(HEAD `4772624c4`, 11단계 전부 OK, 18:40 → 19:27). 기록 `analysis/gate/`.
- 외부 리뷰 원문 · 프롬프트: `analysis/review/`.
- archive(`--skip-specs` — 생산 · spec 변화 0), Story 경로 · tracker 갱신.
- **main 병합은 하지 않음** — 사람 결정(2026-12-10): 외부 리뷰 1회를 마치고 a233 의 V4 · 사유 코드 로트까지 끝난 시점에 한 번에 승인 여부를 정한다.

## 8. main 병합 · CI 없음 (2026-12-11, Manager)

- 사람 승인(2026-12-11 회신 4번): 「**① V4를 올린 뒤 a240만 먼저 main**」 · 「**새로 시작한 일: 내 쪽에는 없다.** … 병합 직전에 한 번 더 묻지 말고, 이 답을 그대로 근거로 써라」. a233 의 V4 병합은 먼저 기능 브랜치에 올림(`0676fdeeb`).
- 병합 `71bf1c07c`(`--no-ff`, 부모 `34da186ca` · `325b56eac`). 병합 전 origin/main 은 `34da186ca` 그대로(0 뒤 · 13 앞). 바뀐 파일은 이 archive 폴더와 `docs/pm/` 뿐 — 그 밖 0, 생산 Go 0.
- 병합된 main 에서: 하네스 시험 `python3 -m unittest discover -s analysis/harness -p 'test_*.py'` 70/0(rc 0), `generate_master_tracker.py --check` rc 0, `openspec validate --all` 52 passed · 0 failed. Go 시험은 다시 돌리지 않음 — 이 병합이 바꾼 Go 파일 0.
- push 뒤 `git ls-remote origin main` = `71bf1c07cfe1012f3c2dc77a0c81946a3e140536`(로컬과 일치).
- **CI 없음**: 워크플로는 의도적으로 꺼져 있음(기다리거나 켜지 않음). 로컬 게이트 r2 로 닫음.
- 남긴 것(6절 그대로): HyperCLOVAX 미측정 · 생산에 강조사항 키워드 규칙을 넣는 change 는 사람 승인 뒤 별도 번호(열지 않음).
