#!/usr/bin/env python3
"""a241 L3 변이 하네스 — 콘솔 지정가 매수의 거부 갈래 · 순서 · 경계를 하나씩 끄고 선택 시험을 돌린 뒤 되돌림.

쓰는 법(워크트리 루트에서): python3 -I <이 파일> <워크트리 루트> <결과 tsv> [변이 id,…]
- 변이 하나는 (파일, old, new) 바꿈 목록. old 가 정확히 한 번 있어야 적용(아니면 INVALID — 결과 아님).
- 판정: rc!=0 이고 출력에 「panic:」 이 없으면 CAUGHT, panic 이면 PANIC(잡힌 것 아님), 빌드 실패는 INVALID, rc==0 이면 SURVIVED.
- 첫 판 전에 무변이 대조군(세 묶음)이 GREEN 이어야 시작. 끝에 원본 sha256 이 시작과 같은지 단언.
- go test 는 메모리 상한(systemd-run scope, 6G) · -timeout 30m 안에서. 디스크 여유를 시작 · 10개마다 · 끝에 기록, 20 GB 미만이면 시작하지 않음.
- 실주문 · 실 API 0: 선택 시험은 지어낸 창구 · 로컬 httptest 뿐.
"""
import hashlib
import os
import subprocess
import sys

ROOT = sys.argv[1]
OUT = sys.argv[2]
ONLY = set(sys.argv[3].split(",")) if len(sys.argv) > 3 else None

C = "internal/console/a241_buy_order.go"
H = "internal/console/a241_pretrade_http.go"
S = "internal/console/static_test.go"
T = "cmd/tossctl/a241_console_buy.go"
G = "internal/config/a241_console_buy_order.go"
P = "internal/console/a241_pretrade.go"
V = "cmd/tossctl/console.go"
TM = "internal/console/a241_pretrade_templates.go"

CONSOLE = (["./internal/console/"], "A241|TestEveryStateChanging|TestNoRouteNames|TestEveryCapability|TestTheSeamsWith|TestTheTabsAdd|TestNoCapabilityReaches")
TOSSCTL = (["./cmd/tossctl/"], "A241")
CONFIG = (["./internal/config/"], "A241")

M = []


def mut(mid, desc, group, *edits):
    M.append((mid, desc, group, list(edits)))


# --- 확정(handleBuyConfirm) 거부 갈래 ---------------------------------------------------
mut("X01", "토글 검사 끔", CONSOLE, (C, "\tif !s.Enabled {\n", "\tif false {\n"))
mut("X02", "peer 허용 목록 판정 끔", CONSOLE, (C, "\tif !allowed {\n", "\tif !allowed && false {\n"))
mut("X03", "빈 목록 = 아무 peer", CONSOLE, (C, "\t\treturn peer.IsLoopback(), nil\n", "\t\treturn true, nil\n"))
mut("X04", "목록 일치를 늘 참으로", CONSOLE, (C, "\t\tif addr.Unmap() == peer {\n", "\t\tif addr.Unmap() == peer || true {\n"))
mut("X05", "목록의 IP 아닌 값을 건너뜀", CONSOLE,
    (C, "\t\t\treturn false, fmt.Errorf(\"주문 peer 목록의 %q 는 IP 주소가 아님\", raw)\n", "\t\t\tcontinue\n"))
mut("X06", "목록 오류를 허용으로", CONSOLE,
    (C, "\t\treturn s, true, false, addr.String(), \"주문 허용 기기 설정이 틀려 주문하지 않았어요.\"\n",
     "\t\treturn s, true, true, addr.String(), \"\"\n"))
mut("X07", "실계좌 검증 중 거부 끔", CONSOLE, (C, "\tif hold, _ := c.verifyHold(now); hold {\n", "\tif false {\n"))
mut("X08", "표지 1회용 아님(used 표시 안 함)", CONSOLE, (C, "\tt.used = true\n", ""))
mut("X09", "이미 사용 검사 끔", CONSOLE, (C, "\tcase t.used:\n", "\tcase false:\n"))
mut("X10", "만료 검사 끔", CONSOLE,
    (C, "\tif now.Sub(t.issued) >= buyTicketTTL {\n\t\treturn *t, \"확인 표지가 만료", "\tif false {\n\t\treturn *t, \"확인 표지가 만료"))
mut("X11", "만료 경계 >= → >", CONSOLE,
    (C, "\tif now.Sub(t.issued) >= buyTicketTTL {\n\t\treturn *t, \"확인 표지가 만료", "\tif now.Sub(t.issued) > buyTicketTTL {\n\t\treturn *t, \"확인 표지가 만료"))
