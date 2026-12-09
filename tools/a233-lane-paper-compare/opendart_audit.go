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
// S6 로트(D10 80 · D10 83 의 1)가 더한 것: 부정은 같은 절 안만 · 「한정감사의견」 꼴 · NFKC + 서식 문자 삭제 · 「적정」 부정은 확인 불가 · 「한정(별도)」 · 「한정(연결)」 은 비적정.
// 판정 편입은 W3c-A(D10 84 사람 회신 3): 레인 B 조립이 사업보고서 감사의견을 읽어 논리 손절 ③ LS1(비적정 → 보유 정리 · 확인 불가 → 미정)에 넘김(assemble_laneb.go · logicstop.go).
// W3c-A 가 이 파일에 더한 것: 당기 표지 「(당기)」 를 NFKC 뒤 찾음(전각 「（당기）」) · 확인 불가에도 「원문 문장」 을 남김(dartAuditUnknownSentence).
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
	dartAuditCurrentAbsent  = "audit_current_row_absent"   // 기간 이름에 「(당기)」가 든 행이 없음
	dartAuditOpinionAbsent  = "audit_opinion_absent"       // 당기 행의 adt_opinion 키가 없거나 공백뿐 · 빈 값(반기 표본)
	dartAuditOpinionUnknown = "audit_opinion_unrecognized" // 당기 의견에 비적정 낱말도 「적정」도 없음 · 또는 「적정」 이 같은 절 안에서 부정됨(D10 80)
)

// dartAuditCurrentMark 는 당기 행 표지임(표본 세 응답의 당기 행 모두 이 글자를 담고, 전기 · 전전기 행은 담지 않음).
// 기간 이름은 NFKC 뒤 이 글자를 찾음(dartAuditIsCurrent) — 전각 괄호 「（당기）」 가 당기 행 없음 → 확인 불가로 새지 않게 함(W3c-A).
const dartAuditCurrentMark = "(당기)"

