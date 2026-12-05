# a227 gstack 리뷰 — v3 몫(`8d49705f9..84a9c7474`)

- 대상: worktree `/home/daniel/tossos-work/a227`, 브랜치 `tools/a227-gortex-isolated-trial`, HEAD `4b6273f6a`.
- 범위: v3 Gortex 시험(하네스 · 측정 · 보고). v4(`84a9c7474..HEAD`)는 `gstack-v4.md` 가 이미 봤으므로 다시 보지 않았다. HEAD 가 v3 결과와 어긋나는지만 확인했다.
- 방식: gstack `/review`.
  - 핵심 패스는 본인이 했다.
  - 전문가 2(Testing · Maintainability)와 적대 패스 1(Claude 서브에이전트)을 따로 돌렸다.
  - Codex 외부 패스는 이 작업의 「네트워크 금지」 제약으로 돌리지 않았다. 외부 검토 칸은 **비어 있다**.
- 읽기 전용이다. 이 파일만 썼다.

## 판정

**BLOCKER 0 · P1 0 · P2 1 · P3 11**

판정 칸 수치는 원문으로 재현된다.
- 「가치 낮음」 의 근거는 기준 2(Gortex 만 찾은 엣지 4 · 피호출 1)다. 기준 2 는 어떤 셈법으로 세어도 미달이므로 판정은 뒤집히지 않는다.
- P2 1 건은 다음 Gortex 판으로 다시 잴 때(보고서 「사용자 결정」 의 재측정 계획) 수치가 조용히 틀릴 수 있는 경로다. 이번 데이터에는 해당 행이 0 건이다.

## 독립 확인한 것(결함 없음)

### 생산 diff 0
- `git diff --stat 8d49705f9 HEAD -- '*.go' ':!openspec'` 의 출력이 비어 있다.
- openspec 밖 diff 는 `docs/pm/**` 6 파일 28 줄뿐이다(Story 등록 · tracker 재생성).

### 판정 칸 수치
v3 `measure/metrics.json`(`84a9c7474` 판)에서 읽었다.

**Gortex typecheck · 호출자 · A · 시험 포함**
- truth 257, tp 256, fp 31, fn 1, precision 0.89198606.
- excluded: outside 19, 그 밖은 모두 0.
- 종류별: `TP|calls|lsp_resolved` 256, `FP|references|ast_inferred` 22, `FP|references|text_matched` 9. 보고서 표와 같다.

**CodeGraph · 같은 칸**
- truth 257, tp 253, fp 0, outside 17.
- 종류별: `TP|calls|exact-match` 32, `TP|calls|instance-method` 221.

**기준 2(`criterion2`)**
- `gortex_only_edges` 4, `distinct_callees` 1(`ObserveOnce` ← `TestA091*` 4 개).

**참고 칸** — 보고서 값과 모두 같다.

| 칸 | 값 |
|---|---|
| A · 시험 제외 | 70/71 · 0.875 대 71/71 · 1.0 |
| B · 시험 포함 | 0.9926 · 0.8725 대 0.9851 · 1.0 |
| 피호출자 A | 0.9933 · 0.897 대 1.0 · 0.9933(norm_fail 을 FP 로 셀 때 0.9551) |
| 구현 칸 Gortex | 정답 밖 9(4 · 1 · 2 · 0 · 2) |

### 「구성 밖」 19 · 17
`categories.jsonl` 의 원문 파일 9 개를 base `8d49705f9` 에서 열었다. 모두 첫 `//go:build` 줄이 `tossos_testseams` 다. 파일 경로가 없거나 외부인 출력이 「outside」 로 숨은 경우는 0 이다.

### 질의 원문 무결성
- Gortex 130 행: `is_error` 0, `error` 0. 호출자 40 행 모두 대상 노드로 들어오는 엣지가 1 개 이상이다.
- CodeGraph 85 행: `pick` ok 80 · 구현 5, `rc` 0 85/85.
  - `narrowed` 18.
  - `ambiguous_after` 는 `ManualBuyBoard` 2 행뿐이다(r1 확인과 같음).

