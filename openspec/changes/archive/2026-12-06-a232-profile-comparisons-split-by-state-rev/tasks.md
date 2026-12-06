# a232 작업

> Normal(오프라인 도구). 생산 · 엔진 · `internal/` 편집 0. 원장 · state 쓰기 · 재빌드 · 타이머 금지.

## 1. 착수 · 근거

- [x] 1.1 `base-commit.txt` 고정, Story 등록(FEAT-TOS-006), tracker 재생성.
      근거: `base-commit.txt`(capture_change_base.py, d540d652b9e3…), `docs/pm/portfolio/stories/STORY-TOS-a232.yaml` ·
      `_registry.yaml` · `FEAT-TOS-006.yaml`, `generate_master_tracker.py --check` rc 0.
- [x] 1.2 편집 전 근거: `renderProfileComparison` FLM · BTM 번들(`tools/logic-map`, 편집 전 AST 는 `analysis/pre-design/` 와 같은지 확인),
      `profile_eval.py` 짝 · 집계 함수와 `prereg_eval.py` `load_ledger`(+ legacy 호출 자리)를 Python `ast` 로 열거한 산출물.
      proposal 의 열쇠 주장과 다르면 멈추고 보고.
      근거: `analysis/function-logic/tools-a128-jev-shadow-probe--renderprofilecomparison/`(편집 전 판, ast.json = `pre-design/` 와 cmp 동일,
      분기 35, BTM 은 `analysis/harness/flm.py coverage pre` 커버리지 실측), `analysis/ast-evidence/enumerate_a232.py` →
      `base-ast-enumeration.txt`(base blob d540d652b). 열쇠 주장 일치: G5 fmt.Sprintf 12 필드 · 함수 안 `StateRev` 0줄, P3 `key` 12 필드 ·
      `state_rev` 0, P2 legacy 호출 `main` 의 `load_ledger(LEDGER)`(state_rev · seen 없음). 차이 하나: proposal 의 G5 「39행」은 실제 **37행**(gstack 리뷰 뒤 proposal 정정)
      (AST call 좌표 37:10) — 인용 줄 번호만 다르고 열쇠 내용은 같음.
- [x] 1.3 Manager freeze 리뷰 기록(`review.md`, light, 최대 2라운드).
      근거: `review.md` §1(r1, 판정 freeze).

## 2. RED / GREEN

- [x] 2.1 RED: G5 · P3 — s3 · s5 짝이 섞인 픽스처에서 판본별 블록 · 합계 없음, 단일 판본 픽스처에서 출력 불변(편집 전 출력 고정);
      P2 — legacy 픽스처에 `a128-s5` J2 행이 있으면 종료(경로 · 값 · 수). 편집 전 실패 원문 기록.
      근거: `analysis/tdd/red.txt`(커밋 e986ed9dd). Go `TestA232ProfileComparisonSplitsByStateRev` FAIL(합계 한 줄) ·
      `TestA232SingleStateRevOutputIsUnchanged` PASS(편집 전 출력 문자열 고정), Python `test_profile_eval_state_rev` 두 판본 FAIL ·
      ERROR(KeyError by_state_rev) · 판본 하나 sha 고정 PASS, `prereg_eval --self-test` `l_legacy_unknown_state_rev_stops_every_command` FAIL(rc 0 집계).
- [x] 2.2 GREEN 최소 구현. FLM 재생성, `check_analysis.py --change a232-profile-comparisons-split-by-state-rev` rc 0.
      근거: 커밋 3dc8ad3b2 — 새 파일 `a232_state_rev_split.go`(pairedByStateRev), `renderProfileComparison` paired 누적 · 머리 · J2 줄만 편집,
      profile_eval `summarize_pairs`(하류 무편집 이동) · `by_rev`, prereg_eval `LEGACY_KNOWN_REVS` · `legacy_rev_guard` · main 두 줄.
      FLM 편집 후 판(분기 35, `harness/btm-coverage-post.json`), check_analysis rc 0(required 1 · evidence complete).