// dartAuditIsCurrent 는 기간 이름이 당기 행인지 봄(NFKC 뒤 「(당기)」 포함). 괄호 안 띄어쓰기(「( 당기 )」)는 이 규칙 밖임 — 당기 행 없음 → 확인 불가(보고).
func dartAuditIsCurrent(period string) bool {
	return strings.Contains(norm.NFKC.String(period), dartAuditCurrentMark)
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
// 「아니할수없」 은 W3c-A5 가 더함(D10 90 ③ — 「적정의견. 감사범위를 한정하지 아니할 수 없었습니다」 가 통과로 샜음). 용어 꼴 예외의 꼬리 검사(dartAuditTermDenied)도 이 목록을 씀(한 벌).
var dartAuditDoubleNegation = []string{"않을수없", "않으면안", "아니할수없"}

// dartAuditEmphasisNegation 은 「강조사항」 + 부정 어간임 — 뒤 창에서 부정어 · 이중 부정을 세기 전에 지움(D10 88 규칙 3 「「강조사항 없음/아님/아니…」 선삭제」).
// 「강조사항 없음」 은 감사의견을 부정하지 않는 고정 문구라, 남겨 두면 「한정 - 강조사항 없음」 의 「없」 이 「한정」 을 지움. 공백은 이미 지웠으므로 어간까지만 지움
// (참조 구현은 「없\S*」 로 낱말 끝까지 지움 — 꼬리 「음 · 습니다」 에는 부정어가 없어 같음, 붙여 쓴 「강조사항없지않음」 은 갈릴 수 있음). 순서는 참조 정규식의 갈래 순서.
var dartAuditEmphasisNegation = []string{"강조사항없", "강조사항아님", "강조사항아니"}

// dartAuditQualifiedTerms 는 판정 용어 꼴 표지임 — 공백 · 서식 문자를 지운 표기에서 「한정」 바로 뒤가 이 중 하나면 앞 「면제」 · 뒤 창 부정어 · 이중 부정으로 지우지 않고
// 용어 바로 뒤(조사 하나 건너뜀)만 봄(D10 76 「한정의견」, D10 80 「한정감사의견」 — 「한정감사의견을 표명하지 않을 수 없었습니다」 의 이중 부정이 진짜 한정을 지워 통과로 샜음).
// W3c-A4 도 유지함(D10 89 「용어 꼴 규칙은 유지하되, 바로 뒤에 「없음/아님/해당 없음」이 붙은 경우만 예외로 둬라」 — dartAuditQualifiedDenials). W3c-A5 가 예외 넷 · 조사 「을 · 를」 · 예외 뒤 이중 부정 꼬리 검사를 더함(D10 90 — dartAuditTermDenied). 다른 꼴을 더하는 것은 사람 결정.
var dartAuditQualifiedTerms = []string{"의견", "감사의견"}

// 「아님」 은 용어 바로 뒤일 때만 그 용어를 지움(D10 85 의 2 — dartAuditDeniedAfter, 「적정」 쪽은 이 낱말 하나). 「한정」 쪽은 「아님」 이 예외 목록
// dartAuditQualifiedDenials 의 하나이고(D10 83 의 1 · 89 · 90), 「…하지 않을(아니할) 수 없」 류 이중 부정은 목록이 아니라 꼬리 검사(dartAuditTermDenied)가 발동으로 지킴.
// 「아닙니다 · 아니다」 는 못 지움 → 비적정으로 남음(매수 차단 · 보유 정리 쪽).
const dartAuditTermDenial = "아님"

// dartAuditQualifiedDenials 는 「한정의견」 · 「한정감사의견」 꼴을 지우는 용어 바로 뒤 낱말임(D10 89 — 「아님」 에 「없음」 · 「해당없음」 을 더함, 「한정」 쪽에만).
// W3c-A5 가 사람이 준 넷(D10 90 ② — 「없습니다」 · 「해당사항 없음」 · 「표명하지 않」 · 「내지 않」, 공백 지운 꼴)을 더함. 이웃 꼴(「없다」 · 「해당사항없습니다」 · 「표명하지아니」 · 「없지않음」)은
// 예외가 아님(넣는 것은 사람 결정). 「적정」 쪽은 「아님」 그대로(dartAuditDeniedAfter — 「적정의견 없음」 의 판정은 안 바뀜).
// 용어 꼴 판정은 선삭제(dartAuditEmphasisNegation) 전 글자열을 봄 — 「한정의견 강조사항 없음」 의 「없음」 이 용어 바로 뒤로 붙지 않음(발동).
var dartAuditQualifiedDenials = []string{dartAuditTermDenial, "없음", "해당없음", "없습니다", "해당사항없음", "표명하지않", "내지않"}

// dartAuditA4Denials 는 A4 까지의 예외 셋임 — W3c-A5b b1: 이 셋에는 꼬리 검사(이중 부정 · 동사 꼴 뒤 부정어)를 쓰지 않아 A4 와 같은 판정(Manager A5b —
// A5 꼬리 검사가 「적정의견. 한정의견 없음\n않으면 안 되는」 처럼 A4 에서 미발동이던 줄을 새로 발동시켰음).
var dartAuditA4Denials = []string{dartAuditTermDenial, "없음", "해당없음"}

// dartAuditVerbDenials 는 동사 꼴 예외임 — W3c-A5b b2: 예외 끝부터 절 끝까지(선삭제 뒤)에 부정어(dartAuditVerbNegation)가 더 있으면 예외가 아님
// (「한정의견을 표명하지 않을 수가 없었습니다」 · 「…않은 것은 아닙니다」 는 표명했다는 뜻 — A5 가 미발동으로 바꿨던 이중 부정, Manager A5b). 명사 꼴(없습니다 · 해당사항없음)에는 쓰지 않음.
var dartAuditVerbDenials = []string{"표명하지않", "내지않"}

// dartAuditVerbNegation 은 b2 가 세는 부정어임 — 그 밖 갈래 뒤 창(dartAuditNegationAfter)과 따로 둠: 「아닙」 은 「않은 것은 아닙니다」 때문에 이 검사에만 더함(Manager A5b).
var dartAuditVerbNegation = []string{"아니", "아닙", "없", "않"}

// dartAuditTermParticles 는 용어와 「아님」 사이에 올 수 있는 조사임(「적정의견이 아님」 · 「한정 의견이 아님」 의 「이」). 문서 예시는 「이」 뿐이고,
// 「가 · 은 · 는 · 도」 는 「적정의견은 아님」 이 통과로 새지 않게 더함(보고 — Manager 결정 필요). 조사는 하나만 건너뜀.
var dartAuditTermParticles = []string{"이", "가", "은", "는", "도"}

// dartAuditQualifiedParticles 는 「한정」 쪽 조사임 — 목적격 「을 · 를」 을 더함(W3c-A5 E2: 「한정의견을 표명하지 않았습니다」 의 「을」 · 「한정의견(별도)를 …」 의 「를」).
// 조사와 예외를 짝짓지 않음 — 「한정의견을 없음」 같은 비문도 미발동(안 팔 쪽, D10 89 「안 팔아야 할 것을 파는 것」 이 가장 싫음). 「적정」 쪽 조사는 그대로.
var dartAuditQualifiedParticles = append(slices.Clone(dartAuditTermParticles), "을", "를")

// dartAuditQualifiedScopes 는 연결 · 별도 표지임 — 「한정」 바로 뒤(「한정(별도)」 · D10 80)에 붙으면 부정 문맥과 무관하게 비적정(「적정(연결), 한정(별도) - 강조사항 없음」 류).
// 바로 앞(「(별도)한정」 · D10 85 의 1) 규칙은 W3c-A4 가 지움(D10 88 되묻는 줄 ① — 「(연결) 한정(限定)되지 않습니다」 미발동, 그 규칙이 지키던 「(별도)한정 - 강조사항 없음」 은 선삭제가 지킴).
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
// 쉼표 · 하이픈 · 느낌표는 경계가 아님(D10 80 「쉼표·하이픈을 경계로 넣지 않는 판단은 맞다」). 닫는 괄호는 판정 창만 끊고 「원문 문장」 은 끊지 않음(문장 단위 기록 유지).
// 「한정(限定)」 의 묶음은 경계 판정 전에 dartAuditDropGloss 가 걷어냄(W3c-A3).
func dartAuditClauseStop(r rune) bool {
	return strings.ContainsRune(dartAuditSentenceStops, r) || unicode.Is(unicode.Pe, r) && r != '」'
}

// dartAuditStrip 은 원문을 NFKC 로 정규화하고 공백(unicode.IsSpace — strings.Fields 와 같은 기준, NBSP 포함) · 보이지 않는 글자(dartAuditInvisible)를
// 지운 글자열과 각 글자의 원문 바이트 위치, 각 글자 바로 앞에 줄바꿈이 있었는지(nl)를 돌려줌. 위치는 「원문 문장」 을 원문에서 자를 때, nl 은 부정 창을 줄에서 자를 때 씀
// (판정은 공백 없는 글자열이라 「의견\n거절」 도 잡히고, 창 · 문장 경계는 지운 줄바꿈 자리를 그대로 기억함).
// 정규화는 NFKC 경계 조각(시작 글자 + 뒤따르는 결합 글자)마다 함 — 분해된 한글 자모도 합쳐지고, 조각에서 나온 글자는 모두 조각 시작 바이트를 위치로 가짐(D10 80).
// 마지막에 「한정」 바로 뒤 한자 표기 「(限定)」 을 걷어냄(dartAuditDropGloss). 원문 문자열은 바꾸지 않음(기록은 원문 그대로).
func dartAuditStrip(raw string) (rs []rune, at []int, nl []bool) {
	brk := false
	for p := 0; p < len(raw); {
		n := norm.NFKC.NextBoundaryInString(raw[p:], true)
		for _, r := range norm.NFKC.String(raw[p : p+n]) {
			switch {
			case strings.ContainsRune(dartAuditLineBreaks, r):
				brk = true
			case !unicode.IsSpace(r) && !dartAuditInvisible(r):
				rs, at, nl = append(rs, r), append(at, p), append(nl, brk)
				brk = false
			}
		}
		p += n
	}
	return dartAuditDropGloss(rs, at, nl)
}

// dartAuditDropGloss 는 「한정」 바로 뒤 한자 표기 「(限定)」 4글자를 rs · at · nl 에서 같이 지움(D10 86 「「한정(限定)」은 한 낱말을 두 문자 체계로 쓴 것」 ·
// 조건 2 「한자 표기를 걷어낸 결과」). 지운 뒤의 판정(범위 표지 · 판정 용어 꼴 · 12자 창)은 한자 표기가 없는 문장과 같은 글자열을 봄 —
// 경계에서 넘기기만 하면 「한정(限定)의견 없음」 이 용어 꼴 규칙을 건너뛰어 통과로 샜음(W3c-A2 리뷰 M1).
// 걷어내는 조건은 W3c-A2 의 넘김과 같음: NFKC · 공백 지움 뒤 「한정」 바로 뒤가 정확히 「(限定)」. 묶음 글자 하나라도 앞에 줄바꿈이 있으면 걷어내지 않음(줄바꿈은 절 경계).
// 「한정」 마다 한 묶음만 — 「한정(限定)(限定)」 의 둘째 묶음은 남음. 묶음 바로 뒤 글자의 nl 은 그대로이고, at 은 남은 글자의 원문 위치 그대로라 「원문 문장」 은 원문(「(限定)」 포함)에서 자름.
func dartAuditDropGloss(rs []rune, at []int, nl []bool) ([]rune, []int, []bool) {
	w, g := []rune(dartAuditQualifiedWord), []rune(dartAuditQualifiedGloss)
	var ors []rune
	var oat []int
	var onl []bool
	for p := 0; p < len(rs); p++ {
		// 판정 기준은 원래 글자열(rs) — 앞 묶음을 지운 결과로 다시 보지 않으므로 「한정」 하나에 묶음 하나뿐
		if p >= len(w) && p+len(g) <= len(rs) && slices.Equal(rs[p-len(w):p], w) && slices.Equal(rs[p:p+len(g)], g) && !slices.Contains(nl[p:p+len(g)], true) {
			p += len(g) - 1
			continue
		}
		ors, oat, onl = append(ors, rs[p]), append(oat, at[p]), append(onl, nl[p])
	}
	return ors, oat, onl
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

// dartAuditTermDenied 는 「한정의견」 · 「한정감사의견」 꼴(rs[j:] 가 용어부터)이 용어 바로 뒤 예외로 지워지는지 봄(D10 89 · 90 · Manager A5b).
// 옛 예외 셋(dartAuditA4Denials)은 맞기만 하면 참(A4 그대로, b1). 새 예외 넷은 맞은 자리에서 이중 부정이 이어지면(예외 글자 안이나 바로 끝에서 시작) 예외가 아님 —
// 「한정감사의견을 표명하지 않을 수 없었습니다」 는 「표명하지않」 이 맞지만 「않을수없」 이 이어져 발동(D10 88 아홉 줄 · W3c-A5 E3). 꼬리는 창이 아니라 rs 에서 바로 읽음 —
// 창 끝이 이중 부정을 잘라 예외로 새지 않게 함. 동사 꼴 둘은 그 뒤 절 끝까지 부정어가 더 있어도 예외가 아님(b2, dartAuditVerbNegated).
func dartAuditTermDenied(rs []rune, nl []bool, j int) bool {
	from, to := dartAuditDeniedBy(rs, j, dartAuditTermWindow, dartAuditQualifiedParticles, dartAuditQualifiedDenials)
	if from < 0 {
		return false
	}
	if slices.Contains(dartAuditA4Denials, string(rs[from:to])) {
		return true
	}
	tail := string(rs[from:min(to+dartAuditLongest(dartAuditDoubleNegation), len(rs))])
	for _, d := range dartAuditDoubleNegation {
		if k := strings.Index(tail, d); k >= 0 && k <= len(string(rs[from:to])) {
			return false
		}
	}
	return !slices.Contains(dartAuditVerbDenials, string(rs[from:to])) || !dartAuditVerbNegated(rs, nl, to)
}

// dartAuditVerbNegated 는 동사 꼴 예외 끝(rs[to:])부터 절 끝(절 경계 글자 · 줄바꿈 — 그 밖 갈래 뒤 창과 같은 경계)까지 부정어(dartAuditVerbNegation)가 있는지 봄(b2).
// 「강조사항 없음」 류는 세기 전에 건너뜀(선삭제, 줄바꿈을 넘는 꼴은 건너뛰지 않음). 부정어를 찾으면 바로 멈춤.
// 긴 절에서도 선형: 참이면 그 「한정」 이 발동해 판정이 끝나고, 거짓이면 절 끝까지 「않」 이 없으므로 같은 절 뒤쪽에 동사 꼴 예외(「않」 으로 끝남)가 다시 오지 않음 —
// 절마다 끝까지 훑는 일은 많아야 한 번.
func dartAuditVerbNegated(rs []rune, nl []bool, to int) bool {
	for k := to; k < len(rs) && !dartAuditClauseStop(rs[k]) && !nl[k]; {
		if n := dartAuditEmphasisAt(rs[k:]); n > 0 && !slices.Contains(nl[k+1:k+n], true) {
			k += n
			continue
		}
		for _, w := range dartAuditVerbNegation {
			if wr := []rune(w); k+len(wr) <= len(rs) && string(rs[k:k+len(wr)]) == w && !slices.Contains(nl[k+1:k+len(wr)], true) {
				return true
			}
		}
		k++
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
func dartAuditHit(rs []rune, nl []bool, word string) int {
	w := []rune(word)
	var after dartAuditAfterWindow // 「한정」 뒤 창 — 절 하나를 한 번만 훑음(D10 88 규칙 4)
	for i := 0; i+len(w) <= len(rs); i++ {
		if string(rs[i:i+len(w)]) != word {
			continue
		}
		if word != dartAuditQualifiedWord || !dartAuditNegated(rs, nl, i, i+len(w), &after) {
			return i
		}
	}
	return -1
}

// dartAuditNegated 는 rs[i:j](「한정」)가 부정 문맥인지 봄. 갈래는 셋(D10 76 · 80 · 83 · 85 · 88 · 89 · 90):
//   - 「한정(별도)」 · 「한정(연결)」 → 거짓(연결 · 별도 표지가 바로 뒤에 붙은 한정은 지우지 않음, D10 80)
//   - 「한정의견」 · 「한정감사의견」 꼴 → 용어 바로 뒤(조사 하나 건너뜀)가 예외 낱말(dartAuditQualifiedDenials)이고 그 자리에서 이중 부정이 이어지지 않을 때만 참
//     (D10 89 · 90 · Manager A5b, dartAuditTermDenied — 앞 「면제」 는 안 봄, 뒤 부정어는 동사 꼴 예외 뒤 절 끝까지만 봄)
//   - 그 밖 → 앞 창(「정」 까지 12자, 절 경계에서 끊음)에 「면제」, 또는 뒤 창(「한」 부터 절 끝까지, 「강조사항 없음」 류 선삭제 뒤)에
//     「아니 · 아님 · 없 · 않」 이 있고 이중 부정(dartAuditDoubleNegation)이 없으면 참
//
// 절 경계(dartAuditClauseStop · 줄바꿈)를 넘지 않음 — 다른 절의 부정어가 이 절의 「한정」 을 지우지 않게 함.
func dartAuditNegated(rs []rune, nl []bool, i, j int, after *dartAuditAfterWindow) bool {
	// 표지 · 용어는 4자 이하이므로 「한정」 뒤 4자만 봄 — 꼬리 전체를 매번 문자열로 만들면 「한정」 이 많은 긴 문단에서 이차 시간이 됨(S6 리뷰 실측 140k 자 17초)
	rest := string(rs[j:min(j+4, len(rs))])
	for _, s := range dartAuditQualifiedScopes {
		if strings.HasPrefix(rest, s) {
			return false
		}
	}
	for _, t := range dartAuditQualifiedTerms {
		if strings.HasPrefix(rest, t) {
			return dartAuditTermDenied(rs, nl, j)
		}
	}
	lo := max(j-dartAuditNegationWindow, 0)
	for k := i - 1; k >= lo; k-- {
		// k 가 경계 글자이거나 k 와 k+1 사이에 줄바꿈이 있으면 창은 k+1 부터
		if dartAuditClauseStop(rs[k]) || nl[k+1] {
			lo = k + 1
			break
		}
	}
	return dartAuditAny(string(rs[lo:j]), dartAuditNegationBefore) || after.negated(rs, nl, i, j)
}

// dartAuditCleanDenied 는 「적정」 이 하나라도 「적」 부터 12자 안의 「아니 · 거절 · 표명할수없」 이나 용어 바로 뒤 「아님」 으로 부정되는지 봄(D10 80 · 85, 절 경계 없음).
// 하나라도 부정되면 참 — 멀쩡한 「적정」 이 따로 있어도 확인 불가 쪽(「(연결)적정 (별도)적정의견이 아님」 을 통과시키지 않음).
func dartAuditCleanDenied(rs []rune) bool {
	return dartAuditCleanDeniedAt(rs) >= 0
}

// dartAuditCleanDeniedAt 은 부정된 첫 「적정」 의 자리(rune 위치)임, 없으면 -1 — 확인 불가의 「원문 문장」 을 그 자리에서 자르려고 둠.
func dartAuditCleanDeniedAt(rs []rune) int {
	w := []rune(dartAuditCleanWord)
	for i := 0; i+len(w) <= len(rs); i++ {
		if string(rs[i:i+len(w)]) == dartAuditCleanWord &&
			(dartAuditAny(string(rs[i:min(i+dartAuditNegationWindow, len(rs))]), dartAuditCleanNegation) || dartAuditDeniedAfter(rs, i+len(w))) {
			return i
		}
	}
	return -1
}

// dartAuditSentence 는 판정에 쓴 낱말 자리(dartAuditHit 와 같은 자리)가 든 원문 문장 하나를 돌려줌.
func dartAuditSentence(raw, word string) string {
	rs, at, nl := dartAuditStrip(raw)
	i := dartAuditHit(rs, nl, word)
	if i < 0 {
		return ""
	}
	return dartAuditSentenceAt(raw, rs, at, i, utf8.RuneCountInString(word))
}

// dartAuditUnknownSentence 는 확인 불가(낱말 없음 · 「적정」 부정) 의견의 「원문 문장」 임 — 부정된 첫 「적정」 이 든 문장, 없으면 첫 문장(W3c-A 「확인 불가도 원문 문장 보존」).
// 첫 문장은 지운 글자열의 첫 글자가 든 문장임(앞 공백 · 줄바꿈은 건너뜀). 의견이 공백뿐이면 빈 값.
func dartAuditUnknownSentence(raw string) string {
	rs, at, _ := dartAuditStrip(raw)
	if len(rs) == 0 {
		return ""
	}
	if i := dartAuditCleanDeniedAt(rs); i >= 0 {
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
	rs, _, nl := dartAuditStrip(*op)
	if len(rs) == 0 {
		return DartAuditUnconfirmed, "", dartAuditOpinionAbsent
	}
	for _, w := range dartAuditNonCleanWords {
		if dartAuditHit(rs, nl, w) >= 0 {
			return DartAuditNonClean, w, ""
		}
	}
	// 「적정」 이 없거나 부정되면 확인 불가(D10 80) — 부정된 「적정」 을 통과로 두면 「적정의견이 아님」 이 매수 허용으로 샘
	if !strings.Contains(string(rs), dartAuditCleanWord) || dartAuditCleanDenied(rs) {
		return DartAuditUnconfirmed, "", dartAuditOpinionUnknown
	}
	return DartAuditPass, "", ""
}

// dartAuditCurrentVerdict 는 당기 행(기간 이름에 「(당기)」)만 보고 판정함. 당기 행이 여럿이면(삼성 · 다이나믹디자인처럼 기간마다 두 행)
// 하나라도 비적정이면 비적정 → 아니면 하나라도 확인 불가면 확인 불가(모르는 표기가 빈 값보다 우선 — 실제 비적정일 수 있는 쪽을 앞에) →
// 전부 통과일 때만 통과. 전기 · 전전기 행은 판정에 쓰지 않음(원문은 Rows 에 남음).
func dartAuditCurrentVerdict(a DartAudit) DartAuditVerdict {
	v := DartAuditVerdict{Outcome: DartAuditUnconfirmed, FilingID: a.FilingID}
	if len(a.Rows) == 0 {
		v.Unconfirmed = dartAuditRowsAbsent
		return v
	}
	current, absent, unknown := 0, false, false
	for _, r := range a.Rows {
		if !dartAuditIsCurrent(r.Period) {
			continue
		}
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
			absent = true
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
