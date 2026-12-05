# a227 v4(CGC 기준선) 구현 적대 리뷰 r1 (읽기 전용, worktree HEAD a70a3e340, freeze 84a9c7474)

범위: da95ad5da · 594e60dae · 8ab353db2(Y1) · ee067483c · a70a3e340. 우선순위 Y1 > X > W > D8 ~ D11.
cgc 실행 0 · codegraphcontext import 0 · `~/.codegraphcontext` 열기 0 · docker/redis 0 · 설치 · 다운로드 0. 하네스는 scratchpad 사본에서만 돌렸다.

## 1. 판정

- **BLOCKER 0 · P1 1 · P2 1 · P3 8**
- 「측정 불가」 는 사전 등록 규칙(X5 · r2 N13: CGC 판정 칸 정밀도 None → A3 실패)대로 바르게 나왔다. 크래시 증거(rc · 커널 줄 · 래퍼 diff)는 진짜이고, 격리도 실제로 지켜졌다.
- 고칠 것은 **보고서가 사용자 결정의 근거로 내놓은 문장**이다. 「기본 설정」 표기가 크래시가 난 하위 시스템(Kùzu 버퍼 풀)에서 사실과 다르다(P1). 그리고 「A1 · A2 계산 안 됨」 은 Y1 자신의 분류와 맞지 않는다(P2).

## 2. 독립 확인한 것(결함 없음)

### 2.1 사전 등록(점검 1)
- 커밋 시각: da95ad5da 14:30:07(author = committer). 하네스(`metrics.py` · `query_cgc.py` · `test_metrics.py`) · `plan-cgc.md` 는 이 커밋 뒤로 바뀌지 않았다(`git log -- _harness/ plan-cgc.md` → da95ad5da 가 마지막).
- `$ISO/cgc/log` 의 시각 순서(`ls --time-style=full-iso`):
  - `v3-invariance.txt` · `v3-rerun/` 14:29:05 — v3 입력만 다시 돌린 것이고 CGC 출력이 아니다.
  - 커밋 뒤: `shared-pre1` 14:30:22, `cache-copy.txt` 14:30:33.
  - 첫 cgc 실행은 `windows.txt` 의 `START smoke 14:32:05` 로, `--version` · `--help` 만 했다. 이어서 `START index1 14:32:42`.
- 래퍼 안 `$ISO/cgc/etc/query_cgc.py` 는 커밋본과 바이트가 같다(`diff` 0).
- 양성 대조 선정: `$ISO/cgc/etc/controls.json` mtime 14:28:16. 커밋보다 앞이고 첫 cgc 실행보다 4 분 앞이다.
  - 자기 재귀 제외(`g != c`)는 da95ad5da 의 `controls()` 에 이미 있다.
  - freeze r1 · r2 리뷰어도 `cgc index` 를 돌리지 않았다. r2 는 tree-sitter 질의만 했다(`freeze-v4-r2.md:52-56`). 그러므로 선정 변경 시점에 TossOS 의 CGC 출력은 존재하지 않았다.
  - 단 「처음 선정이 `cancellationOnly → cancellationOnly` 였다」 는 산문만 있고 산출물은 없다. 판정과 무관하다.

### 2.2 v3 불변(점검 2) — 다시 돌림
- `test_metrics.py`: 커밋본 사본에서 `python3 -I -m unittest discover` → **12 tests OK**.
- 재계산: `metrics.py --base-go $ISO/cgc/etc/base-go-files.txt $ISO/answers <out> gortex-typecheck=… gortex-callgraph=… codegraph=…`
  - 입력 sha256: 커밋본 = `$ISO/measure` (typecheck `13411030…` · codegraph `1bf71605…`).
  - 출력 `metrics.json` sha256 `40458362…7dab517` 은 plan-cgc.md · `v3-rerun/` 에 기록된 값과 **같다**.
- 커밋된 v3 `measure/metrics.json` 29 키와 필드별로 대조했다.
  - 값 차이 0. 바뀐 것은 `excluded_from_precision` 에 새 키 `no_answer_range: 0` 이 붙은 것(24 칸)뿐이다.
  - 새 키 4 개(`gortex-*~calls_only` · `no_answer_range` · `codegraph_missed`)와 새 필드(`non_go_fp` · `norm_fail_ratio` · `precision_not_in_package_as_fp` · `raw_items` · `strip_fail`)는 모두 추가분이다.
  - v3 칸의 `no_answer_range` · `strip_fail` · `non_go_fp` 는 전부 0 이다.
