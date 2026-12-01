# a166 결정 7 설치 영수증 — a128 · a140 고정 빌드 바이너리 (2026-12-02)

사용자 지시 2026-12-02 「2번은 끝나면 바로」 · 「진행해」. 절차는 `decision-7-pinned-shadow-binaries.md` 「설치 절차」 · 「전환 절차 초안」,
설치 조건은 `step6-prep-2026-12-02.md` §7. Manager 실행. 엔진 · 컨테이너 · a184 타이머 무변경.

## 설치 조건

- 고정 SHA `S` = `1713a1d8f64adf27efd66edaf64c18834228ac29`(origin/main = primary HEAD, `git status --porcelain` 빈 출력).
- `go run` 이 빌드하던 트리가 곧 primary HEAD 이므로 `git diff <primary HEAD> <S> -- tools/a128-jev-shadow-probe tools/a140-breakout-signal-shadow` 는 정의상 빈 출력(S = HEAD).
- 설치 시각 01:42 KST(16:42Z): `tossos-a128-kr` · `tossos-a128-us` · `tossos-a140-kr` 서비스 모두 `inactive`. a128-kr 다음 기동 08:50.

## 빌드 (primary 체크아웃, go1.26.5)

```
go build -trimpath -buildvcs=true -o ~/.local/share/tossos-a128/bin/a128-jev-shadow-probe ./tools/a128-jev-shadow-probe
go build -trimpath -buildvcs=true -o ~/.local/share/tossos-a140/bin/a140-breakout-signal-shadow ./tools/a140-breakout-signal-shadow
```

| 파일 | sha256 | vcs.revision | vcs.modified |
|---|---|---|---|
| `~/.local/share/tossos-a128/bin/a128-jev-shadow-probe` | `2aaa71dc6635ae1a1a2980720a8815833780931b873374e8a915292e5b269474` | `1713a1d8f…` | false |
| `~/.local/share/tossos-a140/bin/a140-breakout-signal-shadow` | `22642ae75203e8860c85d363fc02a15fecfd25f4189c0ddc79fe6a55a0034fdf` | `1713a1d8f…` | false |

디렉터리는 `install -d -m 0700`. 빌드 뒤 primary `git status --porcelain` 0줄.

## 전환

1. `~/.config/systemd/user/tossos-a128-kr.service.d/a166-pinned-bin.conf` · `tossos-a128-us.service.d/a166-pinned-bin.conf`:
   `Environment=A128_PROBE_BIN=%h/.local/share/tossos-a128/bin/a128-jev-shadow-probe` (unit 본문 무변경).
2. `tossos-a140-kr.service`: 사본 `tossos-a140-kr.service.bak-20261201T164244Z`, `ExecStart` 의 `go run ./tools/a140-breakout-signal-shadow` → `%h/.local/share/tossos-a140/bin/a140-breakout-signal-shadow`. `ExecStart` 밖 줄은 사본과 diff 0(`WorkingDirectory` · `Environment=PATH` 유지).
3. `systemctl --user daemon-reload`. 기동 · 정지 · 타이머 enable 없음.

## 확인

- `systemctl --user show -p Environment,DropInPaths` — a128-kr · a128-us 둘 다 `A128_PROBE_BIN=/home/…/.local/share/tossos-a128/bin/a128-jev-shadow-probe`, DropInPaths 에 새 conf.
- a140 `ExecStart` 에 `go run` 0회.
- 세 서비스 `inactive`, 타이머 상태 그대로(a128-kr enabled 08:50 · a128-us · a140-kr disabled · a184 둘 enabled).
- 두 바이너리 실행 가능(인자 오류 문구로 응답: a128 「use "run" or "report"」, a140 「use "run", "report" or "replay"」).
- **남은 확인**: 2026-12-02 08:50 a128-kr 첫 회차가 고정 바이너리로 정상 기동하는지 — `/tmp/a128-kr-1202.log` 와 `systemctl --user status tossos-a128-kr.service`(go 빌드 흔적 없음). a184 는 그날 09:40 signal 이 `selection.rule` 을 정상으로 읽는지.

## 되돌리기

두 drop-in 파일 삭제, `tossos-a140-kr.service` 를 `.bak-20261201T164244Z` 로 복원, `systemctl --user daemon-reload`. 다음 기동부터 `go run`.
고정 빌드는 이후 main 의 a128 · a140 변경을 따라가지 않는다 — 바꾸려면 이 절차를 새 SHA 로 다시 밟고 영수증을 남긴다.
