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

- **1.1 병합 미완 → 해소(병합 커밋 2b963181d, tasks 1.1 재시도 기록).** `git merge origin/main`(c9f95db0c) 이 생성물·Story 목록 끝 줄에서 충돌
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

## 3. 적대 리뷰(2026-12-06) 처분

리뷰 판정: major 1 · minor 3 · nit 2. Manager 처분대로 전부 수리(M1 의 새 가드는 Manager 승인). 증거는 `analysis/` 아래.

- **M1 (major) — 수리.** 판본 이름이 바뀌면 a128-s3 0행 가드가 못 잡고 조용히 진행(재현: a128-s3 1행 + a128-s4 2행 → rc 0).
  실 compare 원장 J2 census(2026-12-06, 읽기 전용, ledger.jsonl 541449628 B): `a128-s3` 35566 · `initial-fields-v1` 35565 ·
  키 없음 0 → 「없음」도 거절. `D2_COMPARE_KNOWN_REVS = {a128-s3, initial-fields-v1}` 밖 값이 하나라도 있으면 `sys.exit`
  (문구에 낯선 값 repr 과 원장 경로). census 는 `load_ledger(…, seen=set)` 로 같은 읽기에서 모음(원장 두 번 읽기 없음; 기본값 None 은
  기존 동작). docstring·design 결정표 4행 근거를 실제 막는 범위로 고침(0행 = 처음부터 0행, 집합 = 이름 변경). spec 요구 본문에 조건 추가 +
  시나리오 「compare 에 알 수 없는 입력 판본이 있다」. 증거: `analysis/red2.out.txt`(f_unknown_state_rev·f_missing_state_rev RED),
  `analysis/mutation.out.txt`(집합 가드 변이 6개 CAUGHT).
- **m1 (minor) — 수리.** 출처 줄을 시장별로: `J2 N건 · KR 시장-날짜 a개(마지막 …) / US 시장-날짜 b개(마지막 …)`(legacy 도 같은 꼴,
  KR·US 는 0 이어도 표시). `analysis/d2-source-counts.txt` 를 새 판(blob 1e43895a2)으로 실 원장에서 다시 만듦 — 출처 줄만.
  새 줄이 드러낸 것: compare a128-s3 의 US 시장-날짜는 5개, 마지막 2026-11-06(KR 은 23개, 마지막 2026-12-04).
  원인 기록은 a128 `tasks.md` 363행 「(US 타이머 disabled, 중지 시점 미확인)」 — 원인 조사는 이 change 범위 밖.
  **판정 전 사람이 알아야 할 사실(gstack G4)**: D2 US 칸 표본은 legacy 10-23~10-30 + compare 11-02~11-06 뿐이다(US 시장-날짜 legacy 5 + compare 5).
- **m2 (minor) — 수리.** `d2_add_compare` docstring 을 spec 범위(없음·알 수 없는 판본·0행·겹침)로 줄이고, state 미적재·읽기 실패는
  종료하지 않고 세어 출력한다고 적음. 동작 변경 없음.
- **m3 (minor) — 수리.** 부록 A 머리를 「초안 2026-11-09 — 결정 기록은 저장소에서 확인 못 함 · 2026-12-05 사용자가 이 change 진행을 승인 ·
  이 부록을 더한 커밋 시각이 고정 시각」으로. 부록 안 3항에 새 멈춤 조건·시장별 출처 줄을 반영. 부록 밖 본문 변경 0
  (`git diff origin/main -- <사전등록>` 의 `-` 줄 0).
