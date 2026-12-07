#!/usr/bin/env python3
"""a235 사본 변이 하네스 — internal/official 을 internal/a235-mut-<pid> 로 복사해 사본에만 변이를 심음.

원본 파일에는 손대지 않음(시작 · 끝 sha256 단언). 무변이 대조군이 GREEN 이 아니면 멈춤.
사본에서는 소스 경로를 읽는 다른 시험(a112 정적 시험 등)이 깨질 수 있어 -run TestA235 로 a235 시험만 돌림.
사용: python3 mutate.py  (저장소 루트는 이 파일 위치에서 git 으로 유도)
실행 중에는 같은 worktree 에서 다른 go test · gate 를 돌리지 않음 — 사본이 소스 전수 시험(a112 · a166 census)에 잡힘.
"""
import hashlib
import os
import re
import shutil
import signal
import subprocess
import sys
from pathlib import Path

# 저장소 루트는 git 으로 유도 — 아카이브로 깊이가 바뀌어도 그대로 돎.
ROOT = Path(subprocess.run(["git", "-C", str(Path(__file__).resolve().parent), "rev-parse", "--show-toplevel"],
                          capture_output=True, text=True, check=True).stdout.strip())
SRC_DIR = ROOT / "internal" / "official"
TARGET = "listed_stocks_reads.go"
JUDGE = "a235_listed_stocks_read_only_test.go"  # 판정 함수 쪽 변이의 대상(외부 리뷰 1 · 6 수리)