- 변이 표본(사본, 무변이 대조 GREEN):

  | 변이 | 결과 |
  |---|---|
  | M1 `normalize` 의 절대경로 → norm_fail 갈래 끔 | CAUGHT(`test_v4_absolute_path_outside_snapshot_is_norm_fail`) |
  | M2 `tp, fp = 0, len(non_go)` → `0, 0` | CAUGHT(`test_v4_non_go_caller_is_fp_only_for_cgc`) |
  | M4 `no_answer_range` 에서 `- out_of_config` 뺌 | CAUGHT(`test_v4_no_answer_range_…`) |
  | M3 `controls()` 의 `g != c`(자기 재귀 제외) 뺌 | **SURVIVED** → P3-6 |
  | M5 `axisA["A2"]` 의 None 처리 뒤집음 | **SURVIVED** → P3-6 |

### 2.3 크래시 증거(점검 3)
- rc: `run.sh` 가 셸에서 잰 rc 가 `windows.txt` · `index{1,2}.guarded.out` 에서 둘 다 139 다. `time -v` 의 「Exit status: 0」 은 GNU time 표기이고 보고서가 그렇게 설명한다.
- 커널 줄: 내가 직접 `journalctl -k` 로 다시 읽었다.
  - `15:36:09 cgc[3343741]: segfault at 108 ip …4ebd2 … in _kuzu…so[64ebd2,…]`
  - `16:45:56 traps: cgc[4175218] general protection fault ip:…44ebd2 … in _kuzu…so[64ebd2,…]`
  - 두 판의 오프셋 0x64ebd2 가 같다. 같은 창에 OOM-killer 줄은 0 이다.
- 래퍼: `$ISO/cgc/log/cgc-sandbox.index1.sh` 의 sha256 `d4da8013…` 은 smoke 때(14:32) `cgc-smoke.txt` 에 기록된 래퍼 sha 와 같다. 현재 래퍼(`09db08df…`)와의 diff 는 DB 디렉터리 선택 3 군데뿐이다. `cgc-index2.txt` 의 diff 원문과 같다.
- DB: 마지막 체크포인트 크기가 두 판 모두 277,868,544 B 다. 공유 영역 `pcheck` sha256 은 9 회 모두 `94ce06db…` 로 같다.

### 2.4 격리(점검 4)
- 1 차 증거는 구조 단언이다(`cgc-smoke.txt`).
  - 부재 단언 `test ! -e` 다섯: `~/.codegraphcontext` · `~/.cache` · `~/.local/bin` · `~/.config` · `/run/user`.
  - EROFS 단언 8 개.
  - 쓰기 가능해야 하는 곳 3 개(`/tmp` · `cgc/db` · `cgc/log`)를 양성 대조로 확인했다.
  - IP 리터럴 연결 실패, 소켓 0, fd 0 1 2, PID 5.
  - index 두 판은 그 smoke 와 같은 sha 의 래퍼로 돌았다(2.3).
- pgrep 양성 대조 DETECTED(`cgc-pre.txt` §2). 대조 스크립트 `pgrep-positive.sh` 는 X7 패턴을 글자 그대로 쓴다.
- 2 차 쓸기 UNLISTED 31,370 은 표본으로 확인했다(`sweep-v4b.cls`).
  - 거의 전부 `~/.cargo` 24,684 · `~/.rustup` 4,641 · `~/.cache/uv` 1,290 · `~/.vscode/extensions` 255 다.
  - `cgc|codegraph|kuzu|tree.sitter|gortex|a227|tossos|go-build|gocache|scip|falkor|relate` 로 걸리는 것은 2 건이다. 둘 다 crates.io 인덱스 `…/.cache/go/bj/gobject-sys` 라 오탐이다.
  - `~/.cache/uv/archive-v0/55jOBK3oNEFYl_4l` 은 `markitdown` · `markitdown_mcp` venv 다(다른 세션). kuzu · codegraphcontext · tree_sitter 는 0 이다.
  - `~/.config/git/ignore`(16:41:16)는 래퍼 밖 경로라 cgc 는 구조적으로 쓸 수 없다.
  - 분류는 방어 가능하다.

