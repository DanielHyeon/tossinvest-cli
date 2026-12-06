package main

import (
	"fmt"
	"sort"
)

// Form 4 임원 장내매수 클러스터 — 기록 전용(proposal 「보조 신호」). 매수 판정 함수의 입력에 들어가지 않음.
const (
	Form4StatusOK          = "ok"
	Form4StatusUnavailable = "unavailable" // 리포트 표기 「확인 불가」 — 0 건으로 대체하지 않음

	Form4ReasonNoResponse = "form4_no_response"
)

// Form4Transaction 은 Form 4 의 거래 한 줄과 보고자 관계임. Date 는 거래일(YYYY-MM-DD).
type Form4Transaction struct {
	ReporterID        string `json:"reporter_id"` // 보고자 CIK
	IsOfficer         bool   `json:"is_officer"`
	IsDirector        bool   `json:"is_director"`
	IsTenPercentOwner bool   `json:"is_ten_percent_owner"`
	Code              string `json:"transaction_code"`
	Date              string `json:"transaction_date"`
	AccessionNumber   string `json:"accession_number"`
}

// Form4Input 은 회사 하나의 Form 4 거래 목록임. Responded 가 false 면 목록과 무관하게 「확인 불가」.
type Form4Input struct {
	Symbol       string             `json:"symbol"`
	Responded    bool               `json:"responded"`
	Transactions []Form4Transaction `json:"transactions"`
}

// Form4Result 는 클러스터 판정 기록임. Cluster 는 확인 불가면 nil.
type Form4Result struct {
	Symbol      string   `json:"symbol"`
	Status      string   `json:"status"`
	Reason      string   `json:"reason,omitempty"`
	Cluster     *bool    `json:"cluster,omitempty"`
	Reporters   []string `json:"reporters,omitempty"`
	WindowStart string   `json:"window_start,omitempty"`
	WindowEnd   string   `json:"window_end,omitempty"`
}

const (
	form4WindowDays = 30  // 판정일 포함 30일(판정일 − 29일 ~ 판정일)
	form4ClusterMin = 3   // 서로 다른 임원·이사 수
	form4CodeBuy    = "P" // 장내 매수. A(부여)·M(행사)·F(세금 납부) 등은 세지 않음
)

// Form4Cluster 는 asOf(YYYY-MM-DD) 기준 최근 30일 안에 거래 코드 P 로 산 서로 다른 임원·이사가 3명 이상인지 판정함.
// 날짜는 거래일(transactionDate) 기준. 10% 주주만인 보고자는 세지 않음. 응답이 없으면 「확인 불가」로 두고 0 건으로 대체하지 않음.
// asOf 뒤 거래는 미래 정보라 오류.
func Form4Cluster(in Form4Input, asOf string) (Form4Result, error) {
	r := Form4Result{Symbol: in.Symbol}
	end, err := valParseDay("as-of", asOf)
	if err != nil {
		return r, err
	}
	if !in.Responded {
		r.Status, r.Reason = Form4StatusUnavailable, Form4ReasonNoResponse
		return r, nil
	}
	start := end.AddDate(0, 0, -(form4WindowDays - 1))
	seen := map[string]bool{}
	for _, tx := range in.Transactions {
		if tx.ReporterID == "" {
			return r, fmt.Errorf("a233: form 4 transaction %s without reporter", tx.AccessionNumber)
		}
		d, err := valParseDay("form 4 transaction", tx.Date)
		if err != nil {
			return r, err
		}
		if d.After(end) {
			return r, fmt.Errorf("a233: form 4 transaction %s dated %s after as-of %s", tx.AccessionNumber, tx.Date, asOf)
		}
		if tx.Code != form4CodeBuy || d.Before(start) || !(tx.IsOfficer || tx.IsDirector) {
			continue
		}
		seen[tx.ReporterID] = true
	}
	for id := range seen {
		r.Reporters = append(r.Reporters, id)
	}
	sort.Strings(r.Reporters)
	cluster := len(r.Reporters) >= form4ClusterMin
	r.Status, r.Cluster = Form4StatusOK, &cluster
	r.WindowStart, r.WindowEnd = start.Format("2006-01-02"), asOf
	return r, nil
}