# (이름, 바꿀 원문, 바꿀 글) — 원문은 사본 파일에 정확히 한 번 있어야 함.
MUTANTS = [
    ("ListedStocks c.get→c.post", "if err := c.get(ctx, listedStocksPath, v, &raw)", "if err := c.post(ctx, listedStocksPath, v, &raw)"),
    ("StockDetails c.get→c.getAcct", "if err := c.get(ctx, stockDetailsPath, v, &raw)", "if err := c.getAcct(ctx, stockDetailsPath, v, &raw)"),
    ("c.accountSeq.Store 삽입", "\tvar raw []apiListedStock\n", "\tc.accountSeq.Store(1)\n\tvar raw []apiListedStock\n"),
    ("별칭 d := c", "\tvar raw []apiStockDetail\n\tif err := c.get(", "\tvar raw []apiStockDetail\n\td := c\n\tif err := d.get("),
    ("목록 required isCommonShare 검사 삭제", "\t\tcase r.IsCommonShare == nil:\n\t\t\tmissing = \"isCommonShare\"\n\t\tcase r.IsinCode", "\t\tcase r.IsinCode"),
    ('결측 M1 키 없음 · null 을 "0" 으로 채움', '\t\tshares := ""\n', '\t\tshares := "0"\n'),
    ('결측 M2 0 을 값으로 침', '!strings.ContainsAny(*raw, "123456789")', '!strings.ContainsAny(*raw, "0123456789")'),
    ('결측 M3 키 없음을 묶음 실패로 되돌림', '\t\t\tmissing = "isCommonShare"\n\t\t}\n', '\t\t\tmissing = "isCommonShare"\n\t\tcase r.SharesOutstanding == nil:\n\t\t\tmissing = "sharesOutstanding"\n\t\t}\n'),
    ('결측 M4 결측 행을 버림', '\t\tshares := ""\n', '\t\tif sharesOutstandingMissing(r.SharesOutstanding) {\n\t\t\tcontinue\n\t\t}\n\t\tshares := ""\n'),
    ('결측 M5 표시 항상 false', 'SharesOutstandingMissing: sharesOutstandingMissing(r.SharesOutstanding),', 'SharesOutstandingMissing: false,'),
    ('결측 M6 원문 "0" 을 "" 로 지움', '\t\t\tshares = *r.SharesOutstanding\n', '\t\t\tif *r.SharesOutstanding != "0" {\n\t\t\t\tshares = *r.SharesOutstanding\n\t\t\t}\n'),
    ('결측 M7 음수 · 지수 통과', '`^[0-9]+(\\.[0-9]+)?$`', '`^-?[0-9]+(\\.[0-9]+)?([eE][0-9]+)?$`'),
    ("symbol 빈 문자열 검사 삭제(목록)", "\t\tcase r.Symbol == nil || *r.Symbol == \"\":\n\t\t\tmissing = \"symbol\"\n\t\tcase r.Name == nil:\n\t\t\tmissing = \"name\"\n\t\tcase r.SecurityType", "\t\tcase r.Symbol == nil:\n\t\t\tmissing = \"symbol\"\n\t\tcase r.Name == nil:\n\t\t\tmissing = \"name\"\n\t\tcase r.SecurityType"),
    ("200 상한 삭제", "len(symbols) == 0 || len(symbols) > stockDetailsMaxSymbols", "len(symbols) == 0"),
    ("빈 market 거절 삭제", "\tif q.Market == \"\" {\n\t\treturn nil, fmt.Errorf(\"official: listed stocks: market is required\")\n\t}\n", ""),
    ("종목 패턴 완화(콤마 허용)", "`^[A-Za-z0-9.\\-]+$`", "`^[A-Za-z0-9.,\\-]+$`"),
    ("종목 패턴 앵커 제거", "`^[A-Za-z0-9.\\-]+$`", "`[A-Za-z0-9.\\-]+`"),
    ("빈 Status 그대로 전송", "\tif q.Status != \"\" {\n\t\tv.Set(\"status\", q.Status)\n\t}\n", "\tv.Set(\"status\", q.Status)\n"),
    ("CommonShare 미전송", "\t\tv.Set(\"commonShare\", strconv.FormatBool(*q.CommonShare))\n", "\t\t_ = strconv.FormatBool(*q.CommonShare)\n"),
    ("오류에 ErrServer 누락", "return fmt.Errorf(\"%w: GET %s row %d: required field %q is missing or null\", ErrServer, path, row, field)", "return fmt.Errorf(\"GET %s row %d: required field %q is missing or null\", path, row, field)"),
    ("요청 전 거절이 ErrServer 를 감쌈", "fmt.Errorf(\"official: listed stocks: market is required\")", "fmt.Errorf(\"%w: listed stocks: market is required\", ErrServer)"),
    ("같은 패키지 생성자 호출(New)", "\tv := url.Values{}\n\tv.Set(\"market\"", "\t_ = New(Credentials{}, \"\")\n\tv := url.Values{}\n\tv.Set(\"market\""),
    ("import os + 패키지 var", "\t\"strings\"\n)\n", "\t\"strings\"\n\t\"os\"\n)\n\nvar a235Leak = os.Args\n"),
    ("exported 함수 추가", "// requiredFieldError ", "func Leak() {}\n\n// requiredFieldError "),
    ("go 문 추가", "\tout := make([]StockDetail, 0, len(raw))\n", "\tgo func() {}()\n\tout := make([]StockDetail, 0, len(raw))\n"),
    # Manager 검증 1차(2026-12-07)에서 살아남은 변이 M6 · M9 · M11 · M14 · M15 와 같은 종류.
    ("M6 market 대문자 변형", 'v.Set("market", q.Market)', 'v.Set("market", strings.ToUpper(q.Market))'),
    ("M15 securityType 상수 STOCK", 'v.Set("securityType", q.SecurityType)', 'v.Set("securityType", "STOCK")'),
    ("status 상수 DELISTED", 'v.Set("status", q.Status)', 'v.Set("status", "DELISTED")'),
    ("M11 상세 IsCommonShare true 고정", "IsCommonShare: *r.IsCommonShare, SharesOutstanding:", "IsCommonShare: true, SharesOutstanding:"),
    ("목록 IsCommonShare true 고정", "IsCommonShare: *r.IsCommonShare, IsinCode:", "IsCommonShare: true, IsinCode:"),
    ("상세 Status ACTIVE 고정", "Currency: *r.Currency, Status: *r.Status,", "Currency: *r.Currency, Status: \"ACTIVE\","),
    ("상세 SecurityType STOCK 고정", "SecurityType: *r.SecurityType, IsCommonShare: *r.IsCommonShare, SharesOutstanding:", "SecurityType: \"STOCK\", IsCommonShare: *r.IsCommonShare, SharesOutstanding:"),
    ("목록 SecurityType STOCK 고정", "Name: *r.Name, SecurityType: *r.SecurityType,", "Name: *r.Name, SecurityType: \"STOCK\","),
    ("M9 보조 함수 안 &Client{}", "// nullResultError ", "func a235Sneaky() { x := &Client{}; _ = x }\n\n// nullResultError "),
    ("M14 패키지 var 초기화식 안 new(Client)", "var stockDetailSymbolPattern = regexp.MustCompile(`^[A-Za-z0-9.\\-]+$`)", "var stockDetailSymbolPattern = func() *regexp.Regexp { _ = new(Client); return regexp.MustCompile(`^[A-Za-z0-9.\\-]+$`) }()"),
    ("목록 result null 검사 삭제", "\tif raw == nil {\n\t\treturn nil, nullResultError(listedStocksPath)\n\t}\n", ""),
    ("상세 result null 검사 삭제", "\tif raw == nil {\n\t\treturn nil, nullResultError(stockDetailsPath)\n\t}\n", ""),
    ("행 하나 건너뛰기(검사 대신 continue)", "\t\tif missing != \"\" {\n\t\t\treturn nil, requiredFieldError(listedStocksPath, i, missing)\n\t\t}\n", "\t\tif missing != \"\" {\n\t\t\t_ = i\n\t\t\tcontinue\n\t\t}\n"),
    ('외부 J1 호출 허용 검사 삭제', '\t\tcase *ast.CallExpr:\n\t\t\tswitch fun := x.Fun.(type) {', '\t\tcase *ast.CallExpr:\n\t\t\tif true {\n\t\t\t\tbreak\n\t\t\t}\n\t\t\tswitch fun := x.Fun.(type) {', 'a235_listed_stocks_read_only_test.go'),
    ('외부 J2 수신자 종류 검사 삭제', '\t\t\t\tcase !a235ReceiverKind(fun.X, kind, receivers, pkgVars):', '\t\t\t\tcase false && !a235ReceiverKind(fun.X, kind, receivers, pkgVars):', 'a235_listed_stocks_read_only_test.go'),
    ('외부 J3 형 단언 금지 삭제', 'out = append(out, fmt.Sprintf("type assertion is not allowed (line %d)", line(x)))', '_ = x', 'a235_listed_stocks_read_only_test.go'),
    ('외부 J4 파일 밖 쓰기 규칙 삭제', '\t\tif id := a235WriteRoot(e); id != nil && unresolved[id] {', '\t\tif id := a235WriteRoot(e); id != nil && false && unresolved[id] {', 'a235_listed_stocks_read_only_test.go'),
    ('외부 J5 허용 목록에 post 추가', '"get": "receiver", "Errorf": "fmt"', '"get": "receiver", "post": "receiver", "Errorf": "fmt"', 'a235_listed_stocks_read_only_test.go'),
    ('외부 J6 interface 메서드 금지 삭제', '\t\t\tif x.Methods != nil && len(x.Methods.List) > 0 {', '\t\t\tif false && x.Methods != nil && len(x.Methods.List) > 0 {', 'a235_listed_stocks_read_only_test.go'),
    ('외부 J7 함수 리터럴 금지 삭제', 'out = append(out, fmt.Sprintf("function literal is not allowed (line %d)", line(x)))', '_ = x', 'a235_listed_stocks_read_only_test.go'),
    ('외부 J8 함수 타입 금지 삭제', '\t\t\tif !ownFuncTypes[x] {', '\t\t\tif false && !ownFuncTypes[x] {', 'a235_listed_stocks_read_only_test.go'),
    ('외부 P(a) 생산 파일에 ctx.Value 형 단언 뒤 .post', '\tvar raw []apiListedStock\n', '\tif w, ok := ctx.Value("writer").(interface {\n\t\tpost(context.Context, string, any, any) error\n\t}); ok {\n\t\t_ = w.post(ctx, "/api/v1/orders", nil, nil)\n\t}\n\tvar raw []apiListedStock\n'),
    ("외부 P(a') 같은 것, 수신자 이름 c 로 가림", '\tvar raw []apiListedStock\n', '\tif c, ok := ctx.Value("writer").(interface {\n\t\tpost(context.Context, string, any, any) error\n\t}); ok {\n\t\t_ = c.post(ctx, "/api/v1/orders", nil, nil)\n\t}\n\tvar raw []apiListedStock\n'),
    ('외부 P(b) 생산 파일에 fmt.Println', '\tvar raw []apiListedStock\n', '\tfmt.Println("x")\n\tvar raw []apiListedStock\n'),
    ('외부 P(c) 생산 파일에서 ErrServer 바꿔치기', '\tvar raw []apiListedStock\n', '\tErrServer = fmt.Errorf("replacement")\n\tvar raw []apiListedStock\n'),
    ('외부 P(d) 생산 파일에 지역 구조체 func 필드 호출', '\tvar raw []apiListedStock\n', '\ts := struct{ f func() }{}\n\tif v, ok := ctx.Value("f").(func()); ok {\n\t\ts.f = v\n\t}\n\tif s.f != nil {\n\t\ts.f()\n\t}\n\tvar raw []apiListedStock\n'),
]


