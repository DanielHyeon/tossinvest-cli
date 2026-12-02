package positionpolicyrpc

// a216 D5 · 시험 9 — 공통 정책 필드를 모르는 옛 엔진의 응답을 새 디코더로 풀면 「모름」(Known=false)이 됨.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestA216OldEngineRuntimeDecodesAsUnknownCommonPolicy(t *testing.T) {
	const oldEngine = `{"effective":{"enabled":true,"default_stop_pct":0.03,"include_symbols":[],"exclude_symbols":[]},` +
		`"effective_known":true,"blocks":[],"block_source":"adoption-blocking tracker projection"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(oldEngine))
	}))
	defer srv.Close()
	client := &RuntimeClient{baseURL: srv.URL, token: "t", http: srv.Client()}
	got, err := client.Runtime(context.Background())
	if err != nil || !got.EffectiveKnown || got.CommonPolicyKnown || got.CommonPolicy != "" {
		t.Fatalf("old engine runtime = %+v err=%v, want effective known and common policy unknown", got, err)
	}
}