mut("X12", "표지 거부 문장 무시", CONSOLE, (C, "\tif bad != \"\" {\n", "\tif false {\n"))
mut("X13", "매수 · 지정가 검사 끔", CONSOLE,
    (C, "\tif r.PostFormValue(\"side\") != \"buy\" || r.PostFormValue(\"type\") != \"limit\" {\n", "\tif false {\n"))
mut("X14", "주문 종류 검사 뺌(방향만)", CONSOLE,
    (C, " || r.PostFormValue(\"type\") != \"limit\" {\n", " {\n"))
mut("X15", "해시 검사 끔", CONSOLE, (C, "ticket.totalKRW, ticket.key) != ticket.hash {\n", "ticket.totalKRW, ticket.key) == \"never\" {\n"))
mut("X16", "해시에서 가격 뺌", CONSOLE, (C, "\t\tpriceText, strconv.FormatInt(shares, 10)", "\t\tstrconv.FormatInt(shares, 10)"))
mut("X17", "해시에서 수량 뺌", CONSOLE, (C, "\t\tpriceText, strconv.FormatInt(shares, 10), ", "\t\tpriceText, "))
mut("X18", "종목명 없음 검사 끔(확정)", CONSOLE, (C, "\tif strings.TrimSpace(ticket.name) == \"\" {\n", "\tif false {\n"))
mut("X19", "시장 검사 끔", CONSOLE,
    (C, "\tif ticket.market != verifylive.MarketKR && ticket.market != verifylive.MarketUS {\n", "\tif false {\n"))
mut("X20", "안전 기준 검사 끔(확정)", CONSOLE, (C, "\tif gaps := buySafetyGaps(run.result); len(gaps) > 0 {\n", "\tif gaps := buySafetyGaps(run.result); false && len(gaps) > 0 {\n"))
mut("X21", "수량 글자 규칙 뺌", CONSOLE,
    (C, "\tif !deskSharesPattern.MatchString(qtyText) || ticket.shares <= 0 {\n", "\tif ticket.shares <= 0 {\n"))
mut("X22", "호가 단위 검사 끔", CONSOLE,
    (C, "ptFloorTick(ticket.price, ticket.market).Cmp(ticket.price) != 0 {\n", "false {\n"))
# X23(지금 환율 없으면 표지 값으로)은 D1-9 뒤 빠짐 — 환율 없음은 안전 기준(D17)이 먼저 막아 그 갈래는 닿지 않는 nil 방어가 됨(동등 변이).
mut("X24", "지금 환율이 높아도 표지 값", CONSOLE, (C, "\tif fresh.IsInt64() && fresh.Int64() > krw {\n", "\tif false {\n"))
mut("X25", "1회 상한 경계 > → >=", CONSOLE, (C, "\tif krw > preTradeOnceCapKRW {\n", "\tif krw >= preTradeOnceCapKRW {\n"))
mut("X26", "1회 상한 끔(확정)", CONSOLE, (C, "\tif krw > preTradeOnceCapKRW {\n", "\tif false {\n"))
mut("X27", "하루 상한 경계 > → >=(확정)", CONSOLE,
    (C, "\tif spent+krw > preTradeDailyCapKRW {\n\t\trefuse(", "\tif spent+krw >= preTradeDailyCapKRW {\n\t\trefuse("))
mut("X28", "하루 상한 끔(확정)", CONSOLE, (C, "\tif spent+krw > preTradeDailyCapKRW {\n\t\trefuse(", "\tif false {\n\t\trefuse("))
mut("X29", "기록 읽기 실패 무시(확정)", CONSOLE,
    (C, "\tif err != nil {\n\t\trefuse(http.StatusServiceUnavailable, \"오늘 콘솔 주문 기록을 읽지 못해",
     "\tif false {\n\t\trefuse(http.StatusServiceUnavailable, \"오늘 콘솔 주문 기록을 읽지 못해"))
mut("X30", "budget 결속 확인 끔(확정)", CONSOLE,
    (C, "\tif err != nil {\n\t\trefuse(http.StatusServiceUnavailable, \"계정 공유 호출 한도", "\tif false {\n\t\trefuse(http.StatusServiceUnavailable, \"계정 공유 호출 한도"))
mut("X31", "발주 전 기록 실패 무시", CONSOLE,
    (C, "\tif err := c.buyAppend(attempt); err != nil {\n\t\tc.buyResult(w, http.StatusServiceUnavailable, \"기록을 남기지 못해",
     "\tif err := c.buyAppend(attempt); false && err != nil {\n\t\tc.buyResult(w, http.StatusServiceUnavailable, \"기록을 남기지 못해"))
