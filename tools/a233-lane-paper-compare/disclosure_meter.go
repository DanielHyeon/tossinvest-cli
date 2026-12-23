package main

// disclosure_meter.go 는 공시(OpenDART · EDGAR) 전송 계측임(design D10 168 「확인 2」) — 응답 상태 코드별 수와 전송 오류 수를 셈.
// 왜: 「공시 HTTP 시도 N」 한 줄로는 404 · 429 · 5xx 를 가르지 못하고, 상태 폴더의 출처 기록에는 받은 문서만 남음.
// 공식 API 쪽 계측(run_meter.go)과 같은 관례: 판정 입력이 아니라 run 의 stdout 한 줄(성공)과 오류 문구(실패)에만 싣고 상태 폴더에는 쓰지 않음.
// 숫자만 실음(주소 · 질의 · 헤더 원문 · 본문 없음 — OpenDART 키가 질의에 있음).

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// discMeter 는 공시 전송(discTap)이 보낸 요청의 결과를 셈. 불변식: 코드별 합 + 전송 오류 = 그 세션의 공시 HTTP 시도 수(discGroup.calls).
type discMeter struct {
	codes map[int]int // 응답 상태 코드별 수
	errs  int         // 전송 오류(응답 없음) 수
}

// note 는 보낸 요청 하나의 결과를 셈. err 가 nil 이 아니면 응답이 없는 것임(RoundTripper 계약).
func (m *discMeter) note(resp *http.Response, err error) {
	if err != nil {
		m.errs++
		return
	}
	if m.codes == nil {
		m.codes = map[int]int{}
	}
	m.codes[resp.StatusCode]++
}

// String 은 계측 한 줄임. 상태 코드는 오름차순, 응답이 하나도 없으면 「응답 0」.
func (m *discMeter) String() string {
	var b strings.Builder
	b.WriteString("응답")
	for _, c := range slices.Sorted(maps.Keys(m.codes)) {
		fmt.Fprintf(&b, " %d×%d", c, m.codes[c])
	}
	if len(m.codes) == 0 {
		b.WriteString(" 0")
	}
	fmt.Fprintf(&b, " · 전송 오류 %d", m.errs)
	return b.String()
}