- [x] 2.3 변이(사본, 대조군 먼저): 묶음 열쇠 제거, 단일 판본 분기 제거, legacy 가드 제거 · 집합에 값 추가 → 각각 실패.
      근거: `analysis/harness/mutate.py` → `mutation.out.txt`. 대조군 go · py-pe · py-pr GREEN 뒤 변이 7(G1 · G2 · G3 · P1 · P2 · R1 · R2)
      전부 기대 문구로 CAUGHT, ERROR · SURVIVED 0, 작업 트리 대상 sha 전후 동일.
- [x] 2.4 불변(필수): 실 원장(읽기 전용) `prereg_eval.py --window in-sample` · `--calibrate-x` · `--d2` stdout sha 편집 전후 동일,
      `profile_eval.py` 와 프로브 `report` 의 실 compare 원장 출력도 편집 전후 동일(sha 만 기록, 수치 옮기지 않음).
      근거: `analysis/harness/invariance.py` → `invariance.out.txt`(base d540d652b ↔ 작업 트리 3dc8ad3b2, primary 원장 · state · 영수증 심링크).
      판정 IDENTICAL — prereg_eval `--window in-sample` · `--calibrate-x` · `--d2`, profile_eval(compare), 프로브 `report --compare`
      다섯 모두 base = new(rc 0), 입력 지문 전후 동일. 수치는 옮기지 않음(sha · 바이트 수만).
- [x] 2.5 `go test ./tools/a128-jev-shadow-probe/...`, vet, gofmt, `prereg_eval.py --self-test`, profile_eval 시험, strict validate, PM `--check`.
      근거: `analysis/verify.txt` — go test ok · vet rc 0 · gofmt 빈 목록 · `--self-test` OK · unittest 6 OK · check_analysis rc 0 ·
      strict valid · PM `--check` rc 0.
      적대 리뷰 1차 반영(review.md §2): RED `analysis/tdd/red2.txt` → GREEN, 변이 14종(G4 5 회 반복) 전부 CAUGHT · 대조군 GREEN
      (`harness/mutation.out.txt`), 실 원장 불변 다섯 출력 IDENTICAL 재확인(`harness/invariance.out.txt`), `analysis/verify.txt` 재실행.
      gstack 리뷰 반영(review.md §3): RED `analysis/tdd/red3.txt` → GREEN, 변이 18종(G4 5 회 반복) 전부 CAUGHT · 대조군 GREEN,
      불변 다섯 출력 IDENTICAL 재확인, `analysis/verify.txt` 재실행, FLM 번들 갱신(머리 줄 문구 · L50 주석).

## 3. 리뷰 · 종결

- [x] 3.1 별도 적대 리뷰 → 처분.
      근거: `review.md` §2(차단 0, F1 · G-a~G-d · N1 · N4 · N5 수정, F2 · F3 · N2 · N3 기록만).
- [x] 3.2 gstack 리뷰 → 처분.
      근거: `review.md` §3(critical 0, #2~#6 · advisory 수정, #1 기록만, #7 not-applicable).
- [x] 3.3 Manager 독립 검증.
      근거: `review.md` §4, 원문 `analysis/manager-verify/`(verify.txt · invariance.txt · check_analysis.txt).
- [x] 3.4 Opus 종결: origin/main 병합 → 착지 기록 또는 base 재고정 → tasks 체크 → tracker → sdd-infra · sdd-sync → loadavg →
      `make gate CHANGE=a232-profile-comparisons-split-by-state-rev` → 기록 → archive(spec 반영) → Story · PM → validate --all → push.
      근거: origin/main 병합은 already up to date(merge-base = base d540d652b), `--record-landing` 이 `landed-commit.txt` = 2633a1d16 기록,
      게이트 결과는 `review.md` 「완료 게이트」 · `analysis/gate/`.
