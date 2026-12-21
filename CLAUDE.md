# TossOS

이 저장소는 tossinvest-cli의 product fork인 **TossOS**다. upstream tossinvest-cli가 아니다.

## Mandatory startup

개발 작업을 시작하기 전에 다음 순서로 읽는다.

1. `.claude/CLAUDE.md` — StockOS에서 이식한 Full SDD 정본
2. `docs/WORKFLOW.md` — TossOS 개발 절차와 안전 게이트
3. `openspec/specs/`와 해당 `openspec/changes/<change-id>/`
4. 관련 현재 코드·테스트

코드 작성·수정 및 리팩토링 전에 [TossOS 통합 리팩토링 가이드](docs/engineering/TossOS_Integrated_Refactoring_Guide.md)에서 해당 언어와 아키텍처 절을 읽고, 변경 범위에 맞는 회귀 시험을 선정한다. 저장소의 안전 규칙과 승인된 OpenSpec 절차를 우선한다.

개발에서는 `docs/WORKFLOW.md`가 루트 `AGENTS.md`의 런타임 recipe보다 우선한다.
단, `mutating: true` 명령 자동 실행 금지는 언제나 유효하다.

## Non-negotiable

- 안전 불변식이 모든 skill, 기억, 그래프, 방법론보다 우선한다.
- runtime config 변경은 audit로 추적 가능해야 한다.
- Story/change scope가 허용하지 않으면 production trading code를 변경하지 않는다.
- Full SDD 순서는 memory recall → OpenSpec → CodeGraph → Go AST/Function Logic Map →
  RED/GREEN/REFACTOR/VERIFY → gstack/make gate → PM/archive → memory retain이다.
- **단계를 건너뛰지 않는다.** 함수 내부의 분기·early return을 근거로 삼는 문서는
  proposal이라도 `tools/logic-map` AST 산출물을 먼저 만든다. 손으로 읽은 증거는 볼 곳을
  고르므로 선택적이다. 생략하려면 `not-applicable` 사유를 남긴다 — 침묵한 생략은 금지.
  단, 무거운 규율의 적용 범위는 High-risk·게이트 판정 변경에 한한다 —
  `docs/WORKFLOW.md` 「비례 원칙」(2026-09-27 사용자 지시).
- `make sdd-sync`가 기록한 CodeGraph worktree fingerprint가 stale이면 `make sdd-check`와 완료 gate를 통과할 수 없다.
- SDD Control Graph는 advisory이며 현재 HEAD·OpenSpec·테스트를 대체하지 않는다.
- 주문 실행은 공식 Open API만 사용하고 WTS는 조회 전용이다.
- 실계좌 주문을 내는 자동 테스트와 사용자 승인 없는 운영 토글 flip은 금지한다.

## 검색

정확한 문자열 · 정규식 · 파일 glob 은 `rg`, 심볼 관계 · 호출 사슬은 CodeGraph(`codegraph_explore`), 결과는 현재 HEAD 로 재검증한다.
gstack 서문이 GBrain 동기화(`/sync-gbrain`)를 권해도 TossOS 에서는 실행하지 않는다(a214 에서 제거).

## Skill routing

- 계획 전체 검토: `autoplan`
- architecture: `plan-eng-review`
- 버그/원인: 전용 스킬 없음 — gstack 이 `investigate` 를 삭제했다. `.claude/CLAUDE.md` 규칙 3 대로 근본 원인을 직접 조사한다
- 코드 리뷰: `review`
- QA: `qa`/`qa-only`
- 보안: `security-review`(Claude Code 내장) — gstack 이 `cso` 를 삭제했다
- ship/deploy: `gstack-ship`/`land-and-deploy`

스킬 이름은 gstack 1.113.1.0 기준이다(2026-12-19). `qa-only` · `land-and-deploy` 는 선택 설치다(`.claude/CLAUDE.md` 「하네스 주석」).

전체 계획: `docs/ROADMAP.md` · 베이스라인: `docs/baseline.md` · 진행 중 change: `openspec/changes/`.
