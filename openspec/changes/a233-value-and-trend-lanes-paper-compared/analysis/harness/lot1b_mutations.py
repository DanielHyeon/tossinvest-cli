#!/usr/bin/env python3
"""a233 로트 1b(tasks 3.8 상태 디렉터리 · verify, 3.9 report) 변이 하네스.

원본 패키지는 건드리지 않음: 모듈 트리 안 사본 tools/a233-lot1b-mut-<pid>/ 에 변이를 하나씩 심고
`go test -count=1 ./tools/a233-lot1b-mut-<pid>/` 로 잼. 무변이 대조군은 앞 · 뒤 두 번 GREEN 이어야 하고
원본 sha256 은 처음과 끝이 같아야 함 — 아니면 멈춤. BUILD-FAIL 은 CAUGHT 로 세지 않음. 끝나면 사본을 지움.

경로는 이 파일 위치에서 유도함(openspec/changes/<id>/analysis/harness/ → 저장소 루트는 5 단계 위).
사용: python3 lot1b_mutations.py [결과 파일 경로]
"""
import datetime
import hashlib
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve()
REPO = HERE.parents[5]
PKG = REPO / "tools" / "a233-lane-paper-compare"
CHANGE = HERE.parents[2]
DEFAULT_OUT = CHANGE / "analysis" / "measurements" / "lot1b-mutations-2026-12-07.txt"

