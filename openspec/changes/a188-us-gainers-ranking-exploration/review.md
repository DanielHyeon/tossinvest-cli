# Review

## 제안 단계 기록 (Manager, 2026-11-13)

- 계기: 사용자와 미국·한국 전략 분리 검토 중, 로스 카메론식 원본 조건이 지금 미국 표본에서 0건임을 확인함. 사용자 결정 「일주일만 재서 검토」.
- memory recall: ai-memory 는 관련 결정·함정 페이지 없음(세션 발췌만). Hindsight 는 이번에 조회하지 않음 — 그 채널은 안 봤음.
- 근거 수치의 출처(스크래치 계산, 저장소에 커밋하지 않음): 미국 표본 주가 분포·원본 조건 통과 건수·거래량 배수 분포·28건 재현. 프로브 원장과 공식 1분봉(둘째 키, 553회, 2026-11-13 01:11~01:24 KST)으로 계산함. 사후에 고른 탐색 수치임.
- 수수료 0.1% 는 a185 3.4 실측(2026-11-13 01:34 KST). 환전 비용 0 은 사용자 진술이고 실측이 아님.
- 편집 전 AST 5개를 먼저 만들고 design Context 를 거기서 옮김(`analysis/pre-edit-ast/`, base `be90ea3e7`).
- not-applicable: 변이 원장·다중 적대 리뷰의 전면 적용(측정 도구, 주문 경로 아님). 기본 경로 불변만 변이와 다른 계열 리뷰로 봄.

## 구현 재개 — 병합과 base 재고정 (Opus 구현자, 2026-12-06)

- 재개 지시: 사용자 「진행」(2026-12-06), Manager 배정. 코드 단계(1.x·2.x·3.1·3.2)만.
- 병합: `git merge origin/main`(6bd2f0e5e) → 병합 커밋 `13af6c2e2`. 충돌은 PM 생성물 5개뿐 — `docs/pm/portfolio/_registry.yaml`·`features/FEAT-TOS-006.yaml` 는 main 목록 + a188 하나, `docs/pm/generated/*` 3개는 `generate_master_tracker.py` 로 재생성(`--check` rc 0).
- base 재고정 사유(WORKFLOW 「사람 승인 base 재고정」 1~3):
  1. 귀속 실측 — 옛 base `be90ea3e7` 이후 이 change 디렉터리를 만진 비병합 커밋 2개(`9392cc68c`, `2df79c5cb`)의 `.go` 변경 수는 각각 0. 자기 Go 커밋 0.
  2. 옛 base 에서 `check_analysis.py --change a188-us-gainers-ranking-exploration` rc 1 — required 144, 창 안 882 커밋이 전부 base 뒤 착지한 형제 change 몫(첫 줄: 「base be90ea3e7ed6 → working tree … required 144 function(s) — judged at HEAD 13af6c2e24f6」).
  3. 승인 — Manager 지시(2026-12-06) 「base-commit.txt 는 병합 뒤 HEAD 기준으로 다시 고정해야 하면 그 사유를 review.md 에 적는다」. 새 base 는 병합 커밋 `13af6c2e2`, `base-commit.txt` 단독 커밋으로 남김.
- 편집 전 AST 재생성(병합 HEAD `13af6c2e2`): `analysis/pre-edit-ast/` 의 5개(probe-cycle·selectionrulefor·validaterunflags·resolveprofileoutput·validateprofileoutput)와 바이트 동일(`cmp`). design 의 줄 번호(collect.go:82·361·463, selection.go:229-230, main.go:236)는 병합 뒤에도 같음.