## 3. 발견

### P1-1 「기본 설정」 표기가 크래시 하위 시스템에서 사실과 다름 — 관측 문구 · 선택지 2 가 설정 범위를 넘어 일반화됨
- 위치:
  - `report.md` v4 머리 관측 문구(「CGC 0.6.13(Kùzu 백엔드, 기본 tree-sitter)은 … SIGSEGV 로 끝남」)
  - 축 A 질문(「… · 기본 설정 · tree-sitter 모드」)
  - 선택지 2(「이 저장소에서 CGC 0.6.13 Kùzu 백엔드가 색인을 마치지 못했다는 관측이 근거 후보」)
- 근거:
  - 두 판 모두 `CGC_EMBEDDED_BUFFER_POOL_MB=2048` 이었다(W4 — 운영 엔진 보호용으로 고른 값).
  - cgc 0.6.13 의 미설정 기본값은 「4 GiB, 가용 메모리 절반으로 상한」 이다(`core/database_embedded_kuzu.py:28`, `:90-108`). 색인 시작 시 MemAvailable 은 27,148,072 kB 였다(`index2.memguard-kill` 첫 줄). 그러므로 이 호스트의 기본값은 **4 GiB** 이고, 측정값 2048 은 그 절반인 비기본값이다.
  - 같은 함수의 docstring 은 버퍼 풀 예약 문제로 생긴 네이티브 SIGSEGV 를 적어 두었다: 「a fixed 4 GiB pool made LadybugDB fault natively (SIGSEGV, parity run exit -11) when the reservation could not be backed」. LadybugDB 는 Kùzu 계열이다. 즉 cgc 자신이 **버퍼 풀 크기와 관련된 SIGSEGV 를 알려진 고장 종류로 기록하고 있다.**
  - 남은 DB 를 1 GiB 로 열 때 `Buffer manager exception` 이 났다(`cgc-index.txt` §3). 이 DB 가 작은 풀에 안 맞는다는 정황이다.
  - 또 래퍼 고유 조건(`/sys` 미바인드, tmpfs `/tmp`, `--remount-ro /`, 네임스페이스)도 대조군 없이 남았다. 래퍼 밖 · 기본 풀로 돌린 판은 없다.
  - `report.md` 위험 3 은 「버퍼 풀 크기와 관련 있는지는 가르지 않았다」 고만 쓴다. 2048 이 비기본값이라는 사실과 cgc 문서의 SIGSEGV 기록은 적지 않았다.
- 영향:
  - 판정(「측정 불가」)은 바뀌지 않는다.
  - 그러나 사용자는 「CGC 가 이 저장소를 기본 설정으로 색인하지 못한다」 고 읽고 선택지 2(무대체 은퇴)를 고를 수 있다. 실제 관측 범위는 「격리 래퍼 · 비기본 버퍼 풀 2048 MiB 에서 2/2」 다.
- 수리(문서만, 재실행 아님):
  1. 관측 문구와 질문의 「기본 설정」 을 「기본 설정에서 버퍼 풀만 2048 MiB(cgc 기본은 이 호스트에서 4 GiB — 운영 엔진 보호용 비기본값) · 격리 래퍼 안」 으로 바꾼다. Y1.2 문구도 같은 한정을 단 판으로 인용한다.
  2. 위험 3 에 위 docstring 인용(`database_embedded_kuzu.py:94-100`)과 「래퍼 밖 · 기본 풀 대조군 없음」 을 더한다.
  3. 선택지 2 의 근거 문구를 「이 격리 설정에서 색인 2/2 크래시」 로 한정한다.
  4. 사용자 선택지에 한 줄을 더한다. 「CGC 를 버퍼 풀 4096 MiB(X9 상한 = 이 호스트의 cgc 기본값)로 한 번 다시 색인 — Y1 이 막은 경로라 Manager · 사용자 승인 필요, 메모리 감시 유지」. 결정은 사용자가 한다.