- **n1 (nit) — 수리.** e 시나리오에 창 밖 J2 행(X 12-28)·KR 둘째 날짜(K2 11-04)·US 행(U1 11-05)을 넣고 출처 줄 전체(「(마지막 …)」 포함)를
  단언. 원장 자리에 폴더 / state 자리에 파일 시나리오 추가. 기본 compare 픽스처에서 state_rev 없는 행(M)을 빼고(이제 거절 대상)
  `f_missing_state_rev` 로 옮김 — 로더 거름(`state_rev 없는 행 허용` 변이)은 거기서 `load_ledger` 직접 단언으로 잼.
  리뷰 생존 변이 셋(`inside = list(js)`, `max`→`min`, `isfile`→`exists`) 모두 CAUGHT. 변이 29개(이전 17 + 새 12) 생존 0,
  무변이 대조 GREEN, 앵커 1회 단언, 사본 `/tmp/claude-1000/a181-mut2/`.
- **n2 (nit) — 수리.** design 위험 절에 compare `states/` 의 판단 없는 state 149개 한 줄.

불변 재확인(`analysis/invariance.out.txt` 끝 절): 수리 판에서 `--window in-sample`·`--window out-of-sample`·`--calibrate-x` stdout sha256 이
편집 전 값과 같음, `test_profile_eval` 3/3 OK. 생산 Go diff 0.

## 4. gstack 리뷰(2026-12-06) 처분

Manager 처분대로 수리·기록. 증거는 `analysis/` 아래. 생산 Go diff 0.

- **G1 — 수리.** 판본 집합 가드(census)와 겹침 가드를 D2 창 안 행(UTC 세션 날짜 `D2_START`~`D2_END`)으로 한정. 창 끝 뒤 프로브 행이
  판본을 늘리거나 날짜가 겹쳐도 「창 끝 뒤 한 번 판정」이 멈추지 않음. 창 판정은 `d2_add_compare` 안 `in_d2`(d2_trades 와 같은 정의)
  하나를 census·겹침·출처 줄이 같이 씀. `load_ledger(seen=…)` 는 이제 J2 행마다 `{at, state_rev}` 를 담는 목록(기본값 None 은 그대로).
  종료 문구: 「D2 compare 원장의 D2 창(2026-10-23~2026-12-24) 안 J2 에 알 수 없는 state_rev … — 창 안 입력 판본이 바뀐 것이므로 부록 A 부터 고칠 것」,
  겹침 문구에 「D2 창 안에서」. spec 요구 본문(254자·294자 — 500자 아래)·시나리오 둘을 「창 안」으로, 새 시나리오 「창 끝 뒤 행은 판정을 멈추지 않는다」,
  부록 A 3항 맞춤. 시험: `g1_outside_window_odd_rev_does_not_stop`(창 끝 뒤 a128-s4·없는 state_rev → rc 0),
  `g1_outside_window_overlap_does_not_stop`(창 끝 뒤 (KR, 12-28) 겹침 → rc 0); 창 안 대응(`f_unknown_state_rev`·`f_missing_state_rev`·`c_overlap`)은 종료 유지.
- **G2 — 수리.** 출처 줄 `미적재` = digest 수 − 적재 수 − 읽기 실패(이중 계산 제거), 문구 「compare 잘린 마지막 줄」. 새 시나리오
  `g2_source_line_counts_holes`(깨진 state 1·없는 state 1·잘린 마지막 줄 1) → 「compare state 4개(미적재 1, 읽기 실패 1), compare 잘린 마지막 줄 1」 단언.
  상수 0 변이 셋·이중 계산 되돌림 변이 모두 CAUGHT.
- **G3 — 기록.** design 위험 절과 부록 A 「데이터 경로 사실」: compare a128-s3 KR 10:00 회차 종목 수 2026-11-13 부터 30(사전등록 2절 「보통 30종목」) → 45
  (a128 `review.md` 49행 `--pool 45` · 7,920 → 11,880, 88~90행 「KR 은 11-13 부터 풀 45」). 코드는 규칙대로, 모집단 크기가 창 중간에 바뀜을 판정 해석에서 알아야 함.
  (Manager 지시의 `review.md:88` 은 이 worktree 에서 발견 항목이 88행에서 시작해 「풀 45」 문구는 90행.)
