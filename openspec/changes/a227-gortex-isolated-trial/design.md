# a227 Design

근거: `analysis/evidence.md`(1단계, 설치 0). 사용자 승인 「1번 승인 Gortex」(2026-12-05).

## 결정

- **D1 격리.** 증거 §「3단계 격리 설치 절차 초안」(3-0 ~ 3-6)을 따른다. 다음 차이를 둔다.
  - 측정 사본은 `git clone` 이 아니라 `git -C <a227 worktree> archive <base-commit> | tar -x` 로 만든다. `.git` 이 7 GB 라 디스크(30 GB 남음)를 아끼기 위해서다.
  - 사본에는 `.git` 이 없다. Gortex 가 git 을 요구하면 그 사실을 기록하고, 사본 안에 `git init` 과 커밋 1개를 만든다(원본과 무관).
  - 모든 gortex 실행은 래퍼(bwrap `--unshare-net` · `--ro-bind / /` · `--bind $ISO` · `env -i`) 안에서 한다. 래퍼 밖에서 하는 것은 다운로드 · 체크섬 · 압축 해제(`tar -t` 로 목록 먼저 확인)뿐이다.
  - **멈춤 조건:** 래퍼 밖 쓰기 하나(3-6 점검), `$ISO` 10 GB 초과, 래퍼 안 네트워크 시도 성공, 쓰기 도구 노출. 하나라도 걸리면 되돌리고 멈춘 뒤 Manager 에 보고한다.
- **D2 도구 노출.** 읽기 도구 allowlist(증거 3-4 의 `GORTEX_TOOLS` 14개) + `GORTEX_TOOLS_MODE=hide` + config `deny` 를 쓴다.
  - MCP 연기 시험: 래퍼에 JSON-RPC `initialize` → `tools/list` 를 넣어, 노출 도구 집합이 allowlist 의 부분집합인지 단언한다. 쓰기 계열 이름(edit · write · rename · delete · refactor · apply · admin · track · index_repository)이 0 이어야 한다.
  - 그다음 `get_callers` 를 한 번 불러 응답이 오는지 확인한다.
- **D3 정답 세트(ground truth).** 표준 라이브러리만 쓰는 Go 하네스(`analysis/_harness/`)를 만든다. `go list -deps -export -json` 의 export data 와 `go/importer` 로 `go/types` 를 채워 사본을 type-check 한다. `golang.org/x/tools` 를 들이지 않는다(규칙 17).
  - **호출자(F):** 저장소 안 함수 G 의 본문(그 안의 함수 리터럴 포함 — G 로 귀속)에 있는 호출식의 정적 피호출자가 F 이면 G 를 F 의 호출자로 센다. 정적 피호출자는 `types.Info.Uses` 로 푼 `*types.Func` 이고, 메서드 값 · 함수 값 참조는 별도 범주 「참조」 로 센다.
  - **피호출자(F):** F 본문의 정적 피호출자 중 저장소 안 함수만 센다.
  - **인터페이스 디스패치:** 인터페이스 메서드 호출은 「동적」 범주로 따로 세고, 정답의 구현 집합은 `types.Implements` 로 구한다. 구현 엣지(인터페이스 I → 구현 타입) 정답도 같은 방법으로 만든다.
  - **두 구성:** 무태그 + `_test.go` 포함, 그리고 `-tags tossos_testseams` + `_test.go` 포함. 시험 파일을 뺀 수치도 같이 낸다. 다른 빌드 태그 파일은 「정답 밖」 으로 수를 기록한다(증거 C8: 154개).
