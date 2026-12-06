# a233 로트 2a — 공허한 시험 확인(변이 35개, 3판)

- 2판 시각: 2026-12-07T05:52:09+09:00, HEAD(커밋 전): 0cb00e80f, go go1.26.5. 1판(변이 26개, 전부 CAUGHT)은 gstack 리뷰 1회차 수리 전 트리에서 돌렸고, 2판(33개)은 1회차 수리 뒤 M27~M33 을 더함. 3판(이 표)은 2회차 수리 뒤 트리에서 M1~M33 을 다시 돌리고 M34~M35 를 더함(M33 은 바뀐 줄로 원문 갱신).
- 하네스: `analysis/mutation/lot2a-mutate.py`(이 디렉터리). 실행: `python3 -I <하네스> <스크래치 디렉터리>`
- 방법: 변이마다 원본을 스크래치에 백업 → 원문 문자열이 정확히 1회일 때만 치환 → `go test -count=1 -run <패턴>` → 백업 바이트로 복원 → sha256 이 변이 전과 같은지 확인(다르면 하네스가 rc 2 로 멈춤). git 으로 되돌리지 않음.
- 판정: 시험 rc≠0 이고 빌드 실패가 아니면 CAUGHT. BUILD FAIL·NOT APPLIED 0건. M33 은 시험 실패와 함께 nil 비교 패닉으로도 잡힘.
- 하네스 종료 뒤 `sha256sum -c`(변이 전 도구 *.go 전부) 통과: 모든 파일 원복 확인.
- 무변이 대조군: 같은 트리에서 `go test -count=1 ./tools/a233-lane-paper-compare/...` rc 0.
- 비례 원칙: 오프라인 관측 도구라 변이 원장은 `not-applicable`(tasks.md 머리) — 이 표는 Manager 가 요구한 시험 공허성 점검임.

