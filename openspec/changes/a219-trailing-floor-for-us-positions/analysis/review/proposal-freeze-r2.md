# a219 proposal-freeze 적대 리뷰 — 2회차(마지막)

대상: `/home/daniel/tossos-work/a219` HEAD `0a1f4d5f8`(38810998e 뒤 문서 커밋 1). 작업 트리 무편집.
읽은 것: proposal · design · specs(exit-policy · common-exit-policy) · tasks · review · analysis/review/proposal-freeze-r1.md · analysis/edit-surface.md ·
check-analysis-1.4.txt, 코드 a218_trailing_floor.go · a218_giveback.go · exitloop.go(ObserveOnce 515-594 · judge 1034-1081 · breakEven 1090-1100 ·
alertRefused 1950-1974) · exitwiring.go 355-370 · exitpolicy ScaledPrice/parseRat · a218 시험(internal_test 1-131, a218_trailing_floor_test.go 70-92) ·
exitloop_test.go `(h *exitHarness).entry` · main spec exit-policy L1194-1250 · common-exit-policy L40-60.

실험: 스크래치 사본(`scratchpad/r2arch`, git 아님)에서 `openspec validate --strict` → valid, `openspec archive --yes` →
「common-exit-policy ~1 · exit-policy ~2 → 1 renamed」 적용, 적용 전후 diff 가 의도대로(아래 4). Go 실행 실험 없음.

## r1 처분 확인

| r1 | 확인 |
|---|---|
| P2-1 | 확인함 — D2 가 (다) 변형(US 만 `o.breakEven(m)`, KR 미계산)으로 고정. 값 동등 근거(입력 Market · Quantity · EntryPrice, `g.states` 와 judge 의 `state` 는 같은 슬라이스 원소의 값 사본, D4 울타리 사본은 Baseline 만 다름 — exitloop.go:582-584, a218_trailing_floor.go:60-62) 성립. 호출 인자 변경 2곳(L125 · L128) 실측과 일치. |
| P2-2 | 문서 · spec 문장은 고침. **배포 전 확인 단계는 tasks 에 없음 → 아래 P2-2** |
| P2-3 | D4 에 반영 |
| P3-1~9 | 반영. 단 시험 11 · 12 가 tasks 3.1 에서 빠짐(아래 P2-1) |

---

## P2-1 tasks 3.1 이 「design 시험 1~10」 이라 r1 처분으로 더한 시험 11 · 12 가 RED 범위 밖 — 확인함

- tasks.md 3.1: 「RED: design 시험 1~10」. design 「시험」 은 1~12 이고 11(KR · US 혼합, r1 P3-4) · 12(배포 순간 저장 고점 ≥ 본전 × 1.007 · 관측가가 본전 바로 위, r1 P2-2)는 r1 처분으로 생겼다.
- 실패 시나리오: 구현자가 tasks 대로 1~10 만 RED 로 세우면, r1 P2-2 의 「알려진 동작으로 고정」 이 빠지고 원장의 「다른 포지션 본전 사용」 변이를 잡을 시험이 없다(아래 P3-3).
- 수리: 3.1 을 「1~12」 로. 문서 한 글자.

## P2-2 r1 P2-2 의 배포 전 확인(열린 US 포지션 위치)이 tasks 5.2 에 없다 — 확인함

- design D2 끝: 「배포 전 Manager 가 열린 US 포지션의 위치(고점 · 본전 × 1.007 · 현재가)를 개수 · 구간으로만 확인해 보고한다(5.2)」.
- tasks 5.2: 「`make image` → httpapi · tossos 교체 → 엔진 · audit 확인. 롤백 = a218 핀」 — 위치 확인 · 사용자 고지도, D4 의 「US 적용 시작은 배포 기록에만 남는다(r1 P3-7)」 기록 단계도 없다.
- 왜 P2: 토글이 이미 참이라 배포 = 실계좌 US 포지션(현재 LADDER 1)에 즉시 적용. 저장 고점이 이미 +2.84% 이상이고 현재가가 본전 바로 위면 첫 무발의 주기에 하한 = 본전이 현재가 바로 아래 커밋되고 한 틱 되돌림에 전량 매도된다(design 시험 12 의 경우). 안전 불변식 위반은 아니지만(보호선 상향), 사용자가 배포 전에 알아야 할 돈 사건이고 설계가 약속한 완화가 체크리스트에 없어 건너뛰기 쉽다.
- 수리: 5.2 에 「배포 전: 열린 US 포지션의 고점 · 본전 × 1.007 · 현재가 위치를 개수 · 구간으로 사용자에게 보고(계좌 값 원문 기록 금지) → 배포 기록에 'a219 이미지부터 US 포함'」 두 줄.

