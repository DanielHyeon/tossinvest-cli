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

(아직 — 결과와 처분을 여기에 적는다.)

## 6. 잔여

- 하네스 R1 · R2 · R7(2절).
- design D2 의 「6 GB」 전제는 사전 등록이라 고치지 않음 — 실제 환경은 결과 문서 「환경」 절.
- 키워드 보강 규칙의 27/28 은 표본을 본 뒤 낱말을 더한 값(결과 문서에 적음).
