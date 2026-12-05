# a181 작업

> 비례 원칙: 오프라인 분석 스크립트 변경(주문·엔진·`internal/`·`tools/` 아님) — 변이 원장·다중 적대 리뷰 not-applicable,
> 시험 + 적대 리뷰 1 + gstack 1 이 기본. 생산 Go diff 0 이어야 함.
> 보존 커밋(2026-12-05)의 편집은 리뷰·시험 전 초안이다. 아래 RED 를 거쳐 다시 확정한다.

## 1. 착수

- [x] 1.1 `git merge origin/main`(rebase 금지). 편집 기준 3파일 blob 이 base 와 main 에서 같음을 기록
      (`prereg_eval.py` f9bf92e57 · 사전등록 md 90c44f13b · `prereg_eval_compare.py` 458252d02, 2026-12-05 Manager 실측).
      — 2026-12-05 구현자: blob 4개(+`profile_eval.py` 9971bfaf8)가 base 184598fbb 와 origin/main c9f95db0c 에서 같음을 재확인.
      병합은 충돌로 멈춤(`git merge --abort`): `docs/pm/generated/01-active-change-map.md`·`02-release-readiness.md`·
      `docs/pm/portfolio/_registry.yaml`(생성물·Story 목록 끝 줄 충돌). 지시대로 해소하지 않고 Manager 에게 보고 — 미완.
      — 2026-12-05 구현자 재시도: Manager 해소 규칙대로 병합 커밋 2b963181d(부모 ed95bdc5c · origin/main c9f95db0c).
      `_registry.yaml` 은 main 쪽 그대로 + STORY-TOS-a181 한 항목만 a180 뒤 번호 자리에, `docs/pm/generated/*` 는 표지를 버리고
      `generate_master_tracker.py` 재생성. 그 밖 충돌 0. 확인: tracker `--check` rc 0 · registry a181 1건 · FEAT-TOS-006 에 a181 유지 ·
      prereg_eval `--self-test` OK · `openspec validate --strict` valid · `origin/main...HEAD` Go diff 0 · stat 21 파일(a181 디렉터리 +
      PM 등록분 6 + a181 대상 편집 a128 `prereg_eval.py`·사전등록 md 2).
- [x] 1.2 `tasks.md`·`review.md` 추가, Manager freeze 리뷰(light, 최대 2라운드) 기록.
      → review.md 1절(2026-12-05, 1라운드 동결).

## 2. 근거 (주장 전)

- [x] 2.1 design 이 근거로 삼는 함수 내부(`build_bars`·`d2_index` 가 넘겨받은 state 전부를 씀, `load_ledger`·`load_states`
      기존 동작)를 Python `ast` 로 열거한 산출물을 `analysis/ast-evidence/` 에 남김(편집 전 = main blob f9bf92e57 기준).
      `tools/logic-map` 은 Go 전용이므로 Go FLM 은 not-applicable(생산 Go 편집 0).
      → `analysis/ast-evidence/enumerate_prereg_eval.py`(git 객체 f9bf92e57 을 읽음) · `base-ast-enumeration.txt`. design 주장과 일치(review.md 2절).

## 3. RED / GREEN

- [x] 3.1 RED: `d2_self_test` 에 시나리오를 먼저 추가하고 편집 전 스크립트(main blob)에서 실패함을 기록 —
      (a) compare 원장·state 폴더 없음 → 이유를 밝혀 종료, (b) compare 에 a128-s3 J2 행 0 → 종료,
      (c) 같은 (market, UTC 세션 날짜) 가 두 출처에 → 종료, (d) compare 는 a128-s3 행·그 digest 의 state 만 적재
      (initial-fields-v1 state 는 봉·지수에 안 섞임), (e) 출처별 행·날짜 수 한 줄 출력.
      → `d2_compare_self_test`(main --d2 를 통째로 돌림) + N1(라벨). 원문 `analysis/red.out.txt` — (a)(b)(c)(e) 와 (d) 의
      compare 날짜 줄은 대상 결함으로 실패, N1 은 TypeError(RED 불가 — 이유는 파일 끝 해석), 불변 가드는 통과.
- [x] 3.2 GREEN: 보존 커밋의 편집을 시험에 맞춰 확정. `--self-test` 통과.
- [x] 3.3 불변: 실 원장(읽기 전용)으로 `--window`·`--calibrate-x` 출력이 편집 전후 바이트 동일,
      `prereg_eval_compare.py`·`tools/a128-jev-shadow-probe/profile_eval.py` 호출이 기본값으로 기존 동작.
      → `analysis/invariance.out.txt`: 세 출력 sha256 동일, prereg_eval_compare IDENTICAL ×3, test_profile_eval 3/3 OK.
- [x] 3.4 변이: `analysis/harness/mutate_prereg_eval.py` 로 세 거절 가드 · `state_rev` 거름 · state digest 거름을
      하나씩 제거 → 각각 시험 실패. 무변이 대조 GREEN 먼저, 앵커 1회 단언, 사본은 저장소 밖.
      → `analysis/mutation.out.txt`: 변이 17개(라벨 거름 포함) 생존 0, 대조군 GREEN, 실제 파일 sha256 불변.
- [x] 3.5 실 원장 `--d2` 1회: **출처별 행·날짜 수 줄만** 기록(사전등록 §8 — 창 끝 전 실행은 중간 집계·판정 아님;
      집계 수치·판정 칸은 문서에 옮기지 않음). → `analysis/d2-source-counts.txt`.

## 4. 리뷰·종결

- [x] 4.1 별도 적대 리뷰 → 처분 기록.
      → review.md 3절(2026-12-06): M1·m1·m2·m3·n1·n2 전부 수리. RED `analysis/red2.out.txt` → GREEN `--self-test` OK →
      불변 sha256 3개 동일(`invariance.out.txt` 끝 절) → 변이 29개 생존 0(`mutation.out.txt`) → 출처 수 재생성(`d2-source-counts.txt`).
- [x] 4.2 gstack 리뷰 → 처분 기록.
      → review.md 4절(2026-12-06): G1·G2·G5·n7·n8·n9 수리, G3·G4·n6 기록, n10 변경 없음. RED `analysis/red3.out.txt` → GREEN `--self-test` OK →
      불변 sha256 3개 동일(`invariance.out.txt` 끝 절) → 변이 37개 생존 0(`mutation.out.txt`) → 출처 수 재생성(`d2-source-counts.txt`).
- [x] 4.3 Manager 독립 검증.
      → review.md 5절(2026-12-06): 통과. 미처분 한계 — 창 끝 경계 `<=`→`<` 변이 없음(12-24 픽스처 없음).
- [x] 4.4 Opus 종결: origin/main 병합 → tracker 재생성 → sdd-sync → loadavg 확인 → `make gate CHANGE=a181-d2-reads-compare-ledger`
      → gate 기록 → archive → Story/PM `--check` → `openspec validate --all` → push. **D2 판정 실행(12-24 창 끝 뒤) 전에 main 착지.**
      Manager 승인(2026-12-06): base 재고정 184598fbb → 97e9d5d85(Go 번들 0 이라 착지 기록 불가) — 귀속 실측·근거는 review.md 5절 끝.
      gate 판정은 review.md 「완료 게이트」에 기록.
