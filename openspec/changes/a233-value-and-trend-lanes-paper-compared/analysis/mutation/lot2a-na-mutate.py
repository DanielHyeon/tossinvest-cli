#!/usr/bin/env python3
"""a233 로트 2a 후속(당좌비율 적용 불가 · 음수 거절) 변이 하네스.

실제 파일은 건드리지 않음 — 변이한 사본을 scratch 에 쓰고 `go test -overlay` 로 빌드에만 끼움.
무변이 대조군이 GREEN 이 아니면 멈춤. 변이마다 치환 대상 문자열이 정확히 한 번 있는지 단언함.
사용: python3 -I lot2a-na-mutate.py <scratch-dir>
"""
import json
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(subprocess.check_output(["git", "rev-parse", "--show-toplevel"], cwd=pathlib.Path(__file__).parent, text=True).strip())
PKG = "./tools/a233-lane-paper-compare/..."
TARGET = ROOT / "tools/a233-lane-paper-compare/finfilter.go"

MUTANTS = [
    ("N1 K 판정 항상 참", "case res.Section == finSectionFinancial && (", "case true && ("),
    ("N2 K 판정 항상 거짓", "case res.Section == finSectionFinancial && (", "case false && ("),
    ("N3 음수 검사 삭제(공통 함수)", "if v != nil && v.Sign() < 0 {", "if false {"),
    ("N4 비교 기업 음수 검사 무력화", 'finNonNegative("peer "+p.Symbol, valItemLiabilities.name, l,', 'finNonNegative("peer "+p.Symbol, valItemLiabilities.name, nil,'),
    ("N5 재고자산 음수 검사 빠짐", "inv, err := readNonNeg(valItemInventories)", "inv, err := read(valItemInventories)"),
    ("N6 not_applicable 을 pass 로 표기", "Status: FinStatusNotApplicable, Reason: FinReasonNoCurrentSplit", "Status: FinStatusPass, Reason: FinReasonNoCurrentSplit"),
    ("N7 nil 을 ≤ 0 과 다르게(유동 구분 없는 K 도 결측 보류로)", " || cl == nil && ca == nil && inv == nil):", "):"),
    ("N8 비-K 유동부채 ≤ 0 을 통과로 되돌림", "finHold(FinCheckQuickRatio, FinReasonCurrentLiabZero, nil)", "FinCheck{Check: FinCheckQuickRatio, Status: FinStatusPass, Reason: FinReasonCurrentLiabZero}"),
    ("N9 적용 불가 목록 누락", "res.NotApplicable = append(res.NotApplicable, c.Check)", "_ = c.Check"),
    ("N10 K 범위 64~65 로 축소", "{finSectionFinancial, 64, 66, nil}", "{finSectionFinancial, 64, 65, nil}"),
    ("N11 K 범위 63~66 으로 확대", "{finSectionFinancial, 64, 66, nil}", "{finSectionFinancial, 63, 66, nil}"),
    # 리뷰 1회차 수리분
    ("N12 적용 불가 검사에서 결측 목록 버림", "FinReasonNoCurrentSplit, Missing: quickMissing}", "FinReasonNoCurrentSplit}"),
    ("N13 오류 문구의 입력 값 문자열 비움", "raw = *it.get(r)", "_ = r"),
    ("N14 비교 기업 형식 오류 문구에서 기호 빠짐", 'valParseSigned("peer "+p.Symbol+" total liabilities"', 'valParseSigned("peer total liabilities"'),
    ("N15 다른 중분류 비교 기업 음수도 오류(읽기를 업종 거름 앞으로)", "\t\tif pd != div {\n\t\t\tcontinue\n\t\t}\n", "\t\tif pd != div && p.TotalLiabilities != nil && len(*p.TotalLiabilities) > 0 && (*p.TotalLiabilities)[0] == '-' {\n\t\t\treturn nil, 0, 0, fmt.Errorf(\"negative\")\n\t\t}\n\t\tif pd != div {\n\t\t\tcontinue\n\t\t}\n"),
    ("N16 K 판정에 결측 전체 포함", "cl == nil && ca == nil && inv == nil):", "cl == nil && ca == nil && inv == nil || len(quickMissing) > 0):"),
    # Manager 수리 지시(review2)분
    ("N17 finNonNegative 부호 판정 < 0 → <= 0", "if v != nil && v.Sign() < 0 {", "if v != nil && v.Sign() <= 0 {"),
    ("N18 K nil 판정에서 유동자산 조건 삭제", "cl == nil && ca == nil && inv == nil", "cl == nil && inv == nil"),
    ("N19 K nil 판정에서 재고자산 조건 삭제", "cl == nil && ca == nil && inv == nil", "cl == nil && ca == nil"),
    ("N20 옛 규칙 복귀(K nil 이면 항상 적용 불가)", "(cl != nil && cl.Sign() <= 0 || cl == nil && ca == nil && inv == nil)", "(cl == nil || cl.Sign() <= 0)"),
]


def run(overlay: pathlib.Path | None) -> tuple[int, str]:
    cmd = ["go", "test", "-count=1"]
    if overlay:
        cmd.append(f"-overlay={overlay}")
    cmd.append(PKG)
    p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
    return p.returncode, p.stdout + p.stderr


def main() -> None:
    scratch = pathlib.Path(sys.argv[1])
    scratch.mkdir(parents=True, exist_ok=True)
    src = TARGET.read_text()
    rc, out = run(None)
    print(f"CONTROL rc={rc}")
    if rc != 0:
        print(out)
        sys.exit("control is not GREEN — stop")
    for name, old, new in MUTANTS:
        n = src.count(old)
        assert n == 1, f"{name}: pattern found {n} times"
        mutated = scratch / "finfilter.go"
        mutated.write_text(src.replace(old, new))
        overlay = scratch / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(TARGET): str(mutated)}}))
        rc, out = run(overlay)
        fails = [l.strip() for l in out.splitlines() if l.strip().startswith("--- FAIL") or "panic:" in l or "_test.go:" in l]
        verdict = "CAUGHT" if rc != 0 else "SURVIVED"
        panicked = any("panic:" in l for l in fails)
        print(f"{verdict} rc={rc} panic={panicked} {name}")
        for l in fails[:8]:
            print(f"    {l}")
    assert TARGET.read_text() == src, "target changed on disk"


if __name__ == "__main__":
    main()
