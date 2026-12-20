package main

// disclosure_tls_test.go 는 OpenDART 호스트 한정 TLS 설정(disclosure_tls.go — 사람 결정 2026-12-21, design D10 150)을 고정함.
// 실호출 0: 서버는 전부 httptest 의 로컬 TLS 서버임(서버 쪽 암호 목록 · TLS 판을 좁혀 OpenDART 가 하던 거절을 흉내 냄).
// 양성 대조: 「RSA 키 교환만 받는 서버」 는 Go 기본 설정을 실제로 끊어야 하고(안 끊으면 흉내가 틀린 것), 좁힌 서버마다 맞는 설정으로는 붙어야 함.

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// tlsTestServer 는 서버 쪽 TLS 설정을 좁힌 로컬 서버임.
func tlsTestServer(t *testing.T, cfg *tls.Config) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	srv.TLS = cfg
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv
}

// tlsTestGet 은 cfg 사본으로 srv 에 GET 하나를 보냄. trust 면 서버 인증서를 신뢰 목록에 넣음. 돌려주는 값은 맺어진 암호 ID 와 오류.
func tlsTestGet(t *testing.T, srv *httptest.Server, cfg *tls.Config, trust bool) (uint16, error) {
	t.Helper()
	cfg = cfg.Clone()
	if trust {
		cfg.RootCAs = x509.NewCertPool()
		cfg.RootCAs.AddCert(srv.Certificate())
	}
	tr := &http.Transport{TLSClientConfig: cfg}
	defer tr.CloseIdleConnections()
	resp, err := (&http.Client{Transport: tr, Timeout: 10 * time.Second}).Get(srv.URL)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.TLS == nil {
		t.Fatalf("status %d tls %v", resp.StatusCode, resp.TLS != nil)
	}
	return resp.TLS.CipherSuite, nil
}

// dartRSAKexWant 는 OpenDART 설정이 더해야 하는 RSA 키 교환 넷임(GODEBUG=tlsrsakex=1 이 되살리는 넷 — 2026-12-09 실측이 200 을 받은 설정).
// 시험이 손으로 적은 값임(구현의 목록을 읽어 견주지 않음).
var dartRSAKexWant = []uint16{
	tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
	tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
	tls.TLS_RSA_WITH_AES_128_CBC_SHA,
	tls.TLS_RSA_WITH_AES_256_CBC_SHA,
}

// TestDartTLSReachesRSAOnlyServer 는 RSA 키 교환 하나만 받는 TLS 1.2 서버(OpenDART 가 하던 거절의 흉내)에 Go 기본 설정은 끊기고
// OpenDART 설정은 붙음을 고정함 — 넷 각각.
func TestDartTLSReachesRSAOnlyServer(t *testing.T) {
	for _, id := range dartRSAKexWant {
		srv := tlsTestServer(t, &tls.Config{CipherSuites: []uint16{id}, MaxVersion: tls.VersionTLS12})
		if _, err := tlsTestGet(t, srv, &tls.Config{}, true); err == nil {
			t.Fatalf("%s: Go 기본 설정이 RSA 전용 서버에 붙음 — 흉내가 틀림(양성 대조 실패)", tls.CipherSuiteName(id))
		}
		got, err := tlsTestGet(t, srv, dartTLSConfig(), true)
		if err != nil || got != id {
			t.Errorf("%s: OpenDART 설정으로 맺은 암호 %s err %v, want 그 암호로 연결", tls.CipherSuiteName(id), tls.CipherSuiteName(got), err)
		}
	}
}

