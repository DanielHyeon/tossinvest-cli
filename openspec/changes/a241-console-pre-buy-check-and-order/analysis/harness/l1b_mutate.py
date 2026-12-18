#!/usr/bin/env python3
"""a241 L1b 변이 하네스 — 원본 파일을 한 번에 하나씩 바꾸고 선택 시험을 돌린 뒤 되돌림.

쓰는 법(워크트리 루트에서): python3 -I <이 파일> <워크트리 루트> <결과 tsv> [변이 id,…]
- 변이마다 old 문자열이 정확히 한 번 있어야 적용(아니면 INVALID — 결과 아님).
- 판정: 시험 rc!=0 이고 출력에 「panic:」 이 없으면 CAUGHT, panic 이면 PANIC(잡힌 것 아님), 빌드 실패는 INVALID, rc==0 이면 SURVIVED.
- 첫 판 전에 무변이 대조군이 GREEN 이어야 시작. 끝에 원본 sha256 이 시작과 같은지 단언.
- go test 는 메모리 상한(systemd-run scope, 6G) 안에서, 디스크 여유를 시작 · 10개마다 · 끝에 기록.
"""
import hashlib
import os
import shutil
import subprocess
import sys

ROOT = sys.argv[1]
OUT = sys.argv[2]
# 셋째 인자(선택): 다시 돌릴 변이 id 목록(쉼표) — 수리 뒤 재판정용.
ONLY = set(sys.argv[3].split(",")) if len(sys.argv) > 3 else None

C = "internal/console/"
J = "internal/journal/"
CONSOLE = ["./internal/console/"]
JOURNAL = ["./internal/journal/"]

MUTANTS = [
    ("M1", "기본 가격 min → 늘 지금가", C + "a241_pretrade.go",
     "\t\tif lastTick.Cmp(limit) > 0 {", "\t\tif false {", CONSOLE),
    ("M2", "한도 모름일 때 지금가로 채움", C + "a241_pretrade.go",
     "\t\tif def == nil {\n\t\t\tout.Price = ptUnknown(\"가격을 넣어 주세요\")",
     "\t\tif def == nil && last.why == \"\" {\n\t\t\tdef, basis = ptFloorTick(last.v, in.Market), \"last\"\n\t\t}\n\t\tif def == nil {\n\t\t\tout.Price = ptUnknown(\"가격을 넣어 주세요\")", CONSOLE),
    ("M3", "상태 판정 순서 뒤바꿈(판정 못 함을 추격보다 먼저)", C + "a241_pretrade.go",
     "\tcase out.Caution:\n\t\tout.State = ptStateChase\n\tcase len(out.Unjudged) > 0:\n\t\tout.State = ptStateUnknown",
     "\tcase len(out.Unjudged) > 0:\n\t\tout.State = ptStateUnknown\n\tcase out.Caution:\n\t\tout.State = ptStateChase", CONSOLE),
    ("M4", "판정 못 함 → 추격 신호 없음", C + "a241_pretrade.go",
     "\tcase len(out.Unjudged) > 0:\n\t\tout.State = ptStateUnknown",
     "\tcase len(out.Unjudged) > 0:\n\t\tout.State = ptStateNone", CONSOLE),
    ("M5", "손절 폭 배수 경계 < 2 → <= 2", C + "a241_pretrade.go",
     "width.Cmp(big.NewRat(preTradeStopNormalMultiple, 1)) < 0",
     "width.Cmp(big.NewRat(preTradeStopNormalMultiple, 1)) <= 0", CONSOLE),
    ("M6", "최근 매도 창 30일 → 31일", C + "a241_pretrade.go",
     "const preTradeResoldWindow = 30 * 24 * time.Hour",
     "const preTradeResoldWindow = 31 * 24 * time.Hour", CONSOLE),
    ("M7", "장부 창 시작 포함 >= → >", J + "a241_last_sell.go",
     "\t\t   AND committed_at >= ?", "\t\t   AND committed_at > ?", JOURNAL),
    ("M8", "칩 링크에 가격 싣기", C + "a241_pretrade_templates.go",
     '<li><a href="/buy-check?symbol={{.Symbol}}">',
     '<li><a href="/buy-check?symbol={{.Symbol}}&price=1">', CONSOLE),
    ("M9", "판 값과 같은 살 가격을 「비싸게」 로", C + "a241_pretrade.go",
     "Warn:  price != nil && price.Cmp(sold) > 0,", "Warn:  price != nil && price.Cmp(sold) >= 0,", CONSOLE),
    ("M10", "±10% 경계 > → >=", C + "a241_pretrade.go",
     "\t\tcase gap.Cmp(bound) > 0:", "\t\tcase gap.Cmp(bound) >= 0:", CONSOLE),
    ("M11", "가격 칸 autofocus 제거", C + "a241_pretrade_templates.go",
     '{{if eq $.Focus "p"}} autofocus{{end}}', "", CONSOLE),
    ("M12", "판정 못 함에도 주문표를 보임", C + "a241_pretrade_templates.go",
     '{{if eq .State "unknown"}}<div class="ticket unknown-box">', '{{if eq .State "never"}}<div class="ticket unknown-box">', CONSOLE),
    ("M13", "최근 칩이 보유 종목을 빼지 않음", C + "a241_pretrade_http.go",
     "\t\tskip[h.Symbol] = true", "\t\t_ = h", CONSOLE),
    ("M14", "보유 칩이 브로커를 새로 부름(peek → get)", C + "a241_pretrade_http.go",
     "page.Held = ptHeldChips(c.holdings.peek(now).Rows)",
     "page.Held = ptHeldChips(c.holdings.get(r.Context(), now, false, \"\").Rows)", CONSOLE),
    ("M15", "장부 매도 쪽 거름 제거", J + "a241_last_sell.go",
     "WHERE UPPER(TRIM(side)) = 'SELL'", "WHERE UPPER(TRIM(side)) <> ''", JOURNAL),
    ("M16", "라이트 --bc-ink3 를 시안 값(대비 미달)으로", C + "a241_pretrade_templates.go",
     "--bc-ink3:#66717e;", "--bc-ink3:#6b7684;", CONSOLE),
    ("M17", "한도와 같은 지금가를 「위예요」 로", C + "a241_pretrade.go",
     "\t\t\tif diff.Sign() > 0 {", "\t\t\tif diff.Sign() >= 0 {", CONSOLE),
    ("M18", "종목명을 다른 시장 키로 찾음", C + "a241_pretrade_http.go",
     "page.Name = names[symbolKey(market, symbol)]", "page.Name = names[symbolKey(\"us\", symbol)]", CONSOLE),
    ("M19", "기본 가격 기준 문장 뒤바꿈", C + "a241_pretrade.go",
     "\t\tif basis == \"limit\" {", "\t\tif basis == \"last\" {", CONSOLE),
    ("M20", "판정 못 함 오류 원문을 본문 문장에", C + "a241_pretrade.go",
     "\t\t\tcause(readSay, in.ReadErr, readTransient)\n\t\t} else {",
     "\t\t\tcause(readSay+\" \"+in.ReadErr, in.ReadErr, readTransient)\n\t\t} else {", CONSOLE),
    # 자기 리뷰(gstack review) 뒤 수리 · 보강에 대한 변이.
    ("M21", "넣은 가격 > 추격 한도 경고 제거", C + "a241_pretrade.go",
     "\tif limit != nil && price.Cmp(limit) > 0 {", "\tif false {", CONSOLE),
    ("M22", "자동관리 경고 줄 렌더 제거", C + "a241_pretrade_templates.go",
     '{{if .AdoptionWarn}}<small class="warn">{{.Adoption}}</small>{{end}}', "", CONSOLE),
    ("M23", "미배선도 「잠시 뒤 다시」 권고", C + "a241_pretrade_http.go",
     "in.ReadErr, in.ReadSay, in.ReadPermanent = fetch.Err, fetch.Say, c.opts.PreTrade == nil",
     "in.ReadErr, in.ReadSay, in.ReadPermanent = fetch.Err, fetch.Say, false", CONSOLE),
    ("M24", "금액 라디오가 수량을 주 수로 보냄", C + "a241_pretrade_http.go",
     "\tif page.By == \"amount\" {\n\t\tin.Amount = q.Get(\"qty\")", "\tif false {\n\t\tin.Amount = q.Get(\"qty\")", CONSOLE),
    ("M25", "판정 못 함에도 숨은 칸 오류를 요약에", C + "a241_pretrade_http.go",
     "\tif result.State != ptStateUnknown {\n\t\tif msg := result.Errors[\"price\"]", "\tif true {\n\t\tif msg := result.Errors[\"price\"]", CONSOLE),
    ("M26", "최근 칩 중복 제거 없음", C + "a241_pretrade_http.go",
     "\t\tif old.Symbol != chip.Symbol && len(next) < preTradeRecentCap {", "\t\tif len(next) < preTradeRecentCap {", CONSOLE),
    ("M27", "판 값 0 이하 거름 제거", C + "a241_pretrade.go",
     "\t\tif !ok || sold.Sign() <= 0 {", "\t\tif !ok {", CONSOLE),
]


