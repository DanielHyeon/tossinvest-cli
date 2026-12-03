package engine

// a217 구현 리뷰 r1 R3: 하향 확인 누락은 일반 확인 코드가 아니라 하향 전용 코드로 나감(감싼 오류라 순서가 중요함).

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
)

func TestA217LowerConfirmationHasItsOwnRPCCode(t *testing.T) {
	for err, want := range map[error]string{
		fmt.Errorf("%w", positionpolicy.ErrLowerProtectionConfirmationRequired): "lower_confirmation_required",
		positionpolicy.ErrConfirmationRequired:                                  "confirmation_required",
	} {
		rec := httptest.NewRecorder()
		writePositionPolicyRPCError(rec, err)
		var body map[string]string
		if jerr := json.Unmarshal(rec.Body.Bytes(), &body); jerr != nil || rec.Code != 400 || body["code"] != want {
			t.Fatalf("%v → %d %v, want 400 %s", err, rec.Code, body, want)
		}
	}
}
