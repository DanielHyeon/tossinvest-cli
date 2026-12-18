package console

// a241_pretrade_templates.go — 「사기 전 확인」 화면 마크업 · 스타일. 승인된 시안 그대로임
// (openspec/changes/a241-console-pre-buy-check-and-order/analysis/screens/v3/ — 사람 승인 D1-7 「레이아웃 · 문구 · 다크 대비까지」).
//
// 이 화면만 토스 참고 모양(흰 카드 · 회색 바탕 · 파란 버튼 하나 — 사람 결정 ①)이라 공통 "head" · "style" · "foot" 을 싣지 않고
// 자기 문서를 그림. 스타일은 body[data-screen=buy-check] 아래로만 걸고 공통 토큰(:root)을 건드리지 않음 —
// 다른 콘솔 화면은 바뀌지 않음. 상태 배지는 넷(장 밖 시간 · 추격 자리 — 주황, 판정 못 함 · 추격 신호 없음 — 회색). 폼은 모두 GET 이고 단추는 조회 · 다시 계산 · 다시 조회뿐(주문 단추 없음 — L3 는 사람 결정 뒤).
//
// 시안에서 바꾼 값(대비 4.5:1 · 3:1 미달 — a241_pretrade_style_test.go 가 두 테마를 잼):
// 라이트 --bc-ink3 #6b7684→#66717e · --bc-warn #b25c00→#ac5900 · --bc-field-line #b0b8c1→#828e9d,
// 다크 --bc-blue #5b9bff→#106dff(흰 글자 4.5:1) · --bc-field-line #5a5f68→#626872, 칩 테두리 --bc-line→--bc-field-line.
// 칩 줄은 가로 스크롤 대신 줄바꿈(사람 수정 요청 D1-7).

