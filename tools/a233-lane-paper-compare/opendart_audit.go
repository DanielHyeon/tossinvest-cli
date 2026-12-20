package main

// opendart_audit.go 는 OpenDART 「회계감사인의 명칭 및 감사의견」(accnutAdtorNmNdAdtOpinion, 개발가이드 apiId 2020009)의
// 조회 · 해석 · 당기 감사의견 세 갈래 판정(비적정 · 통과 · 확인 불가)임(design D10 67 · 73, S1 · S3 로트).
// 근거 모양은 표본 dart-13~15 · 18~21(2026-12-07)뿐임. 「한정」 부정문 처리 · 「원문 문장」 은 D10 74(S4 로트), 부정 규칙은 D10 76(S5 로트)으로 바뀜.
// W3c-A(D10 85 — S6 질문 넷 승인)가 더한 것: 앞붙이 「(별도)한정」 비적정 · 「아님」 은 용어 바로 뒤일 때만 · 「한정」 바로 뒤 닫는 괄호 · 낫표 하나는 절 경계 아님(W3c-A2 가 「(限定)」 하나로 좁힘) · 「표명할 수 없」 확인 불가.
// W3c-A2(D10 86)가 좁힌 것: 절 경계에서 넘기는 닫는 괄호는 「한정」 바로 뒤 묶음의 내용이 정확히 「限定」 일 때뿐(「한정(개별)」 · 「「한정」」 은 넘기지 않음).
// W3c-A3(D10 86 의 귀결 — Manager 판단)이 바꾼 것: 「(限定)」 은 경계에서 넘기지 않고 정규화(dartAuditStrip)에서 걷어냄 — 판정(「한정(限定)…」) = 판정(「한정…」).
// 그래서 괄호 · 낫표를 절 경계에서 빼는 동작은 이 파일에 없음.
// W3c-A4(사람 결정 D10 88 — 「한정」 부정 판정 규칙 다섯 줄)가 바꾼 것: 닫는 낫표 「」」 는 절 경계 아님 · 뒤 창은 「한」 부터 절 끝까지 · 「강조사항 없음/아님/아니…」 선삭제 ·
// 이중 부정은 부정 아님 · 뒤 부정어에 「아님」 · 앞 표지 「(연결)한정」 규칙 삭제 · 「한정의견」 꼴은 유지하되 용어 바로 뒤 「없음 · 해당없음」 도 미발동(D10 89, 사람 회신 2026-12-09 03:50).
// W3c-A5(사람 결정 D10 90 「2,3도 권장대로」)가 바꾼 것: 용어 꼴 예외에 「없습니다 · 해당사항없음 · 표명하지않 · 내지않」 과 목적격 조사 「을 · 를」(「한정」 쪽만) ·
// 예외 자리에서 이중 부정이 이어지면 예외 아님 · 이중 부정에 「아니할수없」 · 용어 바로 뒤 창 길이를 목록에서 유도(dartAuditTermWindow).
// W3c-A5b(Manager A5b — A5 의 「발동 → 미발동」 중 이중 부정을 A4 판정으로 되돌림): 꼬리 검사는 새 예외 넷에만(옛 셋은 A4 그대로) · 동사 꼴 둘은 뒤 절 끝까지 부정어가 더 있으면 예외 아님.
// W3c-A5c(Manager A5c — 부정어 목록을 늘리는 방식은 끝나지 않아 방향을 뒤집음): 새 예외 넷은 끝 꼴 하나 뒤에 서술어가 끝날 때만 예외(A5b 꼬리 검사 · 부정어 훑기를 대체).
// W3c-A6(사람 결정 D10 93 · 94 · 95)이 바꾼 것: 대시 셋(- – —) · 쌍점(:)은 절 경계 · 「한정」 이 든 절이 그 구분자로 끝나고 바로 뒤 절이 부정 어휘(dartAuditDelimDenials)로
// 시작해 낱말 경계(글 끝 · 줄바꿈 · 글자 아님 · 원문 공백 — dartAuditStrip 의 sp)에서 끝나면 그 「한정」 은 미발동(dartAuditDelimDenied). 「적정」 쪽 판정은 그대로.
// S6 로트(D10 80 · D10 83 의 1)가 더한 것: 부정은 같은 절 안만 · 「한정감사의견」 꼴 · NFKC + 서식 문자 삭제 · 「적정」 부정은 확인 불가 · 「한정(별도)」 · 「한정(연결)」 은 비적정.
// 판정 편입은 W3c-A(D10 84 사람 회신 3): 레인 B 조립이 사업보고서 감사의견을 읽어 논리 손절 ③ LS1(비적정 → 보유 정리 · 확인 불가 → 미정)에 넘김(assemble_laneb.go · logicstop.go).
// W3c-A 가 이 파일에 더한 것: 당기 표지 「(당기)」 를 NFKC 뒤 찾음(전각 「（당기）」) · 확인 불가에도 「원문 문장」 을 남김(dartAuditUnknownSentence).
// W3c-A7(사람 결정 D10 99)이 바꾼 것: 당기 행 중 빈 칸(의견 없음 + 감사인 빈 값/「-」)은 판정에서 뺌(전부 빈 칸이면 확인 불가) ·
// 당기 표지는 공백을 지운 기간 이름의 「(당기)」 또는 「(당)기」. 낱말 · 문장 규칙은 그대로.
// W3c-A8(사람 결정 D10 100 · 101)이 바꾼 것: 「(당)기」 는 라벨 끝에 있을 때만 당기 · 당기 행이 여러 기수 묶음이면 가장 큰 기수 묶음만 판정(dartAuditLatest) ·
// 최신 묶음이 전부 빈 칸이면 audit_latest_period_blank · 기수를 못 읽으면 audit_period_unreadable. 낱말 · 문장 규칙은 그대로.
// 원문 값은 그대로 보존함(의견 문자열을 다른 값으로 바꾸지 않음). 오류 문구에는 필드 이름 · 행 번호만 실음.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// DartAuditRow 는 감사의견 응답 한 행의 원문 값임. 표본에서 본 모양:
//   - Period(bsns_year)는 연도 숫자가 아니라 「제57기 \n(당기)」 · 「제51기(당기)」 · 「제58기 반기\n(당기)」 같은 기수 이름
//   - 사업보고서는 당기 · 전기 · 전전기 행이 오고, 삼성은 같은 내용 행이 기간마다 둘(두 행을 가르는 필드 없음)
//   - 반기보고서 당기 행에는 adt_opinion 키 자체가 없음 → Opinion nil(빈 값과 구분)
type DartAuditRow struct {
	Period   string  `json:"period"`            // bsns_year 원문
	Auditor  string  `json:"auditor"`           // adtor
	Opinion  *string `json:"opinion,omitempty"` // adt_opinion 원문, 키가 없으면 nil
	Special  string  `json:"special"`           // adt_reprt_spcmnt_matter(가이드: 2019-12-08 까지 쓰던 항목)
	Emphasis string  `json:"emphasis"`          // emphs_matter
	KeyAudit string  `json:"key_audit"`         // core_adt_matter
}

// DartAudit 은 보고서 하나의 감사의견 행 전체임. 행이 없으면 FilingID · SettlementDate 는 빈 값.
type DartAudit struct {
	FilingID       string         `json:"filing_id"`       // rcept_no(모든 행이 같아야 함)
	SettlementDate string         `json:"settlement_date"` // stlm_dt(모든 행이 같아야 함 — 표본에서 전기 행도 보고서 결산일)
	Rows           []DartAuditRow `json:"rows"`
}

// parseDartAudit 은 감사의견 응답 하나를 풂. 행은 모두 요청한 회사여야 하고 접수번호 · 결산일이 서로 같아야 하며,
// 결산일 연도는 요청 사업연도와 같아야 함(표본 셋 모두 그 모양 — 사업보고서 YYYY-12-31, 반기 YYYY-06-30).
// 빈 list 는 오류가 아니라 행 0(판정에서 확인 불가).
func parseDartAudit(body []byte, corp string, year int) (DartAudit, error) {
	if _, err := dartSeRows(body, corp, "audit"); err != nil {
		return DartAudit{}, err
	}
	var d struct {
		List []struct {
			RceptNo  string  `json:"rcept_no"`
			StlmDt   string  `json:"stlm_dt"`
			BsnsYear string  `json:"bsns_year"`
			Adtor    string  `json:"adtor"`
			Opinion  *string `json:"adt_opinion"`
			Special  string  `json:"adt_reprt_spcmnt_matter"`
			Emphs    string  `json:"emphs_matter"`
			Core     string  `json:"core_adt_matter"`
		} `json:"list"`
	}
	if json.Unmarshal(body, &d) != nil {
		return DartAudit{}, errors.New("audit: json shape")
	}
	var out DartAudit
	for i, r := range d.List {
		if i == 0 {
			out.FilingID, out.SettlementDate = r.RceptNo, r.StlmDt
		}
		// 결산일이 행마다 같아야 함 — 다른 보고서 행이 섞인 응답에서 고르지 않음
		if r.StlmDt != out.SettlementDate {
			return DartAudit{}, fmt.Errorf("audit: row %d stlm_dt differs", i)
		}
		if !strings.HasPrefix(r.StlmDt, strconv.Itoa(year)+"-") {
			return DartAudit{}, fmt.Errorf("audit: row %d stlm_dt year differs from request", i)
		}
		out.Rows = append(out.Rows, DartAuditRow{Period: r.BsnsYear, Auditor: r.Adtor, Opinion: r.Opinion,
			Special: r.Special, Emphasis: r.Emphs, KeyAudit: r.Core})
	}
	return out, nil
}

