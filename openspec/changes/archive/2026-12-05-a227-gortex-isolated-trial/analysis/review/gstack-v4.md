# a227 v4 gstack review — `84a9c7474..647de67c8`

> 작성 2026-12-05. gstack `/review` 를 이 change 에 맞춰 돌림(읽기 전용, 이 파일만 씀).
> PR type: mixed(문서 · 원문 기록 + Python 하네스 + bash 래퍼). 리뷰어: 본 리뷰 + specialist 3(testing · maintainability · security) + 적대 패스 1(red-team 겸함).
> 판정: **BLOCKER 0 · P1 0 · P2 2 · P3 7.** 축 A 「혼재」 와 수치 자체는 원문과 재계산으로 맞는다. 고칠 것은 보고서 문구 범위(P2-1)와 판정을 정하는 하네스 갈래의 시험 공백(P2-2)이다.

## 0. 직접 확인한 것(통과)

| 항목 | 방법 | 결과 |
|---|---|---|
| 생산 diff | `git diff --stat 8d49705f9 HEAD -- '*.go' ':!openspec'` | 빈 출력 |
| `:!openspec` 전체 | `git diff --stat 8d49705f9 HEAD -- ':!openspec'` | **빈 출력이 아님** — `docs/pm/` 6 파일(커밋 `d2a217252`, tasks 1.2 Story 등록)뿐. `':!openspec' ':!docs/pm'` 은 빈 출력. 생산 코드 아님(브리프의 「빈 출력 예상」 과 글자상 다름 — 기록만) |
| metrics 재현 | 커밋본 `metrics.py`(sha256 `a57e1064…`)를 scratch 사본에서 `--base-go`(git ls-tree, sha256 `27795382…` = plan-cgc.md 값)로 다시 돌림 | `metrics.json` `436de32b…` · `per-function.tsv` · `categories.jsonl` **바이트 동일** |
| 독립 재계산 | `python3 -I verify/recompute_cgc.py` | tp 233 · fn 24 · fp 10 · 재현율 0.9066147859922179 · 정밀도 0.9588477366255144(보고서 · metrics.json 과 같음) |
| 자기 시험 · 변이 | scratch 사본 `python3 -I -m unittest`(14 OK), `mutate_metrics.py` | 11/11 CAUGHT, 대조 GREEN(`metrics-mutation-v4.txt` 와 같음) |
| 축 A | metrics.json `axisA` | A1: Gortex 만 24 엣지 · 피호출 6(ExitObserver 16 · IssueReduction 2 · Settle 2 · Note 2 · record 1 · set 1). A2: 0.89198… < 0.95884… → 거짓. A3: rc 0 · Go 파싱 실패 0 · 133/133 · 2,450/2,450 · norm_fail 0/405 · 정밀도 None 아님. → **「혼재」(A1 ∧ ¬A2 ∧ A3) 가 X2(r2 N2 표) 대로 맞음.** Δ = 0.06686167390774433 맞음 |
| 민감도 문구 | `gortex-typecheck~calls_only` 의 TP 엣지 집합을 기본과 비교 | 256 = 256, 집합 같음 → Gortex `calls` 만일 때 A1 그대로, A2 는 CGC 세 변형 모두 참(EXTRACTED 는 1.0 ≥ 1.0). 보고서 머리 「판정이 셈법에 민감함」 은 X5 대로 맞음 |
| 사전 등록 순서 | `git log` | `plan-cgc.md` 14:30(da95ad5da) < index1 시작 14:32. Y2 16:58 < index3 시작 17:01. 이후 plan-cgc.md 변경은 변이 기록 정정 1 줄뿐 |
| 실행본 = 커밋본 | sha256 | `$ISO/cgc/etc/query_cgc.py` = `_harness/query_cgc.py`(`48084c07…`), `install/etc/cgc/SHA256SUMS` 13/13 OK |
| 질의 | `cgc.jsonl` | 80 행, `pick` 전부 `ok`, `elapsed_s` 중앙값 0.0137 · 최대 0.0304 |
| 비용 표 원문 | `cgc-index{,2,3}.txt` · `cgc-pre.txt` | 벽시계 · RSS · CPU · DB 크기 · 28,674 파일 내역 · 23,741,029 B(= 23,711,048 + 29,981) 일치. 예외는 P3-4 |
| tasks | `tasks.md` | 6.8 미체크 맞음(4.2 · 4.3 · 5.1 · 5.2 도 미체크) |
| 비밀 · 개인정보 | change 전체 diff(`8d49705f9..HEAD`, 12,423 줄) 정규식: 이메일 · `ghp_`/`sk-`/`AKIA`/`xox`/JWT/`BEGIN` · `key|secret|password|token = 값` · 계좌 번호 모양 | **0 건.** 쓸기 목록에 `~/.claude/.credentials.json` · `~/.docker/.token_seed` 가 경로 · mtime 으로만 나옴(내용 없음 — design 허용 범위). env 덤프(`cgc-index3.txt` §3)에 시크릿 없음. security specialist 도 NO FINDINGS |