# (이름, 파일, [(옛 문자열, 새 문자열), ...]) — 옛 문자열은 파일 안에 정확히 한 번 있어야 함.
MUTANTS = [
    # --- 3.8 상태 디렉터리 ---
    ("S1 한 번만 쓰기 가드 삭제(writeStage Lstat)", "state.go",
     [("if _, err := os.Lstat(final); err == nil {", "if _, err := os.Lstat(final); false && err == nil {")]),
    ("S2 이미 쓴 단계 거부 삭제(Run tgt<=last)", "state.go",
     [("case tgt <= last:", "case false && tgt <= last:")]),
    ("S3 signals 앞 fills 사전 확인 삭제(Run)", "state.go",
     [("case stage == stageSignals && last != tgt-1:", "case false && stage == stageSignals && last != tgt-1:")]),
    ("S4 fills 없는 signals/ 거부 삭제(marketStages)", "state.go",
     [("if has[stageSignals] && !has[StageFills] {", "if false && has[stageSignals] && !has[StageFills] {")]),
    ("S5 메우기 상한 10 → 11", "state.go",
     [("const maxFillDays = 10", "const maxFillDays = 11")]),
    ("S6 빠진 날 셈에 대상일 포함", "state.go",
     [("if r.day != day {", "if true || r.day != day {")]),
    ("S7 fsync/rename 순서 — 상위 디렉터리 fsync 를 rename 앞으로", "state.go",
     [("""	if err := os.Rename(tmp, final); err != nil {
		os.RemoveAll(tmp)
		return fmt.Errorf("a233: publish %s %s %s: %w", m, day, stage, err)
	}
	trace("rename", final)
	for _, d := range []string{dayDir, filepath.Dir(dayDir), filepath.Dir(filepath.Dir(dayDir))} {
		if err := syncDir(d); err != nil {
			return err
		}
	}
""", """	for _, d := range []string{dayDir, filepath.Dir(dayDir), filepath.Dir(filepath.Dir(dayDir))} {
		if err := syncDir(d); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, final); err != nil {
		os.RemoveAll(tmp)
		return fmt.Errorf("a233: publish %s %s %s: %w", m, day, stage, err)
	}
	trace("rename", final)
""")]),
    ("S8 임시 디렉터리 fsync 생략", "state.go",
     [("	return syncDir(dir)\n}", "	return nil\n}")]),
    ("S9 파일 fsync 생략(f.Sync 만 지움, trace 는 남음)", "state.go",
     [("werr = f.Sync()", "werr = nil")]),
    ("S10 점으로 시작하는 잔재 건너뛰기 삭제", "state.go",
     [('case strings.HasPrefix(e.Name(), "."):', 'case false && strings.HasPrefix(e.Name(), "."):')]),
    ("S11 inputs 출처 모양 가드 삭제(비밀 경로)", "state.go",
     [('if s.Endpoint == "" || ', 'if false && (s.Endpoint == "" || '),
      ('strings.Contains(s.Endpoint, "://") {', 'strings.Contains(s.Endpoint, "://")) {')]),
    ("S12 accounts.json 의 inputs sha256 비움", "state.go",
     [("InputsSHA256: hex.EncodeToString(sum[:])", "InputsSHA256: hex.EncodeToString(sum[:0])")]),
    ("V1 verify 가 signals.json 을 건너뜀", "verify.go",
     [("for i := 1; i < len(stateFiles); i++ {", "for i := 2; i < len(stateFiles); i++ {")]),
    ("V2 verify 가 accounts.json 을 건너뜀", "verify.go",
     [("for i := 1; i < len(stateFiles); i++ {", "for i := 1; i < len(stateFiles)-1; i++ {")]),
    ("V3 verify 빈 상태를 통과로", "verify.go",
     [("if n == 0 {", "if false && n == 0 {")]),
    # --- 3.9 report ---
    ("R1 30% 경계 > → >=", "report.go",
     [("10*n > 3*obs", "10*n >= 3*obs")]),
    ("R2 청산 기준 10 → 9", "report.go",
     [("judgeMinCloses = 10", "judgeMinCloses = 9")]),
    ("R3 청산 비교 < → <=(판정 쪽)", "report.go",
     [("if n < judgeMinCloses {", "if n <= judgeMinCloses {")]),
    ("R4 연장 횟수 2 → 3", "report.go",
     [("var judgeWeeks = []int{8, 10, 12}", "var judgeWeeks = []int{8, 10, 12, 14}")]),
    ("R5 분할 매도를 청산으로 셈", "report.go",
     [("return q.Sign() == 0, nil", "return q.Sign() >= 0, nil")]),
    ("R6 판정 문구 N 을 다른 계좌 것으로", "report.go",
     [("id, w, c[k]))", "id, w, c[(k+1)%3]))")]),
    ("R7 보류 문구 N 을 다른 계좌 것으로", "report.go",
     [("id, short[k], judgeMinCloses", "id, short[(k+1)%3], judgeMinCloses")]),
    ("R8 판정 불가 계좌별 N 을 다른 계좌 것으로", "report.go",
     [('"%s: 청산 거래 %d건", id, c[k]', '"%s: 청산 거래 %d건", id, c[(k+1)%3]')]),
    ("R9 「기록 없음」→0(주식수 결측 · 대체)", "report.go",
     [('if !recorded {\n\t\tline("%s: %s", label, reportNoRecord)', 'if !recorded && false {\n\t\tline("%s: %s", label, reportNoRecord)')]),
    ("R10 「기록 없음」→0(배당 미반영)", "report.go",
     [("if !recorded && len(all) == 0 {", "if false && !recorded && len(all) == 0 {")]),
    ("R11 「기록 없음」→0(재무 필터 적용 불가)", "report.go",
     [('if !r.finRecorded() {\n\t\tline("재무 필터', 'if false && !r.finRecorded() {\n\t\tline("재무 필터')]),
    ("R12 우열 단어 검사 삭제", "report.go",
     [("if strings.Contains(out, w) {", "if false && strings.Contains(out, w) {")]),
    ("R13 예비 기준 >= 4 → > 4", "report.go",
     [("return weeks >= prelimWeeks,", "return weeks > prelimWeeks,")]),
    ("R14 판정 시점 이후 청산까지 셈(cutoff > → >=)", "report.go",
     [("if l.ref.day > cutoff {", "if l.ref.day >= cutoff {")]),
    # --- 자체 리뷰(gstack review) 뒤 수리를 되돌리는 변이 — 수리의 RED 증거 ---
    ("F1 판정 주수를 기준일까지 셈(마지막 상태로 자르지 않음)", "report.go",
     [("judgment(r.start, r.last, r.closesUpTo)", "judgment(r.start, asOf, r.closesUpTo)")]),
    ("F2 거래일 목록이 기준일까지 안 닿아도 셈(셀 수 없음 삭제)", "report.go",
     [("if len(td) == 0 || td[len(td)-1] < r.asOf {", "if false && (len(td) == 0 || td[len(td)-1] < r.asOf) {")]),
    ("F3 신호 수익에 목표일 전 단계의 봉도 씀", "report.go",
     [("i >= 0 && sig[i].ref.day >= target; i--", "i >= 0; i--")]),
    ("F4 신호 수익 봉이 목표일 이하 마지막 거래일인지 안 봄", "report.go",
     [("if last == nil || last.date != want {", "if last == nil || (false && last.date != want) {")]),
    ("F5 상태 없는 시장을 0 으로(perMarket 기록 없음 삭제)", "report.go",
     [("if len(r.st[m]) == 0 {\n\t\t\t\treturn reportNoRecord\n\t\t\t}\n\t\t\treturn f(m)",
       "if false && len(r.st[m]) == 0 {\n\t\t\t\treturn reportNoRecord\n\t\t\t}\n\t\t\treturn f(m)")]),
    ("F6 재무 필터 기여를 매수 시점이 아니라 최신 결과로", "report.go",
     [("\tbought := map[string]bool{}\n\tfor sym := range res {",
       "\tfor _, l := range r.st[MarketKR] {\n\t\tfor _, f := range l.in.FinResults {\n\t\t\tif _, ok := res[f.Symbol]; ok {\n\t\t\t\tres[f.Symbol] = f\n\t\t\t}\n\t\t}\n\t}\n\tbought := map[string]bool{}\n\tfor sym := range res {")]),
    ("F7 심링크 days/<시장>/ 거부 삭제", "state.go",
     [("if !fi.IsDir() {\n\t\t\treturn nil, fmt.Errorf(\"a233: state %s is not a plain directory\", d)",
       "if false && !fi.IsDir() {\n\t\t\treturn nil, fmt.Errorf(\"a233: state %s is not a plain directory\", d)")]),
    ("F8 심링크 단계 파일 거부 삭제", "state.go",
     [("err == nil && !fi.Mode().IsRegular() {", "err == nil && false && !fi.Mode().IsRegular() {")]),
    ("F9 빈 --state 허용(실제 상태 루트로 떨어짐)", "cli.go",
     [('case args[i+1] == "":', 'case false && args[i+1] == "":')]),
    ("F10 두 번 준 인자 허용", "cli.go",
     [("; dup {", "; false && dup {")]),
    ("F11 명령에 없는 인자 허용(verify --as-of)", "cli.go",
     [("case !slices.Contains(allowed, args[i]):", 'case !slices.Contains(append(allowed, "--as-of"), args[i]):')]),
    # --- Red Team 뒤 수리를 되돌리는 변이 ---
    ("F12 일봉을 기준으로 거르기 전에 해석(덜 닫힌 D 봉이 리포트를 깸)", "report.go",
     [("return parseSeries(m, keep)", "return parseSeries(m, bars)")]),
    ("F13 보유 끝난 종목의 봉 결함이 리포트 전체를 실패시킴", "report.go",
     [('if err != nil {\n\t\t\treturn "봉 결함"', 'if err != nil {\n\t\t\tr.fail(err)\n\t\t\treturn "봉 결함"')]),
    ("F14 갈린 지점 사유를 기간 마지막 신호로 덮음", "report.go",
     [('orderWhy[s.Lane+":"+s.Symbol] = why\n\t\t\t}\n',
       'orderWhy[s.Lane+":"+s.Symbol] = why\n\t\t\t}\n\t\t\tfor id, bs := range bought {\n\t\t\t\tfor sym := range bs {\n\t\t\t\t\tif w, ok := orderWhy[other[id]+":"+sym]; ok {\n\t\t\t\t\t\tbs[sym] = w\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n')]),
    ("F15 판정 주수를 앞선 시장의 마지막 날까지(min → max)", "report.go",
     [("ls[len(ls)-1].ref.day < r.last", "ls[len(ls)-1].ref.day > r.last")]),
    # --- Manager 독립 변이(21879522f) 1 · 2판 생존 29건 — 시험으로 닫은 26건(r13b 는 조건을 하나로 줄여 코드가 없어져 남은 조건 r13b' 로 대신 잼) ---
    ("q2 날 디렉터리의 모르는 항목을 건너뜀", "state.go",
     [('return nil, fmt.Errorf("a233: state %s %s: unknown entry %q", m, de.Name(), e.Name())', "continue")]),
    ("q3 심링크 · 비디렉터리 날 항목 거부 삭제", "state.go",
     [("if de.Type()&fs.ModeSymlink != 0 || !de.IsDir() {", "if false {")]),
    ("q4 날 디렉터리 이름의 날짜 검사 삭제", "state.go",
     [("if err := checkDay(de.Name()); err != nil {", "if err := checkDay(de.Name()); false && err != nil {")]),
    ("q8 공급 입력의 날짜 대조 삭제", "state.go",
     [("in.Day.Market != m || in.Day.Date != day {", "in.Day.Market != m {")]),
    ("q9 공급 입력의 시장 대조 삭제", "state.go",
     [("in.Day.Market != m || in.Day.Date", "in.Day.Date")]),
    ("q10 signals 입력의 분봉 거부 삭제", "state.go",
     [("case stage == stageSignals && in.Fills != nil:", "case false:")]),
    ("q11 단계 파일 생성에서 O_EXCL 삭제", "state.go",
     [("os.O_WRONLY|os.O_CREATE|os.O_EXCL", "os.O_WRONLY|os.O_CREATE")]),
    ("q12 목록에 없는 날 거부 삭제(Run)", "state.go",
     [("if !slices.Contains(tradingDays, day) {", "if false {")]),
    ("q13 모르는 단계 거부 삭제(Run)", "state.go",
     [("if stage != StageFills && stage != stageSignals {", "if false {")]),
    ("q14 마지막 쓴 날이 목록에 없음 거부 삭제(Run)", "state.go",
     [("if last = pos(lr.day, lr.stage); last < 0 {", "if last = pos(lr.day, lr.stage); false {")]),
    ("q15 출처 모양 가드에서 :// 검사 삭제", "state.go",
     [(' || strings.Contains(s.Endpoint, "://")', "")]),
    ("r9 30% 분자를 중립일 전부로", "report.go",
     [("Regime.Code == CodeBelow20Above200", "Regime.Regime == RegimeNeutral")]),
    ("r10 지연 손절을 전부 KR 로 셈", "report.go",
     [("delayed[m]++", "delayed[MarketKR]++")]),
    ("r12 청산 판정 불가 일수를 날·종목 쌍으로 셈", "report.go",
     [("days[l.ref.day], syms[e.Symbol] = true, true", "days[l.ref.day+e.Symbol], syms[e.Symbol] = true, true")]),
    ("r13b' 적용 불가 판정 삭제(남은 한 조건)", "report.go",
     [("case c.Status == FinStatusNotApplicable:", "case false:")]),
    ("r16 종목 기여에서 배당 빼먹음", "report.go",
     [('addTo(e.Symbol, r.num("dividend", e.Detail))', "")]),
    ("r17 B − B-noavg 수익률 차이 부호 뒤집음", "report.go",
     [("quo(sub(eb, en), seed)", "quo(sub(en, eb), seed)")]),
    # r19 · r19b · r42(레인 A 익절 평균 보유일)는 표시용 — 사용자 결정(2026-12-07)으로 시험을 붙이지 않아 여기서 뺌.
    ("r20 갭 판정 불가 일수 안 셈", "report.go",
     [("unavailable++", "")]),
    ("r21 Form 4 군집 아님도 줄에 적음", "report.go",
     [("if f.Cluster != nil && *f.Cluster {", "if f.Cluster != nil {")]),
    ("r22 추정 오류 아님도 셈", "report.go",
     [("if e.EstimateError != nil && *e.EstimateError {", "if e.EstimateError != nil {")]),
    ("r36 수익률 분모를 시드 대신 현재 총자산으로", "report.go",
     [("pct(quo(sub(eq, seed), seed))", "pct(quo(sub(eq, seed), eq))")]),
    ("r39 minute_invalid 안 셈", "report.go",
     [("invalid++", "")]),
    ("r40 묵은 평가 가격을 안 셈", "report.go",
     [("len(s) > 0 && s[len(s)-1].date < l.ref.day {", "len(s) > 0 && s[len(s)-1].date < l.ref.day && false {")]),
    ("r41 실적 미보유 건수의 레인 A 조건 삭제(레인 B 신호도 셈)", "report.go",
     [('if s.Lane == "A" && s.Reason == EarnNotHeldWindow {', "if s.Reason == EarnNotHeldWindow {")]),
    ("r43 B − B-noavg 총자산 차이 부호 뒤집음", "report.go",
     [("money(MarketKR, sub(eb, en))", "money(MarketKR, sub(en, eb))")]),
    ("r44 두 레인이 다 산 종목도 「만 산 종목」에 적음", "report.go",
     [("if _, both := bought[pair[1]][sym]; both {\n\t\t\t\tcontinue\n\t\t\t}", "")]),
]


