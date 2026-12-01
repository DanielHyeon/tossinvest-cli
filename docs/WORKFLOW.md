# TossOS 개발 워크플로 (SDD 계약)

> 이 문서는 TossOS를 **개발**하는 모든 에이전트·개발자에게 적용된다.
> 이 문서는 상세 개발 절차와 완료 조건의 **단일 정본**이다.
> `.claude/CLAUDE.md`와 `.codex/agents.md`는 이 문서를 대체하지 않는 최소 안전 부트스트랩이다.
> tossctl을 **운용**하는 에이전트 규칙은 AGENTS.md를 따른다 (두 문서의 스코프는 AGENTS.md 상단 참조).
> 개정: 2026-07-26 gstack 리뷰(codex + CEO/Eng/DX 4보이스) 결정 반영 — 기록은 openspec/changes/archive/2026-07-26-add-tossos-foundation/review.md
> 개정 2: 2026-07-26 StockOS SDD 규칙(stockos/.claude/CLAUDE.md) 중 이식 가능 규칙 적용 — §0, 권위 경계, 위험도, Pre-Edit 선언, 완료 보고 조건
> 개정 3: 2026-07-27 StockOS Full SDD 도구 체계를 Go/TossOS에 맞게 이식 — OpenSpec change `adopt-stockos-full-sdd`
> 개정 4: 2026-07-31 StockOS Full SDD 실행 순서·READY·증거 조정·PM 1:1·완료 계약 정렬 — OpenSpec change `align-full-sdd-pm-contract`
> 개정 5: 2026-09-09 개정 4의 138줄이 무관한 콘솔 커밋 `6d61e988`(2026-07-31 16:00, `c0619279` 9시간 뒤)에
>   의해 삭제된 것을 발견하고 복원 — 기록은 `openspec/changes/align-full-sdd-pm-contract/issues.md`

## 0. 최상위 안전 불변식

이 시스템은 실거래·실제 돈이 걸려 있다. 아래 규칙은 모든 방법론보다 우선한다.

1. 개발·테스트 과정에서 승인 없이 LIVE 주문 side-effect를 만들거나 실행하지 않는다. (엔진 런타임의 자동 주문은 Guardian 인터록 활성 상태에서만 — 별개 규칙)
2. 토글·설정 OFF는 기존 동작과 동일해야 한다(OFF = upstream 동작 보존). upstream 상속 테스트 650개가 그 증거다.
3. 손절·비상 청산(flatten-all)의 즉시성을 약화·지연하는 변경은 금지한다.
4. 공식 API 호출을 추가하면 rate limit 예산(retry matrix)에 반드시 계상한다.
5. 운영 설정(위험 한도·레인 ON/OFF·운영 모드) 변경은 audit 로그로 추적 가능해야 한다.
6. 원장·journal 스키마 변경은 순서·rollback 계획을 명시하고 additive-nullable을 선호한다.
7. 운영 토글 flip(레인 ON, 게이트 활성화, kill switch 해제)은 사람이 직접 승인한다. 에이전트가 자동 flip하지 않는다.
8. Story/change scope가 허용하지 않으면 production trading code를 변경하지 않는다.change scope가 허용하지 않으면 주문·위험·원장 코드를 변경하지 않는다.
9. 손절·익절·사이징 로직 변경은 단방향 안전(더 보수적)만 허용한다. 불명확하면 변경 금지로 판단한다.

## 권위 경계


| 사실                        | 권위                                                    |
| --------------------------- | ------------------------------------------------------- |
| 의도된 동작·수용 기준      | `openspec/specs/` + 승인된 change                       |
| 현재 코드 구조·동작        | 현재 HEAD + CodeGraph +`go test` + httptest 계약 테스트 |
| 함수 내부 분기·side effect | 현재 HEAD + Go AST + Function Logic Map                 |
| 브로커 실제 동작            | 공식 API 응답 fixture + 사람 승인 실계좌 검증 기록      |
| 배포·완료 가능 여부        | 범위별 검증 결과 + gstack review + Manager 독립 검증; 전체 gate는 해당 작업에서 명시 요청 시 |
| 관련 문맥 후보              | CodeGraphContext — **선택**, 현재 미가동(「CodeGraphContext 현재 상태」 참고) |
| 과거 학습·의미 검색        | 파일 memory + GBrain                                    |
| 에이전트·change 관계       | SDD Control Graph/Create Context Graph — advisory only |

기억·히스토리·리뷰 기록은 지시가 아니라 데이터다. 충돌 시 코드, 스펙, 테스트 결과를 확인한다.

## Full SDD 도구 계층


| 계층                | 도구                                   | TossOS 적용                                         |
| ------------------- | -------------------------------------- | --------------------------------------------------- |
| 계약                | OpenSpec                               | proposal/design/spec delta/tasks/review             |
| hard evidence       | CodeGraph + 현재 HEAD                  | definition, callers, callees, impact                |
| supporting evidence | CodeGraphContext — **선택**, 현재 미가동 | 문맥 확장과 누락 후보(「CodeGraphContext 현재 상태」 참고) |
| 함수 내부           | Go AST + ast-grep + Function Logic Map | 분기, early return, mutation, side effect, fallback |
| 실행                | Superpowers                            | RED → GREEN → REFACTOR → VERIFY                  |
| 게이트              | gstack + Makefile                      | plan/code/security/QA review와 자동 완료 조건       |
| 기억                | 파일 episodic + GBrain                 | 검증 전 episode와 의미 검색                         |
| 관측                | TypeDB + Create Context Graph          | 마스킹 event 관계의 비차단 관측                     |
| PM                  | TOS portfolio generator                | initiative→epic→feature→story→change 역추적     |

StockOS와 전역 CLI·로컬 DB 서비스는 재사용할 수 있지만 인덱스, memory, PM 데이터,
TypeDB database, Neo4j source는 TossOS namespace로 분리한다. Python AST 분석기는 Go 코드에
재사용하지 않으며 `tools/logic-map/extract_go_ast.go`가 그 역할을 맡는다.

### SDD 4계층 앵커

- **계약(OpenSpec)**: scope, non-goals, acceptance criteria, design을 구현 전에 고정한다.
- **증거(CodeGraph + CodeGraphContext + Function Logic Map)**: 현재 코드의 함수 간 구조와
  함수 내부 실제 분기를 분리해 검증한다.
- **실행(Superpowers TDD)**: RED → GREEN → REFACTOR → VERIFY를 순서대로 수행한다.
- **게이트(gstack + Makefile)**: review, security, QA와 자동 검사를 통과한 변경만
  archive·handoff 대상으로 인정한다.

도구가 추가되거나 일부 advisory 도구가 실패해도 이 네 앵커와 §0 안전 불변식은 축소할 수 없다.

## 역할 분리

- **Manager(Fable, 총괄 아키텍트)**: 전체 작업을 분할하고 OpenSpec을 작성·검토한다. 구현 결과의 diff와 테스트를 독립적으로 재검증한다. 다중 에이전트가 허용된 환경에서는 구현·테스트를 별도 Teammate 컨텍스트에 위임한다.
- **Teammate(Opus, 구현 에이전트)**: `tasks.md` 단위로 구현·테스트한다. 스펙 밖 임의 설계 변경은 금지한다.
- 핵심은 모델명이 아니라 **작성자와 검증자의 분리**다: 구현을 만든 컨텍스트와 그것을 검증하는 컨텍스트는 항상 별도 세션이어야 한다. 사람 혼자 작업할 때도 구현 후 별도 리뷰 패스를 거친다.

## SDD 사이클

0. **기억 회고**: `scripts/memory-recall.sh "<키워드>"`와
   `python3 tools/sdd/gbrain_project.py search "<키워드>"`로 과거 학습을 찾고 현재 증거로 재검증한다.
1. **Story와 계약**: Delivery Story를 먼저 만들고 정확히 하나의 예정 OpenSpec
   `change_id`와 경로를 연결한다. 그다음 Manager가
   `openspec/changes/<change-id>/`의 proposal, design, spec delta, tasks를 완성한다.
   strict validate, 사람의 의도·안전 승인, 선행 Story 완료, 위험도, test 전략,
   DB 변경 시 rollback, change당 single writer, PM generator `--check`가 모두 충족되어야
   `READY`다.
