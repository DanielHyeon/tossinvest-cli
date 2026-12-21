# TossOS 언어별·아키텍처별 리팩토링 및 최신 문법 통합 가이드

2026-12-20 · 로컬 HEAD `4027fc727` · Claude Code와 Codex 공용

> 먼저 실패한 작업과 다음 작업이 독립적인지 확인한다. 한 종목의 시세 조회가 실패하면 그 종목만 건너뛸 수 있다. 주문 접수 여부를 확인하지 못했다면 같은 주문을 다시 보내기 전에 실제 상태부터 확인한다.

**첫 작업으로 권하는 범위**는 주문 응답 유실과 부분 체결 회귀 시험이다. 복구 조건을 먼저 고정한 뒤 후보 조회와 원장 성능을 각각 측정한다. 이 문서에서 최신 문법은 현재 빌드 기준에서 쓸 수 있는 안정 기능을 뜻한다. 도구가 더 높은 버전이더라도 모듈 최소 버전을 올리는 변경은 분리한다.

| 작업 | 먼저 볼 절 | 검토할 결과 |
|---|---|---|
| 주문·청산 장애 | 9, 9.1, 9.2 | 미확정 보존과 보호 지연 |
| Go·Python·SQL 변경 | 3, 5, 6 | 오류 전파, 정확도와 성능 |
| 운영 콘솔·설치 | 7, 8 | 화면 상태, 중단 후 복구 |
| 작업 계획·인수 | 10–12 | 범위와 완료 증거 |

### 통합 범위와 변경 이력

- 2026-12-19 원문 `TossOS_Refactoring_Guide.md`의 1–12절을 유지했다. 4절 Rust는 도입 검토용이며 기존 프롬프트와 Cargo 정책 예시를 포함한다.
- 2026-12-20 초판은 Go 예시와 주문 복구, 원장 성능, 선별 시험을 3절과 9.1–9.4절에 추가했다.
- 보완판에는 전략 간 조정, 공통 사건 자료, 운영 화면과 성과 지표, 빌드 태그별 실행 명령을 9.5–9.8절에 추가했다. 12절의 참조 상태도 바로잡았다.
- KIS 전용 179–181초 재현 코드와 StockOS 파일별 수정안은 해당 프로젝트에서 관리한다. TossOS에서는 조회 증거의 신선도와 중복 주문 방지 조건을 독립적으로 시험한다.

## 1. 프로젝트 기준

이 문서는 검토 시점의 프로젝트 설정과 개발 지침을 바탕으로 작성한 제안서다. 2절부터는 기존 안전 규칙을 구현에 적용하는 권장 방법을 설명한다. 문법 선택은 프로젝트가 지원하는 버전을 기준으로 한다.

| 확인한 설정 | 적용 대상 | 기준 |
|---|---|---|
| `go.mod`, `Dockerfile` | 엔진·원장·CLI·콘솔 | Go 1.25.0 |
| `internal/journal/journal.go`, `readonly.go` | 거래 원장 | SQLite, Go 드라이버 modernc.org/sqlite v1.54.0 |
| `auth-helper/pyproject.toml` | 브라우저 인증 | Python 3.11 이상. 다른 도구는 개별 환경 확인 |
| `internal/console/` | 운영 콘솔 | Go html/template과 JavaScript |
| `website-fumadocs/package.json` | 문서 사이트 | Next.js 16.1.6, React ^19.2.4, TypeScript ^5.9.3, pnpm 10.27.0 |
| `install.ps1`, `deploy/`, `scripts/` | 설치·운영 | PowerShell과 각 파일의 셸 선언 |
| Rust | 향후 도입 시 | 추적 중인 .rs 파일과 Cargo.toml 없음 |

### 현행 개발 절차

- `.claude/CLAUDE.md`의 안전 불변식과 승인된 OpenSpec을 우선하고 `docs/WORKFLOW.md`의 상세 절차를 따른다.
- 한 Story를 한 change로 관리한다. 기억 조회, 명세 확인, CodeGraph와 현재 코드 대조를 거쳐 대상 함수와 호출자를 확인한다.
- 기존 Go 함수 본문을 고치면 시험 함수까지 함수별 로직 맵(FLM)을 준비한다. 분기와 부수 효과를 문서 근거로 삼기 전에도 AST로 확인한다. 고위험 변경은 분기별 시험표(BTM)와 수정 전 선언을 준비한다.
- 실패 시험 확인 → 최소 구현 → 구조 개선 → 검증 → gstack 리뷰 순으로 진행한다. 고위험 경로는 관련 변이 시험과 적대적 리뷰를 포함한다.
- 전체 시험과 전체 게이트는 해당 작업에서 명시적으로 요청받았을 때 실행한다. CodeGraph만으로 시험 범위를 확정하지 않는다.
- LIVE 주문, 운영 토글, 승인 버튼을 자동 조작하지 않는다. 토글 OFF 동작을 보존하고 손절과 비상 청산을 지연시키지 않는다.
- 시크릿, 세션, 계좌 정보, 포지션과 금액을 로그나 기억 저장소에 남기지 않는다.

