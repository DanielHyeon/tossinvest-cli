// a227 하네스 진입점.
//
//	answers -dir <모듈루트> [-tags t] -out <디렉터리>   정답 엣지 · 함수 범위 · 구현 · 요약을 씀
//	sample  -funcs <funcs.jsonl> -seed 20261205 -out <sample.json>   design D4 표본(지정 12 + 시드 무작위 28)
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: harness answers|sample …")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "answers":
		fs := flag.NewFlagSet("answers", flag.ExitOnError)
		dir := fs.String("dir", ".", "module root")
		tags := fs.String("tags", "", "build tags")
		out := fs.String("out", "", "output dir")
		_ = fs.Parse(os.Args[2:])
		if err := runAnswers(*dir, *tags, *out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "sample":
		fs := flag.NewFlagSet("sample", flag.ExitOnError)
		funcs := fs.String("funcs", "", "funcs.jsonl (구성 A)")
		seed := fs.Int64("seed", 20261205, "seed")
		out := fs.String("out", "", "sample.json")
		_ = fs.Parse(os.Args[2:])
		if err := runSample(*funcs, *seed, *out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown subcommand")
		os.Exit(2)
	}
}

func readModulePath(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(l, "module ")), nil
		}
	}
	return "", fmt.Errorf("no module line")
}

func writeJSONL[T any](path string, rows []T) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	for _, r := range rows {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return f.Close()
}

func runAnswers(dir, tags, out string) error {
	mp, err := readModulePath(dir)
	if err != nil {
		return err
	}
	modulePrefix = mp
	res, err := Build(dir, tags)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := writeJSONL(filepath.Join(out, "edges.jsonl"), res.Edges); err != nil {
		return err
	}
	if err := writeJSONL(filepath.Join(out, "funcs.jsonl"), res.Funcs); err != nil {
		return err
	}
	if err := writeJSONL(filepath.Join(out, "impls.jsonl"), res.Impls); err != nil {
		return err
	}
	counts := map[string]int{}
	for _, e := range res.Edges {
		counts[e.Kind]++
	}
	summary := map[string]any{
		"module": mp, "tags": tags, "edge_counts": counts, "funcs": len(res.Funcs), "impls": len(res.Impls),
		"checked": len(res.Checked), "failed": res.Failed, "failed_files": len(res.FailedFiles),
		"out_of_config_files": len(res.OutOfConfig), "list_errors": res.ListErrors, "go_list_stderr": ListStderr,
		"universe_dropped_count": len(res.UniverseDropped), "universe_dropped": res.UniverseDropped, // gstack v3 P3-2(impls 만 영향)
	}
	b, _ := json.MarshalIndent(summary, "", " ")
	if err := os.WriteFile(filepath.Join(out, "summary.json"), b, 0o644); err != nil {
		return err
	}
	b, _ = json.MarshalIndent(map[string]any{"checked": res.Checked, "failed_files": res.FailedFiles, "out_of_config": res.OutOfConfig}, "", " ")
	return os.WriteFile(filepath.Join(out, "packages.json"), b, 0o644)
}

// 표본 모집단(design D4 (나) · V7): High-risk 8 패키지의 비시험 FuncDecl, 구성 (A) 파일만. 지정 12 는 뺌.
var highRiskDirs = []string{"internal/app/engine/", "internal/execgw/", "internal/journal/", "internal/exitpolicy/", "internal/riskcalc/", "internal/protection/", "internal/reconcile/", "internal/auth/"}

// 지정 12(design D4 (가)). 키 = "<pkg>.<Recv>.<Name>".
var designated = []string{
	"internal/app/engine.ExitObserver.ObserveOnce",
	"internal/app/engine.ExitObserver.submit",
	"internal/app/engine.ExitObserver.applyFloor",
	"internal/app/engine.ExitObserver.endExitOrderCycle",
	"internal/app/engine.ExitObserver.runExternalBuyStage",
	"internal/app/engine.ExitObserver.capAtSellable",
	"internal/app/engine.ExitObserver.recordGivebackMarks",
	"internal/app/engine.ExitObserver.noteExitOrder",
	"internal/app/engine.ExitObserver.writeExitOrder",
	"internal/execgw.Issuer.IssueReduction",
	"internal/journal.Journal.recordExitJudgementTx",
	"internal/app/engine.Context.ExitObserver",
}

type SampleRow struct {
	Key   string `json:"key"`
	File  string `json:"file"`
	Start int    `json:"start"`
	Group string `json:"group"` // designated | random
}

func inHighRisk(file string) bool {
	for _, d := range highRiskDirs {
		if strings.HasPrefix(file, d) && !strings.Contains(strings.TrimPrefix(file, d), "/") {
			return true
		}
	}
	return false
}

// Sample 은 모집단에서 지정 12 를 찾고 나머지에서 seed 로 n 개를 뽑음(결정적: 키 정렬 → rand.Shuffle).
func Sample(funcs []Func, modPrefix string, seed int64, n int) ([]SampleRow, error) {
	byKey := map[string]Func{}
	for _, f := range funcs {
		if f.Test || f.Init || !inHighRisk(f.File) {
			continue
		}
		if _, dup := byKey[f.Key]; !dup {
			byKey[f.Key] = f
		}
	}
	var rows []SampleRow
	des := map[string]bool{}
	for _, d := range designated {
		k := modPrefix + "/" + d
		f, ok := byKey[k]
		if !ok {
			return nil, fmt.Errorf("designated function missing: %s", k)
		}
		des[k] = true
		rows = append(rows, SampleRow{Key: k, File: f.File, Start: f.Start, Group: "designated"})
	}
	var pop []string
	for k := range byKey {
		if !des[k] {
			pop = append(pop, k)
		}
	}
	sort.Strings(pop)
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(pop), func(i, j int) { pop[i], pop[j] = pop[j], pop[i] })
	for _, k := range pop[:n] {
		f := byKey[k]
		rows = append(rows, SampleRow{Key: k, File: f.File, Start: f.Start, Group: "random"})
	}
	return rows, nil
}

func runSample(funcsPath string, seed int64, out string) error {
	b, err := os.ReadFile(funcsPath)
	if err != nil {
		return err
	}
	var funcs []Func
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var f Func
		if err := json.Unmarshal([]byte(l), &f); err != nil {
			return err
		}
		funcs = append(funcs, f)
	}
	mp := ""
	for _, f := range funcs {
		if i := strings.Index(f.Key, "/internal/"); i > 0 {
			mp = f.Key[:i]
			break
		}
	}
	rows, err := Sample(funcs, mp, seed, 28)
	if err != nil {
		return err
	}
	pop := 0
	seen := map[string]bool{}
	for _, f := range funcs {
		if !f.Test && !f.Init && inHighRisk(f.File) && !seen[f.Key] {
			seen[f.Key] = true
			pop++
		}
	}
	bb, _ := json.MarshalIndent(map[string]any{"seed": seed, "population_including_designated": pop, "rows": rows}, "", " ")
	return os.WriteFile(out, bb, 0o644)
}
