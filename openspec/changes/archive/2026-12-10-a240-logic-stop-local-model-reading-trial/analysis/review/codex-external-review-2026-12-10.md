검토 기준: `test/a240-logic-stop-local-model-reading-trial`, HEAD `7a41fcd2c5c714ef2462231729430ab9420e3468`, `main...HEAD`. **막음 2건, 고칠 것 3건**입니다. 아래 경로는 change 디렉터리 기준입니다.

1. **[심각도: 막음] [analysis/harness/make_results.py:81](/home/daniel/tossos-work/a240/openspec/changes/a240-logic-stop-local-model-reading-trial/analysis/harness/make_results.py:81) — 원문 보고서를 저장소 안에 쓸 수 있습니다.**  
   `raw()`는 80행에서 `emphasis`·모델 인용·사유를 포함하고, 출력 경로 검사 없이 `os.open(out, …, 0o600)`으로 씁니다. `run_trial.py`의 `inside_git_worktree()` 검사는 이 경로에 적용되지 않습니다. 저장소 내부의 새 출력 경로도 그대로 받아들이므로 자료 경계가 강제되지 않습니다. `0600`은 Git 수록을 막지 않습니다.  
   **근거:** `make_results.py` 72~88행 전체 확인. `raw` CLI → 원문 문자열 구성 → `os.open` → `f.write` 사이에 저장소 경로 거부가 없습니다. 현재 유출 발견과는 별개인 **유출 가능 경로**입니다.

2. **[심각도: 막음] [analysis/harness/run_trial.py:332](/home/daniel/tossos-work/a240/openspec/changes/a240-logic-stop-local-model-reading-trial/analysis/harness/run_trial.py:332) — 건당 시한이 강제 종료 시한으로 구현되지 않았습니다.**  
   `_request()`의 `resp.read()`가 반환해야 `elapsed > TIMEOUT_S`를 검사합니다. 서버가 소켓 제한보다 짧은 간격으로 계속 데이터를 보내면 180초를 넘겨도 멈추거나 미측정 결과를 쓰지 못합니다. 현재 구현은 **늦게 끝난 응답을 버리는 검사**입니다.  
   **근거:** 280~281행 `open(..., timeout=...)` → `resp.read()`, 332~338행 반환 후 벽시계 검사. `test_run_trial.py:506` 시험도 시한 1초에 총 1.5초짜리 응답을 끝까지 기다린 뒤 `wall_ms > 1000`을 단언합니다. `harness-deadline-self-review.txt` R2에도 같은 한계가 명시돼 있습니다. 기존 5초 시험 기록은 무응답 서버만 검증합니다.

3. **[심각도: 고칠 것] [analysis/harness/run_trial.py:476](/home/daniel/tossos-work/a240/openspec/changes/a240-logic-stop-local-model-reading-trial/analysis/harness/run_trial.py:476) — 정리·저장 도중 신호가 오면 미측정 결과 보존이 깨집니다.**  
   SIGINT/SIGTERM은 `KeyboardInterrupt`를 발생시키지만, `finally`의 `unload()`와 이후 `write_new()`는 이를 잡는 `except` 밖입니다. 모델 내림 중에는 결과가 아예 안 쓰이고, JSON 기록 중에는 불완전한 파일이 남을 수 있습니다. 첫 신호가 이 구간에 도착해도 해당합니다.  
   **근거:** 474~498행 처리 범위, 560~569행 신호 처리기, 377~382행 최종 경로에 직접 JSON 기록. 자기 리뷰 R1도 동일하게 인정합니다. 현재 신호 시험은 `/api/chat` 요청 중에만 신호를 보냅니다.