**정정 제안** — 기존 지침의 “DB 상태 확인은 Postgres 직접 쿼리”는 거래 원장의 실제 연결 방식과 다르다. “대상 저장소의 엔진을 확인한 뒤 읽기 전용으로 직접 조회한다. TossOS 거래 원장은 SQLite를 기준으로 한다.”로 구체화할 것을 권한다.

## 2. 공통 개발 프롬프트

~~~text
작업 대상, 유지할 동작, 검증 범위를 먼저 적는다.
저장소 지침과 승인된 명세, 현재 코드와 시험을 확인한다.
기존 구현과 표준 라이브러리를 우선하고 신규 의존성은 승인 후 추가한다.
구조 개선과 거래 정책 변경을 분리한다. 관련 없는 파일은 일괄 수정하지 않는다.

실패한 단계, 원인, 영향, 후속 조치를 남긴다.
독립 작업만 계속하고 공통 전제나 상태가 미확정이면 종속 작업을 중단한다.
오류 무시, 검사 비활성화, 기대값 완화로 경고를 없애지 않는다.
불필요한 복사와 공유 상태를 줄이고 데이터 변경 책임자를 명확히 한다.
복잡한 조건은 왜 필요한지 한국어 주석으로 설명한다.

변경 전후 같은 조건에서 빌드, 정적 분석, 관련 시험을 실행한다.
경고 0개를 목표로 삼고 기존 경고와 신규 경고를 구분한다.
고위험 경로는 변경마다 영향과 시험 결과를 검토한다.
미실행 항목, 남은 경고, 예외의 위치와 사유를 보고한다.
~~~

| 실패 상황 | 계속할 작업 | 제한할 작업 |
|---|---|---|
| 한 종목의 시세 조회 실패 | 다른 종목 분석 | 해당 종목의 신규 판단 |
| 공통 환율·한도 조회 실패 | 독립 조회와 보호 작업 | 해당 값에 의존하는 신규 위험 노출 |
| 주문 전송 후 응답 유실 | 상태 조회와 대사 | 미확정 주문 재전송 |
| 체결 저장 실패 | 복구와 보호 작업 | 같은 원장을 전제로 한 후속 거래 |
| 보고서 생성 실패 | 무관한 작업 | 해당 보고서 배포와 성공 표시 |
| 상위 작업 취소 | 자원 정리와 상태 보존 | 남은 작업의 신규 실행 |

## 3. Go 1.25

| 검토 대상 | 권장 문법 | 주의점 |
|---|---|---|
| 검색·정렬 | `slices.Contains`, `slices.Index`, `slices.SortFunc` | 동일 값의 순서를 유지해야 하면 SortStableFunc 검토 |
| 반복·경계값 | `for i := range n`, `min`, `max` | 시작값·증가폭·자료형이 같을 때 적용 |
| 초기화 | `clear` | 슬라이스 길이는 유지되고 공유 배열에 영향을 줌 |
| 오류 분류 | `fmt.Errorf`와 %w, `errors.Is`, `errors.As` | 문자열 비교를 피하고 원인 보존 |
| 독립 오류 수집 | `errors.Join` | 부분 성공과 전체 실패 구분 |
| 동시 작업 | `sync.WaitGroup.Go` | 함수 내부 panic 금지. 오류 전달·취소는 별도 설계 |
| 시간 의존 시험 | `testing/synctest` | 격리할 수 있는 타이머와 동시성 시험에 적용 |
| 성능 측정 | `b.Loop()`, `-benchmem` | 동일 입력에서 할당량까지 비교 |

- 일반 오류에 panic을 쓰거나 recover로 실패를 숨기지 않는다. 오류 반환값을 확인한다.
- context.Context를 첫 인자로 전달한다. 상위 문맥이 취소되면 남은 항목의 신규 처리를 중단한다.
- 구조체 복사 비용은 벤치마크로 확인한다. 포인터 변경 후에는 수명과 경쟁 조건을 재검토한다.
- 금액·수량·환율의 단위와 반올림 순서를 보존한다. 경계값을 시험한다.
- 불필요한 any, reflection을 줄인다. unsafe와 go:linkname을 새로 사용하지 않는다.

### Go 문법을 적용하는 판단 기준

- Go 1.25에서 추가된 `WaitGroup.Go`는 수명만 관리한다. 한 요청 실패로 전체를 취소할지, 해당 종목만 건너뛸지 먼저 정한다. 공유 맵 갱신은 결과 수집자에게 모으거나 별도 동기화한다.
- `testing/synctest`는 타이머와 내부 채널의 순서를 재현할 때 검토한다. 실제 소켓이나 SQLite I/O가 있는 시험은 기존 가짜 시계와 저장소 대역을 유지한다.
- 후보 정렬에서 동점의 입력 순서가 의미가 있으면 안정 정렬을 쓴다. 원본이 맵에서 왔다면 안정 정렬만으로 재현성을 얻을 수 없으므로 기존 보조 정렬 키까지 확인한다.
- 루프에서 즉시 중단해야 하는 경우와 다음 항목으로 넘어갈 경우를 분리한다. 주문 전송 뒤 취소는 미전송의 증거가 되지 않는다.

