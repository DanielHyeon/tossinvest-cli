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
