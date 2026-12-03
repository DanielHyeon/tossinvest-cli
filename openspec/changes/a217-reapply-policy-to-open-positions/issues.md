# a217 issues — 범위 밖 · 수용한 위험 · 후속 후보 (task 4.6)

> 출처: proposal 「하지 않는 것」, design §5 · §6(M2 · M6 · M7) · §7(F11 · F12) · §8 · §9(B2) · §10(관찰 · issues 줄), review.md r1 · r2, 구현 중 관찰.
> 분류는 WORKFLOW 「비례 원칙」의 넷(런타임 오류 / 개발 편의 / 감사·재현성 / 극단 edge). 이 change 에서 고치지 않는다 — 새 가드 · 정책은 Manager 결정 전 구현 금지.

| # | 항목 | 근거 | 분류 | 상태 |
|---|---|---|---|---|
| I1 | **엔진 진입 포지션의 정책 재적용** — 엔진 진입 행은 개시 정책으로 끝까지 감(콘솔은 「개시 때 정한 정책으로 끝까지 관리됨」). 재적용하려면 전략 보호 스냅숏 일치 검사(`strategyProtectionMatchesExit`, workingSet B8)와의 관계를 먼저 정해야 함 | 사용자 결정 B1, proposal 「하지 않는 것」, edit-surface (마) | 개발 편의(기능) | 후속 change 후보 |
| I2 | **RATCHET 포지션(정책 ID 빈 legacy 편입)의 재적용** — R 기준 상태를 % 기준 rung 으로 옮기는 대응 표가 없어 `ErrReapplyRatchet` 로 거부, 화면은 「해제 후 재편입」 안내 | design D1, `positionpolicy.PlanReapply` | 개발 편의(기능) | 후속 change 후보 |
| I3 | **OVERRIDE · INHERIT 명령 · journal 경로 삭제** — 콘솔은 더 그리지 않지만 명령 · `previewPositionPolicy` 갈래 · 시험은 남김. 다시 노출하는 후속 change 는 (a) 같은 position generation 의 활성 판정 격리 거부(REAPPLY 의 `readReapplyExitTx` 와 같은 검사)를 붙이고 (b) 두 명령도 lifecycle version 을 올려 M2 가드로 그 순간의 판정을 한 주기 미룬다는 것을 알 것 | design D7 · §10 「issues.md 로」, review r2 (1) F2 관찰 | 감사·재현성 | 후속 change 후보 |
| I4 | **판 비율(taken_ratio_total) 기준 rung 생략** — 지금은 고점 기준(B3 선택지 1). 판 비율만큼 아직 가격이 닿지 않은 rung 까지 건너뛰려면 「매도만 생략, lock 은 안 올림」 새 상태 열이 필요(YAGNI 로 미룸). 그 결과 **초과 매도**(옛 정책이 더 낮은 트리거에서 판 뒤 새 rung 이 잔량 비율을 또 팖)를 받아들임 — 노출 감소 방향 | design D3 · §8, review r1 B3 평가 | 개발 편의(기능) | 수용(사용자 결정 「1」) · 후속 후보 |
| I5 | **a100 D9 「baseline 단조 상속 · 후퇴 거부」와 승인 하향의 충돌** — main 에는 브로커 보호 주문이 배선돼 있지 않아(생산 호출자 0) 지금은 영향 없음. a100 재개 때 Manager 가 a100 design 에 「승인된 REAPPLY 하향은 READOPT 와 같은 운영자 예외」를 반영해야 함. a217 은 a100 문서를 고치지 않음 | design M6, edit-surface (라), spec 「재적용의 보호선은 명시 승인 없이 내려가지 않는다」 | 감사·재현성(설계 정합) | Manager 결정 필요(a100 재개 시) |
| I6 | **열린 포지션의 손절선만 올리는 기능** — 근거 · 하한 · 승인 방식은 그 change 에서 | 사용자 결정 B2, design §9 | 개발 편의(기능) | 별도 change |
| I7 | **`PositionPolicyAudit` 병합 순서** — 기존 표(id 순) 다음 동반 표(id 순)로 붙여 읽음(코드의 `shortcut:` 주석). 두 표의 시간순 병합은 안 함: `created_at` 은 RFC3339Nano(뒤 0 생략)라 문자열 정렬이 틀리고(`…03Z` > `…03.5Z`), 두 표 id 는 서로 다른 AUTOINCREMENT. 생산 호출자 0(시험만) | design §7 F11-3, `internal/journal/position_policy.go` PositionPolicyAudit | 감사·재현성 | 화면 · API 가 읽게 되면 정렬 키(시각 파싱)를 정함 |
| I8 | **`.gitignore:76` 의 `/.sdd/gbrain-home/` 줄** — a214 로 GBrain 을 제거했으므로 남은 무시 줄. a217 범위 밖(무관 파일)이라 손대지 않음 | `.gitignore:74-76`, a214 종결 커밋 | 개발 편의 | 후속(정리 커밋) 후보 |
| I9 | **경합 중 REAPPLY 거부 문구**(하향 확인 누락은 r1 R3 로 전용 문구가 됨 — 남은 것은 그 밖 경합 거부) — 버튼을 그린 뒤 상태가 바뀌어 원장이 거부하면(예: 그 사이 고점이 BALANCED 최종 트리거를 넘음) 거부 sentinel 이 기존 분류(`ErrIneligible` · `ErrExitConflict`)를 감싸 콘솔 `writePositionPolicyError` 의 기존 문구(예: 「재편입 불가」)로 보임. 아무것도 안 쓰는 것은 같음 — 문구만 부정확 | 구현 관찰(design 「기존 sentinel 감쌈 → writePositionPolicyError 무편집」) | 개발 편의(문구) | 후속 후보 |
| I10 | **M2 비용 — 손절 판정의 한 주기 지연** — 운영자 정책 명령(OVERRIDE · INHERIT · REAPPLY) 커밋 순간과 겹친 판정은 `ErrExitLifecycleStale` 로 거부되고 다음 관측 주기에 새 상태로 다시 판정됨(경보 · 래치 없음, cycle 오류 로그). 기본(비하향) REAPPLY 에서도 생김(r1 F12). 거부된 손절 · 전량 청산 판정이 기록 전에 `clearTheSymbol` 로 그 종목의 작동 중 주문을 이미 취소했을 수 있고 되돌리지 않음(기존 generation 거부와 같은 순서) | design M2 · M7, edit-surface §9.2 | 극단 edge(창은 명령 커밋 순간뿐) | 수용 — 완료 보고 남은 위험 |
| I11 | **하향 REAPPLY 의 두 번째 capability** — 하향 선택이 있는 preview 는 엔진 preview 를 두 번 불러 capability 둘을 발급함. 쓰지 않은 쪽은 5 분 TTL 로 사라지고, 다른 쪽 적용 뒤에는 lifecycle version 이 달라 거부됨 | design §7 F4, `console/a217_reapply.go` withReapplyLowerChoice | 극단 edge | 기록만 |
| I12 | **스키마 v37 롤백** — 배포 뒤 롤백 이미지(v36)는 v37 저널을 `ErrSchemaTooNew` 로 거부 → 마이그레이션 전 자동 백업으로 저널 복원 후 롤백(그 사이 REAPPLY 기록 손실) 2 단계 | proposal Impact, design §5, review.md Pre-Edit | 감사·재현성(운영) | 배포 전 사용자 보고(tasks 5.2) |
| I13 | **REAPPLY 시각(구현 리뷰 r1 R2)** — exit 행 `updated_at` · REAPPLIED 이벤트 `created_at` 은 apply 시점 서버 시각으로 고침. lifecycle `updated_at` · 동반 감사 `created_at` 은 기존 명령 관례대로 preview 때 엔진이 찍은 `req.At`(결속된 after 와 같아야 Apply 결과 대조가 맞음) — 최대 capability TTL(5 분)만큼 이를 수 있음 | review.md 구현 리뷰 r1 R2 | 감사·재현성 | 기록만 |
