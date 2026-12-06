#!/usr/bin/env python3
"""a233 로트 2a 공허한 시험 확인 하네스.

변이마다: 원본을 스크래치에 백업 → 문자열 하나를 정확히 한 번 바꿈 → 해당 시험 실행 → 원본 바이트 복원 → sha256 대조.
git 으로 되돌리지 않음. 사용: python3 lot2a-mutate.py <scratch-dir>  (저장소 루트는 git 으로 유도)
"""
import hashlib
import pathlib
import shutil
import subprocess
import sys

ROOT = pathlib.Path(subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip())
PKG = ROOT / "tools/a233-lane-paper-compare"
SCRATCH = pathlib.Path(sys.argv[1])

# (id, 파일, 바꿀 원문, 변이, 시험 -run 패턴, 설명)
MUTATIONS = [
    ("M1", "valuation.go", "return new(big.Int).Div(r.Num(), r.Denom())",
     "return new(big.Int).Div(new(big.Int).Add(new(big.Int).Mul(r.Num(), big.NewInt(2)), r.Denom()), new(big.Int).Mul(r.Denom(), big.NewInt(2)))",
     "^TestVal", "적정가 내림 → 반올림(half-up)"),
    ("M2", "valuation.go", "return new(big.Int).Div(r.Num(), r.Denom())", "return new(big.Int).Quo(r.Num(), r.Denom())",
     "^TestVal", "적정가 내림 → 0 쪽 자르기"),
    ("M3", "valuation.go", "return new(big.Rat).Sub(cur, prev), nil", "return cur, nil",
     "^(TestVal|TestFin|TestScore)", "TTM 분기 환원 생략(누적 그대로 더함)"),
    ("M4", "valuation.go", "\tvr.missing = append(vr.missing, label)\n\treturn nil, nil", "\treturn new(big.Rat), nil",
     "^(TestVal|TestFin|TestScore)", "결측을 0 으로 채움"),
    ("M5", "valuation.go", "\tcase ValModelPrecise, ValModelQuick:\n\t\treturn nil\n\t}\n\treturn fmt.Errorf(\"a233: %s %q in record",
     "\tdefault:\n\t\treturn nil\n\t}\n\treturn fmt.Errorf(\"a233: %s %q in record",
     "^TestVal", "모르는 valuation_model 허용"),
    ("M6", "valuation.go", "case up.Cmp(valUpsideBuy) >= 0:", "case up.Cmp(valUpsideBuy) > 0:",
     "^TestVal", "상승여력 50% 경계 ≥ → >"),
    ("M7", "score.go", "at(opm, scoreOPMHigh) || at(roe, scoreROEHigh)", "at(opm, scoreOPMHigh) && at(roe, scoreROEHigh)",
     "^TestScore", "항목 3 「또는」 → 「그리고」"),
    ("M8", "score.go", "if revCur.Cmp(revPrev) > 0 {", "if revCur.Cmp(revPrev) >= 0 {",
     "^TestScore", "항목 2 보합을 증가로"),
    ("M9", "score.go", "\t\tcase ScoreStatusMissing:\n", "\t\tcase \"never\":\n",
     "^TestScore", "결측 항목을 소계에서 0 으로 셈"),
    ("M10", "finfilter.go", "\t\t\t\tcapDebtCheck = debtCheck(FinCheckDebtCap, s.cap, FinReasonDebtAboveCap)", "\t\t\t\t_ = s",
     "^TestFin", "부채비율 절대 상한(b) 빼기 — 업종 평균만"),
    ("M11", "finfilter.go", "\t\tindCheck = debtCheck(FinCheckDebtIndustry, avg, FinReasonDebtAboveIndustry)",
     "\t\tindCheck = FinCheck{Check: FinCheckDebtIndustry, Status: FinStatusPass}",
     "^TestFin", "부채비율 업종 평균(a) 빼기 — 상한만(「그리고」 → 한쪽)"),
    ("M12", "finfilter.go", "finPeerMin      = 5", "finPeerMin      = 4",
     "^TestFin", "비교 기업 최소 5 → 4"),
    ("M13", "finfilter.go", "roe.Cmp(finROEMin) < 0", "roe.Cmp(finROEMin) <= 0",
     "^TestFin", "ROE 15% 경계 < → ≤"),
    ("M14", "finfilter.go", "qr.Cmp(finQuickMin) < 0", "qr.Cmp(finQuickMin) <= 0",
     "^TestFin", "당좌비율 67% 경계 < → ≤"),
    ("M15", "finfilter.go", "debt.Cmp(bound) > 0", "debt.Cmp(bound) >= 0",
     "^TestFin", "부채비율 경계 > → ≥"),
    ("M16", "finfilter.go", "totalEq.Cmp(paidIn) < 0", "totalEq.Cmp(paidIn) <= 0",
     "^TestFin", "자본잠식 경계 < → ≤"),
    ("M17", "finfilter.go", "if !d.Before(from) {", "if d.After(from) {",
     "^TestFin", "전환사채 12개월 시작일 제외"),
    ("M18", "finfilter.go", "if !in.ConvertibleBondChecked && cbCheck.Status == FinStatusPass {", "if false {",
     "^TestFin", "전환사채 미조회를 「없음」으로 통과"),
    ("M19", "finfilter.go", "\t\t\tif res.Status == FinStatusPass {\n\t\t\t\tres.Status = FinStatusHold", "\t\t\tif true {\n\t\t\t\tres.Status = FinStatusHold",
     "^TestFin", "결측 보류가 확정 제외를 덮음"),
    ("M20", "earnings.go", "const earnWindowTradingDays = 3", "const earnWindowTradingDays = 2",
     "^TestEarn", "추정 구간 ±3 → ±2 거래일"),
    ("M21", "earnings.go", "\t\tcase d < est:\n", "\t\tcase d <= est:\n",
     "^TestEarn", "추정일(거래일)을 앞쪽 3일에 셈 — 구간 한 칸 밀림"),
    ("M22", "form4.go", "if tx.Code != form4CodeBuy ||", "if tx.Code == \"\" ||",
     "^TestForm4", "P 외 코드도 셈"),
    ("M23", "form4.go", "!(tx.IsOfficer || tx.IsDirector)", "!(tx.IsOfficer || tx.IsDirector || tx.IsTenPercentOwner)",
     "^TestForm4", "10% 주주만인 보고자도 셈"),
    ("M24", "form4.go", "start := end.AddDate(0, 0, -(form4WindowDays - 1))", "start := end.AddDate(0, 0, -form4WindowDays)",
     "^TestForm4", "30일 창을 31일로"),
    ("M25", "form4.go", "seen[tx.ReporterID] = true", "seen[tx.AccessionNumber] = true",
     "^TestForm4", "같은 보고자 중복을 따로 셈"),
    ("M26", "form4.go", "form4ClusterMin = 3", "form4ClusterMin = 2",
     "^TestForm4", "클러스터 3명 → 2명"),
    # gstack 리뷰 1회차 지적 뒤 추가
    ("M27", "earnings.go", "\tcase EarnStatusOK:\n\tdefault:\n", "\tdefault:\n",
     "^TestEarn", "모르는 상태 레코드를 「매수 가능」으로(fail-open)"),
    ("M28", "earnings.go", "\tif _, err := valParseDay(\"earnings window start\", r.WindowStart); err != nil {\n\t\treturn \"\", err\n\t}\n", "",
     "^TestEarn", "구간 시작일 없는 레코드 허용"),
    ("M29", "finfilter.go", "\tcase eqOwners != nil && eqOwners.Sign() <= 0:", "\tcase ni != nil && eqOwners != nil && eqOwners.Sign() <= 0:",
     "^TestFin", "순이익 결측이 BPS ≤ 0 제외를 가림"),
    ("M30", "finfilter.go", "sum.Quo(sum, big.NewRat(int64(count), 1))", "sum.Quo(sum, big.NewRat(int64(count+skipped), 1))",
     "^TestFin", "업종 평균 분모에 건너뛴 기업 포함"),
    ("M31", "finfilter.go", "Status: FinStatusPass, Reason: FinReasonCurrentLiabZero}", "Status: FinStatusExclude, Reason: FinReasonCurrentLiabZero}",
     "^TestFin", "유동부채 ≤ 0 을 제외로"),
    ("M32", "finfilter.go", "\tif div != \"\" {", "\tif true {",
     "^TestFin", "업종 코드 없을 때 빈 코드 기업을 업종 기업으로 셈"),
    ("M33", "finfilter.go", "\t\tcase totalEq != nil && totalEq.Sign() <= 0:", "\t\tcase false:",
     "^TestFin", "자본총계 ≤ 0 부채비율 제외 갈래 제거(→ nil 비교 패닉 또는 통과)"),
    # gstack 리뷰 2회차 지적 뒤 추가
    ("M34", "earnings.go", "\tif r.WindowStart > r.WindowEnd {", "\tif false {",
     "^TestEarn", "뒤집힌 구간 레코드를 「매수 가능」으로"),
    ("M35", "finfilter.go", "\t\tcase totalEq != nil && totalEq.Sign() <= 0:", "\t\tcase totalEq != nil && totalEq.Sign() <= 0 && len(debtMissing) == 0:",
     "^TestFin", "부채 결측이 자본총계 ≤ 0 제외를 가림"),
]


