# a210 review

## 3.2 적대적 리뷰 (2026-11-28)

- 보이스: 구현자(Opus)와 별도 컨텍스트의 적대적 리뷰 에이전트 1. 처분: Manager(Fable). 처분 구현 · 기록: 구현자.
- 대상: 커밋 `06e6a3e30` · `04d025520` · `adfd5e80b`(base `8db0463b7`).
- 리뷰 원문은 Manager 가 보관. 아래 「발견」은 Manager 가 옮긴 요지, 「처분」은 Manager 처분 원문 그대로.

| # | 발견(요지) | 심각도 | 처분(원문) | 구현 · 증거 |
|---|---|---|---|---|
| F1 | 표지 `A210_TEST_HOME_BOX` 가 있으면 값 검증 없이 `m.Run()` — 위조 · 잔류 표지면 기본 경로가 실제 HOME 으로 떨어짐(리뷰어가 probe 로 재현: marker=forged 에서 DataDir=<HOME>/.local/share/tossos 에 씀) | should-fix | 수리: 자식 갈래에서 표지 디렉터리가 존재하고 `TOSSOS_DATA_DIR == filepath.Join(marker,"tossos")`(XDG 셋도 같은 상자 안인지) 확인, 아니면 stderr 한 줄 + `return 1`(fail-closed). 두 사본 모두. RED: 위조 표지 시험(별도 하위 프로세스로 띄워 rc≠0 과 HOME 무변화 단언, 또는 검증 함수를 분리해 단위 시험) 먼저. | 새 시험 `a210_box_marker_test.go`(엔진 · `cmd/tossctl`): 위조(없는 경로) · 잔류(있지만 경로 env 불일치) 표지로 자식을 띄워 rc≠0 · 거절 문구 · 자식 HOME 아래 파일 0 을 단언. RED(수리 전) 두 패키지 모두 FAIL — 자식 rc 0, `<자식 HOME>/.local/share/tossos/a210-probe` 생성(`analysis/review-f1/red/`). 수리: `a210CheckInheritedBox`(표지 디렉터리 존재 + 경로 env 넷이 `filepath.Join(marker, sub)` 와 같음) 실패 시 `a210: 물려받은 상자 표지 거절: …` + rc 1. GREEN 두 패키지 PASS(`analysis/review-f1/green/`, `-v` 로 하위 시험 둘 PASS 기록). 한계: 부모 시험이 경로 env 를 바꾼 뒤 자식을 띄우면 그 자식도 거절됨(지금 그런 자리 0 — a135 · a166 · mcp 자식은 경로 env 를 안 바꿈). |
| F2 | panic · 시한 초과 시 `defer RemoveAll` 이 안 돌아 `/tmp` 에 상자가 남음(재현됨) | — | 수리 안 함 — 주장을 「정상 종료 시 무잔여, 비정상 종료 시 /tmp 에 시험 자료만 남을 수 있음(실제 사용자 경로 아님)」으로 좁힘. | `analysis/measurement.md` 「잔여물 주장의 범위」. 코드 변경 없음. |
| F3 | 「누수원은 하나」는 HEAD 범위만. 컨테이너 이후 35 묶음 중 23 은 그 시험 도입(06066149b, 10-31) 이전이고 모양(13·15 설정)도 다름 | 문구 정정 + 측정 1 건 | 측정 추가: base 에서 `cmd/tossctl` 을 `-skip '^TestA166EngineDecoratorCannotRemoveRequiredBudget$'` 로 두 태그 상자 측정 → 0 이면 「HEAD 에서 그 시험 외 출처 0(측정)」. measurement.md · design 문구를 「HEAD 범위 유일 출처, 10-31 이전 23 묶음 출처 미상」으로. | 측정(`analysis/review-f3/`, base 를 임시 worktree 로 꺼내 측정 뒤 제거): 무태그 **0**, **태그 1** — 0 이 아님. 가려내기(`review-f3/bisect/`)로 둘째 출처 `engine_account_seq_recovery_test.go`(태그 전용, 2026-07-30 도입) 5 시험 각 1 을 찾음. 여섯 모두 뺀 태그 측정 **0**(`review-f3/skip-both/`). 그래서 문구는 「HEAD 범위 출처 **6 시험**(1 + 태그 5), 10-31 이전 출처 미상」으로 고침. 계수: 06066149b(2026-10-30T18:46Z) 이전은 컨테이너 이후 22 + 컨테이너 이전 판정 불가 1 = 23, 행 수 10·13·15(이후 15·16·17). 수리 뒤 GREEN 태그 0 — TestMain 이 여섯을 함께 덮어 추가 수리 없음. 고친 곳: `analysis/measurement.md` · `design.md` §6(〔구현자 정정〕 표시) · `analysis/code-context/facts.md` · `tasks.md` 2.1 주. |
| F4 | Manager 의 design.md §6 정정이 미커밋 | — | 위 문구 정정과 함께 커밋. §6 은 내 문장이니 사실이 틀린 곳만 고치고 표시. | §6 의 두 곳(누수원 문장 · 이전 묶음 문장)에 〔구현자 정정 2026-11-28, 리뷰 F3〕 표시와 취소선. 나머지 문장은 그대로. |
| F5 | 상자 env 목록이 `internal/testenv.Env`(internal/testenv/testenv.go:163)와 갈라짐 — 거기엔 `TOSSCTL_OPENAPI_KEY/SECRET` 비우기가 있음 | should-fix | search-first: testenv 를 **고치지 않고** 쓸 수 있으면(공개 목록·함수) 시험 파일에서 그것을 써서 사본을 없앨 것. 고쳐야만 쓸 수 있으면 고치지 말고 상자에 두 키 비우기만 더하고 이유 한 줄. 어느 쪽이든 기존 시험이 그 키를 기대하는 자리가 있는지 rg 로 먼저 세서 기록. | `testenv.Env` 는 공개 변수라 **고치지 않고 씀**: TestMain 이 `testenv.Env` 를 돌며 경로 이름 넷은 상자 경로, 나머지(`TOSSCTL_OPENAPI_KEY` · `TOSSCTL_OPENAPI_SECRET` · `TOSSCTL_LANG`)는 빈 값(`testenv.Isolate` 와 같은 규칙). 이름 목록 사본은 없어지고 경로 → 하위 디렉터리 표(`a210BoxedPaths`)만 남음 — `shortcut:` 주석으로 「testenv.Env 에 경로 env 가 더해지면 이 표에도」 명시. census(`analysis/review-f5-census.txt`): 세 이름을 `t.Setenv` 로 직접 주는 자리 15(엔진 2 · cmd 13), 실제 프로세스 값을 `os.Getenv`/`LookupEnv` 로 읽는 시험 자리 0, 나머지 언급은 가짜 getenv 표 · 주석 — 물려받은 값에 기대는 시험 0. `internal/testenv` 변경 0. |
| F6 | `a210PinGoDirs` 가 `go env -w GOCACHE` 설정(GOENV 파일)을 무시. 고정 자체는 필요(리뷰어 확인) | nit | 코드에 `// shortcut: GOENV 파일의 GOCACHE 설정은 무시함, 그런 설정이 생기면 go env 로 읽도록 바꿈` 류 한 줄. 그리고 주장 1 문구의 「캐시 디렉터리에도 쓰지 않음」은 거짓(자식 go 가 실제 go-build 캐시에 씀) → 「데이터·설정·tossctl 캐시」로 정정. | 두 사본의 `a210PinGoDirs` 주석에 `shortcut:` 한 줄 + 「상자로 가는 것은 데이터 · 설정 · tossctl 캐시 기본 경로뿐이고, 자식 go 는 이 고정값(실제 go-build 캐시)에 씀」. 주장 정정: 이 change 가 막는 것은 **데이터 · 설정 · tossctl 캐시 기본 경로**이며 go 빌드 캐시에는 씀. |
| F7 | FLM `function-logic-map.md` Calls 표 줄 번호가 편집 전(:18) · ast.json 은 편집 뒤(:19) | nit | 수리 — 일치시킬 것. TestMain 한 줄을 더 고치게 되면 번들 재생성. | Calls 표 · 머리말에 편집 전 :18 → 편집 뒤 `ast.json` :19 를 함께 적음. TestMain 은 더 안 고쳐 번들 재생성 불필요(`ast.json` sha 그대로, `check_analysis.py` evidence complete). |
| F8 | 하네스 사각 미기재 | 증거 문구 | measurement.md 에 하네스 사각 명시 — 가짜 HOME 안만 셈(절대경로·작업트리·/tmp 못 봄), env -i 가 GOCACHE 를 줘서 pin 갈래 미실행, 파일 수 지표라 출처 수 못 셈, 위조 표지 갈래 미측정(이제 1 의 시험이 덮음). | `analysis/measurement.md` 「하네스의 사각」 네 항목. F3 의 둘째 출처가 바로 「파일 수 지표라 출처 수 못 셈」의 실례. |

