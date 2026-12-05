# a226 Tasks

> **청산 관측 루프 생존(손절 경로 인접).** 실계좌 주문 · 운영 config · 저널 · 콘솔 접근 금지. 합성 값 · 패닉 싱크 시험만.
> 사용자 「a197 결함도 별도 change로 진행해」 · 「a218도 같이 포함해서 진행해」(2026-12-05). 범위: 완료 게이트 · archive · Manager main 병합까지. **운영 배포는 별도 승인.**
> 리뷰 최대 2회, 새 가드 · 정책은 Manager 결정 전 구현 금지. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.
> **종결 함정(a225 교훈):** main 병합이 필요하면 Go 작업(리뷰 수리 포함)이 다 끝난 뒤에 하거나, 병합 전에 착지를 기록한다.

## 1. 계약과 증거

- [x] 1.1 증거(`analysis/` — AST 12 함수 · census · probe · realism, 커밋 `42f1b6116`).
- [x] 1.1b Manager OpenSpec(사용자 범위 a197 + a218).
- [x] 1.2 Story `STORY-TOS-a226`(FEAT-TOS-009) 등록, registry · FEAT, tracker 재생성. — `b5ccdc53d`(`docs/pm/portfolio/stories/STORY-TOS-a226.yaml` · registry · FEAT-TOS-009 · tracker).
- [x] 1.3 편집 표면: `externalBuyLog` · `givebackFailed` 와 호출 자리 전수(AST), 깨질 시험 목록, census 영향(a129 · a197 · a218 시험). — `b5ccdc53d`(`analysis/edit-surface.md`), a225OpsQueries 추가분 `da235aba4`.
- [x] 1.4 FLM/BTM pre-edit 번들(`externalBuyLog` · `givebackFailed` — gate ⑤). — `b5ccdc53d`(`analysis/function-logic/` 두 함수 번들 · `analysis/harness/btm-coverage-pre.json`), a225OpsQueries 번들 `6cb95ef8d`.
- [x] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`. r1: BLOCKER 0 · P1 1 · P2 3 · P3 7 → design v2. r2(최종): BLOCKER 0 · P1 0 · P2 1 · P3 3 → 문구 · 시험 모드.
- [x] 1.6 Manager freeze(2026-12-05, r2 처분 뒤 — `review.md` 끝).

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수 · 불변식 4 근거 · 회수 범위 · 롤백 · 정상 싱크 바이트 동일). — `8cc41316e`(`analysis/pre-edit.md`), a225OpsQueries 추가분 `da235aba4`.

## 3. RED → GREEN

- [x] 3.1 RED: design 시험 1~8(1 · 5 는 두 모드, 3 · 4 는 계속 패닉 싱크) — 탐침 `a226_evidence_probe_test.go` 를 정식 시험으로 뒤집고, 탐침 (e)(a090, 범위 밖)는 스위트에서 뺌. 실패 원문 `analysis/tdd/red.txt`(대조 · 회귀 시험은 이유 표시). — `ddc4494c5`(`analysis/tdd/red.txt`, 탐침 삭제 · `a226_panicking_sink_test.go`), a225 경로 RED `6cb95ef8d`(`analysis/tdd/red-a225-path.txt`).
- [x] 3.2 GREEN: `externalBuyLog` · `givebackFailed` 의 쓰기 회수(design D1 · D2 · D3), 한글 주석. — `ddc4494c5`(`a197_external_opposite_buy.go` · `a218_giveback.go` · `a226_log_write_recover.go`, `analysis/tdd/green.txt`), a225OpsQueries 수리 `f89a7085f`.
- [x] 3.3 편집 뒤 번들 재생성, 영향 패키지 시험(추이 의존 · census 포함, 무태그 · `-tags tossos_testseams`). — `c1607322b`(번들 재생성 · `analysis/verify/pkg-untagged-3.3.txt` · `pkg-tagged-3.3.txt`).

## 4. 검증

- [x] 4.1 변이 원장 M1~M7 · M5′ · M9(+ FLM 이 찾은 분기), 사본에서, 무변이 대조군 GREEN. — `47e28e1bc` · `da235aba4`(`analysis/mutation/ledger.md` — 12 변이 × 두 판, 살아남음 P2 1 · 사유 기록).
- [x] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis. — `a83733525`(`analysis/verify/lint-4.2.txt` · `strict-4.2.txt` · `check-analysis-4.2.txt` · `selected-*-4.2.txt`).
- [x] 4.3 구현 적대 리뷰 → gstack review. — 구현 적대 리뷰 r1 `7dce0171a`(`analysis/review/impl-review-r1.md`) · 수리 `5fb731eaa`; gstack `62792fd17` · `168ddbbc1`(`analysis/review/gstack-review.md`) · 수리 `0f4f9ed0d`.
- [x] 4.4 Manager 독립 검증. — `fa917f074`(`analysis/verify/manager-4.4.md`, PASS).
- [x] 4.5 `issues.md`: a090 `logUnobserved` 같은 싱크 무보호(탐침 (e) 재현) · `noteQuoteCurrency` · `logZeroFloor` · `c.Log` 넘겨받는 부품 12 자리 · 인증 기한 감시 `attestation_watch.go:356` ·
  막힌 쓰기 시한 없음(`recordExternalBuyCritical` 알림 꺼짐 줄이 취소 결정 앞) · SIGPIPE 정지(추정) · 운영 싱크 패닉 이력 미측정. — `a83733525` · `da235aba4` · `168ddbbc1`(`issues.md` 1~14).

## 5. 종결

- [x] 5.1 착지 기록 → origin/main merge(필요 시 — 위 종결 함정) → 완료 게이트 → archive → Story 경로 · PM sync → `openspec validate --all`. — 착지 `959e01cbf`(landed 0f4f9ed0d, 도구 계산) · 병합 `1dd3ad26d`(origin/main 8d49705f9, docs/ROADMAP.md 만 — Go 0) · 게이트 · archive 는 이 체크 뒤 커밋에 기록.
