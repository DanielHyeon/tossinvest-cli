package main

// r1e4_cb_test.go 는 8번 「가」 대조의 원 공시 칸이 만들어지는 두 자리를 고정함(사람 회신 2026-12-15 「r1e 검증: K3·K4 닫기」):
//   K3 — 목록 창 합치기(dartCBCollectWindows)는 원 공시 칸을 덧붙임(합집합)이어야 함: 한 종목의 원 공시가 창 경계 양쪽에 나뉘어 와도
//        앞 창 것이 뒤 창 것에 덮이지 않음. 덮어쓰면 그 단위의 상세가 빠져도 「전건 확인」이 되므로 같은 픽스처에서 상세를 빼 판정 불가까지 봄.
//   K4 — 원 공시 분류는 「대괄호 머리 유무」임(문자열 [기재정정] 일치가 아님): [첨부추가] · [첨부정정] · 머리 둘도 원 공시로 세지 않음.
// 창은 손으로 짓지 않고 dartCBListWindows 가 실제로 내는 창에서 고름(달 끝 넘김 창 포함). 입력은 전부 지어낸 값(합성 복제 000100) · 메모리 전송뿐(실호출 0).

import (
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"
)

// r1e4Windows 는 단계 날짜 day 의 목록 창(최근 창부터)임 — 생산 창 함수 그대로.
func r1e4Windows(t *testing.T, day string) [][2]string {
	t.Helper()
	ws, err := dartCBListWindows(dartCBWindowOf(t, day))
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) < 2 {
		t.Fatalf("%s: %d list windows, want ≥ 2 — no window boundary to split across", day, len(ws))
	}
	return ws
}

// r1e4Rolled 는 창 시작이 달 끝 넘김(예: 2월 30일 → 3월 2일)으로 밀린 창이 있는지임 — 픽스처가 그 경계를 실제로 밟는지 확인용.
func r1e4Rolled(t *testing.T, ws [][2]string) bool {
	t.Helper()
	for _, w := range ws {
		e, err := time.Parse("20060102", w[1])
		if err != nil {
			t.Fatal(err)
		}
		if s := e.AddDate(0, -dartCBListWindowMonths, 0); s.Format("20060102") == w[0] && s.Day() != e.Day() {
			return true
		}
	}
	return false
}

