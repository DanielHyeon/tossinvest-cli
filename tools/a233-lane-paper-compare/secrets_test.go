package main

// secrets_test.go 는 비밀 파일 계약(design D2, tasks 3.11 「키 파일 권한·연락처 ASCII 거부」)을 고정함.
// 실제 ~/.config/tossos-a233/* 는 읽지 않음 — 임시 디렉터리의 가짜 값만 씀.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 가짜 값(합성) — 실제 키 · 연락처가 아님.
const (
	fakeDartKey      = "Zq9AxW3vLm0Kp7Rt2Yb5Nc8Hd1Fg4Js6Ue0Io3Pa" // 40자 영숫자
	fakeDartKeyName  = "FAKE_DART_NAME"
	fakeEdgarContact = "Fake Tester fake.tester@example.invalid"
)

func writeSecretFile(t *testing.T, content string, perm os.FileMode) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, perm); err != nil { // umask 와 무관하게 권한을 정확히 맞춤
		t.Fatal(err)
	}
	return p
}

// 받는 모양 둘(40자 영숫자 · 이름=값)과 끝 개행 하나만 통과, 값만 키로 씀.
func TestSecretsDartKeyAcceptedShapes(t *testing.T) {
	for _, tc := range []struct{ name, content string }{
		{"bare", fakeDartKey},
		{"bare_newline", fakeDartKey + "\n"},
		{"name_value", fakeDartKeyName + "=" + fakeDartKey},
		{"name_value_newline", fakeDartKeyName + "=" + fakeDartKey + "\n"},
		{"underscore_name", "_k9=" + fakeDartKey},
	} {
		got, err := readOpenDARTKey(writeSecretFile(t, tc.content, 0o600))
		if err != nil || got != fakeDartKey {
			t.Errorf("%s: got len %d err %v, want the 40-char value", tc.name, len(got), err)
		}
	}
}

// 그 밖 모양은 요청 전에 거절하고, 오류 문구에는 길이 · 글자 종류 수만 — 내용 · 이름 부분은 0 번.
func TestSecretsDartKeyRejectedShapesLeakNothing(t *testing.T) {
	short, long := fakeDartKey[:39], fakeDartKey+"Q"
	for _, tc := range []struct{ name, content string }{
		{"empty", ""},
		{"newline_only", "\n"},
		{"short_39", short},
		{"long_41", long},
		{"value_39", fakeDartKeyName + "=" + short},
		{"value_41", fakeDartKeyName + "=" + long},
		{"name_starts_digit", "9" + fakeDartKeyName + "=" + fakeDartKey},
		{"empty_name", "=" + fakeDartKey},
		{"name_hyphen", "FAKE-NAME=" + fakeDartKey},
		{"two_equals", fakeDartKeyName + "=" + fakeDartKeyName + "=" + fakeDartKey},
		{"space_around", " " + fakeDartKey},
		{"quoted_value", fakeDartKeyName + "=\"" + fakeDartKey + "\""},
		{"crlf", fakeDartKey + "\r\n"},
		{"two_lines", fakeDartKey + "\n" + fakeDartKey + "\n"},
		{"two_newlines", fakeDartKey + "\n\n"},
		{"non_ascii", fakeDartKey[:39] + "é"},
	} {
		_, err := readOpenDARTKey(writeSecretFile(t, tc.content, 0o600))
		if err == nil {
			t.Errorf("%s: accepted, want rejection", tc.name)
			continue
		}
		msg := err.Error()
		for _, secret := range []string{fakeDartKey, short, fakeDartKeyName, "FAKE-NAME"} {
			if strings.Contains(msg, secret) {
				t.Errorf("%s: error leaks content: %s", tc.name, msg)
			}
		}
		if !strings.Contains(msg, "length") {
			t.Errorf("%s: error %q does not report the length", tc.name, msg)
		}
	}
}

// 권한은 정확히 600 — 더 넓은 것도 더 좁은 것도 거절(design D2 「600 이 아니면 실행 거부」), 디렉터리 · 없는 파일도 거절.
func TestSecretsPermissionAndFileKind(t *testing.T) {
	for _, perm := range []os.FileMode{0o644, 0o640, 0o400, 0o700, 0o604} {
		if _, err := readOpenDARTKey(writeSecretFile(t, fakeDartKey, perm)); err == nil {
			t.Errorf("opendart key perm %o accepted", perm)
		}
		if _, err := readEDGARContact(writeSecretFile(t, fakeEdgarContact, perm)); err == nil {
			t.Errorf("edgar contact perm %o accepted", perm)
		}
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o600); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700)
	if _, err := readOpenDARTKey(dir); err == nil || !strings.Contains(err.Error(), "not a regular file") { // 읽기 실패가 아니라 종류 검사로 거절
		t.Errorf("directory as key file: %v", err)
	}
	if _, err := readEDGARContact(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Error("absent contact file accepted")
	}
}

// 연락처는 한 줄 · 인쇄 가능한 ASCII 만. 오류 문구에 내용 0 번.
func TestSecretsEdgarContact(t *testing.T) {
	got, err := readEDGARContact(writeSecretFile(t, fakeEdgarContact+"\n", 0o600))
	if err != nil || got != fakeEdgarContact {
		t.Fatalf("contact = %q, %v", got, err)
	}
	for _, tc := range []struct{ name, content string }{
		{"empty", ""},
		{"non_ascii", "가짜 테스터 fake.tester@example.invalid"},
		{"tab", "Fake\tTester fake.tester@example.invalid"},
		{"two_lines", fakeEdgarContact + "\n" + fakeEdgarContact},
		{"crlf", fakeEdgarContact + "\r\n"},
	} {
		_, err := readEDGARContact(writeSecretFile(t, tc.content, 0o600))
		if err == nil {
			t.Errorf("%s: accepted", tc.name)
			continue
		}
		if strings.Contains(err.Error(), "fake.tester") || strings.Contains(err.Error(), "Tester") {
			t.Errorf("%s: error leaks content: %v", tc.name, err)
		}
	}
}