### 처분 뒤 검증

- 회귀(고친 두 패키지 전체, 두 태그, 가짜 HOME 상자): `analysis/green/summary.txt`(GREEN 3 회차) — 네 실행 모두 rc 0 · 상자 파일 0(cmd/tossctl 71.8s · 69.7s, 엔진 749.1s · 840.8s), 실행 뒤 `/tmp` 의 `a210-` 0(`green/tmp-leftovers.txt`).
- `make lint`: `analysis/verify/make-lint.log` — rc 0.
- `tools/logic-map/check_analysis.py --change a210-…`: evidence complete(required 1).

### 비례 원칙

- 생산 diff 0, High-risk 경로 아님. 변이 원장 · 다중 적대 리뷰: `not-applicable` — 시험 전용 change(design §4). 적대적 리뷰 1 은 사용자 지시로 수행(이 절).
- Function Logic Map: 기존 함수 1(`cmd/tossctl` `TestMain`) 번들 있음, 그 밖은 새 함수.

### 3.2 재리뷰 (2026-11-28) — blocker 0, nit

- 보이스: 같은 적대적 리뷰 에이전트의 재검토. 처분: Manager. 처분 원문을 그대로 옮김.

| # | 발견(요지) | 심각도 | 처분(원문) | 구현 · 증거 |
|---|---|---|---|---|
| N2 | `a210CheckInheritedBox` 가 상대경로 표지를 받아들임(리뷰어 재현: 표지 `rel5` + env 넷 `rel5/…` 에서 rc 1 은 a210 거절이 아니라 journal.DataDir 의 절대경로 거절이었음 — 아래 계층에 기댄 안전) | nit | 수리: 두 사본에 `filepath.IsAbs(marker)` 검사, 아니면 같은 거절 문구 형식으로 rc 1. `TestA210ForgedBoxMarkerIsRefused` 에 상대경로 하위 시험 하나 추가 — 수리 전 RED(rc≠0 이지만 a210 거절 문구 없음으로 FAIL)를 먼저 확인할 것. 거절 문구 단언은 a210 문구로(지점을 단언). | 하위 시험 `relative-marker`(자식 작업 디렉터리 안에 실제 `rel5` 를 만들고 env 넷을 `rel5/…` 로) 추가, 거절 단언을 `a210: 물려받은 상자 표지 거절:` 로 좁힘. RED(`analysis/rereview-n2/red/`): 두 패키지 `relative-marker` FAIL — 「a210 표지 검증에서 거절되지 않음」, 자식은 `DataDir: journal: TOSSOS_DATA_DIR must be an absolute path (got "rel5/tossos")` 로 멈춤. 수리: `a210CheckInheritedBox` 첫 줄에 `filepath.IsAbs` 검사(`%q 는 절대경로가 아님`). GREEN(`analysis/rereview-n2/green/`): 두 패키지 × 두 태그 `-run '^TestA210'` 하위 시험 셋 PASS, rc 0, 상자 파일 0, `/tmp` 잔여 0. |
| N1 | env 다섯을 서로 맞춰 위조하거나 TMPDIR 안 심링크로 HOME/.local/share 를 가리키면 검증이 통과해 기본 경로에 씀(리뷰어 재현 P1·P2) | nit | 한계로 기록, 수리 안 함 — 의도적 조작이라 위협 모델 밖 — YAGNI. review.md 「한계」에 한 줄, 코드에 `shortcut:` 주석 한 줄. | 두 사본의 `a210CheckInheritedBox` 주석에 `shortcut:` 한 줄. 아래 「한계」. |
| P | 부모 갈래: `testenv.Env` 에서 경로 이름이 빠지면 부모는 그 이름을 설정 안 함(자식이 시끄럽게 거절하니 fail-closed) | nit | 수리 안 함, review.md 에 한 줄. | 아래 「한계」. |

