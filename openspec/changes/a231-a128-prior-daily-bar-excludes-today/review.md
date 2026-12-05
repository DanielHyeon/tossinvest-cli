# Review — a231

## 1. Manager freeze 리뷰 r1 (2026-12-06, light)

- 사용자 지시 2026-12-06 「이 부분 수정」(a128 일봉 경계 결함).
- 근거: a128 issues.md §1 · a169 design §4.2(KR 영수증 7,406 개). `dailyFeatures` 분기는 Manager 가 만든 편집 전 AST(분기 6 · return 5)
  에서 옮김 — 정본 번들은 tasks 1.2.
- 결정: D1 현지 자정 경계, D2 `a128-s5`, D3 배포 분리(D2 판정 뒤 재빌드). US 표기는 미실측이라 2.2 가 GREEN 의 전제.
- 판정: freeze. 열린 질문: US 일봉 · 지수 일봉 표기(2.2 에서 답).
