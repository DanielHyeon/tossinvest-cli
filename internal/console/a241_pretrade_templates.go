package console

// a241_pretrade_templates.go — 「사기 전 확인」 화면 마크업. 휴대폰 폭이 먼저임: 한 줄에 칸 하나, 판정이 맨 위.
// 폼은 GET 하나뿐이고 단추는 「확인」 하나(주문 · 매수 단추 없음 — L3 는 사람 결정 뒤).

const preTradeTemplates = `
{{define "pretrade-value"}}{{if .Known}}{{.Text}}{{with .Note}} <small class="muted">{{.}}</small>{{end}}{{else}}<span class="muted">계산 불가 — {{.Note}}</span>{{end}}{{end}}

{{define "pretrade"}}
{{template "head" .}}
<h1>사기 전 확인</h1><span class="status-pill scope">조회 전용</span>
<p class="page-intro aside">사려는 종목이 지금 추격 자리인지, 사면 손절선이 어디인지 봅니다. 이 화면은 읽기만 하고 주문을 내지 않습니다 — 주문은 토스 앱에서 합니다.</p>
{{if .Unwired}}<p class="notice">시세 읽기 seam 미배선 — 이 빌드에서는 시세 · 일봉 칸이 계산 불가로 보입니다.</p>{{end}}
<form method="get" action="/buy-check#pt-verdict" class="pretrade-form" aria-label="사기 전 확인 조회">
<div class="hypothetical-fields">
  <div>
    <label for="pt-symbol">종목 코드</label>
    <input type="text" id="pt-symbol" name="symbol" value="{{.Symbol}}" maxlength="12" autocomplete="off" autocapitalize="characters" spellcheck="false" required aria-describedby="pt-symbol-help{{if .SymbolErr}} pt-symbol-err{{end}}"{{if .SymbolErr}} aria-invalid="true"{{end}}>
    <small id="pt-symbol-help" class="muted">KR 6자리 숫자 · US 영문 티커</small>
    {{with .SymbolErr}}<span id="pt-symbol-err" class="danger" role="alert">{{.}}</span>{{end}}
  </div>
  <div>
    <label for="pt-price">가격 (선택)</label>
    <input type="text" id="pt-price" name="price" value="{{.Price}}" maxlength="32" inputmode="decimal" autocomplete="off" aria-describedby="pt-price-help{{with .Result}}{{if index .Errors "price"}} pt-price-err{{end}}{{end}}">
    <small id="pt-price-help" class="muted">비우면 지금가 · 호가 단위로 내림</small>
    {{with .Result}}{{with index .Errors "price"}}<span id="pt-price-err" class="danger" role="alert">{{.}}</span>{{end}}{{end}}
  </div>
  <div>
    <label for="pt-amount">금액 (선택)</label>
    <input type="text" id="pt-amount" name="amount" value="{{.Amount}}" maxlength="32" inputmode="decimal" autocomplete="off" aria-describedby="pt-amount-help{{with .Result}}{{if index .Errors "amount"}} pt-amount-err{{end}}{{end}}">
    <small id="pt-amount-help" class="muted">KR 은 원 · US 는 달러 — 주 수와 둘 중 하나</small>
    {{with .Result}}{{with index .Errors "amount"}}<span id="pt-amount-err" class="danger" role="alert">{{.}}</span>{{end}}{{end}}
  </div>
  <div>
    <label for="pt-shares">주 수 (선택)</label>
    <input type="text" id="pt-shares" name="shares" value="{{.Shares}}" maxlength="9" inputmode="numeric" autocomplete="off" aria-describedby="pt-shares-help{{with .Result}}{{if index .Errors "shares"}} pt-shares-err{{end}}{{end}}">
    <small id="pt-shares-help" class="muted">정수만(소수 주 없음)</small>
    {{with .Result}}{{with index .Errors "shares"}}<span id="pt-shares-err" class="danger" role="alert">{{.}}</span>{{end}}{{end}}
  </div>
</div>
<p class="pretrade-submit"><button type="submit">확인</button></p>
</form>

{{with .Result}}
<section class="pretrade-verdict" data-verdict="{{if .Caution}}caution{{else}}normal{{end}}" aria-labelledby="pt-verdict">
  <h2 id="pt-verdict">{{.Verdict}} <small class="muted"><code>{{.Symbol}}</code> · {{.Market}}</small></h2>
  {{if .Reasons}}<ul>{{range .Reasons}}<li>{{.}}</li>{{end}}</ul>{{end}}
  {{if .Unjudged}}<p class="muted">판정 못 한 기준(주의로 세지 않음)</p><ul class="muted">{{range .Unjudged}}<li>{{.}}</li>{{end}}</ul>{{end}}
  <p class="muted">주의 기준(ATR 사용 배수 2 이상 · KR 09:00 전 · US 정규장 밖)은 2주 72건 표본에서 나왔고 바뀔 수 있습니다. 이 판정은 아무것도 막지 않습니다.</p>
</section>
{{with $.ReadNote}}<p class="notice">{{.}}</p>{{end}}

<section aria-labelledby="pt-chase">
  <h2 id="pt-chase">추격 자리인가</h2>
  <dl class="pretrade-values">
    <dt>지금가</dt><dd>{{template "pretrade-value" .Last}}</dd>
    <dt>오늘 첫 거래가</dt><dd>{{template "pretrade-value" .FirstTrade}}</dd>
    <dt>오늘 저점</dt><dd>{{template "pretrade-value" .TodayLow}}</dd>
    <dt>저점 대비</dt><dd>{{template "pretrade-value" .Rise}}</dd>
    <dt>ATR14</dt><dd>{{template "pretrade-value" .ATR}}</dd>
    <dt>ATR 사용 배수</dt><dd>{{template "pretrade-value" .Usage}}</dd>
    <dt>추격 한도</dt><dd>{{template "pretrade-value" .ChaseLimit}}</dd>
    <dt>세션</dt><dd>{{template "pretrade-value" .Session}}</dd>
  </dl>
  {{with .ChaseAdvice}}<p class="notice">{{.}}</p>{{end}}
  <p class="muted">추격 한도 = 오늘 저점 + 2 × ATR14(오늘 봉을 뺀 일봉 14개의 평균 폭).{{with $.ReadAt}} 시세 읽은 시각 {{.}}.{{end}}</p>
</section>

<section aria-labelledby="pt-stop">
  <h2 id="pt-stop">사면 손절선은</h2>
  <dl class="pretrade-values">
    <dt>가격</dt><dd>{{template "pretrade-value" .Price}}</dd>
    <dt>처음 손절</dt><dd>{{template "pretrade-value" .Stop}}</dd>
    <dt>본전</dt><dd>{{template "pretrade-value" .BreakEven}}</dd>
    <dt>추적 하한</dt><dd>{{template "pretrade-value" .Trailing}}</dd>
  </dl>
  <p class="{{if .AdoptionWarn}}notice{{else}}aside{{end}}">{{.Adoption}}</p>
</section>

<section aria-labelledby="pt-size">
  <h2 id="pt-size">수량과 금액</h2>
  <dl class="pretrade-values">
    <dt>주 수</dt><dd>{{template "pretrade-value" .Shares}}</dd>
    <dt>총액</dt><dd>{{template "pretrade-value" .Total}}</dd>
    <dt>원화</dt><dd>{{template "pretrade-value" .TotalKRW}}</dd>
  </dl>
  <p class="{{if .CapOver}}notice{{else}}aside{{end}}">{{.CapOnce}}</p>
  <p class="muted">{{.CapDaily}}</p>
</section>

<section aria-labelledby="pt-value">
  <h2 id="pt-value">기업가치 적정가</h2>
  <p class="aside">{{.FairValue}}</p>
</section>
{{end}}
{{template "foot" .}}
{{end}}
`
