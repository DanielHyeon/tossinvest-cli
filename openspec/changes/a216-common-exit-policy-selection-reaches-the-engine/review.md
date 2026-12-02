# a216 Review

## 1. Proposal-freeze 적대 리뷰 1회차 (2026-12-02, 다른 컨텍스트 Opus, HEAD `4c1453713`)

판정: FIX-THEN-FREEZE — P0 1 · P1 9 · P2 9. 전제(엔진 기동 1회 config 로드, 콘솔 apply 의 config 미도달, HTTP API 원격 apply 는 이 키 403)는 리뷰어가 현재 HEAD 로 재확인함.

### Manager 처분 (2026-12-02) — design r1

| # | 지적 | 처분 |
|---|---|---|
| P0-1 | Replayed 갈래(`store.go:766-772`, 만료·확인·CAS 앞)의 옛 결과로 config 를 쓰면 되돌린 정책이 부활 | **수용 — 설계 변경.** config 저장을 `Store.apply` 의 commit 직전 훅으로(D2). Replayed 는 훅에 닿지 않음. 시나리오·변이 추가 |
| P1-1 | 선택 표시(config)와 버튼 비활성이 한 필드라 정렬 경로가 막힘 | 수용 — 선택 표시 = config, 비활성 = 스냅숏 desired(D3), delta 에 명시 |
| P1-2 | D5 가 운영자가 고른 적 없는 빈 초기 스냅숏을 config 에 씀 | **D5 삭제로 소멸**(새 가드 불필요) |
| P1-3 | D5·D2 가 「위험 설정 before/after 확인」 위반, preview 의 before 가 실제와 다름 | D5 삭제로 (a) 소멸. (b) 수용 — preview 에 실제 before(config) 표시(D4). 체크박스 추가 안 함(사용자 「확인 문구 금지」·정본 MUST NOT) |
| P1-4 | delta 가 D3 와 모순, 정본 1512-1514 와 충돌인데 ADDED 만 | 수용 — 훅 설계로 「저장 실패 = 적용 실패」가 되어 SHALL 문장과 일치. 「정상 저장」 시나리오 MODIFIED |
| P1-5 | 거짓 effective 가 새 엔진 값 옆에 남음 | 수용 — 기존 필드 행 재사용, effective = 엔진 값(D3) |
| P1-6 | 모르는 값의 진리표 없음 | 수용 — D3 표와 시험 8 |
| P1-7 | D5 의 본 적 없는 값, D2 의 Load-비교-Save 경합 | D5 삭제 + 훅이 SQLite 쓰기 tx 안 → 직렬화·CAS 로 해소. 잠금 시점은 1.3b(나)에서 확인. 새 mutex 불필요 |
| P1-8 | 정책 변경이 a208 floor-only 를 조용히 켜고 끔 | 수용(읽기 전용 표시만, 규칙 불변) — preview·결과·카드(D4) |
| P1-9 | 실측·시험이 운영 audit 오염 | 수용 — `TOSSOS_DATA_DIR`·임시 config dir 필수, mtime 확인(§3, tasks 4.3) |
| P2-1 | 도달 불가 분기 | 수용 — 삭제 |
| P2-2 | D4 trim | 수용 — 시험 7 은 공백 든 파일을 직접 씀 |
| P2-3 | JSON 태그 고정·옛 엔진 JSON 시험 | 수용 — `common_policy`·`common_policy_known`, 시험 9 |
| P2-4 | 최적화 핸들러가 PositionPolicies 전체 사용 | 수용 — Runtime 만 가진 지역 인터페이스 |
| P2-5 | audit best-effort | issues(4.6) |
| P2-6 | 재기동 안내가 자동 재시작·배포를 말하지 않음 | 수용 — 문구(D3) |
| P2-7 | HTTP API 의 낡은 effective | issues(범위 밖) |
| P2-8 | tasks 3.1 문구·issues 담당 task 없음 | 수용 — 3.1 정정, 4.6 추가 |
| P2-9 | `?notice=` 가짜 안내 | issues. 화면 상태(D3)를 진실로 둠 |
| 미확인 | 엔진 자식 프로세스의 `--config-dir` | 1.3b(다) — 다르면 전제 붕괴, Manager 보고 |

