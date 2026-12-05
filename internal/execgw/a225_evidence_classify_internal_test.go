package execgw

// a225 증거 전용 탐침(생산 코드 무변): 측정된 브로커 거절(verify-execution-capability measurements.md M30 · M33 —
// 보유 초과 매도 = HTTP 422, 본문 code `insufficient-sellable-quantity`)이 이 빌드에서 어떻게 분류되는지 지금 동작을 단언함.
// code 목록(definitiveRefusalCodes)에 없으므로 code 분류는 판정 없음 → 문구 분류 없음 → status 422 확정 거절(FAILED_CONFIRMED)이
// 되고, 사유는 일반 `dispatch_rejected_by_broker` 임 — 원장의 reason_code 로는 이 거절을 다른 422 와 가를 수 없고 detail 문자열에만 남음.

import (
	"strings"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/domain"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
	"github.com/JungHoonGhae/tossinvest-cli/internal/official"
)

func TestA225EvidenceInsufficientSellableIsADefinitiveGenericRejection(t *testing.T) {
	body := `{"error":{"requestId":"r","code":"insufficient-sellable-quantity","message":"주문수량이 일반매도가능수량을 초과하였습니다"}}`
	out := classifyMutation(journal.SendComplete, domain.MutationResult{}, &official.APIError{Code: 422, Body: body})
	t.Logf("PROBE classify class=%s reason=%s detail_has_code=%v",
		out.Class, out.ReasonCode, strings.Contains(out.Detail, "insufficient-sellable-quantity"))
	if out.Class != journal.DispatchRejected {
		t.Fatalf("class = %s, want a definitive rejection", out.Class)
	}
	if out.ReasonCode != journal.ReasonDispatchRejected {
		t.Fatalf("reason = %s, want the generic %s (the code is not in definitiveRefusalCodes)", out.ReasonCode, journal.ReasonDispatchRejected)
	}
	if !strings.Contains(out.Detail, "insufficient-sellable-quantity") {
		t.Fatalf("detail %q does not carry the broker code", out.Detail)
	}
}
