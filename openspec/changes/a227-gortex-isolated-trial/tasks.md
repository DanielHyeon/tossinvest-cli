# a227 Tasks

> 도구 시험(생산 diff 0, High-risk 아님 — 비례 원칙). 사용자 「1번 승인 Gortex」(2026-12-05): v0.64.12 다운로드 · 격리 설치 · 측정, 서명은 체크섬 두 출처만.
> 범위: 측정 보고까지 + 완료 게이트 · archive · Manager main 병합. 채택(WORKFLOW · spec · `.mcp.json`)은 별도 change. 실주문 · 운영 config · 저널 접근 0.
> 멈춤 조건(design D1)에 걸리면 되돌리고 Manager 에 보고. 로그는 worktree 밖(`/home/daniel/a227-gortex/log`).

## 1. 계약과 증거

- [x] 1.1 증거(`analysis/evidence.md`, 설치 0).
- [x] 1.1b Manager OpenSpec(proposal · design · tasks, `skip_specs: true` — 생산 diff 0 · 계약 변경 0).
- [x] 1.2 Story `STORY-TOS-a227`(FEAT-TOS-001, 도구 선례 a202 · a212) 등록, tracker 재생성 + `--check`. (2026-12-05 확인 — 구현 리뷰 r1 F5: `docs/pm/portfolio/stories/STORY-TOS-a227.yaml` 있음 · `_registry.yaml:247` · `FEAT-TOS-001.yaml` stories 목록 · 커밋 d2a217252, `generate_master_tracker.py --check` rc 0.)
- [x] 1.3 Manager freeze — r1: BLOCKER 1 · P1 2 · P2 5 · P3 7 → design v2. r2(최종): BLOCKER 0 · P1 1 · P2 6 · P3 7 → design v3(V1 ~ V7). freeze 2026-12-05.

## 2. 격리 설치

- [x] 2.1 사전 측정(증거 3-0) → `analysis/install/pre.txt`.
- [x] 2.2 다운로드 · 체크섬 두 출처 대조 · `tar -t` 확인 · 설치(증거 3-1, cosign 없음 — 「서명 검증 안 함」 기록).
- [x] 2.3 측정 사본(design D1 `git archive`), 래퍼 · config(design D1 · D2 — 증거 3-3 · 3-4 초안 대체), 래퍼 안 `go list -deps -test -export ./...`(GOCACHE 예열).
- [x] 2.4 격리 · 도구 단언(design D2 전 항목) → `analysis/install/smoke.txt`. 하나라도 실패하면 멈춤.
- [x] 2.5 사후 점검(증거 3-6 전 항목) → `analysis/install/post.txt`. 멈춤 조건 판정.

## 3. 정답 세트와 측정

- [x] 3.1 하네스(`analysis/_harness/`, 표준 라이브러리만) — 정답 호출자 · 피호출자 · 구현, 두 구성, 자기 시험(작은 고정물로 각 범주 1건 이상).
- [x] 3.2 표본(design D4) 확정 · 커밋.
- [x] 3.3 Gortex 색인 2 모드(typecheck · callgraph) 질의 + 비용 측정.
- [x] 3.4 CodeGraph 1.6.7 질의(a227 worktree 색인, `make sdd-sync` 뒤 HEAD 일치 확인).
- [x] 3.5 지표(design D6) · 범주별 손 확인 → `analysis/measure/`. 측정 뒤 사후 점검 한 번 더.

## 4. 보고와 검증

- [x] 4.1 `analysis/report.md`: D7 사전 등록 기준 판정, 수치(판 · SHA 표시), 위험, 사용자 결정 선택지.
- [x] 4.2 구현 적대 리뷰 → gstack review → Manager 독립 검증(수치 표본 재계산). — 구현 리뷰 r1(`review/impl-review-r1.md`) · gstack(`review/gstack-v3.md`, 처분 완료) · Manager v3 독립 재계산(`verify/manager-v3.md` · `verify/recompute_v3.py`, 2026-12-05: Gortex 256/1/31 · calls 만 256/1/0 · CodeGraph 253/4/0 — metrics.json 과 일치).
- [x] 4.3 변이 원장 · 다중 적대 리뷰: `not-applicable — 생산 diff 0 · 도구 시험(비례 원칙)`. 하네스 자기 시험은 3.1 로 갈음.

## 5. 종결

- [x] 5.1 착지 기록(필요 시) → 완료 게이트 → archive(`--skip-specs`) → Story 경로 · PM sync → `openspec validate --all` → push. Manager main 병합. — 착지 기록 불가(번들 0) · 병합 `154d220e5`(origin/main c8d5f7908, 충돌 3 = PM registry · generated 2) · base 재고정 `60bdc938b`(승인 `a16c522dd`) · ⑤ required 0 · rc 0 · 게이트 · archive 는 이 체크 뒤 커밋에 기록.
  - 2026-12-05 Manager 승인 base 재고정 `8d49705f9` → `c8d5f7908`(WORKFLOW 「사람 승인 base 재고정」): 착지 기록 불가(`revision: current` 번들 0) · 병합 `154d220e5` 뒤 ⑤ required 3(a226 착지 몫 externalBuyLog · givebackFailed · a225OpsQueries) rc 1. 귀속 실측(종결 에이전트 · Manager 독립): 자기 Go 커밋 2 는 `_harness/` 새 파일뿐, 디렉터리 밖 `.go` 0 — 근거 `review.md` 「Manager 승인 — base 재고정」.