다음은 읽기 전용 조회의 오류 원인을 유지하는 Go 예시다. 상위 계층에서 `errors.Is`로 취소·시간 초과를 구분할 수 있다. 실제 오류를 기록할 때는 민감정보를 제거한다.

~~~go
func readSnapshot(ctx context.Context, read func(context.Context) error) error {
    if err := ctx.Err(); err != nil {
        return err
    }
    if err := read(ctx); err != nil {
        return fmt.Errorf("read snapshot: %w", err)
    }
    return nil
}
~~~

### 검증 예시

위험 관리 패키지를 바꾼 경우의 예다. 전략 중재·조정의 빌드 태그 지정은 9.8절을 참조한다. 실제 범위에는 추이 의존 패키지와 소스·시험 데이터를 직접 읽는 시험도 고려한다.

~~~bash
go vet ./internal/risk/...
go test -count=1 ./internal/risk/...
go test -race -count=1 ./internal/risk/...
go test -run '^$' -bench=. -benchmem ./internal/risk/...
~~~

변경 파일은 `gofmt -l`로 확인한다. `make lint`는 전체 패키지와 tossos_testseams 태그 검사까지 포함하므로 범위를 먼저 확인한다.

## 4. Rust 도입 검토용 프롬프트 (선택)

~~~text
Rust stable과 프로젝트가 지정한 Edition 및 최소 지원 버전을 지킨다.
신규 프로젝트는 환경이 지원하면 Edition 2024를 우선 검토한다.

unwrap(), expect(), unwrap_err(), expect_err(), unsafe를 사용하지 않는다.
운영 분기에 panic!(), todo!(), unimplemented!()를 남기지 않는다.
Result와 Option을 구분하고 match, if let, let else, ?로 오류를 처리한다.
?가 전체 배치를 끝내지 않도록 항목별 함수와 배치 조정 함수를 구분한다.
실패한 항목의 이유를 기록하고 독립적인 다음 항목을 처리한다.

소유권 오류를 피하기 위한 clone을 사용하지 않는다.
읽기에는 &T, &str, &[T], 변경에는 필요한 범위만 &mut T로 빌린다.
소유권 이전이 맞으면 move를 사용한다. 불필요한 collect와 String 생성을 줄인다.
수명 문제를 강제적인 'static 지정이나 메모리 누수로 해결하지 않는다.
범위가 불확실하면 get을 사용하고 정수 오버플로 정책을 명시한다.

cargo check와 cargo clippy 경고를 0개로 만들고 마지막에 cargo test를 실행한다.
금지 항목이 필요해 보이면 적용 전에 위치·이유·대안·위험을 목록으로 제시한다.
검사를 우회하거나 미실행 시험을 통과로 보고하지 않는다.
~~~

### Cargo.toml 정책 예시

개별 패키지 기준이다. 워크스페이스에서는 공통 설정과 각 멤버의 상속 여부를 확인한다.

~~~toml
[lints.rust]
unsafe_code = "forbid"
unused_must_use = "deny"

[lints.clippy]
unwrap_used = "deny"
expect_used = "deny"
panic = "deny"
todo = "deny"
unimplemented = "deny"
redundant_clone = "deny"
clone_on_copy = "deny"
~~~

~~~bash
cargo fmt --all -- --check
cargo check --workspace --all-targets
cargo clippy --workspace --all-targets -- -D warnings
cargo test --workspace
~~~

cargo check는 종료 코드와 경고 출력을 함께 확인한다. 서로 배타적인 기능은 지원 조합별로 검사한다. Clippy가 모든 불필요한 복사를 찾아내지는 않으므로 리뷰에서 수명과 소유권을 확인한다.

**과거 검토 기록** — TossOS 루트에서 cargo check, cargo clippy, cargo test 모두 Cargo.toml을 찾지 못해 종료 코드 101을 반환했다. Rust 검증이 시작되기 전에 중단됐다.

## 5. Python

- 인증 도구에서는 `list[str]`, `dict[str, int]`, `str | None`을 사용한다. 다른 스크립트는 실행 환경을 확인한다.
- 값 객체는 dataclass를 검토한다. 변경이 불필요하면 frozen=True를 고려하고 가변 기본값에는 default_factory를 사용한다.
- 파일과 연결은 context manager로 닫고 경로는 pathlib.Path로 조합한다. 대량 입력은 순차 처리한다.
- 예상 가능한 예외를 구체적으로 처리하고 `raise ... from exc`로 원인을 보존한다. 인증 응답 전체를 출력하지 않는다.
- asyncio.TaskGroup에서는 한 작업의 예외로 다른 작업이 취소될 수 있다. 독립 항목의 예상 가능한 실패는 작업 안에서 처리하고 상위 취소는 전파한다.
- 하위 프로세스의 종료 코드와 결과 파일의 내용을 확인한다. 시험이 0건 발견되면 예상한 시험 수와 대조한다.

