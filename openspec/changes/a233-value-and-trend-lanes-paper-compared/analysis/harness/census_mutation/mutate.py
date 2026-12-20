#!/usr/bin/env python3
"""a166 census 에 a233 자리 8곳을 넣은 묶음(design D10 143)의 변이 하네스.

쓰는 법: python3 -I mutate.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

- census 는 경로를 키로 쓰므로 도구 폴더 사본으로는 못 잰다. 그래서 `git worktree add --detach` 로 만든
  분리 워크트리(이름이 `-census-mut` 로 끝나야 함)에서 파일을 바꾸고, 변이마다 원래 바이트로 되돌린 뒤 sha256 을 대조한다.
- 변이 목록은 고정 표(sites.json · shapes.json)와 새 시험을 쓰기 전에 정했다(design D10 143).
- 판정: census 변이는 기대한 문구(실패 지점)가 출력에 있어야 CAUGHT. 도구 변이는 need 시험이 전부 실패 목록에 있어야 CAUGHT,
  need 가 비면 「측정」(실패한 시험 이름만 적음). 빌드 실패 · 앵커 미적용은 잡힌 것이 아니다(INVALID).
"""
import hashlib
import json
import shutil
import subprocess
import sys
import time

TOOL = "tools/a233-lane-paper-compare/"
PKG = "./tools/a233-lane-paper-compare/"
CENSUS = ["go", "test", "-count=1", "-run", "TestA166WiringCensus", "./internal/accountbudgetruntime/"]
SHAPE = "reviewed function shape changed: " + TOOL

OPEN_ENGINE = (
    "\tif officialSameDir(configDir, def.ConfigDir) {\n"
    '\t\treturn nil, fmt.Errorf("a233: --config-dir %s 는 엔진 기본 설정 디렉터리임 — 별도 키 디렉터리를 쓸 것", configDir)\n'
    "\t}\n"
)
OPEN_UNKNOWN = (
    "\tif err != nil {\n"
    '\t\treturn nil, errors.New("a233: 엔진 기본 설정 디렉터리를 계산하지 못해 거부")\n'
    "\t}\n"
)
OPEN_TOKEN = (
    "\tif fi, err := os.Stat(tokenFile); err != nil || !fi.Mode().IsRegular() {\n"
    '\t\treturn nil, fmt.Errorf("a233: 토큰 캐시 %s 없음 — 새 캐시를 만들지 않음", tokenFile)\n'
    "\t}\n"
)
OPEN_EMPTY = (
    '\tif configDir == "" {\n'
    '\t\treturn nil, errors.New("a233: --config-dir 필수(기본 경로 금지)")\n'
    "\t}\n"
)
RT_ALLOW = (
    '\tcase name == "" && !(req.Method == http.MethodPost && req.URL.Path == officialTokenPath):\n'
    '\t\twhy = "outside the read allow list"\n'
)
RT_ORIGIN = '\tcase !r.sameOrigin(req.URL):\n\t\twhy = "outside the allowed origin"\n'
BLOCK_CAP = (
    "\tif a.capped() {\n"
    "\t\ta.latchTransient(officialReasonCallCap)\n"
    "\t\treturn officialStatusUnconfirmed, officialReasonCallCap\n"
    "\t}\n"
)
OPEN_DEFAULT = "\t\tc, err := openRecordedOfficial(configDir, rec, http.DefaultTransport.(*http.Transport).Clone())\n"
BLOCKED = '\tif st, reason := a.blocked(); st != "" {'
SKIP = '\tif st, reason := a.blocked(); st != "" && false {'
MINUTE = "func (a *officialAdapter) minutePage(ctx context.Context, req officialMinuteRequest, before string) officialPage {\n"
RAW = "func (a *officialAdapter) rawPage(ctx context.Context, count int, call func(context.Context) error) officialPage {\n"
CAL = "func (a *officialAdapter) Calendar(ctx context.Context, country, date string) (officialCalendarResult, error) {\n"
CALL = "func officialCall[T any](ctx context.Context, a *officialAdapter, call func(context.Context) (T, error)) (T, string, string, error) {\n"

