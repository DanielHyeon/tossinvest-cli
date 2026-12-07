package main

// opendart_cb.go 는 OpenDART 「전환사채권 발행결정」(cvbdIsDecsn, 주요사항보고서 주요정보 DS005 · 개발가이드 apiId 2020033)의
// 조회 · 해석 · 「권면총액 ÷ 자기자본」 계산임(design D10 66 · 69, S2 로트). 근거 모양은 표본 dart-16 · 17(2026-12-07)뿐임.
// 판정 편입(논리 손절 · 재무 필터 · CandidateB · FinInput)은 이 파일 밖이고 아직 없음 — 문턱도 없음(값만 남기는 용도).
// 원문 값은 그대로 보존함. 오류 문구에는 필드 이름 · 행 번호만 실음.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// DartCBDecision 은 발행결정 한 건임. 표본에서 본 모양:
//   - 접수번호는 건마다 다르고, 정정 공시는 정정본 접수번호 하나로만 옴(원 공시 접수번호 행 없음 — dart-08 목록과 대조)
//   - 결정일 bddd 는 「2026년 12월 01일」 같은 한글 날짜 원문(접수일 필드는 응답에 없음)
//   - 권면총액 bd_fta 는 세 자리 쉼표 원화 정수 문자열(가이드 라벨 「(원)」). 해외전환사채도 bd_fta 는 원화 값이 오고
//     해외 권면 · 통화 · 기준환율은 따로 옴(표본 13회차: 200,000,000 USD · 1,334 · bd_fta 266,740,000,000)
type DartCBDecision struct {
	FilingID         string   `json:"filing_id"`             // rcept_no
	BoardDate        string   `json:"board_date"`            // bddd 원문(이사회결의일 · 결정일)
	Series           string   `json:"series"`                // bd_tm 회차 원문
	FaceValueRaw     string   `json:"face_value_raw"`        // bd_fta 원문(키가 없으면 빈 값)
	FaceValue        *big.Int `json:"face_value,omitempty"`  // 원 단위 정수, 못 읽으면 nil(0 으로 채우지 않음)
	Unknown          string   `json:"unknown,omitempty"`     // 규모 미상 사유(FaceValue 가 nil 일 때만)
	OverseasFaceRaw  string   `json:"overseas_face_raw"`     // ovis_fta 원문
	OverseasCurrency string   `json:"overseas_currency_raw"` // ovis_fta_crn 원문
	OverseasRate     string   `json:"overseas_rate_raw"`     // ovis_ster 원문(환산에 쓰지 않음)
}

// 규모 미상 · 비율 없음 사유.
const (
	dartCBFaceAbsent        = "cb_face_value_absent"       // bd_fta 키 없음 · 빈 값 · 「-」
	dartCBFaceForeignOnly   = "cb_face_value_foreign_only" // 원화 권면총액은 없고 해외 통화만 있음 — 환산하지 않음
	dartCBFaceUnrecognized  = "cb_face_value_unrecognized" // 표본에서 본 모양(세 자리 쉼표 양의 정수) 밖
	dartCBEquityAbsent      = "cb_equity_absent"           // 자기자본 결측
	dartCBEquityNotPositive = "cb_equity_not_positive"     // 자기자본 0 이하 — 비율이 뜻을 잃음
)

// dartCBFaceShape 는 표본 권면총액 모양 — 세 자리 쉼표로 묶은 양의 정수(앞자리 0 없음, 0 은 모양 밖).
var dartCBFaceShape = regexp.MustCompile(`^[1-9][0-9]{0,2}(,[0-9]{3})*$`)

// dartCBFace 는 권면총액 원문을 원 단위 정수로 읽음. 표본 모양(dartCBFaceShape)만 받음.
func dartCBFace(raw *string, overseasCurrency string) (string, *big.Int, string) {
	if raw == nil || *raw == "" || *raw == "-" {
		s := ""
		if raw != nil {
			s = *raw
		}
		// 원화 값이 없는데 해외 통화가 적혀 있으면 「원화가 아닌 건」으로 구분 — 기준환율로 환산하지 않음
		if overseasCurrency != "" && overseasCurrency != "-" {
			return s, nil, dartCBFaceForeignOnly
		}
		return s, nil, dartCBFaceAbsent
	}
	v, ok := new(big.Int).SetString(strings.ReplaceAll(*raw, ",", ""), 10)
	if !dartCBFaceShape.MatchString(*raw) || !ok {
		return *raw, nil, dartCBFaceUnrecognized
	}
	return *raw, v, ""
}