~~~bash
python3 -m unittest discover -s tools/sdd -p 'test_*.py'
~~~

변경한 시험 폴더에 맞춰 경로를 조정한다. Ruff와 mypy는 이미 사용 중이거나 도입을 승인한 경우 적용한다.

## 6. SQL과 SQLite

1. 필요한 컬럼을 명시하고 값은 파라미터로 바인딩한다. 동적 식별자는 허용 목록에서 선택한다.
2. 반복 조회는 실제 쿼리 수와 `EXPLAIN QUERY PLAN`을 확인한 뒤 개선한다. 인덱스 추가 시 쓰기 비용도 측정한다.
3. 거래 기록의 고유 키와 중복 처리 기준을 명시한다. 동일 체결 재수신과 여러 건의 부분 체결을 구분한다.
4. 트랜잭션 안에서 네트워크 응답을 기다리지 않는다. 외부 요청과 로컬 기록 사이에 프로세스가 중단될 경우의 복구 절차를 시험한다.
5. NULL, 0, 미확정 상태를 구분한다. 집계 누락을 임의로 0으로 바꾸지 않는다.
6. 운영 원장은 읽기 전용으로 확인한다. 마이그레이션과 복구는 시험 데이터에서 검증하고 배포된 이력은 보존한다.

## 7. 운영 콘솔과 문서 사이트

### Go html/template과 JavaScript

- 조회, 화면 모델 생성, 렌더링, 이벤트 처리를 분리한다. 자동 이스케이프를 유지하고 외부 값을 template.HTML이나 innerHTML로 직접 삽입하지 않는다.
- 요청 중, 접수, 미확정, 실패, 완료를 구분한다. 갱신 실패 시 마지막 성공 시각과 지연 상태를 표시한다.
- 중복 클릭과 늦게 도착한 응답의 덮어쓰기를 막는다. 애니메이션과 화면 갱신이 비상 조작을 지연시키지 않도록 한다.
- 데스크톱과 태블릿에서 초점, 키보드 조작, 스크롤 유지, 네트워크 오류를 확인한다. 실제 주문·승인·토글 버튼은 조작하지 않는다.

### TypeScript, React, Next.js

- 외부 입력은 unknown으로 받고 타입 가드로 좁힌다. `satisfies`, `import type`, 판별 가능한 유니온을 활용하고 무리한 단언과 검사 무시를 피한다.
- 파생값은 렌더링 과정에서 계산한다. 사용자 동작은 이벤트 핸들러에서 처리하고 Effect는 외부 동기화에 사용한다. 메모이제이션은 측정 후 적용한다.
- Next.js 16의 Proxy 전환 시 `website-fumadocs/middleware.ts`의 다국어 처리와 /home, /en/home 리다이렉트를 전후 비교한다.
- 문서 사이트의 `pnpm types:check`는 변경 이력 동기화, MDX 처리와 Next 빌드를 포함한다. 생성 파일 변경을 확인하고 중복 빌드를 피한다.

## 8. 설치와 배포

| 대상 | 구현 기준 | 검증 |
|---|---|---|
| Bash·sh | 선언한 셸에 맞춰 변수 인용, 종료 코드, 임시 파일 정리, 삭제 경로를 확인한다. 엄격 모드를 일괄 적용하지 않는다. | bash -n 또는 sh -n, 사용 가능한 경우 ShellCheck |
| PowerShell | 정식 명령 이름, Join-Path, try/catch/finally를 쓴다. 외부 명령의 $LASTEXITCODE를 확인한다. | 경로 공백, 권한 오류, 설치 중단과 재실행 |
| Docker | 빌드와 실행 이미지를 분리하고 시크릿과 불필요한 도구를 제외한다. | 격리된 환경에서 종료·재시작 후 원장 상태 비교 |

운영 반영은 별도 요청 범위에서 `docs/operations.md`의 이미지 재빌드 및 컨테이너 재시작 절차를 따른다.

## 9. 아키텍처별 책임과 회귀 시험

아래 표는 설계 검토 기준이다. 현재 호출 관계는 변경별로 CodeGraph와 실제 코드, AST를 대조해 확정한다.

| 영역 | 리팩토링할 때 유지할 책임 | 대표 시험 |
|---|---|---|
| CLI·콘솔 | 입력 검증과 결과 표시, 실행 계층 호출 | 미확정 응답을 성공으로 표시하지 않음 |
| 애플리케이션 | 실행 순서, 취소, 오류 격리 | 한 종목 실패와 전체 취소 구분 |
| 도메인 | 가격, 시각, 환율, 정책을 명시적 입력으로 받음 | 같은 입력에서 같은 판단, 경계값 검증 |
| 전략 | 후보·신호·근거 생성, 직접 주문 방지 | 동일 시점 리플레이와 운영 판단 비교 |
| 위험·자금 | 한도와 노출 검증, 확인 실패 시 신규 위험 차단 | 한도 누락과 동시 요청 |
| 주문·브로커 | 요청 식별과 상태 전이, API 응답 변환 | 접수 후 응답 유실, 부분 체결 뒤 취소 |
| 원장·대사 | 중복 방지와 복구, 미확정 상태 보존 | 같은 체결 재수신과 중단 후 재시작 |
| 비상 보호 | 일반 작업 지연과 분리, 기존 보호 유지 | 큐 포화 시 보호 지연과 중복 실행 확인 |
| 동시성 | 소유자, 종료 조건, 락 순서와 큐 한도 명시 | 취소 중 종료, 경합, goroutine 누수 |
| 관측·분석 | 처리 지연 측정, 민감정보 제거 | 통계 저장 실패가 주문 경로에 미치는 영향 확인 |

