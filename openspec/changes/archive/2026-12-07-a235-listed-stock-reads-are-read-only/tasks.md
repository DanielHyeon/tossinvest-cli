# a235 Tasks

> 생산 코드는 새 파일 `internal/official/listed_stocks_reads.go` 하나. **기존 Go 함수 본문 · 기존 타입을 고쳐야 하면 멈추고 Manager 에게 보고.**
> 실 호출(공식 API) 금지 — 4 는 사람 승인 뒤에만. `mutating: true` 명령 · 운영 config · 저널 · 컨테이너 · 타이머 접근 금지.
> 리뷰 최대 2회, 새 가드 · 정책은 구현하지 말고 보고. design 전제가 틀리면 문서를 고치지 말고 보고. 로그는 worktree 밖.

## 1. 계약과 증거

- [x] 1.1 Manager OpenSpec(proposal · design · spec · tasks), 기존 GET 경로 AST 산출물 3개(`analysis/ast-evidence/`).
- [x] 1.2 Story `STORY-TOS-a235` 등록(FEAT 는 `docs/WORKFLOW.md` PM 계층 · a233 선례를 따라 고른다), registry · tracker 재생성.
- [x] 1.3 `openspec validate a235-listed-stock-reads-are-read-only --strict` rc 0(파이프 없이 rc 로 판정).
- [x] 1.4 사람 확인: 둘째 메서드(`StockDetails` — 발행주식수)를 이 change 에 넣는 것 — **포함**(2026-12-07 넷째 답 1번, 원문: 「포함 — 단 읽기 전용임을
      시험으로 박고, 값이 없거나 0이면 결측으로 표시(0으로 채우지 말 것), 화이트리스트 심볼 목록은 시험에 고정」). 조건 셋은 design D1 「발행주식수 결측」 · D2 에 옮김.

## 2. RED → GREEN

- [x] 2.1 RED: design D1(정상 · 요청 전 거절 · required 위반) · D2 ①②③ · D3 시험을 먼저 쓰고 실패 출력을 `analysis/tdd/red.txt` 에 남긴다
      (컴파일 실패도 RED 다 — 원문 그대로, `rtk proxy` 로 잘리지 않게).
- [x] 2.2 GREEN: 최소 구현, 한글 주석(의도 · 명사형 종결). 출력 `analysis/tdd/green.txt`.
- [x] 2.3 선택 시험(design D5) · `go vet` · `gofmt -l` 결과를 `analysis/verify/` 에 원문으로.

- [x] 2.4 발행주식수 결측(design D1, 넷째 답 1번): RED(`analysis/tdd/red-missing-shares.txt`) → GREEN(`green-missing-shares.txt`). spec 시나리오
      「Missing or zero shares outstanding is marked, not zero-filled」 · 결측/값 있음 표(키 없음 · null · `""` · `"0"` · `"0.0"` · `"000"` · `"-5"` · `"1e5"` · `" 5"` · `"abc"`
      대 `"1"` · `"5969782550"` · `"0.5"` · `"10"`) · D2 ① `var` 이름 둘 · 허용 목록이 시험 리터럴임. 기존 「`sharesOutstanding` 키 없음 = 묶음 실패」 시험은 새 계약으로 바꾼다.
      변이(design D5 결측 줄) 전부 CAUGHT, `analysis/verify/mutation.txt` 갱신.

## 3. 검증

- [x] 3.1 구현자 gstack `review`(최대 2회) — 처분을 `review.md` 에.
- [x] 3.2 Manager 독립 검증(시험 재실행 · 사본 변이, design D5) — `review.md`.
- [x] 3.3 `issues.md`: 실응답 미대조 항목, 모르는 종목 응답 계약 미측정, required 엄격 검사가 거절할 수 있는 정상 입력, 읽기 전용 못의 범위(이 파일).

## 4. 실응답 대조 — 사람 승인 뒤

- [x] 4.1 승인 범위 기록됨(design D4 「승인 기록」 — 4회, 재시도 포함 총 6, 2026-12-07 09:00 KST 이후) → 실행, 원문 저장, 원문 재생 시험 추가, 발행주식수 결측 행 수 기록.

## 5. 종결

- [x] 5.0 외부 리뷰 1회(넷째 답 6번 — 원문 「archive·main 병합 전에는 1회 필수」): Codex(`codex exec … </dev/null`)로 이 change 의 diff 를 리뷰, 처분을 `review.md` 에.
- [x] 5.1 커밋 · push → origin/main merge → 완료 게이트(로컬) → archive → Story 경로 · PM sync(Opus). main `--no-ff` 병합은 Manager.
      CI(넷째 답 3번 — 원문 「포함하되 조건부 — 그 저장소에 실제 도는 워크플로가 있을 때만. 없으면 로컬 게이트로 닫고 "CI 없음"을 review.md에 명시」):
      `ci.yml` 은 main push · pull_request 에서 돈다(2026-12-07 08:32 실측) → main 병합 push 뒤 그 run 의 결론을 `review.md` 에 적는다.
      — origin/main(1f656cda5) 병합 `a492da9bc`(PM registry · generated 충돌만, 코드 충돌 0) · 착지 기록 불가(`--record-landing` rc 1, 고정 번들 0) ·
        ⑤ required 0 · review.md 「Function Logic Map: not-applicable」. 게이트 · archive · push 결과는 이 체크 뒤 커밋에 기록(게이트 2단계가 이 줄도 셈).
        CI run 결론 기록은 main 병합 push 뒤 Manager 몫(archive 뒤라 이 change 의 gate 밖).
- [x] 5.2 a233 에 알림: `design.md` 58 행 정정(목록은 `stocks/all`, 발행주식수는 `stocks`), `officialReader` · 화이트리스트에 두 메서드 추가.