### 하네스 자기 시험(커밋본, 격리 GOCACHE · `GOPROXY=off` · `GOTOOLCHAIN=local`, scratch 사본)
- `go test -v`: 12/12 PASS.
- `mutate.sh`: 대조군 GREEN.
  - 변이 9 중 8 이 CAUGHT 다.
  - 살아남은 `func-origin` 은 기록된 처분(동등 변이)과 같다.
  - 결과가 `harness-selftest.txt`(19:31 재실행)와 줄 단위로 같다.
- `python3 -I test_metrics.py`(HEAD 판): 18 시험 OK.

### 구현 리뷰 r1 처분(F1 ~ F7)은 실제로 반영됐다

| 항목 | 반영 위치 |
|---|---|
| F1 | `report.md:27` — `a091Rig.observer` 경유 4 건, 같은 모양의 다른 파일은 잡음, 원인 미확인 |
| F2 | `report.md:15` — 「문자상 미충족 · 목적 충족」 을 둘 다 적음 |
| F3 | `install/notes.md` 11 · 12 항 |
| F4 | `harness-selftest.txt` 갈아 끼움(커밋 `ff40b79c5`). 본 리뷰의 재실행과 같다 |
| F5 | `tasks.md` 1.2 · 2.1 ~ 2.5 · 3.1 ~ 3.5 · 4.1 `[x]` |
| F6 | `report.md:41` 끝 문장 |
| F7 | `report.md:76` 「닫음」 |

### 격리 증거
`install/smoke.txt` 의 isolation-3 가 다음을 모두 PASS 했다.
- IP 리터럴 80 · 443 연결 실패.
- 소켓 xdev 0 · all 0.
- docker 두 경로 `_ping` 실패.
- PID 5.
- ro 쓰기 6 곳 EROFS, 정책 파일 둘 `Permission denied`.

양성 대조는 넷 모두 탐지됐다.
- A: 소켓 1 · `_ping` OK 로 FAIL(= 탐지).
- B · C: fd 검사가 rc 97 로 막음.
- D: 래퍼 밖 경로 존재.

래퍼 `sandbox.sh` 의 `--unshare-all` · `--remount-ro /` · `env -i` · 정책 파일 ro 바인드는 design D1 · V2 · V4 · V6 와 같다.

### 보고 정직성 — 기준선 정정 줄
- `report.md:90-95` 「⚠ 정정」 이 있다. 「가치 낮음」 은 CodeGraph 대비일 뿐 CGC 대체 판정이 아니라고 적었다.
- `84a9c7474` 판에도 같은 문단이 있다.

### HEAD 와의 모순
없다.
- HEAD `metrics.json` 의 v3 칸은 값이 같다(tp · fp · truth · precision 바이트 동일). 새 필드(`precision_not_in_package_as_fp` · `strip_fail` · `no_answer_range` 등)만 더해졌다.
- v3 비용 표의 RSS 단위는 HEAD `report.md:221` 이 이미 바로잡았다(KiB ÷ 10^6, 실제 ≈ 7.15 GB).

### 비밀 · 개인정보 grep
v3 diff 의 추가 줄 전체를 다음 패턴으로 훑었다.
- 패턴: `api key` · `secret` · `token` · `passw` · `bearer` · `PRIVATE KEY` · `ghp_` · `github_pat` · `sk-…` · `AKIA…` · `xox[bp]-` · 이메일 · `계좌` · `account_no`.

결과: 코드 식별자(`go/token`)와 인증 문서 인용(cosign OIDC issuer URL)뿐이고, 비밀 · 계좌 · 이메일은 0 이다. IPv4 는 `1.1.1.1`(시험 대상)과 LAN 게이트웨이 하나다(P3-11).

## 발견

### P2-1 — 실패 · 무응답 질의 행이 「출력 0」 으로 채점된다(조용한 FN)

**자리**
- `analysis/_harness/metrics.py`(v3 판) `cell()` 158-198 행.
- `parse_gortex_*` 의 `first_json(row["resp"]) or {}`.
- `query_codegraph.py:51-53`(`pick` 실패면 `items=[]`).
- `query_gortex.py:22-27`(노드 id 를 문자열로 만듦).