def sha_tree(d: Path) -> dict:
    out = {}
    for p in sorted(d.rglob("*")):
        if p.is_file():
            out[str(p.relative_to(d))] = hashlib.sha256(p.read_bytes()).hexdigest()
    return out


def go_test(copy: Path) -> tuple[int, str]:
    rel = "./" + str(copy.relative_to(REPO))
    p = subprocess.run(["go", "test", "-count=1", rel], cwd=REPO, capture_output=True, text=True,
                       stdin=subprocess.DEVNULL, timeout=900)
    return p.returncode, p.stdout + p.stderr


def classify(rc: int, out: str) -> tuple[str, str]:
    if rc == 0:
        return "SURVIVED", ""
    if "[build failed]" in out or "[setup failed]" in out or re.search(r"^# ", out, re.M):
        return "BUILD-FAIL", out.strip().splitlines()[0][:160] if out.strip() else ""
    fails = sorted(set(re.findall(r"^--- FAIL: (\S+)", out, re.M)))
    if "panic:" in out and not fails:
        fails = ["panic"]
    return "CAUGHT", ", ".join(fails)


def main() -> int:
    out_path = Path(sys.argv[1]) if len(sys.argv) > 1 else DEFAULT_OUT
    head = subprocess.run(["git", "-C", str(REPO), "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()
    gov = subprocess.run(["go", "version"], capture_output=True, text=True).stdout.strip()
    toplevel = subprocess.run(["git", "-C", str(REPO), "rev-parse", "--show-toplevel"], capture_output=True, text=True).stdout.strip()
    assert Path(toplevel).resolve() == REPO, (toplevel, REPO)
    orig_sha = sha_tree(PKG)
    copy = REPO / "tools" / f"a233-lot1b-mut-{os.getpid()}"
    assert not copy.exists(), copy
    lines = [
        f"# a233 로트 1b 변이 — {datetime.datetime.now().astimezone().isoformat(timespec='seconds')}",
        f"# 저장소 {REPO} HEAD {head} (작업 트리 미커밋 변경 포함 상태로 잼) · {gov}",
        f"# 사본 {copy.relative_to(REPO)} · 원본 파일 {len(orig_sha)}개 sha256 고정",
        "",
    ]
    results = []
    try:
        shutil.copytree(PKG, copy)
        rc, out = go_test(copy)
        if rc != 0:
            print(out)
            raise SystemExit("무변이 대조군(앞)이 GREEN 이 아님 — 멈춤")
        lines.append("무변이 대조군(앞): GREEN")
        for name, fname, edits in MUTANTS:
            f = copy / fname
            src = f.read_text()
            mut = src
            for old, new in edits:
                n = mut.count(old)
                if n != 1:
                    raise SystemExit(f"{name}: 옛 문자열이 {n}번 있음 — {old[:60]!r}")
                mut = mut.replace(old, new, 1)
            f.write_text(mut)
            try:
                rc, out = go_test(copy)
            finally:
                f.write_text(src)
            assert hashlib.sha256(f.read_bytes()).hexdigest() == orig_sha[fname], f"{name}: 사본 복원 실패"
            verdict, by = classify(rc, out)
            results.append((name, verdict, by))
            print(f"{verdict:10} {name} :: {by}", flush=True)
        rc, out = go_test(copy)
        if rc != 0:
            print(out)
            raise SystemExit("무변이 대조군(뒤)이 GREEN 이 아님 — 멈춤")
        lines.append("무변이 대조군(뒤): GREEN")
    finally:
        if copy.exists():
            shutil.rmtree(copy)
    if sha_tree(PKG) != orig_sha:
        raise SystemExit("원본 sha256 이 바뀜 — 멈춤")
    lines.append("원본 sha256: 처음과 끝 같음 · 사본 지움")
    lines.append("")
    caught = sum(1 for r in results if r[1] == "CAUGHT")
    build = sum(1 for r in results if r[1] == "BUILD-FAIL")
    lines.append(f"합계: CAUGHT {caught} / {len(results)} · SURVIVED {sum(1 for r in results if r[1] == 'SURVIVED')} · BUILD-FAIL {build}(CAUGHT 로 안 셈)")
    lines.append("")
    for name, verdict, by in results:
        lines.append(f"{verdict:10} | {name} | {by}")
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text("\n".join(lines) + "\n")
    print("\n".join(lines))
    return 0


if __name__ == "__main__":
    sys.exit(main())