## 1. 발견

### P2-1 「기본 설정」 표기가 실제로 잰 설정을 넘는다 — 백엔드가 비기본값(Kùzu)이다 (Y2.5 위반)
- **근거.**
  - cgc 0.6.13 설치본 소스(읽기만 함): `cli/config_manager.py:87` `"DEFAULT_DATABASE": "falkordb"`, `:1147` `os.getenv("CGC_RUNTIME_DB_TYPE") or load_config().get("DEFAULT_DATABASE", "falkordb")`. `core/__init__.py` 선택 규칙 3 은 「Unix → FalkorDB Lite when available, then KùzuDB」 다. 곧 **cgc 기본 백엔드는 FalkorDB(Lite)** 다.
  - index3 래퍼 안 env(`measure/cgc-index3.txt` §3): `DEFAULT_DATABASE=kuzudb` · `CGC_RUNTIME_DB_TYPE=kuzudb`. 백엔드를 기본값이 아닌 것으로 고정했다(design D8 이 고른 것).
  - 그런데 보고서는 이 판을 「기본 설정」 이라 부른다.
    - `report.md:115` 질문: 「CGC 0.6.13 … · 기본 설정(버퍼 풀 포함 — index3) · tree-sitter 모드」
    - `:232` 위험 1: 「기본 설정(index3 — 버퍼 풀 포함)」
    - `:235` 위험 3: 「기본 설정 CGC 색인은 2 시간 넘게 돌며 최대 RSS 26.7 GB」
    - `:245` 선택지 2: 「CGC 를 현 설정으로 다시 가동한다」
  - 비용 · 크래시 수치는 백엔드에 묶인 값이다. index3 의 `Serialization seconds 7912.11` 이 전체 7992.94 s 중 대부분이고, index1 · 2 의 SIGSEGV 는 `_kuzu…so` 안에서 났다. FalkorDB 판에서는 다를 수 있다.
  - design W7 이 공유 영역의 `global/db/temp-*.rdb` · `falkordb` 를 적었다. TossOS 가 쓰던 CGC 는 FalkorDB 였을 가능성이 있다. 그러면 선택지 2 의 「현 설정」 은 무엇을 다시 켜자는 말인지 모호해진다.
  - 이전 리뷰(freeze-v4-r1 · r2, impl-review-v4-r1)는 버퍼 풀만 짚었고 백엔드는 짚지 않았다.
- **영향.** Y2.5 는 「기본 설정」 을 실제로 잰 설정 범위로 한정하라고 정했다. 지금 문구는 그 결정을 어긴다. 사용자는 「cgc 를 기본으로 쓰면 2 시간 · 26.7 GB · 2048 풀에서 크래시」 로 읽을 수 있다.
  - 판정 칸 재현율 · 정밀도는 tree-sitter 추출 · 해소 단계에서 정해지므로 백엔드와 무관할 가능성이 크다. 다만 **이것은 재지 않았다.**