#### 한계

- 표지 검증은 「절대경로 · 존재하는 디렉터리 · 경로 env 넷이 그 안 정해진 자리」만 봄 — env 다섯을 서로 맞춘 위조나 `TMPDIR` 안 심링크로 실제 HOME 을 가리키게 하면 통과함(N1, 의도적 조작은 위협 모델 밖).
- 부모 갈래는 `testenv.Env` 에 든 이름만 설정함 — 거기서 경로 이름이 빠지면 부모는 그 이름을 안 돌리고, 자식 표지 검증이 그 이름 불일치로 rc 1 거절함(fail-closed, 부모 자신의 시험은 그 이름의 기본 경로를 씀).

#### 재리뷰 뒤 검증

- 편집은 `a210CheckInheritedBox` 의 검사 한 줄(+ 주석)과 새 하위 시험뿐 → 고친 두 패키지 전체 재실행은 생략하고 `-run '^TestA210'` 를 두 패키지 × 두 태그로 상자 안에서 돌림(사유: 상자 생성 · env 설정 갈래 무변경, 바뀐 것은 자식 갈래 검증 함수뿐이고 그 갈래는 이 하위 시험들과 기존 자식 재실행 시험만 탐). 직전 전체 회귀는 GREEN 3 회차(`analysis/green/`).
- `make lint` rc 0(`analysis/verify/make-lint.log`), `check_analysis.py` evidence complete.

