# a233 작업

> 비례 원칙: 새 오프라인 관측 도구(`tools/a233-lane-paper-compare/`)만 추가 — 주문·손절·사이징 경로 아님, 생산 Go diff 0.
> 변이 원장·다중 적대 리뷰 `not-applicable`, 시험 + 적대 리뷰 1 + gstack 1. 기존 Go 함수 편집 0 → FLM `not-applicable`.
> 실호출(공식 API·OpenDART·EDGAR)은 사람 승인 뒤에만. 시험은 전부 고정 응답(fixture)으로 돈다.

## 1. 착수

- [ ] 1.1 측정(`analysis/measurements/minute-coverage-2026-12-07.txt`) 결과로 design D2(config dir·토큰 캐시)·D4(US 진입) 「측정 대기」를 채우고,
      사람에게 design 과 측정값을 보여 D10 기본값 5개와 US 진입 방식을 확정받는다.
- [ ] 1.2 Manager freeze 리뷰(light, 최대 2라운드)를 `review.md` 에 기록한다. `base-commit.txt` 를 고정한다.

## 2. 근거

- [x] 2.1 `evaluateEvidence` AST(`analysis/ast-evidence/`)와 코드 사실 영수증 — proposal 의 분기 주장 근거.
- [ ] 2.2 공식 API 범위 영수증과 측정 기록을 change 에 커밋한다(하네스는 `//go:build ignore`).

## 3. RED / GREEN (모듈별, 시험 먼저)

- [ ] 3.1 적정가: 정밀식·간이식 `big.Rat` 계산, TTM 분기 환원(누적 → 단독), 결측 → `HOLD`, 모르는 `valuation_model` 거부.
      골든: 간이식 `(16700 + 25086) / 2 = 20893`.
- [ ] 3.2 레인 B 필터: 적자·자본잠식·ROE·부채비율(업종 5개 미만 보류, 제조 100·건설 600)·당좌비율·전환사채, 차트 조건(2~3배, 26주 25%, 중앙 이하).
- [ ] 3.3 레인 A 채점(만점 10, 항목별 경계값 시험)·진입 조건·목표가·US 실적 추정 구간.
- [ ] 3.4 종이 계좌: 시드·환전 없음·현금 20%·하루 2건·업종 묶음·국면 상한·우선순위 정렬, 체결 모형(D4 — 지정가·정지 주문·같은 날 손절 우선),
      비용(`costs.DefaultModel`), KR 정수 주·US 소수점(D10 확정값).
- [ ] 3.5 레인 B 레그·물타기: 필드 분리(둘 다 가진 매수 쓰기 거부), 레그는 직전 체결가 이상만, 물타기 -2% 발동·1%/2% 지정가·×1.03·3차 상한·40%/90%·논리 손절 시 금지,
      평단 -15% 손절, 7단계 익절, 재진입 조건. `B` 와 `B-noavg` 바이트 동일 시험(물타기 없는 기간).
- [ ] 3.6 빈 분봉: 갭 조건 `판정 불가`, 진입 봉 없음 보류, 직전 값 채움 0.
- [ ] 3.7 Form 4: 코드 `P` 만, 임원·이사 3명/30일, 응답 없음 `확인 불가`, 플래그 켬/끔 결정 바이트 동일.
- [ ] 3.8 상태 디렉터리: 한 번만 쓰기, 원자적 쓰기, 빠진 날 순서대로 메우기(최대 10), `verify` 재계산 바이트 동일·외부 호출 0.
- [ ] 3.9 리포트: 한계 머리말, 4주 미만 「예비」, 12주 미만 우열 문구 0.
- [ ] 3.10 출처 어댑터: 공식 API·OpenDART·EDGAR 응답 파서와 호출 상한·`확인 불가` 처리 — 전부 fixture 로.
- [ ] 3.11 안전 시험: 의존성 폐포(금지 패키지 0)·주문 메서드 호출 0(AST), 비밀 누출 0(가짜 키·연락처로 오류 경로 전부), 키 파일 권한·연락처 ASCII 거부,
      a182 게이트 사본의 원본 대조.
- [ ] 3.12 `self-test`: fixture 재생으로 KR·US 각 20거래일을 전진시켜 세 계좌와 리포트까지 만든다.

## 4. 리뷰

- [ ] 4.1 별도 적대 리뷰 → 처분을 `review.md` 에 기록.
- [ ] 4.2 gstack 리뷰 → 처분 기록.
- [ ] 4.3 Manager 독립 검증(시험 재실행·self-test·의존성 폐포 직접 확인).

## 5. 운영 준비 (사람 승인 단계)

- [ ] 5.1 `runbook.md`·`state-format.md` 작성: 설정 파일 두 개(키·연락처), 타이머 단위 초안(KR 평일 16:30, US 화~토 07:00 KST). 등록은 하지 않는다.
- [ ] 5.2 사람 승인 뒤 첫 실호출 1회(KR·US 각각): 호출 수·응답 헤더의 한도 값·소요 시간을 `analysis/measurements/` 에 기록하고 D3 상수를 실측값으로 바꾼다.
- [ ] 5.3 사람 승인 뒤 타이머 등록.

## 6. 종결

- [ ] 6.1 Opus 종결: origin/main 병합 → 착지 기록 → tracker 재생성 → sdd-sync → loadavg 확인 → `make gate CHANGE=a233-value-and-trend-lanes-paper-compared`
      → gate 기록 → archive(spec `lane-paper-comparison` 반영) → Story/PM `--check` → `openspec validate --all` → push. Manager `--no-ff` main 병합.
- [ ] 6.2 4주차 예비 리포트, 12주차 리포트는 별도 기록(이 change 종결 뒤).