---

## P3

- **P3-1 「US 기록에서 본전 실패를 무시하고 기록」 변이는 동등 변이다 — 확인함(소스).** 본전 오류를 무시하면 빈 문자열이 `trailingFloorWatermark` 의 US 여유 계산으로 가고
  `ScaledPrice` → `parseRat` 이 빈 값을 오류로 돌려(decimal.go:63-64) 무장 실패 → 0 행. 시험 6 「본전 계산 실패 → 0 행」 은 `continue` 유무를 가르지 못한다.
  또 생산 경로에서는 같은 입력의 judge B6 가 이미 `alertRefused` → `o.refused` 래치(exitloop.go:1954)라 a218_giveback.go:89 에서 먼저 걸러져 그 갈래에 닿지 않는다(edit-surface 와 같은 판단).
  수리: 원장에 「동등 — 빈 본전은 parseRat 이 거절(fail-closed)」 로 적고, 그 fail-closed 를 시험 하나로 못 박음(US · 빈 본전 → `trailingFloorWatermark` 오류/미무장). 살아남은 변이를 CAUGHT 로 적지 말 것.
- **P3-2 시험 8 「KR 기록 경로가 본전을 계산하지 않음(구조 단언)」 은 행동 시험이 더 싸고 강하다 — 추정.** KR 포지션을 `Quantity: ""`(→ `breakEven` 오류, exitloop.go:1095-1097)로 두고
  `recordGivebackMarks` 가 여전히 4 행을 쓰는지 단언하면 「KR 에도 본전 계산 · 실패 시 건너뜀」 변이를 직접 잡는다. 구조 단언은 헬퍼 한 겹으로 우회된다(기억: 존재 검사는 역할 검사가 아니다).
- **P3-3 시험 11(KR · US 혼합)로는 「다른 포지션 본전 사용」 변이를 못 잡을 수 있다 — 확인함(설계 구조).** 설계상 본전은 US 에서만 계산하므로, 본전을 루프 밖으로 끌어올리거나 직전 US 포지션 값을 재사용하는 변이는 US 포지션이 둘 이상이고 진입가가 달라야 드러난다.
  수리: 시험 11 에 진입가가 다른 US 둘(한쪽 watermark 가 두 무장선 사이)을 넣는다.
- **P3-4 US 루프 수준 시험의 하네스가 정해지지 않았다 — 확인함.** `(h *exitHarness).entry`(exitloop_test.go:319-344)는 `Market: "kr"` · `Currency: "KRW"` 고정이고 엔진 시험에 US exit 하네스 헬퍼가 없다.
  시험 2 「무발의」 · 5 「RATCHET 복구 충돌」 · 12 는 루프 수준(judgeX 의 D3 되돌림)이 자연스럽다. 기존 `entry` 본문에 시장 인자를 넣으면 gate ⑤ 가 그 헬퍼 FLM 을 요구하고 호출자 전부가 바뀐다.
  수리: design 「시험」 머리말에 「US 루프 시험은 새 파일의 새 헬퍼(USD 한도 · US 시세) — 기존 `entry` 무편집」, 또는 시험별로 단위/루프 수준을 적는다.
- **P3-5 문구 잔여 모순 — 확인함.**
  - design D1: 「다른 함수(… `recordGivebackMarks` …)는 시장 분기가 없어 그대로다」 ↔ D2 는 `recordGivebackMarks` 에 US 갈래(본전 계산)를 넣는다.
  - design D3: 「KR 경우의 기존 a218 시험 전부 무수정 통과」 ↔ D2 · 시험 8 「기대값 무수정(호출 인자만 변경)」.
  - D4 「KR 한정」 문구 목록에 `internal/exitpolicy/a218_scaled_price.go:3`(「엔진의 KR 추적 하한」, 파일 머리 — 함수 범위 밖)이 빠짐.
- **P3-6 롤백 · 토글 OFF 는 이미 커밋된 US 하한을 되돌리지 않는다 — 고지 누락, 확인함(spec · 코드 주석).** main spec 「올린 보호선은 정상 판정 기록으로만 영속되고 이후 낮아지지 않는다」,
  a218_trailing_floor.go:7. D4 「US 만 끄는 방법은 이미지 롤백뿐」 은 롤백하면 US 하한이 없어지는 것처럼 읽힌다. 롤백은 **새 상향만** 멈추고, 이미 본전 · 고점 × 0.98 로 커밋된 US 보호선은 남아 계속 매도를 무장한다(보수 방향이라 안전 문제는 아님). D4 · 사용자 고지에 한 줄.