2회차(마지막) proposal-freeze 리뷰는 1.3b 결과와 r1 문서로 받는다.

### 1.3b 보고 처분 (Manager, 2026-12-02)

전제 (다) 참 — 콘솔이 띄우는 엔진 자식은 `engineArgs(root)` 로 같은 `--config-dir` 를 받는다(`engineproc.go:291-300`, 시험 `engineproc_test.go:122`), 운영 compose 도 같은 경로. (나) 훅은 877 CAS UPDATE 로 잡힌 SQLite 쓰기 잠금 안에서 돈다(코드·SQLite 의미론 근거, 관찰 아님). (라) `validateOptimizationForm` 편집 불필요 — 번들 제거.

| # | 보고 | 처분 |
|---|---|---|
| 1 | floor-only 판정 함수가 비공개 | 새 파일의 공개 감싸개(기존 본문 무편집) |
| 2 | 훅 성공 뒤 commit 실패 문구를 고를 수단 없음 | store 가 `ErrCommitAfterExternal` 로 감싸 돌려줌 |
| 3 | `ErrExternalCommitFailed` 문구·상태 | 둘 다 500, 문구는 design D2 |
| 4 | typed-nil `*Store` 기존 결함 | 범위 밖 — issues(4.6) |
| 권고 | 동시 적용 시험은 패자 갈래까지 단언하지 말 것 | 수용 — 「하나만 성공 · Save 1 회」만 단언 |

## 2. Proposal-freeze 적대 리뷰 2회차(마지막) (2026-12-02, 다른 컨텍스트 Opus, HEAD `e25b4f0f1`)

판정: FIX-THEN-FREEZE — P0 0 · P1 3 · P2 11. 훅 위치(모든 검사·Replayed 반환 뒤, 쓰기 잠금 안), 오류 둘의 구분 가능성, 「훅 오류면 config 불변」, 옛/새 엔진·콘솔 조합, MODIFIED 헤더·본문 일치, a166 적중 0 을 리뷰어가 HEAD 코드로 확인.

### Manager 처분 (2026-12-02)

| # | 지적 | 처분 |
|---|---|---|
| P1-1 | 안내 억제 범위(세 값 vs 쌍)가 문서 간 불일치 | 수용 — spec·design 쌍 단위로 통일 |
| P1-2 | 이력 값을 config 로 보내는 한 번짜리 경로 없음 | 두 단계 수용(store 변경 없음) — 안내·버튼 라벨 2×2·spec 시나리오에 경로 명시, 5.2 보고에 포함 |
| P1-3 | 동시 적용 시험이 타이밍 의존 | 수용 — 결정적 시험 5b, 변이 추가 |
| P2-1 | ctx 취소도 commit-after 오류 | 수용 — §4b, 시험 3b 주입 방식 |
| P2-2 | seam nil 과 SHALL 충돌 | 수용 — spec 단서 한 줄 |
| P2-3 | MODIFIED 와 Replayed | 수용 — 「새로 이루어질 때」, Replayed 안내 시험 |
| P2-4 | adoption Save 노출 | 수용 — Load 전용 지역 인터페이스 |
| P2-5 | floor-only verdict·Enabled | 수용 |
| P2-6 | 미등록 ID 행 | 수용 — spec·design |
| P2-7 | 훅 불변식 고정 | 수용 |
| P2-8 | 「아래」 문구 | 수용 — 링크 |
| P2-9 | 가짜 commander 공허 | 수용 — 실제 Store |
| P2-10 | 변이·표시 추가 | 수용 |
| P2-11 | 새 가드 (a)(b) | (a) `shortcut:` 주석만, (b) 기각(YAGNI) |

남은 위험(수용·issues): audit best-effort 와 commit 실패가 겹치면 config 변경 흔적이 optimization_audit 에만 없음, HTTP API 낡은 effective, 훅의 flock 대기 중 다른 쓰기 busy.

### Freeze (Manager, 2026-12-02)

리뷰 2회 상한 도달. P0 0, P1 은 위 처분으로 문서 반영, P2 는 design §4b 로 구현 중 반영. **1단계 freeze** — 구현(2.1 Pre-Edit → 3 RED/GREEN) 착수 허가.