# --- 순서 변이 -----------------------------------------------------------------------
PRE_AUDIT = ("\t// 발주 전 기록 — 실패면 내지 않음(기록 없는 주문 금지, D6-8).\n\tattempt.Result, attempt.Why = buyResultSubmitting, \"\"\n"
             "\tif err := c.buyAppend(attempt); err != nil {\n\t\tc.buyResult(w, http.StatusServiceUnavailable, \"기록을 남기지 못해 주문하지 않았어요\", \"아무것도 전송되지 않았어요.\")\n\t\treturn\n\t}\n")
mut("X32", "순서: 발주 전 기록을 발주 뒤로", CONSOLE,
    (C, PRE_AUDIT, ""),
    (C, "\tcancelSubmit()\n", "\tcancelSubmit()\n" + PRE_AUDIT.replace("\t// 발주 전 기록 — 실패면 내지 않음(기록 없는 주문 금지, D6-8).\n", "")))
READY = ("\treadyCtx, cancelReady := context.WithTimeout(r.Context(), buyReadyTimeout)\n\terr = c.opts.BuyLimit.Ready(readyCtx)\n\tcancelReady()\n"
         "\tif err != nil {\n\t\trefuse(http.StatusServiceUnavailable, \"계정 공유 호출 한도(rate budget)에 연결되지 않아 주문하지 않았어요\", \"엔진 손절 호출을 밀어내지 않도록 이 연결 없이는 내지 않아요. 아무것도 전송되지 않았어요.\")\n\t\treturn\n\t}\n")
mut("X33", "순서: budget 확인을 발주 전 기록 뒤로", CONSOLE,
    (C, READY, ""),
    (C, "\tsubmitCtx, cancelSubmit :=", READY + "\tsubmitCtx, cancelSubmit :="))
mut("X34", "순서: 하루 누적 검사를 발주 뒤로(검사 자체 없앰과 같음)", CONSOLE,
    (C, "\tif spent+krw > preTradeDailyCapKRW {\n\t\trefuse(", "\tif false && spent+krw > preTradeDailyCapKRW {\n\t\trefuse("))
# --- 결과 처리 -----------------------------------------------------------------------
mut("X35", "게이트가 막은 결과를 브로커 오류로", CONSOLE, (C, "\tcase !receipt.Sent:\n", "\tcase false:\n"))
mut("X36", "브로커 오류 원문을 화면에", CONSOLE,
    (C, "\t\tdetail = []string{\"토스 앱에서 접수됐는지 먼저 확인하세요. 확인하기 전에 같은 주문을 다시 내지 마세요.\",\n\t\t\t\"이 주문은 오늘 콘솔 주문 금액에 들어가요(접수됐을 수 있어서).\"}\n",
     "\t\tdetail = []string{submitErr.Error()}\n"))
mut("X37", "결과 기록 실패를 숨김", CONSOLE, (C, "\t\ttitle = title + \" — 접수됐지만 기록 실패\"\n", ""))
# --- 하루 누적 셈(buySpentOn) ------------------------------------------------------------
mut("X38", "결과 없는 발주를 세지 않음", CONSOLE, (C, "\tfor key, krw := range open {\n\t\tcount(key, krw)\n\t}\n", "\tfor range open {\n\t}\n"))
mut("X39", "결과 모름을 다시 누적에서 뺌", CONSOLE,
    (C, "\t\tcase buyResultAccepted, buyResultBrokerError:\n", "\t\tcase buyResultAccepted:\n"),
    (C, "\t\tcase buyResultNotSent, buyResultBrokerRefused:\n", "\t\tcase buyResultNotSent, buyResultBrokerRefused, buyResultBrokerError:\n"))
mut("X40", "날짜 거름 뺌", CONSOLE, (C, "\t\tif l.Day != day {\n\t\t\tcontinue\n\t\t}\n", ""))
mut("X41", "못 읽는 줄 건너뜀", CONSOLE,
    (C, "\t\tif err := dec.Decode(&l); err != nil {\n\t\t\treturn 0,", "\t\tif err := dec.Decode(&l); err != nil {\n\t\t\tcontinue\n\t\t}\n\t\tif err := error(nil); err != nil {\n\t\t\treturn 0,"))