// 당기 감사의견 확인 불가 사유.
const (
	dartAuditRowsAbsent     = "audit_rows_absent"          // 응답에 행이 없음
	dartAuditCurrentAbsent  = "audit_current_row_absent"   // dartAuditIsCurrent 가 당기로 보는 행(「(당기)」 포함 · 「(당)기」 로 끝남)이 없음
	dartAuditOpinionAbsent  = "audit_opinion_absent"       // 당기 행의 adt_opinion 키가 없거나 공백뿐 · 빈 값(반기 표본)
	dartAuditOpinionUnknown = "audit_opinion_unrecognized" // 당기 의견에 비적정 낱말도 「적정」도 없음 · 또는 「적정」 이 같은 절 안에서 부정됨(D10 80)
	// 아래 둘은 W3c-A8(D10 101 결정 3 — 이름 승인, 바꾸려면 마이그레이션 목록). 리포트는 audit_ 접두로 감사 코드를 가름(report_w3cc.go).
	dartAuditLatestBlank      = "audit_latest_period_blank" // 기수 묶음이 둘 이상인데 가장 큰 묶음의 당기 행이 전부 빈 칸(D10 100 ⑷ · 101 결정 2)
	dartAuditPeriodUnreadable = "audit_period_unreadable"   // 당기 라벨이 서로 다른데 기수를 못 읽는 라벨이 있음(D10 100 ⑸ · 101)
)

// dartAuditCurrentMark 는 당기 행 표지임(표본 세 응답의 당기 행 모두 이 글자를 담고, 전기 · 전전기 행은 담지 않음).
// 기간 이름은 NFKC · 공백 제거 뒤 이 글자를 찾음(dartAuditIsCurrent · dartAuditSquash) — 전각 괄호 「（당기）」 가 당기 행 없음 → 확인 불가로 새지 않게 함(W3c-A).
// 둘째 표지 dartAuditCurrentMarkSplit 「(당)기」 와 함께 봄(D10 99 ②).
const dartAuditCurrentMark = "(당기)"

// dartAuditCurrentMarkSplit 은 둘째 당기 표지임 — 실제 표기 「제N(당)기」 · 「제 N (당) 기」 꼴(사람 결정 D10 99 ②, W3c-D 사전 측정 15 회사).
// 「(당분기)」 · 「(당반기)」 · 「(제N기, 당기)」 처럼 괄호가 다른 꼴은 넣지 않음(D10 99 — 확인 불가 그대로).
const dartAuditCurrentMarkSplit = "(당)기"

// dartAuditSquash 는 NFKC 뒤 유니코드 공백(띄어쓰기 · 줄바꿈 · 탭 — unicode.IsSpace, dartAuditStrip 이 쓰는 공백 판정과 같음)을 모두 지운 글자열임.
// 기간 이름 표지와 감사인 칸 「-」 를 띄어쓰기와 무관하게 보려고 씀(D10 99). 서식 문자 · 「(限定)」 걷기 같은 의견 쪽 정규화는 하지 않음.
func dartAuditSquash(s string) string {
	return strings.Join(strings.Fields(norm.NFKC.String(s)), "")
}

// dartAuditIsCurrent 는 기간 이름이 당기 행인지 봄 — 공백을 지운 글자열(dartAuditSquash)에 「(당기)」 포함 또는 「(당)기」 로 끝남.
// 옛 규칙(W3c-A)은 괄호 안 띄어쓰기를 규칙 밖으로 두었으나 D10 99 ② 로 바뀜 — 실제 「(당   기)」 · 「(당)기」 표기 15 회사가 당기 행 없음 → 확인 불가로 샜음.
// 「(당)기」 는 끝일 때만(D10 100 ⑵ — 실제 12행은 전부 끝, 바뀌는 실제 행 0). 「(당기)」 는 뒤에 「(주1)」 · 연도가 붙은 실제 표기가 있어 들어 있음 그대로.
// 「맨 앞 행이 당기」 같은 자리 규칙은 쓰지 않음(당기가 맨 뒤인 반례 1 회사 — 틀리면 옛 의견을 지금 의견으로 읽음).
func dartAuditIsCurrent(period string) bool {
	s := dartAuditSquash(period)
	return strings.Contains(s, dartAuditCurrentMark) || strings.HasSuffix(s, dartAuditCurrentMarkSplit)
}

// dartAuditPeriod 는 당기 라벨 하나에서 읽은 기수 키임(D10 100 ⑴ — 문자열이 아니라 정수로 비교함: 「제9기」 < 「제10기」).
type dartAuditPeriod struct {
	year bool   // 기 번호가 없어 4자리 연도로 읽음 — 기 번호 꼴과 섞이면 크기 비교 불가(D10 101)
	n    int    // 기 번호 또는 연도
	sub  string // 분기 · 반기 표지(「1분기」 · 「반기」 — 없으면 빈 값). 같은 기 번호에 표지가 다르면 어느 쪽이 최신인지 근거 없음
}

// dartAuditPeriodKey 는 기간 이름 하나(원문 — 안에서 dartAuditSquash 함)의 기수 키를 읽음. ok 거짓이면 기수를 못 읽음.
// 기 번호 = 「기」 또는 「(당)기」 바로 앞의 숫자열 — 서로 다른 값이 정확히 하나여야 함. 기 번호가 없으면 연도 = 앞뒤가 숫자가 아닌
// 19 · 20 으로 시작하는 4자리 숫자열 — 서로 다른 값이 정확히 하나여야 함(D10 101 「「기」 앞 숫자를 정수로, 없으면 4자리 연도」).
// Manager 측정 하네스가 실제 자료의 「당기 라벨이 한 종류인데 기수를 못 읽는 회사」 를 셀 때 이 함수를 직접 부름(D10 101 결정 1 의 계수).
func dartAuditPeriodKey(period string) (dartAuditPeriod, bool) {
	s := dartAuditSquash(period)
	var terms, years []int
	var k dartAuditPeriod
	digit := func(c byte) bool { return '0' <= c && c <= '9' }
	for i := 0; i < len(s); {
		if !digit(s[i]) {
			i++
			continue
		}
		j := i
		for j < len(s) && digit(s[j]) {
			j++
		}
		// 숫자열은 앞뒤가 숫자가 아닌 통째 — 「20251231」 · 「120250」 안의 「2025」 는 연도가 아님
		n, err := strconv.Atoi(s[i:j])
		if err != nil {
			return dartAuditPeriod{}, false // 정수 범위를 넘는 숫자열 — 크기를 못 읽음
		}
		switch rest := s[j:]; {
		case strings.HasPrefix(rest, "기") || strings.HasPrefix(rest, dartAuditCurrentMarkSplit):
			terms = append(terms, n)
		case strings.HasPrefix(rest, "분기"):
			k.sub += strconv.Itoa(n) + "분기"
		case j-i == 4 && (s[i:i+2] == "19" || s[i:i+2] == "20"):
			years = append(years, n)
		}
		i = j
	}
	if strings.Contains(s, "반기") {
		k.sub += "반기"
	}
	terms, years = slices.Compact(slices.Sorted(slices.Values(terms))), slices.Compact(slices.Sorted(slices.Values(years)))
	switch {
	case len(terms) == 1:
		k.n = terms[0]
	case len(terms) == 0 && len(years) == 1:
		k.year, k.n = true, years[0]
	default:
		return dartAuditPeriod{}, false // 기 번호가 둘 이상 · 기 번호 없이 연도가 0개 또는 둘 이상
	}
	return k, true
}

// dartAuditLatest 는 당기 행(dartAuditIsCurrent) 중 가장 큰 기수 묶음의 행만 문서 순서대로 고름(D10 100 ⑶). groups 는 기수 묶음 수.
// 가장 큰 묶음만인 까닭: 실제 41 회사는 전기 칸에도 「당기」 가 한 칸 밀려 적혀 있어, 당기 표지 행을 전부 읽으면 지난해 비적정을 지금 의견으로 읽음.
// 당기 라벨(공백 지운 글자열)이 모두 같은 글이면 기수를 읽지 않고 한 묶음(D10 101 결정 1) — 묶음이 하나임은 기수 없이도 알고,
// 「제××기(당기)」 처럼 숫자 없는 실제 라벨이 그 덕에 지금 판정을 지킴. 그때 고른 행은 편집 전과 같음(판정 바이트 동일).
// ok 거짓 = 라벨이 서로 다른데 기수를 못 읽는 라벨이 있음 · 기 번호 꼴과 연도 꼴이 섞임 · 같은 기수에 분기 · 반기 표지가 다름(D10 100 ⑸ —
// 조용히 한쪽을 골라 읽지 않음) · 서로 다른 기수 사이가 건너뜀(이웃 차 > 1, D10 102).
func dartAuditLatest(rows []DartAuditRow) (latest []DartAuditRow, groups int, ok bool) {
	var labels []string
	for _, r := range rows {
		if dartAuditIsCurrent(r.Period) {
			latest = append(latest, r)
			labels = append(labels, dartAuditSquash(r.Period))
		}
	}
	if len(latest) == 0 {
		return nil, 0, true
	}
	if !slices.ContainsFunc(labels, func(l string) bool { return l != labels[0] }) {
		return latest, 1, true
	}
	keys := make([]dartAuditPeriod, len(latest))
	for i, r := range latest {
		k, ok := dartAuditPeriodKey(r.Period)
		if !ok {
			return nil, 0, false
		}
		keys[i] = k
	}
	subs := map[int]string{} // 기수 → 분기 · 반기 표지
	top := keys[0].n
	for _, k := range keys {
		if s, seen := subs[k.n]; k.year != keys[0].year || seen && s != k.sub {
			return nil, 0, false
		}
		subs[k.n] = k.sub
		top = max(top, k.n)
	}
	// 서로 다른 기수를 크기순으로 놓아 이웃 차가 1 보다 크면 못 읽음(D10 102) — 오타 난 큰 기수가 진짜 비적정을 옛 묶음으로 밀어 통과시키는 것을 막음
	ns := slices.Sorted(maps.Keys(subs))
	for i := 1; i < len(ns); i++ {
		if ns[i]-ns[i-1] > 1 {
			return nil, 0, false
		}
	}
	var out []DartAuditRow
	for i, r := range latest {
		if keys[i].n == top {
			out = append(out, r)
		}
	}
	return out, len(subs), true
}

