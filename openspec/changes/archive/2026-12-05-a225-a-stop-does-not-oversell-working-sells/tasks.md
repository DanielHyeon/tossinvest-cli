# a225 Tasks

> **High-risk(보호 손절 수량 — 손절 경로).** 실계좌 주문을 내는 자동 시험 금지. 합성 값만. 운영 config · 저널 · 콘솔 접근 금지(Manager 읽기 전용 측정 제외).
> 사용자 「새 change를 열어 증거를 먼저 잰다」 · 「1번으로 진행해」(2026-12-04). 범위: 완료 게이트 · archive · Manager main 병합까지. **운영 배포는 별도 승인.**
> 리뷰 최대 2회, 새 가드 · 정책은 Manager 결정 전 구현 금지. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.
> a221(미병합, `exitloop.go` `clearTheSymbol` · `record` · `ObserveOnce` 편집)과 겹침 — 늦게 착지하는 쪽이 main 병합 뒤 FLM · 변이 기준점 재정렬.

## 1. 계약과 증거

- [x] 1.1 증거 1차 · 2차(`analysis/`, 커밋 `2749405cf` · `506d638c8`), Manager 운영 측정(개수만).
- [x] 1.1b Manager OpenSpec(사용자 선택 후보 1).
- [x] 1.2 Story `STORY-TOS-a225`(FEAT-TOS-009) 등록, registry · FEAT, tracker 재생성. → `docs/pm/portfolio/stories/STORY-TOS-a225.yaml`(`06ad0d814`).
- [x] 1.3 편집 표면: 거절 갈래 · 수량 결정 자리 · 주기 끝 호출 자리(AST · CodeGraph), 경보 종류 · key 와 a091 critical 수 핀 · a090 · a163 · a197 census 영향, 깨질 시험 목록. → `analysis/edit-surface.md`(`06ad0d814`, §2 applyFloor 줄 종결 때 보탬).
- [x] 1.4 FLM/BTM pre-edit 번들(편집하는 기존 함수 전부, gate ⑤). → `analysis/function-logic/` 넷(submit · endExitOrderCycle · Context.ExitObserver `06ad0d814`, applyFloor `1c64bc1e3`).
- [x] 1.5 `openspec validate --strict`, proposal-freeze 적대 리뷰(최대 2회) — `review.md`. r1(2026-12-04): BLOCKER 0 · P1 3 · P2 7 · P3 7 → design v2 처분. r2(최종, 2026-12-04): BLOCKER 0 · P1 0 · P2 5 · P3 8 — 조건부 freeze, 문구 · 시험 · 변이로 처분(r3 없음).
- [x] 1.6 Manager freeze(2026-12-04, r2 처분 뒤 — `review.md` 끝).

## 2. Pre-Edit

- [x] 2.1 Pre-Edit 선언(편집 함수 · 불변식 4 · 6 근거 · 롤백 · 토글 무관 동작 변화 · 정상 경로 조회 0). → `analysis/pre-edit.md`(`1c64bc1e3`).

## 3. RED → GREEN

- [x] 3.1 RED: design 시험 1~14(2b · 2c 포함) — 실패 원문 `analysis/tdd/red.txt`(회귀 · 대조 시험은 이유 표시). evidence 탐침 시험(`a225_evidence_*`)은 뒤집거나 정리. → `analysis/tdd/red.txt` · `red-r1.txt` · `red-gs.txt`(`c859998ea` · `3edf89c6a` · `9f7ce8a90`).
- [x] 3.2 GREEN: 최소 구현(새 코드는 새 파일), 한글 주석. → `internal/app/engine/a225_sellable_cap.go`, `analysis/tdd/green*.txt`(`c859998ea` · `3edf89c6a` · `9f7ce8a90`).
- [x] 3.3 편집 뒤 번들 재생성, 영향 패키지 시험(추이 의존 · census 포함, 무태그 · `-tags tossos_testseams`). → 번들 `08bf2dd1e` · `ddf36301f`, `analysis/verify/pkg-*-3.3.txt` · `pkg-gs.txt`(`4ff4e9557` · `bd1585279`).
- [x] 3.4 `docs/operations.md` 공시: 확정 거절 뒤 주기 끝 매도가능 판독(시한 1.5 초 · 주기당 한 포지션 · a197 판독 주기 건너뜀 · 다음 주기 모든 포지션이 그만큼 늦을 수 있음 · 토글 없음 — 이미지 롤백 · 시한으로 끊을 수 없는 인증 토큰 획득 대기) (design D2 · D8, r1 P2-2 · r2 P3-6). → `docs/operations.md` 「확정 거절된 손절 뒤 주기 끝 매도가능 판독 (a225)」(`c859998ea` · `3edf89c6a`).

