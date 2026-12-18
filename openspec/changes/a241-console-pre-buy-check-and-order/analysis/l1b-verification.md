# a241 L1b 확인 기록(task 1b.1 ~ 1b.4)

값은 전부 지어낸 것(종목 `999999` · `888888` · `777777` · `ZZTEST` · `1000xx`, 이름 「예시전자」 · 「가상바이오」 · 「테스트화학」, 가격 10,000원대 · 100달러대).
실 API · 운영 장부(`~/.config/tossctl`) · 운영 설정 · 운영 콘솔 0. 장부는 시험 · 캡처 모두 임시 폴더에 지어낸 것.

## RED → GREEN

- RED: `analysis/tdd/l1b-red.txt` — 시험만 먼저 추가 · 갱신한 상태에서 `go test -run A241 ./internal/console/ ./internal/journal/` rc 1(새 API 미구현 → 빌드 실패).
  행동 RED(값이 틀려 실패)는 따로 잡지 않았고, 그 자리를 아래 변이 원장이 대신함.
- GREEN: `analysis/tdd/l1b-green.txt`(아래 「시험」 절 원문 요약).

## 변이(하네스 `analysis/harness/l1b_mutate.py` — 원본 교체 → 시험 → 복원, 무변이 대조군 GREEN 확인 뒤 시작, 끝에 sha256 일치)

디스크 여유: 시작 332 GB · 10개마다 · 끝 331 GB(20 GB 하한 위). go test 는 `systemd-run … MemoryMax=6G` 안, `-timeout 30m`.

| ID | 변이 | 결과(최종) | 판 |
|---|---|---|---|
| M1 | 기본 가격 min → 늘 지금가 | CAUGHT | r3 |
| M2 | 한도 모름일 때 지금가로 채움 | CAUGHT | r3 |
| M3 | 상태 판정 순서 뒤바꿈(판정 못 함을 추격보다 먼저) | CAUGHT | r3 |
| M4 | 판정 못 함 → 추격 신호 없음 | CAUGHT | r3(r1 은 PANIC — 아래) |
| M5 | 손절 폭 배수 경계 < 2 → <= 2 | CAUGHT | r3 |
| M6 | 최근 매도 창 30일 → 31일 | CAUGHT | r3 |
| M7 | 장부 창 시작 포함 >= → > | CAUGHT | r3 |
| M8 | 칩 링크에 가격 싣기 | CAUGHT | r3 |
| M9 | 판 값과 같은 살 가격을 「비싸게」 로 | CAUGHT | r3 |
| M10 | ±10% 경계 > → >= | CAUGHT | r3 |
| M11 | 가격 칸 autofocus 제거 | CAUGHT | r3 |
| M12 | 판정 못 함에도 주문표를 보임 | CAUGHT | r3 |
| M13 | 최근 칩이 보유 종목을 빼지 않음 | CAUGHT | r3(r1 은 SURVIVED — 아래) |
| M14 | 보유 칩이 브로커를 새로 부름(peek → get) | CAUGHT | r3 |
| M15 | 장부 매도 쪽 거름 제거 | CAUGHT | r3 |
| M16 | 라이트 `--bc-ink3` 를 시안 값(대비 미달)으로 | CAUGHT | r3 |
| M17 | 한도와 같은 지금가를 「위예요」 로 | CAUGHT | r3 |
| M18 | 종목명을 다른 시장 키로 찾음 | CAUGHT | r3 |
| M19 | 기본 가격 기준 문장 뒤바꿈 | CAUGHT | r3 |
| M20 | 판정 못 함 오류 원문을 본문 문장에 | CAUGHT | r4(r3 은 INVALID — 리뷰 수리로 적용 자리가 바뀜) |
| M21 | 넣은 가격 > 추격 한도 경고 제거 | CAUGHT | r3 |
| M22 | 자동관리 경고 줄 렌더 제거 | CAUGHT | r3 |
| M23 | 미배선도 「잠시 뒤 다시」 권고 | CAUGHT | r3 |
| M24 | 금액 라디오가 수량을 주 수로 보냄 | CAUGHT | r3 |
| M25 | 판정 못 함에도 숨은 칸 오류를 요약에 | CAUGHT | r3 |
| M26 | 최근 칩 중복 제거 없음 | CAUGHT | r4(r3 은 SURVIVED — 아래) |
| M27 | 판 값 0 이하 거름 제거 | CAUGHT | r3 |

