"""캐시된 OpenDART 주요사항보고 목록(cblist)에서 두 모양을 셈 — 외부 호출 0, 읽기 전용.

(1) 상장사(corp_cls Y · K · N)인데 stock_code 가 빈 행
(2) 전환사채권 발행결정 이름에 공백이 끼어 정확 일치(dartIsCBDecision)가 놓치는 행
사용: python3 -I cblist_count.py <공시 캐시 폴더>
출력은 건수와 공시 이름 모양뿐임(회사 이름 · 접수번호는 찍지 않음).
"""
import base64
import collections
import glob
import json
import os
import re
import sys

TARGET = "주요사항보고서(전환사채권발행결정)"  # opendart.go 의 dartCBDecision 과 같은 글자


def strip_heads(name):
    """앞의 대괄호 머리([기재정정] 등)를 뗌 — dartIsCBDecision 과 같은 순서."""
    while name.startswith("["):
        end = name.find("]")
        if end < 0:
            return None
        name = name[end + 1:]
    return name


def main(cache):
    files = sorted(glob.glob(os.path.join(cache, "opendart_cblist_*")))
    rows = dup = exact = edge = inside = 0
    seen = set()
    cls, empty, exact_empty, status = (collections.Counter() for _ in range(4))
    other = collections.Counter()
    totals = {}
    for path in files:
        entry = json.load(open(path, encoding="utf-8"))
        body = json.loads(base64.b64decode(entry["body"]))  # 캐시 항목의 body 는 base64 로 싼 응답 원문
        status[(str(body.get("status")), body.get("page_count"))] += 1
        window = re.sub(r"_\d+_d[0-9-]+$", "", entry["name"])
        totals[window] = (body.get("total_count"), body.get("total_page"))
        for r in body.get("list") or []:
            rows += 1
            if r.get("rcept_no") in seen:
                dup += 1
            seen.add(r.get("rcept_no"))
            c = r.get("corp_cls", "(없음)")
            cls[c] += 1
            blank = (r.get("stock_code") or "").strip() == ""
            if blank:
                empty[c] += 1
            name = r.get("report_nm", "")
            s = strip_heads(name)
            if s == TARGET:
                exact += 1
                if blank:
                    exact_empty[c] += 1
            elif s is not None and s.strip() == TARGET:
                edge += 1
            elif s is not None and re.sub(r"\s+", "", s) == TARGET:
                inside += 1
            elif "전환사채" in re.sub(r"\s+", "", name):
                other[(re.sub(r"\s+", "", s or name), c, "코드 없음" if blank else "코드 있음")] += 1
    print("파일", len(files), "· status · page_count 분포", dict(status))
    print("창별 (total_count, total_page)", totals)
    print("행", rows, "· 서로 다른 접수번호", len(seen), "· 겹친 행", dup)
    print("corp_cls 분포", dict(cls))
    print("stock_code 빈 행 — corp_cls 별", dict(empty))
    print("상장사(Y · K · N)인데 stock_code 빈 행", sum(v for k, v in empty.items() if k in "YKN"))
    print("발행결정(대괄호 머리 뗀 뒤 정확 일치)", exact, "· 그중 stock_code 빈 행 corp_cls 별", dict(exact_empty))
    print("앞뒤 공백만 달라 안 잡힌 행", edge, "· 이름 안 공백 때문에 안 잡힌 행", inside)
    print("그 밖에 '전환사채' 낱말이 든 이름(공백 지운 모양, corp_cls, 코드 유무 · 건수):")
    for k, v in other.most_common():
        print("  ", v, k)


if __name__ == "__main__":
    main(sys.argv[1])