- **D4 표본.** 아래 둘을 합친다. 표본 목록 · 시드 · 선정 스크립트는 커밋한다.
  - (가) Manager 지정 12 함수: `ExitObserver.ObserveOnce` · `ExitObserver.submit` · `ExitObserver.applyFloor` · `ExitObserver.endExitOrderCycle` · `ExitObserver.runExternalBuyStage` · `ExitObserver.capAtSellable` · `Issuer.IssueReduction` · `Journal.recordExitJudgementTx` · `ExitObserver.recordGivebackMarks` · `ExitObserver.noteExitOrder` · `ExitObserver.writeExitOrder` · `Context.ExitObserver`. (12 개 모두 base `8d49705f9` 에 있음을 Manager 가 `rg -F` 로 확인함.)
  - (나) 고정 시드 무작위 28 함수: High-risk 패키지 `internal/app/engine` · `internal/execgw` · `internal/journal` · `internal/exitpolicy` · `internal/riskcalc` · `internal/protection` · `internal/reconcile` · `internal/auth` 의 비시험 FuncDecl 중 정답 호출자 ≥ 1 인 것.
  - 인터페이스 5개: `execgw.OrderPager` 와 정답에서 구현 수가 많은 순 4개.
- **D5 질의.**
  - Gortex: CLI `gortex query callers|calls|implementations --format json`(래퍼 안)을 쓰고, 안 되면 MCP `get_callers` · `get_call_chain` · `find_implementations` 를 쓴다. typecheck 모드와 `--semantic-mode callgraph` 모드를 각각 색인해 측정한다.
  - CodeGraph 1.6.7: a227 worktree 의 자체 색인(`make sdd-sync` 로 HEAD = base-commit 에 맞춘 것)에 `codegraph callers|callees --json --limit 1000 -p <a227 worktree>` 를 쓴다. 인터페이스 구현은 CodeGraph 에 해당 질의가 있으면 재고, 없으면 「해당 없음」 이다.
  - 이름 정규화(패키지 경로 · 수신자 · 함수 리터럴 귀속) 규칙은 하네스에 코드로 두고, 정규화 실패 건수를 보고한다. 이름이 같아 생기는 모호성은 파일 · 줄로 가른다.
- **D6 지표.** 도구 × 관계(호출자 · 피호출자 · 구현) × 구성마다 다음을 낸다.
  - 미시 · 거시 재현율과 정밀도. 함수별 원문 표는 `analysis/measure/` 에 둔다.
  - 거짓 양성 · 거짓 음성은 범주별로 센다(동적 디스패치 · 함수 값 · 시험 파일 · 빌드 태그 · 정규화 실패 · 기타). 각 범주에서 3건씩 손으로 확인한다.
  - 비용: 색인 벽시계 · 최대 RSS(`/usr/bin/time -v`) · 디스크.
  - 수치마다 판(Gortex v0.64.12, CodeGraph 1.6.7, go1.26.5)과 사본 SHA 를 적는다.
- **D7 판정 기준(사전 등록, 결과를 보기 전에 고정).** Gortex 가 「후보 생성 슬롯」 에 쓸 만하다는 것은 아래 셋을 모두 만족할 때다.
  1. 호출자 미시 재현율이 CodeGraph 1.6.7 보다 높다.
  2. 호출자 정밀도가 0.9 이상이다.
  3. 연기 시험과 3-6 점검을 모두 통과한다.
  - 셋 다 만족하면 보고서는 「채택 change 를 열 가치 있음」 으로 쓰고, 하나라도 빠지면 「가치 낮음」 으로 쓴다. 어느 쪽이든 최종 결정은 사용자가 한다.

## 위험

- 측정이 하네스의 정규화 결함을 재게 될 수 있다. 정규화 실패 건수를 보고하고 범주별 손 확인 3건으로 대응한다. 표본 크기(40)가 작아 수치에 불확실성이 크다.
- go-types 가 bwrap 안 읽기 전용 모듈캐시에서 실패하면 Gortex 는 tree-sitter 만으로 떨어진다. degraded 여부를 기록하고, 이 경우 typecheck 수치는 「degraded」 로 표시한다.
- v0.64.12 의 operator 자세 가드 누락: allowlist 와 연기 시험으로 확인한다. 측정 사본에 쓰기가 생겨도 사본이라 허용하되 기록한다.
