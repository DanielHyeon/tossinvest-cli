# a240 tasks

> 착수 2026-12-10(base `34da186ca`, 브랜치 `test/a240-logic-stop-local-model-reading-trial`, worktree `/home/daniel/tossos-work/a240`).
> 사람 결정: 회신 1 「논리 손절 로컬 모델 시험, 세 결정과 실험 경계」 · 회신 2 「표본 30건 라벨 확정과 비교 기준선 (a240 사전 등록)」(둘 다 2026-12-10). 시험 하네스 · 결과 문서뿐 — 생산 0줄.

## 1. 계약 · 사전 등록

- [x] 1.1 Manager: proposal · design(사전 등록 D1~D5) · tasks. 표본 · 라벨 파일의 sha256 을 design D1 에 적음. 생산 Go 변경 0 이라 Function Logic Map 은 `not-applicable`(review 에 표지).
- [x] 1.2 Story `STORY-TOS-a240` 등록(FEAT-TOS-001 · `_registry.yaml`), tracker 재생성 + `--check`, strict validate.
- [x] 1.3 사람 확인: design 의 「Manager 가 채움」(프롬프트 · 생성 설정 · 실행 계획 · 판정 등급 읽기) · 원문 포함 결과 문서를 저장소 밖에만 두는 것. 확인 뒤 사전 등록 커밋 sha 를 여기 적는다 — **이 줄이 체크되기 전에는 표본에 모델을 돌리지 않는다.** → 사람 확인 2026-12-10 「권장대로」(design D6), 사전 등록 커밋 `3e63c643f`.

## 2. 하네스(구현 에이전트 — 실제 표본 · 모델 접근 0)

- [x] 2.1 RED → GREEN: `analysis/harness/run_trial.py`(표준 라이브러리만 — 로컬 서버 호출 · 스키마 검사 · 인용 강등 · 채점 · 키워드 규칙 두 벌 · 익명 결과 / 원문 포함 결과를 따로 씀)와 `test_run_trial.py`(가짜 모델 서버 · 지어낸 글). Acceptance 2 의 줄마다 시험 이름. → 커밋 `f953b6e0a`(시험 53, Manager 재실행 53 OK · 코드 읽음).
- [x] 2.2 자기 리뷰 1회 → 커밋 → push(브랜치 push 는 사람 승인 뒤). → push 됨(원격 일치). 구현자 변이 넷(인용 강등 · 두 글자 문턱 · 호스트 가드 · 「같으면 불채택」) 변이에서 실패 · 원본 통과.

## 3. 실행(Manager — 실제 표본 · 로컬 모델)

- [x] 3.1 ③ 칸 재현(기본 26/28 · 보강 27/28 · 틀린 줄 E05 · E30). 다르면 멈춤. → 재현됨(`analysis/measurements/keyword-baseline.txt`).
- [x] 3.2 Qwen 실행 넷(생각 끔 둘 · 켬 둘, design D3) — 시작 전 사전 등록 커밋 sha 와 첫 호출 시각 기록. 지연 · 메모리 · 반복 일치. → **생각 끔 둘 끝**(2026-12-10 11:58~12:09, 첫 호출 11:58:49 — 사전 등록 `3e63c643f` 뒤): 18/28 · 오탐 0 · 놓침 0 · 모름 12/30 · 인용 18/28 → 불채택(문턱 미달), 반복 30/30 일치. **생각 켬은 표본에 돌리지 않음** — 로컬 모델 서버가 CPU 전용이라 지어낸 글 4편 중 3편이 180초 초과, 사람 결정 대기(`analysis/results.md`). → **생각 켬: 이 환경에서 미측정**(2026-12-10 16:08~16:18 GPU 임시 서버 `11435`, 사전 등록 그대로 — 표본 4번째 건이 180초 초과, 사람 조건대로 멈춤 · Q-on-2 안 돌림 · 임시 서버 내림 · GPU 31 MiB 원복. `analysis/measurements/thinking-on-gpu-unmeasured.txt` — Manager 감시 실수로 멈춤이 15분 늦은 것 포함).
- [ ] 3.3 HyperCLOVAX 원본 가중치 — **사용자 게이트 동의 · 런타임 승인 뒤.** 그 전에는 결과 표에 「미측정」. → **보류 확정 — 「미측정」**(사람 결정 2026-12-10: 지금은 게이트 동의를 요청하지 않음). 이 change 에서는 하지 않음.

## 4. 결과 · 리뷰 · 종결

- [ ] 4.1 결과 문서 둘: 저장소 `analysis/results.md`(익명 — 첫 줄은 proposal 머리의 문장, 칸별 판정 표 · 집계 · 판정 등급 · 한계) · 저장소 밖 원문 포함 판(표본 30건 표 · 불일치 목록 · 모델이 틀린 글의 원문) → 사람에게 파일로 전달. → 중간판 씀(생각 끔만 — `analysis/results.md` · `analysis/runs/` · 저장소 밖 원문 포함 판 `Q-off-1.with-text.md`).
- [ ] 4.2 gstack review → 처분, `review.md`(「Function Logic Map: not-applicable」 표지). 변이 원장 · 다중 적대 리뷰 `not-applicable — 생산 Go 변경 0, 판정 경로 불변`.
- [ ] 4.3 사람 판단(채택 여부 · 표본 확대 여부) 기록. 외부 리뷰 1회(archive 전) → 처분. → **사람 판단(2026-12-10): 「모델은 경보기로도 채택하지 않음」 으로 종결 · 표본 확대 없음 · 키워드 규칙을 생산에 넣는 change 는 사용자 승인 뒤 별도 번호.** 외부 리뷰는 아직.
- [ ] 4.4 종결(사용자 승인 범위): 완료 게이트 → archive(`--skip-specs`) → Story 경로 · PM sync → push.

main 병합은 archive 뒤 Manager 가 한다(직전에 「새로 시작한 작업 있나」 확인 + 병합 · push 승인을 같은 메시지에서 물음). CI 없음(워크플로는 의도적으로 꺼져 있음).