- **G4 — 기록.** 3절 m1 의 US 정지 줄에 a128 `tasks.md` 363행 인용과 「D2 US 칸 표본 = legacy 10-23~10-30 + compare 11-02~11-06 뿐」을 판정 전 사실로 명시.
- **G5 — 수리.** 부록 A 머리의 고정 시각을 「a181 이 main 에 착지한 병합 커밋 시각(그 전의 브랜치 수정 이력은 git log 로 남음)」으로. 부록 밖 본문 `-` 줄 0
  (`git diff $(git merge-base HEAD origin/main) -- <사전등록>` 의 `^-[^-]` 0, 변경 hunk 는 `@@ -133,3 +133,28 @@` 하나 — 부록 자리).
- **n6 — 기록.** design 위험 절: 겹침 가드는 판단 행 날짜만 보고 legacy state 폴더는 통째로 합쳐짐 — 고아 state 가 창 안 compare 날짜에 있으면 `d2_index` 가 고를 수 있음.
  2026-12-06 읽기 전용 재측정: legacy state 23550개, 최대 `observed_at` 2026-10-30T18:50:00Z, 판단 행이 안 가리키는 state 0 → 현재 영향 없음.
- **n7 — 수리.** 판본 가드가 `isinstance(str)` 검사 뒤 집합 포함을 보고, 낯선 값은 `repr` 로 모음 → list 같은 해시 불가 `state_rev` 도 경로·값 문구로 종료.
  시험 `n7_unhashable_state_rev`(편집 전 `TypeError: unhashable type: 'list'`). 변이 「str 검사 제거」 CAUGHT.
- **n8 — 수리.** `analysis/harness/mutate_prereg_eval.py` 의 `ROOT` 를 `git rev-parse --show-toplevel` 유도로(`ast-evidence/enumerate_prereg_eval.py` 방식).
  이번 변이 실행이 그 판으로 돎(대상 경로 해석·실제 파일 sha256 불변 단언 통과). archive 로 폴더 깊이가 바뀌어도 대상 경로는 저장소 루트 기준.
- **n9 — 수리.** Story yaml acceptance 에 창 안 알 수 없는 판본 종료·창 밖 행 비종료·시장별 출처 줄 반영, tasks 1.2 체크(이 문서 1절이 freeze 리뷰 기록),
  2절 「1.1 병합 미완」 뒤에 해소(2b963181d) 표기.
- **n10 — 변경 없음.** 성능(실 `--d2` 19.85 s · maxrss 2085244 KB, compare 원장 541449628 B 를 한 번 읽음)과 advisory 라벨 거름 지적은 처분대로 그대로 둠.

증거:
- RED `analysis/red3.out.txt`(HEAD 76adefb34 생산 코드 + 새 시험: g1 둘·g2·n7·e 문구 실패, rc 1).
- GREEN `python3 -I -B prereg_eval.py --self-test` → `Self-test OK` rc 0(판 blob 1bbdc6a0e).
- 불변 `analysis/invariance.out.txt` 끝 절: `--window in-sample` a4271a80…·`out-of-sample` 390bc3fa…·`--calibrate-x` 5f93e1ca… 편집 전과 같음, `test_profile_eval` 3/3 OK.
- 변이 `analysis/mutation.out.txt`: 37개 생존 0, 무변이 대조 GREEN, 사본 `/tmp/claude-1000/a181-mut3/`. 넣지 않은 후보 3(동등 2 · 창 끝 경계 `<=`→`<` 는 12-24 픽스처가 없어 생략 1 — 파일 머리에 사유).
- 출처 수 `analysis/d2-source-counts.txt`: 실 원장 `--d2` 1회 rc 0, 출처 줄만(수치는 앞 판과 같음 — 문구만 「compare 잘린 마지막 줄」).

## 5. Manager 독립 검증(2026-12-06, tasks 4.3)

판정: **통과 — 종결 진행.**