최종: 27 중 CAUGHT 27 · SURVIVED 0 · PANIC 0. 원장 원문 `analysis/tdd/l1b-mutants-r1.tsv` ~ `r4.tsv`.
r3 → r4 사이 생산 파일 sha256 은 같음(r3 끝 · r4 끝 둘 다 `a241_pretrade.go 7d79ed13…` · `a241_pretrade_http.go 958669ca…` · `a241_pretrade_templates.go 15793b15…` · `a241_last_sell.go 896c594e…`) — r4 는 시험만 보강.

- M4 r1 PANIC: 「추격 신호 없음」 문장이 지금가 · 한도 nil 을 그대로 썼음(상태 판정의 불변식에 기댐). `ptWhy` 에 nil 가드(깨지면 판정 못 함 문장으로) → CAUGHT.
- M13 r1 SURVIVED: 시험이 보유 종목을 한 번도 조회하지 않았음 → 보유 종목을 조회한 뒤 칩이 한 번만인지 단언 추가.
- M26 r3 SURVIVED: 연속 중복은 상한 5가 가려 줌 → 상한보다 적은 수(1,2,1)로 중복을 잼.

## 화면(규칙 13)

- 띄운 방법: 커밋하지 않은 임시 시험 하나가 `ptHarness` 콘솔 여섯 개(지어낸 시세 seam · 편입 설정 · 종목명 · 보유 · 임시 장부)를 띄우고 주소를 파일에 적은 뒤
  150초 기다림 → `google-chrome --headless=new --window-size=390,1500` 캡처, 다크는 `--force-dark-mode --blink-settings=preferredColorScheme=0`. 끝나고 그 파일은 지움.
- 캡처(`analysis/screens/l1b/`, 휴대폰 폭 390px):
  - `chase-390.png` · `chase-dark-390.png` — 추격 자리(지금가 10,360 · 한도 10,300), 살 가격 10,300원 이하 지정가, 손절 9,991원 −3%(1.5배 — 평범한 날에도), 10주 103,000원 300만 원 안, 오르면 +1.2%, 최근 매도 경고 상자(03-14 10,100원).
  - `none-390.png` — 추격 신호 없음(회색), 「10,300원을 넘기면 추격이에요」, 살 가격 10,040원 지정가, 최근 매도 중립 줄(03-14 10,100원).
  - `unknown-390.png` — 판정 못 함, 「오늘 시세를 읽지 못했어요. …」, 권고 + 「다시 조회」, 주문표 · 가격 폼 없음, 시도한 시각.
  - `input-error-390.png` — 오류 요약(가격 · 수량, 칸으로 가는 링크), 가격 칸 autofocus(포커스 링 보임), 칸 아래 오류 문구.
  - `nosell-390.png` — 최근 매도 없음(줄 생략), 금액 입력 350만 원 → 339주 · 3,491,700원 「300만 원 넘음」.
  - `pricewarn-390.png` — 넣은 가격 8,000원 → 「지금가보다 20.3% 낮아요 — 오타인지 확인하세요」(막지 않음).
- HTTP: 여섯 주소 모두 200(세션 토큰 → 쿠키 → 같은 주소). 콘솔 오류 · CSP 위반: chrome 로그에서 `CONSOLE(` · `Content Security Policy` · `Refused to` 0건(스크립트 없음).
- 칩 줄은 좁은 폭에서 줄바꿈으로 두 줄이 됨(사람 수정 요청 — 잘리지 않음).

### 시안(v3)과 다른 곳

| 자리 | 시안 | 구현 | 이유 |
|---|---|---|---|
| 색 5개 · 칩 테두리 | 아래 값 | 가장 가까운 통과 값 | 대비 4.5:1 · 3:1 미달(아래 대비 절) |
| 칩 줄 | 가로 스크롤(`overflow-x:auto`) | 줄바꿈 | 사람 수정 요청 D1-7 |
| 다크 버튼 | 연파랑 `#5b9bff` + 흰 글자 | 진파랑 `#106dff` + 흰 글자 | 흰 글자 2.77:1 → 4.5:1 |
| 근거 접기 「하루 평균 움직임」 | `200원 (최근 14일)` | `200.0원 (최근 14일)` | ATR 은 가격보다 한 자리 더(L1 표기 유지) |
| 근거 접기 「오늘 첫 거래가」 | `9,950원 (08:01)` | `9,950원` | 첫 거래 시각을 읽는 경로가 없음(일봉은 시각을 안 줌) |
| 손절선 숫자 | 9,990원 | 9,991원 | 엔진 함수(SyntheticStop, 올림) 값 그대로 — 시안은 예시 숫자 |
| 「추격 신호 없음」 화면 근거 접기 | 지금가 10,360원(시안 복사 오류) | 실제 지금가 | — |
| 시안에 없는 경우의 문구(새로 씀) | — | 아래 목록 | 시안에 그 상태가 없음 |

