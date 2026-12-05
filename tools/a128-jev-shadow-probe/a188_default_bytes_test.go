package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// a188: --ranking 을 더해도 기본 경로(순위 미지정)의 원장 판단 행과 입력 상태는 바이트까지 같아야 함 — a184 2판이
// 이 원장을 읽음. 고정 rig(시각·시드·mock 응답 고정)로 KR·US 한 회차씩 돌려 원장 줄과 state 파일을 모아,
// 편집 전 커밋(a188 base 13af6c2e2)에서 만든 골든(testdata/a188-default-cycle.golden)과 비교함. 벽시계로 재는
// 값(collect_seconds)만 지우고, state_rev 값은 상수 stateRev 를 가리키는 표지 {{stateRev}} 로 바꿔 비교함.
// 남는 의존: state 본문의 daily·market_context 블록과 그 해시(state_digest·state 파일 이름)는 features.go 가 정함 —
// features.go 가 state 모양을 바꾸는 change(예: a231)와 합칠 때는 그 병합 커밋에서 골든을 다시 만들어야 함
// (a188 의 기본 경로 불변은 a188 커밋에서 이미 이 골든으로 증명됨).
// 골든 갱신: A188_WRITE_GOLDEN=1 go test -run TestA188DefaultCycleBytesUnchanged ./tools/a128-jev-shadow-probe/
func TestA188DefaultCycleBytesUnchanged(t *testing.T) {
	var out bytes.Buffer
	for _, market := range []string{"KR", "US"} {
		rig := newTestRig(t)
		rig.official.setRanking(rankingRow{"AAA", "70000", "KRW"}, rankingRow{"BBB", "100", "USD"})
		if err := rig.probe.cycle(context.Background(), market, rig.session(), at(10, 0)); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(rig.dir, ledgerFileName))
		if err != nil {
			t.Fatal(err)
		}
		out.WriteString("## " + market + " ledger\n")
		for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
			out.Write(scrubWallClock(t, line))
			out.WriteByte('\n')
		}
		states, _ := filepath.Glob(filepath.Join(rig.dir, statesDirName, "*.json"))
		sort.Strings(states)
		for _, path := range states {
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			out.WriteString("## " + market + " state " + filepath.Base(path) + "\n")
			out.Write(bytes.TrimSpace(body))
			out.WriteByte('\n')
		}
		query := rig.official.query("/api/v1/rankings")
		out.WriteString("## " + market + " rankings query " + query + "\n")
	}
	// state_rev 값은 stateRev 상수를 따름 — 판본만 바뀌는 병합에서 골든을 다시 만들지 않게 표지로 바꿈.
	got := bytes.ReplaceAll(out.Bytes(), []byte(`"state_rev":"`+stateRev+`"`), []byte(`"state_rev":"{{stateRev}}"`))
	golden := filepath.Join("testdata", "a188-default-cycle.golden")
	if os.Getenv("A188_WRITE_GOLDEN") == "1" {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("기본 경로 출력이 편집 전 골든과 다름:\n--- got\n%s\n--- want\n%s", got, want)
	}
}

// scrubWallClock 은 벽시계로 재는 selection.collect_seconds 만 0 으로 바꾸고 나머지 바이트는 그대로 둠.
func scrubWallClock(t *testing.T, line []byte) []byte {
	t.Helper()
	var row map[string]json.RawMessage
	if err := json.Unmarshal(line, &row); err != nil {
		t.Fatal(err)
	}
	sel, ok := row["selection"]
	if !ok {
		return line
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(sel, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["collect_seconds"]; !ok {
		return line
	}
	return bytes.Replace(line, []byte(`"collect_seconds":`+string(fields["collect_seconds"])), []byte(`"collect_seconds":0`), 1)
}