## 3.3 gstack review (2026-11-28)

- 보이스: gstack review 1 회(구현자와 별도 컨텍스트). 결과 blocker 0 · should-fix 3 · nit 7 · advisory 1. 처분: Manager. 아래 「처분」은 Manager 처분 요지.
- 대상: HEAD `fa0e0dca8` 까지의 브랜치 diff.

| # | 발견(요지) | 심각도 | 처분 | 구현 · 증거 |
|---|---|---|---|---|
| S1 | 부모 상자 쪽을 고정하는 시험이 없음 — `git archive fa0e0dca8` 사본에서 `a210BoxedPaths` 의 `TOSSOS_DATA_DIR` · `XDG_DATA_HOME` 두 항목을 지우면 `-run '^(TestA210.*\|TestA166EngineDecoratorCannotRemoveRequiredBudget)$' ./cmd/tossctl` 이 전부 PASS 인데 가짜 HOME 에 `.local/share/tossos/audit.log` 가 생김 | should-fix | 수리: 두 패키지에 시험 하나씩 — `journal.DataDir()` · `candidate.DataDir()` · `config.DefaultPaths()`(토큰 캐시 포함)가 상자 아래이고 실제 HOME 아래가 아님을 단언. RED 는 변이 대조(같은 두 항목 삭제 사본, git archive, 측정 뒤 삭제) → `analysis/gstack-s1/` | 새 시험 `TestA210DefaultPathsResolveInsideTheBox`(`a210_boxed_defaults_test.go`, 두 패키지): DataDir 둘 + DefaultPaths 의 ConfigDir · CacheDir · TokenFile · CredentialsFile · SessionFile 이 `os.Getenv(a210BoxMarker)` 아래이고 `~/.local/share` · `~/.config` · `~/.cache` 아래가 아님. 현재 코드 PASS(`gstack-s1/head/`). 변이 대조(`git archive 9ef9e58b9` 사본, 두 사본의 두 항목 삭제 — `gstack-s1/mutation.diff`, 사본은 측정 뒤 삭제): 두 패키지 모두 새 시험 FAIL — `journal.DataDir = "<가짜HOME>/.local/share/tossos" 가 상자 … 밖임` · `… 가 HOME 기본 자리 … 아래임`, candidate 도 같음(`gstack-s1/mutant/`). 같은 사본에서 새 시험만 `-skip` 하면 rc 0 인데 상자에 `.local/share/tossos/audit.log` 1(`gstack-s1/mutant-without-new-test/`) — 리뷰어 재현과 같은 구멍을 새 시험이 닫음. |
| S2 | Story 수락 조건 · title · found_by.how 가 엔진 귀속이라 측정과 모순(수락 1 · 수락 3) | should-fix | design §6 기준으로 고침: 수락 1 = cmd/tossctl RED 1 → GREEN 0(두 태그, 출처 6 시험), 엔진은 대조 시험 1 → 0; 수락 3 = 기존 함수 1(cmd/tossctl TestMain) FLM 번들; title 「시험 바이너리가 운영 audit 에 쓰지 않는다」 류. PM `--check` · generated 재생성 | `docs/pm/portfolio/stories/STORY-TOS-a210.yaml` 의 title · found_by.how · acceptance 6 항목을 고침. tracker 재생성, `generate_master_tracker.py --check` 통과. |
| S3 | 두 사본의 「같은 내용」 주석이 거짓(TestMain 유무 · MkdirTemp 접두사 · 머리 주석이 다름) | should-fix | 다른 자리를 이름으로 적을 것 | 두 사본 머리 주석: 「상자 갈래 코드는 같고, package 줄 말고 다른 곳은 넷: 머리 주석, TestMain 자리, MkdirTemp 접두사, 자식 재실행 · go 하위 프로세스 예시」. |
| N-a | 표지 문자열 `"A210_TEST_HOME_BOX"` 와 env 넷을 시험에서 손으로 베낌 | nit | 수리: 상수 `a210BoxMarker`, `a210BoxedPaths` 순회 | `a210_box_marker_test.go` 두 사본. |
| N-b | `exec.Command(os.Args[0], …)` + `cmd.Dir` 는 상대경로 실행(`./engine.test`)에서 거짓 FAIL | nit | 수리: `os.Executable()` | 두 사본. |
| N-c | HOME · XDG_CONFIG_HOME 둘 다 없으면 rc 1 | nit | 수리 안 함(한계 기록) — fail-closed, 실사용 환경 없음 | 아래 「3.3 한계」. |
| N-d | 주석 사실 오류 셋 | nit | 수리: 「testenv.Isolate 와 같은 규칙」(Isolate 는 TOSSCTL_LANG 안 건드림), 「a135 · a166 · mcp」를 패키지별로, 「go list · go env」→ 엔진 go list(a087) · cmd go build(system_update_wiring) | 두 사본 주석. 엔진은 a087 `go list` 와 a112 구조 시험이 부르는 testenv `go env GOROOT` 둘, cmd/tossctl 은 `system_update_wiring` `go build`(rg 로 확인). 자식 재실행은 엔진 a135, cmd/tossctl a166 `TestA166MonitorMainExitOne` · mcp. |
| N-e | `help_convention_test.go` 영어 doc 주석에 상자 가두기가 없음 | nit | 수리: doc 주석에 한 구(본문은 더 고치지 말 것), FLM 필요 여부는 check_analysis 로 | doc 주석 두 줄 추가. `check_analysis` 가 AST hash stale 로 거절 → `ast.json` · `risk-pattern-report.md` 재생성, FLM Calls 표 줄 번호를 :19 · :21 로 맞춤 → evidence complete. TestMain 본문 무변경. |
| N-f | 부모 상자 root 가 TMPDIR 상대경로면 상대경로 | nit | 수리: `filepath.Abs`(실패 시 rc 1) | 두 사본: `MkdirTemp` 결과를 `filepath.Abs`, 실패면 만든 디렉터리를 지우고 `a210: 시험 상자 경로 절대화 실패:` + rc 1. |
| N-g | darwin · Windows 에선 UserConfigDir 가 XDG 를 무시 | nit | 수리 안 함(한계 기록) — CI · 운영 Linux 뿐. 주석에 「Linux 기준」 명시만 | 두 사본 `a210BoxedPaths` 주석. 아래 「3.3 한계」. |
| ADV | testenv 로 통합 | advisory | 이번 범위 밖 | 후속 후보: 두 사본의 상자 갈래를 `internal/testenv` 의 TestMain 용 함수로 합치기(비시험 Go 변경이라 별도 change). |

