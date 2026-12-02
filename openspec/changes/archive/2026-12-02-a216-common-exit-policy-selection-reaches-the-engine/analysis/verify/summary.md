# a216 4.3 콘솔 실측 (규칙 13) — 2026-12-02, HEAD `eaa7c2b4a`

**판정: 통과.** 세 값 · 두 안내 · floor-only 한 줄 · 2×2 버튼 · 선택 머리글 · preview 의 실제 before/floor-only · 설정 요약이 설계대로 그려졌고, 콘솔 오류 · 실패 요청(HTTP ≥ 400 · loadingFailed) **0**. 운영 파일 mtime **불변**.

## 환경 (운영 콘솔 아님)
- 바이너리: 이 worktree 의 `go build ./cmd/tossctl`. `HOME` · `XDG_*` · `TOSSOS_DATA_DIR` 를 전부 임시 디렉터리로(`harness/env.sh.txt`), `--config-dir <임시>`, 포트 37916(loopback).
- 임시 config(`harness/temp-config.json`): 공통 정책 `COMMON_LADDER_HYBRID_50`, 편입 켜짐 · `floor_only_exit=true`.
- 임시 최적화 DB 에 이력 desired `COMMON_LADDER_BALANCED` 를 훅 없이 직접 적용(`harness/seed.go.txt` — config 무접촉).
- 엔진 대신 읽기 RPC 만 띄우는 실측 도구(`harness/fakeruntime.go.txt`, `engine.StartPositionPolicyRuntimeServer`, 공통 정책 빈 값 = RATCHET, Known=true). 주문 · 저널 없음.
- 브라우저: 헤드리스 Chrome 158 을 CDP 로 몬 node 스크립트(`harness/cdp.mjs`). agent-browser · 브라우저 MCP 는 이 환경에 없음(chrome-devtools MCP 연결 실패) — 같은 판정(콘솔 오류 · 실패 요청 · DOM · 스크린샷)을 CDP 로 냄.
- **누른 것**: preview 폼 제출 2 회(HYBRID_50 · RUNNER — 읽기 전용 검토 단계, 임시 DB 에 후보 행만 생김). **누르지 않은 것**: 적용(승인) 버튼 · 주문 · 토글 · 다른 승인 버튼 전부. 그래서 실측에서 config 쓰기는 0(임시 audit 파일도 생기지 않음) — 적용 경로는 시험 1~6 이 실제 Store 로 덮음.

## 관찰 (`cdp-result.json`)
| 항목 | 기대(design) | 관찰 |
|---|---|---|
| 콘솔 선택 · Desired | 이력 BALANCED | 균형형 · COMMON_LADDER_BALANCED |
| 다음 기동 값(config) | HYBRID_50 | 하이브리드 50 · COMMON_LADDER_HYBRID_50 |
| 실행 중 엔진 값 · Effective | 엔진 빈 값 = RATCHET | 기존 RATCHET 유지 |
| config ≠ 엔진 안내 | 있음 | 「다음 엔진 기동부터 적용 — … 엔진 정지 동안 손절 없음 …」 |
| 이력 ≠ config 안내 | 있음(두 단계) | 「콘솔 선택(BALANCED)과 다음 기동 값(HYBRID_50)이 다름 — … 먼저 HYBRID_50 를 적용해 맞춘 뒤 BALANCED 를 적용(두 단계).」 |
| floor-only(카드) | HYBRID_50 에서 유효 | 「floor-only 유효 — …HYBRID_50 의 보호선 사본」 |
| 버튼 BALANCED | 비선택 · 비활성 | disabled, 「이미 콘솔 선택 — 엔진에 넣으려면 먼저 다음 기동 값을 적용」 |
| 버튼 HYBRID_50 | 선택 · 활성 | enabled, 「다음 기동 값 — 콘솔 선택과 맞추기 위해 적용」 |
| 버튼 RUNNER | 비선택 · 활성 | enabled, 「이 preset 선택 · 미리보기」 |
| 표 머리글 | HYBRID_50 만 「현재 선택(config · 다음 기동 값)」 | 같음(1 개) |
| preview HYBRID_50 | 실제 before HYBRID_50 · config 불변 | 「COMMON_LADDER_HYBRID_50 · config 불변 — 이력만 맞춤」, floor-only 유효 |
| preview RUNNER | 실제 before HYBRID_50 | 「COMMON_LADDER_HYBRID_50」, floor-only 유효(RUNNER 사본) |
| preview 컨트롤 | checkbox 1 · button 1 | 둘 다 1 |
| 설정 요약 | config 값 | 「공통 익절 정책 COMMON_LADDER_HYBRID_50」 |
| 콘솔 오류 · 실패 요청 | 0 | `errors: []` |

스크린샷: `optimization-exit-protection.png`(카드 · 안내 · 표), `preview-COMMON_LADDER_HYBRID_50.png`, `preview-COMMON_LADDER_RUNNER.png`.

## 운영 파일 불변 (stat 만 — 내용은 읽지 않음)
`prod-mtime-before.txt` / `prod-mtime-after.txt`: `~/.config/tossctl/audit.log` · `~/.local/share/tossos/audit.log` · `~/.config/tossctl/config.json` · `~/.config/tossctl/optimization-control.db` 의 mtime · 크기가 전후 같음(diff 0).

## 남은 것 / 한계
- 화면의 접근성 · 모션 규칙 점검(규칙 12)은 하지 않음 — 이 change 는 문구 · 줄 추가뿐(새 컨트롤 0).
- `콘솔 로그`의 「성과 DB 없음」 · 전략 요약의 「control plane 에 붙어 있지 않다」 는 임시 환경(엔진 lifecycle endpoint · 성과 DB 없음) 때문 — a216 무관.
- 세션 토큰은 `console.log` 에서 가림.
