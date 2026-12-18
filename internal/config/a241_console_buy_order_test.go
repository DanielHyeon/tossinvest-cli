package config

// a241 L3 — console.buy_order 읽기 시험. 값은 지어낸 것.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestA241ConsoleBuyOrderDefaultsClosed(t *testing.T) {
	missing := NewService(filepath.Join(t.TempDir(), "none.json"))
	if got, err := missing.LoadConsoleBuyOrder(); err != nil || got.Enabled || got.AllowedPeers != nil {
		t.Fatalf("파일 없음 = %+v %v", got, err)
	}
	for name, body := range map[string]string{
		"블록 없음":      `{"schema_version":5}`,
		"enabled 없음": `{"schema_version":5,"console":{"buy_order":{}}}`,
		"false":      `{"schema_version":5,"console":{"buy_order":{"enabled":false,"allowed_peers":[]}}}`,
	} {
		got, err := writeConfig(t, body).LoadConsoleBuyOrder()
		if err != nil || got.Enabled || len(got.AllowedPeers) != 0 {
			t.Errorf("%s = %+v %v, want 꺼짐 · 빈 목록", name, got, err)
		}
	}
	got, err := writeConfig(t, `{"schema_version":5,"console":{"buy_order":{"enabled":true,"allowed_peers":["100.64.0.9"]}}}`).LoadConsoleBuyOrder()
	if err != nil || !got.Enabled || strings.Join(got.AllowedPeers, ",") != "100.64.0.9" {
		t.Fatalf("켜짐 = %+v %v", got, err)
	}
	for name, body := range map[string]string{
		"깨진 JSON":    `{"console":`,
		"글자 enabled": `{"console":{"buy_order":{"enabled":"true"}}}`,
		"peer 글자":    `{"console":{"buy_order":{"allowed_peers":"100.64.0.9"}}}`,
	} {
		if _, err := writeConfig(t, body).LoadConsoleBuyOrder(); err == nil {
			t.Errorf("%s: 오류가 아님", name)
		}
	}
}

func TestA241ConsoleBlockDoesNotDisturbTheRestOfTheFile(t *testing.T) {
	svc := writeConfig(t, `{"schema_version":5,"trading":{"place":true},"console":{"buy_order":{"enabled":true}}}`)
	cfg, err := svc.Load(context.Background())
	if err != nil || !cfg.Trading.Place {
		t.Fatalf("console 블록이 있는 파일의 Load = %+v %v", cfg.Trading, err)
	}
}

func TestA241ThePublishedSchemaDeclaresTheConsoleBuyOrderBlockClosed(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "schemas", "config.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	consoleBlock := doc["properties"].(map[string]any)["console"].(map[string]any)
	buy := consoleBlock["properties"].(map[string]any)["buy_order"].(map[string]any)
	props := buy["properties"].(map[string]any)
	enabled := props["enabled"].(map[string]any)
	peers := props["allowed_peers"].(map[string]any)
	if consoleBlock["additionalProperties"] != false || buy["additionalProperties"] != false ||
		enabled["type"] != "boolean" || enabled["default"] != false || peers["type"] != "array" || len(peers["default"].([]any)) != 0 {
		t.Fatalf("schema console.buy_order = %+v", buy)
	}
}
