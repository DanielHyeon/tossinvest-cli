package console

// a241 L3 — 토글 OFF 바이트 동일 시험의 고정 입력. testdata/a241-l3-off/*.html 은 L3 편집 전(3.0 커밋 30acc60d0) 화면을
// 이 입력으로 그려 둔 것임. 값은 전부 지어낸 것.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// a241OffFixtures 는 이름 → 요청 경로임.
func a241OffFixtures() map[string]string {
	return map[string]string{
		"chase-kr":    "/buy-check?symbol=" + ptKRSymbol + "&by=shares&qty=10",
		"none-kr":     "/buy-check?symbol=" + ptKRSymbol + "&by=shares&qty=10",
		"unknown-kr":  "/buy-check?symbol=" + ptKRSymbol,
		"offhours-us": "/buy-check?symbol=" + ptUSSymbol + "&by=shares&qty=3",
		"empty":       "/buy-check",
	}
}

// a241OffInput 은 고정 입력 이름의 시세 · 시각임.
func a241OffInput(name string) preTradeInput {
	switch name {
	case "none-kr":
		return ptKRInput(10040)
	case "unknown-kr":
		in := ptKRInput(10040)
		in.Reading.CalendarErr = "fabricated calendar"
		return in
	case "offhours-us":
		in := ptUSInput(104.5, "1400")
		in.Now = time.Date(2026, 3, 18, 17, 0, 0, 0, ptNewYork)
		return in
	default:
		return ptKRInput(10360)
	}
}

// fakeBuyDesk 는 지어낸 주문 창구임 — 받은 주문 · 호출 수 · 멱등 키를 기록하고 실주문 · 실 API 는 없음.
type fakeBuyDesk struct {
	mu          sync.Mutex
	settings    DeskSettings
	settingsErr error
	ledger      []string
	ledgerErr   error
	appendErr   func(line string) error
	readyErr    error
	readyHook   func()
	submitErr   error
	notSent     bool
	rejected    bool
	number      string
	submitted   []DeskTicket
	readyCalls  int
}

func (d *fakeBuyDesk) Settings() (DeskSettings, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.settings, d.settingsErr
}

func (d *fakeBuyDesk) Ledger() ([]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.ledger...), d.ledgerErr
}

func (d *fakeBuyDesk) Append(line string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.appendErr != nil {
		if err := d.appendErr(line); err != nil {
			return err
		}
	}
	d.ledger = append(d.ledger, line)
	return nil
}

func (d *fakeBuyDesk) Ready(context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.readyCalls++
	if d.readyHook != nil {
		d.readyHook()
	}
	return d.readyErr
}

func (d *fakeBuyDesk) Submit(_ context.Context, ticket DeskTicket) (DeskReceipt, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.submitted = append(d.submitted, ticket)
	if d.submitErr != nil {
		return DeskReceipt{Sent: !d.notSent, Rejected: d.rejected}, d.submitErr
	}
	return DeskReceipt{Number: d.number, Sent: true}, nil
}

func (d *fakeBuyDesk) calls() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.submitted)
}

func TestA241BuyToggleOffScreenIsByteIdenticalToL1b(t *testing.T) {
	for name, path := range a241OffFixtures() {
		want, err := os.ReadFile(filepath.Join("testdata", "a241-l3-off", name+".html"))
		if err != nil {
			t.Fatal(err)
		}
		for label, desk := range map[string]BuyLimitDesk{
			"미배선":   nil,
			"꺼짐":    &fakeBuyDesk{settings: DeskSettings{Enabled: false, AllowedPeers: []string{"127.0.0.1"}, TradingOpen: true}},
			"설정 오류": &fakeBuyDesk{settingsErr: errors.New("fabricated config failure")},
		} {
			in := a241OffInput(name)
			stub := &stubPreTrade{reading: in.Reading}
			now := in.Now
			h := ptHarness(t, stub, &now, func(o *Options) { o.BuyLimit = desk })
			if got := body(t, h.get(t, path)); got != string(want) {
				t.Errorf("%s · %s: 토글 OFF 화면이 L1b 와 바이트 단위로 다름(길이 %d vs %d)", name, label, len(got), len(want))
			}
		}
	}
}
