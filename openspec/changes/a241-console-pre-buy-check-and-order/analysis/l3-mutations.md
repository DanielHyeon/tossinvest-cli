# a241 L3 변이 원장(task 3.9)

- 하네스: `analysis/harness/l3_mutate.py`(커밋됨). 원본 파일을 한 번에 하나씩 바꾸고 선택 시험을 돌린 뒤 되돌림, 끝에 원본 sha256 일치를 단언.
  무변이 대조군(console · cmd/tossctl · config) GREEN 뒤에만 시작. `systemd-run --user --scope -p MemoryMax=6G -p MemorySwapMax=0 -p OOMPolicy=continue`, `-timeout 30m`.
  판정: rc≠0 · panic 없음 = CAUGHT, panic = PANIC(잡힌 것 아님), 빌드 실패 = INVALID(결과 아님), rc=0 = SURVIVED.
- 디스크 여유: 판마다 시작 · 10개마다 · 끝에 기록 — 329 ~ 330 GB(20 GB 하한 위).
- 실주문 · 실 API 0: 선택 시험은 지어낸 창구 · 로컬 httptest 뿐.

## 결과 — 92개, 최종 생존 0 · panic 0

| 판 | 대상 HEAD | 돌린 것 | 결과 | 원문 |
|---|---|---|---|---|
| r1 | `3160adbef`(+ 미커밋 시험 보강 전) | 75 | CAUGHT 68 · SURVIVED 1(X54) · INVALID 5(X02 · X41 · X49 · X55 · Z02 — 변이 글이 컴파일 안 됨) · X57 무효(30분 멈춤 — 내가 띄운 시험 pid 를 죽임, 판정에 안 씀) | `tdd/l3-mutants-r1.tsv` |
| r2 | `06308c5c3` 직전(시험 보강 · 변이 글 고침 뒤) | 7(r1 의 생존 · 무효 · INVALID) | CAUGHT 7 | `tdd/l3-mutants-r2.tsv` |
| r3 | `1af762712`(gstack 리뷰 수리 뒤, 전부) | 92 | CAUGHT 87 · SURVIVED 3(X07 · X10 · X11) · INVALID 2(X72 · V01) | `tdd/l3-mutants-r3.tsv` |
| r4 | `1af762712` + 시험 커밋(Ready 앞 거부 단언) | 6 | CAUGHT 6 | `tdd/l3-mutants-r4.tsv` |

최종(가장 최근 판의 판정): 92개 전부 CAUGHT. 현재 생산 코드에 대해 r3 · r4 가 모두를 덮음(r4 의 시험 변경은 단언 추가뿐이라 r3 의 CAUGHT 는 그대로 유효).

## 도중에 산 것과 처분

| 변이 | 판 | 왜 살았나 | 처분 |
|---|---|---|---|
| X54 「buy」 예외를 접두(`/buy-check/`)로 | r1 | 넓어진 첫 고리(계좌 동사)를 둘째 고리(상태 변경 목록 밖 행위 동사)가 우연히 다시 막음 — 시험은 「무언가 지적됨」 만 봄 | 시험이 첫 고리의 문장을 직접 요구(`TestA241BuyRouteExceptionIsExact`) → r2 CAUGHT |
| X57 TryLock → Lock | r1 | 시험이 줄 선 요청을 끝없이 기다림 — 30분 timeout 전에 내가 띄운 시험 pid 를 죽임(판정 무효) | 시험을 5초 상한 요청으로(`TestA241BuyConfirmDoesNotQueueBehindAnother`) → r2 · r4 CAUGHT |
| X07 · X10 · X11 앞 검사(검증 중 · 표지 만료 · 만료 경계) 끔 | r3 | gstack 수리로 넣은 「발주 직전 재확인」 이 같은 문장 · 같은 상태로 다시 막아 앞 검사가 가려짐 | 거부 갈래 시험이 「Ready 앞의 거부는 Ready 를 부르지 않음」 을 단언 → r4 CAUGHT |

## 측정하지 않은 것(변이로 못 잼)

- `http.ResponseController.SetWriteDeadline` 줄 삭제 · `context.WithoutCancel` 삭제 — 시험 하네스에 서버 WriteTimeout 과 도중에 끊기는 클라이언트가 없음(gstack 시험 전문 리뷰 G7).
- `appendLine` 의 `f.Sync()` · 폴더 `Sync()` 삭제 — fsync 는 시험이 관찰할 수 없음.

## 변이 목록(하네스 `M` 의 순서)

거부 갈래: X01 토글 · X02 ~ X06 peer(판정 · 빈 목록 · 일치 · CIDR · 목록 오류) · X07 검증 중 · X08 ~ X12 표지(1회 · 이미 사용 · 만료 · 경계 · 거부 무시) · X13 · X14 매수 · 지정가 ·
X15 ~ X17 해시(전체 · 가격 · 수량) · X18 종목명 · X19 시장 · X20 판정 못 함 · X21 수량 글자 · X22 호가 · X23 · X24 환율(없음 · 오름) · X25 · X26 1회 상한(경계 · 끔) ·
X27 · X28 하루 상한(경계 · 끔) · X29 기록 읽기 실패 · X30 budget · X31 발주 전 기록 실패.
순서: X32 발주 전 기록을 발주 뒤로 · X33 budget 을 발주 전 기록 뒤로 · X34 하루 누적을 발주 뒤로.
결과: X35 게이트 거부 → 결과 모름 · X36 브로커 원문 노출 · X37 기록 실패 숨김.
하루 누적 셈: X38 결과 없는 발주 · X39 브로커 오류 셈 · X40 날짜 거름 · X41 못 읽는 줄 · X42 모르는 칸 · X43 거부 셈 · X44 UTC 날짜.
확인 화면: X45 ~ X50(판정 못 함 · 종목명 · 1회 초과 · trading 게이트 · budget · 하루 초과). GET: X51 꺼짐에 단추 · X52 peer 밖에 단추. 정적 검사: X53 CSRF 조건 · X54 접두.
리뷰 뒤: X55 거부 줄 상한 · X56 · X58 셈하는 줄의 금액 상한 · X57 TryLock · X59 ~ X61 발주 직전 재확인(만료 · 앞 단계 상한 · 검증 중) · X62 그날 줄 수 · X63 ~ X66 기록 금액 · 큰 쪽 · int64 · 키 이중 셈 ·
X67 · X68 상태(신호 없음만 허용 · 순서) · X69 기록 상태 · X70 결과 모름 문구 · X71 US 환산 문구 · X72 확인 화면 검증 중 · X73 금액 모드 · V01 어댑터 Sent.
창구: Y01 sell · Y02 market · Y03 멱등 키 빼먹음 · Y04 Normal 우선순위 · Y05 발주 직전 결속 · Y06 budget OFF · Y07 결속 검사 · Y08 보냄 표시 · Y09 끊긴 줄 · Y10 줄바꿈 줄 ·
Y11 live 게이트 · Y12 KR 통화 · Y13 게이트 거부를 보냄으로 · Y14 키 형식 · Y15 0주 · Y16 오류 원문 문장. 설정: Z01 기본 켜짐 · Z02 형식 오류를 꺼짐으로.