- worktree clean, HEAD = `origin/feat/a181-d2-compare-ledger` = `f59d7cf6a`.
- `python3 -I -B prereg_eval.py --self-test` → `Self-test OK` rc 0.
- 사전등록 md `git diff origin/main...HEAD` 의 `-` 줄(`^-[^-]`) 0 — 부록 추가뿐.
- Go diff 0(`git diff --name-only origin/main...HEAD -- '*.go'` 0줄).
- a181 change 디렉터리 밖 변경은 a128 의 `prereg_eval.py`·사전등록 md(대상 편집)와 `docs/pm/`(registry·Feature·Story·generated)뿐.
- `openspec validate a181-d2-reads-compare-ledger --strict` → valid. `generate_master_tracker.py --check` rc 0(tracker current).
- 변이 37개 생존 0(`analysis/mutation.out.txt` 끝 줄, 실제 파일 sha256 불변).

미처분 한계(기록): 창 끝 경계 `<=`→`<` 변이는 12-24 픽스처가 없어 넣지 않았다(`analysis/mutation.out.txt` 머리에 사유).
창 끝 당일 행의 포함 여부는 시험으로 고정되지 않았다.

**Manager 승인 — base 재고정 `184598fbb` → `97e9d5d85`(2026-12-06, WORKFLOW 「사람 승인 base 재고정」 2, a225·a227 선례와 같은 Manager 승인)**:
a181 은 Go 증거 번들(`revision: current`)이 0 이라 착지를 기록할 수 없다(도구: 「no `revision: current` evidence pins a landing for this change」).
그래서 origin/main 병합 `be00bb05b` 뒤 ⑤ 창 `184598fbb..워킹트리` 에 base 뒤 착지한 커밋 896 의 기존 함수가 들어와
`check_analysis.py --change a181-d2-reads-compare-ledger` 이 required 146 · rc 1 (judged at HEAD `be00bb05b529`). 전부 형제 change 착지 몫이다.
귀속 실측(1, 종결 에이전트, 2026-12-06):
- `git diff --name-only 97e9d5d85c8a40a98063843151aa6b7d455e4247 HEAD -- '*.go'` → 0줄(새 base 와 HEAD 사이 Go 차이 없음).
- `git log --no-merges 97e9d5d85..HEAD -- '*.go'` → 0(브랜치 고유 비병합 커밋 13 중 Go 를 고친 것 0).
- 옛 base 이후 a181 디렉터리를 만진 비병합 커밋 12(`0cbbbf3ca`…`1c6cbc908`) 각각의 `.go` 변경 0 — 자기 Go 커밋 0.
승인: base 를 `97e9d5d85c8a40a98063843151aa6b7d455e4247`(병합한 origin/main)로 재고정, `base-commit.txt` 단독 커밋. 새 base 에서 required 0 은 커밋 뒤 도구로 확인한다.

## 완료 게이트 (2026-12-06, Manager 승인 종결 gate)

- `make gate CHANGE=a181-d2-reads-compare-ledger` r1 — HEAD `946e7c674`(origin/main `97e9d5d85` 병합 `be00bb05b` · base 재고정 `4d0258654` 뒤), 시작 전 loadavg 3.71(nproc 20).
  **rc 0, `GATE PASS: a181-d2-reads-compare-ledger`**, 11/11 OK, `--- FAIL` 0, 재실행 없음.
- ⑤ 원문: `base 97e9d5d85c8a → working tree (no landed-commit.txt in HEAD) required 0 function(s) — judged at HEAD 946e7c674d58` · `evidence complete or diff-proven exempt`.
- ⑦ · ⑧ 의 `internal/filldetect`: `ok … 12.702s` · `ok … 12.788s`.
- ⑪ (가) `a181-d2-reads-compare-ledger strict valid` · (나) 저장소 전체 오류 0. advisory(판정 아님): `저장소 전체 strict 5 passed, 48 failed (53 items)`.
- 원문: `analysis/gate/gate-r1.log`(sha256 `8873998b…9b68c0da3`) · `gate-r1.rc` · `gate-r1.meta` · `sdd-sync.log`.
