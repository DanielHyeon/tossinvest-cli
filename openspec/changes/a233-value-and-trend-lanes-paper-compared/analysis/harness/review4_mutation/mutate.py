#!/usr/bin/env python3
"""리뷰 넷 수리 묶음(design D10 144 (가) ~ (사) · 판 올림 · census 한 키 재기준화)의 변이 하네스.

쓰는 법: python3 -I mutate.py <분리 워크트리 루트> <기대 HEAD sha> [id ...]

- `git worktree add --detach` 로 만든 분리 워크트리(이름이 `-r4-mut` 로 끝나야 함)에서 파일을 바꾸고, 변이마다 원래 바이트로 되돌린 뒤 sha256 을 대조한다.
  census 는 경로를 키로 쓰므로 도구 폴더 사본으로는 못 잰다(census_mutation/mutate.py 와 같은 까닭 — 그 하네스의 틀을 그대로 씀).
- 변이 목록은 시험을 쓰기 전에 정했다(D10 144 (타)). 앵커(옛 글자)는 구현이 끝난 뒤 적었다.
- 첫 판(6a80c96af) 뒤에 고친 것: G08 이 살아남아 따라가 보니 줄바꿈 경계가 부정문을 통과시켰다(D10 144 (가) 보강). 구현이 바뀌어
  END_OK 앵커를 새 글자로, G05 를 뒤집은 변이(줄바꿈을 다시 경계로)로, G08 을 need 있는 변이로 바꿨다. 첫 판의 원문은 analysis/mutation/ 에 그대로 있다.
- 판정: 도구 변이는 need 시험이 전부 실패 목록에 있어야 CAUGHT, need 가 비면 「측정」(실패한 시험 이름만 적음).
  census 변이는 기대한 문구가 출력에 있어야 CAUGHT. 빌드 실패 · 앵커 미적용은 잡힌 것이 아니다(INVALID). panic 은 표시한다.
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
SHAPE = "reviewed function shape changed: " + TOOL + "source_record.go|sourceRecorder|RoundTrip"

SHAPED = " ||\n\t\t\t\t!dartAuditCleanShaped(rs, nl, i+len(w))) {\n"
END_OK = "\tif j >= len(rs) || !unicode.IsLetter(rs[j]) && !unicode.IsDigit(rs[j]) {\n"
LOOP_END = "\t\t\treturn i\n\t\t}\n\t}\n\treturn -1\n}\n\n// dartAuditSentence 는"
FIRST_ONLY = "\t\t\treturn i\n\t\t}\n\t\tif string(rs[i:i+len(w)]) == dartAuditCleanWord {\n\t\t\treturn -1\n\t\t}\n\t}\n\treturn -1\n}\n\n// dartAuditSentence 는"
TOKEN = "\t\ta.attempts++\n\t\ta.authStopped = true\n\t\tif reason != officialReasonAuth {\n\t\t\tst, reason = officialStatusUnconfirmed, officialReasonTokenFailed\n\t\t}\n"
AVG = "\t\t\tif a.ID == AccountB {\n\t\t\t\tlog.event(a, m, p.Symbol, EventAveragingBlocked, ReasonRegimeUnavailable, \"\")\n\t\t\t}\n\t\t\tcontinue\n"
B_LOOP = "\t\tif p.Market != m {\n\t\t\tcontinue\n\t\t}\n\t\tcand := inputs[p.Symbol]\n"
A_LOOP = "\t\tif p.Market != m {\n\t\t\tcontinue\n\t\t}\n\t\t// 논리 손절(L1"
RT_ALLOW = (
    '\tcase name == "" && !(req.Method == http.MethodPost && req.URL.Path == officialTokenPath):\n'
    '\t\twhy = "outside the read allow list"\n'
)
RT_ORIGIN = '\tcase !r.sameOrigin(req.URL):\n\t\twhy = "outside the allowed origin"\n'

SHAPE_T = ["TestReview4NegatedCleanIsUnconfirmed"]
PASS_T = ["TestReview4AllowedCleanShapesPass"]
BREAK_T = ["TestReview4LineBreakThenLetterIsUnconfirmed"]
EDGAR_T = ["TestReview4EdgarLatestDroppedFlag"]
TOKEN_T = ["TestReview4TokenExchangeFailureStopsRun"]
ADD_T = ["TestReview4UnjudgedRegimeBlocksLaneBAdds"]

# (id, 종류, 파일, 옛, 새, need 시험 목록 또는 census 기대 문구, 설명)
M = [
    # ── (가) 감사의견 허용 꼴
    ("G01", "tool", "opendart_audit.go", SHAPED, ") {\n", SHAPE_T, "허용 꼴 검사를 지움(옛 규칙으로)"),
    ("G02", "tool", "opendart_audit.go", "\t\tj += len(op)\n", "", PASS_T, "「의견」 을 건너뛰지 않음(실제 표기 「적정의견」 이 확인 불가)"),
    ("G03", "tool", "opendart_audit.go", 'var dartAuditCleanTails = []string{"강조사항"}', "var dartAuditCleanTails = []string{}", PASS_T, "허용 낱말 「강조사항」 삭제"),
    ("G04", "tool", "opendart_audit.go", LOOP_END, FIRST_ONLY, ["TestReview4EveryCleanTermIsChecked"], "첫 「적정」 만 봄"),
    ("G05", "tool", "opendart_audit.go", END_OK, "\tif j >= len(rs) || nl[j] || !unicode.IsLetter(rs[j]) && !unicode.IsDigit(rs[j]) {\n", BREAK_T, "줄바꿈을 다시 경계로 봄(「적정의견\\n이 아닙니다」 통과 — 첫 판 뒤 뒤집은 변이)"),
    ("G06", "tool", "opendart_audit.go", END_OK, "\tif j < len(rs) && (!unicode.IsLetter(rs[j]) && !unicode.IsDigit(rs[j])) {\n", PASS_T, "글 끝을 허용 꼴로 보지 않음"),
    ("G07", "tool", "opendart_audit.go", END_OK, "\tif j >= len(rs) || !unicode.IsLetter(rs[j]) {\n", SHAPE_T, "숫자를 구분 기호로 봄(「적정의견1」 통과)"),
    ("G08", "tool", "opendart_audit.go", " && !slices.Contains(nl[j:j+len(op)], true) {\n", " {\n", BREAK_T, "「의견」 이 줄바꿈에 걸쳐도 같은 용어로 봄(첫 판에서 생존 — 시험을 더한 뒤 need 를 채움)"),
    ("G09", "tool", "opendart_audit.go", 'const dartAuditCleanOpinion = "의견"', 'const dartAuditCleanOpinion = "의"', [], "허용 낱말 「의견」 을 줄임 — 거울 값도 같이 바뀜(측정)"),
    # ── (나) EDGAR 버린 최신 접수
    ("E01", "tool", "edgar.go", "\t\tout.LatestDropped = dropped\n", "", EDGAR_T, "표지를 적지 않음"),
    ("E02", "tool", "edgar.go", "accns[dropped].filed >= accns[out.Reports[n-1].Report.FilingID].filed", "accns[dropped].filed > accns[out.Reports[n-1].Report.FilingID].filed", EDGAR_T, "같은 날 접수를 세지 않음(≥ → >)"),
    ("E03", "tool", "edgar.go", 'out.Notes = append(out.Notes, accn+": fy or fp null")\n\t\t\tdrop(accn)\n', 'out.Notes = append(out.Notes, accn+": fy or fp null")\n', EDGAR_T, "버림 사유 「fy · fp null」 을 세지 않음"),
    ("E04", "tool", "edgar.go", 'out.Notes = append(out.Notes, accn+": fp and form not a measured pair")\n\t\t\tdrop(accn)\n', 'out.Notes = append(out.Notes, accn+": fp and form not a measured pair")\n', EDGAR_T, "버림 사유 「짝 불일치」 를 세지 않음"),
    ("E05", "tool", "edgar.go", "\t\t\tfor _, accn := range byKey[key] {\n\t\t\t\tdrop(accn)\n\t\t\t}\n", "", EDGAR_T, "버림 사유 「중복 주장」 을 세지 않음"),
    ("E06", "tool", "assemble_lanea.go", 'if ef.LatestDropped != "" {', 'if ef.LatestDropped != "" && false {', ["TestReview4DroppedLatestStopsUSScore"], "레인 A 점수가 표지를 읽지 않음"),
    ("E07", "tool", "assemble_lanea_logic.go", 'if ef.LatestDropped != "" {', 'if ef.LatestDropped != "" && false {', ["TestReview4DroppedLatestStopsUSLogicStop"], "논리 손절이 표지를 읽지 않음"),
    ("E08", "tool", "edgar.go", "\t\tif a.filed > asOf {\n\t\t\tcontinue\n", "\t\tif a.filed > asOf {\n\t\t\tdrop(accn)\n\t\t\tcontinue\n", EDGAR_T, "판정일 뒤 접수도 버린 것으로 셈"),
    ("E09", "tool", "edgar.go", "accns[accn].filed > accns[dropped].filed {", "accns[accn].filed < accns[dropped].filed {", [], "버린 접수 가운데 가장 이른 것을 고름(측정)"),
    # ── (다) 토큰 발급 실패
    ("K01", "tool", "official.go", TOKEN, TOKEN.replace("\t\ta.attempts++\n", ""), TOKEN_T, "실패한 발급을 시도 수에 세지 않음"),
    ("K02", "tool", "official.go", TOKEN, TOKEN.replace("\t\ta.authStopped = true\n", ""), TOKEN_T, "발급 실패에 걸쇠를 걸지 않음"),
    ("K03", "tool", "source_record.go", '\tr.tokenLast = name == ""', "\tr.tokenLast = false", TOKEN_T, "기록 전송이 표지를 세우지 않음"),
    ("K04", "tool", "run_cmd.go", "\ta.tokenEnded = rec.tokenEnded", "\t_ = rec.tokenEnded", TOKEN_T, "run 이 표지를 어댑터에 잇지 않음"),
    ("K05", "tool", "source_record.go", '\tr.tokenLast = name == ""', "\tr.tokenLast = true", [], "GET 뒤에도 표지가 참(성공한 발급 뒤 GET 실패를 발급 실패로 셈 — 측정)"),
    ("K06", "tool", "official.go", TOKEN, "\t\ta.attempts++\n\t\ta.authStopped = true\n", ["TestReview4TokenExchangeFailureReason"], "사유를 official_token_failed 로 바꾸지 않음(첫 판에서는 need 없는 측정 — 살아남아 사유 글자 시험을 더함)"),
    # ── (라) 3xx 일시 실패
    ("R01", "tool", "official.go", "\treturn officialTransientReasons[reason] || officialRedirectReason.MatchString(reason)\n", "\treturn officialTransientReasons[reason]\n", ["TestReview4RedirectIsTransient", "TestReview4RedirectStopsTheWindowAsTransient"], "3xx 를 일시 실패로 보지 않음(옛 규칙으로)"),
    ("R02", "tool", "official.go", "`^official_api_3[0-9]{2}$`", "`^official_api_3[1-9][0-9]$`", ["TestReview4RedirectIsTransient"], "300 을 뺌(아래 경계)"),
    ("R03", "tool", "official.go", "`^official_api_3[0-9]{2}$`", "`^official_api_[34][0-9]{2}$`", ["TestReview4RedirectIsTransient"], "4xx 까지 일시 실패로 넓힘(위 경계)"),
    ("R04", "tool", "window_check.go", "\tif officialTransient(res.Reason) || res.Reason == officialReasonCallCap {", "\tif officialTransientReasons[res.Reason] || res.Reason == officialReasonCallCap {", ["TestReview4RedirectStopsTheWindowAsTransient"], "창 확인이 옛 목록만 봄"),
    # ── (마) 빈 종목 목록
    ("L01", "tool", "universe.go", "\t\tif len(rows) == 0 {\n", "\t\tif len(rows) == 0 && false {\n", ["TestReview4EmptyListingIsUnconfirmed"], "빈 목록 검사를 지움"),
    ("L02", "tool", "universe.go", "\t\tif len(rows) == 0 {\n", "\t\tif len(rows) == 0 && len(seen) == 0 {\n", ["TestReview4EmptyListingIsUnconfirmed"], "첫 목록이 비었을 때만 멈춤"),
    # ── (바) 빈 달력
    ("D01", "tool", "official.go", '\tif resp.Today.Date == "" {\n', '\tif resp.Today.Date == "" && false {\n', ["TestReview4CalendarEmptyTodayIsUndecidable"], "빈 날짜 검사를 지움"),
    ("D02", "tool", "official.go", "Status: officialStatusUndecidable, Reason: officialReasonDateMissing}", "Status: officialStatusClosed, Reason: officialReasonDateMissing}", ["TestReview4CalendarEmptyTodayIsUndecidable"], "빈 날짜를 휴장으로 답함"),
    # ── (사) 국면 판정 불가 날 추가 매수
    ("B01", "tool", "laneb.go", "\t\tif legDue && c.unjudged {\n", "\t\tif legDue && c.unjudged && false {\n", ADD_T, "레인 B 레그 차단을 지움"),
    ("B02", "tool", "laneb.go", "\t\t} else if closeD.Cmp(trig) <= 0 && c.unjudged {\n", "\t\t} else if closeD.Cmp(trig) <= 0 && c.unjudged && false {\n", ADD_T, "레인 B 물타기 차단을 지움"),
    ("B03", "tool", "lanea.go", "\t\t\tcase c.unjudged:\n", "\t\t\tcase c.unjudged && false:\n", ["TestReview4UnjudgedRegimeBlocksLaneAInverseTranche"], "레인 A 역배열 차수 차단을 지움"),
    ("B04", "tool", "laneb.go", "\t\tif legDue && c.unjudged {\n", "\t\tif legDue && !c.unjudged {\n", ADD_T, "레그 차단 조건을 뒤집음(판정된 날을 막음)"),
    ("B05", "tool", "laneb.go", B_LOOP, B_LOOP.replace("if p.Market != m {", "if p.Market != m || c.unjudged {"), ["TestReview4UnjudgedRegimeKeepsSells"], "레인 B 가 판정 불가 날 매도 판정까지 건너뜀"),
    ("B06", "tool", "lanea.go", A_LOOP, A_LOOP.replace("if p.Market != m {", "if p.Market != m || c.unjudged {"), ["TestReview4UnjudgedRegimeKeepsSells"], "레인 A 가 판정 불가 날 매도 판정까지 건너뜀"),
    ("B07", "tool", "laneb.go", AVG, AVG.replace("\t\t\tcontinue\n", ""), ADD_T, "물타기 차단 뒤 레그 판정으로 내려감(레그 차단 사건이 한 줄 더 남음)"),
    ("B08", "tool", "laneb.go", AVG, "\t\t\tlog.event(a, m, p.Symbol, EventAveragingBlocked, ReasonRegimeUnavailable, \"\")\n\t\t\tcontinue\n", ADD_T, "B-noavg 에도 물타기 차단 사건을 적음"),
    ("B09", "tool", "regime.go", 'ReasonRegimeUnavailable = "regime_unavailable"', 'ReasonRegimeUnavailable = "regime_unknown"', [], "사유 글자를 바꿈(측정 — 글자 리터럴로 단언하는 시험이 잡아야 함)"),
    # ── (아) 판 글자
    ("V01", "tool", "rules_dump.go", 'const rulesMirrorEdition = "2026-12-21b"', 'const rulesMirrorEdition = "2026-12-20b"', [], "판 글자를 지난 판으로 되돌림(측정 — 앵커는 판 올림 2026-12-21b 에 맞춤, D10 151)"),
    # ── (자) census — 다시 찍은 RoundTrip 모양이 여전히 장치를 지키는지
    ("C01", "census", "source_record.go", RT_ALLOW, "", SHAPE, "허용 목록 밖 요청 거절 삭제"),
    ("C02", "census", "source_record.go", RT_ORIGIN, "", SHAPE, "허용 주소 밖 요청 거절 삭제"),
    ("C03", "census", "source_record.go", "!(req.Method == http.MethodPost && req.URL.Path == officialTokenPath)", "!(req.Method == http.MethodPost)", SHAPE, "어느 경로든 POST 허용"),
    ("C04", "census", "source_record.go", '\tr.tokenLast = name == "" // ', "\t// ", SHAPE, "더한 한 줄을 지움(옛 모양 — census 는 새 모양만 받아야 함)"),
    ("N01", "census-pass", "source_record.go", "// tokenEnded 는 가장 최근에 보낸 요청이 토큰 발급 POST 였는지임.", "// tokenEnded 는 가장 최근에 보낸 요청이 토큰 발급 POST 였는지임(주석만 바꿈).", "", "주석만 바꿈 — census 통과가 기대"),
]


def sh(root, cmd, timeout=1200):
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
    if not root.endswith("-r4-mut"):
        sys.exit("분리 워크트리 이름이 -r4-mut 로 끝나야 함(실제 작업 트리 보호)")
    rc, head = sh(root, ["git", "rev-parse", "HEAD"])
    if head.strip() != want:
        sys.exit("HEAD %s != 기대 %s" % (head.strip(), want))
    rc, st = sh(root, ["git", "status", "--porcelain"])
    if st.strip():
        sys.exit("워크트리가 깨끗하지 않음:\n" + st)
    todo = [m for m in M if not only or m[0] in only]
    print("시작", stamp(), "HEAD", want, disk(root), "변이", len(todo), flush=True)

    def control(tag):
        rc, out = sh(root, CENSUS)
        trc, failed, bf, pn = tool_test(root)
        ok = rc == 0 and trc == 0 and not failed and not bf
        print("대조군 %s: census rc %d · 도구 시험 rc %d 실패 %s 빌드실패 %s — %s" % (tag, rc, trc, failed, bf, "GREEN" if ok else "RED"), flush=True)
        if not ok:
            sys.exit("대조군이 GREEN 이 아님 — 판 무효\n" + out[-2000:])

    control("앞")
    tally = {}
    for i, (mid, kind, fname, old, new, expect, note) in enumerate(todo, 1):
        path = root + "/" + TOOL + fname
        orig = open(path, "rb").read()
        text = orig.decode()
        if text.count(old) != 1:
            verdict, detail = "INVALID", "앵커 %d회(1회여야 함)" % text.count(old)
        else:
            open(path, "wb").write(text.replace(old, new).encode())
            try:
                # 실행 파일을 워크트리에 남기지 않음(-o /dev/null) — 남기면 끝의 「깨끗한 워크트리」 확인이 흐려짐
                brc, bout = sh(root, ["go", "build", "-o", "/dev/null", PKG])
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
                    names = "실패 %d: %s" % (len(failed), ", ".join(failed[:8]))
                    if bf:
                        verdict, detail = "INVALID", "시험 빌드 실패"
                    elif not failed:
                        verdict, detail = "SURVIVED", "rc %d" % trc
                    elif not expect:
                        verdict, detail = "측정 — 잡힘", names
                    elif all(n in failed for n in expect):
                        verdict, detail = "CAUGHT", names
                    else:
                        verdict, detail = "지정 시험 밖", names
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