def sha(path):
    with open(path, "rb") as f:
        return hashlib.sha256(f.read()).hexdigest()


def free_gb():
    st = os.statvfs(ROOT)
    return st.f_bavail * st.f_frsize / 1e9


def run(pkgs):
    cmd = ["systemd-run", "--user", "--scope", "--quiet", "-p", "MemoryMax=6G", "-p", "MemorySwapMax=0",
           "-p", "OOMPolicy=continue", "go", "test", "-timeout", "30m", "-count=1", "-run", "A241"] + pkgs
    p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
    return p.returncode, p.stdout + p.stderr


def main():
    files = sorted({m[2] for m in MUTANTS})
    before = {f: sha(os.path.join(ROOT, f)) for f in files}
    backup = {f: open(os.path.join(ROOT, f), "rb").read() for f in files}
    log = open(OUT, "w")
    log.write(f"# 시작 · 디스크 여유 {free_gb():.0f} GB\n")
    if free_gb() < 20:
        log.write("# 여유 20 GB 미만 — 시작하지 않음\n")
        return 2
    for pkgs in (CONSOLE, JOURNAL):
        rc, out = run(pkgs)
        if rc != 0:
            log.write(f"# 무변이 대조군 실패 {pkgs}\n{out}\n")
            return 2
    log.write("# 무변이 대조군 GREEN(console · journal)\nid\t변이\t결과\t근거\n")
    for i, (mid, desc, rel, old, new, pkgs) in enumerate(MUTANTS, 1):
        if ONLY and mid not in ONLY:
            continue
        path = os.path.join(ROOT, rel)
        text = backup[rel].decode()
        if text.count(old) != 1:
            log.write(f"{mid}\t{desc}\tINVALID\told 문자열 {text.count(old)}회\n")
            continue
        try:
            with open(path, "w") as f:
                f.write(text.replace(old, new))
            rc, out = run(pkgs)
        finally:
            with open(path, "wb") as f:
                f.write(backup[rel])
        if rc == 0:
            verdict, why = "SURVIVED", "선택 시험 통과"
        elif "panic:" in out:
            verdict, why = "PANIC", "panic — 잡힌 것 아님"
        elif "[build failed]" in out or "setup failed" in out:
            verdict, why = "INVALID", "빌드 실패"
        else:
            failed = sorted({l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL:")})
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