4. **[심각도: 고칠 것] [analysis/results.md:12](/home/daniel/tossos-work/a240/openspec/changes/a240-logic-stop-local-model-reading-trial/analysis/results.md:12) — 「원리적으로 못 잰다」는 결론은 제시한 수치로 입증되지 않습니다.**  
   생성 **상한** 4,096은 매번 필요한 생성량이 아닙니다. 초당 19~22토큰이라는 범위만으로 3,600토큰대가 반드시 180초를 넘는다고도 할 수 없습니다. 기록은 이번 실행의 E04 초과와 중단을 뒷받침하지만, 재실행해도 같은 자리에서 반드시 멈춘다는 결론까지 뒷받침하지 않습니다.  
   **근거:** 읽기 전용 산술 재계산 `3600/22 = 163.636…`, `3917/22.2 = 176.441…`. 입력 처리 등 추가 시간은 별도로 필요하지만, 그 사실 역시 필연적 초과의 증명은 아닙니다. `thinking-on-gpu-unmeasured.txt:55`의 같은 단정도 정정 대상입니다. **「이번 실행은 시한 초과로 미측정」은 유지 가능합니다.**

5. **[심각도: 고칠 것] [analysis/results.md:95](/home/daniel/tossos-work/a240/openspec/changes/a240-logic-stop-local-model-reading-trial/analysis/results.md:95) — 보강 키워드 설명이 실제 구현과 맞지 않습니다.**  
   E30의 「거래정리」를 보강 낱말처럼 연결하지만, 구현이 추가한 낱말은 `상장적격성`, `심사대상`입니다. `거래정리`는 어느 규칙에도 없습니다. 실제 추가 낱말과 표본을 보고 추가했다는 사실을 구분해 설명해야 합니다.  
   **근거:** `run_trial.py:64~65`의 `BASE_WORDS`, `PLUS_WORDS`. `test_run_trial.py:387`은 「거래정리」만 포함한 글을 두 규칙 모두 **미발동**으로 기대합니다. E30 원문은 범위 밖이므로 어느 추가 낱말에 매칭됐는지는 확인하지 않았습니다.

확인된 사항:

- `git diff --name-only main...HEAD`: change와 PM 문서뿐. `git diff --numstat main...HEAD -- '*.go'`: 출력 없음. 하네스의 생산 코드 import도 없습니다.
- `git log -p`로 하네스 두 커밋을 대조했습니다. 최초 `f953b6e0a` → 현재판에서 프롬프트·스키마·`gen_options`·`judge_answer`·`aggregate`·`TIMEOUT_S`·키워드 함수/상수의 AST가 같습니다. `git diff 3e63c643f HEAD -- …/design.md`도 비어 있습니다.
- 사전 등록 커밋 시각 **11:11:18**, JSON의 실행 시작 **11:58:49**로 기록상 순서는 맞습니다. 다만 `started_at`은 서버 사전 확인 전 기록하는 시각이므로, 정확한 첫 모델 요청 시각 자체는 아닙니다.
- 하네스 집계 함수를 호출하지 않고 두 JSON의 행을 직접 다시 셌습니다.

| 항목 | 두 실행 모두 |
|---|---:|
| 최종 정답 / 오탐 / 놓침 | 18/28 / 0 / 0 |
| 모름 전체 / 채점 분모 안 | 12/30 / 10 |
| 인용 문자 그대로 / 느슨한 일치 | 18/28 / 28/28 |
| 강등 / 강등 전 정답 | 10 / 27/28 |
| 키워드 기본 / 보강 정답 | 26/28 / 27/28 |

문서 30행 표와 JSON 불일치 **0**, ID 기준 반복 일치 **30/30**입니다. 지연 통계도 맞습니다. 따라서 생각 끔의 **불채택** 결론은 유지됩니다.

변경 산출물에서 실제 공시 원문·회사 식별자 유출은 발견하지 못했습니다. 원문·모델 답은 읽지 않았으므로 인용 일치 플래그와 키워드 판정 자체를 원문에서 재검증한 것은 아닙니다. 생각 켬은 중단 기록만 있고 결과 JSON은 없으며, HyperCLOVAX 미측정 표기는 일관됩니다.

이번 세션은 읽기 전용 환경이라 임시 파일을 만드는 unittest는 재실행하지 않았습니다. 기존 60건 통과 기록을 새 실행 결과로 취급하지 않았습니다. 네트워크·모델 서버·저장소 밖 홈 경로 접근 및 파일 수정 없이 검토했고, 전후 `git status --short`는 비어 있습니다.

archive 를 막는 것: 2건