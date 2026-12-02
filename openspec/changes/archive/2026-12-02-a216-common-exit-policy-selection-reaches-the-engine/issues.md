# a216 issues — 범위 밖 · 수용한 위험 · 후속 후보 (task 4.6)

> 출처: design §5 · §4b, review.md §1 · §2 처분, edit-surface §9.6, 구현 중 관찰. 분류는 WORKFLOW 「비례 원칙」의 넷(런타임 오류 / 개발 편의 / 감사·재현성 / 극단 edge).
> 이 change 에서 고치지 않는다 — 새 가드 · 정책은 Manager 결정 전 구현 금지(tasks 머리말).

| # | 항목 | 근거 | 분류 | 상태 |
|---|---|---|---|---|
| I1 | **훅 성공 뒤 이력 commit 실패의 창** — config 는 바뀌고 최적화 이력은 그대로. 원인은 SQLite commit 실패(디스크)와 요청 취소(탭 닫기 — `BeginTx(r.Context())`). 화면의 「다음 기동 값」이 진실이고 같은 정책을 다시 적용하면 이력이 맞춰짐. 500 문구가 그 사실을 말함 | design D2 · §4b, 시험 `TestA216CommitFailureAfterTheHookIsCommitAfterExternal` · `TestA216CommitFailureAfterTheSaveSaysTheConfigMayBeSaved` | 극단 edge | 수용 |
| I2 | **audit best-effort 와 I1 이 겹치면** config 변경 흔적이 파일 audit 에도 optimization_audit 에도 없을 수 있음(seam 의 audit 쓰기는 실패해도 오류를 안 냄 — `cmd/tossctl/exitpolicysettings.go:31-39`) | review.md §2 남은 위험, P2-5 | 감사·재현성 | 후속 후보 |
| I3 | **HTTP API `/api/v1/optimization` 의 낡은 effective** — 이력 desired 와 descriptor 대체 effective 를 그대로 냄(엔진 값 아님) | `cmd/tossctl/httpapi_reader.go:478`, review P2-7 | 감사·재현성 | 후속 후보 |
| I4 | **`installBytes` 에 fsync 없음** — 원자 rename 은 하지만 정전 내구성은 보장 안 함(기존 seam 성질) | `internal/config/adoption_io.go:131-155`, evidence §5 | 극단 edge | 후속 후보 |
| I5 | **스냅숏 `EffectiveEntry` · manifest 표시는 엔진과 무관** — 이 스냅숏에서 늘 OFF 로 보임 | evidence §3 | 개발 편의(표시 의미) | 후속 후보 |
| I6 | **`?notice=` 쿼리 렌더** — 누구나 만든 링크로 가짜 안내를 띄울 수 있음. 화면 상태(세 값 · 안내)가 진실 | review P2-9 | 감사·재현성 | 후속 후보 |
| I7 | **typed-nil `Options.Optimization`** — 최적화 DB 열기 실패 시 nil `*Store` 가 인터페이스에 들어가 nil 판정이 거짓, `Store.Read` 가 nil 수신자로 불림(`store.go:506-507`) | `cmd/tossctl/console.go:252 · 262-265 · 433`, edit-surface §9.6-4 | **런타임 오류**(DB 열기 실패 때만) | 후속 후보 — 별도 change 권고 |
| I8 | **`--config-dir` 없이 `docker exec … tossctl engine run`** 하면 이미지의 `XDG_CONFIG_HOME` 때문에 다른 config(`…/config/tossctl/config.json`)를 읽음. 콘솔이 띄우는 엔진은 같은 dir 을 받음(`engineArgs`) | `Dockerfile:23`, edit-surface §9.3 | 극단 edge(사람 조작) | 후속 후보(운영 문서) |
| I9 | **훅이 config flock 에서 오래 막히면** 같은 최적화 DB 의 다른 preview · apply 가 busy_timeout 5 초 뒤 실패(조회 GET · 엔진 · 손절 무관). **flock LOCK_EX 시한 없음 — 보유자가 멈추면 적용 요청이 끝나지 않고 SQLite 쓰기 tx 도 쥔다; WithoutCancel 은 이를 악화시키지 않음**(gstack N6, `internal/config/adoption_flock_unix.go:37`) | design §4b, `store.go:113-120` | 극단 edge | 수용 |
| I10 | **이력 값을 config 로 보내는 한 번짜리 경로 없음** — 이력 X · config Y 에서 X 를 엔진에 넣으려면 Y 적용 → X 적용 두 단계(안내 · 버튼 문구가 말함) | review r2 P1-2, design D3 | 개발 편의 | 수용(Manager 결정) |
| I11 | **훅의 trim 변이는 실제 Store 로 닿지 않음** — store 의 desired 는 `ValidateOption` 을 지난 option ID 라 공백이 들 수 없음. 읽기 쪽 trim(시험 7)은 잡힘 | `analysis/mutation/` 원장, 구현 관찰 | 극단 edge | 기록만(방어적 trim 유지) |
| I12 | **preview 의 「실제 before(config)」 가 적용 시점에 묶이지 않음** — preview 와 적용 사이에 범위 밖에서 config 를 손으로 고치거나 백업을 복원하면 운영자가 본 before→after 와 실제가 다름. 이 seam 이 유일한 생산 writer 라 범위 밖 편집 때만 생김. design D2(Load · 비교 없음)의 선택 결과 | gstack N5(적대 F3), `a216_common_policy.go` preview · 훅 | 극단 edge | 사람이 결정할 후속 후보(코드 변경 없음) |
