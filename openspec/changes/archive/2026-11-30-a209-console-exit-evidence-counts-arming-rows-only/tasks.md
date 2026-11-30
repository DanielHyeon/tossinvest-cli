# a209 tasks

> 사용자 목표: 콘솔 주문 화면이 체결 · 거절 · 취소로 끝난 청산 주문을 `ambiguous_exit_evidence` 로 보이지 않게 함(사용자 착수 승인 2026-11-28).
> 위험 등급 Normal(표시 리더). 비례 원칙 — 변이 원장 · 다중 적대 리뷰 not-applicable, 경량 gstack 리뷰 최대 2회.

## 1. 계약 · 증거

- [x] 1.1 기억 회고: ai-memory(세션 기록뿐 — 결정 페이지 0) · Hindsight `tossos-dev-episodes`(직접 선례 0)
- [x] 1.2 Story `STORY-TOS-a209` → FEAT-TOS-004, proposal · design · operator-console spec 델타, `openspec validate --strict`
- [x] 1.3 CodeGraph 1.6.0: `codegraph callers BrokerOrderExitLinks`(생산 호출자 `internal/console/orders.go:716` 하나 · 나머지 시험) ·
      `codegraph affected internal/journal/account_views.go --filter '*_test.go'`(1,267 — journal 패키지 전체가 퍼짐, 심볼 단위 callers 로 좁힘) ·
      a166 census `shapes.json` 에 account_views.go 없음(rg 0)
- [x] 1.4 운영 저널 읽기 전용(`mode=ro`) 행 수 집계 — design F7
- [x] 1.5 `base-commit.txt` = baeddfe31 고정, 편집 전 AST(`analysis/ast-evidence/`)
- [x] 1.6 다른 리더 셋 읽기 전용 점검 — design §4(결함 없음)

## 2. 구현

- [x] 2.1 RED: `a209_exit_links_hook_rows_test.go` 세 시험(`analysis/tdd/red-journal.txt` — FILLED · REFUSED · CANCELLED 가 `ambiguous_exit_evidence` 로 실패, 무장 둘은 통과)
- [x] 2.2 GREEN: `ReadOnly.BrokerOrderExitLinks` 서브쿼리 둘에 `a207HookActions` 제외(`analysis/tdd/green-journal.txt`)
- [x] 2.3 FLM 번들 `ReadOnly.BrokerOrderExitLinks`(revision current) · `check_analysis.py`
- [x] 2.4 선택 시험 `go test ./internal/journal/ ./internal/console/ -count=1` · `make lint` — review.md 「시험 기록」
- [x] 2.5 경량 gstack 리뷰 r1(review.md — testing 1 수리, 적대 5 중 코드 결함 0, 2회차 불필요)

## 3. 사람 승인 뒤(이 change 밖에서 사람이 시작)

- [x] 3.1 main 병합 · `make image CHANGE=a209-console-exit-evidence-counts-arming-rows-only` · 콘솔 교체
  - 결과(2026-11-29 종결 1단계 기록): 착지 `0a56034fb` 는 main(`7a315e301`)의 조상(`git merge-base --is-ancestor` rc 0).
    2026-11-28 저녁 `tossos:a209-console-exit-evidence-counts-arming-rows-only-8db0463b7` 로 교체, 롤백 핀 `a207-baeddfe31`(Manager 확인).
    `docker ps`/`docker inspect` 읽기 재확인(2026-11-29): `tossos-tossos-1` · `tossos-httpapi-1` 둘 다 image `0c4c813eb033`
    = 위 a209 태그, 기동 `tossos-tossos-1` 2026-11-28T11:18:09Z · `tossos-httpapi-1` 11:17:55Z.
- [x] 3.2 화면 확인(규칙 13): 콘솔 `/orders` 를 브라우저로 띄워 체결된 청산 주문이 `ambiguous_exit_evidence` 가 아니고 근거를 보이는지,
      콘솔 에러 · 실패 요청 0 인지 확인. 주문 · 토글 · 승인 버튼은 누르지 않음
  - 결과(2026-11-29 검증 에이전트, headless Chrome — gstack Playwright 1.58.2, https://127.0.0.1:37085, 클릭 0):
    `/orders`(104 행) · `/orders?side=SELL&state=closed`(42 행 = 엔진 체결 매도 28 + 엔진 취소 매도 1(근거 연결, 모호 아님) + 엔진 외 매도 13
    (체결 10 · 취소 3); 28 은 이 SELL · closed 페이지에서 센 값). 판정 1 통과 — 엔진 체결 매도 28 건 모두 근거 연결 · 「평가 완료」 ·
    경고 사유 줄 0, `ambiguous_exit_evidence` DOM 출현 0, 해당 한글 문구 0, 근거 없는 매도 13 건은 모두 발주 주체 「그 밖」.
    스크립트 · 집계 요약: `analysis/screen/`.
    판정 2 통과 — console.error/pageerror 0, 실패 요청 0. 한계는 review.md 「종결 기록」(목록 104 건 잘림 — 원장 체결 청산 134 건 중 28 건만 봄,
    압축 무장 행에 연결된 체결 주문 0 건이라 열린 질문 1 문구는 화면 판정 불가, 페이지당 약 3 초만 에러 수집).
- [x] 3.3 design §5 열린 질문 1 · 2 결정(2 는 a207 archive 전에)
  - 사용자 결정(2026-11-29 「1·1·1」): 질문 1 = 기본안(바꾸지 않음), 질문 2 = (가). (가)의 a207 델타 정정은 이미 `7fa7718a5`(2026-11-28)에 들어가
    있음 — 현재 문장 · Scenario 를 `ReadOnly.BrokerOrderExitLinks` 와 시험으로 대조해 그대로 둠(design §5 「결정」).
- [x] 3.4 `make gate CHANGE=a209-console-exit-evidence-counts-arming-rows-only` → archive
  - 사용자 「a207·a209 게이트 승인」(2026-11-29). 착지 `0a56034fb`(기존 `landed-commit.txt` — `check_analysis` required 1 evidence complete, 재기록 불필요)
    → `git merge origin/main` 불필요(origin/main = 브랜치 base `7a315e301`, rebase 아님) → a207 archive(`7cdaa0f96`) 뒤 이 체크 · tracker 재생성 → sdd-sync → gate → archive.
    gate 결과는 `review.md` 「완료 게이트」.
