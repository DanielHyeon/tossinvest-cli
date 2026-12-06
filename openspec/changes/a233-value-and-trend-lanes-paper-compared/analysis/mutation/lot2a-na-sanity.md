# a233 로트 2a 후속 — 당좌비율 적용 불가 · 음수 대차 항목 거절 변이 기록

- 대상: `tools/a233-lane-paper-compare/finfilter.go` (사람 결정 2026-12-07 구현분 + gstack 리뷰 1회차 수리분)
- 방법: `lot2a-na-mutate.py` — 변이한 사본을 scratch 에 쓰고 `go test -overlay` 로 빌드에만 끼움(실제 파일 무변경, 실행 전후 sha256 대조 OK).
  무변이 대조군 rc 0 확인 뒤 진행. 치환 대상 문자열은 변이마다 정확히 한 번 있음을 단언함.
- 원문: `lot2a-na-mutations-output.txt` (최종 코드 기준 2차 실행).
- 결과(Manager 수리 지시 review2 뒤 최종 코드 기준 3차 실행): **N1~N20 20/20 + N17b 1/1 CAUGHT, 모두 단언 실패(panic 0)**.
- review2 에서 N1 · N2 · N7 · N16 의 대상 문자열을 바뀐 판정식에 맞게 고쳤음(뜻은 같음).

| 번호 | 변이 | 잡은 시험 |
|---|---|---|
| N1 | K 판정 항상 참 | TestFinBoundaryTable(유동부채 0·음수), TestFinReasonsOnNonPositiveRows, TestFinQuickRatioByIndustry(비-K 행) |
| N2 | K 판정 항상 거짓 | TestFinQuickRatioByIndustry(K 행) |
| N3 | 음수 검사 삭제(공통 함수) | TestFinRejectsNegativeBalanceItems(필드 넷 + 비교 기업) |
| N4 | 비교 기업 음수 검사 무력화 | TestFinRejectsNegativeBalanceItems(비교 기업) |
| N5 | 재고자산 음수 검사 빠짐 | TestFinRejectsNegativeBalanceItems/inventories |
| N6 | not_applicable 을 pass 로 표기 | TestFinQuickRatioByIndustry(K 행) |
| N7 | 유동 구분이 아예 없는 K 도 결측 보류로 | TestFinQuickRatioByIndustry(K 구분 없음 · 66) |
| N8 | 비-K 유동부채 ≤ 0 을 통과로 되돌림 | TestFinBoundaryTable, TestFinReasonsOnNonPositiveRows, TestFinQuickRatioByIndustry |
| N9 | 적용 불가 목록 누락 | TestFinQuickRatioByIndustry(K 행) |
| N10 | K 범위 64~65 로 축소 | TestFinKSICSections("66"), TestFinQuickRatioByIndustry(66) |
| N11 | K 범위 63~66 으로 확대 | TestFinKSICSections("63"), TestFinQuickRatioByIndustry(63) |
| N12 | 적용 불가 검사에서 결측 목록 버림(리뷰 수리) | TestFinQuickRatioByIndustry 끝 단언 |
| N13 | 오류 문구의 입력 값 문자열 비움(리뷰 수리) | TestFinRejectsNegativeBalanceItems |
| N14 | 비교 기업 형식 오류 문구에서 기호 빠짐(리뷰 수리) | TestFinRejectsNegativeBalanceItems(형식 깨짐) |
| N15 | 다른 중분류 비교 기업 음수도 오류 | TestFinRejectsNegativeBalanceItems(다른 중분류) |
| N16 | K 판정에 결측 전체 포함 | TestFinQuickRatioByIndustry(K + 유동부채 양수 + 유동자산 결측) |
| N17 | finNonNegative `< 0` → `<= 0` (review2 — 이전엔 readNonNeg 조기 반환이 가려 생존) | TestFinBoundaryTable(total equity zero), TestFinRejectsNegativeBalanceItems(0 허용) |
| N17b | 비교 기업 경로에서만 0 거절(1회 별도 실행) | TestFinRejectsNegativeBalanceItems(비교 기업 부채총계 "0" 허용) |
| N18 | K nil 판정에서 유동자산 조건 삭제 | TestFinQuickRatioByIndustry(K nil + 유동자산만) |
| N19 | K nil 판정에서 재고자산 조건 삭제 | TestFinQuickRatioByIndustry(K nil + 재고자산만) |
| N20 | 옛 규칙 복귀(K nil 이면 항상 적용 불가) | TestFinQuickRatioByIndustry(K nil + 유동자산 있음 등) |

Manager 가 찾은 둘째 생존 변이(readNonNeg 조기 반환의 `>= 0` → `> 0`)는 review2 에서 그 판정 자체를 없앴으므로 대상이 없음 — 부호 판정은 finNonNegative 한 곳.

## 로트 2a 기존 finfilter 변이 재실행(새 코드 기준)

- 원문: `lot2a-na-rerun-old-finfilter.txt` — 리뷰 수리 **전** 코드 기준으로 돌림(수리 뒤 재실행 안 함).
- M10~M19 · M29 · M30 · M32 · M33 · M35 CAUGHT. M33 은 이전과 같이 panic 동반.
- M31(「유동부채 ≤ 0 통과」를 제외로) 은 규칙이 바뀌어 대상 문자열이 없음 → SKIP. 같은 자리를 N8 이 대신 고정함.
