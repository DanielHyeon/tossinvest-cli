package main

// secrets.go 는 공시 출처 비밀 파일 읽기임(design D2).
// OpenDART 키: 권한 600 · 한 줄 · ASCII, 모양은 (a) 40자 영숫자 또는 (b) `이름=값`(값 40자 영숫자) 둘뿐 — (b) 는 값만 키로 씀.
// 표본 실행(2026-12-07 dart-00)에서 `이름=값` 줄 전체를 키로 보내 HTTP 200 + 오류 XML 을 받았음 → 그 밖 모양은 요청 전에 거절함.
// EDGAR 연락처: 권한 600 · 한 줄 · 인쇄 가능한 ASCII. User-Agent 로만 보냄.
// 오류 문구에는 경로 · 길이 · 글자 종류별 개수만 싣고 내용(키 · 이름 부분 · 연락처)은 싣지 않음. `.env` 는 읽지 않음.

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	dartKeyBare  = regexp.MustCompile(`^[A-Za-z0-9]{40}$`)
	dartKeyNamed = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=([A-Za-z0-9]{40})$`)
)

// readSecretLine 은 권한이 정확히 600 인 일반 파일에서 한 줄을 읽음. 끝 개행 하나만 허용(CR · 빈 줄 · 둘째 줄 거절).
func readSecretLine(path, what string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("a233: %s file %s: not readable", what, path)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("a233: %s file %s: not a regular file", what, path)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		return "", fmt.Errorf("a233: %s file %s: permission %04o, want 0600", what, path, perm)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("a233: %s file %s: not readable", what, path)
	}
	line := strings.TrimSuffix(string(b), "\n")
	if line == "" || strings.ContainsAny(line, "\r\n") {
		return "", fmt.Errorf("a233: %s file %s: want exactly one non-empty line (%s)", what, path, secretShape(line))
	}
	return line, nil
}

// secretShape 는 내용 대신 쓰는 모양 요약임 — 길이와 글자 종류별 개수.
func secretShape(s string) string {
	var letters, digits, other, nonASCII int
	for _, r := range s {
		switch {
		case r > 0x7e || r < 0x20:
			nonASCII++
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z':
			letters++
		case r >= '0' && r <= '9':
			digits++
		default:
			other++
		}
	}
	return fmt.Sprintf("length %d, letters %d, digits %d, other printable %d, non-printable-or-non-ASCII %d", len(s), letters, digits, other, nonASCII)
}

// readOpenDARTKey 는 OpenDART 키 파일에서 40자 키를 꺼냄. 두 모양 밖은 요청 전에 거절함.
func readOpenDARTKey(path string) (string, error) {
	line, err := readSecretLine(path, "opendart key")
	if err != nil {
		return "", err
	}
	if dartKeyBare.MatchString(line) {
		return line, nil
	}
	if m := dartKeyNamed.FindStringSubmatch(line); m != nil {
		return m[1], nil
	}
	return "", fmt.Errorf("a233: opendart key file %s: want 40 alphanumerics or NAME=<40 alphanumerics> (%s)", path, secretShape(line))
}

// readEDGARContact 는 EDGAR User-Agent 로 보낼 연락처 한 줄을 읽음. 인쇄 가능한 ASCII 가 아니면 거절함.
func readEDGARContact(path string) (string, error) {
	line, err := readSecretLine(path, "edgar contact")
	if err != nil {
		return "", err
	}
	for i := 0; i < len(line); i++ {
		if line[i] < 0x20 || line[i] > 0x7e {
			return "", fmt.Errorf("a233: edgar contact file %s: want printable ASCII only (%s)", path, secretShape(line))
		}
	}
	return line, nil
}