새로 쓴 문구(시안에 없던 경우): 세션 사유 「지금은 정규장 시작 전이에요.」 · 「지금은 미국 정규장 시작 전이에요.」 · 「지금은 미국 정규장이 끝난 뒤예요.」,
판정 못 함 사유 「거래한 날이 15일보다 적어 …」 · 「오늘 거래가 아직 없어 오늘 저점을 알 수 없어요.」 · 「일봉을 읽지 못했어요.」 · 「거래일 달력을 읽지 못해 …」 ·
「실계좌 검증이 도는 중이라 시세를 읽지 않았어요.」 · 「마지막으로 읽은 시세가 오래돼 판정에 쓰지 않았어요.」 · 「이 콘솔은 시세를 읽도록 연결되어 있지 않아요.」,
가격 「가격을 넣어 주세요」 · 「넣은 가격이에요.」 · 「넣은 가격을 호가 단위로 내렸어요(넣은 값 …).」 · 「추격 한도를 몰라 가격을 비우면 계산하지 않아요.」 ·
「추격 한도 N원보다 높은 가격이에요」(리뷰 F1), 수량 「주 수나 금액을 넣어 주세요」 · 「금액이 1주 값보다 작아요」 · 「300만 원 넘음」 · US 「환율을 읽지 못해 300만 원과 비교하지 못했어요」,
손절 「손절 % 설정을 읽지 못했어요」 등 · 자동관리 경고 다섯, 오르면 「손절선이 따라 올라가지 않아요 / 추적 하한이 꺼져 있어 처음 손절선만 지켜요」,
빈 화면 · 오류 요약 「입력을 확인해 주세요」, 종목 코드 오류 「종목 코드를 확인해 주세요 — 한국은 숫자 6자리, 미국은 영문 티커예요.」, US 수량 칸 라벨 「주 수 또는 금액(달러)」.

## 대비(두 테마, `TestA241PreTradeColoursMeetWCAGInBothThemes` 와 같은 식)

글자 4.5:1 쌍 16개 · UI 경계 3:1 쌍 4개 모두 통과. 시안 값에서 미달이던 것과 바꾼 값:

| 토큰 | 테마 | 시안 → 구현 | 잰 쌍 | 시안 대비 → 구현 대비 |
|---|---|---|---|---|
| `--bc-ink3` | 라이트 | `#6b7684` → `#66717e` | 회색 바탕 위 흐린 글자 | 4.19 → 4.5 이상 |
| `--bc-warn` | 라이트 | `#b25c00` → `#ac5900` | 주황 바탕 위 주황 글자(추격 자리 알약) | 4.27 → 4.5 이상 |
| `--bc-field-line` | 라이트 | `#b0b8c1` → `#828e9d` | 흰 카드 · 회색 바탕 위 입력칸 테두리 | 2.01 / 1.82 → 3 이상 |
| `--bc-blue` | 다크 | `#5b9bff` → `#106dff` | 버튼 위 흰 글자 | 2.77 → 4.5 이상 |
| `--bc-field-line` | 다크 | `#5a5f68` → `#626872` | 카드 · 바탕 위 입력칸 테두리 | 2.64 / 2.96 → 3 이상 |
| 칩 테두리 | 둘 다 | `--bc-line` → `--bc-field-line` | 칩(링크) 경계 | 1.23 / 1.22 → 3 이상 |

시안 값 그대로 통과한 것: 본문 글자 · 흰 글자 on 파랑(라이트 4.80) · 태그 셋 · 다크의 흐린 글자 등. 장식 구분선(`--bc-line`, 줄 구분)과 상태 알약 테두리(`--bc-warn-line`)는
UI 부품 경계가 아니라 재지 않음(WCAG 1.4.11 — 글자가 상태를 말함).

## 시험(최종 트리, 메모리 상한 6G · `-timeout 30m`, 원문 `analysis/tdd/l1b-green.txt`)

- `-run A241` (console · journal): PASS 59 · FAIL 0.
- 무태그 넓은 판 rc 0 — 바뀐 패키지 `internal/console` 과 `internal/journal` 의 추이 의존 21(`go list -test` 의 Deps 로 셈: cmd/tossctl · internal/app/engine 1009s ·
  execgw · reconcile · obs · protection · flatten · filldetect · httpapi · measure · operatorview · performancejournal · strategydispatch · strategyproposal · enginewatch · testenv ·
  tools/a130 · a138 · a140 · boundarymap(시험 없음)) + census 6(`internal/accountbudgetruntime` a166 · verifylive · strategyhandoff · position · strategyworker · candidate) — 전부 ok.
