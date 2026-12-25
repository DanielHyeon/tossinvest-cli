package main

// edgar_cik_shape_test.go 는 companyfacts 맨 위 cik 칸의 받는 모양을 고정함(사람 승인 2026-12-25: 숫자 또는 숫자만 든 문자열만 받고 요청 CIK 와 숫자로 비교).
// 본문은 실표본(AAPL 발췌)의 cik 칸만 바꾼 것임 — 문자열 형의 근거는 실측 5사(VG · ALAB · APO · BAM · VLTO, 0 을 채운 10글자).

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"
)

// cikShapeBody 는 AAPL 발췌의 cik 칸 전체를 member 로 바꾼 본문임. 치환이 안 먹으면 숫자 형만 재게 되므로 정확히 한 자리인지 먼저 봄.
func cikShapeBody(t *testing.T, member string) []byte {
	t.Helper()
	const orig = `"cik":320193,`
	b := discFixture(t, "edgar-03-companyfacts-aapl-excerpt.json")
	if n := bytes.Count(b, []byte(orig)); n != 1 {
		t.Fatalf("fixture has %d %s, want 1", n, orig)
	}
	return bytes.Replace(b, []byte(orig), []byte(member), 1)
}

func TestEdgarFactsCIKShape(t *testing.T) {
	const (
		shape   = "companyfacts: json shape"
		differs = "companyfacts: cik differs from request"
	)
	want, err := parseEdgarFacts(cikShapeBody(t, `"cik":320193,`), aaplCIK, "2026-12-07", testObservedAt)
	if err != nil || len(want.Reports) == 0 {
		t.Fatalf("number form: reports %d err %v", len(want.Reports), err)
	}
	for _, tc := range []struct{ name, member, wantErr string }{
		// 받음
		{"number", `"cik":320193,`, ""},
		{"number with spaces around", `"cik" : 320193 ,`, ""},
		{"string padded to 10", `"cik":"0000320193",`, ""},
		{"string unpadded", `"cik":"320193",`, ""},
		// 읽혔지만 요청과 다름
		{"number other", `"cik":19617,`, differs},
		{"number zero", `"cik":0,`, differs},
		{"string other", `"cik":"0000019617",`, differs},
		{"string zeros", `"cik":"0000000000",`, differs},
		// 모양 거절
		{"absent", ``, shape},
		{"null", `"cik":null,`, shape},
		{"string empty", `"cik":"",`, shape},
		{"string letters", `"cik":"abc",`, shape},
		{"string digits then letter", `"cik":"12a",`, shape},
		{"string leading space", `"cik":" 320193",`, shape},
		{"string trailing space", `"cik":"320193 ",`, shape},
		{"string plus", `"cik":"+320193",`, shape},
		{"string minus", `"cik":"-320193",`, shape},
		{"string exponent", `"cik":"3.2e5",`, shape},
		{"string decimal", `"cik":"320193.0",`, shape},
		{"string underscore", `"cik":"320_193",`, shape},
		{"string fullwidth digits", `"cik":"３２０１９３",`, shape},
		{"string escaped digits", `"cik":"\u0033\u0032\u0030\u0031\u0039\u0033",`, shape}, // 풀면 요청 CIK 와 같아도 거절
		{"string escaped newline", `"cik":"320193\n",`, shape},
		{"string escaped quotes", `"cik":"\"320193\"",`, shape},
		{"string overflow", `"cik":"99999999999999999999",`, shape},
		{"number overflow", `"cik":99999999999999999999,`, shape},
		{"number negative", `"cik":-320193,`, shape},
		{"number negative zero", `"cik":-0,`, shape},
		{"number decimal", `"cik":320193.0,`, shape},
		{"number exponent", `"cik":3.20193e5,`, shape},
		{"number leading zero", `"cik":0000320193,`, shape}, // JSON 문법 위반
		{"bool", `"cik":true,`, shape},
		{"array", `"cik":[320193],`, shape},
		{"object", `"cik":{"cik":320193},`, shape},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseEdgarFacts(cikShapeBody(t, tc.member), aaplCIK, "2026-12-07", testObservedAt)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("err %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("facts differ from number form: %+v", got)
			}
		})
	}
}

// TestEdgarCompanyFactsStringCIKCached 는 문자열 형 본문이 생산 경로(세션 → 가짜 전송 → 해석 → 공시 캐시)를 지나고,
// 같은 단계 날짜의 재개 실행이 호출 0 으로 캐시에서 같은 값을 읽음을 고정함.
func TestEdgarCompanyFactsStringCIKCached(t *testing.T) {
	dir, body := t.TempDir(), cikShapeBody(t, `"cik":"0000320193",`)
	mem := &discMem{resp: func(hp string, _ url.Values) (int, []byte) {
		if hp != edgarDataHost+"/api/xbrl/companyfacts/CIK0000320193.json" {
			return http.StatusNotFound, nil
		}
		return http.StatusOK, body
	}}
	want, err := parseEdgarFacts(cikShapeBody(t, `"cik":320193,`), aaplCIK, "2026-12-07", discTestAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	const name = "edgar_companyfacts_0000320193_d2026-12-07"
	for _, run := range []string{"fetch", "cache"} {
		s := testDiscSession(t, MarketUS, dir, 5, mem, discTestAt)
		got, err := s.edgarCompanyFacts(context.Background(), aaplCIK, "2026-12-07")
		if err != nil {
			t.Fatalf("%s: %v", run, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: facts differ from number form: %+v", run, got)
		}
		if mem.total() != 1 {
			t.Errorf("%s: calls %d, want 1", run, mem.total())
		}
		if e, ok, err := s.load(name); err != nil || !ok || !bytes.Equal(e.Body, body) {
			t.Errorf("%s: cached body ok %v err %v, want the string-form body as received", run, ok, err)
		}
	}
}
