# a213 review

## 리뷰 등급과 not-applicable 사유 (2026-12-02, 구현자)

- **Function Logic Map: not-applicable** — 기존 Go 함수 본문 변경 0(생산 · 시험 모두, `analysis/verify/go-diff.txt`). gate ⑤ 대상 0.
  원인 주장(분기 · early return)은 손으로 읽지 않고 `tools/logic-map` AST 를 먼저 뽑아 근거로 썼다(`analysis/ast-evidence/` —
  `safeSourceGoDirectory` 분기 0 · return 1, `snapshotGoDistributionContext` 분기 21 중 줄 53, `realGoBinary` 분기 7).
- **변이 원장: not-applicable** — `docs/WORKFLOW.md` 「비례 원칙」: CI 설정 변경, High-risk 경로 · 게이트 판정 불변. 대신 로컬 권한 비트 대조 실험이 그 자리를 맡는다
  (`analysis/verify/mode-bit-experiment.{sh,txt}`): 같은 배포 사본 그대로 PASS(대조) · 루트 `g+w` FAIL(CI 와 같은 문구 · 줄 717/1023/1070) · `chmod -R go-w` PASS · 하위 `src` 만 `o+w` FAIL.
- **다중 적대 리뷰: not-applicable** — 같은 비례 원칙. 주문 · 위험관리 · 원장 · 대사를 건드리지 않는다.
  사용자 standing 지시(2026-11-28)에 따른 구현자별 적대적 리뷰 1 회 · gstack 리뷰 1 회는 Manager 가 진행한다(task 4.1).
- **proposal-freeze 리뷰:** 경량 — `openspec validate --strict` + 작성자 셀프 검토 + Manager 검증(WORKFLOW 「리뷰 게이트」 도구 등급).

## Pre-Edit 선언

- 대상: `.github/workflows/ci.yml` 의 job `test-and-build` · `seam-tagged-tests`(setup-go 뒤 두 단계 추가) · `test-and-build` · `sdd-checks`(Python 판본).
- 바꾸지 않는 것: `tools/a112-mb-us-source/**`(가드 · 생산 · 시험), `risk_pattern_report.py`, Makefile 타깃, 다른 workflow.
- 불변식: 각 job 의 기존 단계 · 순서 · 명령 그대로. 시험 skip 0.
- rollback: 커밋 revert.

## 구현 · 검증 기록 (2026-12-02, 구현자)

| 항목 | 원문 | 결과 |
|---|---|---|
| CI 실패 원문 | `analysis/ci-logs/run-46699863759-excerpt.txt` | 세 job 실패 줄 · setup-go 경로 · `go env GOROOT` · step env(`GOROOT` 미export, `GOTOOLCHAIN: local`) |
| Python 3.11 / 3.12 | `analysis/verify/python-fstring.txt` | 3.11.15 SyntaxError rc 1 · 3.12.3 rc 0 |
| 권한 비트 대조 | `analysis/verify/mode-bit-experiment.txt` | PASS · FAIL(root unsafe) · PASS · FAIL(unsafe directory) |
| a112 세 시험(로컬 `/usr/local/go`) | `analysis/verify/a112-three-*.txt` | 무태그 3/3 PASS rc 0 · `tossos_testseams` 3/3 PASS rc 0 (PATH go = `/usr/local/go`, root 755, go1.26.5) |
| `make sdd-check-ci`(Python 3.12) | `analysis/verify/make-sdd-check-ci.txt` | rc 0 (Python 3.12.3 — CI job `sdd-checks` 와 같은 타깃) |
| `make lint` | `analysis/verify/make-lint.txt` | rc 0 |
| Go diff | `analysis/verify/go-diff.txt` | 빈 출력(Go diff 0) — 바뀐 파일은 ci.yml · PM · 이 change 뿐 |
| ci.yml YAML 파싱 | `python3 -c 'import yaml…'`(pyyaml 있음) | 세 job · 단계 순서 확인. actionlint 는 로컬에 없음 — 미실행 |

## 남은 것 — 실제 CI run 으로만 증명됨

- 세 job 의 초록. 브랜치 `ci/a213-ci-green` push 만으로는 CI 가 돌지 않는다(트리거 `push: main` · `pull_request`).
- setup-go 배포 루트의 실제 소유자 · 모드(`ci-root-cause.md` 의 **추정**) — 새 단계 첫 줄이 찍는다.
- 두 원인 뒤에 가려진 다른 실패가 있는지.
