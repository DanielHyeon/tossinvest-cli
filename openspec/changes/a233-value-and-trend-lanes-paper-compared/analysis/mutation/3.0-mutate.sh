#!/usr/bin/env bash
# a233 tasks 3.0 변이 하네스. 한 번에 한 변이: 백업 → 정확히 한 곳 치환 → 시험 → 백업에서 복원 → sha256 대조.
# git checkout·stash·restore 를 쓰지 않음(GREEN 이 미커밋일 수 있음).
# 사용: 3.0-mutate.sh <스크래치 디렉터리> <출력 파일>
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
m1a-no-filter ¦ session.go ¦ 		if !s.isRegular(d, min, day) { ¦ 		if _ = d; false {
m1b-session-bounds-only-removed ¦ session.go ¦ 	return d == day && min > s.open && min <= s.close ¦ 	return d == day
m1c-day-check-removed ¦ session.go ¦ 	return d == day && min > s.open && min <= s.close ¦ 	return min > s.open && min <= s.close
m2a-KR-start-earlier ¦ session.go ¦ {loc: kst, open: 9 * 60, ¦ {loc: kst, open: 9*60 - 1,
m2b-KR-start-later ¦ session.go ¦ {loc: kst, open: 9 * 60, ¦ {loc: kst, open: 9*60 + 1,
m2c-KR-end-earlier ¦ session.go ¦ close: 15*60 + 30, ¦ close: 15*60 + 29,
m2d-KR-end-later ¦ session.go ¦ close: 15*60 + 30, ¦ close: 15*60 + 31,
m2e-US-start-earlier ¦ session.go ¦ open: 9*60 + 30, close: 16 * 60 ¦ open: 9*60 + 29, close: 16 * 60
m2f-US-start-later ¦ session.go ¦ open: 9*60 + 30, close: 16 * 60 ¦ open: 9*60 + 31, close: 16 * 60
m2g-US-end-earlier ¦ session.go ¦ close: 16 * 60, entry ¦ close: 16*60 - 1, entry
m2h-US-end-later ¦ session.go ¦ close: 16 * 60, entry ¦ close: 16*60 + 1, entry
m2i-op-start-ge ¦ session.go ¦ 	return d == day && min > s.open && min <= s.close ¦ 	return d == day && min >= s.open && min <= s.close
m2j-op-end-lt ¦ session.go ¦ 	return d == day && min > s.open && min <= s.close ¦ 	return d == day && min > s.open && min < s.close
m2k-US-no-DST ¦ session.go ¦ mustLoadLocation("America/New_York") ¦ time.FixedZone("EST", -5*3600)
m3a-lt200-to-le200 ¦ regime.go ¦ 	if n < ma200Days { ¦ 	if n <= ma200Days {
m3b-lt200-to-lt199 ¦ regime.go ¦ 	if n < ma200Days { ¦ 	if n < ma200Days-1 {
m3c-future-bars-counted ¦ regime.go ¦ 	n := sort.Search(len(dc), func(i int) bool { return dc[i].date > asOf }) ¦ 	n := len(dc)
m3d-history-ge-to-gt ¦ regime.go ¦ 	if len(dc) >= ma200Days { ¦ 	if len(dc) > ma200Days {
m3e-history-201st ¦ regime.go ¦ 		h.FirstMA200Date = dc[ma200Days-1].date ¦ 		h.FirstMA200Date = dc[ma200Days].date
m3f-history-199 ¦ regime.go ¦ 	if len(dc) >= ma200Days { ¦ 	if len(dc) >= ma200Days-1 {
m4a-zero-volume-traded ¦ session.go ¦ 		mb.traded = vol.Sign() > 0 ¦ 		mb.traded = vol.Sign() >= 0
m4b-tradedAt-ignores-flag ¦ minute.go ¦ 			return b, b.traded ¦ 			return b, true
m4c-limit-uses-zero-vol ¦ minute.go ¦ 		if b.min > s.entry && b.traded && b.low.Cmp(lim) <= 0 { ¦ 		if b.min > s.entry && b.low.Cmp(lim) <= 0 {
m4d-exit-uses-zero-vol ¦ minute.go ¦ 		if b.min <= entry || !b.traded { ¦ 		if b.min <= entry {
m4e-oneq-uses-zero-vol ¦ minute.go ¦ 		if b.min <= s.entry && b.traded { ¦ 		if b.min <= s.entry {
m4f-open-uses-zero-vol ¦ minute.go ¦ 		if b.traded { ¦ 		if true {
m5a-limit-sees-pre-entry ¦ minute.go ¦ 		if b.min > s.entry && b.traded && b.low.Cmp(lim) <= 0 { ¦ 		if b.traded && b.low.Cmp(lim) <= 0 {
m5b-limit-sees-entry-low ¦ minute.go ¦ 		if b.min > s.entry && b.traded && b.low.Cmp(lim) <= 0 { ¦ 		if b.min >= s.entry && b.traded && b.low.Cmp(lim) <= 0 {
m5c-open-lookahead ¦ minute.go ¦ 		if b.min > s.entry { ¦ 		if false && b.min > s.entry {
m5d-stop-strict ¦ minute.go ¦ 		if b.low.Cmp(st) <= 0 { ¦ 		if b.low.Cmp(st) < 0 {
m5e-tp-strict ¦ minute.go ¦ 		if b.high.Cmp(tp) >= 0 { ¦ 		if b.high.Cmp(tp) > 0 {
m5f-no-plain-decimal ¦ session.go ¦ 	if !plainDecimal.MatchString(v) { ¦ 	if false && !plainDecimal.MatchString(v) {
m5g-no-day-check ¦ session.go ¦ 	if _, err := time.Parse("2006-01-02", day); err != nil { ¦ 	if _, err := time.Parse("2006-01-02", day); false && err != nil {
m5h-no-asof-check ¦ regime.go ¦ 	if _, err := time.Parse("2006-01-02", asOf); err != nil { ¦ 	if _, err := time.Parse("2006-01-02", asOf); false && err != nil {
LIST
echo "" >> "$OUT"; echo "# 무변이 대조군(후)" >> "$OUT"
if runtests >> "$OUT"; then echo "control_after=GREEN" >> "$OUT"; else echo "control_after=RED" >> "$OUT"; fi
