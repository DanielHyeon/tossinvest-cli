## 1. 고정과 증거

- [x] 1.1 `capture_change_base.py` 로 base commit 을 고정한다.
  - 근거: 제안 단계 고정 `be90ea3e7` → origin/main 병합 뒤 `13af6c2e2` 로 재고정(단독 커밋 `2e69ba4f6`, 사유·귀속 실측 `review.md` 「구현 재개」).
- [x] 1.2 본문을 고칠 함수(옵션을 읽는 실행 함수, `selectionRuleFor`, `validateRunFlags` 중 실제로 고치는 것)의 편집 전 AST 로 Function Logic Map·Branch Test Map 번들을 만든다. `probe.cycle` 본문은 고치지 않는다(D1) — 고쳐야 하면 멈추고 보고한다.
  - 근거: 편집 전 AST 로 `analysis/function-logic/tools-a128-jev-shadow-probe--{runcommandwithoptions,selectionrulefor}/` 번들 작성(커밋 af04fa2af, 편집 전 분기 21·0). `probe.cycle` 본문 무편집. `runCommandWithOptions` 는 a166 census 고정 대상이라 shapes.json 키 하나 갱신(Manager 승인, `review.md`).
- [x] 1.3 `rankingType`·`selectionRuleFor`·선택 규칙 문자열을 읽는 자리를 저장소 전체에서 다시 세어 기록한다(다른 브랜치의 a184 신호 도구 포함).
  - 근거: `analysis/reader-census-1.3.md`(rg + CodeGraph + a184 브랜치 `git grep`; a184 `ledger.go:40` 이 기본 random45 이름을 대조).

## 2. 구현 (RED → GREEN)

- [x] 2.1 실패 시험을 먼저 쓴다: 기본 실행의 랭킹 요청 type·규칙 이름(풀 30, 45)·입력 상태 `ranking_type` 불변, `TOP_GAINERS` 실행의 요청 type·규칙 이름·`ranking_type`, 모르는 값·소문자·빈 값 거절과 요청 0회.
  - 근거: `a188_ranking_test.go` 5개 + 기본 바이트 골든. RED 원문 `analysis/tdd/red-2.1.txt`(실패 4, 고정 통과 2).
- [x] 2.2 `--ranking` 옵션과 검사, 순위 변수, 규칙 이름을 구현한다. 값을 바꾸는 시험은 병렬로 돌리지 않고 끝에 되돌린다.
  - 근거: `ranking.go`(허용값 표·`validateRanking`·`var rankingType`), `main.go` 플래그·검사·대입, `selection.go` 낱말. 값을 바꾸는 시험은 비병렬 + `t.Cleanup` 복원. GREEN 원문 `analysis/tdd/green-2.2.txt`.
- [x] 2.3 편집 뒤 Function Logic Map 재생성과 `check_analysis.py --change a188-us-gainers-ranking-exploration` 통과.
  - 근거: 편집 뒤 AST 재생성(분기 22·0), FLM 「편집 뒤」·BTM 갱신, `check_analysis.py --change a188-us-gainers-ranking-exploration` rc 0(「evidence complete or diff-proven exempt」).