// dartAuditBlankAuditor 는 감사인 칸이 비었는지 봄 — 공백을 지운 뒤(dartAuditSquash) 빈 값이거나 「-」 한 글자(전각 「－」 는 NFKC 로 「-」).
// 다른 대시(「–」 · 「—」) · 「해당사항없음」 · 「해당없음」 · 「없음」 은 문서가 이름 대지 않았으므로 빈 칸 아님(D10 99 「넣지 않는 것」).
func dartAuditBlankAuditor(auditor string) bool {
	s := dartAuditSquash(auditor)
	return s == "" || s == "-"
}

// dartAuditNonCleanWords 는 비적정 낱말임(사람 결정 D10 73 「부적정·비적정·한정·의견거절」). 공백을 지운 의견 표기에서 부분 문자열로 찾음 —
// 표본 표기가 「의견거절」 · 「(별도)의견거절\n\n우리는 …」(긴 감사보고서 문단) · 「한정의견」처럼 제각각이라 정확 일치로는 샘(D10 73).
// 「부적정」 · 「비적정」 안에도 「적정」이 들어 있으므로 이 낱말을 「적정」보다 먼저 봄.
// 낱말이 둘 이상 들어 있으면 이 목록 순서의 앞 낱말을 기록함(판정은 어느 쪽이든 비적정 — 기록 낱말만 정함).
var dartAuditNonCleanWords = []string{"부적정", "비적정", dartAuditQualifiedWord, "의견거절"}

// dartAuditCleanWord 는 통과 낱말임 — 비적정 낱말이 없을 때만 봄(표본 표기 「적정」 · 「적정의견」).
const dartAuditCleanWord = "적정"

// 「한정」 부정문 처리(사람 결정 D10 74 — 「…에 한정되지 않습니다」 같은 적정 문단이 비적정으로 잡히지 않게, 규칙은 D10 76 으로 바뀜).
// 부정 문맥은 「한정」 에만 봄(「부적정 · 비적정 · 의견거절」 은 있으면 그대로 비적정).
const dartAuditQualifiedWord = "한정"

// 창마다 보는 부정 낱말은 따로임(사람 결정 D10 76). 앞 창은 「면제」 만 — D10 74 처럼 앞 창에서도 「아니 · 없 · 않」 을 보면
// 「적정의견이 아니라 한정의견」 · 「틀림없이 한정의견」 의 진짜 한정이 지워져 통과로 샜음. 뒤 창은 「아니 · 없 · 않」 만(「…에 한정되지 않습니다」 류).
// 낱말을 늘리거나 옮기는 것은 사람 결정임(「아닙니다」 의 「아닙」 은 없음 → 비적정, 매수 차단 쪽).
// 뒤 창에 「아님」 을 더함(D10 88 — 참조 구현 NEG_CLAUSE 「아니 · 아님 · 아니다 · 없 · 않」, 「아니다」 는 「아니」 에 들어 있음).
var (
	dartAuditNegationBefore = []string{"면제"}
	dartAuditNegationAfter  = []string{"아니", "아님", "없", "않"}
)

// dartAuditDoubleNegation 은 이중 부정 꼴임 — 뒤 창(선삭제 뒤)에 하나라도 있으면 「한정」 을 지우지 않음(표명했다는 뜻이라 부정 아님, D10 88 규칙 5).
// 「아니할수없」 은 W3c-A5 가 더함(D10 90 ③ — 「적정의견. 감사범위를 한정하지 아니할 수 없었습니다」 가 통과로 샜음). 용어 꼴 예외는 W3c-A5c 부터 이 목록을 안 씀(끝 꼴 규칙이 대신함).
var dartAuditDoubleNegation = []string{"않을수없", "않으면안", "아니할수없"}

// dartAuditEmphasisNegation 은 「강조사항」 + 부정 어간임 — 뒤 창에서 부정어 · 이중 부정을 세기 전에 지움(D10 88 규칙 3 「「강조사항 없음/아님/아니…」 선삭제」).
// 「강조사항 없음」 은 감사의견을 부정하지 않는 고정 문구라, 남겨 두면 「한정 - 강조사항 없음」 의 「없」 이 「한정」 을 지움. 공백은 이미 지웠으므로 어간까지만 지움
// (참조 구현은 「없\S*」 로 낱말 끝까지 지움 — 꼬리 「음 · 습니다」 에는 부정어가 없어 같음, 붙여 쓴 「강조사항없지않음」 은 갈릴 수 있음). 순서는 참조 정규식의 갈래 순서.
var dartAuditEmphasisNegation = []string{"강조사항없", "강조사항아님", "강조사항아니"}

// dartAuditQualifiedTerms 는 판정 용어 꼴 표지임 — 공백 · 서식 문자를 지운 표기에서 「한정」 바로 뒤가 이 중 하나면 앞 「면제」 · 뒤 창 부정어 · 이중 부정으로 지우지 않고
// 용어 바로 뒤(조사 하나 건너뜀)만 봄(D10 76 「한정의견」, D10 80 「한정감사의견」 — 「한정감사의견을 표명하지 않을 수 없었습니다」 의 이중 부정이 진짜 한정을 지워 통과로 샜음).
// W3c-A4 도 유지함(D10 89 「용어 꼴 규칙은 유지하되, 바로 뒤에 「없음/아님/해당 없음」이 붙은 경우만 예외로 둬라」 — dartAuditQualifiedDenials). W3c-A5 가 예외 넷 · 조사 「을 · 를」 · 예외 뒤 이중 부정 꼬리 검사를 더했고(D10 90), W3c-A5c 가 꼬리 검사를 끝 꼴 규칙으로 바꿈(Manager A5c — dartAuditTermDenied). 다른 꼴을 더하는 것은 사람 결정.
var dartAuditQualifiedTerms = []string{"의견", "감사의견"}

// 「아님」 은 용어 바로 뒤일 때만 그 용어를 지움(D10 85 의 2 — dartAuditDeniedAfter, 「적정」 쪽은 이 낱말 하나). 「한정」 쪽은 「아님」 이 예외 목록
// dartAuditQualifiedDenials 의 하나이고(D10 83 의 1 · 89 · 90), 「…하지 않을(아니할) 수 없」 류 이중 부정은 목록이 아니라 끝 꼴 규칙(dartAuditTermDenied — 예외 뒤 글자가 이어지면 발동)이 지킴.
// 「아닙니다 · 아니다」 는 못 지움 → 비적정으로 남음(매수 차단 · 보유 정리 쪽).
const dartAuditTermDenial = "아님"

// dartAuditQualifiedDenials 는 「한정의견」 · 「한정감사의견」 꼴을 지우는 용어 바로 뒤 낱말임(D10 89 — 「아님」 에 「없음」 · 「해당없음」 을 더함, 「한정」 쪽에만).
// W3c-A5 가 사람이 준 넷(D10 90 ② — 「없습니다」 · 「해당사항 없음」 · 「표명하지 않」 · 「내지 않」, 공백 지운 꼴)을 더함. 이웃 꼴(「없다」 · 「해당사항없습니다」 · 「표명하지아니」 · 「없지않음」)은
// 예외가 아님(넣는 것은 사람 결정). 「적정」 쪽은 「아님」 그대로(dartAuditDeniedAfter — 「적정의견 없음」 의 판정은 안 바뀜).
// 용어 꼴 판정은 선삭제(dartAuditEmphasisNegation) 전 글자열을 봄 — 「한정의견 강조사항 없음」 의 「없음」 이 용어 바로 뒤로 붙지 않음(발동).
var dartAuditQualifiedDenials = []string{dartAuditTermDenial, "없음", "해당없음", "없습니다", "해당사항없음", "표명하지않", "내지않"}

// dartAuditA4Denials 는 A4 까지의 예외 셋임 — 이 셋은 맞기만 하면 예외(끝 꼴 규칙을 안 탐, A4 와 같은 판정 — Manager A5b · A5c:
// 「적정의견. 한정의견 없음\n않으면 안 되는」 처럼 A4 에서 미발동이던 줄을 새로 발동시키지 않음).
var dartAuditA4Denials = []string{dartAuditTermDenial, "없음", "해당없음"}

// dartAuditVerbDenials 는 동사 꼴 예외임 — 끝 꼴이 동사 어미(dartAuditVerbEnds)라 명사 꼴(없습니다 · 해당사항없음)과 따로 둠.
var dartAuditVerbDenials = []string{"표명하지않", "내지않"}

// dartAuditVerbEnds 는 동사 꼴 예외 뒤에 와서 서술어를 닫는 끝 꼴임(Manager A5c) — 「…않았습니다」 · 「…않음」 · 「…않는다」 는 닫히고,
// 「…않을 수 없었습니다」 · 「…않은 것은 아님」 · 「…않았으며 …」 는 글자가 이어져 닫히지 않음(발동). 명사 꼴의 끝 꼴은 빈 글자열 하나.
var dartAuditVerbEnds = []string{"", "음", "았음", "았습니다", "습니다", "는다", "았다"}