### 3.3 한계

- N-c: `HOME` 과 `XDG_CONFIG_HOME`(또는 `XDG_CACHE_HOME`)이 둘 다 없으면 `a210PinGoDirs` 의 `os.UserCacheDir` · `UserConfigDir` 가 실패해 시험을 돌리지 않고 rc 1(fail-closed). 그런 실사용 환경 없음.
- N-g: 경로 해석은 Linux 기준 — darwin · Windows 의 `os.UserConfigDir` · `UserCacheDir` 는 XDG 를 안 읽어 상자가 설정 · 캐시 경로를 못 돌림. CI · 운영은 Linux 뿐.
- 새 S1 시험은 상자가 `~/.local/share` · `~/.config` · `~/.cache` 아래(예: `TMPDIR` 을 그 아래로 둔 환경)이면 거짓 FAIL 함 — 그런 설정은 지금 없음.

### 3.3 처분 뒤 검증

- 회귀(상자 생성 갈래 N-f 편집 + 시험 추가라 고친 두 패키지 전체 × 두 태그, 가짜 HOME 상자): `analysis/green/`(4 회차) — 네 실행 모두 rc 0 · 상자 파일 0(cmd/tossctl 무태그 68.407s · 태그 70.325s, 엔진 무태그 747.243s · 태그 838.009s), 실행 뒤 `/tmp` 의 `a210-` 0(`green/tmp-leftovers.txt`).
- `make lint` · `check_analysis` · `openspec validate --strict` · PM `--check`: `make lint` rc 0(`verify/make-lint.log`), `check_analysis` evidence complete, strict validate 통과, PM `--check` 통과.

