# a211 — 정비는 확정되지 않은 주문 시도의 판정 행을 남긴다

## 왜

a206 정비 명령(`tossctl engine exit-evidence-compact`)은 「브로커 주문에 연결되지 않은 행」을 비울 대상으로 본다. 그런데 그 판정을
attempt 의 `broker_order_id` 가 **지금** 비어 있는지로만 한다(`internal/journal/a206_exit_evidence_compact.go:53-54`).
attempt 전이 표(`internal/journal/lifecycle.go:43-47`)에서는 RECORDED → DISPATCH_STARTED → ACKED → CONFIRMED 와
IN_DOUBT · UNRESOLVED_IN_DOUBT → CONFIRMED 가 열려 있고, `broker_order_id` 는 attempt 가 그 길을 가는 동안 채워진다(ACK · 확정 ·
운영자 해소 경로 — 쓰는 곳 열거는 `review.md` §1 적대적 P3-1, 결론은 어느 경로든 같음). 따라서 아직 해소되지 않은 attempt 의 판정
행은 지금 비워지고, 나중에 그 attempt 가 CONFIRMED 가 되면 콘솔 orders 는 그 주문을 증거 없는 행에 연결한다. a206 spec 의 「orders
연결 결과는 정비 전과 같게」는 정비 순간에만 참이다.

근거: a206 `review.md` 「종결 리뷰」(gstack CRITICAL 1, 적대적 재리뷰 P3-c), ROADMAP 「a206 이월」.
2026-12-01 운영 저널 읽기 전용 실측: UNRESOLVED_IN_DOUBT attempt 6 건, 그것에 묶인 닫힌 포지션 판정 행 7 개(전부 증거 NULL —
11-28 정비 탓인지는 백업 삭제로 판별 불가).

같은 리뷰가 넘긴, 같은 명령의 audit · 시험 · 운영 문서 공백도 함께 닫는다.

## 무엇을 바꾸나

1. **대상 술어(허용 목록)**(design D1 · D2):
   - intent 의 attempt 가 모두 해소 상태이고 주문 id 가 없을 때만 대상이 될 수 있다. 해소 상태는 전이 표에서 나가는 간선이 없는
     상태(CONFIRMED · NOT_DISPATCHED · FAILED_CONFIRMED)이고, SQL 리터럴 목록과 전이 표가 같은지를 시험이 고정한다.
   - intent 행이 있는데 attempt 가 0 이면 제외한다(발의 중일 수 있음 — 저장소 선례와 같음).
   - 「닫힌 · 완료 포지션의 exit intent 에는 새 attempt 가 생기지 않는다」는 **미검증 전제 P** 로 두고, 구현 첫 task 가 AST 로
     증명한다. 증명되지 않으면 구현을 멈춘다.
2. **audit 시작 줄 · 끝 줄**(D3): `--apply` 는 저널을 열기 전에 `outcome=started` 줄을 쓰고, 못 쓰면 아무것도 바꾸지 않고
   거절한다. 시작 줄을 쓴 뒤에는 돌아가는 모든 경로에서 끝 줄을 쓴다 — 짝 없는 시작 줄은 「프로세스가 도중에 죽음」 · 「끝 줄 쓰기 실패」 · 「시작 줄 write 는 됐지만 fsync 실패로 거절됨(아무것도 안 바뀜,
   `internal/audit/audit.go:209-220`)」 셋만 뜻하고, 뒤의 둘은 명령이 오류로 보고한다.
3. **시험 보강**(D4 T1~T10) · **변이 원장**(D5 M1~M9).
4. **운영 문서**(D6): `docs/operations.md` 의 「실행 금지」 줄을 runbook 으로 바꾼다(바이너리 확인 · SchemaVersion 대조 · 정본 창 ·
   시작/끝 줄 짝 · **백업 처분은 종결 리뷰 뒤**).

## 비목표

- `journal.Open` 의 마이그레이션이 백업보다 먼저 도는 문제 — `reconcile-resolve` 와 공통이라 두 명령 공통 change, 사람 결정
  (ROADMAP 「a206 이월」 그대로). runbook 의 SchemaVersion 대조가 그때까지의 완화다.
- 실패 경로 summary 의 미측정 0 값 정리 — 감사·재현성 분류(비례 원칙상 blocker 아님). 끝 줄의 `outcome=failed: …` 가 실패를 말한다.
- 운영 저널에 명령을 다시 실행하는 것, 성장 속도 재측정 — 사람 항목.
- 이미 비워진 7 행의 복구 — 사본이 없어 불가(runbook 에 알려진 결과로 적음).
- 엔진 · 콘솔 · 자동 경로의 변경 — 없음. 바뀌는 것은 사람이 실행하는 정비 명령뿐이다.

## 위험 등급

High-risk(원장): 원장 행의 증거를 지우는 명령의 대상 술어다. 변경 방향은 보수적이다 — 대상이 줄기만 하고 늘지 않는다.
FLM 번들, 변이 원장, 적대적 리뷰 + gstack 리뷰를 적용한다.

## 영향

- 코드: `internal/journal/a206_exit_evidence_compact.go`(술어 변수 · 주석), `cmd/tossctl/a206_exit_evidence_compact.go`
  (`runEngineExitEvidenceCompact` · `productionExitEvidenceCompactDeps` · `newEngineExitEvidenceCompactCmdWithDeps` 본문), 두 시험 파일
  (`newA206Fixture` · `TestA206CompactApplyBacksUpEmptiesAndAudits` 등). 다른 생산 호출자는 없다
  (`analysis/code-context/evidence-reconciliation.md`).
- spec: `position-ledger` 의 a206 요구사항 두 개 MODIFIED.
- 운영: 없음(배포 · 실행은 이 change 밖, 사람 승인).