### 사례 — 주문 응답이 유실된 경우

주문 접수 직후 연결이 끊기면 재전송으로 중복 주문이 생길 수 있다. 다음 흐름을 모의 브로커 시험의 기준으로 삼는다.

~~~mermaid
flowchart TD
    A[주문 응답 유실] --> B[미확정 상태 기록]
    B --> C[주문 및 체결 내역 대사]
    C --> D{실제 상태 확인}
    D -->|접수 또는 체결| E[기존 주문과 연결]
    D -->|미접수 확정| F[승인된 재처리 조건 확인]
    D -->|확인 불가| G[재전송 보류 및 알림]
~~~

최초 전송 횟수, 대사 전 재전송 0건, 재시작 후 동일 주문 식별, 부분 체결 수량 보존을 확인한다.

### 9.1 주문 미확정과 복구 경계

아래 값은 로컬 구현의 기본값이다. 실제 적용 설정과 증권사 계약을 구분한다.

| 코드 위치 | 현재 역할 | 변경 시 보존할 조건 |
|---|---|---|
| `internal/execgw/retry.go` | 일반 조회의 재시도 분류 | 일반 재시도 경로에 주문 변경 요청을 섞지 않는다. |
| `internal/execgw/indoubt.go` | Resolver.Resolve, scanBoth, absenceCorroborated | 조회 전용으로 유지한다. OPEN·CLOSED 페이지를 모두 확인한다. |
| `internal/execgw/replay.go` | 기존 요청의 주문번호 복구 | 허용 근거, 저장 본문, 동일 키, 유효기간, 간격, 횟수를 매번 검사한다. |
| `internal/journal/fills.go` | RecordFill과 classifyFillRefusal | 누적 체결 진전과 중복 수신, 순서 역전을 구분한다. |
| `internal/reconcile/mismatch.go` | 원장과 외부 관측값 불일치 처리 | 불일치의 발견과 수정 권한을 분리한다. |

기본 설정은 최소 3회 관측, 최소 45초 관측 구간, 5초 간격, 최대 5분, 페이지 상한 50이다. 5초마다 빈 결과를 세 번 받아도 45초 요건이 남는다. 주문 가능 금액과 해당 종목 보유량을 기준값과 대조한다. 기준값 누락이나 다른 주문의 개입으로 설명이 불가능하면 미확정 상태를 보존한다.

저장소의 `docs/migration/openapi.latest.json`과 replay.go는 clientOrderId의 유효기간을 10분으로 다룬다. 기본 여유 60초를 빼면 경과 시간이 9분 이상일 때 복구 전송을 거절한다. 8분 59초도 다른 조건을 모두 통과해야 한다. 키 충돌 응답만으로 최초 주문을 실패로 바꾸지 않는다. 실제 반영 전 최신 명세와 활성화 근거를 다시 확인한다.

### 9.2 장애별 시험과 관찰 지표

| 주입 사건 | 예상 동작 | 확인값 |
|---|---|---|
| 첫 페이지에 없고 둘째에 원주문 존재 | 기존 시도와 연결 | 신규 주문 0건 |
| 동일 주문이 두 목록에 나타남 | 주문번호로 중복 제거 | 주문 1개 |
| 서로 다른 두 주문이 일치 | 보류와 원인 표시 | 임의 연결 0건 |
| 누적 체결 4, 4, 7주 | 마지막 누적값 7주 | 신규 반영분 4, 0, 3주 |
| 10주 중 4주 체결, 잔여 6주 유효 | 기존 주문 효력과 실제 잔량 확인 | 동일 잔량 재주문 0건 |
| 재시작 직후 저장 본문 또는 복구 근거 누락 | 상태를 보존하고 경보 | 임의 복구 전송 0건 |
| 일반 조회 포화와 손절 신호 동시 발생 | 기존 보호 우선순위 유지 | 최초 요청 지연 p95·p99·최대값 |

비교용 입력은 가상의 계좌 ID, 영업일, 시장, 방향, 시도 ID, 원주문 ID, 누적 체결, 관측 시각, 페이지 완전성을 포함한다. 같은 조회를 여러 번 읽어도 독립 관측으로 세지 않는 시험을 권장한다. 지표는 비식별 집계로 남긴다.

### 9.3 원장 성능과 복구