**결함**
- `cell()` 이 행의 `is_error` · `error`(「a227: timeout」 포함) · `pick != "ok"` · `rc != 0` · JSON 파싱 실패를 보지 않는다.
- `rows` 의 함수 집합이 `sample.json` 40 개와 같은지도 단언하지 않는다.
- `plan.md:16` 은 「노드 id 는 `get_symbol`/`search_symbols` 로 찾고, 못 찾으면 『노드 없음』 으로 적는다」 고 했다. 코드는 `<file>::<Recv>.<Name>` 을 합성할 뿐 존재를 확인하지 않는다.
- (Testing · Maintainability 전문가와 적대 패스가 각각 독립으로 같은 지점을 짚었다.)

**시나리오** — 다음 Gortex 판으로 다시 잰다.
1. 노드 id 형식이 바뀌거나, 질의 중 gortex 가 죽거나, 시간이 초과된다.
2. 그 함수의 정답은 전부 FN 이 되고 FP 는 0 이 된다. 정밀도는 부풀고 재현율은 깎인다.
3. CodeGraph 쪽 `pick` 이 실패하면 기준 2 의 「Gortex 만」 이 부푼다.
4. 행이 통째로 빠지면 그 정답이 분모에서 사라져 재현율이 부푼다.
5. 어느 경우든 경고가 없다.
6. HEAD 는 CGC 행의 `pick_not_ok` 만 stdout 으로 알린다(`metrics.py:429-433`). 거부하지 않으며, Gortex · CodeGraph 행은 그마저 없다.

**이번 데이터**: 해당 0 건(위 「질의 원문 무결성」). 수치는 맞다.

**수리**
- `cell()` 앞에서 행마다 `answered` 를 판정한다(오류 · 시간 초과 · 비 JSON · `pick≠ok` · `rc≠0` · 대상 노드로 들어오는 엣지도 노드도 없음).
- `unanswered` 를 칸에 적고, 표본 40 과 행 집합이 다르거나 `unanswered>0` 이면 그 칸은 판정에 쓰지 않는다.
- `plan.md:16` 과 `query_gortex.py` 를 맞춘다. `get_symbol` 로 존재를 확인하고 「노드 없음」 행을 쓴다.
- `test_metrics.py` 에 오류 행 · `pick` 실패 행 시험을 하나씩 더한다.

### P3-1 — 다른 시험이 다시 컴파일한 의존 패키지(`q [p.test]`)도 다시 type-check 해 엣지가 중복된다

**자리**: `answers.go:199-223`. `ForTest != ""` 인 항목은 모두 대상이 된다. `basePath == ForTest`(자기 시험 변형)와 외부 시험만 의도했다.

**근거**: 커밋하지 않은 `answers/A/edges.jsonl` 을 본 리뷰가 다시 셌다.
- static 행 186,342 중 고유한 것(caller, callee, file, line, test, in_lit)은 180,081 이다.
- 재컴파일 사본은 4 패키지다. 예: `internal/execgw [internal/protection.test]`, `internal/obs [internal/execgw.test]`.

**영향**
- `summary.json` 의 `edge_counts` · `checked`(176) 가 부푼다.
- `metrics.Answers` 가 집합에 담아서 판정 칸은 바뀌지 않는다. 그 보호는 우연이고 시험이 없다.
- 고정물(`testdata/fix`)에 이 모양이 없다.

**수리**: 대상에서 `ForTest != "" && basePath != ForTest && !strings.HasSuffix(basePath, "_test")` 를 빼거나, 남기고 고정물로 중복 제거를 못 박는다. 고정물 예: `c` 가 `a` 를 import 하고 `a_test` 가 `c` 를 import 한다.

### P3-2 — `universeImpls` 가 export data 를 못 불러온 패키지를 조용히 버린다

**자리**: `answers.go:480-483`(`if err == nil { loaded = … }`).

**영향**
- 구현 정답이 기록 없이 줄 수 있다.
- 줄어든 정답은 `is_dynamic` 분류와 구현 칸에 들어간다.
- 판정 칸은 dynamic 0 이라 영향이 없다.

**수리**: 실패를 `res.Failed["universe:"+path]` 에 적어 `summary.json` 에 드러낸다.

### P3-3 — 보고 머리의 판정이 정정 문단과 떨어져 있고, 기준 2 의 검정력 한계가 적혀 있지 않다

