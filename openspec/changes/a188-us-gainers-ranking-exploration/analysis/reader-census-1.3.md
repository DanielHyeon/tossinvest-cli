# 1.3 순위·규칙 이름 읽는 자리 (2026-12-06, HEAD 2e69ba4f6 = base 13af6c2e2 + 문서 2커밋)

방법: `rg`(아카이브·원장·골든 제외)와 CodeGraph(`codegraph_explore`, primary checkout 색인 — main 6bd2f0e5e, 이 패키지 소스는 병합 HEAD 와 같음). 다른 브랜치는 `git grep feat/a184-kr-jev-warning-live-lane`(2a12b2449).

## `rankingType`(a128 패키지)

| 자리 | 용도 |
|---|---|
| `tools/a128-jev-shadow-probe/collect.go:82` | 선언(const) |
| `collect.go:361` (`probe.cycle`) | 랭킹 요청 type |
| `collect.go:463` (`probe.cycle`) | 입력 상태 `ranking_type` |

같은 이름의 `tools/a140-breakout-signal-shadow/shadow.go:23` 은 다른 패키지(a140)의 상수 — a188 과 무관.

## `selectionRuleFor`

| 자리 | 용도 |
|---|---|
| `selection.go:229` | 정의 |
| `collect.go:375` (`probe.cycle`) | 원장 `selection.rule` |
| `main.go:211` (`runCommandWithOptions`) | 기동 로그 |
| `selection_test.go:185-187` | 기본 이름 고정 시험(10,30)·(5,20) |

## 규칙 문자열을 고정값과 대조하는 소비자

| 자리 | 고정값 | 비고 |
|---|---|---|
| a184 브랜치 `tools/a184-jev-warning-signal/ledger.go:40` | `jev_screen10_of_random45_of_top100_le_order_cap` | 다르면 정지 — 기본 이름 불변 필요(D3) |
| a184 브랜치 `ledger.go:36` | `state_rev` = `a128-s3` | a188 과 무관하나 a231 의 `stateRev` 변경(a128-s5)이 이 대조에 걸림 |
| a184 브랜치 `prereg_v2_test.go:13-14`, `helpers_test.go:72` | 1판 random30·2판 random45 이름 | 시험 픽스처 |
| `tools/a128-jev-shadow-probe/s4_test.go:297` | `…random30_of_top100…@a128-s3` | 로트 이름 고정 |
| `tools/a145-jev-offline-analysis/test_analysis.py:187`, `testdata/pre-s4-golden.json` | `jev_screen1_of_random3_of_top100…` | 오프라인 분석 픽스처 |
| `testdata/pre-s4/report-base.golden.md` | `…random30_of_top100…@a128-s3` | 보고서 골든 |

`of_gainers` 를 읽는 자리: 0.

## 편집을 막는 고정 — a166 census (task 1.2 진행 중 발견)

`internal/accountbudgetruntime/testdata/a166-wiring/shapes.json` 이 a128 `main.go` 의 네 함수 본문을 gofmt 텍스트로 고정함:
`main`, `dispatch`, `runCommand`, `runCommandWithOptions`. census 시험(`a166_wiring_census_test.go:209-216`)은 본문이 다르면
「reviewed function shape changed」로 실패함. `--ranking` 플래그는 `runCommandWithOptions` 안의 지역 `FlagSet` 에만 정의할 수 있으므로
design D1 대로 하면 이 시험이 깨지고, 고치려면 `internal/` 아래 `shapes.json` 을 고쳐야 함(이번 배정은 `internal/` 편집 금지).

실측(저장소 밖 사본 `/tmp/claude-1000/a188-census-450040/`, `git archive HEAD cmd internal tools go.mod go.sum`, `GOFLAGS=-trimpath`, 전용 GOCACHE, 측정 뒤 사본 삭제):

- 변이(플래그 한 줄 `ranking := flags.String("ranking", …)` + `_ = ranking` 추가) — `go test -run TestA166WiringCensusBaseline ./internal/accountbudgetruntime/`:

```
    a166_wiring_census_test.go:303: reviewed function shape changed: tools/a128-jev-shadow-probe/main.go||runCommandWithOptions
FAIL
FAIL	github.com/JungHoonGhae/tossinvest-cli/internal/accountbudgetruntime	0.276s
FAIL
```

- 무변이 대조군(같은 사본에 HEAD 의 main.go 복원):

```
ok  	github.com/JungHoonGhae/tossinvest-cli/internal/accountbudgetruntime	0.276s
```

선례: `shapes.json` 갱신 커밋 `3af104af9`(a189) · `cc3dfd256`(a192) · `0951a2f48`(a203) · `5f7fc848a`/`11c1df0c7`(a218).
