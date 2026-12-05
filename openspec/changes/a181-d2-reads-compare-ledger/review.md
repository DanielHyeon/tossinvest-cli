# a181 리뷰 기록

**Function Logic Map: not-applicable** — 생산 Go 함수 편집 0. 바뀌는 것은 a128 change 폴더의 오프라인 분석 스크립트
(`prereg_eval.py`, Python)와 사전등록 부록뿐이다. Python 내부 근거는 tasks 2.1 의 `ast` 열거로 남긴다.
변이 원장·다중 적대 리뷰: not-applicable(비례 원칙 — High-risk 경로·게이트 판정 변경 아님). 적대 리뷰 1 + gstack 1.

## 1. Manager freeze 리뷰 (light, 1라운드, 2026-12-05)

판정: **동결 — 구현 진행.**

확인한 것:
- 전제 재측정(2026-12-05, primary checkout 원장 마지막 행만): legacy `shadow-ledger/ledger.jsonl` 마지막 행 `at`
  2026-10-30T19:50:16Z, compare `shadow-ledger-compare/ledger.jsonl` 마지막 행 `at` 2026-12-04T06:20:04Z.
  고치지 않으면 D2(창 10-23~12-24) 판정이 10-23~10-30 표본으로만 나온다.
- 편집 기준 blob 이 base(184598fbb)와 main(56291c86b)에서 같음: `prereg_eval.py` f9bf92e57,
  사전등록 md 90c44f13b, `prereg_eval_compare.py` 458252d02, `profile_eval.py` 9971bfaf8.
- spec delta 시나리오 6개가 design 결정표와 1:1 대응.
- 사전등록 §8: 창 끝 전 `--d2` 실행은 「중간 집계 — 서술용이며 판정 아님」. 따라서 시험의 실 원장 실행은 허용하되
  문서에는 출처별 행·날짜 수만 옮긴다(tasks 3.5).

구현·리뷰에 넘기는 주의:
- N1. compare 원장의 `label` 행은 `judgment_id` 로 판단에 붙는다. a128-s3 판단만 적재할 때 initial-fields-v1 판단의
  label 이 D2 집계에 새지 않음을 시험으로 보일 것.
- N2. 겹침 판정 단위 (market, UTC 세션 날짜) 는 실제로는 legacy 끝(10-30)과 compare 시작(11-02) 사이에 겹침이 없다.
  가드는 미래 재실행·경로 오설정 방어용이다 — 시험은 합성 픽스처로.
- N3. 부록은 「데이터 경로만 변경」이다. 규칙·구간·비용·창·판정 조건 문장을 건드리면 새 사전등록이 필요하다(§0 8행).
  부록 diff 가 본문을 바꾸지 않음을 리뷰에서 확인.
- N4. D2 판정 실행(US 12-24 세션 청산 뒤) 전에 main 에 착지해야 한다.

## 2. 구현자 기록 (2026-12-05, tasks 1.1·2.1·3.1~3.5)

- **1.1 병합 미완.** `git merge origin/main`(c9f95db0c) 이 생성물·Story 목록 끝 줄에서 충돌
  (`docs/pm/generated/01-active-change-map.md`, `02-release-readiness.md`, `docs/pm/portfolio/_registry.yaml`) →
  지시대로 `git merge --abort` 후 보고. 편집 대상 blob 은 base·main 에서 같아(tasks 1.1) 2.x·3.x 는 병합과 독립.
- **2.1 AST 대조**(`analysis/ast-evidence/base-ast-enumeration.txt`, 대상 git 객체 f9bf92e57): design 주장과 일치.
  - `build_bars` L160 `For st in states.values()` · 거름은 L161 `observed_at is None` 뿐 → 넘겨받은 state 전부를 씀.
  - `d2_index` L421 `For st in states.values()` · 거름은 L422 `observed_at is None or index_pct is None` 뿐.
  - `load_ledger` L75 J2 조건 = `kind == 'judgment' and question_id == J2`(state_rev 없음), L82 라벨은 모든 `label` 행.
  - `load_states` L90-92 폴더의 `*.json` 전부. 모듈 문자열 상수에 `shadow-ledger-compare`·`state_rev` 없음 → `--d2` 는 legacy 만 읽음.
  - `evaluate_d2`·`d2_trades`·`d2_books`·`d2_index` 에 `labels` 이름 없음 → D2 집계는 라벨을 안 씀(N1 의 근거).
- **초안 대비 바뀐 것.** (1) `load_ledger(state_rev=…)` 가 라벨도 남긴 J2 행 것만 돌려줌(N1, design 표에 행 추가).
  (2) 시험을 `d2_compare_self_test` 로 다시 씀 — 함수 직접 호출 대신 `main(["--d2"])` 를 돌려, 편집 전 판에서도
  같은 시험이 「legacy 만으로 조용히 집계」 결함으로 실패하게 함(RED). 생산 편집(`d2_add_compare` 등)은 초안과 같음.
- **RED 한계.** 혼입 방지((d) 의 initial 배제)와 N1 은 편집 전 판이 compare 를 아예 안 읽어 대상 동작으로 실패할 수 없음 —
  이빨은 변이로 잼(`analysis/mutation.out.txt`: state_rev 거름·없는 행 허용·digest 거름·라벨 거름 제거 모두 CAUGHT).
- 생산 Go diff 0. 원장·state·영수증은 primary checkout 것을 저장소 밖 심링크로 읽기만 함.