mut("X42", "모르는 칸 허용", CONSOLE, (C, "\t\tdec.DisallowUnknownFields()\n", ""))
mut("X43", "거부 줄도 누적에 셈", CONSOLE, (C, "\t\tcase buyResultAccepted, buyResultBrokerError:\n", "\t\tcase buyResultAccepted, buyResultBrokerError, buyResultRejected:\n"))
mut("X44", "날짜를 UTC 로", CONSOLE, (C, "\tkst := now.In(ptKST)\n", "\tkst := now.UTC()\n"))
# --- 확인 화면(preview) ---------------------------------------------------------------
mut("X45", "확인: 안전 기준 미확인에도 표지", CONSOLE, (C, "\tcase len(gaps) > 0:\n\t\tpage.Blocked = buySafetyText(gaps)\n", "\tcase false:\n\t\tpage.Blocked = buySafetyText(gaps)\n"))
mut("X46", "확인: 종목명 없음에도 표지", CONSOLE, (C, "\tcase run.name == \"\":\n", "\tcase false:\n"))
mut("X47", "확인: 1회 초과에도 표지", CONSOLE, (C, "\tcase tk.CapOver:\n", "\tcase false:\n"))
mut("X48", "확인: trading 게이트 꺼져도 표지", CONSOLE, (C, "\tcase !settings.TradingOpen:\n\t\tpage.Blocked", "\tcase false:\n\t\tpage.Blocked"))
mut("X49", "확인: budget 결속 확인 끔", CONSOLE,
    (C, "\t\tif err != nil {\n\t\t\tpage.Blocked = \"계정 공유 호출 한도", "\t\tif err != nil && false {\n\t\t\tpage.Blocked = \"계정 공유 호출 한도"))
mut("X50", "확인: 하루 초과에도 표지", CONSOLE, (C, "\tcase spent+tk.TotalKRW.Int64() > preTradeDailyCapKRW:\n", "\tcase false:\n"))
mut("X51", "GET: 꺼져도 매수 단추", CONSOLE, (H, "\t_, on, peerOK, _, why := c.buySettings(r)\n\tif !on {\n\t\treturn\n\t}\n",
                                           "\t_, on, peerOK, _, why := c.buySettings(r)\n\t_ = on\n"))
mut("X52", "GET: peer 밖에도 단추", CONSOLE, (H, "\tpage.BuyOn, page.BuyPeerOK, page.CSRF = true, peerOK, c.csrf\n", "\tpage.BuyOn, page.BuyPeerOK, page.CSRF = true, true, c.csrf\n"))
# --- 정적 검사 예외 --------------------------------------------------------------------
mut("X53", "「buy」 예외에서 CSRF 조건 뺌", CONSOLE,
    (S, "\t\tif verb == \"buy\" && consoleBuyLimitRoutes[r.Path] && r.CSRFGated {\n", "\t\tif verb == \"buy\" && consoleBuyLimitRoutes[r.Path] {\n"))
mut("X54", "「buy」 예외를 접두로", CONSOLE,
    (S, "\t\tif verb == \"buy\" && consoleBuyLimitRoutes[r.Path] && r.CSRFGated {\n",
     "\t\tif verb == \"buy\" && strings.HasPrefix(r.Path, \"/buy-check/\") && r.CSRFGated {\n"))
# --- 적대 리뷰 뒤 수리 ------------------------------------------------------------------
mut("X55", "거부 줄 상한 끔", CONSOLE, (C, "\tif today >= buyLedgerRejectCap {\n", "\tif today < 0 {\n"))
mut("X56", "셈하는 줄의 금액 상한 검사 끔", CONSOLE,
    (C, "\t\tif (l.Result == buyResultSubmitting || l.Result == buyResultAccepted || l.Result == buyResultBrokerError) && l.TotalKRW > preTradeDailyCapKRW {\n", "\t\tif false {\n"))
mut("X57", "확정 줄 세우기(TryLock → Lock)", CONSOLE,
    (C, "\tif !c.buyMu.TryLock() {\n", "\tc.buyMu.Lock()\n\tif false {\n"))
mut("X58", "거부 줄 금액 상한을 모든 줄에", CONSOLE,
    (C, "\t\tif (l.Result == buyResultSubmitting || l.Result == buyResultAccepted || l.Result == buyResultBrokerError) && l.TotalKRW > preTradeDailyCapKRW {\n",
     "\t\tif l.TotalKRW > preTradeDailyCapKRW {\n"))