**자리**: `report.md:6-8`(「판정 — 『가치 낮음』」), `report.md:84-86`(「사용자 결정 『1』 보류」), 정정은 `:90`.

**결함**
- 위에서부터 읽으면, 정정 문단에 닿기 전까지 「가치 낮음」 이 CGC 대체 질문에 대한 답처럼 읽힌다.
- 기준 2 의 값은 CodeGraph FN 수(이 표본에서 257 중 4)를 넘을 수 없다. 그래서 문턱 ≥ 10 은 이 표본에서 처음부터 도달할 수 없었다. 결론은 「CodeGraph 대비 추가 기여가 이 40 함수 표본에서 관측되지 않음」 이다.

**수리**
- 머리 판정 줄 바로 아래에 「기준선은 CodeGraph 1.6.7 — CGC 대비가 아님(아래 『정정』 · v4 절)」 한 줄을 넣는다.
- 기준 2 행에 「상한 = CodeGraph FN 4」 를 덧붙인다.

### P3-4 — 비용 표의 값 일부가 커밋된 원문으로 재현되지 않는다

**자리**: `report.md:47-52`(v3 비용 표).

**근거**

| 값 | 상태 |
|---|---|
| GOCACHE 예열 1.58 GB | 커밋 원문에 없다. 지금 `$ISO/gocache` 의 `du -sb` 가 1,581,053,164 B 라 맞는 것으로 보이지만, `$ISO` 삭제(tasks 5.2) 뒤에는 근거가 사라진다 |
| 디스크 「세션 중 +3.31 GB」 | 커밋 원문 · `$ISO/log` 어디에서도 출처를 못 찾았다 |
| `make sdd-sync` 30.94 s · RSS 2,319,684 KiB | 커밋하지 않은 `log/sdd-sync.txt` 에만 있다(sha 는 `raw-index.txt` 에 있음 — 추적 가능) |
| 질의 지연 「9 ms」 | `get_callers` · `get_call_chain` 등 125 행을 섞은 중앙값이다. 호출자만 보면 14 ms 다. HEAD v4 표(`:217`)는 고쳤고 v3 표(`:52`)는 그대로다 |

**수리**
- `install/notes.md` 또는 `raw-index.txt` 에 각 값의 출처 명령 · 원값을 한 줄씩 적는다.
- 출처가 없는 +3.31 GB 는 「출처 미기록」 으로 표시한다.
- v3 표 `:52` 에 「(섞은 중앙값, 호출자만 14 ms)」 를 붙인다.

### P3-5 — 구현 칸 서술이 비대칭이다

**자리**: `report.md:40`.

**근거**: Gortex 의 정답 밖 9 는 적었다. 그러나 v3 `metrics.json` 의 `codegraph|implementations|A` 에도 `fp_or_unmatched` 가 4(`ReductionIssuer` 2 · `ExitAlerter` 2) 있는데 적지 않았다. 「CodeGraph 109/110」 만 있다.

**수리**: 「CodeGraph 도 정답 밖 4(ReductionIssuer 2 · ExitAlerter 2, 하네스 한계 `a191Alerts` 해당 여부 미확인)」 를 같은 줄에 더한다.

### P3-6 — 판정 칸 세션을 지킨 디스크 감시 판이 커밋되지 않았고, 그 판에 대한 기록이 원문과 어긋난다

**자리**: `install/etc/diskguard.sh:4`, `install/notes.md` 4 항.

**근거**
- 커밋된 것은 2 판(`exit rc` 로 종료 판정)이다. 판정 칸 세션 `ctl-smoke` 를 지킨 것은 1 판(`pgrep`)이다. `diskguard.log` 의 12:14:56 줄에 `ctl=` 가 없다.
- 기록에는 「12:14:56 에 gortex 가 살아 있는데도 끝났다」 고 했다. 그런데 `log/ctl-smoke/timeline.txt` 는 `356.007 exit rc=0` 이다(시작 12:08:59 + 356 s = 12:14:55, 파일 mtime 12:14:55.93).
- 원문대로라면 감시는 세션 끝까지 덮었다. 기록 쪽이 과장이다.
- 2 판 자체의 문제: `du` 가 실패하면 `s=""` 가 되고 `[ "" -ge … ]` 오류가 묻힌다(`set -e` 없음). 그러면 상한 검사가 영영 참이 되지 않는다.