// dartAuditTermParticles 는 용어와 「아님」 사이에 올 수 있는 조사임(「적정의견이 아님」 · 「한정 의견이 아님」 의 「이」). 문서 예시는 「이」 뿐이고,
// 「가 · 은 · 는 · 도」 는 「적정의견은 아님」 이 통과로 새지 않게 더함(보고 — Manager 결정 필요). 조사는 하나만 건너뜀.
var dartAuditTermParticles = []string{"이", "가", "은", "는", "도"}

// dartAuditQualifiedParticles 는 「한정」 쪽 조사임 — 목적격 「을 · 를」 을 더함(W3c-A5 E2: 「한정의견을 표명하지 않았습니다」 의 「을」 · 「한정의견(별도)를 …」 의 「를」).
// 조사와 예외를 짝짓지 않음 — 「한정의견을 없음」 같은 비문도 미발동(안 팔 쪽, D10 89 「안 팔아야 할 것을 파는 것」 이 가장 싫음). 「적정」 쪽 조사는 그대로.
var dartAuditQualifiedParticles = append(slices.Clone(dartAuditTermParticles), "을", "를")

// dartAuditQualifiedScopes 는 연결 · 별도 표지임 — 「한정」 바로 뒤(「한정(별도)」 · D10 80)에 붙으면 부정 문맥과 무관하게 비적정(「적정(연결), 한정(별도) - 강조사항 없음」 류).
// 바로 앞(「(별도)한정」 · D10 85 의 1) 규칙은 W3c-A4 가 지움(D10 88 되묻는 줄 ① — 「(연결) 한정(限定)되지 않습니다」 미발동, 그 규칙이 지키던 「(별도)한정 - 강조사항 없음」 은 선삭제가 지킴 — W3c-A6 부터는 대시가 절 경계라 뒤 창이 대시에서 끝나고 「강조사항」 은 부정 어휘가 아니라 발동, 선삭제는 구분자 없는 꼴을 지킴).
// 전각 괄호는 NFKC 가 반각으로 바꿔 같이 잡힘.
var dartAuditQualifiedScopes = []string{"(별도)", "(연결)"}

// dartAuditCleanNegation 은 「적정」 을 부정하는 낱말임 — 「적정」 의 「적」 부터 12자 안에 있으면 그 의견은 확인 불가(D10 80 「「적정」 뒤 12자 안의 「아니·아님·거절」은 확인 불가로」).
// 「아님」 은 D10 85 의 2 로 이 창에서 빠지고 용어 바로 뒤일 때만 봄(dartAuditDeniedAfter — 「적정의견 - 강조사항 아님」 통과). 「표명할수없」 은 D10 85 의 4(「적정의견을 표명할 수 없음」 확인 불가 —
// 「표명하지 않을 수 없었습니다」 이중 부정은 이 글자가 없어 통과). 이 창은 절 경계에서 끊지 않음 — 「적정」 쪽에서 경계로 끊으면 통과가 늘어 fail-closed 와 반대임(S6 리뷰).
// 「없 · 않」 은 넣지 않음(「적정의견 강조사항 없음」 이 확인 불가가 되지 않게 — D10 80 시험 5).
var dartAuditCleanNegation = []string{"아니", "거절", "표명할수없"}

// dartAuditNegationWindow 는 창 길이(rune)임 — 앞 창은 「정」 까지 12자(「한정」 포함, D10 76 의 Manager 셈법), 절 경계에서 끊음.
// 뒤 창은 W3c-A4 부터 「한」 부터 절 끝까지(D10 88 규칙 4 — 12자 상한 없음, dartAuditAfterWindow).
// 「적정」 부정 창도 같은 셈법(「적」 부터 12자)이되 절 경계로 끊지 않음(dartAuditCleanNegation).
const dartAuditNegationWindow = 12

// dartAuditSentenceMax 는 「원문 문장」 상한(rune)임 — 문단형 표기는 수천 자라 리포트에 통째로 싣지 않음(D10 74).
const dartAuditSentenceMax = 200

// dartAuditSentenceStops 는 문장 경계 글자임 — 부정 창도 「원문 문장」 도 이 경계를 넘지 않음.
// D10 74 는 마침표만 적었으나 줄바꿈 · 전각 마침표(「。」 「．」)도 문장 경계라 같이 봄 — 창을 좁히는 쪽(비적정 · 매수 차단 쪽)이고,
// 넣지 않으면 「(연결)적정의견\n특기사항 없음\n(별도)한정의견」 의 앞 줄 「없」 이 다음 줄 머리말 「한정」 을 지워 통과로 샜음(S4 리뷰, D10 74 규칙).
// D10 76 뒤로는 앞 줄 끝 「면제」 · 다음 줄 「없음 · 않음」 이 다른 줄의 「한정」 을 지우는 꼴을 막음.
// 「｡」(반각 고리점 U+FF61)는 D10 80 이 더함 — 판정 쪽은 NFKC 가 「。」 으로 바꾸지만 「원문 문장」 은 원문에서 자르므로 원문 글자로도 둠.
const dartAuditSentenceStops = ".。．｡" + dartAuditLineBreaks

// dartAuditLineBreaks 는 줄 경계 글자임(유니코드 줄 구분 전부 — 「\n」 만 보면 U+2028 등에서 창이 다시 줄을 넘음, S4 리뷰).
const dartAuditLineBreaks = "\n\r\v\f\u0085\u2028\u2029"

// dartAuditClauseStop 은 절 경계 글자인지 봄 — 문장 경계(마침표 · 「。」 · 「．」 · 「｡」 · 줄 구분)와 닫는 괄호(유니코드 Pe 범주: ) ] } 』 】 〕 〉 》 등)(D10 80).
// 닫는 낫표 「」」 하나는 경계가 아님(D10 88 규칙 1 「닫는 낫표 `」` 는 경계가 아니다」 — 「「한정」되지 않습니다」 미발동). 나머지 닫는 글자는 그대로 경계(문서가 이름 댄 것만 뺌).
// 대시 셋 · 쌍점(dartAuditClauseDelims)은 W3c-A6 부터 경계(D10 93 의 3 「대시(— – -)와 쌍점(:)은 절 경계다」 — D10 80 의 하이픈 비경계를 바꿈).
// 쉼표 · 느낌표 · 그 밖 문장부호는 경계가 아님(D10 93 의 2 「쉼표는 절 경계가 아니다」 · 5 「사례 1건 전에는 넣지 않는다」). 닫는 괄호 · 구분자는 판정 창만 끊고 「원문 문장」 은 끊지 않음(문장 단위 기록 유지).
// 「한정(限定)」 의 묶음은 경계 판정 전에 dartAuditDropGloss 가 걷어냄(W3c-A3).
func dartAuditClauseStop(r rune) bool {
	return strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r) && r != '」' || strings.ContainsRune(dartAuditClauseDelims, r)
}

// dartAuditClauseDelims 는 절 경계인 구분자임 — 사람이 이름 댄 넷만(D10 93 · 94: `-` `–` `—` `:`). 전각 「－ ：」 · 소형 「﹣ ﹕ ﹘」 는 NFKC 가 이 글자로 바꿔 같이 잡힘.
// 유니코드 대시 범주 전체 · 빼기 기호 「−」 · 물결 · 빗금은 넣지 않음(문서가 이름 댄 것만 — 넓히는 것은 사람 결정).
const dartAuditClauseDelims = "-–—:"

// dartAuditDelimDenials 는 구분자 뒤 부정 어휘임(공백 지운 꼴 열하나 — 사람 목록 열셋 「없음 · 없습니다 · 아님 · 아닙니다 · 않음 · 않습니다 · 아니오 · 아니요 ·
// 해당 없음 · 해당없음 · 해당사항 없음 · 해당사항없음 · 미해당」(D10 95)에서 「해당 없음 = 해당없음」 · 「해당사항 없음 = 해당사항없음」 이 겹침).
// 「한정」 이 든 절이 구분자로 끝나고 바로 뒤 절이 이 중 하나로 시작해 낱말 경계에서 끝나면 그 「한정」 은 미발동(D10 94 「예외는 구분자로 자른 다음 절이 부정 어휘로 시작할 때」).
// 넣지 않는 것: 「사항 없음 · 특기사항 없음 · 강조사항 없음 · 강조사항 아님」(D10 94 · 95 — 「한정」 이 감사의견 라벨이고 뒷절이 특기사항 필드라 발동).
// 목록을 고치는 규칙(사람 D10 95 원문): 「늘린다: 지금 통과인 문장이 새 규칙에서 발동하는 꼴(안 팔 것을 파는 방향)이 나올 때만.」 ·
// 「줄인다: 지금 발동인 문장이 미발동으로 내려가는 꼴이 실제 한정의견일 때.」 · 「목록에 낱말을 하나 더할 때마다 시험 두 줄(그 낱말이 예외로 먹히는 줄, 낱말 경계가 없어 안 먹히는 줄)을 같이 넣는다.」
var dartAuditDelimDenials = []string{"없음", "없습니다", "아님", "아닙니다", "않음", "않습니다", "아니오", "아니요", "해당없음", "해당사항없음", "미해당"}

// dartAuditDelimDenied 는 「한정」 이 든 절의 끝 rs[e] 가 구분자이고 바로 뒤 절이 부정 어휘로 시작해 낱말 경계에서 끝나는지 봄(D10 93 · 94 · 95).
// 구분자 앞이나 구분자와 어휘 사이에 줄바꿈이 있으면 예외 아님(줄바꿈이 먼저 절을 끊음 — 줄바꿈은 W3c-D 몫). 어휘 안 공백은 지운 글자열이라 보지 않음(「해당 없음」 = 「해당없음」).
// 낱말 경계(사람 승인 D10 95): 어휘 바로 뒤가 글 끝 · 줄바꿈 · 글자 아님(구두점 · 괄호 · 숫자 · 기호)이거나 원문에서 어휘 뒤에 공백이 있음(sp —
// 「한정의견: 해당사항 없음 감사인 …」 처럼 한 줄에 펴진 필드 목록). 「없음이 아님」 · 「않습니다만」 처럼 글자가 붙으면 예외 아님(발동). 「한정」 마다 어휘 열하나만 보므로 상수 시간.
func dartAuditDelimDenied(rs []rune, nl, sp []bool, e int) bool {
	if e+1 >= len(rs) || nl[e] || nl[e+1] || !strings.ContainsRune(dartAuditClauseDelims, rs[e]) {
		return false
	}
	for _, d := range dartAuditDelimDenials {
		k := e + 1 + utf8.RuneCountInString(d)
		if k <= len(rs) && string(rs[e+1:k]) == d && (k == len(rs) || nl[k] || sp[k] || !unicode.IsLetter(rs[k])) {
			return true
		}
	}
	return false
}