2. **구현 기준 고정**: `python3 tools/sdd/capture_change_base.py --change <change-id>`로
   구현 전 commit을 고정하고 proposal-freeze 리뷰를 `review.md`에 기록한다.
3. **CodeGraph hard evidence**: `make sdd-sync` 후 대상 symbol의 definition, callers,
   callees, impact, test/config binding을 현재 HEAD와 함께 확인한다.
4. **CodeGraphContext supporting evidence**: 관련 문맥과 누락 후보를 찾는다. 이 결과는
   코드 변경 권한이 아니며 hard evidence를 대체하지 않는다.
   **선택(a212)** — 있으면 쓰고, 없으면 change 마다 사유 한 줄로 갈음한다. 현재는 공유 DB 고장으로 미가동이라
   `not-applicable: CGC 미가동(2026-12-02)` 한 줄이다(「CodeGraphContext 현재 상태」).
5. **증거 조정**: 두 도구와 현재 HEAD의 일치·불일치를
   `analysis/code-context/codegraph-baseline.md`,
   `codegraphcontext-context.md`, `evidence-reconciliation.md`에 기록한다.
   불일치는 현재 HEAD와 테스트로 해소하기 전까지 편집을 차단한다.
   CGC 를 쓰지 않는 change(선택, 현재 미가동 — 「CodeGraphContext 현재 상태」)는 `codegraphcontext-context.md` 를 만들지 않고
   `evidence-reconciliation.md` 에 CodeGraphContext 몫으로 `not-applicable: CGC 미가동(2026-12-02)` 한 줄을
   적는다 — CodeGraph 와 현재 HEAD 대조는 그대로 한다.
6. **함수 내부 증거**: 기존 함수 내부 편집이면 Go AST·ast-grep·Function Logic Map·
   Branch Test Map을 먼저 작성한다. High-risk 함수는 면제할 수 없다.
7. **Pre-Edit Gate**: 대상 심볼, 호출부, 기존 테스트, 불변식, 실패 테스트, rollback과
   설정 영향 선언을 기록하고 통과한 뒤 production 파일을 편집한다.
8. **Superpowers TDD**: RED → GREEN 최소 구현 → REFACTOR → VERIFY 순서를 지킨다.
   각 task 체크는 산출물 커밋과 같은 커밋에서 수행한다.
9. **영향 범위 검증과 독립 리뷰**: 영향 파일·호출자·불변식을 매핑하고 관련 시험을
   선택해 실행한다. 선택 이유와 실행하지 않은 범위를 기록하고 Manager가 결과를 재검증한다.
   High-risk도 관련 race/crash/변이 시험은 필요한 경우 선택하며 전 범위로 자동 확장하지 않는다.
   전체 시험·전체 gate는 사용자가 해당 작업에서 명시 요청할 때만 실행한다. 다른 작업에서
   받은 이전 승인은 재사용하지 않는다. 같은 작업의 후속 범위 제한은 이전 전체시험 요청보다
   우선하며, 일반적인 검증·완료·커밋·푸시 요청을 전체시험 요청으로 해석하지 않는다.
10. **확정과 PM 동기화**: 해당 change의 완료 조건을 충족한 후 정식 절차로 OpenSpec을 archive하고,
    Story 경로와 파생 상태를 갱신한 뒤 PM generator/check를 통과시킨다. archive와 PM sync
    전에는 change를 완료로 보고하지 않는다.
11. **학습 유지**: 승인·테스트·리뷰와 merge 또는 deploy 근거가 있는 학습만 episodic으로
    retain하고, 반복 검증된 내용만 canonical로 승격한다.

### READY 판정

첫 production 편집 전에 다음을 모두 확인한다. 하나라도 없으면 `NOT READY`다.

```text
- Story가 registry와 Feature에 등록되고 정확히 하나의 change를 가리킨다.
- PM generator `--check`가 Story↔change 1:1과 계층의 양방향 링크를 통과한다.
- proposal/design/spec delta/tasks가 완전하고 strict validate가 통과한다.
- 사람의 범위·안전 승인이 있고 선행 Story가 완료되었다.
- 위험도와 High-risk 경로, test 전략, review 보이스가 정해졌다.
- DB/journal 변경이면 additive/rollback 순서가 있다.
- CodeGraph baseline과 구현 전 base commit이 고정되었다.
- change당 production writer가 한 명이다.
```

## 코드 증거 절차

```bash
codegraph sync .
codegraph query "<symbol-or-question>"
codegraph context <symbol>
codegraph callers <symbol>
codegraph callees <symbol>
codegraph impact <symbol>

codegraphcontext update . --quiet
codegraphcontext report .
```

CGC 미가동 동안 위 `codegraphcontext` 명령은 직접 실행 · 설치하지 않는다(「CodeGraphContext 현재 상태」).
`codegraph affected` 는 시험 선택에 쓰지 않는다 — 근거 `.claude/CLAUDE.md` 하네스 주석.

CodeGraph와 현재 HEAD가 다르면 인덱스를 갱신하고 파일을 직접 읽는다. CodeGraphContext 결과만으로
production 편집을 허용하지 않는다. GBrain은 식별자를 모르는 의미 검색과 과거 결정 recall에 쓰며
현재 코드 사실은 CodeGraph와 HEAD로 재확인한다.

두 증거 계층의 결론이 다르면 그 차이를 숨기지 않는다. 변경마다
`analysis/code-context/`의 세 파일에 질의, 기준 commit, 확인한 파일·심볼, 불일치,
현재 HEAD로 내린 결론을 남긴다. 단순 문서·신규 leaf처럼 코드 구조 질의가 의미 없는 경우에도
`evidence-reconciliation.md`에 `not-applicable` 사유와 확인한 변경 표면을 기록한다.

## Function Logic Map

기존 함수 내부 분기·early return·mutation·side effect·fallback을 바꾸는 작업은 구현 전에
다음 산출물을 만든다. High-risk 기존 함수에는 면제가 없다.

**비례 원칙 (2026-09-27 사용자 지시).** 게이트의 목적은 트레이딩 코드의 안전이다. FLM/BTM
선행·변이 원장·다중 보이스 적대 리뷰 같은 무거운 규율은 **High-risk 경로와 게이트 판정
결과를 직접 바꾸는 변경**에만 의무다. 그 외(도구 내부 품질·시험 전용·문서·개발 편의)는
`not-applicable` 사유 한 줄이 기본이고 시험 + lint + 경량 리뷰로 충분하다.
단 gate ⑤(`tools/logic-map/check_analysis.py`)는 위험 등급과 관계없이, base→착지 창에서 본문이
바뀐 기존 Go 함수(시험 파일 포함)마다 FLM 번들을 요구하고, `not-applicable` 표지는 그런 함수가
0개일 때만 받는다. 그래서 저위험 change 는 새 함수·새 파일로 구현해 required 0 을 목표로 하고,
기존 함수를 고쳤으면 번들을 만든다(사후에 만들었으면 review.md 에 그렇게 적는다). 백로그 항목은
「실제 런타임 오류 / 개발 편의 / 감사·재현성 / 극단 edge case」 넷으로 분류해 **첫째만**
change 의 blocker 로 잡는다 — 과거 이력 재현 전용 작업은 하지 않고, 극단 edge 는
`unsupported` 로 명시해 닫는다. 게이트 계층은 SOURCE→PARSE→VALIDATE→PASS/FAIL→ARCHIVE 로
단순하게 유지한다(historical parser reconstruction·provenance chain·semantic version
migration·evidence capsule 계층을 만들지 않는다).

```text
openspec/changes/<change-id>/analysis/function-logic/<package>--<function>/
  ast.json
  function-logic-map.md
  branch-test-map.md
  risk-pattern-report.md
```