- **수리.**
  1. `:115` · `:232` · `:235` 의 「기본 설정」 을 「Kùzu 백엔드(명시 — cgc 0.6.13 기본은 `falkordb`, `config_manager.py:87`) · 버퍼 풀만 기본(index3)」 으로 바꾼다. `:105` 의 「(cgc 기본)」 은 「(풀만 cgc 기본)」 으로 바꾼다.
  2. 위험 절에 한 줄을 넣는다: 「FalkorDB(Lite) 백엔드는 측정하지 않았다(Y1.4 범위 밖). 비용 · 크래시 관측은 Kùzu 판에만 해당한다.」
  3. 선택지 2 에 백엔드를 명시한다(「Kùzu 백엔드로」 또는 「TossOS 사용 당시 백엔드 확인 뒤」). 열린 질문 6(공유 `.env` 키 대조)에 `DEFAULT_DATABASE` 값 확인을 더한다(값 확인은 사람이 함).

### P2-2 판정을 정하는 하네스 갈래에 시험이 없다 — 변이가 살아남는다
- **근거.** scratch 사본에 변이를 넣고 `test_metrics.py`(14)를 돌렸다. 각각 바꾼 자리 1 곳이다.
  - `metrics.py:438` `ax["A1"] = … >= 10` → `>= 0`: **OK(생존).**
  - `metrics.py:441` `norm_fail_ratio … <= 0.05` → `<= 5`: **OK(생존).**
  - `metrics.py:449` `missed = truth - found["codegraph" + J]` → `missed = truth`: **OK(생존)**(X2 「CodeGraph 미탐 4 중 찾은 수」).
  - testing specialist 실측: `judgment_files` 의 호출 자리 합집합 줄을 빼도 생존(W2.2 133 파일 · A3 완료 판정의 입력).
  - `test_metrics.py` 에 `completion` · `judgment_files` · `codegraph_missed` · `criterion2` · `"A1"` · `norm_fail_ratio_le` 문자열이 0 건이다.
  - `mutate_metrics.py` 의 11 변이는 이 갈래를 하나도 겨누지 않는다. 그래서 「11/11 CAUGHT」 는 v4 판정 갈래 전체에 대한 말이 아니다.
- **영향.** 이번 값(A1 24 · 6, norm_fail 0, 133/133, Gortex 4/4 · CGC 4/4)은 위 0 절의 독립 재계산과 바이트 재현으로 맞음을 확인했다. 그러므로 **현재 결론은 틀리지 않았다.** 그러나 「통과는 증거가 아니다」 원칙에서, 보고 수치를 낳는 함수가 시험 없이 남아 있다. 다음 판(재측정 선택지 1)에서 회귀하면 시험이 잡지 못한다.
- **수리.** `run_main` 을 써서 시험 4 개를 더한다.
  1. A1 경계: 10 엣지 · 피호출 3 이면 True, 9 엣지 또는 피호출 2 면 False.
  2. `norm_fail_ratio_le_5pct`: 0.05 이면 True, 0.05 를 넘으면 False.
  3. `completion()`: 일치 파일 · 줄 누락 파일 · `function_rows` 에 없는 파일 각 하나. `judgment_files` 가 정의 파일이 아닌 호출 자리 파일을 넣는지 단언한다.
  4. `codegraph_missed`: `codegraph=` jsonl 을 넣어 count · `found_by_*` 를 단언한다.
  `mutate_metrics.py` 에 M12 ~ M15 를 더하고 `metrics-mutation-v4.txt` 를 다시 적는다.

