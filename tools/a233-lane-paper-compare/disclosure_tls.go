package main

// disclosure_tls.go 는 OpenDART 호스트에만 쓰는 TLS 설정과, 공시 요청을 호스트로 가르는 전송임(사람 결정 2026-12-21 — design D10 150).
// 왜: OpenDART 서버는 Go 기본 암호 목록(ECDHE 키 교환만)을 handshake failure 로 끊음(Manager 실측 2026-12-09, go1.26.5 —
// GODEBUG=tlsrsakex=1 을 줄 때만 200). 그 환경변수는 프로세스 전체(공식 API · EDGAR 연결까지)에 옛 암호를 켜므로 쓰지 않음.
// 무엇: 기본 목록에 RSA 키 교환 넷(tlsrsakex=1 이 되살리는 것과 같은 넷)을 **더한** 목록을 OpenDART 호스트 요청에만 씀.
// 안 바꾸는 것: 인증서 검증, 최소 TLS 판(Go 기본 1.2), EDGAR 전송(Go 기본 전송 그 자체), 공식 API 전송(run_cmd.go — 이 파일과 무관).
// 위험: RSA 키 교환은 전방 비밀성이 없음 — 연결을 녹음한 쪽이 나중에 서버 개인키를 얻으면 내용(질의 문자열의 OpenDART 키 포함)을 풀 수 있음.
// 서버가 ECDHE 를 받으면 Go 가 그쪽을 먼저 고르므로, 옛 암호는 서버가 그것만 받을 때만 맺어짐.

import (
	"crypto/tls"
	"net/http"
)

// dartRSAKex 는 OpenDART 호스트에만 더하는 RSA 키 교환 암호임. 2026-12-09 실측이 200 을 받은 설정(tlsrsakex=1)이 켜는 넷 그대로 —
// 서버가 넷 가운데 무엇을 고르는지는 재지 않았으므로 줄이지 않음. 3DES · RC4 · CBC_SHA256 은 그 설정에서도 꺼져 있어 넣지 않음.
var dartRSAKex = []uint16{
	tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
	tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
	tls.TLS_RSA_WITH_AES_128_CBC_SHA,
	tls.TLS_RSA_WITH_AES_256_CBC_SHA,
}

// dartTLSConfig 는 OpenDART 호스트용 TLS 설정임: Go 가 안전하다고 치는 암호 전부 + dartRSAKex. 나머지 칸은 기본값(검증 켬 · 최소 1.2).
func dartTLSConfig() *tls.Config {
	ids := append([]uint16(nil), dartRSAKex...)
	for _, s := range tls.CipherSuites() {
		ids = append(ids, s.ID)
	}
	return &tls.Config{CipherSuites: ids}
}

// discHostTransport 는 OpenDART 호스트 요청만 dart 로, 나머지는 rest 로 보냄. 호스트는 글자 정확 일치임 — 포트가 붙거나 하위 도메인이면
// rest(기본 설정)로 가서 옛 암호가 켜지지 않음(공시 클라이언트는 포트 없는 고정 호스트만 부름, disclosure_http.go get).
type discHostTransport struct{ dart, rest http.RoundTripper }

func (t discHostTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == dartHost {
		return t.dart.RoundTrip(req)
	}
	return t.rest.RoundTrip(req)
}

// newDiscTransport 는 생산 공시 전송임(openDiscSessionD2 만 씀): OpenDART 는 기본 전송 사본 + dartTLSConfig, 나머지는 Go 기본 전송 그 자체.
func newDiscTransport() http.RoundTripper {
	d := http.DefaultTransport.(*http.Transport).Clone()
	d.TLSClientConfig = dartTLSConfig()
	return discHostTransport{dart: d, rest: http.DefaultTransport}
}