const preTradeTemplates = `
{{define "pretrade-style"}}
body[data-screen=buy-check]{color-scheme:light dark;--bc-bg:#f2f4f6;--bc-card:#ffffff;--bc-ink:#191f28;--bc-ink2:#4e5968;--bc-ink3:#66717e;--bc-line:#e5e8eb;--bc-field-line:#828e9d;
--bc-blue:#2a6fd9;--bc-on-blue:#ffffff;--bc-warn:#ac5900;--bc-warn-bg:#fff1e0;--bc-warn-line:#f0a347;--bc-muted-bg:#eef0f3;--bc-stop-tag:#c4302b;--bc-stop-tag-bg:#fdecea;--bc-ok-ink:#1f6b4f;--bc-ok-bg:#e3f4ec;
--bc-r:18px;--bc-pad:clamp(18px,5vw,24px);
margin:0;background:var(--bc-bg);color:var(--bc-ink);font-family:system-ui,-apple-system,"Apple SD Gothic Neo","Noto Sans KR",sans-serif;font-size:16px;line-height:1.5;letter-spacing:-.01em}
@media (prefers-color-scheme:dark){body[data-screen=buy-check]{--bc-bg:#101013;--bc-card:#1c1c21;--bc-ink:#f2f3f5;--bc-ink2:#c3c6cc;--bc-ink3:#a1a6ae;--bc-line:#2c2c33;--bc-field-line:#626872;
--bc-blue:#106dff;--bc-on-blue:#ffffff;--bc-warn:#ffb15c;--bc-warn-bg:#33240f;--bc-warn-line:#a86a1e;--bc-muted-bg:#24242a;--bc-stop-tag:#ff8a80;--bc-stop-tag-bg:#3a1c1a;--bc-ok-ink:#7fd4ac;--bc-ok-bg:#16291f}}
[data-screen=buy-check] *{box-sizing:border-box}
[data-screen=buy-check] .num{font-variant-numeric:tabular-nums}
[data-screen=buy-check] :focus-visible{outline:3px solid var(--bc-blue);outline-offset:2px}
[data-screen=buy-check] header{padding:10px var(--bc-pad) 6px}
[data-screen=buy-check] header .bar{display:flex;justify-content:space-between;align-items:center;min-height:44px}
[data-screen=buy-check] header a.back{color:var(--bc-ink2);text-decoration:none;font-size:15px;min-height:44px;display:flex;align-items:center}
[data-screen=buy-check] header h1{font-size:15px;font-weight:600;color:var(--bc-ink3);margin:0}
[data-screen=buy-check] form.search{display:grid;grid-template-columns:1fr auto;gap:8px}
[data-screen=buy-check] form.search label{position:absolute;left:-9999px}
[data-screen=buy-check] form.search input{min-width:0;min-height:48px;border:1px solid var(--bc-field-line);border-radius:14px;background:var(--bc-card);padding:0 14px;font-size:17px;font-weight:600;color:var(--bc-ink)}
[data-screen=buy-check] form.search button,[data-screen=buy-check] .btn{min-height:48px;padding:0 18px;border:0;border-radius:14px;background:var(--bc-blue);color:var(--bc-on-blue);font-size:17px;font-weight:700;font-family:inherit}
[data-screen=buy-check] input::placeholder{color:var(--bc-ink3);font-weight:400}
[data-screen=buy-check] .chips{display:flex;flex-wrap:wrap;gap:8px;padding:10px 0 2px;margin:0;list-style:none}
[data-screen=buy-check] .chips li a{display:flex;align-items:center;gap:6px;min-height:40px;padding:0 12px;border-radius:999px;background:var(--bc-card);color:var(--bc-ink);text-decoration:none;font-size:14px;white-space:nowrap;border:1px solid var(--bc-field-line)}
[data-screen=buy-check] .chips small{color:var(--bc-ink3);font-size:12px}
[data-screen=buy-check] .chips .h{color:var(--bc-ink3);font-size:13px;align-self:center;padding:0 2px 0 4px;white-space:nowrap;flex:none}
[data-screen=buy-check] main{padding:6px var(--bc-pad) 40px;display:grid;gap:12px}
[data-screen=buy-check] .card{background:var(--bc-card);border-radius:var(--bc-r);padding:var(--bc-pad)}
[data-screen=buy-check] .who{display:flex;align-items:baseline;gap:8px;flex-wrap:wrap;margin:0 0 14px}
[data-screen=buy-check] .who b{font-size:22px;font-weight:800;letter-spacing:-.02em}
[data-screen=buy-check] .who span{color:var(--bc-ink3);font-size:14px}
[data-screen=buy-check] .name-miss{margin:-8px 0 14px;color:var(--bc-ink2);font-size:14px}
[data-screen=buy-check] .state{display:inline-flex;align-items:center;gap:6px;padding:6px 12px;border-radius:999px;font-weight:700;font-size:15px}
[data-screen=buy-check] .state.chase,[data-screen=buy-check] .state.offhours{background:var(--bc-warn-bg);color:var(--bc-warn);box-shadow:inset 0 0 0 1px var(--bc-warn-line)}
[data-screen=buy-check] .state.none,[data-screen=buy-check] .state.unknown{background:var(--bc-muted-bg);color:var(--bc-ink2)}
[data-screen=buy-check] .state-why{margin:8px 0 0;color:var(--bc-ink2);font-size:15px}
[data-screen=buy-check] .ticket{margin-top:18px;border-top:1px solid var(--bc-line);padding-top:16px}
[data-screen=buy-check] .ticket .lab{color:var(--bc-ink3);font-size:14px;margin:0}
[data-screen=buy-check] .ticket .buy{font-size:clamp(28px,8.5vw,34px);font-weight:800;letter-spacing:-.03em;margin:2px 0 0;line-height:1.2}
[data-screen=buy-check] .ticket .buy small{font-size:17px;font-weight:700;color:var(--bc-ink2)}
[data-screen=buy-check] .ticket .buy.ask{font-size:22px;color:var(--bc-ink2)}
[data-screen=buy-check] .ticket .basis{margin:4px 0 0;color:var(--bc-ink2);font-size:14px}
[data-screen=buy-check] dl.rows{margin:16px 0 0;display:grid;grid-template-columns:auto 1fr;gap:0}
[data-screen=buy-check] dl.rows dt,[data-screen=buy-check] dl.rows dd{padding:12px 0;border-top:1px solid var(--bc-line);margin:0}
[data-screen=buy-check] dl.rows dt{color:var(--bc-ink2);font-size:15px}
[data-screen=buy-check] dl.rows dd{text-align:right;font-weight:700;font-size:16px}
[data-screen=buy-check] dl.rows dd small{display:block;font-weight:500;color:var(--bc-ink3);font-size:13px}
[data-screen=buy-check] dl.rows dd small.warn{color:var(--bc-warn);font-weight:600}
[data-screen=buy-check] dl.rows dd .ask{font-weight:500;color:var(--bc-ink2)}
[data-screen=buy-check] dl.rows dd.rise{font-weight:600}
[data-screen=buy-check] .tag{display:inline-block;padding:2px 8px;border-radius:6px;font-size:12px;font-weight:700;margin-left:6px;vertical-align:1px}
[data-screen=buy-check] .tag.stop{background:var(--bc-stop-tag-bg);color:var(--bc-stop-tag)}
[data-screen=buy-check] .tag.ok{background:var(--bc-ok-bg);color:var(--bc-ok-ink)}
[data-screen=buy-check] .tag.over{background:var(--bc-warn-bg);color:var(--bc-warn)}
[data-screen=buy-check] .resold{margin:14px 0 0;padding:12px 14px;border-radius:12px;background:var(--bc-warn-bg);color:var(--bc-ink);font-size:15px}
[data-screen=buy-check] .resold b{color:var(--bc-warn)}
[data-screen=buy-check] .sold{margin:14px 0 0;color:var(--bc-ink2);font-size:14px}
[data-screen=buy-check] .fresh{margin:12px 0 0;color:var(--bc-ink3);font-size:13px}
[data-screen=buy-check] .note{margin:0;padding:12px 14px;border-radius:12px;background:var(--bc-muted-bg);color:var(--bc-ink2);font-size:15px}
[data-screen=buy-check] .errors{padding:14px 16px;border-radius:14px;background:var(--bc-stop-tag-bg);color:var(--bc-ink)}
[data-screen=buy-check] .errors p{margin:0 0 6px;font-weight:700}
[data-screen=buy-check] .errors ul{margin:0;padding-left:18px}
[data-screen=buy-check] .errors a{color:var(--bc-stop-tag);font-weight:600}
[data-screen=buy-check] .field-err{margin:6px 0 0;color:var(--bc-stop-tag);font-size:13px;font-weight:600}
[data-screen=buy-check] .pwarn{margin:6px 0 0;color:var(--bc-warn);font-size:13px;font-weight:600}
[data-screen=buy-check] .change h2{font-size:16px;margin:0 0 10px}
[data-screen=buy-check] .change .grid{display:grid;grid-template-columns:1fr 1fr;gap:10px}
[data-screen=buy-check] .change label{display:block;font-size:14px;color:var(--bc-ink2);margin-bottom:4px}
[data-screen=buy-check] .change input[type=text]{width:100%;min-height:48px;border:1px solid var(--bc-field-line);border-radius:12px;background:var(--bc-card);padding:0 12px;font-size:17px;color:var(--bc-ink)}
[data-screen=buy-check] .change fieldset{border:0;padding:0;margin:0 0 10px;display:flex;flex-wrap:wrap;gap:8px}
[data-screen=buy-check] .change fieldset legend{font-size:14px;color:var(--bc-ink2);margin-bottom:4px;padding:0}
[data-screen=buy-check] .change .seg{flex:1;margin:0}
[data-screen=buy-check] .change .seg input{position:absolute;opacity:0}
[data-screen=buy-check] .change .seg span{display:flex;justify-content:center;align-items:center;min-height:44px;border-radius:10px;border:1px solid var(--bc-field-line);font-size:15px;color:var(--bc-ink)}
[data-screen=buy-check] .change .seg input:checked+span{background:var(--bc-ink);color:var(--bc-card);border-color:var(--bc-ink);font-weight:700}
[data-screen=buy-check] .change .seg input:focus-visible+span{outline:3px solid var(--bc-blue);outline-offset:2px}
[data-screen=buy-check] .change .hint{font-size:13px;color:var(--bc-ink3);margin:6px 0 0}
[data-screen=buy-check] .change .btn{width:100%;margin-top:12px}
[data-screen=buy-check] details{background:var(--bc-card);border-radius:var(--bc-r);padding:0 var(--bc-pad)}
[data-screen=buy-check] details summary{min-height:52px;display:flex;align-items:center;justify-content:space-between;font-size:15px;color:var(--bc-ink2);cursor:pointer;list-style:none}
[data-screen=buy-check] details summary::-webkit-details-marker{display:none}
[data-screen=buy-check] details summary::after{content:"펼치기";font-size:13px;color:var(--bc-ink3)}
[data-screen=buy-check] details[open] summary::after{content:"접기"}
[data-screen=buy-check] details dl{display:grid;grid-template-columns:auto 1fr;gap:8px 14px;font-size:14px;color:var(--bc-ink2);margin:0 0 16px}
[data-screen=buy-check] details dd{margin:0;text-align:right;color:var(--bc-ink)}
[data-screen=buy-check] details p{font-size:14px;color:var(--bc-ink2);margin:0 0 16px}
[data-screen=buy-check] details ul.tech{font-size:13px;color:var(--bc-ink2);margin:0 0 16px;padding-left:18px;overflow-wrap:anywhere}
[data-screen=buy-check] .unknown-box p{margin:0 0 12px;color:var(--bc-ink2)}
{{end}}

{{define "pretrade-v"}}{{if .Known}}{{.Text}}{{else}}계산 못 함{{end}}{{end}}

{{define "pretrade-chips"}}{{range .}}<li><a href="/buy-check?symbol={{.Symbol}}">{{if .Name}}{{.Name}} <small>{{.Symbol}}</small>{{else}}{{.Symbol}}{{end}}</a></li>{{end}}{{end}}

{{define "pretrade"}}<!doctype html>
<html lang="ko"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="same-origin">
<title>사기 전 확인 · tossctl console</title>
<style>{{template "pretrade-style"}}</style>{{if .BuyOn}}<style>{{template "pretrade-buy-style"}}</style>{{end}}
</head><body data-screen="buy-check">
<header><div class="bar"><a class="back" href="/">‹ 콘솔</a><h1>사기 전 확인</h1></div>
<form class="search" method="get" action="/buy-check"><label for="symbol">종목 코드</label><input id="symbol" name="symbol" value="{{.Symbol}}" maxlength="12" inputmode="text" autocomplete="off" autocapitalize="characters" spellcheck="false" placeholder="종목 코드" required{{if .SymbolErr}} aria-invalid="true" aria-describedby="symbol-err"{{end}}{{if eq .Focus "symbol"}} autofocus{{end}}><button type="submit">조회</button></form>
{{with .SymbolErr}}<p id="symbol-err" class="field-err">{{.}}</p>{{end}}
{{if or .Held .Recent}}<ul class="chips" aria-label="빠른 조회">{{if .Held}}<li class="h">보유</li>{{template "pretrade-chips" .Held}}{{end}}{{if .Recent}}<li class="h">최근</li>{{template "pretrade-chips" .Recent}}{{end}}</ul>{{end}}
</header><main>
{{if .Errors}}<div class="errors" role="alert"><p>입력을 확인해 주세요</p><ul>{{range .Errors}}<li><a href="#{{.ID}}">{{.Label}}: {{.Text}}</a></li>{{end}}</ul></div>{{end}}
{{if and .Unwired (not .Result)}}<p class="note">이 콘솔은 시세를 읽도록 연결되어 있지 않아요.</p>{{end}}
{{with .Result}}
<section class="card" aria-labelledby="who"><p class="who" id="who"><b>{{if $.Name}}{{$.Name}}{{else}}{{.Symbol}}{{end}}</b><span>{{if $.Name}}{{.Symbol}} · {{end}}{{$.MarketLabel}}{{if .Session.Known}} · {{.Session.Text}}{{end}}</span></p>
{{if not $.Name}}<p class="name-miss">종목 이름을 읽지 못했어요 — 코드를 다시 확인하세요</p>{{end}}
<span class="state {{.State}}">{{.StateLabel}}</span><p class="state-why">{{range .Why}}{{if .Strong}}<b class="num">{{.Text}}</b>{{else}}{{.Text}}{{end}}{{end}}</p>
{{if and (eq .State "offhours") .ChaseLine}}<p class="state-why">{{range .ChaseLine}}{{if .Strong}}<b class="num">{{.Text}}</b>{{else}}{{.Text}}{{end}}{{end}}</p>{{end}}
{{if eq .State "unknown"}}<div class="ticket unknown-box">{{with .Advice}}<p>{{.}}</p>{{end}}
<form method="get" action="/buy-check"><input type="hidden" name="symbol" value="{{.Symbol}}"><button class="btn" type="submit">다시 조회</button></form></div>
<p class="fresh num">시도한 시각 {{$.Tried}} (한국 시간)</p></section>
{{else}}<div class="ticket"><p class="lab">살 가격</p>
{{if .Price.Known}}<p class="buy num">{{.Price.Text}} <small>{{.PriceSuffix}}</small></p><p class="basis">{{.Price.Note}}</p>{{else}}<p class="buy ask">{{.Price.Note}}</p>{{end}}
<dl class="rows"><dt>손절선</dt><dd class="num">{{if .Stop.Known}}{{.Stop.Text}}<span class="tag stop">{{.StopTag}}</span>{{with .StopNote}}<small>{{.}}</small>{{end}}{{else}}<span class="ask">{{.Stop.Note}}</span>{{end}}{{if .AdoptionWarn}}<small class="warn">{{.Adoption}}</small>{{end}}</dd>
<dt>수량</dt><dd class="num">{{if .Total.Known}}{{.Shares.Text}} · {{.Total.Text}}{{if ne .Market "KR"}}{{if .TotalKRW.Known}} ({{.TotalKRW.Text}}){{end}}{{end}}{{with .CapTag}}<span class="tag {{if $.Result.CapOver}}over{{else}}ok{{end}}">{{.}}</span>{{end}}{{else}}<span class="ask">{{.Total.Note}}</span>{{end}}<small>{{.CapNote}}</small></dd>
{{if .Trailing.Known}}<dt>오르면</dt><dd class="num rise">{{.Trailing.Text}}<small>{{.Trailing.Note}}</small></dd>{{end}}</dl>
{{with .Resold}}{{if .Warn}}<p class="resold num">이 종목을 <b>{{.Date}}</b>에 <b>{{.Price}}</b>에 팔았어요. 지금 사면 판 값보다 비싸게 다시 사는 거예요.</p>{{else}}<p class="sold num">최근 매도: {{.Date}} {{.Price}}</p>{{end}}{{end}}
<p class="fresh num">{{$.QuoteAt}} 시세 기준 (한국 시간)</p>{{with $.ReadNote}}<p class="fresh">{{.}}</p>{{end}}{{if $.BuyOn}}{{template "pretrade-buy-go" $}}{{end}}</div></section>
<section class="card change" aria-labelledby="chg"><h2 id="chg">가격 · 수량 바꾸기</h2>
<form method="get" action="/buy-check"><input type="hidden" name="symbol" value="{{.Symbol}}">
<fieldset><legend>수량 입력 방식</legend><label class="seg"><input type="radio" name="by" value="shares"{{if ne $.By "amount"}} checked{{end}}><span>주 수</span></label><label class="seg"><input type="radio" name="by" value="amount"{{if eq $.By "amount"}} checked{{end}}><span>금액</span></label></fieldset>
<div class="grid"><div><label for="p">가격</label><input type="text" id="p" name="price" value="{{$.Price}}" maxlength="32" inputmode="decimal" autocomplete="off" placeholder="{{.PricePlaceholder}}" aria-describedby="p-hint{{if $.PriceErr}} p-err{{end}}{{if .PriceWarn}} p-warn{{end}}"{{if $.PriceErr}} aria-invalid="true"{{end}}{{if eq $.Focus "p"}} autofocus{{end}}>
{{with $.PriceErr}}<p id="p-err" class="field-err">{{.}}</p>{{end}}{{with .PriceWarn}}<p id="p-warn" class="pwarn">{{.}}</p>{{end}}</div>
<div><label for="q">주 수 또는 금액{{if ne .Market "KR"}}(달러){{end}}</label><input type="text" id="q" name="qty" value="{{$.Qty}}" maxlength="32" inputmode="decimal" autocomplete="off"{{if $.QtyErr}} aria-invalid="true" aria-describedby="q-err"{{end}}{{if eq $.Focus "q"}} autofocus{{end}}>
{{with $.QtyErr}}<p id="q-err" class="field-err">{{.}}</p>{{end}}</div></div>
<p class="hint" id="p-hint">{{.PriceHint}}</p><button class="btn" type="submit">다시 계산</button></form></section>
{{end}}
<details><summary>숫자의 근거</summary><dl class="num"><dt>지금가</dt><dd>{{template "pretrade-v" .Last}}</dd><dt>오늘 저점</dt><dd>{{template "pretrade-v" .TodayLow}}</dd><dt>오늘 첫 거래가</dt><dd>{{template "pretrade-v" .FirstTrade}}</dd><dt>하루 평균 움직임</dt><dd>{{if .ATR.Known}}{{.ATR.Text}} (최근 14일){{else}}계산 못 함{{end}}</dd><dt>추격 한도</dt><dd>오늘 저점 + 평균 움직임 × 2</dd><dt>본전</dt><dd>엔진과 같은 비용 계산</dd><dt>기준</dt><dd>2배 · 오전 9시 전은 72건 표본 값</dd></dl>
{{with .ResoldNote}}<p>{{.}}</p>{{end}}<p>최근 확인한 종목은 콘솔을 다시 켜면 비워져요.</p>
{{if .Tech}}<p>기술 정보</p><ul class="tech">{{range .Tech}}<li>{{.}}</li>{{end}}</ul>{{end}}</details>
{{end}}
<details><summary>기업가치 적정가</summary><p>아직 연결하지 않았어요. 재무 자료를 붙이면 여기에 보여 드려요.</p></details>
<details><summary>이 화면의 경계</summary><p>{{if .BuyOn}}이 화면에서는 지정가 매수만 할 수 있어요. 「매수」 뒤 확인 화면에서 「확정」을 눌러야 주문이 나가요. 1회 300만 원 · 하루 5,000만 원까지이고, 매도 · 정정 · 취소는 토스 앱에서 합니다.{{else}}이 화면은 조회만 해요. 주문은 토스 앱에서 합니다.{{end}}</p></details>
</main></body></html>{{end}}

{{define "pretrade-buy-style"}}
[data-screen=buy-check] form.buy-go{margin:16px 0 0}
[data-screen=buy-check] form.buy-go .btn,[data-screen=buy-check] form.go .btn{width:100%}
[data-screen=buy-check] .buy-note{margin:14px 0 0;color:var(--bc-ink2);font-size:14px}
[data-screen=buy-check] .blocked{margin:16px 0 0;padding:12px 14px;border-radius:12px;background:var(--bc-stop-tag-bg);color:var(--bc-ink);font-weight:600;font-size:15px}
[data-screen=buy-check] .btn[disabled]{background:var(--bc-muted-bg);color:var(--bc-ink2);width:100%;margin-top:12px}
[data-screen=buy-check] form.go{margin:16px 0 0}
[data-screen=buy-check] .result p{margin:8px 0 0;color:var(--bc-ink2);font-size:15px}
[data-screen=buy-check] .result a{color:var(--bc-blue);font-weight:600}
{{end}}

{{define "pretrade-buy-go"}}{{if .BuyPeerOK}}{{with .Result}}{{if and .Ticket.Price .Ticket.Shares}}<form method="post" action="/buy-check/preview" class="buy-go"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="symbol" value="{{.Symbol}}"><input type="hidden" name="price" value="{{$.Price}}"><input type="hidden" name="by" value="{{$.By}}"><input type="hidden" name="qty" value="{{$.Qty}}"><button class="btn" type="submit">매수</button></form>{{with $.MaxShares}}<p class="buy-note">{{.}}</p>{{end}}{{else}}<p class="buy-note">살 가격과 주 수를 정하면 「매수」를 누를 수 있어요.</p>{{end}}{{end}}{{else}}<p class="buy-note">{{.BuyNote}}</p>{{end}}{{end}}

{{define "pretrade-confirm"}}<!doctype html>
<html lang="ko"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="same-origin">
<title>주문 확인 · tossctl console</title>
<style>{{template "pretrade-style"}}</style><style>{{template "pretrade-buy-style"}}</style>
</head><body data-screen="buy-check">
<header><div class="bar"><a class="back" href="/buy-check?symbol={{.Symbol}}">‹ 다시 보기</a><h1>주문 확인</h1></div></header><main>
<section class="card" aria-labelledby="who"><p class="who" id="who"><b>{{if .Name}}{{.Name}}{{else}}{{.Symbol}}{{end}}</b><span>{{if .Name}}{{.Symbol}} · {{end}}{{.MarketLabel}}</span></p>
{{with .Result}}<span class="state {{.State}}">{{.StateLabel}}</span><p class="state-why">{{range .Why}}{{if .Strong}}<b class="num">{{.Text}}</b>{{else}}{{.Text}}{{end}}{{end}}</p>
{{if and (eq .State "offhours") .ChaseLine}}<p class="state-why">{{range .ChaseLine}}{{if .Strong}}<b class="num">{{.Text}}</b>{{else}}{{.Text}}{{end}}{{end}}</p>{{end}}
<div><dl class="rows"><dt>지정가</dt><dd class="num">{{if $.PriceText}}{{$.PriceText}}{{else}}<span class="ask">{{.Price.Note}}</span>{{end}}</dd>
<dt>수량</dt><dd class="num">{{if $.SharesText}}{{$.SharesText}}{{else}}<span class="ask">{{.Shares.Note}}</span>{{end}}</dd>
<dt>총액</dt><dd class="num">{{if $.TotalText}}{{$.TotalText}}{{else}}<span class="ask">{{.Total.Note}}</span>{{end}}</dd>
<dt>손절선</dt><dd class="num">{{if .Stop.Known}}{{.Stop.Text}}<span class="tag stop">{{.StopTag}}</span>{{with .StopNote}}<small>{{.}}</small>{{end}}{{else}}<span class="ask">{{.Stop.Note}}</span>{{end}}{{if .AdoptionWarn}}<small class="warn">{{.Adoption}}</small>{{end}}</dd>
<dt>상한</dt><dd class="num">1회 300만 원<small>{{if $.SpentLine}}{{$.SpentLine}}{{else}}오늘 콘솔 주문 금액을 읽지 못했어요{{end}}</small></dd></dl>
{{with .PriceWarn}}<p class="pwarn">{{.}}</p>{{end}}
<p class="fresh num">{{$.QuoteAt}} 시세 기준 (한국 시간)</p></div>{{end}}
{{with .TradingNote}}<p class="buy-note">{{.}}</p>{{end}}
{{if .Ticket}}<form method="post" action="/buy-check/confirm" class="go"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="ticket" value="{{.Ticket}}"><input type="hidden" name="symbol" value="{{.Symbol}}"><input type="hidden" name="price" value="{{.FormPrice}}"><input type="hidden" name="qty" value="{{.FormQty}}"><input type="hidden" name="side" value="buy"><input type="hidden" name="type" value="limit"><button class="btn" type="submit">{{.Button}}</button></form>
<p class="buy-note">「확정」을 누르면 바로 주문이 나가요. 이 확인은 5분 동안 한 번만 쓸 수 있어요.</p><p class="buy-note">같은 종목 · 가격 · 수량으로 10분 안에 다시 주문하면 중복으로 보고 한 번만 나가요.</p>
{{else}}<p class="blocked" role="alert">{{.Blocked}}</p>{{with .MaxShares}}<p class="buy-note">{{.}}</p>{{end}}<button class="btn" type="button" disabled>{{if .Button}}{{.Button}}{{else}}확정{{end}}</button>{{end}}
</section></main></body></html>{{end}}

{{define "pretrade-result"}}<!doctype html>
<html lang="ko"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="same-origin">
<title>주문 결과 · tossctl console</title>
<style>{{template "pretrade-style"}}</style><style>{{template "pretrade-buy-style"}}</style>
</head><body data-screen="buy-check">
<header><div class="bar"><a class="back" href="/buy-check{{with .Symbol}}?symbol={{.}}{{end}}">‹ 사기 전 확인</a><h1>주문 결과</h1></div></header><main>
<section class="card result" role="status"><p class="who"><b>{{.Title}}</b></p>{{with .Number}}<p>주문 번호 <b class="num">{{.}}</b></p>{{end}}{{range .Lines}}<p>{{.}}</p>{{end}}</section>
</main></body></html>{{end}}
`
