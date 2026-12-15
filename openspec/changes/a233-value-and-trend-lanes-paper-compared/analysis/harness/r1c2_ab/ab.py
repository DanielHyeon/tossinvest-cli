#!/usr/bin/env python3
# a233 로트 C2 A/B — 「판정이 달라지지 않는다」 의 증거(브리프 「증명」: 옛 쪽 = 로트 C 끝 086ef3813, 새 쪽 = 작업 트리).
# r1c_ab/ab.py 를 고치지 않고 읽어 실행함(그 안에서 r1m_ab/ab.py 를 읽음 — 새 쪽 시험 파일 중 옛 쪽과 다른 것은 옛 바이트로, 새 쪽에만 있는 것은 뺌).
# 더한 것 하나: 순번이 섞인 리포트를 **어느 시험이 만들었는지** 이름까지 적음(로트 C 기록이 「따로 재지 않았음」 으로 남긴 자리).
#   - 계측 시험 파일(TESTF)의 abReport 에서 runtime.Callers 로 호출 사슬을 걸어 「main.Test…」 맨 바깥 프레임 이름을 <산출>-names/R<순번> 에 적음
#     (병렬 시험이어도 고루틴 자기 스택이라 섞이지 않음 · 시험 고루틴 밖에서 만든 리포트는 「?」).
#   - 끝에 옛 · 새 리포트 바이트가 다른 순번마다 옛 쪽 · 새 쪽 이름을 찍음. 판정 · 대조 · 종료 코드는 r1m_ab 그대로.
# 실행: python3 -I <this> <워크트리 루트> <시작 커밋> extract
import os, shutil, sys, tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
R1C = os.path.join(HERE, "..", "r1c_ab", "ab.py")
src = open(R1C, encoding="utf-8").read()
tail = '\nns["main"]()'
assert src.rstrip().endswith(tail), "r1c_ab tail changed"
outer = {"__name__": "r1c2_ab", "__file__": R1C}
exec(compile(src.rstrip()[: -len(tail)], R1C, "exec"), outer)
ns = outer["ns"]

T = ns["TESTF"]
IMP = 'import (\n\t"fmt"\n'
HOOK = "\tabReport = func(s string) {\n\t\tabRep++\n"
assert T.count(IMP) == 1 and T.count(HOOK) == 1, "TESTF anchors changed"
NAME = '''\t\tname := "?"
\t\tpcs := make([]uintptr, 64)
\t\tfr := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
\t\tfor {
\t\t\tf, more := fr.Next()
\t\t\t// 시험 바이너리의 함수 이름은 「<가져오기 경로>.TestX.func1」 꼴(main. 아님) — 마지막 / 뒤에서 패키지 이름을 떼고 봄.
\t\t\tfn := f.Function[strings.LastIndex(f.Function, "/")+1:]
\t\t\tif parts := strings.SplitN(fn, ".", 3); len(parts) >= 2 && strings.HasPrefix(parts[1], "Test") {
\t\t\t\tname = parts[1]
\t\t\t}
\t\t\tif !more {
\t\t\t\tbreak
\t\t\t}
\t\t}
\t\tif err := os.MkdirAll(out+"-names", 0o700); err != nil {
\t\t\tpanic(err)
\t\t}
\t\tif err := os.WriteFile(filepath.Join(out+"-names", fmt.Sprintf("R%06d", abRep)), []byte(name), 0o600); err != nil {
\t\t\tpanic(err)
\t\t}
'''
ns["TESTF"] = T.replace(IMP, 'import (\n\t"fmt"\n\t"runtime"\n').replace(HOOK, HOOK + NAME)

# 산출 폴더를 찾으려고 TMPDIR 을 이 하네스가 만든 빈 폴더로 둠(r1m_ab 는 mkdtemp(dir=TMPDIR)). 끝에 지움.
box = tempfile.mkdtemp(prefix="r1c2ab-")
os.environ["TMPDIR"] = box
os.environ["A233_AB_KEEP"] = "1"
rc = 0
try:
    ns["main"]()
except SystemExit as e:
    rc = e.code if isinstance(e.code, int) else (0 if e.code is None else 1)
    if not isinstance(e.code, int) and e.code is not None:
        print(e.code)
finally:
    runs = [d for d in os.listdir(box) if d.startswith("r1mab-")]
    if len(runs) == 1:
        r = os.path.join(box, runs[0])
        rd = lambda *p: open(os.path.join(r, *p), "rb").read()
        old = sorted(n for n in os.listdir(os.path.join(r, "old")) if n.startswith("R"))
        diff = [n for n in old if rd("old", n) != rd("new", n)]
        print("바이트가 다른 리포트 순번과 만든 시험(옛 쪽 · 새 쪽):")
        for n in diff:
            print(f"  {n}: 옛 {rd('old-names', n).decode()} · 새 {rd('new-names', n).decode()}")
        if not diff:
            print("  (없음)")
        # 이름 표본 — 계측이 실제로 이름을 찾는지(첫 판은 접두 「main.」 가정이 틀려 전부 「?」 였음, 2026-12-15).
        names = sorted({rd("old-names", n).decode() for n in os.listdir(os.path.join(r, "old-names"))})
        print("리포트를 만든 시험(옛 쪽, 서로 다른 이름):", len(names), names[:8])
        unnamed = sum(rd(f"{s}-names", n) == b"?" for s in ("old", "new") for n in os.listdir(os.path.join(r, f"{s}-names")))
        print("이름을 못 찾은 리포트(시험 고루틴 밖):", unnamed)
    else:
        print("산출 폴더를 못 찾음:", runs)
        rc = rc or 1
    shutil.rmtree(box, ignore_errors=True)
sys.exit(rc)
