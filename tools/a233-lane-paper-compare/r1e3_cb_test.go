package main

// r1e3_cb_test.go 는 8번 「가」 대조가 행 수가 아니라 서로 다른 접수번호 수임을 고정함(Manager 검토 지적 2026-12-15):
//   ⓐ 같은 원 공시가 목록 창마다 중복돼 와도(서버가 창 밖 행을 섞음) 상세가 전건이면 확인 완료 — 중복이 N 을 부풀려 정상 입력을 거부하지 않음.
//   ⓑ 상세에 같은 접수번호 행이 둘이고 다른 원 공시의 상세가 빠지면 판정 불가 — 중복 행이 빠진 결정을 가리지 않음.
//   ⓑ' 상세에 같은 접수번호 행이 둘이어도 원 공시 전건이 있으면 확인 완료(한 공시가 여러 행을 실어도 거부하지 않음).
// 기존 r1e2 시험(ⓐ~ⓗ)은 그대로 통과해야 함. 입력은 전부 지어낸 값(합성 복제 000100) · 메모리 전송뿐(실호출 0).

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestR1e3CBDistinctFilingIDs(t *testing.T) {
	small := "1,000"
	a, b := r1e2Row(laneBCBName, "20260520000001", ""), r1e2Row(laneBCBName, "20260610000001", "")
	// ⓐ 목록의 모든 창(3개월 이하 창 넷)이 같은 원 공시 a 를 실어 줌 — 창 밖 행이 섞인 응답. 상세는 a 하나.
	d := laneBDocs(t)
	d.docs["cvbd 00000100"] = laneBCvbd(t, "00000100", [2]string{"20260520000001", small})
	base := laneBResp(d)
	windows := 0
	resp := func(hp string, q url.Values) (int, []byte) {
		if strings.HasSuffix(hp, "/api/list.json") {
			windows++
			return http.StatusOK, r1e2Page(t, a)
		}
		return base(hp, q)
	}
	in := laneBDay(t, krDay, map[string][]dspec{"000100": laneBBase(300)}, "000100")
	if _, err := laneBAssemble(t, &in, &discMem{resp: resp}, 1000); err != nil {
		t.Fatal(err)
	}
	if windows < 2 {
		t.Fatalf("list answered %d windows, want ≥ 2 — the duplicate would not span windows", windows)
	}
	r1e2Confirmed(t, "a: the same original repeated across list windows, detail complete", laneBRec(t, in, "000100"))
	// ⓑ 원 공시 a · b, 상세는 a 행 둘(b 빠짐) → 판정 불가.
	r1e2Undecided(t, "b: two detail rows for one filing hide a missing decision", r1e2LaneB(t, [][5]string{a, b},
		[2]string{"20260520000001", small}, [2]string{"20260520000001", small}), r1e2Incomplete)
	// ⓑ' 원 공시 a · b, 상세는 a 행 둘 + b → 확인 완료.
	r1e2Confirmed(t, "b': two detail rows for one filing plus the other filing", r1e2LaneB(t, [][5]string{a, b},
		[2]string{"20260520000001", small}, [2]string{"20260520000001", small}, [2]string{"20260610000001", small}))
}