// dartAuditStrip 은 원문을 NFKC 로 정규화하고 공백(unicode.IsSpace — strings.Fields 와 같은 기준, NBSP 포함) · 보이지 않는 글자(dartAuditInvisible)를
// 지운 글자열과 각 글자의 원문 바이트 위치, 각 글자 바로 앞에 줄바꿈이 있었는지(nl) · 줄바꿈 밖 공백이 있었는지(sp — W3c-A6, 구분자 예외의 낱말 경계)를 돌려줌.
// 위치는 「원문 문장」 을 원문에서 자를 때, nl 은 부정 창을 줄에서 자를 때 씀
// (판정은 공백 없는 글자열이라 「의견\n거절」 도 잡히고, 창 · 문장 경계는 지운 줄바꿈 자리를 그대로 기억함).
// 정규화는 NFKC 경계 조각(시작 글자 + 뒤따르는 결합 글자)마다 함 — 분해된 한글 자모도 합쳐지고, 조각에서 나온 글자는 모두 조각 시작 바이트를 위치로 가짐(D10 80).
// 마지막에 「한정」 바로 뒤 한자 표기 「(限定)」 을 걷어냄(dartAuditDropGloss). 원문 문자열은 바꾸지 않음(기록은 원문 그대로).
func dartAuditStrip(raw string) (rs []rune, at []int, nl, sp []bool) {
	brk, gap := false, false
	for p := 0; p < len(raw); {
		n := norm.NFKC.NextBoundaryInString(raw[p:], true)
		for _, r := range norm.NFKC.String(raw[p : p+n]) {
			switch {
			case strings.ContainsRune(dartAuditLineBreaks, r):
				brk = true
			case unicode.IsSpace(r):
				gap = true // 정규화 뒤 글자로 봄(NBSP · 전각 공백도 공백) — 보이지 않는 글자는 공백이 아님
			case !dartAuditInvisible(r):
				rs, at, nl, sp = append(rs, r), append(at, p), append(nl, brk), append(sp, gap)
				brk, gap = false, false
			}
		}
		p += n
	}
	return dartAuditDropGloss(rs, at, nl, sp)
}

// dartAuditDropGloss 는 「한정」 바로 뒤 한자 표기 「(限定)」 4글자를 rs · at · nl · sp 에서 같이 지움(D10 86 「「한정(限定)」은 한 낱말을 두 문자 체계로 쓴 것」 ·
// 조건 2 「한자 표기를 걷어낸 결과」). 지운 뒤의 판정(범위 표지 · 판정 용어 꼴 · 12자 창)은 한자 표기가 없는 문장과 같은 글자열을 봄 —
// 경계에서 넘기기만 하면 「한정(限定)의견 없음」 이 용어 꼴 규칙을 건너뛰어 통과로 샜음(W3c-A2 리뷰 M1).
// 걷어내는 조건은 W3c-A2 의 넘김과 같음: NFKC · 공백 지움 뒤 「한정」 바로 뒤가 정확히 「(限定)」. 묶음 글자 하나라도 앞에 줄바꿈이 있으면 걷어내지 않음(줄바꿈은 절 경계).
// 「한정」 마다 한 묶음만 — 「한정(限定)(限定)」 의 둘째 묶음은 남음. 묶음 바로 뒤 글자의 nl · sp 는 그대로이고, at 은 남은 글자의 원문 위치 그대로라 「원문 문장」 은 원문(「(限定)」 포함)에서 자름.
func dartAuditDropGloss(rs []rune, at []int, nl, sp []bool) ([]rune, []int, []bool, []bool) {
	w, g := []rune(dartAuditQualifiedWord), []rune(dartAuditQualifiedGloss)
	var ors []rune
	var oat []int
	var onl, osp []bool
	for p := 0; p < len(rs); p++ {
		// 판정 기준은 원래 글자열(rs) — 앞 묶음을 지운 결과로 다시 보지 않으므로 「한정」 하나에 묶음 하나뿐
		if p >= len(w) && p+len(g) <= len(rs) && slices.Equal(rs[p-len(w):p], w) && slices.Equal(rs[p:p+len(g)], g) && !slices.Contains(nl[p:p+len(g)], true) {
			p += len(g) - 1
			continue
		}
		ors, oat, onl, osp = append(ors, rs[p]), append(oat, at[p]), append(onl, nl[p]), append(osp, sp[p])
	}
	return ors, oat, onl, osp
}

// dartAuditInvisible 은 지울 보이지 않는 글자인지 봄 — 서식 문자(Cf: ZWSP · ZWJ · BOM · soft hyphen 등) · 기본 무시 글자(CGJ · 한글 채움 글자 U+115F · U+3164 등) · 이체자 선택자(D10 80 「보이지 않는 서식 문자 제거」).
// Cf 만 지우면 「한<U+034F>정」 · 「한<U+3164>정」 이 「한정」 을 못 찾아 통과로 샜음(S6 리뷰). 결합 부호(Mn)는 보이는 글자라 지우지 않음.
func dartAuditInvisible(r rune) bool {
	return unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || unicode.Is(unicode.Variation_Selector, r)
}

