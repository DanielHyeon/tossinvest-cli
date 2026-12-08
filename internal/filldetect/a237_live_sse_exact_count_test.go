package filldetect_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JungHoonGhae/tossinvest-cli/internal/clock"
	"github.com/JungHoonGhae/tossinvest-cli/internal/filldetect"
	"github.com/JungHoonGhae/tossinvest-cli/internal/push"
	"github.com/JungHoonGhae/tossinvest-cli/internal/session"
)

// a237: 실 SSE 스트림을 끝까지 소비한 뒤 관측 프레임 수를 정확히 단언함(a229 리뷰 minor G1 후속).
// TestListenConsumesALiveSSEStream 은 Events >= 4 까지만 기다리므로 행동 프레임이 두 번 전달되어도 통과함.
// 기존 함수 본문을 고치지 않고 새 파일 · 새 함수로 둔 이유: gate ⑤ 의 FLM 번들 요구를 만들지 않기 위함(비례 원칙).

// a237Frames 는 서버가 한 연결에서 보내는 프레임 전부임 — 행동 프레임 셋(서로 다른 토픽)과 무시 프레임 하나.
var a237Frames = []string{
	`{"type":"purchase-price-refresh","msg":{"stockCode":"US20181228002"},"key":"1"}`,
	`{"type":"pending-order-refresh","key":"1"}`,
	`{"type":"share-holdings","msg":{"stockCode":"US20181228002"}}`,
	`{"type":"web-push","msg":{"title":"주문 성공"}}`,
}

// TestListenObservesExactlyTheFramesOfALiveSSEStream: 서버가 보낸 프레임마다 Observe 가 정확히 한 번 불림을
// 실 push.Listener 와 httptest 서버로 확인함(실 Toss 엔드포인트 없음).
func TestListenObservesExactlyTheFramesOfALiveSSEStream(t *testing.T) {
	clk := clock.NewFake(pollStart)
	refresh := newBlockingRefresh()
	close(refresh.release)
	h := &filldetect.Hints{Refresh: refresh.fn, Clock: clk, MinInterval: -1}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("ResponseWriter is not a Flusher")
			return
		}
		for _, frame := range a237Frames {
			fmt.Fprintf(w, "id: %d\ndata: %s\n\n", len(frame), frame)
			flusher.Flush()
		}
		// 기존 시험과 달리 넷을 보낸 뒤 처리기를 끝내 스트림을 닫음 — 청취기가 스트림 끝(EOF)까지 읽은 순간이
		// 수를 셀 동기화 지점이 되어, 중복 프레임이 단언 뒤에 도착해 놓치는 타이밍이 없어짐.
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listenCtx, stopListening := context.WithCancel(ctx)
	defer stopListening()

	// 스트림이 끝나면 ListenWithRetry 는 재연결 전에 logf 를 정확히 한 번 부름(internal/push/listen.go 123-131).
	// 그때는 parseStream 이 모든 프레임의 Observe 를 동기 호출로 마친 뒤라 Stats 가 이 연결이 남긴 최종 수임.
	// 같은 자리에서 청취 ctx 를 취소함 — 백오프 select 가 ctx.Done 으로 끝나(listen.go 134-136) 재연결로
	// 프레임 넷을 다시 받는 길(다섯째 프레임의 유일한 출처)이 닫힘.
	ended := make(chan filldetect.HintStats, 1)
	listener := push.NewListener(
		&session.Session{Cookies: map[string]string{"SESSION": "test"}},
		push.WithStreamURL(srv.URL),
		push.WithLogger(func(string, ...any) {
			select {
			case ended <- h.Stats():
			default:
			}
			stopListening()
		}),
	)

	go func() { _ = h.Run(ctx) }()
	go func() { _ = h.Listen(listenCtx, listener) }()

	var s filldetect.HintStats
	select {
	case s = <-ended:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the SSE stream to end")
	}
	// 기대값을 len(a237Frames) 로 쓰지 않는 이유: 서버 목록에 중복이 섞이면 기대값도 같이 늘어 중복을 못 잡음.
	if s.Events != 4 {
		t.Fatalf("events = %d, want exactly 4 — a frame was delivered or counted more than once (or lost)", s.Events)
	}
	if s.Ignored != 1 {
		t.Fatalf("ignored = %d, want 1 (the web-push frame)", s.Ignored)
	}

	// 행동 프레임 셋은 서로 다른 토픽이고 각 큐(용량 1)가 비어 있으므로 셋 다 큐에 들어감(hints.go 134-135).
	// Observe 하나가 큐에 넣는 것은 최대 한 번이라, 위 두 단언(행동 Observe = 4 - 1 = 3)과 재연결 차단 뒤에는
	// 넷째 refresh 가 생길 길이 없음 — 그래서 3 에 닿은 뒤 읽은 값이 최종임.
	waitFor(t, "the three re-fetches", func() bool { return h.Stats().Refreshes >= 3 })
	if got := h.Stats().Refreshes; got != 3 {
		t.Fatalf("refreshes = %d, want exactly 3 (one per actionable frame)", got)
	}
}