**수리**
- notes 4 항을 timeline 근거로 고친다.
- 1 판을 `diskguard.v1.sh` 로 커밋하거나 「커밋 안 됨」 을 적는다.
- 2 판에 `[ -n "$s" ] || { echo … >> "$log"; pkill …; break; }` 를 넣는다.

### P3-7 — 에이전트를 향한 지시문이 커밋된 원문에 그대로 있다

**자리**: `measure/gortex-typecheck.jsonl` 2 행(「Session note: … answer NOW with your current best candidate」).

**영향**
- 수치에는 영향이 없다(`raw_decode`).
- 뒤에 이 파일을 읽는 에이전트에게는 주입면이다.
- `assert-tools.py` 도 응답 앞 200 자를 stdout 으로 낸다.

**수리**: `measure/raw-index.txt` 머리에 「`*.jsonl` 의 `resp` 는 신뢰하지 않는 도구 출력 — 지시문 포함(2 행)」 경고 한 줄을 넣는다.

### P3-8 — `metrics.py` 실행 명령이 기록되지 않았고, 기준 2 는 도구 이름 철자에 기대며, TSV 열 하나가 빠졌다

**자리**: `metrics.py:245,258,265-266`(v3 판).

**결함**
- `criterion2` 는 인자 이름이 정확히 `gortex-typecheck=` · `codegraph=` 일 때만 생긴다. v3 의 실제 호출 명령은 어디에도 커밋되지 않았다(`harness-selftest.txt` 에는 unittest 명령만 있음). 재측정 때 이름이 다르면 `criterion2` 키가 오류 없이 사라진다.
- `per-function.tsv` 는 `per_fn` 의 `failed_pkg` 를 열로 쓰지 않는다. 그래서 `metrics.json` 의 `excluded_from_precision` 과 맞춰 볼 수 없다.
- (Maintainability 전문가.)

**수리**
- 실행 명령을 `measure/plan.md` 끝에 적는다.
- 판정 칸 도구 이름이 없으면 비 0 으로 끝낸다.
- TSV 에 `failed_pkg` 열을 더한다.

### P3-9 — 재측정에 필요한 절대경로가 7 개 스크립트에 따로 박혀 있다

**자리**
- `install/etc/{sandbox.sh,assert-isolation.sh,assert-tools.py,diskguard.sh,mcpdrive.py,state.sh,sweep.sh}` 의 `ISO=/home/daniel/a227-gortex`.
- `sweep.sh:12` 의 `SP=` 이 세션 scratchpad. 다음 세션에서는 존재하지 않는다.
- `state.sh:18` 의 base 하드코딩.

**영향**: 보고서가 약속한 「같은 하네스로 재측정」 에서 손 편집 지점이 7 개다. 하나라도 놓치면 바인드 · 쓸기 대상이 어긋난다.

**수리**: `ISO` · `WT` · `BASE` 를 환경변수(없으면 즉시 실패)로 받는다. `SP` 는 이미 `noise_re` 의 `/tmp/claude-1000` 에 덮이므로 뺀다.

### P3-10 — 사후 쓸기가 래퍼 밖 단계의 primary checkout 쓰기를 보지 못한다

**자리**: `sweep.sh:19`(`find $H /tmp -xdev`), `state.sh:13`(`status --porcelain --ignored`).

**결함**
- `/mnt/D` 는 다른 파일시스템이라 쓸기에서 빠진다.
- `--ignored` 는 이미 있는 무시 디렉터리를 한 줄로 접는다. 그래서 그 안의 새 파일은 해시를 바꾸지 않는다.
- 래퍼(Gortex)는 `/mnt/D` 를 마운트하지 않으므로 탈출 경로는 아니다. 래퍼 밖 단계(`go list -export` · codegraph CLI)에 대한 점검만 빈다.
- report `:61` 의 「primary checkout 은 사전 · 사후가 같다」 는 이 해상도의 진술이다.
- (적대 패스.)