### P2-1 「A1 · A2: 계산 안 됨」 은 Y1 분류와 맞지 않고, 「측정 불가」 의 성격을 흐림
- 위치: `report.md` 「축 A 판정」 둘째 글머리.
- 근거:
  - Y1 은 크래시를 r2 N4 에 따라 **도구 측 실패**로 분류했다. N4 의 원문은 이렇다: 「그 밖의 것은 CGC 측정값으로 셈한다(해당 정답 엣지는 CGC FN)」. 이 규칙대로면 CGC 판정 칸은 TP 0 · FN 257 이다.
  - 그러면 A1 은 계산된다. Gortex 판정 칸 TP 256 이 40 함수 전부에 걸쳐 있다(`per-function.tsv`: gortex-typecheck callers A True 의 tp > 0 행이 40/40). 따라서 A1 = 256 엣지 · 피호출 40 으로, ≥ 10 · ≥ 3 을 **충족**한다.
  - 「측정 불가」 가 나오는 유일한 길은 A2 의 정밀도 미정의(TP + FP = 0) → X5 · N13 → A3 실패다.
  - N4 는 바로 이 비대칭을 경고했다: 「도구 결함이 측정 불가로 바뀌면 CGC 에게 유리한 쪽으로 기운다」. 그 비대칭이 N13 을 거쳐 다시 들어왔다. 규칙 적용은 맞다. 다만 보고서가 이 구조를 말하지 않는다.
- 영향: 사용자는 「측정 불가」 를 「우열 정보 없음」 으로 읽는다. 실제 정보는 「CGC 는 이 설정에서 그래프를 못 만들었고, 재현 축(A1)은 그 결과 자명하게 충족, 정밀도 축은 정의 안 됨」 이다.
- 수리: 둘째 글머리를 이렇게 바꾼다.
  > 「A1: CGC 출력 0 을 N4 대로 FN 으로 세면 충족(Gortex 만 찾은 엣지 256 · 피호출 40). 자명한 충족이라 판정 근거로 쓰지 않음. A2: CGC 정밀도 미정의(TP + FP = 0) → X5 · N13 → A3 실패 → 「측정 불가」. 사전 등록 규칙 결과이고, 도구 결함이 측정 불가로 바뀌는 비대칭(r2 N4 가 경고한 것)이 N13 경로로 남아 있음을 적음.」

### P3-1 「결정적으로 보인다」 는 n = 2 와 다른 고장 모양에 비해 강함
- 위치: `report.md` 위험 3.
- 근거:
  - 같은 오프셋 0x64ebd2 · 비슷한 벽시계(1:03:29 / 1:03:53) · 같은 체크포인트 크기는 재현을 강하게 시사한다.
  - 그러나 다른 점도 있다. 잘못된 주소가 다르다(`segfault at 108` 은 null 근처, index2 는 GPF = 비정규 주소). 크래시 직전 RSS 경로도 다르다.
    - index1: 15:35:53 에 15.9 GB 로 끝까지 높았다.
    - index2: 16:42:10 의 16.2 GB 에서 16:45:51 의 9.1 GB 로 3 분 동안 떨어진 뒤 끝났다(`index2.memguard-kill`).
  - `report.md` 「축 A」 의 「Kùzu 0.11.3 안 null 역참조」 도 index1 에만 맞는다.
- 수리:
  - 「같은 코드 위치에서 2/2 재현. 잘못된 주소값 · 직전 메모리 경로는 다름. 결정성은 n = 2 로 미확정」 으로 쓴다.
  - 「null 역참조」 는 「index1 null 근처 역참조 · index2 GPF」 로 쓴다.

### P3-2 V6 2 차 쓸기 분류를 Manager 확인(Y1.5)으로 귀속함
- 위치: `report.md` 격리 절, 「V6 쓸기 UNLISTED 는 … (Manager 확인 Y1.5)」.
- 근거:
  - Y1.5 는 1 차 쓸기의 418 건만 다룬다(`design.md:258`).
  - 2 차 쓸기 31,370 건은 `cgc-post.txt` 에 「구현자 판단 — Manager 확인 필요」 로 남아 있다.
  - 이 리뷰가 표본으로 확인했다(2.4).
- 수리: 「1 차 418: Manager 확인 Y1.5. 2 차 31,370: 구현자 분류 + 구현 리뷰 v4-r1 표본 확인, Manager 확인은 6.8」 로 쓴다.

