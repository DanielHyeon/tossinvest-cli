package engine

// a216 D5 — 읽기 RPC 가 엔진이 기동 때 읽은 공통 정책과 「안다」 표지를 함께 돌려줌.

import (
	"context"
	"testing"
)

func TestA216RuntimeReportsTheStartupCommonPolicyAsKnown(t *testing.T) {
	for _, policy := range []string{"COMMON_LADDER_HYBRID_50", ""} {
		service := &PositionPolicyCommandService{commonPolicy: policy}
		got, err := service.Runtime(context.Background())
		if err != nil || !got.CommonPolicyKnown || got.CommonPolicy != policy {
			t.Fatalf("Runtime() for %q = policy %q known %v err %v", policy, got.CommonPolicy, got.CommonPolicyKnown, err)
		}
	}
}