// dartAuditAny 는 s 에 ws 낱말 하나라도 통째로 들어 있는지 봄.
func dartAuditAny(s string, ws []string) bool {
	for _, w := range ws {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// dartAuditAfterWindow 는 「한정」 뒤 창(「한」 부터 절 끝까지, D10 88 규칙 4)의 부정 여부를 절마다 한 번만 구해 둠.
// 창이 절 끝까지라 「한정」 마다 절 꼬리를 다시 훑으면 경계 없는 긴 절에서 이차 시간이 됨 — 같은 절의 「한정」 은 같은 끝을 쓰므로
// 절 하나를 선삭제(dartAuditEmphasisNegation)한 글자열과, 부정어 · 이중 부정이 마지막으로 시작하는 자리만 남겨 두고 자리 비교로 답함.
// dartAuditHit 가 「한정」 을 앞에서부터 차례로 물으므로(i 증가) 앞 질의의 절 안이면 다시 쓰고, 절을 벗어나면 새 절을 구함.
type dartAuditAfterWindow struct {
	end, base int   // 절 끝(배타) · pos[0] 이 가리키는 rs 자리
	pos       []int // rs[base+k] 가 선삭제 뒤 글자열에서 놓인 바이트 자리(지운 글자는 -1)
	neg, dbl  int   // 선삭제 뒤 글자열에서 부정어 · 이중 부정이 마지막으로 시작하는 바이트 자리(없으면 -1)
}

// negated 는 rs[i:j](「한정」)의 뒤 창에 부정어가 있고 이중 부정이 없는지 봄. 절 끝은 j 부터 첫 절 경계 글자 · 줄바꿈 자리임(「한정」 두 글자 안은 보지 않음).
func (a *dartAuditAfterWindow) negated(rs []rune, nl []bool, i, j int) bool {
	if a.pos == nil || j > a.end {
		end := j
		for end < len(rs) && !dartAuditClauseStop(rs[end]) && !nl[end] {
			end++
		}
		a.end, a.base, a.pos = end, i, make([]int, end-i)
		var out strings.Builder
		for k := i; k < end; {
			// 선삭제 — 「강조사항」 + 부정 어간을 세기 전에 지움(「한정」 은 이 꼴에 안 들어 있어 창 시작과 겹치지 않음)
			if n := dartAuditEmphasisAt(rs[k:end]); n > 0 {
				for m := range n {
					a.pos[k-i+m] = -1
				}
				k += n
				continue
			}
			a.pos[k-i] = out.Len()
			out.WriteRune(rs[k])
			k++
		}
		a.neg, a.dbl = dartAuditLastAny(out.String(), dartAuditNegationAfter), dartAuditLastAny(out.String(), dartAuditDoubleNegation)
	}
	d := a.pos[i-a.base]
	return a.neg >= d && a.dbl < d
}

// dartAuditEmphasisAt 은 rs 가 「강조사항」 + 부정 어간으로 시작하면 그 글자 수, 아니면 0 을 돌려줌(갈래 순서대로 첫 일치).
func dartAuditEmphasisAt(rs []rune) int {
	for _, e := range dartAuditEmphasisNegation {
		if er := []rune(e); len(rs) >= len(er) && string(rs[:len(er)]) == e {
			return len(er)
		}
	}
	return 0
}

// dartAuditLastAny 는 s 에서 ws 낱말 중 하나가 마지막으로 시작하는 바이트 자리를 돌려줌, 없으면 -1.
func dartAuditLastAny(s string, ws []string) int {
	last := -1
	for _, w := range ws {
		last = max(last, strings.LastIndex(s, w))
	}
	return last
}

// dartAuditQualifiedGloss 는 「한정」 의 한자 표기 묶음임(D10 86 「「한정(限定)」은 한 낱말을 두 문자 체계로 쓴 것이고, 「한정(개별)」·「한정(별도)」는 다른 말」).
// 공백 · 전각 공백 · 서식 문자는 dartAuditStrip 이 이미 지웠고 NFKC 가 「()」 로 바꾸는 괄호(전각 「（）」 · 세로형 「︵︶」 · 소형 「﹙﹚」 · 위첨자 · 아래첨자)도 「()」 가 되므로
// 「한정( 限定 )」 · 「한정（限定）」 도 이 글자열이 됨(전각 밖의 NFKC 괄호를 받을지는 사람 결정 — 리뷰 보고).
// 다른 괄호 글자(「[限定]」 · 「「限定」」) · 다른 내용(「(限定이)」 · 「(個別)」 · 「()」)은 이 표기가 아님 — 걷어내지 않아 닫는 글자가 절 경계로 남음. 넓히는 것은 사람 결정.
const dartAuditQualifiedGloss = "(限定)"

// dartAuditTermWindow 는 「한정」 쪽 용어 바로 뒤 창 길이(rune)임 — 목록에서 셈(W3c-A5 E5, 손으로 센 수를 두지 않음):
// 가장 긴 용어(「감사의견」 4) + 범위 표지 전부(「(연결)(별도)」 8) + 가장 긴 조사(1) + 가장 긴 예외(「해당사항없음」 6) = 19. 이보다 긴 꼴(범위 표지 되풀이)은 예외가 안 걸려 발동.
var dartAuditTermWindow = dartAuditLongest(dartAuditQualifiedTerms) + len(dartAuditQualifiedScopes)*dartAuditLongest(dartAuditQualifiedScopes) +
	dartAuditLongest(dartAuditQualifiedParticles) + dartAuditLongest(dartAuditQualifiedDenials)

// dartAuditCleanTermWindow 는 「적정」 쪽 용어 바로 뒤 창 길이임 — A4 의 17 그대로(「적정」 판정은 W3c-A5 범위 밖). 위 식으로 「적정」 목록을 세면 15 라
// 「적정의견(연결)(별도)(연결)아님」(16자)이 확인 불가 → 통과로 바뀌므로 셈으로 바꾸지 않음.
const dartAuditCleanTermWindow = 17

// dartAuditLongest 는 ws 중 가장 긴 낱말의 글자 수(rune)임 — 창 길이 유도용.
func dartAuditLongest(ws []string) int {
	n := 0
	for _, w := range ws {
		n = max(n, utf8.RuneCountInString(w))
	}
	return n
}

// dartAuditDeniedAfter 는 용어 끝(rs[j:]) 바로 뒤가 「아님」 인지 봄(D10 85 의 2 — 「적정」 쪽): dartAuditDeniedBy 에 「적정」 쪽 조사 · 「아님」 하나 · A4 창을 넘김.
func dartAuditDeniedAfter(rs []rune, j int) bool {
	from, _ := dartAuditDeniedBy(rs, j, dartAuditCleanTermWindow, dartAuditTermParticles, []string{dartAuditTermDenial})
	return from >= 0
}

// dartAuditTermDenied 는 「한정의견」 · 「한정감사의견」 꼴(rs[j:] 가 용어부터)이 용어 바로 뒤 예외로 지워지는지 봄(D10 89 · 90 · Manager A5c).
// 옛 예외 셋(dartAuditA4Denials)은 맞기만 하면 참(A4 그대로). 새 예외 넷은 맞은 자리 뒤에 끝 꼴 하나(명사 꼴 = 빈 글자열, 동사 꼴 = dartAuditVerbEnds)가 오고
// 그 다음이 「끝」(글 끝 · 줄바꿈 · 글자 아님 — 구두점 · 괄호 · 숫자 · 기호)일 때만 참 — 서술어가 그 자리에서 닫힌 단순 부정문만 지움.
// 「…표명하지 않을 수 없었습니다」 · 「…해당사항 없음이 아님」 처럼 글자가 이어지면 무엇이 오든 발동(이중 부정 · 되받는 부정을 낱말 목록 없이 닫음).
// 끝 꼴 글자 사이의 줄바꿈은 보지 않음(rs 그대로 — 예외 자체가 줄을 넘는 것과 같은 취급). 「한정」 마다 끝 꼴 일곱까지만 보므로 선형.
func dartAuditTermDenied(rs []rune, nl []bool, j int) bool {
	from, to := dartAuditDeniedBy(rs, j, dartAuditTermWindow, dartAuditQualifiedParticles, dartAuditQualifiedDenials)
	if from < 0 {
		return false
	}
	d := string(rs[from:to])
	if slices.Contains(dartAuditA4Denials, d) {
		return true
	}
	ends := []string{""}
	if slices.Contains(dartAuditVerbDenials, d) {
		ends = dartAuditVerbEnds
	}
	for _, e := range ends {
		k := to + utf8.RuneCountInString(e)
		if k <= len(rs) && string(rs[to:k]) == e && (k == len(rs) || nl[k] || !unicode.IsLetter(rs[k])) {
			return true
		}
	}
	return false
}

// dartAuditDeniedBy 는 용어 끝(rs[j:]) 바로 뒤가 denials 중 하나인지 봄: 판정 용어 꼴(의견 · 감사의견) · 범위 표지((연결) · (별도))를 몇 번이든 건너뛰고,
// 조사(particles) 하나까지 건너뛴 자리가 denials 로 시작하면 그 낱말의 자리 rs[from:to], 아니면 from = -1. 「적정의견 - 강조사항 아님」 의 「아님」 은 「강조사항」 의 것이라 -1.
func dartAuditDeniedBy(rs []rune, j, window int, particles, denials []string) (from, to int) {
	// 꼬리 전체를 문자열로 만들지 않음(긴 문단 선형 시간) — 창 길이는 호출자가 넘김(dartAuditTermWindow · dartAuditCleanTermWindow)
	head := string(rs[j:min(j+window, len(rs))])
	rest := head
	for moved := true; moved; {
		moved = false
		for _, t := range append(slices.Clone(dartAuditQualifiedTerms), dartAuditQualifiedScopes...) {
			if r, ok := strings.CutPrefix(rest, t); ok {
				rest, moved = r, true
				break
			}
		}
	}
	for _, p := range particles {
		if r, ok := strings.CutPrefix(rest, p); ok {
			rest = r
			break
		}
	}
	for _, d := range denials {
		if strings.HasPrefix(rest, d) {
			from = j + utf8.RuneCountInString(head[:len(head)-len(rest)])
			return from, from + utf8.RuneCountInString(d)
		}
	}
	return -1, -1
}

// dartAuditHit 은 낱말이 비적정으로 걸리는 첫 자리(rune 위치)를 돌려줌, 없으면 -1.
// 「한정」 은 부정 문맥 없는 자리만 셈 — 하나라도 있으면 그 자리, 전부 부정 문맥이면 -1(다음 판정으로 넘어감).
func dartAuditHit(rs []rune, nl, sp []bool, word string) int {
	w := []rune(word)
	var after dartAuditAfterWindow // 「한정」 뒤 창 — 절 하나를 한 번만 훑음(D10 88 규칙 4)
	for i := 0; i+len(w) <= len(rs); i++ {
		if string(rs[i:i+len(w)]) != word {
			continue
		}
		if word != dartAuditQualifiedWord || !dartAuditNegated(rs, nl, sp, i, i+len(w), &after) {
			return i
		}
	}
	return -1
}

// dartAuditNegated 는 rs[i:j](「한정」)가 부정 문맥인지 봄. 갈래는 넷(D10 76 · 80 · 83 · 85 · 88 · 89 · 90 · 93 · 94 · 95):
//   - 「한정(별도)」 · 「한정(연결)」 → 거짓(연결 · 별도 표지가 바로 뒤에 붙은 한정은 지우지 않음, D10 80)
//     (구분자 예외보다 먼저 — 「한정(별도) - 해당 없음」 발동, 브리프 A2)
//   - 「한정의견」 · 「한정감사의견」 꼴 → 용어 바로 뒤(조사 하나 건너뜀)가 구분자이고 그 뒤 절이 부정 어휘로 시작해 낱말 경계에서 끝나면 참
//     (W3c-A6 · D10 96, dartAuditDelimDenied — 「한정의견: 없음」 · 「한정의견 - 해당사항 없음」 미발동, 「한정의견 강조사항: 해당없음」 발동),
//     아니면 용어 바로 뒤(조사 하나 건너뜀)가 예외 낱말(dartAuditQualifiedDenials)이고 옛 셋이거나, 새 넷이면 끝 꼴 뒤에 서술어가 닫힐 때만 참
//     (D10 89 · 90 · Manager A5c, dartAuditTermDenied — 앞 「면제」 는 안 봄, 새 예외 넷은 끝 꼴 뒤에 서술어가 닫힐 때만)
//   - 그 밖 꼴에서 「한정」 이 든 절이 구분자(대시 · 쌍점)로 끝나고 바로 뒤 절이 부정 어휘로 시작해 낱말 경계에서 끝남 → 참(W3c-A6, 절 끝 after.end)
//   - 그 밖 → 앞 창(「정」 까지 12자, 절 경계에서 끊음)에 「면제」, 또는 뒤 창(「한」 부터 절 끝까지, 「강조사항 없음」 류 선삭제 뒤)에
//     「아니 · 아님 · 없 · 않」 이 있고 이중 부정(dartAuditDoubleNegation)이 없으면 참
//
// 절 경계(dartAuditClauseStop · 줄바꿈)를 넘지 않음 — 다른 절의 부정어가 이 절의 「한정」 을 지우지 않게 함.
func dartAuditNegated(rs []rune, nl, sp []bool, i, j int, after *dartAuditAfterWindow) bool {
	// 표지 · 용어는 4자 이하이므로 「한정」 뒤 4자만 봄 — 꼬리 전체를 매번 문자열로 만들면 「한정」 이 많은 긴 문단에서 이차 시간이 됨(S6 리뷰 실측 140k 자 17초)
	rest := string(rs[j:min(j+4, len(rs))])
	for _, s := range dartAuditQualifiedScopes {
		if strings.HasPrefix(rest, s) {
			return false
		}
	}
	// 뒤 창을 먼저 구해 둠 — 이 「한정」 의 절 끝(after.end)을 구분자 예외가 같이 씀(절 끝을 「한정」 마다 다시 훑으면 긴 절에서 이차 시간, 판정은 순수 계산이라 먼저 구해도 같음)
	neg := after.negated(rs, nl, i, j)
	for _, t := range dartAuditQualifiedTerms {
		if strings.HasPrefix(rest, t) {
			// 용어 꼴의 구분자 예외는 용어 바로 뒤, 또는 용어 + 조사 하나 바로 뒤 구분자만 봄(D10 96) — 「한정의견 강조사항: 해당없음」 은 라벨 뒤 구분자라 발동
			e := j + utf8.RuneCountInString(t)
			return dartAuditDelimDenied(rs, nl, sp, e) ||
				e < len(rs) && slices.Contains(dartAuditQualifiedParticles, string(rs[e])) && dartAuditDelimDenied(rs, nl, sp, e+1) ||
				dartAuditTermDenied(rs, nl, j)
		}
	}
	// 그 밖 꼴은 절 끝 구분자(A6 그대로 — D10 96: 「한정 계속기업: 미해당」 류는 W3c-D 에서 센 뒤 정함)
	if dartAuditDelimDenied(rs, nl, sp, after.end) {
		return true
	}
	lo := max(j-dartAuditNegationWindow, 0)
	for k := i - 1; k >= lo; k-- {
		// k 가 경계 글자이거나 k 와 k+1 사이에 줄바꿈이 있으면 창은 k+1 부터
		if dartAuditClauseStop(rs[k]) || nl[k+1] {
			lo = k + 1
			break
		}
	}
	return dartAuditAny(string(rs[lo:j]), dartAuditNegationBefore) || neg
}

// dartAuditCleanDenied 는 「적정」 이 하나라도 「적」 부터 12자 안의 「아니 · 거절 · 표명할수없」 이나 용어 바로 뒤 「아님」 으로 부정되는지 봄(D10 80 · 85, 절 경계 없음).
// 하나라도 부정되면 참 — 멀쩡한 「적정」 이 따로 있어도 확인 불가 쪽(「(연결)적정 (별도)적정의견이 아님」 을 통과시키지 않음).
func dartAuditCleanDenied(rs []rune, nl []bool) bool {
	return dartAuditCleanDeniedAt(rs, nl) >= 0
}

// dartAuditCleanOpinion 은 「적정」 바로 뒤에 붙어도 같은 용어로 보는 낱말임(실제 표기 「적정의견」 — 2025 전수 4,744행의 유일한 통과 표기).
const dartAuditCleanOpinion = "의견"

// dartAuditCleanTails 는 「적정」(+「의견」) 바로 뒤에 글자가 이어져도 통과로 두는 낱말임 — 지금은 「강조사항」 하나(D10 80 시험 5 「적정의견 강조사항 없음」 통과).
// 넓히는 것은 사람 결정임: 여기에 없는 낱말로 이어지면 확인 불가(매수 차단 쪽).
var dartAuditCleanTails = []string{"강조사항"}

// dartAuditCleanShaped 는 「적정」 끝(rs[j:]) 뒤가 허용 꼴인지 봄(D10 144 (가) — 리뷰 넷의 실측 결함 「적정의견이 아닙니다」 통과).
// 허용 꼴: 「의견」 은 있어도 없어도 되고, 그 다음이 글 끝 · 구분 기호(글자 · 숫자가 아닌 글자 — 구두점 · 괄호 · 기호) · dartAuditCleanTails 낱말임.
// 줄바꿈은 경계가 아님 — 다음 줄의 첫 글자로 가름(「적정의견\n(별도)적정의견」 은 구분 기호라 통과, 「적정의견\n이 아닙니다」 는 글자라 확인 불가:
// 접힌 부정문과 새 줄의 다른 글을 글자열로 못 가름). 「의견」 이 줄바꿈에 걸치면(앞이든 가운데든) 같은 용어로 보지 않음 — 검증된 꼴이 아님.
// 금지 낱말을 더하는 방식이 아님(W3c-A5 가 두 판을 버린 길): 「이 아닙니다 · 을 표명하지 않습니다 · 하지 않음 · 성에 대하여 …」 처럼 글자가 이어지면 무엇이 오든 거짓.
// 띄어쓰기는 구분 기호가 아님(dartAuditStrip 이 지움) — 「적정의견 표명 보류」 는 「표」 가 이어진 것으로 봄. 숫자도 글자로 봄(「적정의견1」 은 모르는 꼴).
func dartAuditCleanShaped(rs []rune, nl []bool, j int) bool {
	if op := []rune(dartAuditCleanOpinion); j+len(op) <= len(rs) && string(rs[j:j+len(op)]) == dartAuditCleanOpinion && !slices.Contains(nl[j:j+len(op)], true) {
		j += len(op)
	}
	if j >= len(rs) || !unicode.IsLetter(rs[j]) && !unicode.IsDigit(rs[j]) {
		return true
	}
	for _, w := range dartAuditCleanTails {
		if n := utf8.RuneCountInString(w); j+n <= len(rs) && string(rs[j:j+n]) == w {
			return true
		}
	}
	return false
}

// dartAuditCleanDeniedAt 은 부정된 첫 「적정」 의 자리(rune 위치)임, 없으면 -1 — 확인 불가의 「원문 문장」 을 그 자리에서 자르려고 둠.
// 허용 꼴이 아닌 「적정」(dartAuditCleanShaped 거짓)도 같은 자리로 셈 — 부정 낱말 검사는 그대로 두고 그 위에 더함(둘 다 통과를 줄이는 쪽).
func dartAuditCleanDeniedAt(rs []rune, nl []bool) int {
	w := []rune(dartAuditCleanWord)
	for i := 0; i+len(w) <= len(rs); i++ {
		if string(rs[i:i+len(w)]) == dartAuditCleanWord &&
			(dartAuditAny(string(rs[i:min(i+dartAuditNegationWindow, len(rs))]), dartAuditCleanNegation) || dartAuditDeniedAfter(rs, i+len(w)) ||
				!dartAuditCleanShaped(rs, nl, i+len(w))) {
			return i
		}
	}
	return -1
}

// dartAuditSentence 는 판정에 쓴 낱말 자리(dartAuditHit 와 같은 자리)가 든 원문 문장 하나를 돌려줌.
func dartAuditSentence(raw, word string) string {
	rs, at, nl, sp := dartAuditStrip(raw)
	i := dartAuditHit(rs, nl, sp, word)
	if i < 0 {
		return ""
	}
	return dartAuditSentenceAt(raw, rs, at, i, utf8.RuneCountInString(word))
}

// dartAuditUnknownSentence 는 확인 불가(낱말 없음 · 「적정」 부정) 의견의 「원문 문장」 임 — 부정된 첫 「적정」 이 든 문장, 없으면 첫 문장(W3c-A 「확인 불가도 원문 문장 보존」).
// 첫 문장은 지운 글자열의 첫 글자가 든 문장임(앞 공백 · 줄바꿈은 건너뜀). 의견이 공백뿐이면 빈 값.
func dartAuditUnknownSentence(raw string) string {
	rs, at, nl, _ := dartAuditStrip(raw)
	if len(rs) == 0 {
		return ""
	}
	if i := dartAuditCleanDeniedAt(rs, nl); i >= 0 {
		return dartAuditSentenceAt(raw, rs, at, i, utf8.RuneCountInString(dartAuditCleanWord))
	}
	return dartAuditSentenceAt(raw, rs, at, 0, 1)
}

// dartAuditSentenceAt 은 지운 글자열 rs 의 i 부터 n 글자(at 이 원문 바이트 위치)가 든 원문 문장 하나를 돌려줌.
// 문장 경계는 dartAuditSentenceStops(마침표 · 「｡」 · 줄바꿈 · 전각 마침표)이고, 200자를 넘으면 낱말로 끝나는 200자(낱말이 앞쪽이면 앞 200자)로 자름.
// 낱말 끝 바이트(wEnd)는 「정 · 절」 의 3바이트를 조각 시작에 더한 값이라 분해 자모 조각이면 조각 안쪽에 떨어짐 — 경계 글자는 조각 안에 없으므로 문장 끝 찾기는 그대로임(S6 리뷰).
func dartAuditSentenceAt(raw string, rs []rune, at []int, i, n int) string {
	last := i + n - 1
	wStart, wEnd := at[i], at[last]+utf8.RuneLen(rs[last])
	// NFKC 는 글자 바이트 길이를 늘릴 수 있음(CJK 호환 한자 3바이트 → 보조면 4바이트) — 원문 끝을 넘으면 raw[wEnd:] 가 패닉하므로 원문 끝에서 자름(자기 리뷰 실측)
	wEnd = min(wEnd, len(raw))
	start := 0
	if k := strings.LastIndexAny(raw[:wStart], dartAuditSentenceStops); k >= 0 {
		_, n := utf8.DecodeRuneInString(raw[k:])
		start = k + n // 경계 글자 다음 — 전각 마침표는 3바이트라 +1 이 아님
	}
	end := len(raw)
	if k := strings.IndexAny(raw[wEnd:], dartAuditSentenceStops); k >= 0 {
		end = wEnd + k
	}
	r := []rune(raw[start:end])
	from := max(utf8.RuneCountInString(raw[start:wEnd])-dartAuditSentenceMax, 0)
	return strings.TrimSpace(string(r[from:min(from+dartAuditSentenceMax, len(r))]))
}

// DartAuditOutcome 은 당기 감사의견 판정의 세 갈래임.
type DartAuditOutcome string

const (
	DartAuditNonClean    DartAuditOutcome = "nonclean"    // 비적정 낱말이 있음(우선)
	DartAuditPass        DartAuditOutcome = "pass"        // 비적정 낱말 없이 부정되지 않은 「적정」이 있음(D10 80)
	DartAuditUnconfirmed DartAuditOutcome = "unconfirmed" // 둘 다 없음 · 「적정」 이 부정됨 · 행 없음 · 당기 행 없음 — 사유는 Unconfirmed
)

// DartAuditVerdict 는 당기 감사의견 판정임. 비적정이면 걸린 낱말 · 그 행의 의견 원문 · 접수번호를 남김(W3c-A 가 레인 B 기록에 실음).
// 확인 불가(모르는 표기 · 「적정」 부정)도 그 행의 원문 문장을 OpinionSentence 에 남김(W3c-A).
type DartAuditVerdict struct {
	Outcome      DartAuditOutcome `json:"outcome"`
	Unconfirmed  string           `json:"unconfirmed,omitempty"`   // 확인 불가 사유
	NonCleanWord string           `json:"nonclean_word,omitempty"` // 비적정일 때 걸린 낱말
	OpinionRaw   string           `json:"opinion_raw,omitempty"`   // 비적정일 때 그 당기 행의 adt_opinion 원문(공백 포함 그대로)
	// 비적정일 때 걸린 낱말이 든 문장 하나(원문에서 dartAuditSentenceStops 로 자름, 200자 상한 — D10 74 리포트 근거용).
	// 확인 불가(audit_opinion_unrecognized)면 첫 모르는 표기 행의 dartAuditUnknownSentence(W3c-A). 비적정 행이 뒤에 있으면 그 문장으로 바뀜.
	OpinionSentence string `json:"opinion_sentence,omitempty"`
	FilingID        string `json:"filing_id,omitempty"`
}

// dartAuditClassify 는 의견 표기 하나를 세 갈래로 나눔. NFKC 정규화 뒤 공백(띄어쓰기 · 줄바꿈 · 탭 등 유니코드 공백) · 서식 문자를 전부 지우고 부분 문자열로 봄 —
// 「의견 거절」 · 「적정 의견」처럼 띄어 쓴 표기가 확인 불가로 새지 않게 함. 「한정」 은 부정 문맥 없는 자리만 셈(dartAuditHit), 「적정」 은 부정되지 않아야 통과(D10 80).
// 반환 word 는 비적정일 때 걸린 낱말, reason 은 확인 불가 사유.
func dartAuditClassify(op *string) (out DartAuditOutcome, word, reason string) {
	if op == nil {
		return DartAuditUnconfirmed, "", dartAuditOpinionAbsent
	}
	rs, _, nl, sp := dartAuditStrip(*op)
	if len(rs) == 0 {
		return DartAuditUnconfirmed, "", dartAuditOpinionAbsent
	}
	for _, w := range dartAuditNonCleanWords {
		if dartAuditHit(rs, nl, sp, w) >= 0 {
			return DartAuditNonClean, w, ""
		}
	}
	// 「적정」 이 없거나 부정되면 확인 불가(D10 80) — 부정된 「적정」 을 통과로 두면 「적정의견이 아님」 이 매수 허용으로 샘
	if !strings.Contains(string(rs), dartAuditCleanWord) || dartAuditCleanDenied(rs, nl) {
		return DartAuditUnconfirmed, "", dartAuditOpinionUnknown
	}
	return DartAuditPass, "", ""
}

// dartAuditCurrentVerdict 는 당기 행(dartAuditIsCurrent — 공백 지운 기간 이름에 「(당기)」 포함 · 「(당)기」 로 끝남)만 보고 판정함. 당기 행이 여럿이면(삼성 · 다이나믹디자인처럼 기간마다 두 행)
// 하나라도 비적정이면 비적정 → 아니면 하나라도 확인 불가면 확인 불가(모르는 표기가 빈 값보다 우선 — 실제 비적정일 수 있는 쪽을 앞에) →
// 전부 통과일 때만 통과. 전기 · 전전기 행은 판정에 쓰지 않음(원문은 Rows 에 남음).
// 빈 칸(의견 없음 + 감사인 빈 값/「-」 — dartAuditBlankAuditor)인 당기 행은 판정에서 뺌(사람 결정 D10 99 ①): 실제 자료에서 당기 두 행 중 한 행이
// 빈 칸(의견 · 감사인 두 칸만 봄 — 강조사항 · 핵심감사사항 칸은 보지 않음, D10 99)인 회사 594곳이 다른 행이 적정인데도 확인 불가였음. 빈 칸은 의견 없음 갈래에서만 가르므로 비적정 · 모르는 표기 행은 빠지지 않음.
// 당기 행이 전부 빈 칸이면 확인 불가 audit_opinion_absent 임 — 빈 칸만으로 통과가 되면 의견을 하나도 못 본 회사를 매수 허용으로 냄.
// 「당기 행 없음」(audit_current_row_absent)으로 적지 않음 — 당기 행은 있고 의견이 없는 것이므로 지금 사유 그대로(새 사유 코드 없음).
// W3c-A8(D10 100 · 101): 위 규칙은 가장 큰 기수 묶음의 당기 행에만 씀(dartAuditLatest) — 옛 묶음의 비적정 · 의견 없음 · 모르는 표기는 판정 밖.
// 기수를 못 읽으면 비적정 행이 있어도 audit_period_unreadable(어느 행이 지금 의견인지 모르면 비적정도 통과도 정하지 않음).
// 묶음이 둘 이상인데 가장 큰 묶음이 전부 빈 칸이면 옛 묶음으로 내려가지 않고 audit_latest_period_blank — 옛 묶음은 지난해 의견이라 그것으로 통과 · 비적정을 내면
// 지금 의견을 못 본 회사를 판정하게 됨(D10 100 ⑷). 묶음이 하나뿐이면 지금처럼 audit_opinion_absent(D10 101 결정 2 — 41곳 밖 사유 불변).
func dartAuditCurrentVerdict(a DartAudit) DartAuditVerdict {
	v := DartAuditVerdict{Outcome: DartAuditUnconfirmed, FilingID: a.FilingID}
	if len(a.Rows) == 0 {
		v.Unconfirmed = dartAuditRowsAbsent
		return v
	}
	rows, groups, ok := dartAuditLatest(a.Rows)
	if !ok {
		v.Unconfirmed = dartAuditPeriodUnreadable
		return v
	}
	current, blank, absent, unknown := 0, 0, false, false
	for _, r := range rows {
		current++
		out, word, reason := dartAuditClassify(r.Opinion)
		switch {
		case out == DartAuditNonClean:
			// 첫 비적정 행에서 끝냄 — 뒤 행이 무엇이든 결과는 비적정
			v.Outcome, v.NonCleanWord, v.OpinionRaw = DartAuditNonClean, word, *r.Opinion
			v.OpinionSentence = dartAuditSentence(*r.Opinion, word)
			return v
		case reason == dartAuditOpinionUnknown:
			if !unknown {
				v.OpinionSentence = dartAuditUnknownSentence(*r.Opinion) // 첫 모르는 표기 행만
			}
			unknown = true
		case reason == dartAuditOpinionAbsent:
			if dartAuditBlankAuditor(r.Auditor) {
				blank++ // 빈 칸 — 판정에서 뺌(D10 99 ①)
			} else {
				absent = true // 의견 없음 + 감사인 값 있음은 빈 칸 아님(확인 불가 그대로)
			}
		}
	}
	switch {
	case current == 0:
		v.Unconfirmed = dartAuditCurrentAbsent
	case unknown:
		v.Unconfirmed = dartAuditOpinionUnknown
	case blank == current && groups > 1: // 최신 묶음이 전부 빈 칸 — 옛 묶음으로 안 내려감
		v.Unconfirmed = dartAuditLatestBlank
	case absent || blank == current: // 당기 행이 전부 빈 칸이면 확인 불가(빈 칸만으로 통과 금지)
		v.Unconfirmed = dartAuditOpinionAbsent
	default:
		v.Outcome = DartAuditPass
	}
	return v
}

// dartAuditOpinion 은 정기보고서 하나의 감사의견을 읽음. 보고서 코드는 네 정기보고서만(가이드 값), 그 밖 인자는 요청 전에 거절함.
// 호출 상한 · 걸쇠 · status 판정(013 은 그 요청만 확인 불가, 그 밖 비정상 status 는 걸쇠)은 기존 dartJSONBody 경로 그대로임.
func (c *discClient) dartAuditOpinion(ctx context.Context, corp string, year int, reprt string) (DartAudit, error) {
	const path = "/api/accnutAdtorNmNdAdtOpinion.json"
	switch reprt {
	case dartReprtFY, dartReprtQ1, dartReprtH1, dartReprtQ3:
	default:
		return DartAudit{}, fmt.Errorf("a233: opendart report code %q unknown", reprt)
	}
	if !dartCorpCodeShape.MatchString(corp) || year < 2000 || year > 9999 {
		return DartAudit{}, errors.New("a233: opendart corp code or year shape")
	}
	body, err := c.dartJSONBody(ctx, path, url.Values{"corp_code": {corp}, "bsns_year": {strconv.Itoa(year)}, "reprt_code": {reprt}})
	if err != nil {
		return DartAudit{}, err
	}
	a, err := parseDartAudit(body, corp, year)
	if err != nil {
		return DartAudit{}, discSchema(&c.dart, dartHost+path, err)
	}
	return a, nil
}
