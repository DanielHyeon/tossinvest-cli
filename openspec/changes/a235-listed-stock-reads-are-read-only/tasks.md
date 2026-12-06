# a235 Tasks

> 생산 코드는 새 파일 `internal/official/listed_stocks_reads.go` 하나. **기존 Go 함수 본문 · 기존 타입을 고쳐야 하면 멈추고 Manager 에게 보고.**
> 실 호출(공식 API) 금지 — 4 는 사람 승인 뒤에만. `mutating: true` 명령 · 운영 config · 저널 · 컨테이너 · 타이머 접근 금지.
> 리뷰 최대 2회, 새 가드 · 정책은 구현하지 말고 보고. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.

## 1. 계약과 증거

- [x] 1.1 Manager OpenSpec(proposal · design · spec · tasks), 기존 GET 경로 AST 산출물 3개(`analysis/ast-evidence/`).
- [x] 1.2 Story `STORY-TOS-a235` 등록(FEAT 는 `docs/WORKFLOW.md` PM 계층 · a233 선례를 따라 고른다), registry · tracker 재생성.
- [x] 1.3 `openspec validate a235-listed-stock-reads-are-read-only --strict` rc 0(파이프 없이 rc 로 판정).
- [ ] 1.4 사람 확인: 둘째 메서드(`StockDetails` — 발행주식수)를 이 change 에 넣는 것(Manager 가 요청해 둠 — 답이 「빼라」면 그 메서드와 시험을 뺀다).

## 2. RED → GREEN

- [x] 2.1 RED: design D1(정상 · 요청 전 거절 · required 위반) · D2 ①②③ · D3 시험을 먼저 쓰고 실패 출력을 `analysis/tdd/red.txt` 에 남긴다
      (컴파일 실패도 RED 다 — 원문 그대로, `rtk proxy` 로 잘리지 않게).
- [x] 2.2 GREEN: 최소 구현, 한글 주석(의도 · 명사형 종결). 출력 `analysis/tdd/green.txt`.
- [x] 2.3 선택 시험(design D5) · `go vet` · `gofmt -l` 결과를 `analysis/verify/` 에 원문으로.

## 3. 검증

- [x] 3.1 구현자 gstack `review`(최대 2회) — 처분을 `review.md` 에.
- [ ] 3.2 Manager 독립 검증(시험 재실행 · 사본 변이, design D5) — `review.md`.
- [x] 3.3 `issues.md`: 실응답 미대조 항목, 모르는 종목 응답 계약 미측정, required 엄격 검사가 거절할 수 있는 정상 입력, 읽기 전용 못의 범위(이 파일).

## 4. 실응답 대조 — 사람 승인 뒤

- [ ] 4.1 승인 범위(호출 수 · 시각) 기록 → design D4 대로 4회 이내 실행, 원문 저장, 원문 재생 시험 추가. 승인이 없으면 사람 결정대로 표지를 남긴다.

## 5. 종결

- [ ] 5.1 커밋 · push → origin/main merge → 완료 게이트 → archive → Story 경로 · PM sync(Opus). main `--no-ff` 병합은 Manager.
- [ ] 5.2 a233 에 알림: `design.md` 58 행 정정(목록은 `stocks/all`, 발행주식수는 `stocks`), `officialReader` · 화이트리스트에 두 메서드 추가.
