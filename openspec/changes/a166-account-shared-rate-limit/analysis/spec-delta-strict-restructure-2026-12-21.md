# a166 spec 델타 구조 정리 — strict 경고 3건(2026-12-21, Manager)

## 왜

커밋 훅(a234 `.githooks/pre-commit`)은 커밋이 건드린 change 마다 `openspec validate --strict` 를 돌린다.
a166 은 경고 3건 때문에 rc 1 이라 이 change 의 어떤 파일도 커밋할 수 없었다(tasks 4.2.1 기록이 막힘).
사람 결정(2026-12-21 「a233 회신 — 리뷰 넷 지적 처분 및 다음 순서 확정」 4번): 「훅을 우회하지 말고, a166 문서의 기존 strict 경고 3건을 별도 작업으로 먼저 고친 뒤 정상 커밋하세요.」

수리 전 출력(openspec 2.4.1):

```text
⚠ [WARNING] order-execution/spec.md: Text above the first "## " section is not carried into the main spec by archive. Move it into a requirement, or into proposal.md or design.md.
⚠ [WARNING] order-execution/spec.md: ADDED "계좌 공유 요청 admission": Requirement text is very long (>500 characters). Move examples and edge cases into scenarios, or split it into separate requirements that each state one behavior.
⚠ [WARNING] order-execution/spec.md: MODIFIED "Retry Matrix 산출물": Requirement text is very long (>500 characters). Move examples and edge cases into scenarios, or split it into separate requirements that each state one behavior.
```

## 무엇을 바꿨나 — 문장은 한 글자도 바꾸지 않고 자리만 나눔

요구 문장과 시나리오 문장은 그대로다. 바뀐 것은 요구 제목(문단마다 요구 하나)과 시나리오가 놓인 자리뿐이다.
이 정리는 계약(4판 proposal-freeze)의 내용을 바꾸지 않는다 — 새 SHALL 0 · 지운 SHALL 0.

| 수리 전 | 수리 후(요구 제목) | 글자 수 | 시나리오 |
|---|---|---|---|
| 파일 머리 글(첫 `##` 앞) | `proposal.md` 머리로 옮김(글자 그대로) | — | — |
| MODIFIED 「Retry Matrix 산출물」 문단 1 | MODIFIED 「Retry Matrix 산출물」 | 448 | 재생과 재시도의 구분 · 필수 조회 장기 실패 · 401 재전송은 같은 본문이다 |
| 같은 요구 문단 2 | ADDED 「엔진 폴링 조회의 429 와 admission 거절 처리」 | 445 | 엔진 폴링 GET 의 429 — Retry-After 없음 · 유효한 폴링 hint와 프로세스 재시작 · 다른 time namespace 참여자가 남긴 폴링 hint |
| 같은 요구 문단 3 | ADDED 「401 토큰 갱신 재전송의 보존」 | 320 | 내부 재전송 |
| ADDED 「계좌 공유 요청 admission」 문단 1 | ADDED 「계좌 공유 요청 admission」 | 275 | 합산 상한과 보호 대기 · 계좌 공유 밖의 요청 |
| 같은 요구 문단 2 | ADDED 「계좌 공유 admission 의 fail-closed 와 의도된 OFF」 | 289 | 공유 상태 장애 · 의도된 OFF는 upstream · 상한 필수 배포의 예산 누락 |
| 같은 요구 문단 3 | ADDED 「계좌 공유 admission 의 소유권 반환」 | 298 | 느린 응답과 다음 보호 요청 |
| 같은 요구 문단 4 | ADDED 「계좌 공유 상태의 dirty 표지」 | 234 | 상태 갱신의 불확실한 실패 · 내구화된 state 이후 dirty 삭제의 동기화 실패 |
| 같은 요구 문단 5 | ADDED 「계좌 공유 예산 그룹과 launch manifest」 | 337 | 여러 profile의 공통 bootstrap · marker만 복사한 별도 root |

요구 2 → 8, 시나리오 17 → 17.

### 자리를 정한 까닭 둘

- 「401 재전송은 같은 본문이다」 는 「Retry Matrix 산출물」 에 남겼다. 현재 본 spec(`openspec/specs/order-execution/spec.md`)의 그 요구가 이 시나리오를 갖고 있고,
  openspec 은 MODIFIED 블록이 본 spec 의 시나리오를 빠뜨리면 오류로 막는다(첫 시도의 출력: `MODIFIED "Retry Matrix 산출물" omits scenario(s) the current spec still has: "401 재전송은 같은 본문이다"`).
- 그래서 새 요구 「401 토큰 갱신 재전송의 보존」 의 시나리오는 「내부 재전송」 으로 했다(그 요구의 문장 「이 내부 재전송도 각각 공유 admission을 지난다」 를 재는 시나리오다). 새 시나리오는 쓰지 않았다.
- 폴링 hint 시나리오 둘은 hint 를 말하는 요구(폴링 429)로 옮겼다. 나눈 admission 요구 다섯 가운데 hint 를 말하는 문단이 없다.

## 검증

- 줄 대조(기계): 요구 제목 줄 · 빈 줄 · 옮긴 머리 글을 빼고, 수리 전후 파일의 줄 모음(multiset)이 같다 — 61줄. 문장이 바뀌었으면 여기서 갈린다.
- `openspec validate a166-account-shared-rate-limit --strict` → rc 0 「Change 'a166-account-shared-rate-limit' is valid」.
- 바뀐 파일은 `specs/order-execution/spec.md` · `proposal.md` · 이 기록 셋이다. Go · 시험 · 운영 설정 0줄.
- 미실행: Go 시험 · `make gate` · `make sdd-check`(문서 구조만 바꿈 — 실행 코드와 시험이 읽는 자리가 아님: 저장소에서 두 요구 제목을 인용하는 시험 파일 0, `rg` 로 확인).

## 남는 것

- 같은 본 spec 요구 「Retry Matrix 산출물」 을 a171(골격 초안)도 MODIFIED 로 건드린다. 이 정리 전에도 그랬다(순서 문제는 a171 을 열 때 다룬다).
- a171 에도 같은 종류의 경고 1건(첫 `##` 앞 글)이 있다. 이 작업 범위 밖이라 고치지 않았다.
