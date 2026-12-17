package main

// r1i8_report_write_test.go 는 report 명령의 리포트 쓰기 실패가 실패로 끝남을 고정함(사람 회신 2026-12-17 Q6 → 1번, 시험 전용).
// 쓰기 실패는 정적 검사가 아니라 실제로 만들어서 잼 — 읽기 전용으로 연 파일(파일 시스템 쪽 실패)과 중간에 끊기는 writer(감싼 writer).
// 진입점은 cli(...) — rc 와 stderr 까지 재야 하므로 reportCommand 직접 호출로는 모자람.
// 문서화된 실패 동작(rc 1 · stderr 한 줄)은 일반 파일 목적지에 한함 — stdout 이 닫힌 파이프면 Go 런타임이 SIGPIPE 로 프로세스를 끝내
// rc 1 · 오류 한 줄이 나오지 않고, 그 길은 이 시험이 재지 않음(사람 회신 2026-12-17 21:58). 이 시험도 일반 파일 목적지만 잼.
// 「cut writer」 하위 시험은 목적지가 아니라 오류가 그대로 전달됨 · 실패 뒤 다시 쓰지 않음을 잼.
// 조건 2 는 낱말이 아니라 경로로 단언함 — stderr 한 줄이 「write <경로>: 」 로 시작하고 그 경로가 실제 목적지(이 시험에서는 넘긴 파일)와 같음.
// 실제 stdout 이면 /dev/stdout 이 찍힘.

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// r1i8CutWriter 는 처음 limit 바이트만 받고 그 뒤 지어낸 오류를 돌려주는 writer 임. Write 호출 수를 셈(실패 뒤 다시 쓰는지 보려고).
type r1i8CutWriter struct {
	limit int
	got   []byte
	calls int
}

func (w *r1i8CutWriter) Write(p []byte) (int, error) {
	w.calls++
	room := w.limit - len(w.got)
	if room < 0 {
		room = 0
	}
	if len(p) <= room {
		w.got = append(w.got, p...)
		return len(p), nil
	}
	w.got = append(w.got, p[:room]...)
	return room, errors.New("지어낸 쓰기 실패")
}

func TestR1iReportWriteFailureIsFailure(t *testing.T) {
	root := realState(t)
	asOf := krWorld(t, dspec{"1050", "1060", "990", "1050", "1000"}).sc.days[301]
	args := []string{"report", "--state", root, "--as-of", asOf}
	clean, err := Report(root, asOf)
	if err != nil {
		t.Fatal(err)
	}
	const k = 7 // 지어낸 수 — 리포트 길이보다 작아야 「중간에 끊김」 이 됨
	if len(clean) <= k {
		t.Fatalf("깨끗한 리포트가 %d 바이트 — 끊는 자리 %d 보다 길어야 함", len(clean), k)
	}

	t.Run("read-only file", func(t *testing.T) {
		// 읽기 전용 기술자에 쓰기 — chmod 는 root 에서 안 통하므로 쓰지 않음(os.Open 은 O_RDONLY 라 root 도 쓰기 실패).
		path := filepath.Join(t.TempDir(), "report.txt")
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var errb bytes.Buffer
		rc := cli(args, f, &errb)
		if rc != 1 {
			t.Errorf("rc %d, want 1 (stderr %q)", rc, errb.String())
		}
		// 무엇이 실패했는지(쓰기 · 대상 파일)는 운영체제 오류 글자로 남음 — 뒤의 errno 글자는 플랫폼 것이라 시작 글자와 「한 줄」 만 단언.
		e := errb.String()
		if strings.Count(e, "\n") != 1 || !strings.HasSuffix(e, "\n") || !strings.HasPrefix(e, "a233-lane-paper-compare: write "+path+": ") {
			t.Errorf("stderr %q, want one line starting %q", e, "a233-lane-paper-compare: write "+path+": ")
		}
		if fi, err := os.Stat(path); err != nil {
			t.Error(err)
		} else if fi.Size() != 0 {
			t.Errorf("리포트 파일 크기 %d, want 0(한 바이트도 안 남아야 함)", fi.Size())
		}
	})

	t.Run("cut writer", func(t *testing.T) {
		w := &r1i8CutWriter{limit: k}
		var errb bytes.Buffer
		rc := cli(args, w, &errb)
		if rc != 1 {
			t.Errorf("rc %d, want 1", rc)
		}
		// 글자 그대로 한 줄 — 성공 문구 · 「리포트 썼다」 류의 다른 줄이 있으면 틀림.
		if e := errb.String(); e != "a233-lane-paper-compare: 지어낸 쓰기 실패\n" {
			t.Errorf("stderr %q", e)
		}
		if len(w.got) > k || !strings.HasPrefix(clean, string(w.got)) {
			t.Errorf("writer 가 받은 %q 가 깨끗한 리포트의 앞 %d 바이트 안이 아님", w.got, k)
		}
		if w.calls != 1 {
			t.Errorf("Write 호출 %d번, want 1(실패 뒤 다시 쓰면 안 됨)", w.calls)
		}
	})

	t.Run("positive control", func(t *testing.T) {
		// 같은 상태 · 같은 인자에 정상 writer — 실패가 writer 에서만 옴을 보임(픽스처가 눈멀지 않음).
		var out, errb bytes.Buffer
		if rc := cli(args, &out, &errb); rc != 0 || errb.String() != "" || out.String() != clean {
			t.Errorf("rc %d stderr %q (출력이 깨끗한 리포트와 같음: %v)", rc, errb.String(), out.String() == clean)
		}
	})
}