def sha(p: Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()


def run(pkg: str) -> tuple[int, list[str], str]:
    proc = subprocess.run(
        ["go", "test", "-count=1", "-run", "TestA235", "-v", pkg],
        cwd=ROOT, capture_output=True, text=True, timeout=600,
    )
    out = proc.stdout + proc.stderr
    failed = sorted(set(re.findall(r"^--- FAIL: (TestA235\w+)", out, re.M)))
    return proc.returncode, failed, out


def main() -> int:
    head = subprocess.run(["git", "-C", str(ROOT), "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    orig_sha = sha(SRC_DIR / TARGET) + sha(SRC_DIR / JUDGE)
    # 남은 사본이 있으면 소스 전수 시험(a112 · a166 census)을 깨므로 시작 거절, SIGTERM 에도 finally 정리가 돌게 함.
    leftovers = sorted((ROOT / "internal").glob("a235-mut-*"))
    if leftovers:
        print(f"남은 사본 {leftovers} — 지우고 다시 실행")
        return 1
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(143))
    copy = ROOT / "internal" / f"a235-mut-{os.getpid()}"
    shutil.copytree(SRC_DIR, copy)
    pkg = "./" + str(copy.relative_to(ROOT))
    target = copy / TARGET
    base = target.read_text()
    print(f"HEAD {head}  원본 {TARGET} sha256 {orig_sha}  사본 {pkg}")
    try:
        rc, failed, out = run(pkg)
        print(f"무변이 대조군(전): rc={rc} failed={failed}")
        if rc != 0:
            print(out)
            return 1
        for name, old, new, *rest in MUTANTS:
            target = copy / (rest[0] if rest else TARGET)  # 넷째 칸 = 대상 파일(없으면 생산 파일)
            base = target.read_text()
            n = base.count(old)
            if n != 1:
                print(f"[{name}] 원문 {n}회 — 심지 못함(하네스 결함)")
                return 1
            target.write_text(base.replace(old, new, 1))
            rc, failed, out = run(pkg)
            build = "build failed" in out
            verdict = "CAUGHT" if rc != 0 else "SURVIVED"
            detail = "컴파일 실패" if build and not failed else ", ".join(failed)
            print(f"[{name}] {verdict} rc={rc} — {detail}")
            target.write_text(base)
        rc, failed, out = run(pkg)
        print(f"무변이 대조군(후): rc={rc} failed={failed}")
    finally:
        shutil.rmtree(copy)
    end_sha = sha(SRC_DIR / TARGET) + sha(SRC_DIR / JUDGE)
    end_head = subprocess.run(["git", "-C", str(ROOT), "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    print(f"끝: 원본 sha256 {end_sha} ({'같음' if end_sha == orig_sha else '다름!'}), HEAD {end_head} ({'같음' if end_head == head else '다름!'}), 사본 삭제 {not copy.exists()}")
    return 0 if end_sha == orig_sha and end_head == head else 1


if __name__ == "__main__":
    sys.exit(main())