`internal/journal/journal.go`는 해당 연결 풀에 MaxOpenConns 1을 설정하고 WAL과 synchronous=FULL, busy_timeout을 구성한다. WAL에서도 동시 쓰기에는 제약이 있다. 대기 원인을 찾기 전에 풀 크기나 내구성 설정을 바꾸지 않는다.

1. 동일한 가상 체결 자료와 초기 DB 복사본으로 단독 기록과 조회 병행을 각각 반복한다.
2. 연결 풀 대기, SQL 실행, 커밋, WAL 체크포인트 시간을 구분한다. 조회 건수와 중복 반영 수도 비교한다.
3. 원장 기록 전후에 프로세스 중단을 주입한다. 재시작 후 시도 ID, 누적 수량, 미확정 상태를 확인한다.
4. 개선안은 한 번에 하나만 적용한다. 지연이 개선돼도 체결 누락이나 보호 지연이 확인되면 채택하지 않는다.

### 9.4 실행한 시험과 재실행 범위

2026-12-20에 아래 선별 시험 6건이 통과했다. 로컬 Go 도구는 1.26.5였으며 Go 1.25 환경에서의 별도 빌드 검증은 남아 있다.

~~~bash
go test -mod=readonly ./internal/execgw -run '^Test(PartialFillInBothListsResolvesByDedup|SingleAbsentScanIsNotAFailure|ResolveFindsOrderOnSecondPage|AbsenceRefusedWhenHoldingsMoved|AbsenceRefusedWithoutBaseline|TwoDistinctOrdersStillPark)$' -count=1 -v
~~~

이전 검토의 `TestReplayIsOffWithoutAttestation`은 로컬 소켓 생성이 제한돼 판정하지 못했다. 모의 서버를 열 수 있는 격리 환경에서 별도 확인한다. 전체 시험, 경합 검사, 성능 측정, 실거래 검증은 이 문서의 수행 결과에 포함하지 않는다.

### 9.5 여러 전략이 같은 종목을 제안할 때

예를 들어 같은 계좌에서 같은 시장의 한 종목을 주간 가치 전략과 돌파 전략이 동시에 제안할 수 있다. 이때 후보 선정, 소유권 확인, 주문 허용은 별개 결정이다. 아래는 검토할 책임을 정리한 표다. 실제 활성 경로는 변경 시 호출자와 설정에서 확인한다.

| 코드 위치 | 확인할 결정 | 회귀 시험 |
|---|---|---|
| `internal/strategycoordinator/coordinator.go` | 시장 내 제안을 계좌·시장·종목·포지션 세대별로 묶고 같은 키의 중복을 합친다. | 수신 순서를 뒤집어도 선정 순서가 같고 서로 다른 종목은 각각 평가된다. |
| `internal/strategyarbiter/arbiter.go` | 한 범위에서 최대 한 건을 고른다. 최고점 동률, 점수 버전 불일치, 기존 소유권을 확인한다. | 임의의 동점 승자 0건. 기존 주간 전략 소유자를 높은 점수만으로 교체하지 않는다. |
| `internal/strategyshadow/shadow.go` | 실행이 꺼진 전략을 관찰할 수 있는 범위를 정한다. | 관찰 결과가 활성화 권한이나 주문 요청으로 승격되지 않는다. |
| `internal/strategyobserve/queue.go` | 기본 큐 용량은 256개다. 큐의 수락과 영구 저장은 별도 상태다. | 큐 포화·기록 실패·종료를 구분한다. 기록 지연이 청산을 막지 않는다. |
| `internal/exitpolicy/a218_scaled_price.go` | ScaledPrice는 십진 문자열을 유리수로 곱한 뒤 평가기 표기로 반환한다. | 가격 표기와 호가 정규화를 분리하고 기존 평가기 결과와 비교한다. |
| `internal/accountbudget/`, `internal/execgw/` | 관련 구현이 실제 요청 경로에서 호출되는지 확인한다. | 일반 조회와 보호 요청이 경쟁할 때 허용·거절·대기 시간을 나눠 집계한다. |

**검토 순서**는 동일 입력 재생, 선정 결과 확인, 승인·거절 근거 확인, 원장 변화 확인, 모의 전송 횟수 확인이다. 선정 결과가 같아도 원장에 두 시도가 생기거나 모의 전송이 늘면 회귀로 처리한다. 패키지 존재만으로 계좌 전체에 호출 예산이 적용된다고 판단하지 않는다.

### 9.6 두 엔진에서 공유할 수 있는 시험 자료

동일한 사건을 각 증권사의 모의 응답으로 변환한 뒤 최종 수량과 요청 수를 비교한다. 아래 JSON은 문서용 합성 예시다. 현재 테스트 러너가 이 형식을 자동으로 읽는다는 뜻은 아니다.