# (id, 종류, 파일, 옛, 새, 기대 문구 또는 need 시험 목록, 설명)
M = [
    # ── census 변이: 고정한 함수에서 안전 장치를 지우거나 넓힘 → census 가 그 함수 이름을 대며 실패해야 함
    ("C01", "census", "official.go", OPEN_ENGINE, "\t_ = def\n", SHAPE + "official.go||officialOpen", "엔진 기본 설정 디렉터리 거절 삭제"),
    ("C02", "census", "official.go", OPEN_UNKNOWN, "\t_ = err\n", SHAPE + "official.go||officialOpen", "기본 디렉터리를 못 구하면 거절하던 것 삭제"),
    ("C03", "census", "official.go", OPEN_TOKEN, "\t_ = os.Stat\n", SHAPE + "official.go||officialOpen", "토큰 캐시 파일 검사 삭제"),
    ("C04", "census", "official.go", 'official.LoadCredentials(func(string) string { return "" }, credFile)', "official.LoadCredentials(os.Getenv, credFile)", SHAPE + "official.go||officialOpen", "환경변수 키 허용"),
    ("C05", "census", "official.go", OPEN_EMPTY, "", SHAPE + "official.go||officialOpen", "빈 --config-dir 허용"),
    ("C06", "census", "official.go", "\treturn canon(a) == canon(b)\n", "\treturn canon(a) == canon(b) && false\n", SHAPE + "official.go||officialSameDir", "같은 디렉터리 판정을 늘 거짓으로"),
    ("C07", "census", "source_record.go", '\tcase "/api/v1/prices":\n\t\treturn "official/prices"\n', '\tcase "/api/v1/prices":\n\t\treturn "official/prices"\n\tcase "/api/v1/orders":\n\t\treturn "official/orders"\n', SHAPE + "source_record.go||officialEndpointName", "읽기 허용 목록에 경로 하나 추가"),
    ("C08", "census", "source_record.go", RT_ALLOW, "", SHAPE + "source_record.go|sourceRecorder|RoundTrip", "허용 목록 밖 요청 거절 삭제"),
    ("C09", "census", "source_record.go", RT_ORIGIN, "", SHAPE + "source_record.go|sourceRecorder|RoundTrip", "허용 주소 밖 요청 거절 삭제"),
    ("C10", "census", "source_record.go", "!(req.Method == http.MethodPost && req.URL.Path == officialTokenPath)", "!(req.Method == http.MethodPost)", SHAPE + "source_record.go|sourceRecorder|RoundTrip", "어느 경로든 POST 허용"),
    ("C11", "census", "source_record.go", "\treturn o != nil && u.Scheme == o.Scheme", "\treturn o == nil || u.Scheme == o.Scheme", SHAPE + "source_record.go|sourceRecorder|sameOrigin", "기준 주소가 없으면 허용"),
    ("C12", "census", "run_cmd.go", "\t\tTransport: rec,\n", "\t\tTransport: base,\n", SHAPE + "run_cmd.go||openRecordedOfficial", "기록 전송을 끼우지 않음"),
    ("C13", "census", "run_cmd.go", "\t\tCheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },\n", "", SHAPE + "run_cmd.go||openRecordedOfficial", "리다이렉트를 따라감"),
    ("C14", "census", "official.go", "func (a *officialAdapter) capped() bool { return a.attempts >= a.maxAttempts }", "func (a *officialAdapter) capped() bool { return false }", SHAPE + "official.go|officialAdapter|capped", "호출 상한 판정을 늘 거짓으로"),
    ("C15", "census", "official.go", BLOCK_CAP, "", SHAPE + "official.go|officialAdapter|blocked", "상한에 닿아도 다음 호출을 막지 않음"),
    ("C16", "census", "official.go", "\t\ta.attempts++\n", "", SHAPE + "official.go|officialAdapter|observe", "HTTP 시도를 세지 않음"),
    ("C17", "census", "official.go", "return &officialAdapter{r: r, maxAttempts: maxAttempts}", "return &officialAdapter{r: r, maxAttempts: maxAttempts + 1<<30}", SHAPE + "official.go||newOfficialAdapter", "넘겨받은 상한을 쓰지 않음"),
    ("C18", "census", "run_cmd.go", "\nfunc insideDir(", "\nfunc a233Unexpected(c *http.Client, r *http.Request) { _, _ = c.Do(r) }\n\nfunc insideDir(", "callsite inventory count changed: got 129 expected 128", "분류 안 된 새 HTTP 호출 자리"),
    # 음성 대조: 고정한 함수의 주석만 바꿈 → census 는 통과해야 함(모양 비교가 주석에 걸리지 않는다는 확인)
    ("N01", "census-pass", "official.go", "\t// 환경변수 키는 무시하고 파일 키만 씀(하네스와 같음)", "\t// 환경변수 키는 무시하고 파일 키만 씀(하네스와 같음 · 주석만 바꿈)", "", "주석만 바꿈 — census 통과가 기대"),
    # ── 도구 변이: census 가 못 보는 배선(변수 초기값 · runCommand 안)
    ("T01", "tool", "run_cmd.go", OPEN_DEFAULT, "\t\tc, err := officialOpen(configDir)\n", ["TestOfficialOpenReachedOnlyThroughRecorder"], "생산 기본값이 기록 전송 없이 클라이언트를 엶"),
    ("T02", "tool", "run_cmd.go", "\ta := newOfficialAdapter(r, maxCalls)\n", "\ta := newOfficialAdapter(r, maxCalls+1<<30)\n", ["TestOfficialCallCapComesFromMaxCallsFlag"], "어댑터에 넘기는 상한을 부풀림"),
    ("T03", "tool", "run_cmd.go", '\tmaxCalls, err := strconv.Atoi(vals["--max-calls"])\n\tif err != nil || maxCalls < 1 {\n', '\tmaxCalls, err := strconv.Atoi(vals["--max-calls"])\n\tif err != nil {\n', ["TestRunCommandRefusals"], "--max-calls 0 · 음수 허용"),
    ("T04", "tool", "official.go", MINUTE + BLOCKED, MINUTE + SKIP, [], "분봉 페이지 읽기가 상한 검사를 건너뜀(측정)"),
    ("T05", "tool", "official.go", RAW + BLOCKED, RAW + SKIP, [], "원문 페이지 읽기가 상한 검사를 건너뜀(측정)"),
    ("T06", "tool", "official.go", CAL + BLOCKED, CAL + SKIP, [], "달력 읽기가 상한 검사를 건너뜀(측정)"),
    ("T07", "tool", "universe.go", CALL + BLOCKED, CALL + SKIP, [], "공통 호출 틀이 상한 검사를 건너뜀(측정)"),
    ("T08", "tool", "run_cmd.go", "\tcapArg := discCapArg[m]\n", "\tmaxCalls = 1 << 30\n\tcapArg := discCapArg[m]\n", ["TestOfficialCallCapComesFromMaxCallsFlag"], "읽은 뒤 상한을 다시 대입"),
    ("T09", "tool", "run_cmd.go", "\nfunc insideDir(", "\nfunc a233Side(d string) (*official.Client, error) { return officialOpen(d) }\n\nfunc insideDir(", ["TestOfficialOpenReachedOnlyThroughRecorder"], "기록 전송 없는 둘째 호출 자리"),
    ("T10", "tool", "run_cmd.go", OPEN_DEFAULT, "\t\topen := openRecordedOfficial\n\t\tc, err := open(configDir, rec, http.DefaultTransport.(*http.Transport).Clone())\n", ["TestOfficialOpenReachedOnlyThroughRecorder"], "여는 함수를 값으로 받아 다른 이름으로 부름"),
]