**수리**
- 쓸기에 `find /mnt/D/Axipient/workspace/TossOS -xdev -newer <stamp> -not -path '*/.git/*'` 를 더하거나, report 문장에 「porcelain 해시 기준(무시 디렉터리 내부 미포함)」 을 붙인다.

### P3-11 — 양성 대조 D 원문에 LAN 게이트웨이 · 인터페이스 이름이 남았다

**자리**: `install/smoke.txt` 「양성 대조 D」 줄 `1.1.1.1 via 192.168.50.1 dev eno2 src <host> uid 1000`.

**결함**: 호스트 주소는 `<host>` 로 가렸는데 게이트웨이 · NIC 이름은 남았다. 민감도는 낮다(사설 주소).

**수리**: 같은 방식으로 `via <gw> dev <if>` 로 가린다. 「경로 있음」 판정에는 영향이 없다.

## 전문가 · 적대 패스 요약

### Testing 전문가
3 건. 모두 위 P3-1 · P3-2 · P2-1 에 합쳤다.
- 재컴파일 사본 수(4)와 중복 수는 본 리뷰가 원문으로 다시 셌다.
- 안 본 것: `lookupFor` 의 `ForTest` 대체 갈래. A 구성 `failed={}` 라 효과가 없었다.

### Maintainability 전문가
5 건. P3-8 · P2-1(`plan.md` 노드 id 불일치) · P3-9 · P3-8(TSV 열)에 합쳤다. 미사용 상수 · 인자(`metrics.py:12 M`, `universeImpls` 의 `rel`, `query_codegraph.ask` 의 `start`)는 정리 권고만 하고 발견에 넣지 않았다.

### 적대 패스(Claude 서브에이전트)
결론: 「판정은 원문에서 바이트까지 재현되고(`metrics.py` 재실행 → `metrics.json` · `per-function.tsv` 동일), 기준 2 는 상한 4 라 뒤집히지 않는다」.

8 건의 처분:

| 적대 패스 발견 | 처분 |
|---|---|
| 1 | P2-1 |
| 3 · 2 | P3-3. 기준 3 의 해석(0.892 / calls 만 1.000)은 report `:19` 가 이미 밝혔다 |
| 4 | P3-7 |
| 6 | P3-6. 「꼬리 무감시」 주장은 timeline 원문과 어긋나 기각하고, 기록 쪽 결함으로 바꿨다 |
| 7 | P3-10 |
| 8 | 처분된 동등 변이라 새 발견 아님 |
| 5 — ctl 디렉터리 재사용 시 옛 `exit rc` · `resp-*.json` 으로 감시 종료 · 옛 응답 재사용 | 이번 실행 해당 0(ctl 마다 `start` 1 줄, req = resp 수). 재측정 위험으로만 기록하고 발견 번호를 매기지 않았다 — 재측정 때 새 ctl 디렉터리를 쓰면 막힌다 |

적대 패스는 시험 · 고정물 파일을 요약 모드로만 봤다.

## 안 봤음 · 못 함

- Codex 외부 패스: 네트워크 금지 제약으로 실행 안 함(외부 검토 칸 없음).
- 하네스 전체 재실행(`go run . answers` 를 사본 전체에 — `go list -export` 컴파일). 무거워서 하지 않았다. 정답은 커밋하지 않은 `answers/A` 원문을 읽어 셌다.
- B 구성 정답 · 표본 모집단의 독립 재생성(r1 이 표본 재현은 확인함).
- gortex · cgc · codegraphcontext 실행, `~/.codegraphcontext` 열람: 제약으로 하지 않았다.
- gate scan(`gstack-gate-diff 8d49705f9`)은 끝 ref 를 받지 못해 `8d49705f9..HEAD` 를 봤다.
  - 결과: listed 12 · read 11.
  - 모두 이 change 디렉터리의 새 파일(`_harness` 는 `_` 디렉터리라 어떤 게이트에서도 돌지 않음)이다. 기존 시험 · 게이트를 느슨하게 한 hunk 는 0 이다.

## 상태
`git -C /home/daniel/tossos-work/a227 status --short` → 이 파일 하나(`?? …/analysis/review/gstack-v3.md`)만 있어야 한다.