~~~json
{
  "case": "partial-fill-duplicate",
  "scope": {"account": "demo-A", "market": "KRX", "day": "2026-06-25",
            "symbol": "DEMO", "side": "SELL", "position_generation": 2},
  "attempt": "try-01", "order": "order-A", "ordered_qty": 10,
  "events": [
    {"scan": "s1", "at": "01:00:01Z", "list": "OPEN", "cum_fill": 4, "working": 6, "complete": true},
    {"scan": "s1", "at": "01:00:01Z", "list": "OPEN", "cum_fill": 4, "working": 6, "complete": true},
    {"scan": "s2", "at": "01:00:05Z", "list": "OPEN", "cum_fill": 7, "working": 3, "complete": true}
  ],
  "expect": {"fill_deltas": [4, 0, 3], "cum_fill": 7, "working": 3, "new_submits": 0}
}
~~~

- 같은 주문번호의 누적 체결이 4 → 4 → 7주이면 실제 반영량은 4 → 0 → 3주다. 남은 3주가 여전히 주문 중이므로 해당 잔량을 다시 보내지 않는다.
- 별도 사례에서는 같은 주문을 OPEN과 CLOSED에 중복 배치한다. 주문번호가 다르면 종목·가격·수량이 같아도 자동으로 합치지 않는다.
- 조회의 마지막 페이지 누락, 캐시 재사용, 원주문 발견 지연을 각각 주입한다. 조회 횟수와 독립 관측 횟수를 구분한다. 다른 증권사의 유예 시간이나 재주문 기준을 그대로 가져오지 않는다.
- 전략 비교용 입력에는 전략 ID·버전, 신호 시각, 당시 사용 가능했던 가격과 환율, 비용 정책을 고정한다. 단일 엔진 시험은 다른 저장소 없이 실행할 수 있어야 한다.

### 9.7 운영 화면과 성과 비교 기준

다음 항목은 추가할 화면과 분석 자료의 설계안이다. 운영 원장과 분석 집계의 변경 권한을 분리하고 운영 화면 조회 때문에 신규 주문 API가 호출되지 않도록 시험한다.

| 화면 질문 | 필요한 정보 | 표시·계산 기준 |
|---|---|---|
| 마지막으로 실제 조회한 시점은 언제인가? | 실제 조회 완료 시각, 캐시 여부, 다음 확인 예정 시각 | 화면 새로고침으로 마지막 성공 시각을 갱신하지 않는다. |
| 기존 주문과 어떤 관계인가? | 원주문, 시도, 정정·취소·후속 주문의 연결, 보류 사유 | 주문번호 확인과 체결 완료를 구분한다. |
| 현재 보호가 유효한가? | 보호 확인 시각, 활성 잔량, 청산 요청 상태 | 확인 불가를 정상으로 표시하지 않는다. |
| 실행이 얼마나 지연됐는가? | 신호·최초 전송·접수·첫 체결·완료 시각 | 최초 보호 요청 지연과 체결 지연을 나눈다. 누락은 미측정으로 표시한다. |
| 전략과 체결 품질을 어떻게 분리하는가? | 전략별 기준가, 수량 가중 체결가, 수수료, 세금, 환율 | 매수는 체결가−기준가, 매도는 기준가−체결가를 불리한 방향의 차이로 둔다. 체결가에 이미 반영된 차이를 다시 차감하지 않는다. |
| 동일 기간에 비교할 수 있는가? | 순손익, 최대 낙폭, 거래 수, 미체결률, 시장·기간·통화 | 동일 자본 기준과 평가 시점을 고정하고 표본 수와 제외 건수를 병기한다. |

두 전략의 실거래 결과만으로 증권사별 실행 차이를 단정하지 않는다. 먼저 같은 신호를 모의 재생해 실행 차이를 관찰한다. 계좌 원본과 주문 식별자는 일반 로그에 남기지 않는다.

### 9.8 추가로 확인한 시험 10건

전략 중재와 조정 시험 일부는 `//go:build tossos_testseams`가 있어 기본 실행에서 제외된다. 패키지의 PASS 외에 대상 함수의 RUN 줄과 건수를 확인한다. 2026-12-20 아래 명령으로 중재 3건, 조정 2건, 관측 큐 2건, 주문 대사 2건, 가격 표기 1건이 통과했다. 하위 사례는 중복 집계하지 않았다.

~~~bash
go test -tags tossos_testseams -mod=readonly -count=1 -v ./internal/strategyarbiter ./internal/strategycoordinator ./internal/strategyobserve ./internal/execgw ./internal/exitpolicy -run '^Test(ATieAtTheTopIsRefusedRatherThanBrokenArbitrarily|AnActiveWeeklyOwnerIsNotReplacedByAHigherScore|ProposalsUnderDifferentScoreVersionsAreIncomparable|SelectionOrderDoesNotDependOnSubmissionOrder|TheSameDedupKeyArrivingAgainCoalescesAndCountsADrop|QueueBlockedWriterDoesNotBlockProducerOrExit|QueueFullAndImmutable|ResolverNeverResubmits|ResolveIsIdempotent|A218ScaledPriceRendersLikeTheEvaluator)$'
~~~

이 시험은 기존 동작을 확인한다. 9.6절의 합성 JSON을 읽는 어댑터와 9.7절의 운영 화면은 구현하지 않았다.