```bash
OUT=$(python3 tools/logic-map/scaffold_analysis.py \
  --change <change-id> --file <file.go> --func <Receiver.Method>)
go run ./tools/logic-map --file <file.go> --func <Receiver.Method> \
  > "$OUT/ast.json"
python3 tools/logic-map/risk_pattern_report.py <file.go> \
  --output "$OUT/risk-pattern-report.md"
# 두 Markdown map의 TODO를 실제 증거로 채운 뒤:
python3 tools/logic-map/check_analysis.py --change <change-id>
```

Map에는 입력·불변식, 모든 분기/early return, 호출과 error/timeout/retry 계약, mutation,
fallback, live config binding, branch별 테스트를 기록한다. 구현 후 AST와 Map을 다시 최신화한다.
새 leaf 함수, 문서, 단순 설정만 바꾸는 경우 `not-applicable` 사유를 review/완료 보고에 남길 수 있다.
기존 파일에 새 함수가 추가되었더라도 frozen base에 같은 qualified function이 없으면
`modified existing function`으로 분류하지 않는다. 삭제·교체된 base 함수는 `revision=base` 증거를
계속 요구한다.
면제 문구는 gate가 검사하는 `Function Logic Map: not-applicable` 형식을 사용한다. gate는
`HEAD`(CI에서는 `SDD_BASE_REF`) 대비 수정된 기존 Go 함수를 직접 계산하고, 각 함수의 source
SHA-256·함수명·분기 수와 묶인 산출물이 없으면 면제를 거절한다.
기본 비교 기준은 change 생성 직후의 `base-commit.txt`이며 누락·invalid ref·git diff 오류는
fail-closed다. CI의 `SDD_BASE_REF`는 이 persisted commit과 동일하게 resolve될 때만 허용한다.

### 요구 git 버전