- [x] 2.4 적대 리뷰 r1 처분(design 추록 D2' · D6): 순위별 duration 표, rig mock 의 금지 조합 400, 기본 아닌 순위의 `--out` 필수, 문구 · 도움말 · 로그 · `screen.go` 주석을 표에서, 하네스 경로 유도, FLM 대응표 B1~B6 보완. RED → GREEN → 변이 재실행.
  - 근거: RED `analysis/tdd/red-2.4.txt`(실패 4) → GREEN `green-2.4.txt`(11 PASS), FLM 3 번들(runCommandWithOptions·selectionRuleFor·newOfficialMock) check_analysis rc 0, census 같은 키 재갱신(`census-repair/*-r1.txt`), 변이 9/9 CAUGHT(`mutation-3.1-r1.txt`), 검증 `verify-3.2-r1.txt`, 처분 표 `review.md` 「적대 리뷰 r1 처분」(nit 6 은 기록만).

## 3. 검증

- [x] 3.1 사본 변이(무변이 대조군 GREEN 먼저): 기본 이름이 바뀜, 급상승 이름이 기본과 같아짐, 옵션 검사 삭제, 기본값이 급상승으로 바뀜. 원문을 `analysis/` 에 남긴다.
  - 근거: 하네스 `analysis/harness/mutate.py`(저장소 밖 사본 `/tmp/claude-1000/a188-mut-<pid>/`, 전용 GOCACHE, `-trimpath`), 원문 `analysis/mutation-3.1.txt` — 대조군 GREEN, 변이 6(요구 4 + 변수 초기값·대입 삭제) 전부 CAUGHT, 원복 뒤 GREEN. `-trimpath` 에서는 static_test.go 5개가 소스 경로를 못 찾으므로 시험 범위를 a188 시험·`TestSelectionSeedReproduces` 로 한정.
- [x] 3.2 `go test ./tools/a128-jev-shadow-probe/...`, vet, gofmt, strict validate, PM check 원문을 기록한다. 이 패키지의 base 기존 실패 2건(`TestImportsStayInsideTheAllowlist`, `TestNoMutatingOrAccountSurfaceIsNamed`)은 그대로 두고 그 외 FAIL 0 을 확인한다. 전체 gate 는 사용자가 요청할 때만 실행한다.
  - 근거: `analysis/verify-3.2.txt` — 패키지 시험 + `internal/accountbudgetruntime` ok, FAIL 0. base 기존 실패 2건은 병합 뒤 둘 다 PASS(main 에서 static_test.go 가 바뀜). vet·gofmt 출력 0, strict validate valid, PM check current, check_analysis rc 0. 전체 gate 는 안 돌림.
- [x] 3.3 다른 계열 모델 리뷰를 받고 처리 결과를 `review.md` 에 기록한다. 변이 원장·다중 적대 리뷰의 전면 적용은 비례 원칙에 따라 하지 않는다(주문·사이징·Guardian 경로가 아닌 측정 도구) — a184 입력 보호에 해당하는 기본 경로 불변만 변이로 본다. — 근거: `review.md` 「적대 리뷰 r1 처분」·「gstack 리뷰 처분」 표(코드 `484cdaa8b`, 변이 11/11 CAUGHT); 다른 계열 모델은 `not-applicable`(외부 전송 0 — Claude 적대 리뷰 · gstack 리뷰로 갈음).
- [x] 3.4 Manager 가 diff 와 시험 원문을 재검증한다. — 근거: `review.md` 「Manager 독립 검증(2026-12-06, HEAD 9ca065f76)」(구현자 재실행 일치, 판정 코드 단계 완료; 4.x 는 사람 승인 대기).

## 4. 5세션 탐색 (사람 승인 뒤)

> **보류(사용자 결정 2026-12-06 「b」)**: 4.x 는 D2 판정(12-24 19:00Z 뒤 1회) 뒤에 재개함. 근거 — 같은 날 결정 「1b」(US 타이머 재가동 안 함)와 D2 판정 조건 보존(4단계는 기존 US 거래대금 인스턴스도 켬), a231(a128-s5) 착지와 고정 바이너리 재빌드를 한 번에, 장중 엔진 키 부담 회피. 재개 조건: D2 판정 완료 → a231 main 착지 → a188 main 착지 → 재빌드 선행 조건(a128 issues.md §1 (a)(b)(c)) 확인 뒤 한 번 재빌드 → 4.1 부터. 연말 휴장(12-24 조기 폐장 · 12-25 휴장)으로 5세션은 12-26 이후 — 얇은 거래 기간이라는 한계를 보고서에 적음.

- [ ] 4.1 급상승 단위 파일 초안과 가동·종료 절차를 문서로 쓴다. 전용 고정 바이너리 · 단위별 `A128_PROBE_BIN` drop-in · `--config-dir` · `--out` 절대경로(기본 원장과 다름)를 명시하고(design 추록 2), 첫 세션의 `1d` 「당일 등락」 확인 방법(원장에 `rankedAt` 이 안 남음)을 적는다. 공용 고정 바이너리는 재빌드하지 않는다. 해당 5세션의 미국 달력(휴장·조기 폐장)을 확인한다.
- [ ] 4.2 사람 승인 뒤 main 에 반영하고 두 미국 타이머를 켠다. 한국 단위는 건드리지 않는다.
- [ ] 4.3 첫 세션 뒤 급상승(`1d`) 상위의 `price.changeRate` 가 당일 등락인지 대조(design D2', 당일 의미가 아니면 멈춤), 엔진 로그의 429·401, 두 원장의 회차 수·규칙 이름·수집 시간, 급상승 상위 100 의 주가 분포를 기록한다. 엔진 쪽 새 429·401 이 늘면 급상승 인스턴스를 끄고 보고한다.
- [ ] 4.4 5세션 뒤 두 타이머를 끄고 탐색 보고서를 1회 쓴다(design D5). 수익성 결론은 기억에 저장하지 않는다.
- [ ] 4.5 PM check, strict validate, archive 와 Story 경로 동기화.