- [x] 5.2 `/home/daniel/a227-gortex` 처분은 사용자 결정 뒤(채택이면 유지, 아니면 삭제 — 삭제는 승인 뒤). — 2026-12-05 사용자 「1번으로 진행해, 디렉터리 삭제도 승인」(CGC 무대체 은퇴): 삭제함(rc 0, 4.1 GB). 재계산 입력이 사라져 재현 불가 — `report.md` 「사용자 결정 … CGC 무대체 은퇴」.

## 6. v4 — CGC 기준선(사용자 「1번으로 진행해」 2026-12-05, cgc 실행 승인 포함; design D8 ~ D11)

- [x] 6.1 Manager OpenSpec v4(design D8 ~ D11 · tasks 6) → freeze 리뷰(≤ 2 라운드, 브리프에 「사용자 원문 질문과 판정 기준이 맞는가」). r1: BLOCKER 1 · P1 3 · P2 5 · P3 7 → design v5(W1 ~ W9). r2(최종): BLOCKER 0 · P1 3 · P2 6 · P3 10 → design v6(X1 ~ X10), Manager freeze 2026-12-05.
- [x] 6.1b 하네스 선행(W5 · X5 · X6): `no_answer_range` 범주 · 떼기 실패 → norm_fail · 비 Go 호출자 · 민감도(`precision_not_in_package_as_fp` · EXTRACTED 만) + `test_metrics.py` 보강 + v3 수치 불변 재확인, `plan-cgc.md`(W3 · X3 집합 정의 · 양성 대조 엣지 3 · r2 예측) 커밋 — CGC 첫 질의 전.
- [x] 6.2 공유 영역 메타데이터 · cgc 프로세스 사전 점검(W7 · X7 pgrep 양성 대조 포함, 내용 열기 0) + 문법 캐시 사본(W1 · X1 install -m 700/600, 원본 · 사본 sha256 · stat) → `analysis/install/cgc-pre.txt`.
- [x] 6.3 CGC 측정 사본 · 래퍼(W7 python `--symlink`) · env(W4 · `CGC_RUNTIME_DB_PATH` · 방어 env · 빈 cwd) · 격리 구조 단언(W7) · 오프라인 `get_language('go')` + 캐시 700(X1) → `analysis/install/cgc-smoke.txt`. 하나라도 실패하면 멈춤.
- [x] 6.4 CGC 색인(D9, `/usr/bin/time -v`, X9) · 완료 판정(X3) · DB 단언(X4) → `analysis/measure/cgc-index.txt`.
- ⚠ 6.4 결과(2026-12-05): `cgc index` rc 139(SIGSEGV, `_kuzu…so`) 1:03:29 · 최대 RSS 16.0 GB, 요약표 없음, 같은 DB 를 1 GiB read_only 로 열면 Buffer manager exception → 「완료」 아님. 미완료(환경)인지 · X9 재색인 대상인지는 Manager 결정 대기. 6.5 · 6.7 보류(`analysis/measure/cgc-index.txt`). 6.6 은 1 차 사후 점검. → Y1(6.4b, 2/2 크래시) · Y2(6.4c, 기본 풀 완료)로 처리됨.
- [x] 6.4b Manager 결정 Y1: 같은 설정 재현 색인 1 회(`$ISO/cgc/db2`) → `analysis/measure/cgc-index2.txt`. 재현 시 축 A 「측정 불가」 + 관측 문구, 아니면 6.5 진행.
- [x] 6.4c Manager 결정 Y2: `CGC_EMBEDDED_BUFFER_POOL_MB` 미설정(cgc 기본, 시작 계산값 4,294,967,296 B) · `$ISO/cgc/db3` 색인 1 회, 0 초부터 메모리 감시 · 래퍼 안 env 덤프 → `analysis/measure/cgc-index3.txt`. rc 0 완료(2:18:38 · 최대 RSS 26,698,936 kB).
- [x] 6.5 `query_cgc.py` 질의 → `analysis/measure/cgc.jsonl`, 지표(D10)에 CGC 열 추가 · 범주별 손 확인 → `analysis/measure/`. (Y2 index3 DB 로 실행 — 질의 80 · 읽기 버퍼 1 GiB, 판정 칸 CGC TP 233 · FP 10 · FN 24 · 정밀도 0.9588477366255144, 축 A 「혼재」. index1 · index2 의 「not-applicable — 2/2 크래시」 는 Y2 로 대체됨.)
- [x] 6.6 공유 DB · cgc 프로세스 사후 점검 + V6 쓸기 → `analysis/install/cgc-post.txt`.
- [x] 6.7 `analysis/report.md` v4 절: 머리 한 줄(X2) · 축 A 판정(X2 표) · 민감도(X5) · CodeGraph 미탐 4 중 찾은 수 · 판 표기(W8) · 수치(판 · SHA) · 사용자 결정 선택지.
- [x] 6.8 구현 적대 리뷰(v4 범위 + r1 P3 7 처분) → gstack review → Manager 독립 검증(CGC 수치 표본 재계산). — `review/impl-review-v4-r1.md` · `review/gstack-v4.md`(처분 631dd7090 · 0fd0b7006 · 53aa2792e · 4b6273f6a) · `verify/manager-v4.md`.