## 4. 검증

- [x] 4.1 변이 원장 M1~M24(+ FLM 이 찾은 분기). → `analysis/mutation/ledger.md`(29/29 CAUGHT · M9 동등, 리뷰 수리 R1 · R2 · G1 CAUGHT — `4ff4e9557` · `887b3c03b` · `bd1585279`).
- [x] 4.2 선택 시험 · `make lint` · `make test-seams` 해당 · strict · check_analysis. → `analysis/verify/*-4.2.txt` · `*-r1.txt` · `*-gs.txt`(check_analysis 남은 7 은 병합된 a221 함수 — 5.1 base 재고정 `5e34cf8c3` 으로 해소, 착지 기록만으로는 안 풀림).
- [x] 4.3 구현 적대 리뷰 → gstack review. → `analysis/review/impl-adversarial-r1.md`(BLOCKER 0 · P1 1 · P2 1 · P3 4) · `gstack-review.md`(P3 4), 수리 `3edf89c6a` · `650e31efc` · `9f7ce8a90`.
- [x] 4.4 Manager 독립 검증. → `analysis/verify/manager-4.4.md` PASS(`499b87a6d`).
- [x] 4.5 `issues.md`: RECONCILE 확정 하한 원장 매도 이중 차감 후보 · 앱 매도가 덮는 몫(시세 위 지정가) · 「보유 이하 · 매도가능 초과」 브로커 응답 미측정(측정 설계 evidence-r2 K, 사람 승인) · 409 · 부분 접수 응답이면 열리지 않음 · 재시작 시 기억 소실 · 낡은 낮은 값으로 덜 팖(한 주기 · ≤ 10 초 창) · 장 밖 매도가능 값 미측정 · 앱(MTS) 매도의 공식 API 매도가능 반영 근거가 운영 관찰뿐 · a207 해소 알림 문구(1.3 결과) · `exitloop.go:521` 「브로커 호출 0」 주석 낡음(r1 P3-7) · 진입 게이트 holdings 신선도 도장 · 예산 ON 시 holdings poll key 429 가 확정 하한을 미룸(r2 P3-6) · 만료 warn 운영 집계로 5.0 뒤 창 재평가(r2 P2-D). → `issues.md` 1~13(열거 전부 대조, 누락 0) + 리뷰 r1 14~17.

## 5. 종결

- [x] 5.0 **게이트(r2 P3-1): a221 archive 전에는 a225 를 archive 하지 않는다.** a221 이 막히면 MODIFIED 블록에서 a221 6판 줄과 「처음 그 포지션을 판정하는 주기」 시나리오 변경을 빼고 main 5판 위에 다시 얹는다. a221 착지 뒤 origin/main 병합: (a) spec 델타 MODIFIED 「보호 청산의 길 치우기는 엔진 귀속 주문만 다룬다」 를 main 본문과 대조 — a221 판(6판)을 바탕으로 썼으므로 a225 문장 · 7판 줄 외 차이 0 이어야 한다(다르면 main 본문에 다시 얹음). (b) a221 ADDED 「같은 관측 주기에 종결 증거가 들어온 매도 취소는 그 주기에 한 번 다시 판정된다」 의 「그 수량은 새로 읽은 보유 수량이어야 하며」 를 「판정 수량은 새로 읽은 보유 수량 — 제출 상한(확정 하한 · 매도가능 상한)은 그 뒤에 적용」 으로 MODIFIED(r1 P2-5), 같은 요구의 시나리오 「재판정은 집계를 중복하지 않는다」(브로커 조회 호출 수 같음)에 「확정 거절 뒤 주기 끝 매도가능 판독은 제외」 단서(r2 P3-4). (c) FLM · 변이 기준점 재정렬. strict. → a221 archive `openspec/changes/archive/2026-12-05-a221-stop-fires-in-the-first-cycle-below-the-line/`(origin/main `1f1a82fa0`, 병합 `f46b7d90a`), (a)(b) `analysis/verify/spec-5.0a/b-modified-vs-main.diff`, (c) `08bf2dd1e` · `ddf36301f`.
- [x] 5.1 착지 기록 → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync. → 착지 `f1e55d649`(9f7ce8a90) · 병합 `f46b7d90a`(origin/main 1f1a82fa0, 추가 병합 0) · base 재고정 `5e34cf8c3`(check_analysis rc 0, required 4).
  - Manager 승인(2026-12-05): base 재고정 `c95e5c8dc` → `1f1a82fa0` — 착지 기록 뒤에도 병합된 a221 함수 7 이 창에 남음, 자기 Go 커밋이 고친 기존 함수 4 전부 fresh 번들(근거 `review.md` 끝).