- **P3-7 spec 시나리오 「US 무장」 은 비용 모형에 기대는 전제를 말하지 않는다 — 확인함(산술).** WHEN 이 「watermark = 본전 × 1.007」 만 주고 「watermark ≥ 진입가 × 1.012」 를 주지 않는다.
  본전 × 1.007 < 진입가 × 1.012 인 저요율 모형(예: 영값 Model — 본전 = 진입가)에서는 WHEN 이 참이어도 THEN 이 거짓이다. 생산 DefaultModel 에서는 성립.
  수리: WHEN 에 「(본전 × 1.007 ≥ 진입가 × 1.012)」 또는 「DefaultModel 기준」 한 구절.

## 공격 항목별 — 결함 아님

1. `recordGivebackMarks` 의 US 본전(확인함): `ObserveOnce` L582 의 `state` 와 L584 judge 인자, 기록의 `g.states` 원소는 같은 값. judge 안의 D4(`dropBreachedAdmittedFloor`)는 `m.state` 를 상향 전 사본으로 바꿀 뿐 EntryPrice · Quantity · Market 무변. a150 상향도 Baseline 만. `Costs` 는 관측자 수명 고정(생산은 `Configured()` 아니면 생성 거절, exitloop.go:374), 순수 계산이라 같은 문자열.
   오류: judge 가 먼저 거절 → 래치 → 기록 건너뜀. noteHeldProposal 조기 반환 주기에는 judge 가 본전을 안 만들지만 기록은 계산해 KR 과 같은 대칭(KR 도 그 주기 기록함). 패닉은 기존 recover(a218_giveback.go:75-79) 안.
   비용: US 판정 포지션당 주기 끝 순수 계산 1 회, 브로커 · 저널 호출 0 — 판정 · 제출 뒤 defer 라 손절 지연 없음.
2. KR 빈 본전(확인함 · 추정): KR 은 `givebackMarksFor` 에만 빈 값이 가고, 여유 계산이 시장 갈래 앞에 오면 KR 기록 전부가 `parseRat` 오류로 0 행이 된다 — 기존 KR 눌림 시험 3 함수가 4 행 · 1 행을 단언하므로 잡힌다. 부동하한 경로는 KR 도 judge 의 실제 본전을 받고, 「여유를 KR 에도」 변이는 +1.200% 경계 시험(a218_trailing_floor_test.go:81-91 — 70840 < KR 본전 × 1.007 ≈ 70844)이 잡는다.
3. 「여유 = 고점-본전 거리」 문구: proposal Why 괄호 · design D2 정의 · spec 본문(「관측가와 하한 사이 거리를 보장하지 않는다」)이 같은 뜻. 수치(+2.84% · +2.12% · +4.21%)는 r1 탐침과 일치. P3-5 · P3-6 외에 어긋남 없음.
4. spec delta(확인함 — 실행): RENAMED 헤더, 본문 「US MUST NOT」 삭제 · 무장 조건 추가, 「고점 추적」 KR 명시(US 는 +3.0% 에서 하한 = 본전이라 맞음), 「US 포지션」 교체 · 「US 무장」 · 「US 무장 전」 추가, common-exit-policy L46 · L57 「KR · US」. 다른 정본 spec 에 옛 헤더 이름을 가리키는 참조 없음(`rg`). 「손절을 늦추지 않는다」 · 「토글」 요구는 시장 무관.
5. 시험 · 변이: 위 P2-1 · P3-1~4 외에 시험 1(여유 배율 → 1 · 여유 제거 · 기록 다른 무장) · 2(`≥`→`>`) · 7 · 9 · 10(L125 은 US 본전이든 KR 본전이든 70600 에서 4 행으로 뒤집힘) 닿음 OK.
6. 그 밖: a166 census 에 exitwiring 없음(`rg` 0), judge 주석 편집은 a163 렌더 해시 무변(주석 미적재) · 번들 7 형식 오류 0(check-analysis-1.4).

## 판정

**freeze after fixes** — P0/P1 없음. 고칠 것은 전부 문서: P2-1(tasks 3.1 → 1~12), P2-2(tasks 5.2 에 배포 전 US 위치 보고 · 배포 기록), P3 는 구현 시작 전 한 번에 반영 권장(특히 P3-1 원장 동등 선언, P3-3 US 둘, P3-4 하네스 위치). 재설계 불필요.
