#!/usr/bin/env python3
"""a222 4.1 — 변이 원장 M1~M14(design 「변이 원장」) + 구현자가 찾은 분기 M15~M20 + 4.3 구현 리뷰 처분 N1~N10 중 7 개(a220 harness/mutation_ledger.py 를 옮겨 대상 · 변이만 바꿈).

사본 하나(git archive <rev> 의 go.mod go.sum internal cmd)를 만들고, 변이마다 대상 파일을 원본 바이트로 되돌린 뒤(sha 확인)
문자열 치환 하나(정확히 1 회 일치 단언)를 적용해 선택 시험을 돌림. 무변이 대조군이 GREEN 이 아니면 멈춤(한 번에 하나, 사본에 pid).
실제 worktree 의 대상 파일 sha 는 시작 · 끝에 같아야 함(사본만 변이). GOFLAGS 없음(소스를 읽는 시험이 있음).
사용: python3 -I mutation_ledger.py <worktree> <scratch-dir> [<rev> [<id,id…> [<출력 이름>]]]
  rev 기본 HEAD(사본을 만들 커밋), id 목록 기본 전부, 출력 이름 기본 ledger.
출력: <change>/analysis/mutation/<출력 이름>.json · .log(실행 원문 요약 — 실패 시험 이름과 그 실패 줄)
"""
import hashlib
import json
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(sys.argv[1]).resolve()
SCRATCH = Path(sys.argv[2]).resolve()
REV = sys.argv[3] if len(sys.argv) > 3 else "HEAD"
ONLY = set(sys.argv[4].split(",")) if len(sys.argv) > 4 else None
STEM = sys.argv[5] if len(sys.argv) > 5 else "ledger"
CHANGE = ROOT / "openspec/changes/a222-exit-observation-checks-quote-currency"
OUT = CHANGE / "analysis/mutation"
PRED = "internal/app/engine/exit_quote_currency.go"
LOOP = "internal/app/engine/exitloop.go"

# 선택 시험: a222 새 시험 전부(관측 루프 · 술어 표 · D4 규칙) + a090 미관측(원인 · 알림 · 만료). a219 는 뺌 — 변이가 fakePrices(D4)를 건드리지 않음.
RUN = "^(TestA222|TestA090)"
PACKAGES = ["./internal/app/engine/"]