### P3-3 「같은 설정 그대로」 의 증거가 래퍼 본문까지만 닿음
- 근거:
  - 실행기 `index-guarded.sh` 는 15:41:59 에 고쳐졌다(메모리 감시 추가). index1 판 사본은 없다.
  - 색인 두 판 모두 래퍼 안 env 덤프가 없다. `A227_CGC_POOL_MB` 는 호출 셸 env 에서 오므로, 실제 풀 값은 「래퍼 기본 2048 + 호출 셸에 그 변수 없음」 이라는 추정이다. smoke 의 env 덤프는 2048 이었다.
  - 격리 HOME 은 index1 이 남긴 부트스트랩(`.first_run_done` · `config.yaml` · `global/.cgcignore` — 모두 14:32:43, 그 뒤 무변경)을 가진 채 재사용됐다. 이 점은 `cgc-index2.txt` 에 적혀 있다.
- 수리: `cgc-index2.txt` 「설정 차이」 에 위 두 가지를 「미증명」 으로 적는다. 다시 돌릴 일이 생기면 `index-guarded.sh` 판을 보존하고, 래퍼 안 첫 명령으로 `env` 를 덤프한다.

### P3-4 index1 메모리 감시는 처음 32 분을 덮지 않음
- 근거:
  - 구현자 감시는 15:04:30 에 시작했다(색인 시작은 14:32:42). Manager 감시는 15:35:10 ~ 15:36:25 의 75 초뿐이다(`manager-memguard.log`).
  - `report.md` 의 「두 판 모두 발동하지 않았다」 는 참이지만, 그 덮인 범위를 밝히지 않았다.
- 수리: 「index1 은 14:32 ~ 15:04 감시 없음」 을 덧붙인다.

### P3-5 비용 표 · 남은 DB 칸의 작은 불일치
- 근거:
  - CGC 디스크 칸의 「1 GiB 읽기 버퍼로 열리지 않음」 은 db 에만 해당한다. `windows.txt` 에 index2-stats 가 없으므로 db2 는 열어 보지 않았다.
  - Gortex 색인 칸은 v3 표의 두 세션(192.1 s · 224.8 s)과 GOCACHE 예열(19.8 s + 12.7 s) 중 192.1 s 만 옮겼다.
  - 문법 캐시 「사본 30,147,197 B」 는 `du -sb $ISO/cgc/home/.cache` 다. 복사한 두 파일(23,741,029 B)에 `get_language` 가 풀어 쓴 `libs/` 가 더해진 값이다.
- 수리:
  - 「(db 만 확인 — 1 GiB 로 안 열림, db2 미시도)」
  - 「192.1 s · 224.8 s, 예열 32.5 s 별도」
  - 「사본 23,741,029 B + 풀린 libs」

### P3-6 새 하네스 경로 둘에 시험이 없음(변이 생존)
- 근거:
  - M3(`controls()` 의 자기 재귀 제외 삭제)와 M5(`axisA` A2 의 None 처리 반전)가 12 시험을 전부 통과했다(2.2).
  - plan-cgc.md 의 「보강 시험 … 변이 10 개로 모두 실패」 는 보강 6 시험에 대한 진술이다. 위 둘은 그 범위 밖이다.
  - 그 「변이 10 개」 의 목록 · 하네스는 커밋되지 않았다. scratchpad 에만 있고 인용만 남았다.
  - 이번 결과는 axisA 를 계산하지 않았고 controls 는 표로 고정돼 있으므로, 판정 영향은 0 이다.
- 수리: 재측정 전에 두 시험을 더한다(self-recursion 만 있는 고정물 → controls 가 그것을 고르지 않음, CGC 칸 TP + FP = 0 → `A2 False · cgc_precision_is_none True`). v4 변이 목록은 `_harness/` 아래에 커밋하거나 `not-applicable` 사유를 적는다.

### P3-7 v4 쓸기도 실행 뒤에만 돎(F3 과 같은 모양)
- 근거:
  - 1 차 쓸기는 index1 뒤 15:38, 2 차는 index2 뒤 16:48 에 돌았다.
  - W7 이 구조 단언을 1 차 증거로 둔 설계라 결함은 아니다. 다만 「design 과 다르게 한 것」 에 적히지 않았다.