// TestDartTLSKeepsDefaults 는 OpenDART 설정이 옛 암호 넷을 **더하기만** 함을 고정함: 기본 암호(ECDHE) · TLS 1.3 은 그대로 되고,
// 인증서 검증 · 최소 TLS 판(1.2)은 풀리지 않고, 넷 밖의 옛 암호(3DES · RC4 · CBC_SHA256)는 켜지지 않음.
func TestDartTLSKeepsDefaults(t *testing.T) {
	// 기본 암호만 받는 TLS 1.2 서버: 붙고, 맺은 암호는 RSA 키 교환이 아님(서버가 ECDHE 를 받으면 그쪽을 씀).
	ecdhe := tlsTestServer(t, &tls.Config{CipherSuites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256}, MaxVersion: tls.VersionTLS12})
	if got, err := tlsTestGet(t, ecdhe, dartTLSConfig(), true); err != nil || got != tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256 {
		t.Errorf("ECDHE 전용 서버: 암호 %s err %v", tls.CipherSuiteName(got), err)
	}
	// 둘 다 받는 서버: ECDHE 가 먼저(옛 암호는 서버가 그것만 받을 때의 마지막 수단).
	both := tlsTestServer(t, &tls.Config{CipherSuites: []uint16{tls.TLS_RSA_WITH_AES_256_GCM_SHA384, tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384}, MaxVersion: tls.VersionTLS12})
	if got, err := tlsTestGet(t, both, dartTLSConfig(), true); err != nil || slices.Contains(dartRSAKexWant, got) {
		t.Errorf("둘 다 받는 서버: 암호 %s err %v, want ECDHE", tls.CipherSuiteName(got), err)
	}
	// TLS 1.3 서버(기본): 붙음.
	if _, err := tlsTestGet(t, tlsTestServer(t, &tls.Config{MinVersion: tls.VersionTLS13}), dartTLSConfig(), true); err != nil {
		t.Errorf("TLS 1.3 서버: %v", err)
	}
	// 인증서 검증: 신뢰 목록에 없는 서버 인증서는 거절(양성 대조 — 같은 서버가 신뢰 목록에 있으면 붙음, 위).
	_, err := tlsTestGet(t, ecdhe, dartTLSConfig(), false)
	var cve *tls.CertificateVerificationError
	if !errors.As(err, &cve) {
		t.Errorf("신뢰하지 않는 인증서: err %v, want 인증서 검증 실패", err)
	}
	// 최소 판: TLS 1.1 까지만 하는 서버는 거절(양성 대조 — 최소 판을 1.0 으로 낮춘 설정은 붙음).
	old := tlsTestServer(t, &tls.Config{MinVersion: tls.VersionTLS10, MaxVersion: tls.VersionTLS11})
	if _, err := tlsTestGet(t, old, &tls.Config{MinVersion: tls.VersionTLS10}, true); err != nil {
		t.Fatalf("TLS 1.1 서버 양성 대조: %v", err)
	}
	if _, err := tlsTestGet(t, old, dartTLSConfig(), true); err == nil {
		t.Error("TLS 1.1 서버에 붙음 — 최소 판이 낮아짐")
	}
	// 목록: 기본 암호 전부 + 넷, 그 밖은 0(3DES · RC4 · CBC_SHA256 없음). 검증 · 판 설정은 기본값(0 값).
	cfg := dartTLSConfig()
	want := slices.Clone(dartRSAKexWant)
	for _, s := range tls.CipherSuites() {
		want = append(want, s.ID)
	}
	got := slices.Clone(cfg.CipherSuites)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("암호 목록 %v, want 기본 + RSA 넷 %v", got, want)
	}
	for _, s := range tls.InsecureCipherSuites() {
		if slices.Contains(cfg.CipherSuites, s.ID) != slices.Contains(dartRSAKexWant, s.ID) {
			t.Errorf("옛 암호 %s: 목록에 있음 %v", s.Name, slices.Contains(cfg.CipherSuites, s.ID))
		}
	}
	if cfg.InsecureSkipVerify || cfg.MinVersion != 0 || cfg.MaxVersion != 0 {
		t.Errorf("검증 끔 %v · 최소 판 %#x · 최대 판 %#x, want 전부 기본값", cfg.InsecureSkipVerify, cfg.MinVersion, cfg.MaxVersion)
	}
}

// tlsRouteProbe 는 불린 횟수만 세는 가짜 전송임.
type tlsRouteProbe struct{ n int }

func (p *tlsRouteProbe) RoundTrip(*http.Request) (*http.Response, error) {
	p.n++
	return nil, errors.New("probe")
}

// TestDiscHostTransportRoutes 는 갈래를 고정함: OpenDART 호스트(글자 정확 일치)만 OpenDART 전송으로, 나머지 전부(EDGAR 둘 · 하위 도메인 ·
// 포트가 붙은 꼴 · 접두 · 빈 호스트)는 기본 전송으로.
func TestDiscHostTransportRoutes(t *testing.T) {
	for host, wantDart := range map[string]bool{
		dartHost:                true,
		edgarDataHost:           false,
		edgarWWWHost:            false,
		"x." + dartHost:         false,
		"evil" + dartHost:       false,
		dartHost + ":443":       false,
		dartHost + ".evil.test": false,
		"openapi.example.test":  false,
	} {
		dart, rest := &tlsRouteProbe{}, &tlsRouteProbe{}
		req, err := http.NewRequest(http.MethodGet, "https://"+host+"/api/list.json", nil)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = discHostTransport{dart: dart, rest: rest}.RoundTrip(req)
		if wantDart && (dart.n != 1 || rest.n != 0) || !wantDart && (dart.n != 0 || rest.n != 1) {
			t.Errorf("%s: OpenDART 전송 %d회 · 기본 전송 %d회, want OpenDART 쪽 %v", host, dart.n, rest.n, wantDart)
		}
	}
}

// TestDiscSessionD2UsesHostTransport 는 생산 공시 세션(openDiscSessionD2)이 갈래 전송을 씀을 고정함: OpenDART 쪽은 RSA 넷이 든 설정,
// 나머지는 Go 기본 전송 그 자체(EDGAR 의 TLS 설정은 그대로). KR · US 세션 둘 다. 요청은 0(열기만).
func TestDiscSessionD2UsesHostTransport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "tossos-a233")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]string{"opendart.key": fakeDartKey, "edgar-contact": fakeEdgarContact} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(v+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, m := range []Market{MarketKR, MarketUS} {
		s, err := openDiscSessionD2(m, t.TempDir(), 5, func() time.Time { return discTestAt })
		if err != nil {
			t.Fatalf("%s: %v", m, err)
		}
		ht, ok := s.tap.base.(discHostTransport)
		if !ok {
			t.Fatalf("%s: 세션 전송 %T, want discHostTransport", m, s.tap.base)
		}
		if ht.rest != http.DefaultTransport {
			t.Errorf("%s: 나머지 호스트 전송 %T, want Go 기본 전송 그 자체", m, ht.rest)
		}
		dt, ok := ht.dart.(*http.Transport)
		if !ok || dt == http.DefaultTransport || dt.TLSClientConfig == nil {
			t.Fatalf("%s: OpenDART 전송 %T, want 따로 만든 *http.Transport + TLS 설정", m, ht.dart)
		}
		for _, id := range dartRSAKexWant {
			if !slices.Contains(dt.TLSClientConfig.CipherSuites, id) {
				t.Errorf("%s: OpenDART 전송에 %s 없음", m, tls.CipherSuiteName(id))
			}
		}
		if dt.TLSClientConfig.InsecureSkipVerify {
			t.Errorf("%s: OpenDART 전송이 인증서 검증을 끔", m)
		}
	}
}