### P3-1 판정이 표본 함수 하나에 뒤집힌다 — 보고서는 셈법 민감도만 말한다
- **근거**(`per-function.tsv` 판정 칸에서 재계산함):
  - `engine.Context.ExitObserver` 를 빼면 Gortex 만 찾은 엣지가 24 → 8 이 된다. A1 거짓, 결과 「나음 아님」.
  - `exitpolicy.Action.Orderable` 을 빼면 Gortex 정밀도는 246/255 = 0.9647, CGC 는 223/233 = 0.9571 이다. A2 참, 결과 「나음」.
- **영향.** 사전 등록 규칙 위반은 아니다(design 이 요구하지 않음). 피호출별 수(`:133`)와 Gortex FP 22 건 `Orderable`(v3 절)도 이미 적혀 있다. 그러나 「혼재」 가 두 함수에 기대어 있다는 사실을 사용자가 한 줄로 볼 수 없다.
- **수리.** 머리 민감도 문단에 한 줄을 넣는다: 「표본 함수 하나 빼기: ExitObserver 를 빼면 나음 아님, Action.Orderable 을 빼면 나음 — 표본 40 에서 판정은 이 두 함수에 민감함(판정에는 안 씀).」

### P3-2 표본 감시값을 절대값처럼 적었다 · RSS 단위가 틀렸다
- **근거.**
  - 메모리 감시는 10 초 간격 표본이다(`cgc-index3.txt` §9). 19:19:56 → 19:20:06 사이에 MemAvailable 이 약 1.7 GB 떨어졌다. 표본 최대 RSS(26,640,680 kB)는 `time -v` 최대(26,698,936 kB)보다 작다. 곧 표본이 최저점을 놓칠 수 있다.
  - 그런데 `report.md:202` 는 「최소 MemAvailable … 4,353,048 kB」, `:235` 는 「155 MiB 위까지 내려갔다」 로 적었다.
  - `time -v` 의 kbytes 는 KiB 다. 26,698,936 KiB 는 27.3 GB · 25.5 GiB 다. 보고서의 「26.7 GB」 는 둘 다 아니다(v3 의 6.98 GB · 2.32 GB 도 같은 환산이라 도구 간 비교는 유지됨).
- **수리.**
  - 「10 초 표본 중 최소 MemAvailable」 · 「표본 기준 155 MiB 위」 로 고친다(Y2.5 잰 범위).
  - RSS 는 kB 원값을 쓰거나 「≈ 25.5 GiB」 로 적는다.

### P3-3 보고서가 Manager 확인(`verify/manager-v4.md`)을 반영하지 않았고, 2 차 쓸기 확인과 「healthy」 근거가 빈다
- **근거.**
  - `report.md:142`(「구현자 판단, Manager 확인 필요」) · `:183`(「Manager 확인 요청」) · `:196`(「2 차 · 3 차의 Manager 확인은 6.8 에서 한다」)이 그대로다. 그런데 `manager-v4.md` §2 는 X4.2 421 · java 문법 캐시 · 3 차 쓸기를 이미 판단했다.
  - **2 차 쓸기 UNLISTED 31,370 은 manager-v4.md 에 없다**(§2.3 은 3 차만 다룸).
  - `manager-v4.md:43` 「운영 컨테이너는 계속 healthy 였다」 는 커밋된 원문이 없다(`grep healthy` 결과 이 줄 1 건뿐).
- **수리.**
  - 보고서 세 곳을 `verify/manager-v4.md` §2 인용으로 바꾼다.
  - 2 차 쓸기는 6.8 에서 Manager 확인을 더하거나, 열린 항목으로 남긴다고 적는다.
  - healthy 는 원문(`docker ps` 상태 줄 등)을 `analysis/` 에 남기거나 문장을 뺀다.