# --- gstack review(전문 · 적대 패스) 뒤 보강 ------------------------------------------------
mut("X59", "발주 직전 표지 만료 재확인 끔", CONSOLE, (C, "\tcase late.Sub(ticket.issued) >= buyTicketTTL:\n", "\tcase false:\n"))
mut("X60", "앞 단계 상한 끔", CONSOLE, (C, "\tcase late.Sub(now) > buyConfirmPrepLimit:\n", "\tcase false:\n"))
mut("X61", "발주 직전 검증 중 재확인 끔", CONSOLE, (C, "\tif hold, _ := c.verifyHold(late); hold {\n", "\tif hold, _ := c.verifyHold(late); hold && false {\n"))
mut("X62", "거부 줄 상한을 그날 아닌 줄로 안 셈(늘 0)", CONSOLE, (C, "\t\tif strings.Contains(raw, mark) {\n\t\t\ttoday++\n", "\t\tif strings.Contains(raw, mark) && false {\n\t\t\ttoday++\n"))
mut("X63", "기록 금액을 큰 쪽으로 안 바꿈", CONSOLE, (C, "\tattempt.TotalKRW = krw\n", ""))
mut("X64", "큰 쪽 대신 지금 값", CONSOLE, (C, "\tif fresh.IsInt64() && fresh.Int64() > krw {\n", "\tif fresh.IsInt64() && fresh.Int64() != krw {\n"))
mut("X65", "int64 넘는 환산 갈래 뺌", CONSOLE, (C, "\t} else if !fresh.IsInt64() {\n\t\tkrw = preTradeDailyCapKRW + 1\n\t}\n", "\t}\n"))
# X66(접수 줄이 발주 전 줄을 지우지 않음)은 r5 에서 동등 변이로 살아 그 delete 를 지움 — 같은 시도의 금액을 count 가 큰 값 하나로 접으므로 delete 는 결과를 바꾸지 않았음.
mut("X67", "확정: 신호 없음 말고는 다 거부", CONSOLE, (C, "\tif gaps := buySafetyGaps(run.result); len(gaps) > 0 {\n", "\tif gaps := buySafetyGaps(run.result); len(gaps) > 0 || run.result.State != ptStateNone {\n"))
mut("X68", "상태 순서: 판정 못 함을 추격보다 먼저", CONSOLE,
    (P, "\tcase usageChase:\n\t\tout.State = ptStateChase\n\tcase len(out.Unjudged) > 0:\n\t\tout.State = ptStateUnknown\n",
     "\tcase len(out.Unjudged) > 0:\n\t\tout.State = ptStateUnknown\n\tcase usageChase:\n\t\tout.State = ptStateChase\n"))
mut("X69", "기록에 상태 · 사유 안 적음", CONSOLE, (C, "\tattempt.State, attempt.Reasons = run.result.State, run.result.Reasons\n", ""))
mut("X70", "결과 모름 + 기록 실패를 「접수됐지만」 으로", CONSOLE, (C, "\t\t\ttitle = \"주문 결과를 기록하지 못했어요\"\n", ""))
mut("X71", "US 확인 화면 원화 환산 뺌", CONSOLE, (C, "\t\t\tpage.TotalText += \" · 약 \" + ptGroup(tk.TotalKRW.String()) + \"원\"\n", ""))
mut("X72", "확인: 검증 중에도 표지", CONSOLE, (C, "\tcase hold:\n", "\tcase hold && false:\n"))
mut("X73", "확인: 금액 모드 무시", CONSOLE, (C, "\tif r.PostFormValue(\"by\") == \"amount\" {\n", "\tif r.PostFormValue(\"by\") == \"never\" {\n"))
mut("V01", "어댑터가 Sent 를 늘 참으로", TOSSCTL, (V, "Sent: sent, Rejected:", "Sent: sent || true, Rejected:"))
mut("Y16", "게이트 밖 오류 원문을 문장에", TOSSCTL, (T, "\t\treturn \"\", false, errors.New(\"주문 설정을 읽지 못했어요\")\n", "\t\treturn \"\", false, err\n"))
# --- 사람 결정 D1-9(결과 모름 누적 · 10분 같은 키 · 안전 기준) ------------------------------------
mut("D01", "멱등 키를 무작위로", CONSOLE, (C, "\treturn buyKeyPrefix + base32.StdEncoding.EncodeToString(sum[:15])\n", "\t_, _ = sum, base32.StdEncoding\n\treturn buyKeyPrefix + newToken(15)\n"))
mut("D02", "창을 내리지 않음(시각 그대로)", CONSOLE, (C, "\twindow := now.UTC().Truncate(buyKeyWindow)\n", "\twindow := now.UTC()\n"))
mut("D03", "창 10분 → 11분", CONSOLE, (C, "\tbuyKeyWindow = 10 * time.Minute\n", "\tbuyKeyWindow = 11 * time.Minute\n"))
mut("D04", "키에서 가격 뺌", CONSOLE, (C, "market, symbol, priceText,\n", "market, symbol,\n"))
mut("D05", "키에서 수량 뺌", CONSOLE, (C, "\t\tstrconv.FormatInt(shares, 10), window.Format(time.RFC3339)}", "\t\twindow.Format(time.RFC3339)}"))
mut("D06", "키에서 종목 뺌", CONSOLE, (C, "\"a241-console-buy-key\", market, symbol, priceText,", "\"a241-console-buy-key\", market, priceText,"))
mut("D07", "키에서 시장 뺌", CONSOLE, (C, "\"a241-console-buy-key\", market, symbol, priceText,", "\"a241-console-buy-key\", symbol, priceText,"))
mut("D08", "같은 키를 두 번 셈", CONSOLE, (C, "\t\tif cur, ok := counted[key]; !ok || krw > cur {\n\t\t\tcounted[key] = krw\n\t\t}\n", "\t\tcounted[key+strconv.Itoa(len(counted))] = krw\n"))
mut("D09", "같은 키의 열린 앞 시도를 셈하지 않고 덮어씀", CONSOLE, (C, "\t\t\tif prev, ok := open[l.Key]; ok {\n\t\t\t\tcount(l.Key, prev)\n\t\t\t}\n", ""))
mut("D10", "브로커 거절도 셈", CONSOLE,
    (C, "\t\tcase buyResultAccepted, buyResultBrokerError:\n", "\t\tcase buyResultAccepted, buyResultBrokerError, buyResultBrokerRefused:\n"),
    (C, "\t\tcase buyResultNotSent, buyResultBrokerRefused:\n", "\t\tcase buyResultNotSent:\n"))
