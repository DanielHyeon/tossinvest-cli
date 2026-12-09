# W3c-D 실행 설명서 — 실제 감사의견 수집 · 세기

`w3cd.py` 하나로 돈다. 경로는 이 폴더 위치에서 유도한다(호스트 저장소 = 이 파일이 든 git 워크트리, 다른 워크트리로 옮겨도 그대로 돎).
매 실행은 `git archive <ref> tools/a233-lane-paper-compare` 를 호스트의 `tools/a233-w3cd-<pid>/` 에 풀고 `zz_w3cd_test.go` 를 넣어
메모리 상한(`systemd-run … MemoryMax=6G`) 안에서 `go test -run` 하나만 돌린 뒤 사본을 지우고 호스트 `git status` · HEAD 불변을 단언한다.

## 실호출 스위치

실호출은 **`--live` 인자와 환경변수 `W3CD_LIVE=1` 이 둘 다 있을 때만** 켜진다. 하나라도 없으면 가짜 전송(`fake_fixture.json`, 합성)으로 돈다.
live 에서만 `GODEBUG=tlsrsakex=1` 을 준다(OpenDART 가 Go 기본 TLS 를 handshake failure 로 끊음 — Manager 실측 2026-12-09, go1.26.5).
키는 도구 코드(`openDiscSessionD2`)가 `~/.config/tossos-a233/opendart.key` 에서 읽는다 — 실행기는 키 파일을 열지 않는다.

## 명령 (Manager 가 돌림 — 저장소 루트 아무 데서나, `H=<이 폴더 절대경로>`)

```sh
# ① 회사 목록 1회 → 상장사(종목코드 있는 회사) 수. 최대 1 호출. corp-codes.json 이 이미 있으면 호출 0.
W3CD_LIVE=1 python3 -I $H/w3cd.py collect list --live

# ② 시범: 종목코드 순 앞 30 곳. 최대 --max-calls 호출(재시도 포함) — 30 곳이면 30 + 429/403 재시도분.
W3CD_LIVE=1 python3 -I $H/w3cd.py collect pilot --pilot-n 30 --max-calls 40 --live

# ③ 전체: 남은 회사를 하루 몫만큼. --max-calls 는 1..2000(design D3 하루 2,000 — 도구 세션 상한과 같음).
W3CD_LIVE=1 python3 -I $H/w3cd.py collect full --max-calls 2000 --live

# 세기(실호출 0 — 수집 JSONL 만 읽음). 판정 기준 리비전은 --ref(기본 HEAD).
python3 -I $H/w3cd.py census
python3 -I $H/w3cd.py census --ref feat/a233-w3c-a6-delimiter-and-unread --out /tmp/w3cd-a6.txt
```

각 단계는 부르기 전에 `이번에 최대 N 번 부른다` 를 찍는다. N = min(`--max-calls`, 2000 − 오늘(KST) 이미 쓴 수).
오늘 쓴 수 = 오늘 날짜 회사 줄 수(캐시 적중 줄도 1로 셈) + `progress.jsonl` 의 덧 호출(목록 · 재시도).

| 단계 | 최대 호출 | 비고 |
|---|---|---|
| list | 1 | 이미 받았으면 0 |
| pilot | `--max-calls` | 앞 `--pilot-n` 곳 중 안 받은 곳만 |
| full | `--max-calls`(≤ 2000 − 오늘 쓴 수) | 상장사 4,024 곳(Manager 실측)이면 하루에 다 못 받음 — 다음 날 같은 명령 |

간격 · 멈춤(design D3 한도 미상 모드 + Manager 수집 규칙):
- 초당 1회(도구 간격 장치 `disclosure_http.go:152-156` 를 OpenDART 에도 켬). 429 · 403 은 1 → 2 → 4 → 8 → 16 → 32 → 60초 대기 뒤 같은 요청을 다시 보내고(도구 걸쇠를 풂), 회복하면 간격을 두 배로. 60초 대기 뒤에도 실패하면 멈춤(`stopped_429` · `stopped_403`).
- 멈춤(rc 1): OpenDART 상태 020 즉시(`dart_020`) · 013 밖 상태(도구가 걸쇠를 검) · 401 · 연속 오류 3 · 40건 뒤 오류율 5% 초과.
- 멈춤(rc 0, 이어 받으면 됨): `max_calls`(이번 상한 도달) · `daily_cap_reached`(오늘 몫 소진).

## 멈췄을 때 이어 받기

같은 명령을 다시 돌린다. `audit-2025.jsonl` 에서 `result != "error"` 인 줄의 회사는 건너뛰고, 오류 줄만 있는 회사는 다시 부른다.
도구 응답 캐시는 단계 날짜 이름(`_d<날짜>`)이라 같은 날 재실행은 캐시로 0 호출, 다음 날은 JSONL 로 건너뜀.
`list` 를 다시 받으려면 `corp-codes.json` 을 지운다(목록이 바뀌어도 이미 받은 회사는 그대로 둠).

## 보관 폴더 (`--store`, 기본 `~/.local/share/tossos-a233-w3cd/`, 없으면 0700 으로 만듦 — 저장소 밖)

```
corp-codes.json        {종목코드: 회사 고유번호}  (list)
audit-2025.jsonl       회사마다 한 줄 {corp, stock, year, result(ok|no_report|error), reason, audit(도구 DartAudit JSON), verdict_at_collect, fetched_at}
progress.jsonl         진행 기록 {at, stage, mode, event(start|company|list|stop|end), …, limit_mode, backoffs, headers, header_note}
cache/                 도구 응답 캐시(세션 캐시 폴더)
census-sources.jsonl   세기가 쓰는 표기 → 접수번호 대조표(저장소에 넣지 않음)
census-name-hits.json  세기 산출물에 남은 회사명 경고(있을 때만)
```

## 세기 산출물

기본 `analysis/measurements/w3cd-real-opinion-census.txt`. 회사명 · 종목코드 · 고유번호 · 접수번호는 싣지 않는다 —
그 회사 표기 안의 회사명은 `‹회사명›`, 식별자는 `‹식별자›` 로 가리고, 남으면 실행이 실패한다(회사명은 경고 · `census-name-hits.json`).
`⚠회사명?`(「주식회사 · ㈜ · (주)」) 이 붙은 줄은 커밋 전에 사람이 읽는다. 각 절 머리에 가려낸 규칙을 적는다.

## 시험 (실호출 0)

```sh
python3 -I $H/w3cd.py selftest                                         # 수집기 자체 시험(Go, 가짜 전송 · 가짜 시계)
python3 -I -B -m unittest discover -s $H -p 'test_w3cd.py' -v             # 위 + 가짜 전송 list→pilot→full→full→census + 세기 규칙
```
