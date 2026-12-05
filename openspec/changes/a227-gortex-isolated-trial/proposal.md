# a227 — Gortex 격리 시험: CodeGraphContext 빈 슬롯을 채울 가치가 있는지 잰다

## Why

SDD 4단계 「관련 문맥 · 누락 후보」 슬롯은 CodeGraphContext(CGC) 몫이었는데, CGC 는 2026-12-02 부터 미가동이다. 원인은 공유 Kùzu 잠금이었고, 가동 중 유효 포착은 2/56 이었다(`docs/WORKFLOW.md` 「CodeGraphContext 현재 상태」).
사용자 「codegraphcontext 대신 Gortex 사용을 검토 해줘」 → Manager 검토 → 「1번으로 진행해」 → 증거 → **「1번 승인 Gortex」**(2026-12-05: v0.64.12 바이너리 다운로드 · 격리 설치 · 측정, 서명은 체크섬 두 출처 대조만).

1단계 증거(`analysis/evidence.md`, 설치 0)의 판정은 **조건부 설치 가능**이다.
- 라이선스는 Apache-2.0(2026-05-23 재라이선스)이다.
- Gortex 자체 GHSA 11건은 모두 v0.64.12 이하에서 고쳐졌고, 의존 모듈 344개의 OSV 조회는 0건이다.
- 텔레메트리는 기본 OFF 이고 기본 전송 엔드포인트가 없다.
- 설치 · init 없이 embedded MCP 를 띄울 수 있다.
- 위험: v0.64.12 의 embedded stdio 는 operator 자세라 `.git` · 에이전트 설정을 지키는 쓰기 가드가 적용되지 않는다. 그래서 쓰기 도구 차단이 필수다.

**v4 확장(2026-12-05):** 원 요청은 CGC 대비 비교였는데 v3 측정은 CodeGraph 대비였다(Manager 설계 오류). 사용자 「CodegraphContext와 비교 하라고 했던건데」 → 재질의 → **「1번으로 진행해」(cgc 를 격리 HOME · 새 Kùzu DB 로 측정, cgc 실행 승인)**. 판정 기준선을 CGC 0.6.13 으로 다시 등록한다(design D8 ~ D11). 공유 DB `~/.codegraphcontext/global` 은 열지도 쓰지도 않는다.

## What Changes

- 저장소 밖 전용 디렉터리 `/home/daniel/a227-gortex` 에 Gortex v0.64.12 를 격리해 둔다. 실행은 bwrap `--unshare-all`(네트워크 · PID · IPC 분리)로 하고, 필요한 경로만 읽기 전용으로 연다(소켓 · `$HOME` 비노출, design D1 · V2 · V6). `env -i` 로 환경을 비운다. 읽기 도구 allowlist 만 쓰고 install · init · daemon 은 쓰지 않는다.
- 고정 SHA 의 TossOS 사본(`git archive`)을 색인한다. 원본 체크아웃과 전역 설정은 변경 0 이어야 하고, 설치 전후 점검으로 잰다.
- 정답 세트를 만든다. High-risk 패키지에서 고른 함수 표본의 Go 호출 엣지(호출자 · 피호출자)와 인터페이스 구현 엣지를 `go/types` 로 뽑는다. 하네스는 표준 라이브러리만 쓴다.
- 그 정답에 대해 Gortex v0.64.12(typecheck 모드, callgraph 모드)와 CodeGraph 1.6.7 의 재현율 · 정밀도를 비교한다. 색인 시간 · 디스크 · 메모리도 잰다.
- 결과 보고서를 쓰고, 사용자 결정 선택지(채택 change 열기 · 보류 · CGC 무대체 은퇴)를 제시한다.

## Impact

- 생산 코드 · 시험 · config · 스키마 · 게이트 diff 는 0 이다. 저장소에는 이 change 디렉터리만 더해진다(문서, 측정 하네스, 측정 원문). 하네스 Go 소스는 `go ./...` 가 무시하는 `_harness/` 아래에 둔다.
- 저장소 밖 영향: `/home/daniel/a227-gortex`(10 GB 상한), `~/go/pkg/mod` 읽기만, 네트워크는 다운로드 1회(GitHub 릴리스)뿐이다.
- 안전 불변식: 주문 · 계좌 · 운영 경로를 건드리지 않는다. 실행되는 저장소 코드는 `go list` 컴파일 뿐이다(go:generate 0 · cgo 0, 증거 §8).
- 롤백: `/home/daniel/a227-gortex` 를 삭제한다. 저장소는 change 디렉터리만 지우면 된다.

## Non-goals

- 채택 그 자체. `docs/WORKFLOW.md` · `sdd-workflow` spec · `.mcp.json` · 훅 변경은 결과를 본 뒤 사용자가 고르면 별도 change 에서 한다.
- CodeGraph(1 · 3단계 hard evidence)를 대체하는 것.
- Claude 세션에 MCP 를 붙이는 것(`--mcp-config` 가 `~/.claude.json` 을 고치는지 미실측). MCP 는 JSON-RPC 를 stdin 으로 넣는 연기 시험(smoke)으로만 확인한다.
- cosign · slsa-verifier 서명 검증(사용자가 1번을 골라 제외됨, 「서명 검증 안 함」 으로 기록).
- 다른 프로젝트 색인, 데몬 · watcher, 쓰기 · 리팩터 · PR 도구.
