package main

// cache_rescore_test.go 는 캐시 재채점 하네스임(tasks 5.2 — 사람 요청 2026-12-23 「캐시 재채점으로 10종목→15종목 추정을 실측」).
// 실호출이 남긴 공시 캐시(그날의 EDGAR 원문)를 지금 코드로 다시 채점해, 그 신호 단계가 기록한 옛 채점과 종목별로 견줌.
// 외부 호출 0 · 읽기만: 캐시 전용 세션(openCacheOnlySession — 요청이 나갈 자리가 없고 파일을 쓰지 않음)으로 엶.
// 환경변수 셋이 다 있을 때만 돎(없으면 건너뜀 — 여느 시험 실행은 사람 폴더를 읽지 않음):
//
//	A233_RESCORE_STATE=<상태 폴더 루트> A233_RESCORE_CACHE=<공시 캐시 폴더> A233_RESCORE_DAY=<신호 단계 날짜> \
//	  go test ./tools/a233-lane-paper-compare/ -run TestCacheRescoreUS -count=1 -v
//
// 찍는 것은 종목 · 사유 · 개념 이름 · 일수 · 건수뿐임(가격 · 재무 값 · 점수는 찍지 않음).

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCacheRescoreUS(t *testing.T) {
	root, cache, day := os.Getenv("A233_RESCORE_STATE"), os.Getenv("A233_RESCORE_CACHE"), os.Getenv("A233_RESCORE_DAY")
	if root == "" || cache == "" || day == "" {
		t.Skip("A233_RESCORE_STATE · A233_RESCORE_CACHE · A233_RESCORE_DAY 가 없음 — 캐시 재채점은 사람이 켤 때만 돎")
	}
	raw, err := os.ReadFile(filepath.Join(root, "days", string(MarketUS), day, stageSignals, "inputs.json"))
	if err != nil {
		t.Fatalf("신호 단계 입력을 못 읽음: %v", errRescoreNoPath(err))
	}
	var in StageInput
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	ds, err := openCacheOnlySession(MarketUS, cache, func() time.Time { return time.Time{} })
	if err != nil {
		t.Fatal("공시 캐시 폴더를 못 엶")
	}
	ctx := context.Background()
	ciks, err := ds.edgarTickers(ctx, day)
	if err != nil {
		t.Fatalf("티커 표 캐시: %v", err)
	}
	dps := func(r LaneAScore) string {
		s := "근거 " + r.DPSBasis
		for _, m := range r.Missing {
			if strings.HasPrefix(m, "dps_") {
				s += " 결측 " + m
			}
		}
		if r.Score != nil {
			for _, it := range r.Score.Items {
				if it.Item == 6 { // 배당수익률은 항목 6 — 항목 5 는 언제나 NOT_EVALUATED(score.go)
					s += fmt.Sprintf(" 항목6 %s %s %v", it.Status, it.Reason, it.Values)
				}
			}
		}
		return s
	}
	bare := func(r LaneAScore) string { // 근거 기록(새 필드)과 실적 구간 까닭(다른 조립 단계가 붙임)을 뺀 기록 바이트
		r.InputNotes, r.USEarnings = nil, ""
		b, _ := json.Marshal(r)
		return string(b)
	}
	var oldOK, newOK, same, dpsDiff, noOriginal int
	for _, old := range in.LaneAScores {
		price, ok := laneAClose(in.Day, old.Symbol)
		if !ok {
			t.Errorf("%s: 그날 종가가 입력에 없음", old.Symbol)
			continue
		}
		now, _, _, err := laneAScoreUS(ctx, ds, ciks, old.Symbol, day, price)
		if err != nil {
			t.Errorf("%s: %v", old.Symbol, err)
			continue
		}
		if len(old.Missing) == 0 {
			oldOK++
		}
		if len(now.Missing) == 0 {
			newOK++
		}
		verdict := "바뀜"
		if bare(old) == bare(now) {
			verdict, same = "같음", same+1
		}
		if slices.ContainsFunc(now.Missing, func(m string) bool { return strings.HasSuffix(m, "_"+discReasonBackfill) }) {
			verdict, noOriginal = "원문이 캐시에 없음(재채점 불가)", noOriginal+1
		}
		if dps(old) != dps(now) && !strings.HasPrefix(verdict, "원문") {
			dpsDiff++
			verdict += " · 배당 결과 바뀜"
		}
		var items, notes []string
		if now.Score != nil {
			for _, it := range now.Score.Items {
				if it.Status == "missing" {
					items = append(items, fmt.Sprintf("항목%d %s(%s)", it.Item, it.Reason, strings.Join(it.Missing, " · ")))
				}
			}
		}
		for _, n := range now.InputNotes {
			s := n.Period + " " + n.Field
			if n.Basis != "" {
				s += " = " + n.Basis
			}
			if n.Days != 0 {
				s += fmt.Sprintf(" 기간 %d일", n.Days)
			}
			if n.Detail != "" {
				s += " 세부 " + n.Detail
			}
			notes = append(notes, strings.TrimSpace(s))
		}
		t.Logf("%s | 최신 %s | 옛 결측 %s | 새 결측 %s | 새 결측 항목 %s | %s | 근거 기록 %s", old.Symbol, now.Latest,
			rescoreList(old.Missing), rescoreList(now.Missing), rescoreList(items), verdict, rescoreList(notes))
	}
	t.Logf("US %s 재채점 %d종목: 결측 없음 옛 %d → 새 %d · 기록이 그대로인 종목 %d · 원문이 캐시에 없는 종목 %d · 배당 결과가 바뀐 종목 %d",
		day, len(in.LaneAScores), oldOK, newOK, same, noOriginal, dpsDiff)
}

func rescoreList(s []string) string {
	if len(s) == 0 {
		return "없음"
	}
	return strings.Join(s, "; ")
}

// errRescoreNoPath 는 파일 오류에서 경로를 뺀 문구임(사람 폴더 경로를 출력에 싣지 않음).
func errRescoreNoPath(err error) string {
	if pe, ok := err.(*os.PathError); ok {
		return pe.Op + ": " + pe.Err.Error()
	}
	return "읽기 실패"
}
