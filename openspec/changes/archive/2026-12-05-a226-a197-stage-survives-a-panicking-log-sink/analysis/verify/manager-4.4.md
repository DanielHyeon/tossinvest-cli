# a226 Manager 4.4 독립 검증 (2026-12-05)

**판정: PASS — 종결로 진행.** 대상 HEAD `0f4f9ed0d`(구현 · 리뷰 처분 전부 포함), base `c7fec3694`.

## 1. 코드 diff 직접 검토 (생산 3 파일, `git diff c7fec3694..HEAD -- ':!openspec'`)
- `externalBuyLog`: nil 판정 뒤 `defer func() { _ = recover() }()` 한 줄과 주석. 인자 조립 · 두 갈래 쓰기는 바이트 그대로. design D1 과 맞음.
- `givebackFailed`: 두 `GivebackLog.Warn` 을 `givebackWarn` 으로 바꿈. 래치 대입 순서 · 값, 반복 집계 초기화 위치(쓰기 뒤)는 그대로. design D2(함수 전체 defer 금지 · 초기화 앞당김 금지)와 맞음.
- `givebackWarn`(새 파일 13 줄): 쓰기 하나만 감싼 recover. nil 로거는 `obs.Logger.emit` 이 버림(gstack 리뷰 확인).
- `a225OpsQueries`: 활성 · archive 두 경로를 glob 하고 정확히 하나가 아니면 Fatalf — 원래보다 엄격함(완화 아님).
- 주문 경로 동작 변화(구현 리뷰 r1 P3-1)는 design 「남는 위험」 에 기록함(새 가드 없음 — 불변식 4).

## 2. 영향 패키지 시험 (Manager 실행, HEAD `0f4f9ed0d`, `go test -count=1 -timeout 60m`, GOFLAGS 없음)
목록 25 = 3.3 과 같음(`analysis/verify/pkg-untagged-3.3.txt` 머리 — 추이 의존 + census + a166 배선 census).
- 무태그: **rc 0, 25 ok** (engine 1030.0s, journal 1097.8s).
- `-tags tossos_testseams`: rc 1 — 24 ok · engine FAIL 1 건 `TestA091TheReportFitsItsShare/a_busy_connection_pool,_B7`(`observed worst 880.099456ms exceeds the 750ms share`).
  - 판정: 부하에 따른 벽시계 시험 실패이고 a226 과 무관함. 근거: a226 은 a091 경로를 건드리지 않음. 실행 시각에 a227 색인 · docker · uv 정리가 함께 돌았음(load average 9 안팎). 같은 HEAD 에서 그 시험만 혼자 다시 돌리니 rc 0(`ok … 6.072s`, `-tags tossos_testseams -run '^TestA091TheReportFitsItsShare$'`).
  - 그 밖 engine 태그 시험 FAIL 0.
- 원문: 세션 scratchpad `m44-a226-untagged.log` · `m44-a226-tagged.log`(아래 sha256).

## 3. 리뷰 · 처분
- 구현 적대 리뷰 r1: BLOCKER · P1 · P2 0, P3 3 — 처분 `7dce0171a`, 수리 `5fb731eaa`.
- gstack: BLOCKER · P1 · P2 0, P3 3 — 처분 `62792fd17` · `168ddbbc1`, 수리 `0f4f9ed0d`.
- 변이: 원장 M1 ~ M9 CAUGHT(구현자). 리뷰어 두 명이 M2 · M5′ · M7 · M9 + 추가 3 을 사본에서 재현함. Manager 는 변이를 다시 돌리지 않음.

## 4. 안 본 것
- 엔진 패키지 전체 `-race`(리뷰어는 선택 시험 `-race` rc 0).
- 전체 `go test ./...` 는 완료 게이트에서 돎.

## 원문 sha256
d35055c73891d77802a0efd09a3adfe73d59940c3bda0d960d675f99263508fb  m44-a226-untagged.log
e0740f94775428746af4ac1775ac7c17976abd1641236ec71875baf68e513e56  m44-a226-tagged.log