## 10. 실제 검토 후보와 순서

줄 수는 검토 대상을 찾는 참고 자료다. 분리 여부는 변경 빈도, 결합도, 시험 범위와 성능 측정으로 결정한다.

| 파일 | 기준 줄 수 | 먼저 확인할 질문 |
|---|---:|---|
| internal/app/engine/exitloop.go | 2,191 | 판단과 실행을 분리해도 손절 시점이 유지되는가? |
| internal/journal/fills.go | 2,168 | 중복 수신과 부분 체결을 어떻게 구분하는가? |
| internal/candidate/store.go | 2,101 | 반복 조회를 줄여도 후보 정렬과 필터가 같은가? |
| internal/journal/position_campaign.go | 2,080 | 재시작 시 포지션 상태를 복원할 수 있는가? |
| internal/journal/strategy_dispatch_runtime.go | 1,734 | 실행 상태를 변경할 책임이 어디에 있는가? |
| internal/reconcile/mismatch.go | 1,601 | 불일치 감지와 복구 판단을 따로 시험할 수 있는가? |
| cmd/tossctl/console.go | 1,457 | 화면 조립과 실행 의존성을 분리할 수 있는가? |
| internal/verifylive/steps.go | 1,353 | 실제 주문 없이 단계별 판정을 시험할 수 있는가? |
| internal/optimization/store.go | 1,332 | 중복 집계를 줄였을 때 결과가 같은가? |

**권장 순서** — 검사 기준 정리 → 독립 도구와 콘솔 → 후보 조회 → 전략·위험 계산 → 원장·대사 → 주문·손절. 고위험 파일은 회귀 시험 설계부터 시작하고 구조 변경은 별도 change로 진행한다.

## 11. 완료 기준과 보고 양식

- 컴파일 오류, 신규 경고, 무시된 중요 오류와 발견된 데이터 경쟁은 0건을 목표로 한다. 전체 경고 0건을 요청받으면 기존 경고까지 확인하고 미해결 항목을 명시한다.
- 함수 50줄, 파일 500줄, 순환 복잡도 10, 중첩 3단계, 인자 5개는 검토를 시작할 때 참고할 제안값이다. 초과만으로 자동 분리하거나 통과를 차단하지 않는다.
- 성능 개선은 같은 입력과 환경에서 처리 시간, 할당량, 쿼리 수나 락 대기 시간을 비교한다. 기준 측정값이 없으면 개선율을 추정하지 않는다.

~~~text
대상 Story / change / 기준 커밋
변경 파일과 변경 이유
유지한 동작과 안전 불변식
실행 명령 / 대상 범위 / 종료 코드
시험 통과·실패·건너뜀 건수 / 미실행 범위와 이유
경고 수 변경 전 → 변경 후 / 신규·기존 구분
성능 측정 조건과 전후 결과
예외 목록 — 파일·위치·사유·대안·위험·제거 조건
남은 위험과 복구 방법
~~~

## 12. Claude Code와 Codex의 가이드 참조

2026-12-20 로컬 저장소에서 `AGENTS.md`, `CLAUDE.md`, `.claude/CLAUDE.md`, `.codex/agents.md` 네 곳이 `docs/engineering/TossOS_Integrated_Refactoring_Guide.md`를 참조하는 것을 확인했다. 아래는 이를 풀어 쓴 작업 지침이다. 링크는 읽을 자료를 지정하며 자동 검사 여부는 별도 확인한다.

~~~markdown
코드 작성 전 docs/engineering/TossOS_Integrated_Refactoring_Guide.md에서
공통 규칙과 대상 언어, 관련 아키텍처 절을 확인한다.
프로젝트 지원 버전에서 동작하는 안정 문법을 사용한다.
오류 처리, 상태 소유권, 동시성, 데이터 정합성과 안전 불변식을 검토한다.
변경 범위에 맞는 검사 결과와 미실행 항목, 예외 사유를 보고한다.
기존 안전 불변식, 승인된 OpenSpec 및 docs/WORKFLOW.md의 절차를 유지한다.
~~~

## 공식 참고 자료

- [Go 1.25 릴리스 노트](https://go.dev/doc/go1.25) · [sync](https://pkg.go.dev/sync) · [testing/synctest](https://pkg.go.dev/testing/synctest)
- [Clippy 설정](https://doc.rust-lang.org/stable/clippy/lint_configuration.html) · [Clippy CI 적용](https://doc.rust-lang.org/clippy/continuous_integration/index.html)
- [Python 3.11 코루틴과 태스크](https://docs.python.org/ko/3.11/library/asyncio-task.html)
- [Next.js Proxy 전환](https://nextjs.org/docs/app/getting-started/proxy)
- [SQLite WAL](https://www.sqlite.org/wal.html) · [토스증권 Open API](https://home.tossinvest.com/ko/open-api)
- [AWS 재시도와 멱등성](https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/) · [React Effect 적용 기준](https://react.dev/learn/you-might-not-need-an-effect)
