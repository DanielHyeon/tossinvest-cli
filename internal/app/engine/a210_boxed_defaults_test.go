package engine_test

// a210 gstack 리뷰 S1 — 부모 상자 쪽(TestMain 이 돌린 env)을 고정함.
// 표지 검증 시험은 자식 갈래만 봄. a210BoxedPaths 에서 데이터 경로 항목이 빠지면 부모는 그 env 를 빈 값으로 두고
// 기본 경로가 실제 HOME 으로 떨어지는데, 그때도 다른 시험은 전부 통과했음(리뷰어 재현). 그래서 기본 경로 해석
// 결과 자체가 상자 안이고 HOME 기본 자리가 아님을 직접 단언함.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/candidate"
	"github.com/JungHoonGhae/tossinvest-cli/internal/config"
	"github.com/JungHoonGhae/tossinvest-cli/internal/journal"
)

func TestA210DefaultPathsResolveInsideTheBox(t *testing.T) {
	box := os.Getenv(a210BoxMarker)
	if box == "" {
		t.Fatal("상자 표지가 없음 — TestMain 이 상자를 만들지 않았음")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	// 상자가 없을 때 기본 경로가 가는 HOME 아래 자리(Linux 기준) — 이 아래로 가면 실제 사용자 파일을 건드림.
	homeDefaults := []string{
		filepath.Join(home, ".local", "share"),
		filepath.Join(home, ".config"),
		filepath.Join(home, ".cache"),
	}

	dataDir, err := journal.DataDir()
	if err != nil {
		t.Fatalf("journal.DataDir: %v", err)
	}
	candidateDir, err := candidate.DataDir()
	if err != nil {
		t.Fatalf("candidate.DataDir: %v", err)
	}
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatalf("config.DefaultPaths: %v", err)
	}
	resolved := map[string]string{
		"journal.DataDir":                     dataDir,
		"candidate.DataDir":                   candidateDir,
		"config.DefaultPaths.ConfigDir":       paths.ConfigDir,
		"config.DefaultPaths.CacheDir":        paths.CacheDir,
		"config.DefaultPaths.TokenFile":       paths.TokenFile,
		"config.DefaultPaths.CredentialsFile": paths.CredentialsFile,
		"config.DefaultPaths.SessionFile":     paths.SessionFile,
	}
	for name, path := range resolved {
		if !a210Within(path, box) {
			t.Errorf("%s = %q 가 상자 %q 밖임", name, path, box)
		}
		for _, d := range homeDefaults {
			if a210Within(path, d) {
				t.Errorf("%s = %q 가 HOME 기본 자리 %q 아래임", name, path, d)
			}
		}
	}
}

// a210Within 은 path 가 dir 자신이거나 그 아래인지.
func a210Within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
