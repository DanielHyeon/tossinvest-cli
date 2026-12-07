package main

// opendart_audit.go 는 OpenDART 「회계감사인의 명칭 및 감사의견」(accnutAdtorNmNdAdtOpinion, 개발가이드 apiId 2020009)의
// 조회 · 해석 · 당기 「적정」 판정임(design D10 67, S1 로트). 근거 모양은 표본 dart-13~15(2026-12-07)뿐임.
// 판정 편입(논리 손절 · 재무 필터 · CandidateB)은 이 파일 밖이고 아직 없음 — D10 67 「판정 편입은 표본 확인 다음」.
// 원문 값은 그대로 보존함(의견 문자열을 다른 값으로 바꾸지 않음). 오류 문구에는 필드 이름 · 행 번호만 실음.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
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
	dartAuditCurrentAbsent  = "audit_current_row_absent"   // 기간 이름에 「(당기)」가 든 행이 없음
	dartAuditOpinionAbsent  = "audit_opinion_absent"       // 당기 행의 adt_opinion 키가 없거나 빈 값(반기 표본)
	dartAuditOpinionUnknown = "audit_opinion_unrecognized" // 당기 의견이 아래 「적정」 문자열이 아님 — 한정 · 거절 등으로 읽지 않음
)

// dartAuditCurrentMark 는 당기 행 표지임(표본 세 응답의 당기 행 모두 이 글자를 담고, 전기 · 전전기 행은 담지 않음).
const dartAuditCurrentMark = "(당기)"

// dartAuditCleanOpinions 는 표본에서 실제로 본 「적정」 문자열뿐임(dart-13 · 15 「적정의견」, dart-14 「적정」).
// 목록 밖 문자열은 정확히 같지 않으면(공백 포함) 모두 확인 불가 — 문자열 목록을 지어내지 않음.
var dartAuditCleanOpinions = []string{"적정의견", "적정"}

// DartAuditVerdict 는 당기 감사의견 판정임. Clean 이 false 면 Unconfirmed 에 사유가 있음(「부적정」 판정은 없음 — 확인 불가뿐).
type DartAuditVerdict struct {
	Clean       bool   `json:"clean"`
	Unconfirmed string `json:"unconfirmed,omitempty"`
	FilingID    string `json:"filing_id,omitempty"`
}

// dartAuditCurrentClean 은 당기 행 전부가 표본에서 본 「적정」 문자열일 때만 Clean 으로 둠.
// 당기 행끼리 하나라도 모르는 문자열이면 unrecognized(빈 값보다 우선 — 실제 비적정일 수 있는 쪽을 앞에 둠), 빈 값 · 키 없음이면 absent.
// 전기 · 전전기 행은 판정에 쓰지 않음(원문은 Rows 에 남음).
func dartAuditCurrentClean(a DartAudit) DartAuditVerdict {
	v := DartAuditVerdict{FilingID: a.FilingID}
	if len(a.Rows) == 0 {
		v.Unconfirmed = dartAuditRowsAbsent
		return v
	}
	current, absent, unknown := 0, false, false
	for _, r := range a.Rows {
		if !strings.Contains(r.Period, dartAuditCurrentMark) {
			continue
		}
		current++
		switch {
		case r.Opinion == nil || *r.Opinion == "":
			absent = true
		case !slices.Contains(dartAuditCleanOpinions, *r.Opinion):
			unknown = true
		}
	}
	switch {
	case current == 0:
		v.Unconfirmed = dartAuditCurrentAbsent
	case unknown:
		v.Unconfirmed = dartAuditOpinionUnknown
	case absent:
		v.Unconfirmed = dartAuditOpinionAbsent
	default:
		v.Clean = true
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