mut("D11", "안전 기준: 장 시간 끔", CONSOLE, (C, "\tif !res.Session.Known {\n", "\tif false {\n"))
mut("D12", "안전 기준: 지금가 끔", CONSOLE, (C, "\tif !res.Last.Known {\n\t\tgaps = append", "\tif false {\n\t\tgaps = append"))
mut("D13", "안전 기준: 추격 한도 끔", CONSOLE, (C, "\tif !res.ChaseLimit.Known || !res.Usage.Known {\n", "\tif false {\n"))
mut("D14", "안전 기준: 추격 배수 빼먹음", CONSOLE, (C, "\tif !res.ChaseLimit.Known || !res.Usage.Known {\n", "\tif !res.ChaseLimit.Known {\n"))
mut("D15", "안전 기준: 손절선 끔", CONSOLE, (C, "\tif res.Ticket.Price != nil && (!res.Stop.Known || !res.Trailing.Known) {\n", "\tif false {\n"))
mut("D16", "안전 기준: 추적 하한 빼먹음", CONSOLE, (C, "(!res.Stop.Known || !res.Trailing.Known)", "(!res.Stop.Known)"))
mut("D17", "안전 기준: 환율 끔", CONSOLE, (C, "res.Ticket.Total != nil && res.Ticket.TotalKRW == nil {\n", "false {\n"))
mut("D18", "적정가를 안전 기준에 넣음", CONSOLE, (C, "\treturn gaps\n}\n\n// buySafetyText", "\treturn append(gaps, \"기업가치 적정가\")\n}\n\n// buySafetyText"))
mut("D19", "브로커 거절 갈래 끔(결과 모름으로)", CONSOLE, (C, "\tcase receipt.Rejected:\n", "\tcase false:\n"))
mut("D20", "결과 모름 화면의 누적 안내 뺌", CONSOLE, (C, ",\n\t\t\t\"이 주문은 오늘 콘솔 주문 금액에 들어가요(접수됐을 수 있어서).\"}", "}"))
mut("D21", "확인 화면 중복 방지 줄 뺌", CONSOLE, (TM, "<p class=\"buy-note\">같은 종목 · 가격 · 수량으로 10분 안에 다시 주문하면 중복으로 보고 한 번만 나가요.</p>", ""))
mut("D22", "거절 판정: 4xx 코드 안 봄", TOSSCTL, (T, "\tcase errors.As(err, &api):\n\t\tstatus = api.Code\n", "\tcase errors.As(err, &api):\n\t\treturn false\n"))
mut("D23", "거절 판정: 429 도 거절로", TOSSCTL, (T, "\tcase errors.Is(err, official.ErrAuth), errors.Is(err, official.ErrIPNotAllowed):\n\t\tstatus = 401\n", "\tcase errors.Is(err, official.ErrAuth), errors.Is(err, official.ErrIPNotAllowed):\n\t\tstatus = 401\n\tcase errors.Is(err, official.ErrRateLimited):\n\t\treturn true\n"))
mut("D24", "어댑터: 보내지 않은 거부도 거절 판정", TOSSCTL, (V, "Rejected: sent && consoleBuyBrokerRefused(err)", "Rejected: true"))
mut("D25", "거절 판정: 모든 4xx 를 거절로", TOSSCTL, (T, "\treturn journal.ClassifyHTTPMutation(journal.SendComplete, status, nil).Class == journal.DispatchRejected\n", "\treturn status >= 400 && status < 500\n"))
mut("D26", "거절 판정: 401/403 빼먹음", TOSSCTL, (T, "\tcase errors.Is(err, official.ErrAuth), errors.Is(err, official.ErrIPNotAllowed):\n\t\tstatus = 401\n", ""))
mut("D27", "거절 판정: 안 보냄 빼먹음", TOSSCTL, (T, "\tif errors.Is(err, accountbudget.ErrNotSent) {\n\t\treturn true\n\t}\n", ""))
mut("D28", "발주 직전 키 칸 확인 끔", CONSOLE, (C, "\tcase buyIdempotencyKey(ticket.market, ticket.symbol, ticket.priceText, ticket.shares, late.Add(buyKeyEdge)) != ticket.key:\n", "\tcase false:\n"))
mut("D29", "칸 끝 여유 끔", CONSOLE, (C, "\tbuyKeyEdge = 10 * time.Second\n", "\tbuyKeyEdge = 0\n"))
mut("D30", "같은 키는 큰 금액 대신 처음 금액", CONSOLE, (C, "!ok || krw > cur {\n", "!ok || cur < 0 {\n"))
# --- cmd/tossctl 창구 -----------------------------------------------------------------
mut("Y01", "방향 buy → sell", TOSSCTL, (T, "\t\tSymbol: symbol, Side: \"buy\", OrderType: \"limit\",\n", "\t\tSymbol: symbol, Side: \"sell\", OrderType: \"limit\",\n"))
mut("Y02", "종류 limit → market", TOSSCTL, (T, "\t\tSymbol: symbol, Side: \"buy\", OrderType: \"limit\",\n", "\t\tSymbol: symbol, Side: \"buy\", OrderType: \"market\",\n"))
mut("Y03", "멱등 키 빼먹음", TOSSCTL, (T, "Price: p, ClientOrderID: key,\n", "Price: p,\n"))
mut("Y04", "우선순위 Normal 못 박기 뺌", TOSSCTL, (T, "\tctx = accountbudget.WithPriority(ctx, accountbudget.Normal)\n", "\t_ = accountbudget.Normal\n"))
mut("Y05", "발주 직전 결속 재확인 뺌", TOSSCTL, (T, "\tif err := d.ready(ctx); err != nil {\n\t\treturn \"\", false, errors.New(\"계정 공유 rate budget 결속을 확인하지 못했어요\")\n\t}\n", ""))
mut("Y06", "budget OFF(nil) 허용", TOSSCTL, (T, "\tif b == nil {\n\t\treturn errors.New", "\tif false {\n\t\treturn errors.New"))
mut("Y07", "결속 검사 끔", TOSSCTL, (T, "\tif !client.UsesAccountBudget(b) {\n", "\tif false {\n"))
mut("Y08", "보냄 표시 안 함", TOSSCTL, (T, "\tb.sent = true\n", ""))
mut("Y09", "끊긴 마지막 줄 허용", TOSSCTL, (T, "\tif !strings.HasSuffix(text, \"\\n\") {\n", "\tif false {\n"))
mut("Y10", "줄바꿈 품은 줄 허용", TOSSCTL, (T, "\tif line == \"\" || strings.ContainsAny(line, \"\\r\\n\") {\n", "\tif line == \"\" {\n"))
mut("Y11", "trading 게이트: live 무시", TOSSCTL,
    (T, "cfg.Trading.Place && cfg.Trading.AllowLiveOrderActions, nil\n", "cfg.Trading.Place, nil\n"))