def sh(root, cmd, timeout=900):
    p = subprocess.run(cmd, cwd=root, capture_output=True, text=True, timeout=timeout)
    return p.returncode, p.stdout + p.stderr


def tool_test(root):
    """도구 패키지 시험을 돌려 (rc, 실패한 최상위 시험, 빌드 실패 여부, panic 여부) 를 돌려줌."""
    rc, out = sh(root, ["go", "test", "-count=1", "-json", PKG])
    failed, build_fail, panic = set(), False, False
    for line in out.splitlines():
        try:
            ev = json.loads(line)
        except ValueError:
            if "[build failed]" in line or "[setup failed]" in line:
                build_fail = True
            continue
        if ev.get("Action") == "build-fail" or "[build failed]" in ev.get("Output", ""):
            build_fail = True
        if "panic:" in ev.get("Output", ""):
            panic = True
        if ev.get("Action") == "fail" and ev.get("Test") and "/" not in ev["Test"]:
            failed.add(ev["Test"])
    return rc, sorted(failed), build_fail, panic


def disk(root):
    return "DISK 여유 %.1f GB" % (shutil.disk_usage(root).free / 1e9)


def stamp():
    return time.strftime("%Y-%m-%d %H:%M:%S %Z")


def main():
    root, want = sys.argv[1].rstrip("/"), sys.argv[2]
    only = set(sys.argv[3:])
    if not root.endswith("-census-mut"):
        sys.exit("분리 워크트리 이름이 -census-mut 로 끝나야 함(실제 작업 트리 보호)")
    rc, head = sh(root, ["git", "rev-parse", "HEAD"])
    if head.strip() != want:
        sys.exit("HEAD %s != 기대 %s" % (head.strip(), want))
    rc, st = sh(root, ["git", "status", "--porcelain"])
    if st.strip():
        sys.exit("워크트리가 깨끗하지 않음:\n" + st)
    print("시작", stamp(), "HEAD", want, disk(root), flush=True)

    def control(tag):
        rc, out = sh(root, CENSUS)
        trc, failed, bf, pn = tool_test(root)
        ok = rc == 0 and trc == 0 and not failed and not bf
        print("대조군 %s: census rc %d · 도구 시험 rc %d 실패 %s 빌드실패 %s — %s" % (tag, rc, trc, failed, bf, "GREEN" if ok else "RED"), flush=True)
        if not ok:
            sys.exit("대조군이 GREEN 이 아님 — 판 무효\n" + out[-2000:])

    control("앞")
    tally = {}
    for i, (mid, kind, fname, old, new, expect, note) in enumerate([m for m in M if not only or m[0] in only], 1):
        path = root + "/" + TOOL + fname
        orig = open(path, "rb").read()
        text = orig.decode()
        if text.count(old) != 1:
            verdict, detail = "INVALID", "앵커 %d회(1회여야 함)" % text.count(old)
        else:
            open(path, "wb").write(text.replace(old, new).encode())
            try:
                brc, bout = sh(root, ["go", "build", PKG])
                if brc != 0:
                    verdict, detail = "INVALID", "빌드 실패: " + bout.strip().splitlines()[-1][:160]
                elif kind in ("census", "census-pass"):
                    rc, out = sh(root, CENSUS)
                    line = next((l.strip() for l in out.splitlines() if "a166_wiring_census_test.go" in l), "")
                    if kind == "census-pass":
                        verdict, detail = ("PASS(기대)" if rc == 0 else "FAIL(기대와 다름)"), line
                    elif rc != 0 and expect in out:
                        verdict, detail = "CAUGHT", line
                    elif rc != 0:
                        verdict, detail = "다른 자리에서 실패", line
                    else:
                        verdict, detail = "SURVIVED", ""
                else:
                    trc, failed, bf, pn = tool_test(root)
                    if bf:
                        verdict, detail = "INVALID", "시험 빌드 실패"
                    elif not failed:
                        verdict, detail = "SURVIVED", "rc %d" % trc
                    elif not expect:
                        verdict, detail = "측정 — 잡힘", "실패 %d: %s" % (len(failed), ", ".join(failed[:6]))
                    elif all(n in failed for n in expect):
                        verdict, detail = "CAUGHT", "실패 %d: %s" % (len(failed), ", ".join(failed[:6]))
                    else:
                        verdict, detail = "지정 시험 밖", "실패 %d: %s" % (len(failed), ", ".join(failed[:6]))
                    if pn:
                        detail += " [panic 있음]"
            finally:
                open(path, "wb").write(orig)
            if hashlib.sha256(open(path, "rb").read()).digest() != hashlib.sha256(orig).digest():
                sys.exit("원복 실패: " + path)
        tally[verdict] = tally.get(verdict, 0) + 1
        print("%s | %s | %s | %s | %s" % (mid, kind, note, verdict, detail), flush=True)
        if i % 10 == 0:
            print(disk(root), flush=True)
    control("뒤")
    rc, st = sh(root, ["git", "status", "--porcelain"])
    print("끝", stamp(), disk(root), "집계", json.dumps(tally, ensure_ascii=False), "git status:", repr(st.strip()), flush=True)


if __name__ == "__main__":
    main()