### P3-4 비용 표 — 원문 없는 값 둘, 같은 기준이 아닌 비교 둘
- **근거.**
  - 「venv 264,054,077 B」 · 「풀린 libs(디렉터리 `du` 30,147,197 B)」 는 `analysis/install` · `analysis/measure` · `$ISO` 로그 어디에도 원값이 없다. 원값 grep 이 0 건이고, `impl-review-v4-r1.md:140` 의 인용만 있다.
  - 질의 지연:
    - CGC 13.7 ms 는 하네스가 Kùzu 를 직접 읽은 값이다(cgc CLI · MCP 경로가 아님). 대상 노드 조회(`TARGET`)를 빼고, 호출자와 피호출자를 섞은 중앙값이다. 호출자만 보면 22.65 ms 이고, Gortex 호출자는 14 ms 다.
    - CodeGraph 91 ms 는 질의마다 CLI 프로세스를 띄운 값이다.
  - 선택지 3 의 「작은 색인 비용(192.1 s · 6.98 GB)」 은 데이터 파일을 뺀 Gortex 와, `.md` 15,577 · `.json` 7,161 · `.txt` 2,315 를 모두 색인한 CGC 를 비교한 것이다. 표에는 두 줄이 다 있지만 선택지 문장에는 단서가 없다.
- **수리.**
  - `du -sb` 원줄을 `install/cgc-post.txt` 에 더하거나, 원문이 없다고 표에 적는다.
  - 지연 칸에 측정 경로(「하네스 직접 Kùzu 읽기, 대상 조회 제외, 호출자 · 피호출자 80」)와 호출자만 값을 적는다.
  - 선택지 3 에 「색인 대상 범위가 다름」 을 붙인다.

### P3-5 「혼재」 문구의 N 과, 민감도가 뒤집은 결과 이름
- **근거.** `:120` 「정적 엣지를 24 개 더 찾지만」: 24 는 Gortex 만 찾은 엣지 수다. CGC 만 찾은 엣지 1 이 있어서 TP 차는 23 이다. r2 N8 은 「Gortex 추가 TP 수」 라고 했다. 또 `:101` 은 「A2 가 참으로 뒤집힌다」 고만 하고, 결과가 「나음」 이 된다고는 적지 않는다.
- **수리.**
  - `:120` 을 「CGC 가 놓친 정답 엣지 24 개를 찾음(CGC 만 찾은 것 1 — TP 차 23)」 으로 고친다.
  - `:101` 끝에 「→ 결과 「나음」」 을 붙인다.

### P3-6 하네스의 조용한 건너뛰기 경로(현재 값에는 영향 0)
- **근거.**
  - `query_cgc.py:85-88`: 대상 노드가 0 개 또는 2 개 이상이면 `rows=[]` 다. 이것은 W3.3 대로 FN 이 된다. 그러나 `metrics.py` `parse_cgc` 는 `pick` 을 읽지 않고 metrics.json 에 그 수를 남기지 않는다. 그래서 접두사나 정의 줄이 어긋나면 A1 이 조용히 부풀 수 있다(이번에는 80/80 `ok` 라 영향 0).
  - `mutate_metrics.py:40-46`: docstring 은 「1 이어야 닿음」 이라고 하지만 `sites != 1` 일 때 멈추지 않는다. 그래서 `metrics.py` 가 바뀌어 변이가 0 곳에 닿아도 SURVIVED 로만 찍힌다.
  - `install/etc/cgc/completion.sh`: `set -euo pipefail` 이 없다. `run.sh` 가 rc 를 출력만 하므로, stats 질의가 실패해도 이전 `${t}-stats.json` 으로 W2.2 대조가 돈다. `$1` 이 없으면 `grep ""` 이 모든 창을 낸다. `index-guarded3.sh` 도 엄격 모드가 없다.
  - 사본 접두사가 세 곳에 손으로 적혀 있다: `metrics.py:17` `CGC_PREFIX`, `completion.sh:4` `P`, `recompute_cgc.py:5` `PFX`. metrics 쪽은 어긋나면 norm_fail 로 크게 드러나지만, recompute 쪽은 `unmapped` 로 조용히 빠진다.
  - `metrics.py:426`: 도구 이름이 정확히 `cgc` · `gortex-typecheck` 가 아니면 `axisA` 가 아무 말 없이 빠진다.
