# L1 Manager 확인(2026-12-18, 대상 `bcd89280d`)

- 커밋 셋(`a3d564eb3` 코드 · `c72a66e86` 시험 · `bcd89280d` 기록), 원격 = HEAD, 워크트리 깨끗.
- 생산 변경 8 파일 — 새 파일 4(`internal/console/a241_pretrade*.go` 셋 · `cmd/tossctl/a241_pretrade_reads.go`), 기존 4(`cmd/tossctl/console.go` +27 · `internal/console/console.go` +7 · `pages.go` 1 · `templates.go` +9).
  High-risk 폴더(`internal/app` · `costs` · `execgw` · `trading` · `journal` · `official` · `hybrid`) 변경 0.
- 새 route 는 `/buy-check` 하나, `session0(readOnly(...))` 로 감쌈. 새 파일에 주문 · 설정 쓰기 호출 없음(`Place` · `Execute` · `WriteFile` · `Save` 검색 — 시험 이름 외 0).
- Manager 재실행(메모리 상한 8G, `-timeout 30m`): 무태그 `internal/console` · `cmd/tossctl` · `internal/accountbudgetruntime`(a166 census) ok, 태그 `tossos_testseams` 의 console · cmd/tossctl ok,
  `go vet` rc 0, `gofmt -l` 빈 출력, `A241` 이름 시험 PASS 36.
- 화면 캡처 `screens/kr-390.png` · `us-390.png` 을 직접 봄: 「주의 — 하루 평균 폭의 2.3배를 이미 씀」 · 추격 한도 · 처음 손절 −3% · 본전 · 추적 하한 설명(US 는 본전 × 1.007 무장 반영) · 「1회 상한」 · 「하루 누적 상한」 안내 ·
  US 환율 실패 때 원화 칸과 상한 비교 「계산 불가」 · 적정가 「계산 불가 — 재무 자료 경로 없음」. 주문 버튼 없음.
- 안 한 것: 엔진 패키지 전체(콘솔을 import 하지 않음 — 저장소 전체 시험은 L3 뒤 최종 트리에서), 실기 휴대폰 확인(L4), US 장중 일봉의 「오늘 봉」 실측(오늘 밤 US 장중에 Manager 가 읽기 전용으로 한 번).
