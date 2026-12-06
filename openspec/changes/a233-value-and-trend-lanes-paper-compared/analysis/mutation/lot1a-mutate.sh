#!/usr/bin/env bash
# a233 로트 1a(tasks 3.4·3.5·3.6) 건전성 변이 하네스(3.0-mutate.sh 와 같은 방식). 한 번에 한 변이: 백업 → 정확히 한 곳 치환 → 시험 → 백업에서 복원 → sha256 대조.
# git checkout·stash·restore 를 쓰지 않음(GREEN 이 미커밋일 수 있음).
# 사용: lot1a-mutate.sh <스크래치 디렉터리> <출력 파일>
set -euo pipefail
SCRATCH=${1:?scratch dir}; OUT=${2:?output file}
REPO=$(git -C "$(dirname "$0")" rev-parse --show-toplevel)
PKG=tools/a233-lane-paper-compare
mkdir -p "$SCRATCH/backup"
cp -p "$REPO/$PKG"/*.go "$SCRATCH/backup/"
( cd "$SCRATCH/backup" && sha256sum *.go ) > "$SCRATCH/backup.sha256"
restore() { cp -p "$SCRATCH/backup"/*.go "$REPO/$PKG/"; ( cd "$REPO/$PKG" && sha256sum -c --quiet "$SCRATCH/backup.sha256" ); }
trap restore EXIT

runtests() { ( cd "$REPO" && rtk proxy go test -count=1 ./$PKG/... 2>&1 ); }

: > "$OUT"
echo "# 무변이 대조군(전)" >> "$OUT"
if runtests >> "$OUT"; then echo "control_before=GREEN" >> "$OUT"; else echo "control_before=RED — 중단" >> "$OUT"; exit 1; fi

# 한 줄 = id ¦ 파일 ¦ 원문 ¦ 치환 (구분자 「 ¦ 」 — Go 의 || 와 겹치지 않게 함)
while IFS= read -r line; do
  [[ -z "$line" || "$line" == \#* ]] && continue
  id=${line%% ¦ *}; rest=${line#* ¦ }; file=${rest%% ¦ *}; rest=${rest#* ¦ }; old=${rest%% ¦ *}; new=${rest#* ¦ }
  python3 - "$REPO/$PKG/$file" "$old" "$new" <<'PY'
import sys
p, old, new = sys.argv[1], sys.argv[2], sys.argv[3]
s = open(p).read()
n = s.count(old)
if n != 1:
    sys.exit(f"anchor count {n} != 1 for {old!r}")
open(p, "w").write(s.replace(old, new))
PY
  echo "" >> "$OUT"; echo "=== $id  ($file)  '$old' -> '$new'" >> "$OUT"
  # 빌드 실패는 변이가 시험에 닿지 않은 것이라 CAUGHT 가 아니라 INVALID 로 적음(시험 실패 줄이 있어야 CAUGHT).
  res=$(runtests) && rc=0 || rc=$?
  printf '%s\n' "$res" >> "$OUT"
  if [[ $rc -eq 0 ]]; then v=SURVIVED
  elif grep -q -e '\[build failed\]' -e '\[setup failed\]' <<<"$res" || ! grep -q -e '^--- FAIL' -e '^    --- FAIL' <<<"$res"; then v=INVALID
  else v=CAUGHT; fi
  echo "verdict[$id]=$v" >> "$OUT"
  restore
  echo "restored[$id]=sha256-ok" >> "$OUT"
done <<'LIST'
mx01-averaging-on-noavg ¦ laneb.go ¦ 	if a.ID != AccountB { ¦ 	if a.ID == AccountA {
mx02-field-check-removed ¦ account.go ¦ 	case id != AccountA && (leg == 0) == (tranche == 0): ¦ 	case false:
mx03-cash-floor-removed ¦ account.go ¦ 	cashMin       = ratio("0.2") ¦ 	cashMin       = ratio("0")
mx04-regime-cap-removed ¦ account.go ¦ {"regime_cap", sub(mul(regimeCap, b.equity), b.exposure)}, ¦ {"regime_cap", sub(mul(ratio("100"), b.equity), b.exposure)},
mx05-stock-cap-removed ¦ account.go ¦ {"stock_cap", sub(mul(stockMax, b.equity), orZero(b.group[sector]))}, ¦ {"stock_cap", sub(mul(ratio("100"), b.equity), orZero(b.group[sector]))},
mx06-stop-ignores-gap-open ¦ account.go ¦ 			if bar.open.Cmp(stop) < 0 { ¦ 			if false {
mx07-stop-strict ¦ account.go ¦ 		if bar.low.Cmp(stop) <= 0 { ¦ 		if bar.low.Cmp(stop) < 0 {
mx08-b-step-sells-all ¦ account.go ¦ 			qty := ceilTo(quo(mustRat(a.Positions[j].Qty), big.NewRat(int64(laneBSteps-k+1), 1)), qtyUnit[m]) ¦ 			qty := mustRat(a.Positions[j].Qty)
mx09-held-entry-carried ¦ account_day.go ¦ 			log.event(a, m, o.Symbol, EventHeld, out.Reason, "") ¦ 			a.Orders = append(a.Orders, o); log.event(a, m, o.Symbol, EventHeld, out.Reason, "")
mx10-qty-round-not-floor ¦ account_day.go ¦ 		qty = floorTo(quo(minRat(budget, room), price), unit) ¦ 		qty = roundTo(quo(minRat(budget, room), price), unit)
mx11-dividend-not-credited ¦ dividend.go ¦ 		a.Cash[m] = fmtMoney(m, add(a.cash(m), amount)) ¦ 		a.Cash[m] = fmtMoney(m, a.cash(m))
mx12-KR-1531-excluded ¦ session.go ¦ entry: 9*60 + 35, auctionLabelMin: 1}, ¦ entry: 9*60 + 35, auctionLabelMin: 0},
mx13-adds-rerun-exits ¦ account_day.go ¦ 	if !o.New { ¦ 	if false {
mx14-reduce-gain-first ¦ lanea.go ¦ items[i].ret.Cmp(items[j].ret) ¦ items[j].ret.Cmp(items[i].ret)
mx15-b-worsened-not-blocked ¦ laneb.go ¦ 		if c.worsened { ¦ 		if false && c.worsened {
mx16-gap-4pct-strict ¦ account_day.go ¦ 		case chg.Cmp(ratio("-0.04")) <= 0: ¦ 		case chg.Cmp(ratio("-0.04")) < 0:
mx17-phase-order-unchecked ¦ account_day.go ¦ 	if pr.Date != in.Date || pr.Stage != StageExits { ¦ 	if false {
mx18-stale-3-days ¦ regime.go ¦ 	regimeStaleTradingDays = 2 ¦ 	regimeStaleTradingDays = 3
mx19-daily-limit-3 ¦ account.go ¦ 	newBuysPerDay = 2  ¦ 	newBuysPerDay = 3  
mx20-no-regular-filter ¦ session.go ¦ 		if !s.isRegular(d, min) { ¦ 		if _ = d; false {
mx21-high52-ratstring ¦ lanea.go ¦ High52: fmtPrice(m, ceilTo(sig.high52, priceUnit[m])), ¦ High52: sig.high52.RatString(),
mx22-us-cap-on-5b ¦ lanea.go ¦  && r.Code != CodeBelow20Above200 { ¦  {
mx23-halted-blocks-account ¦ laneb.go ¦ b, ok := a.book(m, c.marks) ¦ b, ok := a.book(m, c.closeD)
mx24-fills-day-unchecked ¦ fill.go ¦ if f.Cal != nil && (f.Cal.Market != m || f.Cal.Day != day) { ¦ if false {
mx25-day-skip-allowed ¦ account_day.go ¦ prevTradingDay(in.TradingDays, in.Date) != pr.Date ¦ in.Date <= pr.Date
mx26-zero-price-allowed ¦ session.go ¦ if err == nil && r.Sign() <= 0 { ¦ if false {
mx27-order-shape-unchecked ¦ account.go ¦ if err := checkOrderShape(a.ID, o); err != nil { ¦ if err := error(nil); err != nil {
mx28a-duplicate-dividend-allowed ¦ account_day.go ¦ if err := dup("dividend " + d.Symbol + " " + d.ExDate); err != nil { ¦ if err := dup("dividend " + d.Symbol + " " + d.ExDate); false && err != nil {
mx28b-duplicate-candidate-allowed ¦ account_day.go ¦ if err := checkCandidates(in); err != nil { ¦ if err := checkCandidates(in); false && err != nil {
mx29-target-half-repeats ¦ account.go ¦ if !p.TargetHit && p.Target != "" && ¦ if p.Target != "" &&
mx30-a-reentry-no-wait ¦ lanea.go ¦ if c.tradingDaysSince(st.Date) < reentryWaitDays || sig.Entry != EntryRecovery { ¦ if _ = st; false {
mx31-b-reentry-no-14days ¦ laneb.go ¦ if !daysAfter(st.Date, c.in.Date, reentryDays) || !weeklyBottom(s) { ¦ if _ = st; !weeklyBottom(s) {
mx32-position-closed-unchecked ¦ account_day.go ¦ if _, held := a.position(m, o.Symbol); !o.New && !held { ¦ if _, held := a.position(m, o.Symbol); false && !held {
mx33-duplicate-position-allowed ¦ account.go ¦ if key := string(p.Market) + ":" + p.Symbol; seen[key] { ¦ if key := string(p.Market) + ":" + p.Symbol; false {
# 후속 수리(Manager 독립 검증, 2026-12-07) — 생존 변이·미시험 분기 넷·일봉 결함 범위
mx34-worsened-ge ¦ account_day.go ¦ regimeRank[r.Regime] > regimeRank[prevRegime.Regime] ¦ regimeRank[r.Regime] >= regimeRank[prevRegime.Regime]
mx35-averaging-cash-floor-shrinks ¦ account_day.go ¦ log.event(a, m, o.Symbol, EventHeld, "averaging_cash_floor", "") ¦ if true { qty = sub(qty, unit); continue }; log.event(a, m, o.Symbol, EventHeld, "averaging_cash_floor", "")
mx36-equity-guard-removed ¦ account_day.go ¦ b, ok := a.book(m, marks) ¦ b, _ := a.book(m, marks); ok := true
mx37-qty-zero-guard-removed ¦ account_day.go ¦ if qty.Sign() <= 0 { ¦ if false {
mx38-entry-exit-unavailable-unrecorded ¦ account_day.go ¦ log.event(a, m, o.Symbol, EventExitUnavailable, why, "") ¦ _ = why
mx39-held-defect-skipped ¦ account_day.go ¦ return Ledger{}, DayLog{}, fmt.Errorf("a233: %s", msg) ¦ _ = msg; continue
mx40-nonheld-defect-hard ¦ account_day.go ¦ c.invalid[sym] = fmt.Sprintf("daily %s: %v", sym, err) ¦ return nil, nil, fmt.Errorf("a233: daily %s: %w", sym, err)
LIST
echo "" >> "$OUT"; echo "# 무변이 대조군(후)" >> "$OUT"
if runtests >> "$OUT"; then echo "control_after=GREEN" >> "$OUT"; else echo "control_after=RED" >> "$OUT"; fi
