# KR 전환사채 목록 표본 호출 2회 — 실행 설명서

사람 승인(2026-12-21 「KR 표본 호출 2회: 승인 — OpenDART TLS 수리 반영 뒤, 전환사채 목록 3개월 창 1쪽 1회 + 12개월 창 1회」)의 실행기다.
근거: design D10 84(「나누기 전에 실측 1회」) · D10 92(「3개월 창 응답을 한 번도 실측하지 않은 채 켜면 …」).

- 호출은 **정확히 2회**다. 세션 상한을 2 로 열어 도구 코드가 셋째 호출을 막는다.
- 키는 도구 코드(`openDiscSessionD2`)가 `~/.config/tossos-a233/opendart.key` 에서 읽는다. 실행기는 키 파일을 열지 않는다.
- 출력에는 숫자 · 날짜 · 상태 코드 · 서버 message · 응답 헤더 이름 · TLS 판과 암호만 있다. 회사 이름 · 종목코드 · 법인코드 · 접수번호는 없다.
- `GODEBUG=tlsrsakex=1` 을 주지 않는다 — 호스트 한정 TLS 설정(`disclosure_tls.go`, D10 150)이 실제 서버에 붙는지가 측정 대상이다.

## 명령

분리 워크트리(실제 작업 트리가 아닌 곳)에 시험 파일을 넣고 그 시험 하나만 돌린다. `W` 는 분리 워크트리, `H` 는 이 폴더다.

```sh
git -C <저장소> worktree add --detach "$W" <커밋>
cp "$H/zz_cb_list_sample_test.go.txt" "$W/tools/a233-lane-paper-compare/zz_cb_list_sample_test.go"
( cd "$W/tools/a233-lane-paper-compare" && A233_CB_SAMPLE_LIVE=1 go test -count=1 -run '^TestZZCBListSample$' -v . )
rm "$W/tools/a233-lane-paper-compare/zz_cb_list_sample_test.go"
git -C "$W" status --porcelain      # 빈 출력이어야 함
git -C <저장소> worktree remove "$W"
```

`A233_CB_SAMPLE_LIVE=1` 이 없으면 시험은 건너뛴다(실호출 0).