# (id, 설명, 파일, 원문, 치환)
MUTANTS = [
    ("M1", "거름 삭제", LOOP,
     "\t\tif currency == quoteCurrencyMisScaled {", "\t\tif false && currency == quoteCurrencyMisScaled {"),
    ("M2", "빈 통화도 대조(빈 꼬리표를 시장과 다른 값으로 봄)", PRED,
     "\tif tag == \"\" {\n\t\treturn quoteCurrencyAgrees\n\t}\n\twant, known := adoptionCurrency(market)\n\tif !known || (tag != \"KRW\" && tag != \"USD\") {",
     "\twant, known := adoptionCurrency(market)\n\tif !known || (tag != \"KRW\" && tag != \"USD\" && tag != \"\") {"),
    ("M3", "모르는 통화도 대조", PRED,
     "\tif !known || (tag != \"KRW\" && tag != \"USD\") {", "\tif !known {"),
    ("M4", "adoptionCurrency 대신 currencyFor(모르는 시장 → KRW)", PRED,
     "\twant, known := adoptionCurrency(market)", "\twant, known := currencyFor(market), true"),
    ("M5", "미관측 기록 없이 continue", LOOP,
     "\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteCurrencyMismatch)\n", ""),
    ("M6a", "꼬리표 대문자화 제거", PRED,
     "\ttag := strings.ToUpper(strings.TrimSpace(rawTag))", "\ttag := strings.TrimSpace(rawTag)"),
    ("M6b", "꼬리표 공백 제거 삭제", PRED,
     "\ttag := strings.ToUpper(strings.TrimSpace(rawTag))", "\ttag := strings.ToUpper(rawTag)"),
    ("M7", "규모 조건 삭제(꼬리표만 엇갈려도 거름)", PRED,
     "\tif tag == want {\n\t\treturn quoteCurrencyAgrees\n\t}\n",
     "\tif tag == want {\n\t\treturn quoteCurrencyAgrees\n\t}\n\tif true {\n\t\treturn quoteCurrencyMisScaled\n\t}\n"),
    ("M8a", "KR 문턱 경계 < → <=", PRED,
     "new(big.Rat).Mul(quote, scale).Cmp(reference) < 0", "new(big.Rat).Mul(quote, scale).Cmp(reference) <= 0"),
    ("M8b", "US 문턱 경계 > → >=", PRED,
     "quote.Cmp(new(big.Rat).Mul(reference, scale)) > 0", "quote.Cmp(new(big.Rat).Mul(reference, scale)) >= 0"),
    ("M9", "진입가 판단 불가 시 거름", PRED,
     "\tif !entryOK || !quoteOK {\n\t\treturn quoteCurrencyTagOnly", "\tif !entryOK || !quoteOK {\n\t\treturn quoteCurrencyMisScaled"),
    ("M10", "경고를 B8(quoteUsable) 앞으로", LOOP,
     "\t\tif !o.quoteUsable(quote) {\n\t\t\t// A quote that expired while an earlier position was handled is not a\n"
     "\t\t\t// judgement. Keep its state untouched until the next one-batch cycle.\n"
     "\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteExpired)\n\t\t\tcontinue\n\t\t}\n"
     "\t\t// a222: 꼬리표만 엇갈린 시세의 경고는 판정할 때만 — 임대 만료(위)로 거부된 시세에는 남기지 않음(r2 P2-2).\n"
     "\t\to.noteQuoteCurrency(state, currency, quote.Currency)\n",
     "\t\to.noteQuoteCurrency(state, currency, quote.Currency)\n"
     "\t\tif !o.quoteUsable(quote) {\n\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteExpired)\n\t\t\tcontinue\n\t\t}\n"),
    ("M11", "방향 검사 삭제(양쪽 문턱을 두 시장 모두에)", PRED,
     "\tif want == \"KRW\" {\n",
     "\tif new(big.Rat).Mul(quote, scale).Cmp(reference) < 0 || quote.Cmp(new(big.Rat).Mul(reference, scale)) > 0 {\n"
     "\t\treturn quoteCurrencyMisScaled\n\t}\n\tif want == \"KRW\" {\n"),
    ("M12", "big.Rat 정확 비교 대신 float64 값(53 비트 반올림)으로 비교", PRED,
     "\tr, ok := new(big.Rat).SetString(canonical)",
     "\tf, _ := new(big.Float).SetPrec(53).SetString(canonical)\n\tv, _ := f.Float64()\n\tr, ok := new(big.Rat).SetFloat64(v), f != nil"),
    ("M13", "고점 기준 삭제(진입가만)", PRED,
     "ok && high.Cmp(reference) > 0 {", "false && ok && high.Cmp(reference) > 0 {"),
    ("M14", "경고 래치 삭제(주기마다 경고)", PRED,
     "\t\tif o.quoteCurrencyWarned[m.position.ID] {\n\t\t\treturn\n\t\t}\n", ""),
    ("M15", "래치 해제 삭제(시장 통화 · 빈 꼬리표가 와도 유지)", PRED,
     "\tcase quoteCurrencyAgrees:\n\t\tdelete(o.quoteCurrencyWarned, m.position.ID)\n", "\tcase quoteCurrencyAgrees:\n"),
    ("M16", "모르는 꼬리표도 래치 해제", PRED,
     "\tcase quoteCurrencyAgrees:\n", "\tcase quoteCurrencyAgrees, quoteCurrencyUnknown:\n"),
    ("M17", "CanonicalDecimal 선판독 제거(big.Rat 이 16진 · 지수 표기를 받음)", PRED,
     "\tcanonical, err := riskcalc.CanonicalDecimal(s)\n", "\tcanonical, err := riskcalc.CanonicalDecimal(\"1\")\n\tcanonical = s\n"),
    ("M18", "고점 판독 불가면 거르지 않음(진입가 기준으로 떨어지지 않음)", PRED,
     "\tif high, ok := quoteCurrencyDecimal(highWater); ok && high.Cmp(reference) > 0 {\n",
     "\thigh, ok := quoteCurrencyDecimal(highWater)\n\tif !ok && highWater != \"\" {\n\t\treturn quoteCurrencyTagOnly\n\t}\n\tif ok && high.Cmp(reference) > 0 {\n"),
    ("M19", "D3: observe 가 꼬리표를 싣지 않음", LOOP,
     "SourceTimestamp: q.SourceTimestamp, Currency: q.Currency}", "SourceTimestamp: q.SourceTimestamp}"),
    ("M20", "0 이하 진입가를 판단 가능으로 봄(부호 검사 삭제)", PRED,
     "\tif !ok || r.Sign() <= 0 {", "\tif !ok {"),
    # 4.3 구현 적대 리뷰 처분(Manager) — N1 · N2 · N4 · N7 · N8 은 리뷰가 지목한 변이, N9 · N10 은 P3-4 정리의 구현자 추가.
    ("N1", "거름 갈래 continue → break(같은 주기 뒤 포지션의 판정 · 손절이 사라짐)", LOOP,
     "\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteCurrencyMismatch)\n\t\t\tcontinue\n",
     "\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteCurrencyMismatch)\n\t\t\tbreak\n"),
    ("N2", "경고 currency 를 원문 그대로(정규화 삭제)", PRED,
     "\"currency\", strings.ToUpper(strings.TrimSpace(rawTag)))", "\"currency\", rawTag)"),
    ("N4", "거름을 quoteUsable(B8) 뒤로(만료 원인이 앞섬)", LOOP,
     "\t\tif currency == quoteCurrencyMisScaled {\n\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteCurrencyMismatch)\n\t\t\tcontinue\n\t\t}\n"
     "\t\tif !o.quoteUsable(quote) {\n\t\t\t// A quote that expired while an earlier position was handled is not a\n"
     "\t\t\t// judgement. Keep its state untouched until the next one-batch cycle.\n"
     "\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteExpired)\n\t\t\tcontinue\n\t\t}\n",
     "\t\tif !o.quoteUsable(quote) {\n\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteExpired)\n\t\t\tcontinue\n\t\t}\n"
     "\t\tif currency == quoteCurrencyMisScaled {\n\t\t\to.noteUnobservedCause(&cycle, state.position.ID, unobservedQuoteCurrencyMismatch)\n\t\t\tcontinue\n\t\t}\n"),
    ("N7", "KR 도 고점 기준(진입가와 고점 중 큰 값)", PRED,
     "\tif want == \"KRW\" {\n",
     "\tif high, ok := quoteCurrencyDecimal(highWater); ok && high.Cmp(reference) > 0 && want == \"KRW\" {\n\t\treference = high\n\t}\n\tif want == \"KRW\" {\n"),
    ("N8", "경고 market 을 원문 그대로(정규화 삭제)", PRED,
     "\"market\", strings.ToLower(strings.TrimSpace(m.position.Market))", "\"market\", m.position.Market"),
    ("N9", "경고 래치 정리 호출 삭제", LOOP,
     "\to.pruneQuoteCurrencyWarned(&cycle)\n", ""),
    ("N10", "경고 래치 정리가 held 를 보지 않고 전부 지움", PRED,
     "\t\tif _, ok := held[id]; !ok {\n", "\t\tif _, ok := held[id]; ok || !ok {\n"),
]


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run_tests(copy: Path, log: list[str]) -> tuple[bool, list[str], list[str]]:
    proc = subprocess.run(["go", "test", "-count=1", "-timeout", "30m", "-run", RUN, *PACKAGES],
                          cwd=copy, capture_output=True, text=True)
    out = proc.stdout + proc.stderr
    failed = sorted(set(re.findall(r"--- FAIL: (Test\w+)", out)))
    lines = [l.strip() for l in out.splitlines() if re.search(r"_test\.go:\d+:", l)][:8]
    build = [l for l in out.splitlines() if l.startswith("#") or "build failed" in l or "[setup failed]" in l]
    summary = [l for l in out.splitlines() if re.match(r"^(ok|FAIL|---)\s", l) and not l.startswith("--- PASS")]
    log.extend(summary + build)
    return proc.returncode == 0, failed, lines + build


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    targets = {PRED, LOOP}
    before = {t: sha(ROOT / t) for t in targets}
    head = subprocess.run(["git", "rev-parse", REV], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()
    copy = SCRATCH / f"mutcopy-{__import__('os').getpid()}"
    if copy.exists():
        shutil.rmtree(copy)
    copy.mkdir(parents=True)
    archive = subprocess.run(["git", "archive", REV, "go.mod", "go.sum", "internal", "cmd"], cwd=ROOT, capture_output=True, check=True)
    subprocess.run(["tar", "-x", "-C", str(copy)], input=archive.stdout, check=True)
    pristine = {t: (copy / t).read_bytes() for t in targets}
    pristine_sha = {t: hashlib.sha256(b).hexdigest() for t, b in pristine.items()}
    log = [f"HEAD {head}", f"worktree sha before {before}", f"copy {copy.name}"]

    ok, failed, lines = run_tests(copy, log)
    log.append(f"control ok={ok} failed={failed}")
    if not ok:
        (OUT / f"{STEM}.log").write_text("\n".join(log + lines) + "\n", encoding="utf-8")
        raise SystemExit("control is not GREEN — stop")

    ledger = []
    for mid, desc, target, old, new in MUTANTS:
        if ONLY is not None and mid not in ONLY:
            continue
        for t in targets:
            (copy / t).write_bytes(pristine[t])
            assert sha(copy / t) == pristine_sha[t], f"{t} not restored"
        src = pristine[target].decode()
        if src.count(old) != 1:
            raise SystemExit(f"{mid}: anchor matches {src.count(old)} times in {target}")
        (copy / target).write_text(src.replace(old, new), encoding="utf-8")
        ok, failed, lines = run_tests(copy, log)
        verdict = "SURVIVED" if ok else ("CAUGHT" if failed else "BUILD_FAILED")
        ledger.append({"id": mid, "mutation": desc, "file": target, "verdict": verdict, "failed_tests": failed, "evidence": lines})
        log.append(f"{mid} {verdict} failed={failed}")
    for t in targets:
        (copy / t).write_bytes(pristine[t])
    after = {t: sha(ROOT / t) for t in targets}
    log.append(f"worktree sha after {after}")
    if after != before:
        raise SystemExit("the real worktree changed during the run")
    (OUT / f"{STEM}.json").write_text(json.dumps({"head": head, "run": RUN, "packages": PACKAGES, "mutants": ledger},
                                                ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (OUT / f"{STEM}.log").write_text("\n".join(log) + "\n", encoding="utf-8")
    shutil.rmtree(copy)
    for m in ledger:
        print(m["id"], m["verdict"], ",".join(m["failed_tests"]))


if __name__ == "__main__":
    main()
