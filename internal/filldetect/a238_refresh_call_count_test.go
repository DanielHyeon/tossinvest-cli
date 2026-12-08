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

// a238: 실 SSE 스트림을 끝까지 소비한 뒤 가짜 refresh 가 실제로 불린 횟수와 받은 토픽을 단언함(a237 외부 리뷰 E1 후속).
// a237 시험은 생산 계수 HintStats.Refreshes 만 읽는데, 그 수는 Hints.work 가 h.Refresh 를 부른(hints.go 232) 뒤
// 한 번 올리는 값(236)이라 호출이 두 번이 되거나 다른 토픽으로 가도 3 으로 남음 — 그래서 호출 쪽(blockingRefresh)을 직접 셈.
// 기존 함수 본문을 고치지 않고 새 파일 · 새 함수로 둔 이유: gate ⑤ 의 FLM 번들 요구를 만들지 않기 위함(비례 원칙).

// TestLiveSSEStreamCallsRefreshExactlyOncePerActionableTopic: 행동 프레임 셋(서로 다른 토픽)과 무시 프레임 하나를
// 보내는 httptest 서버(a237Frames)를 실 push.Listener 로 끝까지 읽은 뒤, Refresh 호출이 정확히 3 번이고
// 토픽마다 정확히 1 번임을 확인함(실 Toss 엔드포인트 없음).
func TestLiveSSEStreamCallsRefreshExactlyOncePerActionableTopic(t *testing.T) {
	clk := clock.NewFake(pollStart)
	refresh := newBlockingRefresh()
	close(refresh.release) // 막지 않음 — 이 시험은 호출 수만 셈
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
		// 넷을 보낸 뒤 처리기를 끝내 스트림을 닫음(a237 시험과 같음).
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listenCtx, stopListening := context.WithCancel(ctx)
	defer stopListening()

	// 스트림 끝에서 ListenWithRetry 가 재연결 전에 부르는 logf(internal/push/listen.go 123-131)에서 청취 ctx 를 취소함 —
	// 백오프 select 가 ctx.Done 으로 끝나(134-136) 같은 프레임을 다시 받는 재연결 길이 닫힘.
	listener := push.NewListener(
		&session.Session{Cookies: map[string]string{"SESSION": "test"}},
		push.WithStreamURL(srv.URL),
		push.WithLogger(func(string, ...any) { stopListening() }),
	)

	ran := make(chan error, 1)
	listened := make(chan error, 1)
	go func() { ran <- h.Run(ctx) }()
	go func() { listened <- h.Listen(listenCtx, listener) }()

	// 1) Listen 이 돌아오기를 기다림 — 그 뒤로는 Observe 를 부르는 쪽이 없음(Observe 의 유일한 호출자가 청취기).
	select {
	case <-listened:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the listener to stop after the SSE stream ended")
	}
	// 아래 2) 의 전제(행동 Observe 셋이 서로 다른 토픽 큐에 하나씩 들어가 합쳐진 것 없음)를 먼저 확인함 —
	// 전제가 깨지면(프레임 중복 등) 호출 수가 무작위 select 로 3 · 4 를 오가 깜빡이므로 여기서 결정적으로 멈춤.
	if s := h.Stats(); s.Events != 4 || s.Coalesced != 0 {
		t.Fatalf("precondition: events = %d, coalesced = %d, want exactly 4 and 0 — the stream did not deliver each frame once", s.Events, s.Coalesced)
	}

	// 2) 생산 계수 Refreshes 가 3 이 되기를 기다림. Refreshes++(hints.go 236)는 큐에서 꺼낸(216) 뒤 호출(232) 다음에
	//    오므로, 3 이면 행동 토픽 작업자 셋이 각자 꺼낸 신호를 처리하고 호출 자리를 지났다는 뜻임 — 큐에 남은 신호가
	//    없으니 아래 취소가 큐 신호와 ctx.Done 사이의 무작위 select(213-217)를 만들지 않음.
	//    refresh.count() 로 기다리지 않는 이유: 「계수 앞 이중 호출」 변형에서 작업자 둘만으로 3 에 닿아 셋째 작업자가
	//    취소와 경합하게 되어, 실패가 결정적이지 않게 됨.
	waitFor(t, "the three re-fetches", func() bool { return h.Stats().Refreshes >= 3 })

	// 3) 작업자를 멈추고 Run 이 돌아오기를 기다림. Run 은 토픽 작업자 전부의 wg.Wait()(hints.go 182) 뒤에 돌아오므로,
	//    그때의 호출 수는 「계수 뒤 한 번 더 부르는」 여분 호출까지 끝난 최종 값임.
	//    넷째 호출이 올 수 없는 이유: Observe 가 더는 없고(1), 큐는 비었고(2), 작업자는 모두 끝났음(3).
	//    한계: work 자기 고루틴의 무조건 호출에만 해당함 — ctx 를 보고 건너뛰는 여분 호출이나 WaitGroup 밖 고루틴의
	//    호출은 이 시점으로 결정적으로 잡히지 않음(지금 hints.go 에는 그런 모양 없음, review.md 잔여).
	cancel()
	select {
	case err := <-ran:
		if err != context.Canceled {
			t.Fatalf("Run returned %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Run to return after cancel")
	}

	// 기대값은 리터럴로 적음 — len(a237Frames)-1 처럼 유도하면 프레임 목록이 바뀔 때 기대값도 같이 움직여 못 잡음.
	if got := refresh.count(); got != 3 {
		t.Fatalf("refresh calls = %d, want exactly 3 — Refresh was called more or fewer times than once per actionable frame (topics seen: %v)",
			got, refresh.seen())
	}
	perTopic := map[filldetect.HintTopic]int{}
	for _, topic := range refresh.seen() {
		perTopic[topic]++
	}
	want := map[filldetect.HintTopic]int{
		filldetect.TopicPendingOrders: 1,
		filldetect.TopicHoldings:      1,
		filldetect.TopicPurchasePrice: 1,
	}
	if len(perTopic) != len(want) {
		t.Fatalf("refresh topics = %v, want exactly one call each for %v — a call went to the wrong topic", perTopic, want)
	}
	for topic, n := range want {
		if perTopic[topic] != n {
			t.Fatalf("refresh topics = %v, want exactly one call each for %v — a call went to the wrong topic", perTopic, want)
		}
	}
}