// TestR1e4CBWindowMergeAppends 는 K3 를 고정함.
//  1. 세션 경로(ds.dartCBList — 창마다 캐시 · 합치기)의 결과 Originals 에 창 경계 양쪽의 원 공시가 둘 다 남음 — 모든 인접 창 경계에서,
//     단계 날짜 둘(krDay · 달 끝 넘김 창이 생기는 날)로 잼.
//  2. 한 종목 · 단위 둘(X = 옛 창 원 공시 + 최근 창 정정본, Y = 최근 창 원 공시) — 온전한 상세 {X 정정본, Y} → 확인 완료.
//  3. 같은 픽스처에서 X 의 상세만 뺌 → cvbd_detail_incomplete(덮어쓰면 원 공시가 1 로 줄어 통과함), 캐시만 읽는 둘째 실행도 같음.
func TestR1e4CBWindowMergeAppends(t *testing.T) {
	const rolledDay = "2026-08-31" // 둘째 창 끝 5월 30일 − 3달 = 2월 30일 → 3월 2일로 넘김 창이 생기는 날(아래에서 실제로 생겼는지 단언)
	for _, day := range []string{krDay, rolledDay} {
		ws := r1e4Windows(t, day)
		if day == rolledDay && !r1e4Rolled(t, ws) {
			t.Fatalf("%s: windows %v have no month-end rollover — the fixture would not exercise it", day, ws)
		}
		for i := 0; i+1 < len(ws); i++ {
			// 경계 i: 옛 창 ws[i+1] 의 마지막 날에 X 원 공시, 최근 창 ws[i] 의 첫날에 X 정정본 · Y 원 공시.
			x, y := ws[i+1][1]+"000001", ws[i][0]+"000002"
			d := laneBDocs(t)
			d.docs["list 1"] = r1e2Page(t, r1e2Row(laneBCBName, x, ""), r1e2Row("[기재정정]"+laneBCBName, ws[i][0]+"000003", ""), r1e2Row(laneBCBName, y, ""))
			ds := testDiscSession(t, MarketKR, t.TempDir(), 1000, &discMem{resp: laneBResp(d)}, discTestAt)
			cb, err := ds.dartCBList(t.Context(), day)
			if err != nil {
				t.Fatalf("%s boundary %v|%v: %v", day, ws[i+1], ws[i], err)
			}
			got := slices.Sorted(slices.Values(cb.Originals["000100"]))
			if !slices.Equal(got, []string{x, y}) {
				t.Fatalf("%s boundary %v|%v: originals %v, want both sides of the boundary %v — a later window overwrote an earlier one", day, ws[i+1], ws[i], got, []string{x, y})
			}
		}
	}

	// 2 · 3 은 krDay 의 맨 앞 경계(ws[1] | ws[0])로 조립까지 탐.
	ws := r1e4Windows(t, krDay)
	x, xfix, y := ws[1][1]+"000001", ws[0][0]+"000003", ws[0][0]+"000002"
	rows := [][5]string{r1e2Row(laneBCBName, x, ""), r1e2Row("[기재정정]"+laneBCBName, xfix, ""), r1e2Row(laneBCBName, y, "")}
	small := "1,000"
	r1e2Confirmed(t, "units X (original + correction across windows) and Y, detail complete", r1e2LaneB(t, rows, [2]string{xfix, small}, [2]string{y, small}))
	r1e2Undecided(t, "unit X detail dropped (fetched)", r1e2LaneB(t, rows, [2]string{y, small}), r1e2Incomplete)

	// 캐시 경로: 같은 단계 날짜의 둘째 실행은 호출 0 으로 캐시된 창별 쪽만 읽어 다시 합침 — 판정 불가가 그대로여야 함.
	d := laneBDocs(t)
	u := laneBCBUnrelated
	d.docs["list 1"] = r1e2Page(t, append([][5]string{{u[0], u[1], u[2], u[3], ""}}, rows...)...)
	d.docs["cvbd 00000100"] = laneBCvbd(t, "00000100", [2]string{y, small})
	dir := t.TempDir()
	run := func(mem *discMem) LaneBRecord {
		in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
		ds := testDiscSession(t, MarketKR, dir, 1000, mem, discTestAt)
		if err := assembleLaneB(t.Context(), ds, &in); err != nil {
			t.Fatal(err)
		}
		return laneBRec(t, in, "000100")
	}
	r1e2Undecided(t, "unit X detail dropped (first run, fetched)", run(&discMem{resp: laneBResp(d)}), r1e2Incomplete)
	offline := &discMem{resp: func(string, url.Values) (int, []byte) { return http.StatusInternalServerError, nil }}
	r1e2Undecided(t, "unit X detail dropped (second run, cache only)", run(offline), r1e2Incomplete)
	if n := offline.calls("list.json") + offline.calls("cvbdIsDecsn.json"); n != 0 {
		t.Fatalf("second run made %d list/detail calls, want 0 — the cache path was not exercised", n)
	}
}

// r1e4Heads 는 원 공시로 세면 안 되는 대괄호 머리들임 — [기재정정] 하나만이 아님(K4).
var r1e4Heads = []string{"[기재정정]", "[첨부추가]", "[첨부정정]", "[기재정정][첨부추가]"}

// TestR1e4CBBracketHeadNotOriginal 은 K4 를 고정함:
//   - 목록 분류(addConvertibleBonds): 원 공시 + 머리 붙은 행 → Originals 는 머리 없는 원 공시 하나뿐(머리 종류 무관).
//   - 조립: 원 공시 + 머리 붙은 최신 판, 상세는 최신 판 하나 → 확인 완료(머리 행을 원 공시로 세면 원 공시 2 > 상세 1 로 판정 불가가 됨).
func TestR1e4CBBracketHeadNotOriginal(t *testing.T) {
	const orig, latest = "20260520000001", "20260521000001"
	for _, h := range r1e4Heads {
		m := newDartCBList()
		addConvertibleBonds(m, []DartListRow{
			{CorpCode: "00000100", StockCode: "000100", ReportName: laneBCBName, RceptNo: orig, RceptDt: orig[:8]},
			{CorpCode: "00000100", StockCode: "000100", ReportName: h + laneBCBName, RceptNo: latest, RceptDt: latest[:8]},
		})
		if got := m.Originals["000100"]; !slices.Equal(got, []string{orig}) || len(m.Filings["000100"]) != 2 {
			t.Errorf("head %s: originals %v filings %v, want only the head-less original %s (both rows still decisions)", h, got, m.Filings["000100"], orig)
		}
		rows := [][5]string{r1e2Row(laneBCBName, orig, ""), r1e2Row(h+laneBCBName, latest, "")}
		r1e2Confirmed(t, "head "+h+": original + latest edition, detail = latest only", r1e2LaneB(t, rows, [2]string{latest, "1,000"}))
	}
}