def sha(p: pathlib.Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()


def main() -> int:
    SCRATCH.mkdir(parents=True, exist_ok=True)
    rows = []
    for mid, fname, old, new, pattern, desc in MUTATIONS:
        target = PKG / fname
        original = target.read_bytes()
        before = sha(target)
        backup = SCRATCH / f"{mid}-{fname}.orig"
        shutil.copyfile(target, backup)
        text = original.decode()
        n = text.count(old)
        if n != 1:
            rows.append((mid, fname, desc, pattern, f"NOT APPLIED (원문 {n}회)", "-", before[:12]))
            continue
        try:
            target.write_text(text.replace(old, new))
            proc = subprocess.run(["go", "test", "-count=1", "-run", pattern, "./tools/a233-lane-paper-compare/..."],
                                  cwd=ROOT, capture_output=True, text=True)
            out = proc.stdout + proc.stderr
            (SCRATCH / f"{mid}.log").write_text(out)
            fails = [l.strip() for l in out.splitlines() if l.startswith("--- FAIL")]
            if proc.returncode == 0:
                verdict = "SURVIVED"
            elif "[build failed]" in out or "build failed" in out:
                verdict = "BUILD FAIL (무효)"
            else:
                verdict = "CAUGHT"
            first = fails[0].replace("--- FAIL: ", "") if fails else out.strip().splitlines()[-1]
        finally:
            shutil.copyfile(backup, target)
        after = sha(target)
        if after != before:
            print(f"{mid}: RESTORE MISMATCH {before} != {after}", file=sys.stderr)
            return 2
        rows.append((mid, fname, desc, pattern, verdict, first, after[:12]))

    print("| id | 파일 | 변이 | 시험 | 판정 | 처음 실패한 시험 | 복원 sha256(앞 12) |")
    print("|---|---|---|---|---|---|---|")
    for r in rows:
        print("| " + " | ".join(c.replace("|", "\\|") for c in r) + " |")
    return 0


if __name__ == "__main__":
    sys.exit(main())
