package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// r1eLiabReason 은 9번 미채점 사유 글자임 — 상수가 아니라 글자로 적어 값 바꿈 변이를 잡음.
const r1eLiabReason = "total_liabilities_negative"

// TestR1eLiabNegativeUnscored 는 외부 리뷰 둘째 라운드 9번(사람 회신 2026-12-15)을 고정함:
// 부채총계가 음수면 항목 4 는 0점 채점이 아니라 미채점(점수 칸 없음 · 사유) — 깨진 재무로 비율이 음수가 되어 만점(2)이 붙던 길을 없앰.
// 부채총계 0 은 지금 그대로 채점(비율 0 → 2점). 다른 항목 점수는 바뀌지 않음.
func TestR1eLiabNegativeUnscored(t *testing.T) {
	base, err := ScoreEvaluate(scoreBase())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, liab string
		unscored   bool
		ratio      string
	}{
		{"liabilities -1", "-1", true, ""},
		{"liabilities -1/2", "-0.5", true, ""}, // -1 보다 큰 음수 — 「< -1」 경계 변이도 잡음
		{"liabilities 0", "0", false, "0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := scoreBase()
			valEdit(t, in.Reports, 2025, ValKindFY, func(r *ValReport) { r.TotalLiabilities = valS(c.liab) })
			r, err := ScoreEvaluate(in)
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Items) != 6 {
				t.Fatalf("items = %d", len(r.Items))
			}
			it := r.Items[3]
			if c.unscored {
				if it.Item != 4 || it.Status != ScoreStatusMissing || it.Points != nil || it.Reason != r1eLiabReason || it.Missing != nil || it.Values != nil {
					t.Fatalf("item 4 = %+v, want missing with reason %q and no points", it, r1eLiabReason)
				}
				if r.Subtotal != nil || r.SubtotalStatus != ScoreStatusMissing {
					t.Fatalf("subtotal %v status %q, want nil/missing", r.Subtotal, r.SubtotalStatus)
				}
			} else if it.Status != ScoreStatusScored || scorePoints(it) != 2 || it.Values["debt_ratio"] != c.ratio || r.SubtotalStatus != ScoreStatusScored {
				t.Fatalf("item 4 = %+v subtotal %q, want scored 2 with debt_ratio %q", it, r.SubtotalStatus, c.ratio)
			}
			for _, i := range []int{0, 1, 2, 4, 5} {
				if scorePoints(r.Items[i]) != scorePoints(base.Items[i]) || r.Items[i].Status != base.Items[i].Status {
					t.Errorf("item %d changed: %+v, base %+v", r.Items[i].Item, r.Items[i], base.Items[i])
				}
			}
		})
	}
}

// r1eNegLiabDocs 는 공시 문서 중 재무제표(fnltt) 본문마다 부채총계 행의 당기 금액을 "-1" 로 바꿈(합성 — 행이 정확히 하나여야 함).
func r1eNegLiabDocs(t *testing.T, d dartDocs) dartDocs {
	t.Helper()
	n := 0
	for k, v := range d.docs {
		if !strings.HasPrefix(k, "fnltt ") {
			continue
		}
		var doc map[string]any
		if err := json.Unmarshal(v, &doc); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		rows, _ := doc["list"].([]any)
		hit := 0
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok && m["account_nm"] == "부채총계" {
				m["thstrm_amount"] = "-1"
				hit++
			}
		}
		if hit != 1 {
			t.Fatalf("%s: liabilities rows %d, want 1", k, hit)
		}
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		d.docs[k] = b
		n++
	}
	if n == 0 {
		t.Fatal("no fnltt documents edited")
	}
	return d
}

// TestR1eLiabNegativeAssembly 는 공시 조립을 거친 기록에서 9번이 보이는지 고정함: 조립 기록(LaneAScore)의 항목 4 가 미채점 · 사유로 실리고,
// 후보의 Item4 는 비며(채점된 항목만 옮김), 신호 판정은 기존 미채점 규칙대로 input_missing. 대조군(원 본문)은 항목 4 가 채점되고 input_missing 이 아님.
func TestR1eLiabNegativeAssembly(t *testing.T) {
	in, _, cand := samsungKR(t, samsungDocs(t), 40)
	var sig CandidateSignal
	if cand.Item4 == nil || laneACheck(ctxFor(t, in.Day), cand, &sig) == "input_missing" {
		t.Fatalf("control: item4 %v, want scored and not input_missing", cand.Item4)
	}
	in, s, cand := samsungKR(t, r1eNegLiabDocs(t, samsungDocs(t)), 40)
	if s.Score == nil || len(s.Score.Items) != 6 {
		t.Fatalf("score missing or items != 6")
	}
	if it := s.Score.Items[3]; it.Item != 4 || it.Status != ScoreStatusMissing || it.Points != nil || it.Reason != r1eLiabReason {
		t.Fatalf("recorded item 4: status %q points %d reason %q, want missing %q", it.Status, scorePoints(it), it.Reason, r1eLiabReason) // 값은 싣지 않음(실측 표본 수치)
	}
	if s.Score.SubtotalStatus != ScoreStatusMissing || cand.Item4 != nil {
		t.Fatalf("subtotal status %q item4 %v, want missing and nil", s.Score.SubtotalStatus, cand.Item4)
	}
	sig = CandidateSignal{}
	if why := laneACheck(ctxFor(t, in.Day), cand, &sig); why != "input_missing" || sig.Total != nil {
		t.Fatalf("reason %q total %v, want input_missing and no total", why, sig.Total)
	}
}