| id | 파일 | 변이 | 시험 | 판정 | 처음 실패한 시험 | 복원 sha256(앞 12) |
|---|---|---|---|---|---|---|
| M1 | valuation.go | 적정가 내림 → 반올림(half-up) | ^TestVal | CAUGHT | TestValFairValueGoldenAndFloor (0.00s) | 253eb7eab8ed |
| M2 | valuation.go | 적정가 내림 → 0 쪽 자르기 | ^TestVal | CAUGHT | TestValFairValueGoldenAndFloor (0.00s) | 253eb7eab8ed |
| M3 | valuation.go | TTM 분기 환원 생략(누적 그대로 더함) | ^(TestVal\|TestFin\|TestScore) | CAUGHT | TestFinBasePasses (0.00s) | 253eb7eab8ed |
| M4 | valuation.go | 결측을 0 으로 채움 | ^(TestVal\|TestFin\|TestScore) | CAUGHT | TestFinBoundaryTable (0.00s) | 253eb7eab8ed |
| M5 | valuation.go | 모르는 valuation_model 허용 | ^TestVal | CAUGHT | TestValValidateRecordModel (0.00s) | 253eb7eab8ed |
| M6 | valuation.go | 상승여력 50% 경계 ≥ → > | ^TestVal | CAUGHT | TestValDecideBoundaries (0.00s) | 253eb7eab8ed |
| M7 | score.go | 항목 3 「또는」 → 「그리고」 | ^TestScore | CAUGHT | TestScoreProfitabilityTable (0.00s) | 11917d89a049 |
| M8 | score.go | 항목 2 보합을 증가로 | ^TestScore | CAUGHT | TestScoreGrowthTable (0.00s) | 11917d89a049 |
| M9 | score.go | 결측 항목을 소계에서 0 으로 셈 | ^TestScore | CAUGHT | TestScoreMissingIsNotZero (0.00s) | 11917d89a049 |
| M10 | finfilter.go | 부채비율 절대 상한(b) 빼기 — 업종 평균만 | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M11 | finfilter.go | 부채비율 업종 평균(a) 빼기 — 상한만(「그리고」 → 한쪽) | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M12 | finfilter.go | 비교 기업 최소 5 → 4 | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M13 | finfilter.go | ROE 15% 경계 < → ≤ | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M14 | finfilter.go | 당좌비율 67% 경계 < → ≤ | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M15 | finfilter.go | 부채비율 경계 > → ≥ | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M16 | finfilter.go | 자본잠식 경계 < → ≤ | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M17 | finfilter.go | 전환사채 12개월 시작일 제외 | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M18 | finfilter.go | 전환사채 미조회를 「없음」으로 통과 | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M19 | finfilter.go | 결측 보류가 확정 제외를 덮음 | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M20 | earnings.go | 추정 구간 ±3 → ±2 거래일 | ^TestEarn | CAUGHT | TestEarnWindowEdges (0.00s) | 88331d210b3d |
| M21 | earnings.go | 추정일(거래일)을 앞쪽 3일에 셈 — 구간 한 칸 밀림 | ^TestEarn | CAUGHT | TestEarnWindowEdges (0.00s) | 88331d210b3d |
| M22 | form4.go | P 외 코드도 셈 | ^TestForm4 | CAUGHT | TestForm4ClusterTable (0.00s) | 3e747c1ec2c0 |
| M23 | form4.go | 10% 주주만인 보고자도 셈 | ^TestForm4 | CAUGHT | TestForm4ClusterTable (0.00s) | 3e747c1ec2c0 |
| M24 | form4.go | 30일 창을 31일로 | ^TestForm4 | CAUGHT | TestForm4ClusterTable (0.00s) | 3e747c1ec2c0 |
| M25 | form4.go | 같은 보고자 중복을 따로 셈 | ^TestForm4 | CAUGHT | TestForm4ClusterTable (0.00s) | 3e747c1ec2c0 |
| M26 | form4.go | 클러스터 3명 → 2명 | ^TestForm4 | CAUGHT | TestForm4ClusterTable (0.00s) | 3e747c1ec2c0 |
| M27 | earnings.go | 모르는 상태 레코드를 「매수 가능」으로(fail-open) | ^TestEarn | CAUGHT | TestEarnNotHeldReasonBoundaries (0.00s) | 88331d210b3d |
| M28 | earnings.go | 구간 시작일 없는 레코드 허용 | ^TestEarn | CAUGHT | TestEarnNotHeldReasonRejectsBrokenRecord (0.00s) | 88331d210b3d |
| M29 | finfilter.go | 순이익 결측이 BPS ≤ 0 제외를 가림 | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M30 | finfilter.go | 업종 평균 분모에 건너뛴 기업 포함 | ^TestFin | CAUGHT | TestFinIndustryAverageIsMeanOfCountedPeers (0.00s) | a8be02833fca |
| M31 | finfilter.go | 유동부채 ≤ 0 을 제외로 | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M32 | finfilter.go | 업종 코드 없을 때 빈 코드 기업을 업종 기업으로 셈 | ^TestFin | CAUGHT | TestFinIndustryAverageIsMeanOfCountedPeers (0.00s) | a8be02833fca |
| M33 | finfilter.go | 자본총계 ≤ 0 부채비율 제외 갈래 제거(→ nil 비교 패닉 또는 통과) | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |
| M34 | earnings.go | 뒤집힌 구간 레코드를 「매수 가능」으로 | ^TestEarn | CAUGHT | TestEarnNotHeldReasonRejectsBrokenRecord (0.00s) | 88331d210b3d |
| M35 | finfilter.go | 부채 결측이 자본총계 ≤ 0 제외를 가림 | ^TestFin | CAUGHT | TestFinBoundaryTable (0.00s) | a8be02833fca |

## 보조 확인

- M3(TTM 환원 생략)은 적정가 시험 `TestValTTMQuarterReversal`·`TestValTTMOtherQuarters`·`TestValSignedCumulative` 도 실패시킴(표의 첫 실패는 실행 순서상 Fin).
- M4(결측 → 0)는 `TestValMissingIsHoldNotZero`·`TestFinHoldReasons`·`TestScoreMissingIsNotZero` 도 실패시킴.
- 살아남은 변이 0. gstack 리뷰 testing 전문가가 사본에서 살린 변이(업종 평균 분모·최댓값, 유동부채 ≤ 0, 자본총계 ≤ 0, 전환사채 미조회 절, BPS = 0, Score 거절)는 시험 보강 뒤 M30~M33 과 경계표 행으로 잡힘.