- 수리: F3 처분과 함께 notes(또는 `cgc-post.txt` 머리)에 한 줄 적는다.

### P3-8 report v4 절과 tasks 의 진행 표기
- 위치:
  - `tasks.md` 6.8(이 리뷰) 미체크.
  - 6.5 는 `[ ]` 인 채로 「not-applicable」 문구를 담았다. 게이트 관례상 `[x]` + `not-applicable` 사유가 맞는지 확인이 필요하다.
  - 1.2 ~ 4.1 은 F5 와 같다.
- 수리: 종결 전에 「돌리고 → 적고 → 체크」 관례대로 처리하고 tracker 를 재생성한다.

## 4. 이전 구현 리뷰 r1 P3 × 7 — 현재 적용 여부와 처분 제안

| r1 | 지금도 해당? | 처분 제안 |
|---|---|---|
| F1 CodeGraph FN 원인 일반화(`report.md:27`) | 해당 — 문구 그대로 | 수용 · 문서 수리: 「`a091_stop_sold_nothing_test.go` 의 `a091Rig.observer` 경유 4 건, 같은 모양의 다른 파일은 잡음, 원인 미확인」 |
| F2 기준 4 문자 판정 비어 있음(`report.md:15`) | 해당 | 수용 · 「문자상 미충족(V6 허용 목록 설계 누락) · 목적(격리) 충족」 둘 다 기재 |
| F3 V6 쓸기를 끝에 몰아서 함(notes 이탈 미기재) | 해당 — v4 도 같은 모양(P3-7) | 수용 · notes 「design 과 다르게 한 것」 에 v3 · v4 둘 다 한 줄씩 |
| F4 자기 시험 기록 판 ≠ 커밋본(`harness_test.go` 12:37:10 대 기록 12:27:19) | 해당 — 두 파일 모두 그 뒤 무변경 | 수용 · 커밋본으로 `go test -v` · `mutate.sh` 를 다시 돌려 `harness-selftest.txt` 를 갈아 끼움(싸다, 격리 GOCACHE) |
| F5 tasks 1.2 · 2.1 ~ 4.1 미체크 | 해당 — 그대로 `[ ]` | 수용 · 종결 단계에서 체크 + tracker 재생성. 1.2(Story 등록)는 실제 했는지 확인한 뒤에만 체크 |
| F6 import 폐포 한계가 「구현 수 상위 3」 선정에도 닿음 | 해당(참고 칸) | 수용 · `report.md` 참고 칸에 한 줄 「상위 3 선정도 같은 한계 아래」 |
| F7 「안 봤음」 두 항목(fakeBroker · a136Pages · `/tmp/srcimporter*`) 닫을 수 있음 | 해당 — `report.md:75` 그대로 | 수용 · 「안 봤음」 에서 빼고 r1 의 서명 · mtime 근거를 옮김 |

일곱 모두 판정 칸 무관, 문서 · 기록 수리다. 게이트 비례 원칙(4 분류 — 런타임 오류만 blocker)상 blocker 는 없다.

## 5. 안 봤음
- 남은 Kùzu DB(db · db2)를 read_only 로 열어 보는 선택 점검. 판정과 무관해 하지 않았다.
- 사본 대 `git archive` 차이 0 의 재현(243 MB 를 다시 풀어야 함). `cgc-post.txt` 기록만 봤다.
- 크래시 원인 귀속(gdb · 코어 없음). cgc 소스는 버퍼 풀 해석 부분만 읽었다.
- `NV_ERR_NO_MEMORY` 와의 관계. 다만 시각 분포는 셌다: index1 은 15:10 ~ 15:25 에 40 줄(크래시 시각 아님), index2 는 10 줄 중 9 줄이 16:42 ~ 16:45 에 있음(크래시 직전 · RSS 급감 구간과 겹침). 원인 귀속은 안 했다.
- freeze 리뷰 본문 전체, evidence.md.

## 상태
- `git -C /home/daniel/tossos-work/a227 status --short` → 이 파일 한 줄만 나와야 한다(작성 뒤 확인).
- 내가 쓴 것은 이 파일과 scratchpad(`…/scratchpad/rv4/`)뿐이다.