### 비례 원칙 `not-applicable` 사유

- **변이 원장**: `not-applicable` — 생산 diff 0 · High-risk 경로 아님(시험 전용 change, design §4). S1 의 변이 대조 1 건은 리뷰 처분으로 한 것이고 원장은 아님.
- **다중 적대 리뷰**: `not-applicable` — 같은 사유. 적대적 리뷰 1(재리뷰 포함) + gstack 1 은 사용자 지시로 수행.
- **Function Logic Map**: 기존 함수 1(`cmd/tossctl` `TestMain`) 번들 있음(N-e 로 재생성), 그 밖은 새 함수 · 새 파일이라 대상 아님.

## 완료 게이트 (2026-11-29, 사용자 「a210 게이트 승인」)

- 선행: 4.1 체크(`70c59a8aa`) → `--record-landing` = `9ef9e58b9`(커밋 `469a7f312`) → `git merge origin/main` = Already up to date
  (origin/main = base `8db0463b7`, rebase 아님) → 4.2 체크 · tracker 재생성(`b9c763ef7`) → `UV_OFFLINE=1 make sdd-infra` rc 0(워크트리 venv 없음).
- `make sdd-sync` 1 회차 rc 2(advisory 둘: codegraphcontext · GBrain 1800s 시한 초과, CodeGraph 는 이 워크트리에 새로 init)인데 그 뒤
  `make sdd-check` rc 2 — `[index-freshness] FAIL: CodeGraph hard-evidence index is missing or stale`. 원인: 지문(`git ls-files --others` 포함)에
  이 change 안에 두던 미추적 로그(`analysis/gate/`)가 들어가 sync 뒤에도 바뀜. 로그를 워크트리 밖으로 옮기고 다시 잼(원문 `analysis/gate/round1-precheck/`).
- `make sdd-sync` 2 회차 rc 2(advisory 둘 시한 초과: codegraphcontext update 300s · GBrain 1800s — a208 선례와 같음), HEAD `b9c763ef7` 무변(전진 없음,
  `head-before-sync2.txt` · `head-after-sync2.txt`), `make sdd-check` rc 0(`CodeGraph hard-evidence index matches the worktree`, advisory 둘 stale WARN).
  codegraph status 워밍업 0.39s · 0.45s.
- **1 회차 — HEAD `b9c763ef7`, rc 0, `GATE PASS`(11/11)** — 원문 `analysis/gate/gate-1.log` · `gate-1.rc`(01:44:42Z → 02:28:24Z, 끝난 뒤 HEAD 무변 · 미커밋 0):

| 단계 | 결과 |
|---|---|
| ① tasks.md | OK |
| ② 미완료 태스크 | OK(0건) |
| ③ 짝 change | OK(선언 없음) |
| ④ review.md | OK |
| ⑤ Function Logic Map | OK — base `8db0463b711a` → landed `9ef9e58b9` required 1, evidence complete or diff-proven exempt |
| ⑥ make sdd-check | OK(codegraphcontext · gbrain advisory stale WARN — 판정 아님) |
| ⑦ make test | OK |
| ⑧ make test-seams | OK |
| ⑨ make test-race | OK(engine 이름 목록 244.8s) |
| ⑩ make vet | OK |
| ⑪ openspec validate | OK — (가) a210 strict valid · (나) 저장소 전체 오류 0; advisory 저장소 strict 8 passed / 49 failed(57) |

- 게이트 로그의 `ok` 패키지 줄 254, `FAIL` 줄 0. 게이트는 ⑦ · ⑧ 을 실제 HOME 에서 돌림(사용자 승인 범위) — 끝난 뒤 운영 audit stat 은 그대로
  (size=256524, mtime 2026-11-28 20:18:12 +0900, 파일은 안 엶).
