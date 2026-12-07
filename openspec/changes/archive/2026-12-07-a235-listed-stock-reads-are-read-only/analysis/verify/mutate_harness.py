#!/usr/bin/env python3
"""a235 실응답 하네스 사본 변이 — analysis/harness/realresponse 를 realresponse-mut-<pid> 로 복사해 사본의 main.go 에만 변이를 심음.

가짜 서버 시험(태그 a235live)만 돎 — 실 호출 0. 무변이 대조군이 GREEN 이 아니면 멈춤, 원본 sha 전후 단언, 사본 삭제.
사용: python3 mutate_harness.py  (저장소 루트는 git 으로 유도)
"""
import hashlib
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(subprocess.run(["git", "-C", str(Path(__file__).resolve().parent), "rev-parse", "--show-toplevel"],
                          capture_output=True, text=True, check=True).stdout.strip())
SRC = Path(__file__).resolve().parent.parent / "harness" / "realresponse"

MUTANTS = [
    ("401/429 정지 삭제", "if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusTooManyRequests {", "if false {"),
    ("상한 삭제", "if r.attempts >= r.max {", "if false {"),
    ("Authorization 기록", "rec := &attemptRecord{Attempt: r.attempts, Method: req.Method, Path: req.URL.Path, Query: req.URL.RawQuery}",
     "rec := &attemptRecord{Attempt: r.attempts, Method: req.Method, Path: req.URL.Path, Query: req.URL.RawQuery + req.Header.Get(\"Authorization\")}"),
    ("재시도 없음", "for try := 1; try <= 2; try++ {", "for try := 1; try <= 1; try++ {"),
    # 외부 리뷰 2~5 수리의 변이
    ("R2 keep-alive 켬", "\ttr.DisableKeepAlives = true\n", "\ttr.DisableKeepAlives = false\n"),
    ("R3 오류 원문 출력", "\t\t\trec.Outcome = strings.TrimSpace(rec.Outcome + \" error: \" + classify(err, rec.Status))",
     "\t\t\trec.Outcome = strings.TrimSpace(rec.Outcome + \" error: \" + err.Error())"),
    ("R3 안 보낸 오류 원문 출력", "\t\t\tclass := classify(err, 0)\n", "\t\t\tclass := err.Error()\n"),
    ("R3 4xx 본문 저장", "if rec.Status != 0 && (rec.Status < 400 || rec.Status >= 500) {", "if rec.Status != 0 {"),
    ("R4 날짜 상한 삭제", "\tif !t.Before(time.Date(2026, 12, 8, 0, 0, 0, 0, kst)) {", "\tif false && !t.Before(time.Date(2026, 12, 8, 0, 0, 0, 0, kst)) {"),
    ("R4 호출별 창 검사 삭제", "\tif err := approvedWindow(at); err != nil {", "\tif err := approvedWindow(at); false && err != nil {"),
    ("R5 os.Getenv 로 되돌림", "\tcreds, err := official.LoadCredentials(noEnv, credFile)", "\t_ = noEnv\n\tcreds, err := official.LoadCredentials(os.Getenv, credFile)"),
]


def run(pkg: str) -> tuple[int, list[str], str]:
    proc = subprocess.run(["go", "test", "-count=1", "-tags", "a235live", "-v", pkg], cwd=ROOT, capture_output=True, text=True, timeout=600)
    out = proc.stdout + proc.stderr
    return proc.returncode, sorted(set(re.findall(r"^--- FAIL: (TestA235\w+)", out, re.M))), out


def main() -> int:
    orig = hashlib.sha256((SRC / "main.go").read_bytes()).hexdigest()
    copy = SRC.parent / f"realresponse-mut-{os.getpid()}"
    shutil.copytree(SRC, copy)
    pkg = "./" + str(copy.relative_to(ROOT))
    target = copy / "main.go"
    base = target.read_text()
    print(f"원본 main.go sha256 {orig}  사본 {pkg}")
    try:
        rc, failed, out = run(pkg)
        print(f"무변이 대조군(전): rc={rc} failed={failed}")
        if rc != 0:
            print(out)
            return 1
        for name, old, new in MUTANTS:
            if base.count(old) != 1:
                print(f"[{name}] 원문 {base.count(old)}회 — 심지 못함(하네스 결함)")
                return 1
            target.write_text(base.replace(old, new, 1))
            rc, failed, out = run(pkg)
            detail = "컴파일 실패" if "build failed" in out and not failed else ", ".join(failed)
            print(f"[{name}] {'CAUGHT' if rc else 'SURVIVED'} rc={rc} — {detail}")
            target.write_text(base)
        rc, failed, _ = run(pkg)
        print(f"무변이 대조군(후): rc={rc} failed={failed}")
    finally:
        shutil.rmtree(copy)
    end = hashlib.sha256((SRC / "main.go").read_bytes()).hexdigest()
    print(f"끝: 원본 sha256 {'같음' if end == orig else '다름!'}, 사본 삭제 {not copy.exists()}")
    return 0 if end == orig else 1


if __name__ == "__main__":
    sys.exit(main())