// parseDartCBDecisions 는 발행결정 응답 하나를 풂. 모든 행이 요청한 회사여야 하고 접수번호가 14자리여야 함(아니면 고르지 않고 오류).
// 빈 list 는 오류가 아니라 0건.
func parseDartCBDecisions(body []byte, corp string) ([]DartCBDecision, error) {
	var d struct {
		List []struct {
			RceptNo  string  `json:"rcept_no"`
			CorpCode string  `json:"corp_code"`
			Bddd     string  `json:"bddd"`
			BdTm     string  `json:"bd_tm"`
			BdFta    *string `json:"bd_fta"`
			OvisFta  string  `json:"ovis_fta"`
			OvisCrn  string  `json:"ovis_fta_crn"`
			OvisSter string  `json:"ovis_ster"`
		} `json:"list"`
	}
	if json.Unmarshal(body, &d) != nil {
		return nil, errors.New("cvbd: json shape")
	}
	out := []DartCBDecision{}
	for i, r := range d.List {
		if r.CorpCode != corp {
			return nil, fmt.Errorf("cvbd: row %d corp_code differs from request", i)
		}
		if !dartRceptNoShape.MatchString(r.RceptNo) {
			return nil, fmt.Errorf("cvbd: row %d rcept_no shape", i)
		}
		raw, v, unknown := dartCBFace(r.BdFta, r.OvisCrn)
		out = append(out, DartCBDecision{FilingID: r.RceptNo, BoardDate: r.Bddd, Series: r.BdTm, FaceValueRaw: raw, FaceValue: v,
			Unknown: unknown, OverseasFaceRaw: r.OvisFta, OverseasCurrency: r.OvisCrn, OverseasRate: r.OvisSter})
	}
	return out, nil
}

// dartCBFaceToEquity 는 권면총액 ÷ 자기자본을 정확한 유리수로 돌려줌. 권면총액 미상이면 그 사유, 자기자본 결측 · 0 이하면 비율 없음 + 사유.
// 문턱 비교는 하지 않음(D10 66 — 값을 기록에 남기는 용도). 인자는 바꾸지 않음.
func dartCBFaceToEquity(d DartCBDecision, equity *big.Rat) (*big.Rat, string) {
	switch {
	case d.FaceValue == nil:
		return nil, d.Unknown
	case equity == nil:
		return nil, dartCBEquityAbsent
	case equity.Sign() <= 0:
		return nil, dartCBEquityNotPositive
	}
	return new(big.Rat).Quo(new(big.Rat).SetInt(d.FaceValue), equity), ""
}

// dartCBDecisions 는 회사 하나의 기간(YYYYMMDD, 최초접수일 기준 — 가이드) 발행결정을 읽음. 모양 밖 인자는 요청 전에 거절함.
// 호출 상한 · 걸쇠 · status 판정(013 은 그 요청만 확인 불가, 그 밖 비정상 status 는 걸쇠)은 기존 dartJSONBody 경로 그대로임.
func (c *discClient) dartCBDecisions(ctx context.Context, corp, bgn, end string) ([]DartCBDecision, error) {
	const path = "/api/cvbdIsDecsn.json"
	if !dartCorpCodeShape.MatchString(corp) {
		return nil, errors.New("a233: opendart corp code shape")
	}
	for _, d := range []string{bgn, end} {
		if _, err := time.Parse("20060102", d); err != nil || !dartDateShape.MatchString(d) {
			return nil, errors.New("a233: opendart cvbd date shape")
		}
	}
	if bgn > end {
		return nil, errors.New("a233: opendart cvbd range reversed")
	}
	body, err := c.dartJSONBody(ctx, path, url.Values{"corp_code": {corp}, "bgn_de": {bgn}, "end_de": {end}})
	if err != nil {
		return nil, err
	}
	ds, err := parseDartCBDecisions(body, corp)
	if err != nil {
		return nil, discSchema(&c.dart, dartHost+path, err)
	}
	return ds, nil
}