- `internal/journal` 전체: ok 1046s(같은 journal 코드, 리뷰 수리 전 판 — journal 파일은 그 뒤 바뀌지 않음: sha256 `896c594e…`).
- 태그 `tossos_testseams`: `internal/console` ok 141s · `cmd/tossctl` ok 108s.
- `go vet`(console · journal, 태그 console) rc 0 · `gofmt -l`(console · journal · cmd/tossctl) 빈 출력 · `openspec validate a241-… --strict` valid(요구 하나가 500자를 넘어 둘로 나눔).
- 돌리지 않은 것: 저장소 전체 시험 · `make gate`(Manager · 사람 몫), `make test-seams` 전체(태그 판은 console · cmd/tossctl 만).

## 자기 리뷰(gstack `review`, 2026-12-18 — 1b.4)

- 돌린 것: 핵심 점검 · 전문 리뷰 2(Testing · Maintainability) · 적대 패스 1(「Think like an attacker and a chaos engineer」). 건너뛴 것: Security · Performance · Design ·
  Simplification · State Machines 전문 리뷰와 탐색 QA 절차(비례 원칙 — 읽기 전용 화면, 화면은 위 캡처로 직접 확인). 그래서 gstack 기록상 `completed:false`.
- gate scan: `gstack-gate-diff` 가 base=HEAD 라 거절(UNAVAILABLE — `base_contains_head`). 손으로 본 시험 편집: L1 시험 둘 삭제(`…RecommendsALimitPrice` — 한도 권고 문장이 기본 가격 · 상태 문장으로 바뀜,
  `…FairValueIsFixedUnavailable` — 문구가 템플릿 고정으로 바뀌어 HTTP 시험이 잼), L1 시험 기대값을 승인 시안 문구로 갱신, HTTP 시험 파일 재작성. 완화가 아니라 계약 교체 — 사람 · Manager 확인 대상(open).
- CRITICAL 0. 고친 것(리뷰 뒤): ① 미배선에도 「잠시 뒤 다시」 권고가 붙던 것 · 미배선 문장 중복 ② 넣은 가격이 한도 위인데 경고가 없던 것(F1 — 「추격 한도 N원보다 높은 가격이에요」, 막지 않음)
  ③ US 일봉 「미실측」 안내가 화면에서 사라졌던 것(기술 정보로) ④ US 금액 칸 통화 표시(「(달러)」) ⑤ 종목명 조회 실패 사유를 기술 정보로 ⑥ 최근 칩 목록을 시세 읽기 뮤텍스와 분리(느린 브로커가 빈 화면을 붙잡지 않게)
  ⑦ `"KR"` 리터럴 → `verifylive.MarketKR` ⑧ Reasons/Unjudged 가 내부 기록이라는 주석 ⑨ spec 시나리오 「일봉 부족」 에 세션 사유 예외를 적음 ⑩ 시험 보강 7(자동관리 경고 렌더 · 금액 라디오 배선 · 판정 못 함 오류 요약 없음 ·
  미배선 · 최근 칩 중복/상한 · US 문장/조사 · 판 값 0 · 회색 상태 CSS · 판정 못 함 주문표 상태).
- 남긴 것(사람 · Manager 판단):
  - F2: 상태는 호가 내리기 전 한도(raw)로, 문장 · 기본 가격은 내린 한도로 씀 → 지금가가 그 사이(한 호가 안)면 「추격 신호 없음」 인데 문장은 「그 가격보다 조금 위예요」, 기본 가격은 한도.
    design D3 의 경계(배수 ≥ 2)를 바꾸는 일이라 고치지 않음 — 경계를 내린 한도로 맞출지 사람 결정.
  - F3: 세션 사유(KR 09:00 전 · US 정규장 밖)가 있으면 ATR 을 몰라도 「추격 자리」 — 지시서 규칙(「추격 사유가 하나라도 있으면」) 그대로. 그때 한도를 모르면 기본 가격은 없음(「가격을 넣어 주세요」).
  - F6: 공유 종목명 캐시가 부분 응답 뒤 1분 동안 모든 종목명 조회를 쉼(`instrument_names.go:136`, 기존 코드) — 오타 코드 한 번 뒤 맞는 코드에도 「종목 이름을 읽지 못했어요」 가 1분 뜰 수 있음. 공유 코드라 고치지 않음.
  - 계산만 하고 화면에 안 쓰는 칸: `Rise`(저점 대비), 근거 접기는 시안대로 추격 한도 · 본전에 숫자 대신 식을 보임.
  - `preTradeTicket` 은 지시서 12(L3 대비)로 둠 — 판정 못 함이어도 Price 가 채워질 수 있으니 L3 는 `Ticket.State` 를 보고 막아야 함(시험 `TestA241UnknownTicketCarriesTheUnknownState`).
