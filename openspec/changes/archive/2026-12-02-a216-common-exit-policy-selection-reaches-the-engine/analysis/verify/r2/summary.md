# a216 4.3 재확인 (gstack 리뷰 처분 뒤, 2026-12-02)

**판정: 통과.** 바뀐 화면 부분(S1 행 · N1 · N2 · N3 · N4)이 처분대로 그려졌다. 네 상태 모두에서 콘솔 오류 · 실패 요청(HTTP ≥ 400 · loadingFailed) 0. 운영 파일 mtime 불변(`prod-mtime-before.txt` = `prod-mtime-after.txt`, stat 만).

환경은 1차 실측(`../summary.md`)과 같다: 임시 HOME/XDG/`TOSSOS_DATA_DIR`/`--config-dir`, 이 worktree 빌드(처분 반영 워킹트리), 엔진 대역(읽기 RPC 만, 공통 정책 빈 값), 헤드리스 Chrome 158 + CDP(`cdp2.mjs`). **누른 버튼 0**(preview 도 누르지 않음 — 화면 열람만). 상태는 임시 config 파일과 임시 DB 를 바꿔 만들었다.

| 상태 | 관찰 | 처분 |
|---|---|---|
| A 이력 키 없음 · config HYBRID_50 | 콘솔 선택 행 「콘솔에서 선택한 적 없음 — 이력에 이 키 없음(처음이거나 공통 정책 없는 버전으로 되돌린 뒤)」, 안내는 재기동 하나뿐(두 단계 없음). 안내 목록 `ul` 에 role 없음 — `[role=status] > ul` 로 찾아짐 | S1 · N1 |
| B 이력 BALANCED · config HYBRID_50 | BALANCED 버튼 disabled · 라벨 「이미 콘솔 선택」 · `aria-describedby="policy-reason-COMMON_LADDER_BALANCED"` → 이유 글 「이 정책은 이미 콘솔 선택이다 — 엔진에 넣으려면 먼저 다음 기동 값을 적용」. 활성 버튼 둘은 describedby 없음. 두 단계 안내 정확한 문장 | N2 · S3 |
| C config 미등록 ID(BOGUS_POLICY) | 다음 기동 값 행 「거부됨 — unknown common exit policy BOGUS_POLICY — 다른 정책을 적용하면 config 가 덮어써진다」, 안내 0, floor-only 「알 수 없음 — 공통 정책 값을 모름」 | N4 |
| D config 읽기 실패(잘린 JSON) | 배너 「다음 기동 값(config)을 읽지 못했다: …」, 행 「알 수 없음 — config: parsing …」, 안내 0 | N3 |

스크린샷: `A-absent-history.png` · `B-history-balanced.png` · `C-config-rejected.png` · `D-config-unreadable.png`. 각 상태의 추출값 · 오류 목록은 같은 이름의 `.json`. 세션 토큰은 `console.log` 에서 가렸다.