mut("Y12", "KR 통화를 USD 로", TOSSCTL, (T, "\t\tintent.Market, intent.CurrencyMode = \"kr\", \"KRW\"\n", "\t\tintent.Market, intent.CurrencyMode = \"kr\", \"USD\"\n"))
mut("Y13", "게이트 거부를 보냄으로", TOSSCTL, (T, "\t\tif !broker.sent {\n", "\t\tif false {\n"))
mut("Y14", "멱등 키 형식 검사 끔", TOSSCTL, (T, "\tif !journal.ValidClientOrderID(key) {\n", "\tif false {\n"))
mut("Y15", "0주 허용", TOSSCTL, (T, "\tif shares <= 0 {\n", "\tif false {\n"))
# --- 설정 읽기 ------------------------------------------------------------------------
mut("Z01", "enabled 기본 켜짐", CONFIG,
    (G, "\tif raw.Enabled != nil {\n\t\tout.Enabled = *raw.Enabled\n\t}\n", "\tout.Enabled = raw.Enabled == nil || *raw.Enabled\n"))
mut("Z02", "형식 오류를 꺼짐 · 오류 없음으로", CONFIG,
    (G, "\t\treturn ConsoleBuyOrder{}, fmt.Errorf(\"config: parsing %s: %w\", s.path, err)\n", "\t\t_ = fmt.Errorf(\"%w\", err)\n\t\treturn ConsoleBuyOrder{}, nil\n"))


