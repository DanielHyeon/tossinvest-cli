package config

// a218 design D6 · 시험 20 — 추적 하한 토글(engine.exit_trailing_floor)은 기본 꺼짐, 키 없음 · 명시 false 는 꺼짐, automation_gate 없는
// 파일에서도 읽힘, 콘솔의 공통 정책 저장(exit_policy 값 범위 교체)이 이 키를 바꾸지 않음, 꺼져 있으면 config show 바이트 무변.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JungHoonGhae/tossinvest-cli/internal/exitpolicy"
)

func TestA218TheTrailingFloorToggleDefaultsOff(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"no engine block", `{"schema_version": 5}`, false},
		{"no key", `{"schema_version": 5, "engine": {"automation_gate": {"enabled": false}}}`, false},
		{"explicit false", `{"schema_version": 5, "engine": {"exit_trailing_floor": false, "automation_gate": {}}}`, false},
		{"explicit true", `{"schema_version": 5, "engine": {"exit_trailing_floor": true, "automation_gate": {}}}`, true},
		{"true without automation_gate", `{"schema_version": 5, "engine": {"exit_trailing_floor": true}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := writeConfig(t, tc.body).Load(context.Background())
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Engine.ExitTrailingFloor != tc.want {
				t.Fatalf("ExitTrailingFloor = %v, want %v", cfg.Engine.ExitTrailingFloor, tc.want)
			}
		})
	}
	if DefaultFile().Engine.ExitTrailingFloor {
		t.Fatal("a new config must never turn the trailing floor on — a human flips it (§0.7)")
	}
}

func TestA218SavingTheCommonExitPolicyKeepsTheToggle(t *testing.T) {
	svc := writeConfig(t, `{"schema_version": 5, "engine": {"exit_trailing_floor": true,
		"exit_policy": {"common_policy": "COMMON_LADDER_BALANCED"}, "automation_gate": {"enabled": false}}}`)
	if err := svc.SaveEngineExitPolicy(ExitPolicy{CommonPolicy: exitpolicy.CommonLadderHybrid50}); err != nil {
		t.Fatalf("SaveEngineExitPolicy: %v", err)
	}
	cfg, err := svc.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Engine.ExitTrailingFloor || cfg.Engine.ExitPolicy.CommonPolicy != exitpolicy.CommonLadderHybrid50 {
		t.Fatalf("after the console save: toggle=%v policy=%s", cfg.Engine.ExitTrailingFloor, cfg.Engine.ExitPolicy.CommonPolicy)
	}
}

func TestA218AnOffToggleLeavesConfigShowByteIdentical(t *testing.T) {
	status, err := writeConfig(t, `{"schema_version": 5}`).Status(context.Background())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	got, err := json.Marshal(status.Engine)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != a163EngineStatusGolden {
		t.Fatalf("config show engine block moved with the toggle off:\n got: %s\nwant: %s", got, a163EngineStatusGolden)
	}
}

func TestA218ThePublishedSchemaDeclaresTheToggleOffByDefault(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "schemas", "config.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	engineProps := doc["properties"].(map[string]any)["engine"].(map[string]any)["properties"].(map[string]any)
	prop, ok := engineProps["exit_trailing_floor"].(map[string]any)
	if !ok {
		t.Fatal("the published schema does not declare engine.exit_trailing_floor")
	}
	if prop["type"] != "boolean" || prop["default"] != false || !strings.Contains(prop["description"].(string), "Defaults off") {
		t.Fatalf("schema entry = %+v, want a boolean defaulting off", prop)
	}
}
