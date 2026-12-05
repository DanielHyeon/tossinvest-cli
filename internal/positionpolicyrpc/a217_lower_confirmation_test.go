package positionpolicyrpc

// a217 구현 리뷰 r1 R3: 하향 확인 누락 코드는 하향 전용 sentinel 로 풀리고, 감싼 일반 확인 오류로도 읽힘.

import (
	"errors"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"
)

func TestA217LowerConfirmationCodeDecodesToTheLoweringSentinel(t *testing.T) {
	err := decodeRemoteError(rpcError{Code: "lower_confirmation_required", Message: "x"})
	if !errors.Is(err, positionpolicy.ErrLowerProtectionConfirmationRequired) || !errors.Is(err, positionpolicy.ErrConfirmationRequired) {
		t.Fatalf("decoded = %v", err)
	}
}
