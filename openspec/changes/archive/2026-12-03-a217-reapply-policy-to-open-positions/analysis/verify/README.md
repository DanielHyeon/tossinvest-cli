# a217 4.3 콘솔 실측 (규칙 13) — 2026-12-03, HEAD `92c78b9c3`(생산 Go = GREEN `e21057b1c`)

**판정: 통과.** 콘솔 오류 0 · 예외 0 · Log 오류 0 · 실패 요청 0 · 4xx/5xx 응답 0(`out/summary.json` 의 `events`).

## 방법
- `run_console_verify.sh`: `git archive HEAD` 사본 + `console_verify_main.go.txt`(→ `tools/a217consoleverify/main.go`)로
  (1) 임시 `--config-dir`(0700)에 합성 저널을 만들고(공개 journal API · 편입 6 행 + 엔진 진입 1 행, 실제 판정 2 건) **실제**
  `PositionPolicyCommandService` 를 **실제** loopback RPC(`StartPositionPolicyCommandServer`)로 띄움, (2) **실제** `tossctl console` 바이너리를
  같은 `--config-dir` 로 띄움(HOME · XDG_* · TOSSOS_DATA_DIR 임시, OpenAPI 키 빈 값 — testenv.Env 와 같은 격리),
  (3) `cdp_verify.mjs` 가 헤드리스 Chrome(DevTools 프로토콜)으로 session URL → `/position-management` → REAPPLY preview 두 번을 누르고
  화면 글 · 폼 · 콘솔 · 네트워크를 기록.
- 누른 것: session 진입, 「지금 이 정책으로 바꾸기 · 하이브리드 50」(217004), 「… · 균형형」(217005) **preview** 만(capability 발급, 쓰기 없음).
  누르지 않은 것: apply · 주문 · 토글 · 승인 · 해제 · 격리 해제 전부. 운영 콘솔 · 저널 · config · 컨테이너 · 토큰 무접근(브로커 조회는 키 없음으로 실패 상태).
- 엔진 쪽은 관측 루프 · 브로커 없이 command service 만 띄운 합성 구성임(엔진 전체 기동 아님 — 실측 범위 밖).

## 관측(`out/summary.json`, 스크린숏 `out/*.png`)
| 행 | 버튼 | 사유 줄 |
|---|---|---|
| 217001 편입 HYBRID_50 +3.1% | 균형형 · 러너형 · 보호선만 · 익절 없음(하이브리드 50 사본) · 자동관리 해제 | — |
| 217002 편입 HYBRID_50 고점 +7% | 러너형 · 사본 · 해제 (균형형 없음) | 고점이 균형형 최종 익절 지점(+6.0%)을 넘어 재적용 불가 — 현재 정책 유지 |
| 217003 편입 사본 | 러너형 · 해제 | 보호선만 사본 행 — 하이브리드 50 · 균형형으로는 되돌릴 수 없음(러너형 또는 해제 → 재편입만) |
| 217004 편입 BALANCED rung2 | 러너형 · 하이브리드 50 · 사본 · 해제 | — |
| 217005 편입 HYBRID_50(실제 판정, 관측 10050) | 균형형 · 러너형 · 사본 · 해제 | — |
| 217006 편입 RATCHET | 해제 | 재적용 불가 — 정책 ID 없는 RATCHET 편입 포지션은 해제 후 재편입 |
| 217007 엔진 진입 LADDER | 없음 | 개시 때 정한 정책으로 끝까지 관리됨 |

- 어떤 행에도 OVERRIDE · INHERIT(「공통 정책 상속」 · 정책 이름만의) 버튼 없음. 자유 입력 0(text · number · textarea · select · contenteditable).
- 하향 preview(217004 → 하이브리드 50): 「현재 10200 · 새 정책 계산 10120 · 이 선택으로 적용 10200」, 「3 단계 → 2 단계」, 폼 둘 —
  `보호선 유지하고 적용 (10200)`(체크박스 없음) / `3초 확인 후 보호선 낮춰 적용 (10120)`(체크박스 `confirm`). 문구 입력 없음. 관측가 없음 문구.
- 경고 preview(217005 → 균형형): 「적용하면 다음 관측 주기에 잔량 전량이 손절 매도될 수 있음(기준: 저장된 마지막 관측가 10050)」, 하향 없음 → 폼 하나.
- 빈 effective 의 「저장된 정책 없음」은 이 합성 구성에 해당 행이 없어 브라우저로 보지 않음 — 콘솔 단위 시험(`TestA217PositionManagementDrawsOnlyEffectivePolicyCommands` 의 엔진 진입 행)이 고정.

## 4.4 재실측(짧게 — 구현 리뷰 r1 R1 · gstack GS1 뒤, HEAD `c3181096f`, `A217_SHORT=1` → `out-4.4/`)
- 두 화면만: `/position-management` 목록과 217004 하향 preview. 누른 것은 preview 버튼 하나(쓰기 없음). apply · 주문 · 토글 · 승인 버튼은 누르지 않음.
- 콘솔 오류 · 예외 · Log 오류 · 실패 요청 · 4xx/5xx 모두 0.
- 217008(v10 증거를 비운 옛 편입 행): 재적용 버튼 없음(해제만) · 사유 「판정 기록이 없는 옛 행 — 재적용 불가, 해제 · 재편입 사용」.
- 하향 위험 문구: 「보호선을 10200 → 10120 로 낮춘다」(값은 하향 preview 의 `Lower.Before.Baseline` · `Lower.AppliedProtection` — 이 합성 구성에서는
  두 preview 사이에 행이 안 움직여 유지 preview 값과 같음. 값이 다를 때의 출처는 `TestA217LowerWarningUsesTheLowerPreviewBaseline` 이 고정).