def sha(path):
    with open(path, "rb") as f:
        return hashlib.sha256(f.read()).hexdigest()


def free_gb():
    st = os.statvfs(ROOT)
    return st.f_bavail * st.f_frsize / 1e9


def run(group):
    pkgs, pattern = group
    cmd = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0",
           "-p", "OOMPolicy=continue", "go", "test", "-timeout", "30m", "-count=1", "-run", pattern] + pkgs
    p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
    return p.returncode, p.stdout + p.stderr


def main():
    files = sorted({e[0] for m in M for e in m[3]})
    before = {f: sha(os.path.join(ROOT, f)) for f in files}
    backup = {f: open(os.path.join(ROOT, f), "rb").read() for f in files}
    log = open(OUT, "w")
    log.write(f"# 시작 · 디스크 여유 {free_gb():.0f} GB · 변이 {len(M)}개\n")
    if free_gb() < 20:
        log.write("# 여유 20 GB 미만 — 시작하지 않음\n")
        return 2
    for group in (CONSOLE, TOSSCTL, CONFIG):
        rc, out = run(group)
        if rc != 0:
            log.write(f"# 무변이 대조군 실패 {group}\n{out}\n")
            return 2
    log.write("# 무변이 대조군 GREEN(console · cmd/tossctl · config)\nid\t변이\t결과\t근거\n")
    for i, (mid, desc, group, edits) in enumerate(M, 1):
        if ONLY and mid not in ONLY:
            continue
        texts = {}
        bad = ""
        for rel, old, new in edits:
            text = texts.get(rel, backup[rel].decode())
            if text.count(old) != 1:
                bad = f"old 문자열 {text.count(old)}회({rel})"
                break
            texts[rel] = text.replace(old, new)
        if bad:
            log.write(f"{mid}\t{desc}\tINVALID\t{bad}\n")
            continue
        try:
            for rel, text in texts.items():
                with open(os.path.join(ROOT, rel), "w") as f:
                    f.write(text)
            rc, out = run(group)
        finally:
            for rel in texts:
                with open(os.path.join(ROOT, rel), "wb") as f:
                    f.write(backup[rel])
        if rc == 0:
            verdict, why = "SURVIVED", "선택 시험 통과"
        elif "panic:" in out:
            verdict, why = "PANIC", "panic — 잡힌 것 아님"
        elif "[build failed]" in out or "setup failed" in out:
            verdict, why = "INVALID", "빌드 실패: " + " ".join(l for l in out.splitlines() if ".go:" in l)[:200]
        else:
            failed = sorted({l.split()[2] for l in out.splitlines() if l.strip().startswith("--- FAIL:")})
            verdict, why = "CAUGHT", ",".join(failed)
        log.write(f"{mid}\t{desc}\t{verdict}\t{why}\n")
        log.flush()
        if i % 10 == 0:
            log.write(f"# {i}개 뒤 디스크 여유 {free_gb():.0f} GB\n")
    after = {f: sha(os.path.join(ROOT, f)) for f in files}
    log.write(f"# 끝 · 디스크 여유 {free_gb():.0f} GB · 원본 복원 {'일치' if after == before else '불일치!'}\n")
    for f in files:
        log.write(f"# sha256 {f} {after[f][:16]}\n")
    return 0 if after == before else 3


if __name__ == "__main__":
    sys.exit(main())