- **수리.**
  - `parse_cgc` 가 `pick != "ok"` 수를 세어 metrics.json 에 적게 한다. 0 이 아니면 A3 메모를 남긴다.
  - `mutate_metrics.py` 는 `old is not None and n != 1` 이면 `UNREACHED` 를 찍고 rc ≠ 0 으로 끝낸다.
  - 두 셸에 `set -euo pipefail` 과 `: "${1:?tag}"` 를 넣고, stats · controls JSON 을 먼저 지운다.
  - 접두사는 `query_cgc.py` 출력(stats · 행)에 실어 보내고 나머지가 그것을 읽게 한다.
  - 도구가 있는데 `axisA` 가 계산되지 않았으면 사유를 적거나 rc ≠ 0 으로 끝낸다.

### P3-7 `verify/recompute_cgc.py` 의 「독립 재계산」 설명이 코드보다 넓다
- **근거.**
  - `manager-v4.md:7` 은 「동적 · funcvalue · 참조 정답으로 설명되는 출력은 FP 에서 뺀다」 고 한다. 그러나 `recompute_cgc.py:10-11` 은 동적 엣지를 `callee`(인터페이스 메서드 키)로 모으므로 표본의 구체 키와 맞지 않는다. 곧 동적 설명은 실제로 적용되지 않는다. 이번 판은 CGC `dynamic` · `ref` 가 0 이라 결과가 같았다.
  - `unmapped` 32 는 구성 밖과 떼기 실패를 가르지 않는다. 그래서 이 스크립트로는 「norm_fail 0」 을 독립 확인할 수 없다.
  - `:4` 는 연결 worktree 경로를 박아 두어, 병합 · worktree 삭제 뒤에는 돌지 않는다.
- **수리.**
  - 동적 엣지는 `impls.jsonl` 로 구현체 키에 펼친다. 아니면 문서를 「ref · funcvalue 만 뺌」 으로 고친다.
  - `unmapped` 를 「접두사 밖」 과 「범위 없음」 으로 나눠 출력한다.
  - `W` 는 `__file__` 기준으로 유도한다.

## 2. 검토했지만 발견으로 올리지 않은 것
- `query_cgc.py:71` 양성 대조의 대체 조건(호출자 정의 줄 일치)은 느슨하다. 그러나 실제 대조는 호출 줄 55 로 정확히 맞았으므로(`controls.json` `call_line` 55 = 행 `r.line_number` 55) 영향 0 이다.
- 호스트 `libtree_sitter_java_orchard.so` 생성: 보고서가 이미 ⚠ 로 공개했고, `manager-v4.md` §2.1 이 래퍼 바인드 근거로 판단했다. 실행 중 프로세스 회계가 없다는 한계는 P3-3 의 보고서 갱신 때 같이 적으면 된다.
- `pcheck.sh` 의 자기 셸 오탐(조부모 명령 줄): 안전 방향이고 `cgc-post.txt:20` 에 기록돼 있다.

## 3. 리뷰 범위 · 미실행
- Gate edits: helper `gstack-gate-diff` 는 돌리지 않았다(읽기 전용 제약 — state 산출물을 씀). 대신 손으로 셌다: 2 listed(`test_metrics.py` +123/−0 추가만, `harness-selftest.txt` 기록 교체), 2 read, 0 findings. 완화 · 삭제 hunk 0.
- Codex 외부 패스: 돌리지 않았다(네트워크 금지 제약). 이 칸의 커버리지는 비어 있다.
- 리뷰 로그(`gstack-review-log`) · 텔레메트리: 쓰지 않았다(저장소 밖 쓰기 금지 해석).
- 안 본 것: FalkorDB 백엔드에서 CGC 그래프 내용(재현율 · 정밀도)이 같은지, `test_metrics.py` 의 v3 부분 시험 내용(특히 security specialist 는 요약 모드).