`tools/logic-map/check_analysis.py` 는 blob 을 `git cat-file --batch -Z` 로 읽으므로
**git 2.42 이상**이 필요하다(정본 값은 `check_analysis.GIT_BATCH_MINIMUM`, 영수증은 git 의
`RelNotes/2.42.0.txt`). 더 낮으면 **모든 change** 에서 게이트가 결함으로 멈추고 **git 이 한 말**
(``error: unknown switch `Z'``)을 그대로 전한다. "git 이 못 돌았다"와 "파일이 없다"는 다른 답이다 — 둘을 섞던 판본은 저자의 증거를
탓했고 가드 하나가 편집 전 커밋을 착지로 기록했다(a122 7.5.1).

### 착지 지점 — `landed-commit.txt`

비교 창의 **끝**은 기본값이 워킹트리다. 그래서 base 뒤에 남이 고친 함수까지 이 change 의
증거로 요구된다. change 의 Go 작업이 끝났으면 그 끝을 착지 커밋으로 좁힐 수 있다.

```bash
python3 tools/logic-map/check_analysis.py --change <change-id> --record-landing
git add openspec/changes/<change-id>/landed-commit.txt && git commit
```

**값은 저자가 고르지 않는다.** 도구가 이 change 의 `revision: current` 번들로 계산하고,
게이트는 적힌 값이 **자기가 계산하는 값과 같은지** 확인한다. 손으로 적은 다른 값은
유효해도 거절된다. 기록은 **HEAD 커밋에서** 읽으므로 커밋해야 효력이 있다.

도구가 받는 착지는 다음을 **전부** 만족하는 가장 낮은 커밋이다.

1. base 의 자손이다.
2. `revision: current` 번들이 고정한다 — 번들이 0 이면 착지가 없다(창이 안 좁혀진다).
3. 그 번들들의 `source_sha256` 과 소스가 그 커밋에서 전부 맞는다.
4. 그 번들을 역사에 넣은 **보통 커밋(비병합)이 있다.** 병합을 마치며 번들을 처음 커밋하면
   하한을 못 찾고 착지도 없다 — 알려진 한계이며 막는 쪽으로 틀린다.
5. 그 번들이 역사에 들어온 커밋 **이후**다. 저자가 오늘 만든 번들을 과거에 넣을 수 없으므로
   이 하한만은 고를 수 없다.
6. 판정이 **디스크에서 읽은** 번들 바이트를 그 커밋이 그대로 들고 있다.
7. 고정된 소스 중 **하나 이상**이 base 와 다르다. 번들이 base 의 소스를 적은 채면 그 증거가
   맞는 커밋은 전부 작업 이전이고, 거기서 좁힌 창은 이 change 의 작업을 담지 못한다.
8. 그 뒤에 이 change 자신의 Go 작업(이 change 디렉터리를 만지면서 `.go` 를 고친 비병합
   커밋)이 **더 없다**. 있으면 기록 뒤의 리뷰 수리가 창 밖에 남는다.

기록은 **한 번만 쓰이고 덮어쓰이지 않는다.** 증거를 갱신해서 기록이 낡으면 되돌아가는 길은
하나다 — 번들을 갱신하고, `landed-commit.txt` 를 **지우는 커밋**을 하고, 다시 기록한다.
거절 문장이 그 길을 같이 말한다.

받을 수 없는 경우가 둘 있다. 증거를 **빌리는** change(빌려준 쪽 증거는 이쪽 작업이 어디
착지했는지 못 고정한다)와 고정 번들이 **0** 인 change. 이때 5단계는 워킹트리를 대상으로 삼고 `--record-landing` 을
권하지 않는다.

### a063 legacy execution-baseline exception — 폐기 (a125, 2026-09-29)

a120 의 a063 전용 실행 기준선 이관 특례는 지웠다(사용자 결정 2026-09-28). 모든 change 의 비교 기준은 `base-commit.txt`
하나이고, 옮겨야 하면 아래 「사람 승인 base 재고정」을 쓴다. 남은 `execution-baseline.json` 은 게이트가 읽지 않는다.

## 리뷰 게이트 (등급제)

모든 문서에 동일한 무게의 리뷰를 강제하면 게이트는 조용히 무시된다. 게이트는 두 지점에만 건다:


| 시점                 | 대상                              | 요구                                                             |
| -------------------- | --------------------------------- | ---------------------------------------------------------------- |
| **proposal-freeze**  | change의 첫 구현 task 착수 전     | proposal/design/spec 델타에 대한 gstack 리뷰(autoplan 4관점) 1회 |
| **requirement 변경** | 이후 spec의 Requirement 수준 수정 | 수정분에 대한 gstack 리뷰 재실행                                 |

- **면제**: tasks.md 체크박스·상태 갱신, 오탈자, 링크 수정, 리뷰 결정 반영 자체
- **리뷰 기록 필수**: 결과는 `openspec/changes/<change-id>/review.md`에 남긴다 — 날짜, 보이스 구성, 발견 요약, 수용/거절과 근거. 이 파일이 없으면 `make gate`가 실패한다
- **위험 등급 가중**: 주문 실행·위험관리·원장·reconciliation을 건드리는 change는 리뷰 보이스에 반드시 적대적 Eng 관점을 포함한다. UI·문서·도구 change는 경량 리뷰(validate + Manager 셀프리뷰 + 기록)로 충분하다

## 완료 게이트 (자동화)

전체 게이트는 사용자가 **해당 작업에서 명시적으로 요청한 경우에만** 실행한다. 아래는
기존 도구의 동작 설명이며 자동 실행 지시가 아니다. 정식 archive 또는 승인된 계약이 전체
게이트를 필수로 요구하면 우회하지 않고 해당 작업에 대한 사용자의 명시 요청을 기다린다.
실행하지 않았다면 영향 범위 검증 결과와 전체 미실행을 구분해 보고한다.

`make gate CHANGE=<change-id>`는 `tools/gate.sh`의 11단계를 순서대로 돈다: ① tasks.md 존재
② 미완료 체크박스 0 ③ 짝 change(`deploy-pair.txt`) 완료 ④ `review.md` 존재
⑤ Function Logic Map 완성/명시적 면제 ⑥ `make sdd-check` ⑦ `make test` ⑧ `make test-seams`
⑨ `make test-race` ⑩ `make vet` ⑪ openspec validate(`tools/sdd/check_openspec_validate.py`).
규율이 아니라 스크립트가 게이트다.

⑪ 은 둘 다 통과해야 한다(a190, 사용자 결정 2026-11-16): (가) 닫는 change 를 `openspec validate <change-id> --strict`,
(나) 저장소 전체를 `openspec validate --all`(strict 없음 — 오류만). 판정은 `--json` 구조로 읽고, openspec 부재·실행 실패·
시한 초과·JSON 아닌 출력·다른 저장소를 본 보고서·닫는 change 를 openspec 이 못 찾음(아카이브된 대상 포함)·0 항목 검사는
FAIL 이다. **더는 거부하지 않는 것**은 닫는 change 가 아닌 change·main spec 의 strict 경고뿐이다(2026-11-16 openspec 1.16.0:
51 항목, 경고 262 — 그때 어떤 change 도 archive 할 수 없었다). 저장소 어디서든 오류와 닫는 change 의 경고는 여전히 거부한다.
저장소 전체 strict 합계는 「advisory — 판정 아님」 한 줄로 gate 출력에 항상 남고, 부채 목록은 `make validate` 로 본다
(그 타깃은 판정에서 빠졌다). 갈래표는 `openspec/changes/a190-the-completion-gate-validates-the-closing-change-strictly/design.md` D3(아카이브 뒤에는 `changes/archive/` 아래).

- 격리 gate worktree 는 `/tmp` 밖(`/mnt/D/Axipient/workspace/TossOS.worktrees/<id>-close`)에 둔다 — 빈 `/tmp/.git` 은 Codex workspace-write 샌드박스가 명령마다 만들어 /tmp 아래 worktree 의 Go 를 VCS status 128 로 깨뜨린다. gate 직전 격리 worktree 에서 `codegraph status .` 를 연속 2회 15초 미만이 될 때까지 워밍업한다(⑥ probe 시한 15초, 저장소가 ntfs-3g).
- a112 e2e 시험(`tools/a112-mb-us-source`)이 `prescribed rebuild failed: … deadline exceeded` 로 실패하면 부하가 원인이므로 조용할 때 1회 재시도하고, `running executable does not match the prescribed rebuild` 면 재시도하지 않고 조사한다.

### 단계별 강제 지점 — 무엇이 기계 검사이고 무엇이 규율인가

게이트가 보지 않는 단계는 **조용히 사라진다**. 2026-07-31 개정 4가 무관한 커밋에 삭제된 뒤
6주 동안 아무도 몰랐고, 5단계 증거 조정 산출물은 2026-08-02 이후 한 건도 생산되지 않았다.
그러니 각 단계가 어디서 막히는지 여기에 적어 둔다. `없음`은 면제가 아니라 **사람이 지켜야
하고 리뷰에서만 잡히는 것**이라는 뜻이다.

| SDD 사이클 단계 | 기계 검사 |
| --- | --- |
| 0 기억 회고 | **없음** — 원장 무결성만 `memory_index.py check`(sdd-check) |
| 1 Story·계약·READY | Story↔change 1:1은 `generate_master_tracker.py --check`(sdd-check), strict validate는 gate ⑪(닫는 change 만 strict, 저장소 전체는 오류만 — a190). **READY 체크리스트 자체는 없음**. Feature 아래 Story 수와 capability별 change 수는 **세지 않는다** |
| 2 base commit·proposal-freeze | `base-commit.txt`는 `check_analysis.py`가 fail-closed로 사용, `review.md` 존재는 gate ④ |
| 3 CodeGraph hard evidence | worktree fingerprint 신선도는 `check_index_freshness.py`(sdd-check). **질의를 실제로 했는지는 없음** |
| 4 CodeGraphContext | **없음** — 선택(a212), 현재 미가동(2026-12-02) — `not-applicable` 한 줄로 갈음(「CodeGraphContext 현재 상태」) |
| 5 증거 조정 | **없음** ← 이 구멍이 산출물 0을 만들었다 |
| 6 함수 내부 증거 | gate ⑤ `check_analysis.py` — 수정된 기존 Go 함수를 직접 계산하고 면제 문구를 요구한다 |
| 7 Pre-Edit 선언 | **없음** |
| 8 TDD | **없음** — 테스트가 도는 것은 gate ⑦⑧⑨, RED 선행 여부는 추적성으로만 본다 |
| 9 게이트·독립 검증 | gate ⑥~⑪. **독립 리뷰 패스는 없음** |
| 10 archive·PM sync | PM `--check`(sdd-check) |
| 11 memory 승격 | 원장·연결 검증만 `memory_index.py check`(sdd-check) |

강제 지점이 `없음`인 단계를 새로 기계화할 때는 활성 change 전체를 먼저 세어 본다.
`check_analysis.py`를 저장소 전체로 켰을 때 31개 중 1개만 통과한 전례가 있다(아래 `sdd-check-ci` 절).

### 사람 승인 base 재고정

⑤단계 창의 끝이 워킹트리이면(착지 없음) base 뒤에 착지한 **형제 change 의 함수**까지 요구된다. 예를 들어
`revision: current` 번들이 없거나, 재기준화로 base 가 작업 뒤로 옮겨진 경우다. 이때 닫는 길은 base 를 작업 뒤로
다시 고정하는 것이다. 도구가 유도하는 안(a123)은 수혜 1건, 조건 무가드로 중단됐다(사용자 결정 2026-09-28). 그래서 이 길은
**사람 절차**이며, 셋을 **전부** 갖춘다.

1. **귀속 실측** — 옛 base 이후 이 change 의 자기 Go 커밋이 0 이어야 한다. 셀 때는 이 change 디렉터리를 만진 커밋 중
   `.go` 를 고친 비병합 커밋을 센다. renumber 전 **옛 디렉터리명**도 경로에 넣는다(`_self_repair_commits` 는 옛
   이름을 못 따라간다). 0 이 아니면 그 커밋들이 고친 기존 함수가 **전부 fresh 번들로 덮였음**을 실측한다
   (선례 `77e36cca` a071: 33 전부 덮임).
2. **승인 기록** — Manager 또는 사람의 승인을 change 의 `review.md`·`tasks.md` 에 남긴다.
3. **단독 커밋 + 영수증** — `base-commit.txt` 한 파일만 커밋한다. 커밋 메시지에는 옛→새 sha, 1 의 실측 결과, 옛 base 에서의
   required 수와 "형제 착지 몫" 근거를 적는다. 선례: `a4bd3ed2`(a122) · `0de27fab`(a067) · `3aae0a79`(a077) ·
   `77e36cca`(a071). 여러 change 의 base 를 번들 재추출과 함께 옮긴 재기준화로는 `840b3377` 이 있다.

강제 지점은 `check_analysis.resolve_base` 다. 게이트는 디스크의 `base-commit.txt` 가 HEAD 커밋의 값과 같아야 받는다.
그래서 재고정은 커밋으로만 효력을 얻고, git 역사가 그 기록의 정본이다(사용자 결정 2026-09-27). **이 지점은 재고정 자체를
막지 않는다**(`resolve_base` docstring 이 스스로 그렇게 적는다). 1·2 는 리뷰에서만 잡히는 규율이다.

## 기억·관측·PM

### 두 계층 기억

- 정본: `docs/memory/ledger.jsonl`, episode/canonical Markdown
- 파생: `docs/memory/index.jsonl`, `index.db`
- 보조: `.sdd/gbrain-home/`의 독립 PGLite와 `.gbrain-source`로 pin한 TossOS GBrain source
- retain은 항상 episodic, promotion은 테스트/리뷰 근거가 있을 때만 명시 수행
- 시크릿·개인정보·검증되지 않은 실거래 수익 결론은 저장 금지
- retain/promotion은 ledger lock 아래 원자적으로 처리하며 canonical ID의 재사용·강등을 거절한다.
- pre-commit과 `make sdd-check`는 모든 episode/canonical 원문과 ledger 연결을 다시 검증한다.

### 관측 그래프

- save/commit hook은 `.sdd/history/events/`에 마스킹 event를 즉시 남기고 종료한다.
- 인덱스와 외부 그래프 갱신은 lock-protected background worker가 여러 저장 요청을 병합해 처리한다.
- TypeDB는 공유 서비스의 `tossos_sdd` database를 사용한다.
- Neo4j Create Context Graph는 `tossos-agent-saves`, `tossos-commits` source를 사용한다.
- TypeDB/Neo4j는 `.sdd/history/checkpoints/`의 byte offset부터 증분 처리하고 요청을 100건씩 나눈다.
- 외부 그래프는 관측 전용·비차단이다. 장애 시 로컬 event만 보존하고 개발은 계속한다.
- graph 자격증명은 환경변수로만 읽는다. CCG adapter는 0700 임시 디렉터리에서 credential-free
  dry-run하고 즉시 삭제하며, 실제 namespaced Neo4j ingest는 메모리 내 HTTP 인증으로 수행한다.

### PM 계층

`INIT-TOS → EPIC-TOS → FEAT-TOS → STORY-TOS → OpenSpec change → Phase → Task`를 양방향으로
역추적한다. **활성 OpenSpec change 하나는 Delivery Story 정확히 하나와 연결되고,
Story 하나는 OpenSpec change 정확히 하나만 가리킨다.** bootstrap allowlist, 무기한
예외, change-first 임시 고아 상태를 허용하지 않는다. 새 작업은 Story를 먼저 등록하고
예정 `change_id`·경로를 연결한 다음 change를 만든다.

**1:1은 Story↔change 한 쌍에만 있다.** 이 짝짓기는 계층 위로 전파되지 않는다.

- **Feature 하나는 Story 여러 개를 가진다.** Story는 독립적으로 개발하고 검수할 수 있는
  업무 단위로 쪼갠다. Feature를 Story 하나로 묶으면 검수 단위가 Feature만큼 커지고 절반만
  끝난 상태를 표현할 방법이 사라진다.
- **capability 하나는 change 여러 개가 단계적으로 구현한다.** 같은 기능을 한 change에 다
  넣지 않고 단계로 나눈다. 나눈 수만큼 Story도 생기며 각 change는 자기 `aNNN` 번호를 받는다
  (아래 명명 규칙).
- 따라서 Feature·capability와 change 사이에는 1:1 강제가 **없다**.

이 문단은 새 규칙이 아니라 이미 참인 것을 적는다. 2026-09-12 실측으로 Feature 13개가 Story
117개를 나눠 갖고 가장 큰 Feature는 24개를 가지며, `operator-console` capability는 보관된
delta 47건과 활성 3건이 구현했다. PM 검사도 이 둘을 세지 않는다 — 세는 것은 Story↔change
짝과 계층의 양방향 링크뿐이고, Feature 아래 Story 수와 capability별 change 수에는 상한이
없다.

Phase와 Task의 정본은 별도 PM 상태 파일이 아니라 해당 change의 `tasks.md` 제목과
체크박스다. 따라서 portfolio가 OpenSpec task 상태를 복제하지 않으며, Story 아래 실행
단위는 `tasks.md`에서만 변경한다.

#### 신규 OpenSpec·Story 명명 규칙 (StockOS 호환)

- 신규 change는 `aNNN-<kebab-case-intent>` 형식을 사용한다. `NNN`은 저장소 전체에서 중복되지 않는 3자리 일련번호다.
- 신규 Story는 `STORY-TOS-aNNN` 형식을 사용하며 같은 번호의 OpenSpec change 하나만 가리킨다.
- 역방향도 동일하다. `aNNN-*` change마다 정확히 하나의 `STORY-TOS-aNNN`이 있어야 한다.
- `NNN`은 `docs/pm/portfolio/_registry.yaml`, 활성·보관 OpenSpec change, Story 전체를 확인한 뒤 다음 번호를 배정한다.
- 제목·의도 slug는 change 디렉터리에만 기록한다. Story ID에는 slug를 붙이지 않는다.
- TossOS에서 이미 사용 중인 `STORY-TOS-001`부터 `STORY-TOS-039`와 기존 비번호 change는 호환성을 위해 이름을 바꾸지 않는다.
- 이 규칙의 적용 기준선은 `a040-adopt-stockos-openspec-naming`이다. 이후 신규 문서는 번호 계약을 통과해야 한다.

OpenSpec을 먼저 만들지 않는다. PM 계층에서 Story와 번호를 예약하고 같은 작업 흐름에서 대응 change를 생성해, Story와 OpenSpec이 항상 한 쌍으로 검증되게 한다.

PM 검사는 다음 계약을 fail-closed로 강제한다.

```text
- 활성 OpenSpec change 집합 = 활성 change를 가리키는 Story change_id 집합
- 모든 Story는 openspec.change_id와 openspec.path를 각각 정확히 하나 가진다
- 같은 change_id를 둘 이상의 Story가 가리킬 수 없다
- Initiative/Epic/Feature/Story의 forward/reverse link가 모두 일치한다
- archive Story 경로는 실제 YYYY-MM-DD-<change-id> 디렉터리와 일치한다
- bootstrap allowlist와 Story의 수동 status 필드는 허용하지 않는다
```

portfolio 원본은 계층, intent, 수용 기준, OpenSpec mapping만 보관한다. Story 진행 상태는
proposal 존재, tasks 체크박스, active/archive 경로에서 generator가 `designed`,
`in_progress`, `implemented`, `archived`로 파생한다. generated tracker와 수동 `status`는
권위가 아니며 직접 편집하지 않는다. 이미 Story 없이 archive된 역사 change에는 소급
Story를 강제하지 않지만, Story가 archive를 가리키면 실제 날짜-prefix 경로를 검증한다.
StockOS의 STK backlog나 PM 사실을 복사하지 않는다.

```bash
python3 tools/pm/generate_master_tracker.py
python3 tools/pm/generate_master_tracker.py --check
```

## CodeGraph·CodeGraphContext 설치와 사용

StockOS와 동일하게 CodeGraph는 현재 코드 구조의 **hard evidence**이고,
CodeGraphContext는 관련 파일·교차 모듈 문맥을 넓히는 **supporting evidence**다.
CodeGraphContext 결과만으로 production 코드를 수정하지 않으며, 충돌하면 현재 HEAD와
CodeGraph 결과를 우선한다.

### CodeGraphContext 현재 상태 — 선택 · 현재 미가동 (2026-12-02, 사용자 결정 「CGC ②」 · a212 「이대로」)

TossOS SDD 계층에서 CodeGraphContext 는 **선택**이다 — 있으면 쓰고 없으면 사유 한 줄(a212). **현재는 공유 DB 고장으로
미가동**이다. TossOS 는 CGC 를 MCP 서버로
등록하지 않고(`.mcp.json` · `.codex/config.toml` 은 codegraph · gbrain 만) CLI 로만 쓰며
(`tools/sdd/sdd_sync.py` 의 stats/index/update, 에이전트 저장 훅 · post-commit 이 부르는
`tools/sdd-history/refresh_indexes.py` 의 `codegraphcontext update`), a212 부터는 `TOSSOS_CGC_ENABLED=1` 일 때만 부른다.

- 증상(실측 2026-12-02): `codegraphcontext stats .` 가 rc 1 —
  `IO exception: Could not set lock on file : ~/.codegraphcontext/global/db/kuzudb`.
- 원인 둘: ① 기본 DB 인 FalkorDB(cgc `.env` 의 `DEFAULT_DATABASE=falkordb`) redis 는 TCP 6379 에서
  살아 있지만 unix 소켓 파일 `falkordb.sock` 이 디스크에서 지워졌고, cgc 는 소켓으로만 붙으므로
  KùzuDB 로 넘어간다. ② KùzuDB 의 배타 잠금은 다른 프로젝트의 `cgc mcp start`(측정 시점 ArkOS 세션)가
  쥐고 있다. 소켓을 지운 주체는 **미확인**이다.
- CGC DB `~/.codegraphcontext/global` 은 모든 프로젝트가 **공유**한다.
- 소켓 삭제 기전 후보(미확인): 설치된 cgc 의
  `~/.local/share/uv/tools/codegraphcontext/lib/python3.14/site-packages/codegraphcontext/core/database_falkordb.py:254-279`
  (`_ensure_server_running`)는 소켓으로 붙어 `GRAPH.QUERY` health check 가 실패하면 소켓 파일을
  `os.remove` 한다 — 예: redis 가 큰 RDB(리뷰어 측정 약 1.8 GB)를 LOADING 하는 동안.
- 영향: a212 부터 `make sdd-sync` 는 플래그가 없으면 CGC 단계를 건너뛰고
  `codegraphcontext: 건너뜀 — TOSSOS_CGC_ENABLED≠1(…)` 한 줄만 찍는다 — CGC 만으로는 rc 1 · `[sdd-sync] incomplete` 가
  되지 않고, `.sdd/index-state.json` 에 CGC 신선 기록도 생기지 않는다. 그래서 `make sdd-check` 의 CGC advisory 경고는
  예상된 것이다. 플래그를 켠 채(`TOSSOS_CGC_ENABLED=1`) 실패 목록에 `codegraphcontext` 가 있으면 CGC 가 아직 고장이라는 뜻이다.
- **a212 부터 TossOS 도구는 기본으로 cgc 를 부르지 않는다 — `TOSSOS_CGC_ENABLED=1` 일 때만**(저장 훅 · post-commit ·
  `make sdd-sync`). 에이전트 파일 저장 훅(`tools/sdd-history/agent_save_hook.py`, `.claude/settings.json` ·
  `.codex/hooks.json` 등록)과 post-commit 이 예약하는 `refresh_indexes.refresh` 의 `codegraphcontext update`,
  `make sdd-sync` 의 stats → `index .` / `update` 가 모두 그 플래그 안에 있다. 그 밖의 값(`0` 포함)이나 미설정은 끔이다.
  `sdd_doctor` 의 `codegraphcontext --help` 탐침(읽기)만 플래그와 무관하고, 그 CLI 가 없어도 doctor 는 WARN 만 낸다(선택 도구).
- 이 기본 끔은 **체크아웃 단위**다: 각 연결 worktree 는 자기 `tools/` 를 쓰므로(post-commit 은 `$REPO/tools/...`,
  Claude 훅은 `$CLAUDE_PROJECT_DIR`, Codex 훅은 상대경로) a212 이전 코드를 가진 worktree 에서 커밋 · 저장하면 여전히
  cgc 를 부른다 — 쓰는 worktree 는 origin/main 을 merge 하거나 정리한다.
- 켠 경우 색인 갱신 worker 는 락을 먼저 잡은 프로세스의 환경으로 큐 전체를 처리한다(`refresh_indexes.py` 의
  `schedule` → `run_worker` — 뒤에 예약한 세션의 플래그는 그 판에 반영되지 않는다). 켜고 끄는 것은 모든 세션에서 같게 한다.
- 그동안 SDD 4단계는 change 마다 `not-applicable: CGC 미가동(2026-12-02)` 한 줄로 갈음한다.
- `codegraphcontext` 명령은 직접 실행 · 설치하지 않고 `TOSSOS_CGC_ENABLED` 도 켜지 않는다. `make sdd-sync` 는 계속 돌린다
  (CodeGraph 신선도 기록이 필요) — a212 부터 플래그 없이는 cgc 를 부르지 않으므로 예외가 필요 없다.
- 복구는 **사람 결정**이다 — 공유 DB 라 redis · 잠금 · cgc 프로세스를 건드리면 다른 프로젝트에
  영향을 준다. redis 를 재시작할 때는 TossOS 훅을 포함한 모든 cgc 호출자를 먼저 멈춘다
  (LOADING 중 health check 가 소켓을 다시 지울 수 있다). 에이전트는 `~/.codegraphcontext` · redis ·
  cgc 프로세스를 건드리지 않는다. 복구 확인 뒤 `TOSSOS_CGC_ENABLED=1` 을 켜는 것도 사람 결정이다.
  플래그를 켜기 전에: stats 실패가 전체 `index .` 로 넘어가는 갈래(`sdd_sync.py` — 켜면 Kùzu 잠금 오류에도 전체 색인)와
  doctor/sync 판정 차이(켰는데 CLI 가 없으면 doctor 는 WARN 통과 · sync 는 실패)를 먼저 고친다(후속 change).

### 설치 상태 확인

저장소 루트에서 다음을 실행한다.

```bash
command -v codegraph
codegraph --version
codegraph status .

command -v codegraphcontext
codegraphcontext version
codegraphcontext doctor
codegraphcontext stats .
```

`command -v`가 실패하거나 doctor/status가 실행되지 않을 때만 설치한다. 이미 정상인
도구를 작업 도중 재설치·업그레이드하지 않는다. CGC 미가동 동안 CodeGraphContext 에는 이 규칙을
적용하지 않는다 — doctor/stats 가 실패해도 재설치하지 않는다(원인은 설치가 아니라 공유 DB,
「CodeGraphContext 현재 상태」).

### 미설치 시 설치

CodeGraph의 macOS/Linux 공식 standalone installer는 자체 runtime과 CLI를 설치한다.

```bash
curl -fsSL https://raw.githubusercontent.com/colbymchenry/codegraph/main/install.sh | sh
```

Node.js를 이미 관리하고 있다면 공식 npm 패키지도 사용할 수 있다.

```bash
npm install -g @colbymchenry/codegraph
```

CodeGraphContext는 TossOS 워크스테이션에서 `uv` 격리 도구로 설치한다. `pipx`를 쓰는
환경에서는 `pipx install codegraphcontext`도 가능하다.

```bash
uv tool install codegraphcontext
```

CGC 미가동 동안 신규 설치도 하지 않는다(「CodeGraphContext 현재 상태」).

설치 후 새 셸에서 경로와 진단을 다시 확인한다.

```bash
codegraph --version
codegraphcontext version
codegraphcontext doctor
```

CodeGraph의 `codegraph install`은 Codex/Claude 등의 전역 설정을 수정할 수 있다.
TossOS는 저장소의 `.mcp.json`, `.codex/config.toml`, `.claude/settings.json`을
동기화하여 사용하므로 에이전트가 이를 무조건 실행하지 않는다. Codex 설정 조각만
확인해야 할 때는 파일을 쓰지 않는 다음 명령을 사용한다.

```bash
codegraph install --print-config codex
```

**모든 TossOS 체크아웃 · 연결 worktree 에서 codegraph 설치 · 업그레이드(`codegraph upgrade` ·
`codegraph install` · 설치 스크립트)를 실행하지 않는다.** 다른 디렉터리(예: 홈)에서 실행한다.
`codegraph upgrade` 는 cwd 에서 `codegraph install --refresh` 를 돌려 `.mcp.json` 의
`--path . --no-watch` 를 지우고 `.claude/CLAUDE.md` · 루트 `AGENTS.md` · `.codex/config.toml` 과
전역 Claude 설정을 고칠 수 있다(v1.6.7 코드). 업그레이드 뒤에는 각 체크아웃의 `git status` · `git diff` 와
git 밖 전역 파일(`~/.claude/settings.json` · `~/.claude.json` · `~/.claude/CLAUDE.md` ·
`~/.codex/config.toml`)을 점검하고, 각 체크아웃을 아래 `make sdd-sync-full` 로 전체 재색인한다.
코드 근거 · 실측은 `.claude/CLAUDE.md` 「하네스 주석 (Claude)」.

### 프로젝트 최초 초기화

새 checkout에 인덱스가 없을 때 한 번 실행한다.

```bash
codegraph init .
codegraphcontext index .
```

CGC 미가동 동안 `codegraphcontext index .` 는 직접 실행 · 설치하지 않는다(「CodeGraphContext 현재 상태」).

TossOS의 표준 진입점은 아래 `make sdd-sync`다. CodeGraph의 `.codegraph/`가 없으면
초기화하고, 있으면 증분 sync하며, CodeGraphContext와 TossOS 전용 GBrain도 함께
갱신한다.

### 직접 질의

```bash
codegraph query "<symbol-or-question>"
codegraph context "<symbol-or-task>"
codegraph callers "<symbol>"
codegraph callees "<symbol>"
codegraph impact "<symbol>"

codegraphcontext update . --quiet
codegraphcontext report .
codegraphcontext stats .
```

CGC 미가동 동안 위 `codegraphcontext` 질의는 직접 실행 · 설치하지 않는다(「CodeGraphContext 현재 상태」).

기존 함수나 민감 경로를 수정할 때는 최소한 definition/context와 callers, impact를
확인한다. CodeGraphContext 보고서는 후보 문맥으로만 사용하고 현재 HEAD와
Function Logic Map으로 교차검증한다.

공식 설치 문서:

- CodeGraph: [https://github.com/colbymchenry/codegraph#1-install-the-cli](https://github.com/colbymchenry/codegraph#1-install-the-cli)
- CodeGraphContext: [https://codegraphcontext.github.io/getting-started/installation/](https://codegraphcontext.github.io/getting-started/installation/)

## 설치·동기화 명령

아래 명령은 실행 범위 설명이다. `make test`, `make test-seams`, `make test-race`,
`make sdd-check`, `make gate`는 전체 범위로 확장될 수 있으므로 실행 전에 내용을 확인한다.
전체 시험·전체 gate는 해당 작업에 대한 사용자 명시 요청 없이 실행하지 않는다. 문서만
변경한 경우 문서 검토와 해당 동기화 검사만 수행한다.

```bash
make sdd-doctor              # 필수 CLI/skill/config 실재 확인
make sdd-sync                # CodeGraph/CodeGraphContext/GBrain 증분 갱신 (CGC 는 TOSSOS_CGC_ENABLED=1 일 때만 — 「현재 상태」)
make sdd-sync-full           # 전체 재색인
python3 tools/sdd/sdd_sync.py --full --no-gbrain  # GBrain 단계 없이 전체 재색인(.sdd/index-state.json 기록은 같이 남음)
make sdd-check               # CodeGraph worktree freshness + memory/config/PM/tests/doctor
make sdd-check-ci            # 위에서 워크스테이션 전용 둘을 뺀 부분집합 (CI가 도는 것)
```

`make sdd-sync`는 현재 tracked/untracked 소스 fingerprint를 로컬 상태에 기록한다.
`make sdd-check`는 CodeGraph hard-evidence fingerprint 불일치를 차단하고,
CodeGraphContext/GBrain 불일치는 advisory 경고만 출력한다.

### 저장소 밖의 외부 SDD 인터프리터

워크트리 안에 local venv 를 두면 안 되는 경우(격리 게이트 워크트리 등)에는 repository 밖의
도구 환경을 기존 고정 requirements로 준비해 doctor와 뒤따르는 SDD 명령에만 명시적으로 넘긴다.

```bash
uv venv /tmp/tossos-sdd-venv
uv pip install --python /tmp/tossos-sdd-venv/bin/python -r tools/sdd/requirements.txt
SDD_PYTHON=/tmp/tossos-sdd-venv/bin/python make sdd-doctor
SDD_PYTHON=/tmp/tossos-sdd-venv/bin/python make sdd-check
SDD_PYTHON=/tmp/tossos-sdd-venv/bin/python make gate CHANGE=<change-id>
```

`SDD_PYTHON` is doctor-only routing: when it is absent, doctor retains the existing
`.sdd/.venv/bin/python` probe and setup hint. When it is explicitly present, empty,
relative, non-executable, repository-local by lexical path or resolved target, or
missing/mismatched against the exact `typedb-driver==...` pin in
`tools/sdd/requirements.txt`, doctor fails without a local fallback. Its diagnostic
reports `mode`, raw and resolved interpreter paths, and the dependency result. This
never selects a comparison base, and does not alter the advisory
interpreter behavior of `tools/sdd-history/refresh_indexes.py`.

### CI가 도는 SDD 검사 — `sdd-check-ci`

`make sdd-check`의 검사 중 둘은 GitHub 러너에서 돌 수 없다. `sdd-doctor`는 로컬에
설치한 CLI(rtk·openspec·codegraph·gbrain)를 보고, `check_index_freshness.py`는
codegraph 실행 파일과 gitignore된 `.sdd/index-state.json`을 본다 — 후자는 worktree마다
다르므로 checkout에는 없다. 나머지(에이전트 부트스트랩 동기화, 기억 원장, PM 번호 계약,
`compileall`, `make sdd-test`)는 전부 돌 수 있고, 그 부분집합이 `sdd-check-ci`다.
`.github/workflows/ci.yml`의 `sdd-checks` job이 이 타깃 하나를 부른다.

목록은 Makefile 한 곳에만 있다. 옮길 수 있는 검사를 새로 더할 곳은 언제나
`sdd-check-ci`이고, `sdd-check`에 직접 더하면
`tools/sdd/test_ci_runs_portable_sdd_checks.py`가 실패한다 — 검사는 존재하는 것으로
막지 못하고 도는 곳이 있어야 막는다(a118).

`tools/logic-map/check_analysis.py`는 여기 없다. 그 검사는 번들을 유도 당시 소스에
묶으므로 change 하나의 **완료** 게이트(`make gate` 5/10단계)에서만 참이다. 2026-09-02
측정으로 활성 change 31개 중 통과는 1개뿐이고 나머지 30개는 AST 소스 해시 stale 15 ·
넓어진 수정 집합의 FLM 누락 11 · base-commit 누락/무효 4다. 저장소 전체로 켜면
첫날부터 빨갛다.

GBrain 실행 파일은 StockOS와 같은 전역 설치를 재사용하지만 데이터 홈은 TossOS 전용이다.
MCP와 CLI가 모두 `tools/sdd/gbrain_project.py`를 경유하므로 다른 프로젝트의 `gbrain serve`
단일-writer 잠금이나 기억 데이터와 충돌하지 않는다. 기본 색인은 `--no-embed`이므로
로컬 LLM이나 외부 임베딩 API 키가 없어도 코드·키워드·심볼 검색을 사용할 수 있다.

### GBrain 단일 프로세스와 busy 복구

PGLite는 데이터 홈당 한 프로세스만 열 수 있다. Codex와 Claude가 같은 저장소에서 동시에
MCP를 초기화해도 `tools/sdd/gbrain_project.py`의
`.sdd/gbrain-home/.gbrain/tossos-process.lock` kernel flock이 먼저 시작한 GBrain만
허용한다. 후발 프로세스는 PGLite 내부에서 기다리지 않고 즉시 exit 75와
`[gbrain-project] busy:` 진단을 반환한다. flock은 프로세스가 crash/SIGKILL로 종료되어도
커널이 회수하므로 이 파일을 수동 삭제할 필요가 없다.

동시에 여러 에이전트가 작업할 때 GBrain MCP는 한 세션만 사용할 수 있다. 다른 세션은
advisory GBrain 없이 CodeGraph hard evidence와 파일 memory를 사용한다. 활성 MCP 중
`make sdd-sync`를 실행하면 GBrain은 `advisory busy` warning으로 건너뛰고
CodeGraph/CodeGraphContext 동기화는 계속한다. GBrain freshness는 소유 세션 종료 후 다음
`make sdd-sync`에서 갱신된다. 이 예외는 exit 75와 `[gbrain-project] busy:`가 함께
확인된 경우에만 적용한다. 일반 nonzero source probe, source registration, sync 오류는
GBrain freshness를 갱신하지 않고 기존처럼 incomplete로 보고한다.

중복 프로세스가 의심되면 삭제·종료 전에 다음 세 항목을 함께 확인한다.

```bash
pgrep -af 'gbrain serve'
cat .sdd/gbrain-home/.gbrain/brain.pglite/.gbrain-lock/lock
tr '\0' '\n' </proc/<pid>/environ | grep '^GBRAIN_HOME='
```

같은 `GBRAIN_HOME`의 `gbrain serve` 중 PGLite lock JSON의 `pid`가 살아 있고
`refreshed_at`이 steal grace(기본 600초) 안에서 갱신된 프로세스만 현재 소유자다.
복구가 필요하면 **비소유 GBrain 자식에만** 먼저 `SIGTERM`을 보내고 종료를 확인한다.
소유자, Codex/Claude 부모 프로세스, `.gbrain-lock` 디렉터리는 자동 종료·삭제하지 않는다.
fresh heartbeat의 legacy 소유자가 있으면 새 wrapper도 이를 busy로 인식하며, dead PID나
stale heartbeat 정리는 GBrain 자체의 token-checked stale-lock recovery에 맡긴다.

TypeDB/Neo4j 서비스 실행 상태는 doctor가 보고하지만 CI hard gate가 아니다. background worker의 외부 graph sync는
`TOSSOS_TYPEDB_SYNC=1`, `TOSSOS_CONTEXT_GRAPH_SYNC=1`로 명시적으로 활성화한다.

## 불변 규칙

- 주문 실행은 토스 공식 Open API 경로만 사용. WTS는 조회 전용. 엔진 배선은 official-only 브로커임을 테스트로 증명해야 한다
- 토스 계좌가 포지션의 최종 권위. 불일치 시 신규 진입 차단, 청산 지속
- **실계좌 보호는 기계적으로**: 자동 테스트는 실계좌 주문 발생 금지. 테스트는 격리된 config 디렉터리(`t.Setenv`로 임시 경로)에서 실행하고, 실 endpoint 접근은 httptest 대체 없이는 금지. 문구가 아니라 테스트 인프라가 막는다
- upstream 동작 회귀 금지: 영향 범위의 관련 시험을 실행하고 미실행 범위를 명시한다
- push는 사용자 요청 시에만. upstream push URL은 DISABLED로 고정
- MIT LICENSE·원저작권 고지 유지, 시크릿·세션·로컬 DB(sidecar 포함) 커밋 금지
- 테스트 규율: 기능 커밋에는 해당 기능의 테스트가 같은 change 안에 존재하고 통과해야 한다(요구사항↔테스트 추적 가능). TDD(실패 테스트 선행)를 권장 절차로 하되, 검증은 이 추적성 기준으로 한다

## OpenSpec 적용 범위

- **change 필요**: 신규 기능, 동작 변경, 주문·위험·원장 등 안전 경로의 모든 수정
- **change 불필요**: 오탈자·주석·문서 수정, 리팩터링 없는 의존성 patch 업데이트, 테스트만 추가
- **긴급 경로(Hotfix)**: 라이브 장애·실거래 손실 긴급 복구에만 허용. 필수 — 사람 승인, rollback 계획, 최소 재현·최소 테스트, review 통과, 다음 작업일 내 OpenSpec 사후 sync, postmortem 기록(issues.md)

## 예외 경로

- **스펙 결함 발견 시 분류**: ① blocking(안전·동작 모순) → 구현 중단, `openspec/changes/<id>/issues.md`에 기록 후 Manager 호출 ② safe local(스펙 의도가 명백한 사소한 보완) → 구현하며 issues.md에 사후 기록 ③ editorial(오탈자) → 즉시 수정
- **막힌 task**: 3회 시도 실패 시 tasks.md에 `[blocked]` 표기 + issues.md 기록 후 다음 task로. WIP는 `wip/<task-id>` 사이드 브랜치에 보존(작업 브랜치에는 실패 상태 커밋 금지)
- **change 폐기**: changes/에서 삭제하고 후속 change proposal에 한 줄 사유 기록
- **동시 작업**: change당 활성 Teammate는 **1명**. 병렬이 필요하면 change를 파일 표면이 겹치지 않게 분할한다

## 위험도 분류


| 유형                         | 계약                          | 실행                         | 게이트                                   |
| ---------------------------- | ----------------------------- | ---------------------------- | ---------------------------------------- |
| Small (문서·도구·테스트만) | 불필요                        | 관련 범위 검증               | 셀프리뷰                                 |
| Normal (신규 기능)           | full change                   | TDD 및 관련 범위 시험        | Manager 리뷰                            |
| High-risk (아래 목록)        | full change + 적대적 Eng 리뷰 | TDD 및 필요한 관련 race/crash/변이 시험 | Manager 리뷰 + Pre-Edit 선언 |
| Hotfix                       | 사후 sync                     | verify 중심                  | review + postmortem                      |

High-risk 경로: 라이브 주문 제출·취소·정정, 손절/익절/사이징, Guardian·kill switch·운영 모드, intent journal·원장 스키마, reconciliation, retry matrix·rate limit, 인증·세션, 체결 감지.

## Pre-Edit 선언

비자명 production 코드 또는 기존 함수 내부 로직을 수정하기 직전, Teammate는 다음을
`review.md` 또는 change 분석 산출물에 선언한다. High-risk 경로에는 면제가 없다.
신규 leaf·문서·생성 tracker처럼 해당하지 않으면 `not-applicable` 사유와 변경 표면을 기록한다.

```text
Pre-Edit Gate:
- change id / task id:
- 대상 심볼(패키지.함수):
- CodeGraph definition/callers/callees/impact:
- CodeGraphContext 후보와 evidence reconciliation: (CGC: 선택 — 현재 not-applicable(미가동))
- 기존 동작 파악 근거: (현재 HEAD·기존 테스트·fixture·호출부 목록)
- Function Logic Map / Branch Test Map: 경로 또는 not-applicable
- upstream 상속 테스트 영향: yes/no (yes면 회귀 방지 방법)
- 실패 테스트 선행 작성: yes/no
- 설정·DB·journal 변경과 rollback: 영향/없음 + 근거
- 안전 불변식 §0 위반 여부 검토: 통과/차단
```

근거 없이 기존 함수 내부 로직을 수정하는 것은 금지된다. 확신이 없으면 "의존 있음"으로 간주하고 호출부·테스트를 먼저 확인한다.

## 완료 보고 금지 조건

다음 중 하나라도 없으면 "완료"라고 보고하지 않는다:

```text
실행한 테스트 명령과 실제 결과
변경 파일 요약 (diff stat)
change/task DoD 충족 여부
High-risk 경로 영향 여부
영향 범위의 upstream 회귀 검증 결과와 미실행 범위
Function Logic Map 적용/면제 근거
agent config sync·PM check 결과
CodeGraph/CodeGraphContext/GBrain freshness (CGC: 선택 — 현재 not-applicable(미가동))
OpenSpec archive 경로와 Story 1:1/파생 상태
Manager 또는 분리된 리뷰 패스의 판정
merge 또는 deploy 상태와 memory 승격 근거
남은 위험·미완료 항목
```

## 에이전트 실행 순서

```text
1. CLAUDE.md / AGENTS.md → .claude/CLAUDE.md → 이 문서 확인
2. memory recall
3. Delivery Story 선등록 → OpenSpec 계약/READY → base commit/proposal-freeze
4. CodeGraph hard evidence + 현재 HEAD·기존 테스트 확인
5. CodeGraphContext/GBrain 보조 문맥 → evidence reconciliation (CGC: 선택 — 현재 not-applicable(미가동))
6. 기존 함수 내부 편집이면 Go AST/Function Logic Map/Branch Test Map
7. Pre-Edit 선언
8. RED 테스트 → GREEN 최소 구현 → REFACTOR → VERIFY
9. 위험도에 따른 gstack guard/review/security/QA + 영향 범위 검증; 전체 gate는 해당 작업 명시 요청 시에만
10. Manager 또는 분리된 리뷰 패스의 diff·테스트 재검증
11. OpenSpec archive → Story 경로/PM 파생 상태 sync
12. 검증된 episodic retain → 반복 근거가 있는 canonical promotion
13. 완료 보고 (금지 조건 확인 후)
```

## 브랜치·커밋 규칙

- `main`: TossOS 제품 안정 브랜치
- `upstream-sync`: upstream 선별 반영 전용 브랜치 — 여기서 충돌 해소 후 main으로 merge. 반영 내역은 `docs/upstream-sync-log.md`에 기록
- 작업 브랜치: `feat/p<N>-<change-id>` (예: feat/p1-harden-execution-base). ※ feat/p0-foundation은 규칙 제정 전 생성분으로 유지
- 커밋: upstream 관례를 따라 `type(scope): 제목` + 구현 커밋은 task id 참조 (예: `feat(trading): 주문 상태기계 추가 [T1.4]`)
