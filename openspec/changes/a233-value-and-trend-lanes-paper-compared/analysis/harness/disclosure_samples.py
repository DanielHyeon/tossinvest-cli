#!/usr/bin/env python3
"""a233 공시 원문 표본 하네스 — OpenDART 8회(+1분기 · 반기 4회 · +감사의견 3회 · +CB 발행결정 2회 · +감사의견 비적정 표기 ≤5회) · EDGAR 6회(+frames 9회)(사람 승인 2026-12-07)만 받음.

읽기 전용 GET 만 씀. 파서가 아니라 다음 로트의 fixture 원문을 남기는 도구임.
표준 라이브러리만 사용. 실행은 `python3 -I` 권장(받은 원문 옆 모듈 로드 차단).

  --dry-run     보낼 요청 목록(키 뺀 매개변수)과 남은 상한만 출력, 호출 0
  (기본)        캐시에 없는 요청만 실호출, 상한 · 멈춤 조건 적용
  --cache-only  캐시만 읽어 산출물 · 요약 재생성, 호출 0
  --self-test   임시 디렉터리에서 상한 · 누계 · 비밀 · 멈춤 로직 점검, 네트워크 0
  --self-check  산출물 · 캐시 전체에서 키 · 연락처 문자열 개수만 출력(값은 출력 안 함)

비밀 규칙: OpenDART 키는 질의 문자열로 나가므로 전체 URL 은 어디에도 출력 · 저장하지 않음.
EDGAR 연락처는 User-Agent 헤더로만 보내고 기록하지 않음. 예외 문구는 URL 을 담을 수 있어 종류만 남김.
"""
import argparse
import collections
import gzip
import hashlib
import io
import json
import os
import re
import stat
import sys
import tempfile
import time
import traceback
import urllib.error
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET
import zipfile
from datetime import datetime, timezone
from pathlib import Path

ANALYSIS = Path(__file__).resolve().parents[1]
OUT = ANALYSIS / "measurements" / "disclosure-samples"
SUMMARY = ANALYSIS / "measurements" / "disclosure-samples-2026-12-07.txt"
CACHE = Path.home() / ".cache" / "tossos-a233" / "disclosure-samples"
KEY_FILE = Path.home() / ".config" / "tossos-a233" / "opendart.key"
CONTACT_FILE = Path.home() / ".config" / "tossos-a233" / "edgar-contact"

# 사람 승인 호출 수(재시도 포함 HTTP 요청 1번 = 1회). 넘는 요청은 보내기 전에 거부함.
# OpenDART 9 = 형식 오류로 실패한 1회(dart-00) + 표본 8회 — Manager 해석(사람 승인 「약 8회 … 줄이지 마세요」)
# +4 = 사람 승인 2026-12-07 다섯째 답 1번 『OpenDART 1분기·반기 표본 4회까지 승인』(design D10 41) — dart-09~12
# +3 = 사람 승인 2026-12-07 열한째 답 「3-2」 『3콜은 쌉니다』(design D10 67) — 감사의견 표본 전용 dart-13~15, 상한 13 → 16
# +2 = 사람 승인 2026-12-07 열두째 답 「1」(design D10 69) — 전환사채권 발행결정 표본 전용 dart-16~17, 상한 16 → 18
# +5 = 사람 승인 2026-12-07 열여섯째 답, design D10 73 — 감사의견 비적정 표기 확인 전용 dart-18~22, 상한 18 → 23
#      (단계는 dart-18~21 넷만 둠 — 다섯째는 확신 있는 대상이 없어 쓰지 않음, measurement audit-opinion-nonclean-samples)
# EDGAR 6 = 표본 6회(edgar-01~06, 사람 승인 2026-12-07)
# +9 = 사람 승인 2026-12-07 여섯째 답 『2번 승인』 — EDGAR frames API 9회(design D10 48) — edgar-07~15
CAPS = {"opendart": 23, "edgar": 15}
HOST_GROUP = {"opendart.fss.or.kr": "opendart", "www.sec.gov": "edgar", "data.sec.gov": "edgar"}
GAP_S = 1.2  # 요청 사이 최소 간격(지시 1초 이상)
GZ_LIMIT = 1 << 20  # gz 1 MiB 넘으면 커밋 대상에는 발췌만 둠
DART = "https://opendart.fss.or.kr/api/"
STOP_HTTP = {401, 403, 429}
DART_OK = {"000", "013"}  # 정상 · 데이터 없음만 계속 진행, 나머지 status 는 전부 멈춤
LIST_BGN, LIST_END = "20261123", "20261207"  # 공시 검색 약 2주 구간(재현을 위해 고정)
GIVEN_CIK = {"AAPL": 320193, "JPM": 19617}  # 지시 값 — edgar-01 응답 값이 우선


# ---------------------------------------------------------------- 비밀 파일
def read_secret(path, ascii_only):
    """권한 600 · 한 줄(끝 개행 하나 허용)만 받음. 실패 사유에 값은 넣지 않음."""
    st = os.stat(path)
    if stat.S_IMODE(st.st_mode) != 0o600:
        raise SystemExit(f"거부: {path.name} 권한이 600 이 아님")
    raw = Path(path).read_bytes()
    if raw.endswith(b"\n"):
        raw = raw[:-1]
    if not raw or b"\n" in raw or b"\r" in raw:
        raise SystemExit(f"거부: {path.name} 가 한 줄이 아님")
    try:
        text = raw.decode("ascii" if ascii_only else "utf-8")
    except UnicodeDecodeError:
        raise SystemExit(f"거부: {path.name} 가 {'ASCII' if ascii_only else 'UTF-8'} 가 아님")
    # 헤더 · 질의 문자열 주입 방지 — 제어 문자 거부
    if any(ord(ch) < 0x20 or ord(ch) == 0x7F for ch in text):
        raise SystemExit(f"거부: {path.name} 에 제어 문자 있음")
    return text


KEY_RE = re.compile(r"[A-Za-z0-9]{40}")
KEY_LINE_RE = re.compile(r"[A-Za-z_][A-Za-z0-9_]*=([A-Za-z0-9]{40})")


def parse_key(line):
    """키 줄 모양은 둘뿐: (a) 40자 영숫자, (b) 이름=40자 영숫자 → 보낼 키는 값만.
    그 밖은 보내기 전에 거절하고, 사유에는 길이와 글자 종류 수만 넣음(내용 · 이름 금지)."""
    if KEY_RE.fullmatch(line):
        return line
    m = KEY_LINE_RE.fullmatch(line)
    if m:
        return m.group(1)
    kinds = collections.Counter("영문" if c.isalpha() else "숫자" if c.isdigit() else "기타" for c in line)
    raise SystemExit(f"거부: 키 줄 모양이 (a) 40자 영숫자 · (b) 이름=40자 영숫자 둘 다 아님 — 길이 {len(line)}, "
                     f"글자 종류 수 영문 {kinds['영문']} · 숫자 {kinds['숫자']} · 기타 {kinds['기타']}")


def load_secrets():
    line = read_secret(KEY_FILE, ascii_only=True)
    return {"key": parse_key(line), "key_line": line, "contact": read_secret(CONTACT_FILE, ascii_only=True)}


# ---------------------------------------------------------------- 누계 · 캐시
def attempts_path():
    return CACHE / "attempts.json"


def load_attempts():
    p = attempts_path()
    return json.loads(p.read_text()) if p.exists() else {}


def bump_attempt(host):
    """보내기 *전에* 누계를 파일에 씀 — 중단돼도 센 호출은 사라지지 않음."""
    att = load_attempts()
    att[host] = att.get(host, 0) + 1
    CACHE.mkdir(parents=True, exist_ok=True)
    tmp = attempts_path().with_suffix(".tmp")
    tmp.write_text(json.dumps(att, sort_keys=True, indent=1) + "\n")
    os.replace(tmp, attempts_path())


def group_count(att, group):
    return sum(n for h, n in att.items() if HOST_GROUP.get(h) == group)


def raw_dir():
    return CACHE / "raw"


def load_record(sid):
    m = raw_dir() / f"{sid}.meta.json"
    if not m.exists():
        return None, None
    rec = json.loads(m.read_text())
    b = raw_dir() / f"{sid}.body.gz"
    body = gzip.decompress(b.read_bytes()) if b.exists() else b""
    return rec, body


def save_record(rec, body):
    raw_dir().mkdir(parents=True, exist_ok=True)
    (raw_dir() / f"{rec['id']}.body.gz").write_bytes(gzip.compress(body, mtime=0))
    (raw_dir() / f"{rec['id']}.meta.json").write_text(json.dumps(rec, ensure_ascii=False, sort_keys=True, indent=1) + "\n")


# ---------------------------------------------------------------- 요청 목록
def jload(body):
    try:
        return json.loads(body)
    except Exception:
        return None


def corp_codes(body):
    """corpCode.xml zip → {stock_code: corp_code}(대상 종목만 — 009410 은 감사의견 dart-14, 066970 은 CB 발행결정 dart-16 용,
    003620 · 003560 · 145210 은 감사의견 비적정 표본 dart-18~21 용)."""
    zf = zipfile.ZipFile(io.BytesIO(body))
    root = ET.fromstring(zf.read(zf.namelist()[0]))
    out = {}
    for el in root.iter("list"):
        sc = (el.findtext("stock_code") or "").strip()
        if sc in ("005930", "105560", "009410", "066970", "003620", "003560", "145210"):
            out[sc] = (el.findtext("corp_code") or "").strip()
    return out


def latest_form4(sub):
    """submissions filings.recent 에서 가장 최근 form '4' 한 행(목록은 최신순)."""
    r = sub["filings"]["recent"]
    for i, form in enumerate(r["form"]):
        if form == "4":
            doc = r["primaryDocument"][i]
            # xslF345X0N/ 접두는 SEC 의 HTML 변환 경로 — 원본 XML 은 접두를 뺀 이름
            if "/" in doc and doc.split("/", 1)[0].lower().startswith("xsl"):
                doc = doc.split("/", 1)[1]
            return {"accession": r["accessionNumber"][i], "doc": doc, "filingDate": r["filingDate"][i]}
    return None


class Step:
    def __init__(self, sid, group, endpoint, build, derive=None, preserved=None):
        self.id, self.group, self.endpoint, self.build, self.derive = sid, group, endpoint, build, derive
        # preserved: 다시 보내지 않는 보존 기록(설명 문장) — 멈춤 판정에도 쓰지 않음
        self.preserved = preserved


def _dart(endpoint, params_fn):
    def build(ctx, dry):
        params = params_fn(ctx, dry)
        return params if isinstance(params, str) else (DART + endpoint, params)
    return build


def _corp(stock):
    def f(ctx, dry):
        cc = ctx.get("corp", {}).get(stock)
        if cc:
            return cc
        return f"<dart-01 응답의 {stock} corp_code>" if dry else None
    return f


def _p(stock, **kw):
    def f(ctx, dry):
        cc = _corp(stock)(ctx, dry)
        if cc is None:
            return f"건너뜀 — dart-01 에서 {stock} corp_code 를 얻지 못함"
        return {"corp_code": cc, **kw}
    return f


def _cik(ctx, tick):
    return ctx.get("cik", {}).get(tick, GIVEN_CIK[tick])


def _form4(src, tick):
    def build(ctx, dry):
        f4 = ctx.get("form4", {}).get(tick)
        if not f4:
            if dry:
                return (f"https://www.sec.gov/Archives/edgar/data/{_cik(ctx, tick)}/<{src} accession>/<{src} primaryDocument>", {})
            return f"건너뜀 — {src} 에서 Form 4 행을 얻지 못함"
        return (f"https://www.sec.gov/Archives/edgar/data/{_cik(ctx, tick)}/{f4['accession'].replace('-', '')}/{f4['doc']}", {})
    return build


# EDGAR frames — 고정 URL(다른 단계 응답에 기대지 않음). 단위 `USD-per-shares` · 기간 `CY2025Q4I`(시점) · `CY2025`(연간)은
# SEC frames API 문서 꼴. +9 = 사람 승인 2026-12-07 여섯째 답 『2번 승인』 — EDGAR frames API 9회(design D10 48)
FRAMES_PATH = "/api/xbrl/frames/"
AUDIT_EP = "accnutAdtorNmNdAdtOpinion.json"
AUDIT_STEPS = (("dart-13", "삼성전자 2025 사업보고서(11011)"), ("dart-14", "태영건설 2023 사업보고서(11011)"),
               ("dart-15", "삼성전자 2026 반기보고서(11012)"))
# 전환사채권 발행결정(주요사항보고서 주요정보 DS005, 개발가이드 apiId 2020033 — 필수 인자 corp_code · bgn_de · end_de, 「최초접수일」 기준)
# 표본 2회(design D10 69): 엘앤에프 066970(dart-08 목록에 원 공시 · 기재정정 둘) · 삼성전자(발행 없음 모양) × 같은 12개월 구간
CB_EP = "cvbdIsDecsn.json"
CB_BGN, CB_END = "20251207", "20261207"
CB_STEPS = (("dart-16", "엘앤에프 066970 전환사채권 발행결정"), ("dart-17", "삼성전자 005930 전환사채권 발행결정"))
# 감사의견 비적정 표기 표본(design D10 73) — 대상 · 근거 보도는 호출 전에 measurement 에 적음(audit-opinion-nonclean-samples-2026-12-07.txt)
NONCLEAN_STEPS = (("dart-18", "KG모빌리티(옛 쌍용자동차) 003620 2020 사업보고서(11011) — 기대 의견거절", "003620", "2020"),
                  ("dart-19", "아이에이치큐 003560 2023 사업보고서(11011) — 기대 의견거절", "003560", "2023"),
                  ("dart-20", "다이나믹디자인 145210 2024 사업보고서(11011) — 기대 한정", "145210", "2024"),
                  ("dart-21", "다이나믹디자인 145210 2025 사업보고서(11011) — 기대 한정", "145210", "2025"))
FRAMES = [("edgar-07", "Assets", "USD", "CY2025Q4I"),
          ("edgar-08", "StockholdersEquity", "USD", "CY2025Q4I"),
          ("edgar-09", "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest", "USD", "CY2025Q4I"),
          ("edgar-10", "AssetsCurrent", "USD", "CY2025Q4I"),
          ("edgar-11", "LiabilitiesCurrent", "USD", "CY2025Q4I"),
          ("edgar-12", "InventoryNet", "USD", "CY2025Q4I"),
          ("edgar-13", "CommonStockDividendsPerShareDeclared", "USD-per-shares", "CY2025"),
          ("edgar-14", "CommonStockDividendsPerShareCashPaid", "USD-per-shares", "CY2025"),
          ("edgar-15", "PaymentsOfDividends", "USD", "CY2025")]


def _frames(concept, unit, period):
    return lambda c, d: (f"https://data.sec.gov{FRAMES_PATH}us-gaap/{concept}/{unit}/{period}.json", {})


def _derive_corp(rec, body, ctx):
    if body[:2] == b"PK":
        ctx["corp"] = corp_codes(body)


def _derive_cik(rec, body, ctx):
    d = jload(body)
    if isinstance(d, dict):
        for v in d.values():
            if v.get("ticker") in GIVEN_CIK:
                ctx.setdefault("cik", {})[v["ticker"]] = int(v["cik_str"])


def _derive_f4(tick):
    def f(rec, body, ctx):
        d = jload(body)
        if isinstance(d, dict) and "filings" in d:
            f4 = latest_form4(d)
            if f4:
                ctx.setdefault("form4", {})[tick] = f4
    return f


STEPS = [
    Step("dart-00-invalid-key", "opendart", "corpCode.xml(보존)", lambda c, d: "보존 전용 — 다시 보내지 않음",
         preserved="53자 줄 전체를 키로 보낸 호출(키 파일 `이름=값` 줄을 그대로 보냄) — HTTP 200 + XML 오류 본문 fixture"),
    Step("dart-01", "opendart", "corpCode.xml", _dart("corpCode.xml", lambda c, d: {}), _derive_corp),
    Step("dart-02", "opendart", "company.json", _dart("company.json", _p("105560"))),
    Step("dart-03", "opendart", "fnlttSinglAcntAll.json",
         _dart("fnlttSinglAcntAll.json", _p("005930", bsns_year="2025", reprt_code="11011", fs_div="CFS"))),
    Step("dart-04", "opendart", "fnlttSinglAcntAll.json",
         _dart("fnlttSinglAcntAll.json", _p("005930", bsns_year="2026", reprt_code="11014", fs_div="CFS"))),
    Step("dart-05", "opendart", "fnlttSinglAcntAll.json",
         _dart("fnlttSinglAcntAll.json", _p("105560", bsns_year="2025", reprt_code="11011", fs_div="CFS"))),
    Step("dart-06", "opendart", "alotMatter.json",
         _dart("alotMatter.json", _p("005930", bsns_year="2025", reprt_code="11011"))),
    Step("dart-07", "opendart", "stockTotqySttus.json",
         _dart("stockTotqySttus.json", _p("005930", bsns_year="2025", reprt_code="11011"))),
    Step("dart-08", "opendart", "list.json",
         _dart("list.json", lambda c, d: {"bgn_de": LIST_BGN, "end_de": LIST_END, "pblntf_ty": "B",
                                          "page_no": "1", "page_count": "100"})),
    # 1분기(11013) · 반기(11012) — 3분기 표본(dart-04)과 같은 해 2026, TTM 사슬 FY(전년) + Q1 + H1 + Q3 (design D10 41)
    Step("dart-09", "opendart", "fnlttSinglAcntAll.json",
         _dart("fnlttSinglAcntAll.json", _p("005930", bsns_year="2026", reprt_code="11013", fs_div="CFS"))),
    Step("dart-10", "opendart", "fnlttSinglAcntAll.json",
         _dart("fnlttSinglAcntAll.json", _p("005930", bsns_year="2026", reprt_code="11012", fs_div="CFS"))),
    Step("dart-11", "opendart", "fnlttSinglAcntAll.json",
         _dart("fnlttSinglAcntAll.json", _p("105560", bsns_year="2026", reprt_code="11013", fs_div="CFS"))),
    Step("dart-12", "opendart", "fnlttSinglAcntAll.json",
         _dart("fnlttSinglAcntAll.json", _p("105560", bsns_year="2026", reprt_code="11012", fs_div="CFS"))),
    # 회계감사인의 명칭 및 감사의견(정기보고서 주요정보, 개발가이드 apiId 2020009 — 필수 인자 corp_code · bsns_year · reprt_code)
    # 감사의견 표본 3회(design D10 67): 삼성 최근 사업보고서 · 태영건설 2023 사업보고서(의견거절로 알려진 사례) · 삼성 최근 반기보고서
    Step("dart-13", "opendart", "accnutAdtorNmNdAdtOpinion.json",
         _dart(AUDIT_EP, _p("005930", bsns_year="2025", reprt_code="11011"))),
    Step("dart-14", "opendart", "accnutAdtorNmNdAdtOpinion.json",
         _dart(AUDIT_EP, _p("009410", bsns_year="2023", reprt_code="11011"))),
    Step("dart-15", "opendart", "accnutAdtorNmNdAdtOpinion.json",
         _dart(AUDIT_EP, _p("005930", bsns_year="2026", reprt_code="11012"))),
    Step("dart-16", "opendart", CB_EP, _dart(CB_EP, _p("066970", bgn_de=CB_BGN, end_de=CB_END))),
    Step("dart-17", "opendart", CB_EP, _dart(CB_EP, _p("005930", bgn_de=CB_BGN, end_de=CB_END))),
] + [Step(sid, "opendart", AUDIT_EP, _dart(AUDIT_EP, _p(stock, bsns_year=year, reprt_code="11011")))
     for sid, _, stock, year in NONCLEAN_STEPS] + [
    Step("edgar-01", "edgar", "files/company_tickers.json",
         lambda c, d: ("https://www.sec.gov/files/company_tickers.json", {}), _derive_cik),
    Step("edgar-02", "edgar", "submissions(AAPL)",
         lambda c, d: (f"https://data.sec.gov/submissions/CIK{_cik(c, 'AAPL'):010d}.json", {}), _derive_f4("AAPL")),
    Step("edgar-03", "edgar", "companyfacts(AAPL)",
         lambda c, d: (f"https://data.sec.gov/api/xbrl/companyfacts/CIK{_cik(c, 'AAPL'):010d}.json", {})),
    Step("edgar-04", "edgar", "Archives Form 4(AAPL)", _form4("edgar-02", "AAPL")),
    Step("edgar-05", "edgar", "submissions(JPM)",
         lambda c, d: (f"https://data.sec.gov/submissions/CIK{_cik(c, 'JPM'):010d}.json", {}), _derive_f4("JPM")),
    Step("edgar-06", "edgar", "Archives Form 4(JPM)", _form4("edgar-05", "JPM")),
] + [Step(sid, "edgar", f"frames {c}/{u}/{p}", _frames(c, u, p)) for sid, c, u, p in FRAMES]


# ---------------------------------------------------------------- 보내기
class _NoRedirect(urllib.request.HTTPRedirectHandler):
    """리다이렉트를 따라가면 승인 밖 둘째 요청이 됨 — 3xx 를 그대로 기록함."""

    def redirect_request(self, *a, **k):
        return None


_OPENER = urllib.request.build_opener(_NoRedirect)


def http_send(url, headers):
    req = urllib.request.Request(url, headers=headers, method="GET")
    try:
        with _OPENER.open(req, timeout=90) as r:
            return r.status, list(r.headers.items()), r.read()
    except urllib.error.HTTPError as e:
        with e:
            return e.code, list(e.headers.items()) if e.headers else [], e.read()


def error_kind(e):
    """예외 문구(str(e))는 URL 을 담을 수 있어 쓰지 않고 종류 이름만 남김."""
    k = type(e).__name__
    if isinstance(e, urllib.error.URLError) and not isinstance(e.reason, str):
        k += "/" + type(e.reason).__name__
    return k


def dart_status(body):
    d = jload(body)
    if isinstance(d, dict) and "status" in d:
        return d.get("status"), d.get("message")
    if body[:2] == b"PK":
        return None, None
    m = re.search(rb"<status>\s*(\d+)\s*</status>", body)
    if m:
        msg = re.search(rb"<message>(.*?)</message>", body, re.S)
        return m.group(1).decode(), (msg.group(1).decode("utf-8", "replace").strip() if msg else None)
    return None, None


def fetch(step, url, params, send, secrets):
    key, contact = secrets["key"], secrets["contact"]
    host = urllib.parse.urlsplit(url).hostname
    if HOST_GROUP.get(host) != step.group:
        raise SystemExit(f"거부: {step.id} 호스트가 승인 그룹 밖")
    if step.group == "opendart":
        full, headers = url + "?" + urllib.parse.urlencode({"crtfc_key": key, **params}), {}
    else:
        full, headers = url, {"User-Agent": contact, "Accept-Encoding": "gzip"}
    path = urllib.parse.urlsplit(url).path
    rec = {"id": step.id, "group": step.group, "host": host, "endpoint": step.endpoint, "path": path,
           "params": params, "received_utc": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.%fZ")}
    t0 = time.monotonic()
    try:
        status, hdrs, wire = send(full, headers)
        rec["error_kind"] = None
    except Exception as e:  # noqa: BLE001 — 결함은 종류만 기록하고 재시도하지 않음
        status, hdrs, wire = None, [], b""
        rec["error_kind"] = error_kind(e)
    rec["elapsed_ms"] = int((time.monotonic() - t0) * 1000)
    rec["http_status"] = status
    # Set-Cookie 는 이름만 — 값은 세션 식별자일 수 있음
    rec["headers"] = [[n, v.split("=", 1)[0].strip() + "=<값 생략>" if n.lower() == "set-cookie" else v] for n, v in hdrs]
    enc = next((v for n, v in hdrs if n.lower() == "content-encoding"), None)
    body = wire
    if enc and enc.strip().lower() == "gzip" and wire:
        body = gzip.decompress(wire)
    rec["content_encoding"] = enc
    rec["wire_bytes"] = len(wire)
    rec["body_bytes"] = len(body)
    rec["body_sha256"] = hashlib.sha256(body).hexdigest()
    rec["dart_status"], rec["dart_message"] = dart_status(body) if step.group == "opendart" else (None, None)
    return rec, body


def stop_reason(rec):
    # 연결 결함도 멈춤 — 네트워크가 죽은 채 계속 보내면 승인 호출만 소모함
    if rec["error_kind"]:
        return f"연결 결함 {rec['error_kind']}"
    if rec["http_status"] in STOP_HTTP:
        return f"HTTP {rec['http_status']}"
    if rec["group"] == "opendart" and rec["dart_status"] is not None and rec["dart_status"] not in DART_OK:
        return f"OpenDART status {rec['dart_status']}"
    return None


# ---------------------------------------------------------------- 실행 루프
def run(mode, send=http_send, sleep=time.sleep, secrets=None):
    """mode: live | dry-run | cache-only. 반환: [(step, rec, body, note)]."""
    ctx, halted, results = {}, {}, []  # halted: 그룹 → 멈춤 사유(그룹끼리 서로 막지 않음)
    att0 = load_attempts()
    planned = collections.Counter()
    last = [None]
    for st in STEPS:
        rec, body = load_record(st.id)
        note = ""
        if rec is None:
            # 멈춤 사유를 먼저 봐야 live 와 cache-only 의 요약이 바이트 같음
            if st.preserved:
                note = "보존 기록 없음"
            elif st.group in halted:
                note = f"보내지 않음 — {halted[st.group]} 로 멈춤"
            elif mode == "cache-only":
                note = "캐시 없음(실호출 0 모드)"
            else:
                used = group_count(load_attempts(), st.group) + planned[st.group]
                spec = None if used >= CAPS[st.group] else st.build(ctx, mode == "dry-run")
                if used >= CAPS[st.group]:
                    note = f"거부 — {st.group} 상한 {CAPS[st.group]} 도달(보내기 전)"
                elif spec is None or isinstance(spec, str):
                    note = spec or "건너뜀 — 앞 응답 없음"
                elif mode == "dry-run":
                    planned[st.group] += 1
                    note = "보낼 예정"
                    print(f"[dry-run] {st.id} {st.group} {st.endpoint} host={urllib.parse.urlsplit(spec[0]).hostname} "
                          f"path={urllib.parse.urlsplit(spec[0]).path} params={json.dumps(spec[1], ensure_ascii=False)}")
                else:
                    if last[0] is not None:
                        sleep(max(0.0, GAP_S - (time.monotonic() - last[0])))
                    bump_attempt(urllib.parse.urlsplit(spec[0]).hostname)
                    rec, body = fetch(st, spec[0], spec[1], send, secrets)
                    last[0] = time.monotonic()
                    save_record(rec, body)
                    print(f"[live] {st.id} {st.endpoint} HTTP={rec['http_status']} err={rec['error_kind']} "
                          f"dart={rec['dart_status']} bytes={rec['body_bytes']} ms={rec['elapsed_ms']}")
        if rec is not None:
            if st.derive:
                try:
                    st.derive(rec, body, ctx)
                except Exception as e:  # noqa: BLE001
                    note = f"파생 실패({type(e).__name__})"
            r = None if st.preserved else stop_reason(rec)
            if r and st.group not in halted:
                halted[st.group] = f"{st.id} {r}"
        results.append((st, rec, body, note))
    if mode == "dry-run":
        att = load_attempts()
        for g in CAPS:
            print(f"[dry-run] {g}: 누계 {group_count(att, g)} · 이번 예정 {planned[g]} · 상한 {CAPS[g]} · "
                  f"예정 뒤 남는 상한 {CAPS[g] - group_count(att, g) - planned[g]}")
    return results, ctx, halted, att0


# ---------------------------------------------------------------- 커밋 대상 산출물
def excerpt(rec, body):
    """gz 1 MiB 초과 본문의 결정적 발췌. (규칙 문장, 발췌 바이트)."""
    view = frames_view(jload(body)) if rec.get("path", "").startswith(FRAMES_PATH) else None
    if view is not None:
        # 요약(§8)이 쓰는 값 전부 — 발췌만으로 같은 요약이 다시 계산됨
        return ("frames 요약 입력: 최상위 키 순서 · data 밖 최상위 값 그대로 · data 길이 · data 행 필드 합집합 · "
                "행마다 cik · end · val 만(entityName · accn · loc 제외, 원래 순서)"), json.dumps(view, ensure_ascii=False).encode()
    if body[:2] == b"PK":
        zf = zipfile.ZipFile(io.BytesIO(body))
        name = zf.namelist()[0]
        xml = zf.read(name)
        root = ET.fromstring(xml)
        lists = root.findall("list")
        keep = [el for i, el in enumerate(lists) if i < 3 or (el.findtext("stock_code") or "").strip() in ("005930", "105560")]
        rule = (f"zip 첫 멤버 {name} 의 루트 <{root.tag}> 아래 <list> 중 문서 순서 첫 3개 + stock_code 005930·105560 행만 남김; "
                "각 행은 자식 태그 → 텍스트 그대로")
        data = {"zip_members": [[i.filename, i.file_size] for i in zf.infolist()], "xml_bytes": len(xml),
                "xml_sha256": hashlib.sha256(xml).hexdigest(), "root": root.tag, "list_count": len(lists),
                "list_with_stock_code": sum(1 for el in lists if (el.findtext("stock_code") or "").strip()),
                "rows": [{c.tag: c.text for c in el} for el in keep]}
        return rule, json.dumps(data, ensure_ascii=False, indent=1).encode()
    d = jload(body)
    if d is not None:
        def cut(x):
            if isinstance(x, list):
                return [cut(v) for v in x[:20]]
            if isinstance(x, dict):
                return {k: cut(v) for k, v in list(x.items())[:50]}
            return x
        return "JSON 재귀 발췌: 배열은 앞 20개, 객체는 앞 50개 키(원래 순서)", json.dumps(cut(d), ensure_ascii=False).encode()
    return "본문 앞 65536 바이트", body[:65536]


def publish(results):
    OUT.mkdir(parents=True, exist_ok=True)
    rules = []
    for st, rec, body, _ in results:
        if rec is None:
            continue
        meta = dict(rec)
        gz = gzip.compress(body, compresslevel=9, mtime=0)
        if len(gz) <= GZ_LIMIT:
            (OUT / f"{st.id}.body.gz").write_bytes(gz)
            meta["stored"] = {"form": "raw-gz", "file": f"{st.id}.body.gz"}
        else:
            rule, ex = excerpt(rec, body)
            (OUT / f"{st.id}.excerpt.gz").write_bytes(gzip.compress(ex, compresslevel=9, mtime=0))
            meta["stored"] = {"form": "excerpt", "file": f"{st.id}.excerpt.gz", "rule": rule,
                              "excerpt_sha256": hashlib.sha256(ex).hexdigest(), "raw_gz_bytes": len(gz),
                              "raw_location": "~/.cache/tossos-a233/disclosure-samples/raw/"}
            rules.append((st.id, rule))
        (OUT / f"{st.id}.meta.json").write_text(json.dumps(meta, ensure_ascii=False, sort_keys=True, indent=1) + "\n")
    return rules


# ---------------------------------------------------------------- 요약(응답에서 읽은 값만)
TARGET_IDS = {"ifrs-full_Equity": "자본총계", "ifrs-full_IssuedCapital": "자본금", "ifrs-full_Liabilities": "부채총계",
              "ifrs-full_CurrentAssets": "유동자산", "ifrs-full_CurrentLiabilities": "유동부채",
              "ifrs-full_Inventories": "재고자산", "dart_OperatingIncomeLoss": "영업이익", "ifrs-full_ProfitLoss": "당기순이익"}
TARGET_NAMES = {"자본총계", "자본금", "부채총계", "유동자산", "유동부채", "재고자산", "영업이익", "영업이익(손실)",
                "당기순이익", "당기순이익(손실)", "분기순이익", "분기순이익(손실)", "당기순손익", "연결당기순이익"}
LIMIT_HDR = re.compile(r"limit|retry|cache|^age$|expires|etag|last-modified|throttl|quota|^x-", re.I)


def fields_union(items):
    seen = []
    for it in items:
        for k in it:
            if k not in seen:
                seen.append(k)
    return seen


def summarize(results, ctx, halted, rules):
    L = []
    w = L.append
    by = {st.id: (st, rec, body, note) for st, rec, body, note in results}
    att = load_attempts()
    w("# a233 공시 원문 표본 — OpenDART · EDGAR (2026-12-07)")
    w("")
    w("상한: OpenDART 23 · EDGAR 15. 사람 승인 약 8회 — 형식 오류로 실패한 1회 + 표본 8회 = 9회, Manager 해석 · 사용자에게 보고됨.")
    w("OpenDART +4 = 사람 승인 2026-12-07 다섯째 답 1번 『OpenDART 1분기·반기 표본 4회까지 승인』(design D10 41) — dart-09~12.")
    w("OpenDART +3 = 사람 승인 2026-12-07 열한째 답 「3-2」 『3콜은 쌉니다』(design D10 67) — 감사의견 표본 전용 dart-13~15.")
    w("OpenDART +2 = 사람 승인 2026-12-07 열두째 답 「1」(design D10 69) — 전환사채권 발행결정 표본 전용 dart-16~17.")
    w("OpenDART +5 = 사람 승인 2026-12-07 열여섯째 답(design D10 73) — 감사의견 비적정 표기 확인 전용 dart-18~22(단계는 dart-18~21 넷).")
    w("EDGAR 6 = 표본 6회(edgar-01~06). +9 = 사람 승인 2026-12-07 여섯째 답 『2번 승인』 — EDGAR frames API 9회(design D10 48) — edgar-07~15.")
    w("")
    w("생성: `analysis/harness/disclosure_samples.py` — `--cache-only` 로 다시 만들면 이 파일과 바이트가 같아야 함.")
    w("원문 캐시: `~/.cache/tossos-a233/disclosure-samples/raw/` · 커밋 대상: `analysis/measurements/disclosure-samples/`.")
    w("비밀: OpenDART 키 · EDGAR 연락처 · 전체 URL 은 기록하지 않음(호스트 · 경로 · 키 뺀 매개변수만). 요청 헤더는 저장하지 않음.")
    w("값은 전부 응답 본문 · 헤더에서 읽은 것이고, 응답에 없으면 「이 표본에 없음」으로 적음.")
    w("")
    w("## 1. 호출 표")
    w("")
    w("| # | id | 엔드포인트 | 매개변수(키 없음) | HTTP | DART status / message | 본문 바이트 | sha256[:12] | ms | 받은 시각(UTC) |")
    w("|---|---|---|---|---|---|---|---|---|---|")
    for n, (st, rec, body, note) in enumerate(results, 1):
        if rec is None:
            w(f"| {n} | {st.id} | {st.endpoint} | — | 안 받음 | {note} | — | — | — | — |")
            continue
        ds = f"{rec['dart_status']} / {rec['dart_message']}" if rec["dart_status"] else ("zip 본문" if body[:2] == b"PK" else "—")
        if st.preserved:
            ds += f" — {st.preserved}"
        http = rec["http_status"] if rec["http_status"] is not None else f"오류 {rec['error_kind']}"
        # 키 정렬 — 막 받은 기록(삽입 순)과 캐시 기록(정렬 저장)의 요약이 같아야 함
        par = json.dumps(rec["params"], ensure_ascii=False, sort_keys=True) if rec["params"] else rec["path"]
        w(f"| {n} | {st.id} | {rec['host']} {st.endpoint} | `{par}` | {http} | {ds} | {rec['body_bytes']} "
          f"(전송 {rec['wire_bytes']}, {rec['content_encoding'] or '압축 없음'}) | {rec['body_sha256'][:12]} | {rec['elapsed_ms']} | {rec['received_utc']} |")
    w("")
    w("## 2. 누계 · 상한 · 멈춤")
    w("")
    for g in CAPS:
        hosts = ", ".join(f"{h} {n}" for h, n in sorted(att.items()) if HOST_GROUP.get(h) == g) or "없음"
        w(f"- {g}: 누계 {group_count(att, g)} / 상한 {CAPS[g]} (호스트별: {hosts}) · 남은 상한 {CAPS[g] - group_count(att, g)}")
    w(f"- 멈춤(그룹별): {'; '.join(f'{g} — {r}' for g, r in halted.items()) or '없음'}")
    missing = [f"{st.id}({note})" for st, rec, _, note in results if rec is None]
    w(f"- 못 받은 것: {', '.join(missing) if missing else '없음'}")
    errs = [f"{st.id}(HTTP {rec['http_status']}, {rec['error_kind']})" for st, rec, _, _ in results
            if rec and (rec["error_kind"] or (rec["http_status"] or 0) >= 300)]
    w(f"- 받았지만 오류 응답: {', '.join(errs) if errs else '없음'}")
    w("")
    w("## 3. 응답 헤더 — 한도 · 재시도 · 캐시")
    w("")
    w(f"한도 · 캐시 관련으로 본 헤더 이름 패턴: `{LIMIT_HDR.pattern}`(대소문자 무시).")
    w("")
    ratelimit_seen = False
    for st, rec, _, _ in results:
        if rec is None:
            continue
        names = [n for n, _ in rec["headers"]]
        w(f"- {st.id} 헤더 이름 전체({len(names)}): {', '.join(names) if names else '없음'}")
        hits = [(n, v) for n, v in rec["headers"] if LIMIT_HDR.search(n)]
        for n, v in hits:
            w(f"  - `{n}: {v}`")
            if re.search(r"ratelimit|rate-limit|retry-after|quota|throttl", n, re.I):
                ratelimit_seen = True
        if not hits:
            w("  - 한도 · 재시도 · 캐시 관련 헤더: 없음")
    w("")
    w(f"- 한도 수치 헤더(`*RateLimit*` · `Retry-After` · quota · throttle 이름): {'있음 — 위 값 참고' if ratelimit_seen else '전 응답에 없음'}")
    w("")
    w("## 4. 커밋 대상 저장 형태")
    w("")
    for st, rec, body, _ in results:
        if rec is None:
            continue
        gzlen = len(gzip.compress(body, compresslevel=9, mtime=0))
        w(f"- {st.id}: 원문 gz {gzlen} 바이트 → " + ("원문 그대로(`.body.gz`)" if gzlen <= GZ_LIMIT else "발췌(`.excerpt.gz`)"))
    for sid, rule in rules:
        w(f"- 발췌 규칙 {sid}: {rule}. 원문 크기 · SHA-256 은 `{sid}.meta.json`(`body_bytes` · `body_sha256`)에 있음.")
    w("")
    w("## 5. OpenDART 모양")
    w("")
    dart_shapes(by, ctx, w)
    w("")
    w("## 6. EDGAR 모양")
    w("")
    edgar_shapes(by, ctx, w)
    w("")
    w("## 7. 배당락일을 구조화 값으로 주는가(HANDOFF Q2)")
    w("")
    exdiv(by, w)
    w("")
    w("## 8. EDGAR frames(CY2025Q4I 시점 · CY2025 연간)")
    w("")
    frames_shapes(frames_input(by), w)
    w("")
    w("## 9. 회계감사인의 명칭 및 감사의견(accnutAdtorNmNdAdtOpinion)")
    w("")
    audit_shapes(by, w)
    w("")
    w(f"## 10. 전환사채권 발행결정(cvbdIsDecsn) {CB_BGN}~{CB_END}")
    w("")
    cb_shapes(by, w)
    w("")
    w("## 11. 감사의견 비적정 표기 표본(accnutAdtorNmNdAdtOpinion, design D10 73)")
    w("")
    audit_shapes(by, w, tuple((sid, title) for sid, title, _, _ in NONCLEAN_STEPS))
    return "\n".join(L) + "\n"


def cb_shapes(by, w):
    """CB 발행결정 표본: 행마다 원문 값 그대로(corp_cls · corp_code · corp_name 만 뺌) — 판단 문장 없음."""
    for sid, title in CB_STEPS:
        d, items = dart_head(by, sid, w, title)
        if d and d.get("status") == "013":
            w("- 데이터 없음(status 013 — 오류 아님, 다른 대상으로 다시 부르지 않음)")
        for it in items or []:
            w("  - " + json.dumps({k: v for k, v in it.items() if k not in ("corp_cls", "corp_code", "corp_name")}, ensure_ascii=False))
        w("")


def audit_shapes(by, w, steps=AUDIT_STEPS):
    """감사의견 표본: 행마다 원문 값 그대로(corp_cls · corp_code · corp_name 만 뺌), 의견 문자열 집합 — 판단 문장 없음."""
    seen = []
    for sid, title in steps:
        d, items = dart_head(by, sid, w, title)
        if d and d.get("status") == "013":
            w("- 데이터 없음(status 013 — 오류 아님, 다른 대상으로 다시 부르지 않음)")
        for it in items or []:
            w("  - " + json.dumps({k: v for k, v in it.items() if k not in ("corp_cls", "corp_code", "corp_name")}, ensure_ascii=False))
            if it.get("adt_opinion") not in seen:
                seen.append(it.get("adt_opinion"))
        w("")
    w(f"- 관측한 adt_opinion 원문 값(등장 순서, repr): {', '.join(repr(x) for x in seen) if seen else '이 표본에 없음'}")


def dart_items(by, sid):
    st, rec, body, _ = by[sid]
    if rec is None:
        return None, None
    d = jload(body)
    return d, (d.get("list") if isinstance(d, dict) and isinstance(d.get("list"), list) else None)


def dart_head(by, sid, w, title):
    st, rec, body, note = by[sid]
    w(f"### {sid} {title}")
    w("")
    if rec is None:
        w(f"- 이 표본에 없음({note})")
        return None, None
    d, items = dart_items(by, sid)
    if not isinstance(d, dict):
        w(f"- JSON 아님(본문 앞 8 바이트 hex {body[:8].hex()})")
        return None, None
    w(f"- 최상위 키: {', '.join(d.keys())}")
    w(f"- status/message: {d.get('status')} / {d.get('message')}")
    if items is not None:
        w(f"- list 길이: {len(items)}")
        w(f"- 항목 필드(등장 순서 합집합): {', '.join(fields_union(items))}")
    return d, items


def fn_rows(items):
    out = []
    for it in items:
        nm = re.sub(r"\s+", "", it.get("account_nm") or "")
        if it.get("account_id") in TARGET_IDS or nm in TARGET_NAMES:
            out.append(it)
    return out


# TTM 판단용 보고서 순서(사업 · 3분기 · 1분기 · 반기) — 응답에서 읽은 필드 · 값만 적고 해석은 쓰지 않음(해석은 B1 시험)
TTM_REPORTS = (("dart-03", "005930 11011"), ("dart-04", "005930 11014"), ("dart-09", "005930 11013"),
               ("dart-10", "005930 11012"), ("dart-05", "105560 11011"), ("dart-11", "105560 11013"), ("dart-12", "105560 11012"))
PERIOD_PREFIX = ("thstrm", "frmtrm", "bfefrmtrm")


def ttm_shapes(fs, w):
    w("### 보고서별 금액 필드 · 기간 이름(TTM 판단용)")
    w("")
    amt = {sid: [k for k in fields_union(fs[sid]) if k.endswith("_amount")] for sid, _ in TTM_REPORTS if sid in fs}
    for sid, label in TTM_REPORTS:
        if sid not in fs:
            w(f"- {sid}({label}): 이 표본에 없음")
            continue
        first = next((it for it in fs[sid] if it.get("sj_div") in ("IS", "CIS")), None)
        if first is None:
            w(f"- {sid}({label}): IS/CIS 행 없음")
            continue
        w(f"- {sid}({label}) 첫 {first.get('sj_div')} 행 기간 이름: "
          + json.dumps({k: v for k, v in first.items() if k.endswith("_nm") and k.startswith(PERIOD_PREFIX)}, ensure_ascii=False))
        w(f"  - 그 행의 금액 필드: {', '.join(k for k in first if k.endswith('_amount')) or '없음'}")
    cols = fields_union(amt.values())
    if cols:
        w("")
        w("| 보고서 | " + " | ".join(cols) + " |")
        w("|---|" + "---|" * len(cols))
        for sid, label in TTM_REPORTS:
            if sid in amt:
                w(f"| {sid}({label}) | " + " | ".join("있음" if c in amt[sid] else "없음" for c in cols) + " |")
    w("")
    w("- 삼성전자 영업이익 · 당기(분기)순이익 행(IS/CIS)의 `thstrm_amount` 와 `thstrm_add_amount` 관계(값 비교만):")
    for sid, label in TTM_REPORTS[:4]:
        if sid not in fs:
            w(f"  - {sid}({label}): 이 표본에 없음")
            continue
        rows = [it for it in fs[sid] if it.get("sj_div") in ("IS", "CIS")
                and it.get("account_id") in ("dart_OperatingIncomeLoss", "ifrs-full_ProfitLoss")]
        if not rows:
            w(f"  - {sid}({label}): 대상 행 없음")
        for it in rows:
            a, b = it.get("thstrm_amount"), it.get("thstrm_add_amount")
            rel = "thstrm_add_amount 없음" if "thstrm_add_amount" not in it else ("같음" if a == b else "다름")
            w(f"  - {sid}({label}) {it.get('sj_div')} `{it.get('account_id')}` 「{it.get('account_nm')}」 "
              f"thstrm_amount={a!r} thstrm_add_amount={b!r} → {rel}")
    w("")


def dart_shapes(by, ctx, w):
    st, rec, body, note = by["dart-01"]
    w("### dart-01 corpCode.xml")
    w("")
    if rec is None:
        w(f"- 이 표본에 없음({note})")
    elif body[:2] == b"PK":
        zf = zipfile.ZipFile(io.BytesIO(body))
        xml = zf.read(zf.namelist()[0])
        root = ET.fromstring(xml)
        lists = root.findall("list")
        w(f"- zip 멤버: {', '.join(f'{i.filename}({i.file_size} B)' for i in zf.infolist())}")
        w(f"- XML 루트 `<{root.tag}>`, `<list>` {len(lists)}개, stock_code 가 비지 않은 행 "
          f"{sum(1 for el in lists if (el.findtext('stock_code') or '').strip())}개")
        w(f"- `<list>` 자식 태그: {', '.join(c.tag for c in lists[0]) if lists else '없음'}")
        for sc in ("005930", "105560"):
            rows = [{c.tag: c.text for c in el} for el in lists if (el.findtext("stock_code") or "").strip() == sc]
            w(f"- stock_code {sc} 행 {len(rows)}개: " + ("; ".join(json.dumps(r, ensure_ascii=False) for r in rows) or "이 표본에 없음"))
    else:
        w(f"- zip 아님 — status {rec['dart_status']} / {rec['dart_message']}")
    w(f"- 이후 요청에 쓴 corp_code: {json.dumps(ctx.get('corp', {}), ensure_ascii=False) or '없음'}")
    w("")

    d, items = dart_head(by, "dart-02", w, "company.json(KB금융)")
    if d:
        for k in ("corp_name", "stock_code", "corp_cls", "induty_code"):
            v = d.get(k)
            w(f"- {k}: {v!r}" + (f"(자릿수 {len(v)})" if k == "induty_code" and isinstance(v, str) else ""))
        w("- 삼성전자 company.json 은 이번 표본에 없음(요청 목록 밖)")
    w("")

    fs = {}
    for sid, title in (("dart-03", "fnlttSinglAcntAll 삼성전자 2025 사업보고서(11011) CFS"),
                       ("dart-04", "fnlttSinglAcntAll 삼성전자 2026 3분기보고서(11014) CFS"),
                       ("dart-05", "fnlttSinglAcntAll KB금융 2025 사업보고서(11011) CFS"),
                       ("dart-09", "fnlttSinglAcntAll 삼성전자 2026 1분기보고서(11013) CFS"),
                       ("dart-10", "fnlttSinglAcntAll 삼성전자 2026 반기보고서(11012) CFS"),
                       ("dart-11", "fnlttSinglAcntAll KB금융 2026 1분기보고서(11013) CFS"),
                       ("dart-12", "fnlttSinglAcntAll KB금융 2026 반기보고서(11012) CFS")):
        d, items = dart_head(by, sid, w, title)
        if d and d.get("status") == "013":
            w("- 데이터 없음(status 013 — 오류 아님, 재시도하지 않음)")
        if not items:
            w("")
            continue
        fs[sid] = items
        sj = collections.Counter((it.get("sj_div"), it.get("sj_nm")) for it in items)
        w("- sj_div(sj_nm) 별 행 수: " + ", ".join(f"{a}({b}) {n}" for (a, b), n in sj.items()))
        w("- 대상 계정 행(account_id 가 대상 id 이거나 account_nm 이 대상 이름) — 금액 필드는 `*_amount` · `*_nm` · `*_dt` · currency:")
        for it in fn_rows(items):
            amt = {k: v for k, v in it.items() if k.endswith(("_amount", "_nm", "_dt")) and k not in ("account_nm", "sj_nm", "corp_nm")}
            amt["currency"] = it.get("currency")
            # SCE 는 같은 account_id 가 자본 구성요소마다 반복됨 — account_detail 로 구분됨을 보이려고 함께 적음
            w(f"  - {it.get('sj_div')} `{it.get('account_id')}` 「{it.get('account_nm')}」 detail={it.get('account_detail')!r} "
              f"{json.dumps(amt, ensure_ascii=False)}")
        found = {it.get("account_id") for it in items}
        miss = [f"{v}({k})" for k, v in TARGET_IDS.items() if k not in found]
        w(f"- 대상 account_id 중 이 응답에 없는 것: {', '.join(miss) if miss else '없음'}")
        if sid == "dart-05":
            cur = [it for it in items if "유동" in (it.get("account_nm") or "") or "Current" in (it.get("account_id") or "")]
            w(f"- KB금융 유동/Current 가 이름에 든 행: {len(cur)}개")
            for it in cur:
                w(f"  - {it.get('sj_div')} `{it.get('account_id')}` 「{it.get('account_nm')}」")
            bs = [it for it in items if it.get("sj_div") == "BS"]
            w(f"- KB금융 재무상태표(BS) 행 {len(bs)}개의 account_id · account_nm(순서대로):")
            for it in bs:
                w(f"  - `{it.get('account_id')}` 「{it.get('account_nm')}」")
        w("")
    if "dart-03" in fs and "dart-04" in fs:
        a, q = fields_union(fs["dart-03"]), fields_union(fs["dart-04"])
        w("### 사업보고서 vs 3분기보고서 필드 차이")
        w("")
        w(f"- 사업보고서에만: {', '.join(k for k in a if k not in q) or '없음'}")
        w(f"- 3분기보고서에만: {', '.join(k for k in q if k not in a) or '없음'}")
        for sid in ("dart-03", "dart-04"):
            r = fs[sid][0]
            w(f"- {sid} 첫 행의 기간 이름 필드: " + json.dumps({k: v for k, v in r.items() if k.endswith("_nm") and k.startswith(("thstrm", "frmtrm", "bfefrmtrm"))}, ensure_ascii=False))
        w("")
    ttm_shapes(fs, w)

    d, items = dart_head(by, "dart-06", w, "alotMatter.json(배당에 관한 사항) 삼성전자 2025 11011")
    if items:
        for it in items:
            w(f"  - " + json.dumps({k: v for k, v in it.items() if k not in ("rcept_no", "corp_cls", "corp_code", "corp_name")}, ensure_ascii=False))
        keys = fields_union(items) + [it.get("se") or "" for it in items]
        for word in ("배당락", "기준일", "주당"):
            hit = [k for k in keys if word in k]
            w(f"- 필드 이름 · se 값에 「{word}」: {', '.join(dict.fromkeys(hit)) if hit else '이 표본에 없음'}")
    w("")

    d, items = dart_head(by, "dart-07", w, "stockTotqySttus.json(주식의 총수) 삼성전자 2025 11011")
    if items:
        for it in items:
            w(f"  - " + json.dumps({k: v for k, v in it.items() if k not in ("rcept_no", "corp_cls", "corp_code", "corp_name")}, ensure_ascii=False))
    w("")

    d, items = dart_head(by, "dart-08", w, f"list.json(공시 검색) pblntf_ty=B {LIST_BGN}~{LIST_END}")
    if d:
        for k in ("page_no", "page_count", "total_count", "total_page"):
            w(f"- {k}: {d.get(k)!r}")
    if items:
        cb = [it for it in items if "전환사채" in (it.get("report_nm") or "")]
        w(f"- report_nm 에 「전환사채」가 든 행: {len(cb)}개")
        for it in cb:
            w(f"  - " + json.dumps({k: it.get(k) for k in ("corp_cls", "corp_name", "stock_code", "report_nm", "rcept_no", "rcept_dt", "rm")}, ensure_ascii=False))
        w("- report_nm 별 행 수(이 쪽 100행):")
        for nm, n in sorted(collections.Counter(it.get("report_nm") for it in items).items(), key=lambda x: (-x[1], x[0] or "")):
            w(f"  - {n} × {nm!r}")
        w(f"- corp_cls 값별 행 수: {dict(collections.Counter(it.get('corp_cls') for it in items))}")


def sub_row(r, i):
    return {k: (v[i] if isinstance(v, list) and i < len(v) else v) for k, v in r.items()}


def edgar_sub(by, sid, w, title):
    st, rec, body, note = by[sid]
    w(f"### {sid} {title}")
    w("")
    if rec is None:
        w(f"- 이 표본에 없음({note})")
        return
    d = jload(body)
    if not isinstance(d, dict):
        w(f"- JSON 아님(HTTP {rec['http_status']})")
        return
    w(f"- 최상위 키: {', '.join(d.keys())}")
    w(f"- cik: {d.get('cik')!r} · name: {d.get('name')!r} · sic: {d.get('sic')!r} · sicDescription: {d.get('sicDescription')!r}")
    f = d.get("filings", {})
    w(f"- filings 키: {', '.join(f.keys())}")
    r = f.get("recent", {})
    w(f"- filings.recent 키: {', '.join(r.keys())}")
    w(f"- filings.recent 배열 길이: {sorted({len(v) for v in r.values() if isinstance(v, list)})}")
    w(f"- filings.files: {json.dumps(f.get('files'), ensure_ascii=False)}")
    forms = collections.Counter(r.get("form", []))
    w(f"- recent 의 form 별 행 수(상위 15): {', '.join(f'{k} {n}' for k, n in forms.most_common(15))}")
    for form in ("4", "8-K", "10-Q", "10-K"):
        idx = [i for i, x in enumerate(r.get("form", [])) if x == form]
        if idx:
            w(f"- 첫 {form} 행: {json.dumps(sub_row(r, idx[0]), ensure_ascii=False)}")
        else:
            w(f"- {form} 행: 이 표본에 없음")
    items8k = collections.Counter(r["items"][i] for i, x in enumerate(r.get("form", [])) if x == "8-K") if "items" in r else {}
    w(f"- 8-K items 값별 행 수: {json.dumps(dict(items8k), ensure_ascii=False)}")
    w(f"- 8-K 중 items 에 2.02 포함: {sum(n for k, n in items8k.items() if '2.02' in (k or ''))}행")
    w(f"- primaryDocument 의 xsl 접두 예(Form 4): {[r['primaryDocument'][i] for i, x in enumerate(r.get('form', [])) if x == '4'][:3]}")


def edgar_form4(by, sid, w, title):
    st, rec, body, note = by[sid]
    w(f"### {sid} {title}")
    w("")
    if rec is None:
        w(f"- 이 표본에 없음({note})")
        return
    w(f"- 경로: `{rec['path']}` · HTTP {rec['http_status']} · Content-Type: "
      f"{next((v for n, v in rec['headers'] if n.lower() == 'content-type'), '없음')}")
    try:
        root = ET.fromstring(body)
    except ET.ParseError:
        w(f"- XML 파싱 실패(본문 앞 16 바이트 {body[:16]!r})")
        return
    paths = {}

    def walk(el, p):
        q = f"{p}/{el.tag}"
        if q not in paths:
            paths[q] = (el.text or "").strip()
        for c in el:
            walk(c, q)
    walk(root, "")
    w(f"- 루트 `<{root.tag}>`, 서로 다른 요소 경로 {len(paths)}개")
    for want in ("transactionCode", "isDirector", "isOfficer", "isTenPercentOwner", "officerTitle", "transactionDate",
                 "transactionShares", "transactionPricePerShare", "transactionAcquiredDisposedCode", "periodOfReport", "aff10b5One"):
        hit = [(p, v) for p, v in paths.items() if p.split("/")[-1] == want or f"/{want}/" in p + "/"]
        hit = [(p, v) for p, v in hit if p.split("/")[-1] in (want, "value")]
        w(f"- {want}: " + ("; ".join(f"`{p}` = {v!r}" for p, v in hit) if hit else "이 표본에 없음"))
    codes = [el.text for el in root.iter("transactionCode")]
    w(f"- transactionCode 값 전부(문서 순서): {codes}")
    w("- 요소 경로 전체(첫 값):")
    for p, v in paths.items():
        w(f"  - `{p}`" + (f" = {v!r}" if v else ""))


CONCEPTS = ["EarningsPerShareBasic", "EarningsPerShareDiluted", "StockholdersEquity", "Liabilities",
            "LiabilitiesAndStockholdersEquity", "CommonStockDividendsPerShareDeclared",
            "CommonStockDividendsPerShareCashPaid", "PaymentsOfDividends", "PaymentsOfDividendsCommonStock",
            "DividendsCommonStock", "DividendsCommonStockCash"]


def edgar_shapes(by, ctx, w):
    st, rec, body, note = by["edgar-01"]
    w("### edgar-01 company_tickers.json")
    w("")
    if rec is None:
        w(f"- 이 표본에 없음({note})")
    else:
        d = jload(body)
        if isinstance(d, dict):
            first = next(iter(d.items()))
            w(f"- 최상위: 객체, 키 {len(d)}개(첫 키 {first[0]!r}), 값 필드: {', '.join(first[1].keys())}")
            w(f"- 첫 항목: {json.dumps(first[1], ensure_ascii=False)}")
            for t in GIVEN_CIK:
                hit = [v for v in d.values() if v.get("ticker") == t]
                w(f"- {t}: {json.dumps(hit, ensure_ascii=False)} · 지시 값 {GIVEN_CIK[t]} 과 "
                  + ("같음" if hit and int(hit[0]["cik_str"]) == GIVEN_CIK[t] else "다름 또는 없음"))
            w(f"- cik_str 타입: {type(first[1].get('cik_str')).__name__}")
        else:
            w(f"- JSON 객체 아님(HTTP {rec['http_status']})")
    w(f"- 이후 요청에 쓴 CIK: {json.dumps(ctx.get('cik', {}))}(없으면 지시 값)")
    w("")
    edgar_sub(by, "edgar-02", w, "submissions Apple")
    w("")
    st, rec, body, note = by["edgar-03"]
    w("### edgar-03 companyfacts Apple")
    w("")
    if rec is None:
        w(f"- 이 표본에 없음({note})")
    else:
        d = jload(body)
        if isinstance(d, dict):
            w(f"- 최상위 키: {', '.join(d.keys())}")
            facts = d.get("facts", {})
            w(f"- taxonomy(개념 수): {', '.join(f'{k}({len(v)})' for k, v in facts.items())}")
            gaap = facts.get("us-gaap", {})
            for c in CONCEPTS:
                if c not in gaap:
                    w(f"- us-gaap:{c}: 이 표본에 없음")
                    continue
                cv = gaap[c]
                units = cv.get("units", {})
                w(f"- us-gaap:{c} — label {cv.get('label')!r}, units: " + ", ".join(f"{u}({len(v)}건)" for u, v in units.items()))
                for u, arr in units.items():
                    keys = fields_union(arr)
                    last = max(arr, key=lambda x: (x.get("filed", ""), x.get("end", "")))
                    w(f"  - {u} 항목 필드: {', '.join(keys)}")
                    w(f"  - {u} 가장 늦게 filed 된 항목: {json.dumps(last, ensure_ascii=False)}")
            divs = sorted(k for k in gaap if "ividend" in k)
            w(f"- us-gaap 개념 중 이름에 Dividend: {', '.join(divs) if divs else '이 표본에 없음'}")
            dei = facts.get("dei", {})
            w(f"- dei 개념: {', '.join(dei.keys()) if dei else '이 표본에 없음'}")
        else:
            w(f"- JSON 객체 아님(HTTP {rec['http_status']})")
    w("")
    edgar_form4(by, "edgar-04", w, "Form 4 XML Apple")
    w("")
    edgar_sub(by, "edgar-05", w, "submissions JPMorgan")
    w("")
    edgar_form4(by, "edgar-06", w, "Form 4 XML JPMorgan")
    w("")
    w(f"- Form 4 선택(submissions 에서 form == '4' 인 첫 행, xsl 접두 제거): {json.dumps(ctx.get('form4', {}), ensure_ascii=False)}")


def exdiv(by, w):
    pat = re.compile(r"ex.?div|record.?date|배당락|기준일", re.I)
    st, rec, body, _ = by["dart-06"]
    d, items = dart_items(by, "dart-06") if rec else (None, None)
    if items is None:
        w("- OpenDART alotMatter: 이 표본에 없음")
    else:
        hit = [k for k in fields_union(items) + [it.get("se") or "" for it in items] if pat.search(k)]
        w(f"- OpenDART alotMatter 필드 · se 값 중 배당락/기준일 패턴: {', '.join(dict.fromkeys(hit)) if hit else '없음(이 표본)'}")
    st, rec, body, _ = by["edgar-03"]
    d = jload(body) if rec else None
    if isinstance(d, dict):
        names = [f"{t}:{k}" for t, v in d.get("facts", {}).items() for k in v if pat.search(k)]
        w(f"- EDGAR companyfacts 개념 이름 중 ExDividend/RecordDate 패턴: {', '.join(names) if names else '없음(이 표본)'}")
    else:
        w("- EDGAR companyfacts: 이 표본에 없음")
    for sid in ("edgar-02", "edgar-05"):
        st, rec, body, _ = by[sid]
        d = jload(body) if rec else None
        if isinstance(d, dict):
            r = d.get("filings", {}).get("recent", {})
            w(f"- EDGAR {sid} submissions 키 중 배당 관련 패턴: {', '.join(k for k in list(d) + list(r) if pat.search(k)) or '없음(이 표본)'}")
    w("- 판정은 위 패턴 매치 결과만 근거로 함 — 「현금·현물배당결정」 공시 본문 · 8-K Item 8.01 본문은 이번 14회에 없음(미측정).")


def frames_view(d):
    """frames 응답 → §8 이 쓰는 값만 담은 모양(= 발췌 본문). frames 모양이 아니면 None."""
    if not isinstance(d, dict) or not isinstance(d.get("data"), list):
        return None
    rows = [r for r in d["data"] if isinstance(r, dict)]
    return {"top_keys": list(d), "top": {k: v for k, v in d.items() if k != "data"}, "data_len": len(d["data"]),
            "data_fields": fields_union(rows), "rows": [{k: r.get(k) for k in ("cik", "end", "val")} for r in rows]}


def frames_input(by):
    """단계별 (종류, 값): ok(view) · 404 · absent(사유) · bad(HTTP). 원문이든 발췌든 같은 view 로 모임."""
    out = {}
    for sid, *_ in FRAMES:
        st, rec, body, note = by[sid]
        if rec is None:
            out[sid] = ("absent", note)
        elif rec["http_status"] == 404:
            out[sid] = ("404", None)
        else:
            v = frames_view(jload(body))
            out[sid] = ("bad", rec["http_status"]) if v is None else ("ok", v)
    return out


def _num(v):
    return v if isinstance(v, (int, float)) and not isinstance(v, bool) else None


def _ratio(a, b):
    """정수 두 수 + 표시용 백분율 소수 한 자리(정수 반올림)."""
    if not b:
        return f"{a}/{b}"
    q = (a * 2000 + b) // (2 * b)
    return f"{a}/{b} ({q // 10}.{q % 10}%)"


def frames_shapes(inp, w):
    """응답에서 읽은 값 · 집합 크기만 적음(판단 문장 없음)."""
    def state(sid):
        kind, x = inp[sid]
        return {"absent": f"이 표본에 없음({x})", "404": "사실 없음(404)", "bad": f"frames 모양 아님(HTTP {x})"}.get(kind)
    ciks, rows = {}, {}
    for sid, c, u, p in FRAMES:
        w(f"### {sid} {c} / {u} / {p}")
        w("")
        if state(sid):
            w(f"- {state(sid)}")
            w("")
            continue
        v = inp[sid][1]
        w(f"- 최상위 키: {', '.join(v['top_keys'])}")
        for k in ("taxonomy", "tag", "ccp", "uom", "pts"):
            w(f"- {k}: " + (json.dumps(v["top"][k], ensure_ascii=False) if k in v["top"] else "이 표본에 없음"))
        rows[sid] = v["rows"]
        ciks[sid] = {r["cik"] for r in v["rows"]}
        w(f"- data 길이: {v['data_len']} · 서로 다른 cik: {len(ciks[sid])} · val 이 수가 아닌 행: "
          f"{sum(_num(r['val']) is None for r in v['rows'])}")
        w(f"- data 행 필드(등장 순서 합집합): {', '.join(v['data_fields']) or '없음'}")
        w("")

    def miss(*sids):
        return "; ".join(f"{s} {state(s)}" for s in sids if s not in ciks)

    def pos(sid, test):
        return {r["cik"] for r in rows[sid] if _num(r["val"]) is not None and test(r["val"])}
    w("### 분모 대비(분모 = edgar-07 Assets 의 cik 집합)")
    w("")
    if miss("edgar-07"):
        w(f"- 분모 없음 — {miss('edgar-07')}")
    else:
        den = ciks["edgar-07"]
        n = len(den)
        w(f"- 분모: {n}개 회사")
        for sid, c, _, _ in FRAMES[1:]:
            w(f"- {c}: " + (miss(sid) or f"낸 회사 {len(ciks[sid])} · 분모 안 {_ratio(len(ciks[sid] & den), n)}"))
        m = miss("edgar-08", "edgar-09")
        if m:
            w(f"- 자본총계 네 칸: {m}")
        else:
            se, nci = ciks["edgar-08"] & den, ciks["edgar-09"] & den
            w(f"- 자본총계(분모 기준): StockholdersEquity 만 {_ratio(len(se - nci), n)} · 비지배 포함 개념만 "
              f"{_ratio(len(nci - se), n)} · 둘 다 {_ratio(len(se & nci), n)} · 둘 다 없음 {_ratio(len(den - se - nci), n)}")
        m = miss("edgar-10", "edgar-11")
        if m:
            w(f"- 유동자산 · 유동부채 칸: {m}")
        else:
            ac, lc = ciks["edgar-10"] & den, ciks["edgar-11"] & den
            w(f"- 유동자산 · 유동부채(분모 기준): 둘 다 {_ratio(len(ac & lc), n)} · 한쪽만 {_ratio(len(ac ^ lc), n)}"
              f"(AssetsCurrent 만 {len(ac - lc)} · LiabilitiesCurrent 만 {len(lc - ac)}) · 둘 다 없음 {_ratio(len(den - ac - lc), n)}")
    w("")
    w("### 재고 · 배당 · 자본총계 0 이하")
    w("")
    m = miss("edgar-10", "edgar-12")
    w("- 재고: " + (m or f"AssetsCurrent 를 낸 회사 중 InventoryNet 을 낸 수 "
                        f"{_ratio(len(ciks['edgar-10'] & ciks['edgar-12']), len(ciks['edgar-10']))}"))
    m = miss("edgar-13", "edgar-14", "edgar-15")
    if m:
        w(f"- 배당 칸: {m}")
    else:
        paid, decl, cash = pos("edgar-15", lambda x: x > 0), ciks["edgar-13"], ciks["edgar-14"]
        w(f"- PaymentsOfDividends val > 0 인 회사: {len(paid)}")
        w(f"  - 그중 CommonStockDividendsPerShareDeclared 있음: {_ratio(len(paid & decl), len(paid))}")
        w(f"  - 그중 CommonStockDividendsPerShareCashPaid 만 있음: {_ratio(len((paid & cash) - decl), len(paid))}")
        w(f"  - 그중 주당 배당 개념(Declared · CashPaid) 둘 다 없음: {_ratio(len(paid - decl - cash), len(paid))}")
        w(f"- CommonStockDividendsPerShareDeclared val == 0 인 회사: {len(pos('edgar-13', lambda x: x == 0))}")
    m = miss("edgar-08")
    if m:
        w(f"- StockholdersEquity val ≤ 0: {m}")
    else:
        le0 = pos("edgar-08", lambda x: x <= 0)
        w(f"- StockholdersEquity val ≤ 0 인 회사: {len(le0)}"
          + ("" if miss("edgar-07") else f" · 그중 분모 안 {len(le0 & ciks['edgar-07'])}"))


# ---------------------------------------------------------------- 비밀 검사
def views(path):
    raw = path.read_bytes()
    out = [raw]
    if path.name.endswith(".gz"):
        try:
            out.append(gzip.decompress(raw))
        except OSError:
            pass
    for b in list(out):
        if b[:2] == b"PK":
            try:
                zf = zipfile.ZipFile(io.BytesIO(b))
                out += [zf.read(n) for n in zf.namelist()]
            except zipfile.BadZipFile:
                pass
    return out


def self_check(secrets, extra=(), include_self=True):
    def variants(x):
        return {x, urllib.parse.quote(x, safe=""), urllib.parse.quote_plus(x)}
    # 40자 값과 53자 줄 전체(첫 호출이 보낸 것)를 따로 셈 — 값만 찾으면 줄 전체의 흔적을 못 봄
    needles = {"opendart_key": variants(secrets["key"]), "opendart_key_line": variants(secrets["key_line"]),
               "edgar_contact": variants(secrets["contact"])}
    files = [p for d in (OUT, CACHE) if d.exists() for p in sorted(d.rglob("*")) if p.is_file()]
    files += [p for p in [SUMMARY, *([Path(__file__).resolve()] if include_self else []), *map(Path, extra)] if p.exists()]
    total = collections.Counter()
    for p in files:
        for v in views(p):
            for name, ns in needles.items():
                n = sum(v.count(x.encode()) for x in ns)
                if n:
                    total[name] += n
                    print(f"[self-check] 발견: {name} {n}건 in {p}")
    print(f"[self-check] 검사 파일 {len(files)}개 · " + " · ".join(f"{k} {total[k]}건" for k in needles))
    return total  # 비었으면 깨끗함


# ---------------------------------------------------------------- 자체 시험(네트워크 0)
def self_test():
    global CACHE, OUT, SUMMARY
    saved = (CACHE, OUT, SUMMARY)
    ok = []

    def check(name, cond):
        ok.append(cond)
        print(f"[self-test] {'PASS' if cond else 'FAIL'} {name}")

    with tempfile.TemporaryDirectory() as td:
        t = Path(td)
        CACHE, OUT, SUMMARY = t / "cache", t / "out", t / "summary.txt"
        fc = "Fake Tester fake.tester@example.invalid"

        # 1) 비밀 파일 규칙
        def sec(content, mode, ascii_only=True):
            p = t / "s"
            p.write_bytes(content)
            os.chmod(p, mode)
            try:
                read_secret(p, ascii_only)
                return True
            except SystemExit:
                return False
        check("600 · 한 줄 · 끝 개행 허용", sec(b"abc\n", 0o600))
        check("끝 개행 없음 허용", sec(b"abc", 0o600))
        check("644 거부", not sec(b"abc\n", 0o644))
        check("두 줄 거부", not sec(b"a\nb\n", 0o600))
        check("빈 파일 거부", not sec(b"\n", 0o600))
        check("CR 거부", not sec(b"a\r\n", 0o600))
        check("비 ASCII 연락처 거부", not sec("김 a@b.c\n".encode(), 0o600))

        # 2) 가짜 sender — 호출 기록
        calls = []

        def fake(status=200, body=b'{"status":"000","message":"OK","list":[]}', exc=None, hdrs=()):
            def s(url, headers):
                calls.append(url)
                if exc:
                    raise exc(url)
                return status, list(hdrs), body
            return s

        def boom(url, headers):
            raise AssertionError("호출되면 안 됨")

        # 1b) 키 줄 모양 — (a)(b) 통과, 나머지 거절(사유에 내용 없음)
        fv = "A1b2C3d4E5f6G7h8I9j0K1l2M3n4O5p6Q7r8S9t0"
        fl = "SOME_NAME_X=" + fv  # 53자 줄(첫 호출이 통째로 보낸 모양)
        check("(a) 40자 영숫자 통과", parse_key(fv) == fv)
        check("(b) 이름=40자 → 값만", parse_key(fl) == fv)

        def rejected(line):
            try:
                parse_key(line)
                return False
            except SystemExit as e:
                return fv[:8] not in str(e) and "SOME" not in str(e) and "길이" in str(e)
        check("39자 거절", rejected(fv[:39]))
        check("41자 거절", rejected(fv + "Z"))
        check("= 둘 거절", rejected("A=B=" + fv))
        check("따옴표 거절", rejected('SOME_NAME_X="' + fv + '"'))
        check("공백 거절", rejected("SOME_NAME_X = " + fv))
        check("이름이 숫자로 시작 거절", rejected("1SOME=" + fv))
        check("값에 기호 거절", rejected("SOME=" + fv[:39] + "-"))
        sec_ = {"key": fv, "key_line": fl, "contact": fc}

        # 3) DART 020 → OpenDART 만 멈춤, EDGAR 는 계속, 키는 기록에 없음
        calls.clear()
        res, ctx, halted, _ = run("live", send=fake(body=b'{"status":"020","message":"limit"}'), sleep=lambda s: None, secrets=sec_)
        dcalls = [c for c in calls if "opendart" in c]
        check("020 뒤 OpenDART 만 멈춤", "020" in halted.get("opendart", "") and "edgar" not in halted)
        check("020 뒤 OpenDART 추가 호출 0(총 1회)", len(dcalls) == 1)
        check("OpenDART 멈춤이 EDGAR 를 막지 않음", group_count(load_attempts(), "edgar") >= 3)
        check("누계 파일 opendart 1", group_count(load_attempts(), "opendart") == 1)
        check("실제 URL 에는 40자 값이 있었음(대조군)", fv in dcalls[0] and fl not in dcalls[0])
        check("저장 기록에 키 없음", fv not in (raw_dir() / "dart-01.meta.json").read_text())
        check("보존 단계는 보내지 않음", not any(r for st, r, _, _ in res if st.preserved))

        # 4) 캐시: 다시 돌려도 이미 받은 것은 안 보냄, 멈춤도 유지
        n0 = sum(load_attempts().values())
        res, ctx, halted, _ = run("live", send=boom, sleep=lambda s: None, secrets=sec_)
        check("재실행 — 캐시 재사용 · OpenDART 멈춤 유지", "opendart" in halted)
        check("재실행 뒤 누계 그대로(호출 0)", sum(load_attempts().values()) == n0)

        # 4b) 보존 기록의 status 100 은 멈춤 판정에 안 들어감
        for q in raw_dir().glob("*"):
            q.unlink()
        attempts_path().write_text("{}")
        save_record({"id": "dart-00-invalid-key", "group": "opendart", "http_status": 200, "error_kind": None,
                     "dart_status": "100", "dart_message": "x"}, b"<result><status>100</status></result>")
        calls.clear()
        res, ctx, halted, _ = run("live", send=fake(body=b'{"status":"013","message":"none"}'), sleep=lambda s: None, secrets=sec_)
        check("보존 status 100 은 멈춤 아님", "opendart" not in halted and any("opendart" in c for c in calls))

        # 5) 상한: 누계가 상한이면 보내기 전에 거부
        for q in raw_dir().glob("*"):
            q.unlink()
        check("OpenDART 상한 23(9 + 1분기 · 반기 4 + 감사의견 3 + CB 발행결정 2 + 감사의견 비적정 표기 5)", CAPS["opendart"] == 23)
        check("EDGAR 상한 15(6 + frames 9)", CAPS["edgar"] == 15)
        attempts_path().write_text(json.dumps({"opendart.fss.or.kr": 23, "data.sec.gov": 12, "www.sec.gov": 3}))
        res, ctx, halted, _ = run("live", send=boom, sleep=lambda s: None, secrets=sec_)
        check("상한 도달(OpenDART 누계 23 · EDGAR 누계 15) — 전 단계 거부, 호출 0",
              all("상한" in n for st, r, _, n in res if r is None and not st.preserved) and not halted
              and sum(load_attempts().values()) == 38)
        attempts_path().write_text(json.dumps({"opendart.fss.or.kr": 23, "data.sec.gov": 11, "www.sec.gov": 3}))
        calls.clear()
        res, ctx, halted, _ = run("live", send=fake(body=b"{}"), sleep=lambda s: None, secrets=sec_)
        check("EDGAR 누계 14 → EDGAR 1회만 더 보냄(상한 15)", len(calls) == 1 and "sec.gov" in calls[0]
              and group_count(load_attempts(), "edgar") == 15)
        for q in raw_dir().glob("*"):
            q.unlink()
        attempts_path().write_text(json.dumps({"opendart.fss.or.kr": 22}))
        calls.clear()
        res, ctx, halted, _ = run("live", send=fake(body=b'{"status":"013","message":"none"}'), sleep=lambda s: None, secrets=sec_)
        check("누계 22 → OpenDART 1회만 더 보냄(상한 23)", len([c for c in calls if "opendart" in c]) == 1
              and group_count(load_attempts(), "opendart") == 23)

        # 6) 예외 문구에 URL(키) 이 있어도 기록에는 종류만, 연결 결함은 그 그룹만 멈춤
        for q in raw_dir().glob("*"):
            q.unlink()
        attempts_path().write_text("{}")
        calls.clear()
        res, ctx, halted, _ = run("live", send=fake(exc=lambda u: urllib.error.URLError(OSError(u))), sleep=lambda s: None, secrets=sec_)
        meta = (raw_dir() / "dart-01.meta.json").read_text()
        check("URLError 기록에 키 없음 · 종류만", fv not in meta and "URLError/OSError" in meta)
        check("연결 결함 → 그룹마다 1회 뒤 멈춤(총 2회)", set(halted) == {"opendart", "edgar"} and len(calls) == 2)

        # 7) EDGAR 헤더: Set-Cookie 값 제거, 연락처는 헤더로만, EDGAR 멈춤이 OpenDART 를 막지 않음
        for q in raw_dir().glob("*"):
            q.unlink()
        attempts_path().write_text("{}")
        sent_headers = []

        def edgar_fake(url, headers):
            sent_headers.append(dict(headers))
            if "opendart" in url:
                return 200, [], b'{"status":"013","message":"none"}'
            return 403, [("Set-Cookie", "ak_bmsc=SECRETVALUE; Path=/")], b"denied"
        res, ctx, halted, _ = run("live", send=edgar_fake, sleep=lambda s: None, secrets=sec_)
        check("013 은 계속, 403 에서 EDGAR 만 멈춤", "403" in halted.get("edgar", "") and "opendart" not in halted)
        check("EDGAR User-Agent 로 연락처 전송", any(h.get("User-Agent") == fc for h in sent_headers))
        e1 = (raw_dir() / "edgar-01.meta.json").read_text()
        check("Set-Cookie 값 없음 · 연락처 없음", "SECRETVALUE" not in e1 and fc not in e1 and "ak_bmsc" in e1)
        check("403 뒤 EDGAR 추가 호출 0", group_count(load_attempts(), "edgar") == 1)

        # 8) self-check 가 gz 안 · zip-in-gz 안의 비밀, 그리고 값 · 줄 전체를 따로 찾음
        OUT.mkdir(parents=True, exist_ok=True)
        zb = io.BytesIO()
        with zipfile.ZipFile(zb, "w", zipfile.ZIP_DEFLATED) as z:
            z.writestr("x.xml", f"<a>{fv}</a>")
        (OUT / "z.body.gz").write_bytes(gzip.compress(zb.getvalue(), mtime=0))
        check("self-check: zip-in-gz 의 키 값 발견", self_check(sec_, include_self=False)["opendart_key"] > 0)
        (OUT / "z.body.gz").unlink()
        (OUT / "l.txt").write_text(urllib.parse.quote(fl, safe=""))
        check("self-check: URL 인코딩된 줄 전체를 줄 항목으로 셈", self_check(sec_, include_self=False)["opendart_key_line"] > 0)
        (OUT / "l.txt").unlink()
        (OUT / "q.txt").write_text(urllib.parse.quote(fc, safe=""))
        check("self-check: URL 인코딩된 연락처 발견", self_check(sec_, include_self=False)["edgar_contact"] > 0)
        (OUT / "q.txt").unlink()
        check("self-check: 깨끗하면 통과", not self_check(sec_, include_self=False))

        # 9) 리다이렉트를 따라가지 않음
        check("리다이렉트 핸들러가 None 반환", _NoRedirect().redirect_request(None, None, 302, "", {}, "x") is None)

        # 10) dart-09~12: dart-01 의 corp_code 로 1분기(11013) · 반기(11012)를 요청, corp_code 가 없으면 건너뜀(호출 0)
        for q in raw_dir().glob("*"):
            q.unlink()
        attempts_path().write_text("{}")
        zb2 = io.BytesIO()
        with zipfile.ZipFile(zb2, "w") as z:
            z.writestr("CORPCODE.xml", "<result><list><corp_code>00126380</corp_code><stock_code>005930</stock_code></list>"
                       "<list><corp_code>00688996</corp_code><stock_code>105560</stock_code></list>"
                       "<list><corp_code>00153861</corp_code><stock_code>009410</stock_code></list>"
                       "<list><corp_code>00398701</corp_code><stock_code>066970</stock_code></list>"
                       "<list><corp_code>00138242</corp_code><stock_code>003620</stock_code></list>"
                       "<list><corp_code>00154426</corp_code><stock_code>003560</stock_code></list>"
                       "<list><corp_code>00453488</corp_code><stock_code>145210</stock_code></list></result>")

        def corp_fake(url, headers):
            calls.append(url)
            if "corpCode" in url:
                return 200, [], zb2.getvalue()
            return 200, [], b'{"status":"013","message":"none"}'
        calls.clear()
        res, ctx, halted, _ = run("live", send=corp_fake, sleep=lambda s: None, secrets=sec_)
        qs = [dict(urllib.parse.parse_qsl(urllib.parse.urlsplit(c).query)) for c in calls if "fnlttSinglAcntAll" in c]
        qh = [q for q in qs if q.get("reprt_code") in ("11013", "11012")]
        check("dart-09~12: dart-01 corp_code 로 1분기 · 반기 4회(2026 · CFS)",
              sorted((q["corp_code"], q["reprt_code"]) for q in qh)
              == sorted([("00126380", "11013"), ("00126380", "11012"), ("00688996", "11013"), ("00688996", "11012")])
              and all(q["bsns_year"] == "2026" and q["fs_div"] == "CFS" for q in qh))
        check("013 은 멈춤 아님 · OpenDART 누계 21(dart-01~21) ≤ 상한",
              "opendart" not in halted and group_count(load_attempts(), "opendart") == 21)
        # dart-16~17: CB 발행결정 경로 · 인자 셋(corp_code · bgn_de · end_de) · corp_code 는 dart-01 응답에서 유도
        qc = [(urllib.parse.urlsplit(c).path, dict(urllib.parse.parse_qsl(urllib.parse.urlsplit(c).query)))
              for c in calls if CB_EP in c]
        check("dart-16~17: CB 발행결정 2회 — 엘앤에프 · 삼성(순서대로) · 같은 12개월 구간",
              [(q["corp_code"], q["bgn_de"], q["end_de"]) for _, q in qc]
              == [("00398701", "20251207", "20261207"), ("00126380", "20251207", "20261207")]
              and all(path == "/api/" + CB_EP and set(q) == {"crtfc_key", "corp_code", "bgn_de", "end_de"} for path, q in qc))
        L = []
        cb_shapes({st.id: (st, r, b, n) for st, r, b, n in res}, L.append)
        tc = "\n".join(L)
        check("요약 §10: 013 은 「데이터 없음」 둘", tc.count("데이터 없음(status 013") == 2 and "### dart-17 " in tc)
        L = []
        cb_shapes({"dart-16": (STEPS[0], {"id": "dart-16"}, '{"status":"000","message":"ok","list":['
                                  '{"rcept_no":"1","corp_cls":"Y","corp_code":"c","corp_name":"n","bd_fta":"1,000"},'
                                  '{"rcept_no":"2","corp_cls":"Y","corp_code":"c","corp_name":"n","bd_fta":"-"}]}'.encode(), ""),
                   "dart-17": (STEPS[0], None, b"", "없음")}, L.append)
        tc = "\n".join(L)
        check("요약 §10: 행 원문 그대로(corp_* 뺌) · 건마다 한 줄",
              "- list 길이: 2" in tc and '"bd_fta": "1,000"' in tc and '"bd_fta": "-"' in tc and '"corp_code"' not in tc
              and "### dart-17 " in tc and "이 표본에 없음(없음)" in tc)
        # dart-13~15: 감사의견 경로 · 인자 셋(fs_div 없음) · corp_code 는 dart-01 응답에서 유도
        qa = [(urllib.parse.urlsplit(c).path, dict(urllib.parse.parse_qsl(urllib.parse.urlsplit(c).query)))
              for c in calls if AUDIT_EP in c]
        check("dart-13~15 · 18~21: 감사의견 7회 — 삼성 2025 11011 · 태영 2023 11011 · 삼성 2026 11012 · "
              "KG모빌리티 2020 · IHQ 2023 · 다이나믹디자인 2024 · 2025(전부 11011, 순서대로)",
              [(q["corp_code"], q["bsns_year"], q["reprt_code"]) for _, q in qa]
              == [("00126380", "2025", "11011"), ("00153861", "2023", "11011"), ("00126380", "2026", "11012"),
                  ("00138242", "2020", "11011"), ("00154426", "2023", "11011"), ("00453488", "2024", "11011"),
                  ("00453488", "2025", "11011")]
              and all(path == "/api/" + AUDIT_EP and set(q) == {"crtfc_key", "corp_code", "bsns_year", "reprt_code"} for path, q in qa))
        L = []
        audit_shapes({st.id: (st, r, b, n) for st, r, b, n in res}, L.append)
        ta = "\n".join(L)
        check("요약 §9: 013 은 「데이터 없음」 · 의견 값 없음", ta.count("데이터 없음(status 013") == 3 and "이 표본에 없음" in ta)
        L = []
        audit_shapes({st.id: (st, r, b, n) for st, r, b, n in res}, L.append, tuple((i, t) for i, t, _, _ in NONCLEAN_STEPS))
        t11 = "\n".join(L)
        check("요약 §11 본문: dart-18~21 넷 · 013 은 「데이터 없음」 넷 · dart-13~15 와 섞이지 않음",
              t11.count("데이터 없음(status 013") == 4 and all(f"### {i} " in t11 for i in ("dart-18", "dart-19", "dart-20", "dart-21"))
              and "### dart-13 " not in t11)
        L = []
        audit_shapes({"dart-13": (STEPS[0], {"id": "dart-13"}, b'{"status":"000","message":"ok","list":['
                                  b'{"rcept_no":"1","corp_code":"c","bsns_year":"2025","adtor":"A","adt_opinion":"X"},'
                                  b'{"rcept_no":"1","corp_code":"c","bsns_year":"2024","adtor":"A","adt_opinion":"Y"},'
                                  b'{"rcept_no":"1","corp_code":"c","bsns_year":"2023","adtor":"A","adt_opinion":"X"}]}', ""),
                      "dart-14": (STEPS[0], None, b"", "없음"), "dart-15": (STEPS[0], None, b"", "없음")}, L.append)
        ta = "\n".join(L)
        check("요약 §9: 행 원문 그대로(corp_code 뺌) · 의견 값 등장 순서 중복 없이",
              "- list 길이: 3" in ta and '"adt_opinion": "Y"' in ta and '"corp_code"' not in ta
              and "관측한 adt_opinion 원문 값(등장 순서, repr): 'X', 'Y'" in ta)
        L = []
        dart_shapes({st.id: (st, r, b, n) for st, r, b, n in res}, ctx, L.append)
        txt = "\n".join(L)
        check("요약: dart-09~12 의 013 은 「데이터 없음」", all(f"### {i} " in txt for i in ("dart-09", "dart-10", "dart-11", "dart-12"))
              and txt.count("데이터 없음(status 013") >= 4)

        for q in raw_dir().glob("*"):
            q.unlink()
        attempts_path().write_text("{}")
        calls.clear()
        res, ctx, halted, _ = run("live", send=fake(body=b'{"status":"013","message":"none"}'), sleep=lambda s: None, secrets=sec_)
        notes = {st.id: n for st, _, _, n in res}
        check("corp_code 없으면 dart-16~17 건너뜀(CB 발행결정 호출 0)",
              not any(CB_EP in c for c in calls) and all("corp_code 를 얻지 못함" in notes[i] for i in ("dart-16", "dart-17")))
        check("corp_code 없으면 dart-13~15 · 18~21 건너뜀(감사의견 호출 0)",
              not any(AUDIT_EP in c for c in calls)
              and all("corp_code 를 얻지 못함" in notes[i] for i in ("dart-13", "dart-14", "dart-15", "dart-18", "dart-19", "dart-20", "dart-21")))
        check("corp_code 없으면 dart-09~12 건너뜀(1분기 · 반기 호출 0)",
              not any("reprt_code=1101" in c and ("11013" in c or "11012" in c) for c in calls)
              and all("corp_code 를 얻지 못함" in notes[i] for i in ("dart-09", "dart-10", "dart-11", "dart-12")))

        # 10b) 실제 상황 재현: dart-00~17 캐시 · 누계 opendart 18 → dry-run 예정 dart-18~21 넷 · 남는 상한 1 · 호출 0
        for q in raw_dir().glob("*"):
            q.unlink()
        for st in STEPS:
            if st.group == "opendart" and st.id not in ("dart-18", "dart-19", "dart-20", "dart-21"):
                save_record({"id": st.id, "group": "opendart", "http_status": 200, "error_kind": None, "params": {},
                             "dart_status": None if st.id == "dart-01" else "000", "dart_message": None},
                            zb2.getvalue() if st.id == "dart-01" else b'{"status":"000","message":"ok","list":[]}')
        attempts_path().write_text(json.dumps({"opendart.fss.or.kr": 18, "data.sec.gov": 12, "www.sec.gov": 3}))
        out = io.StringIO()
        _stdout, sys.stdout = sys.stdout, out
        try:
            res, ctx, halted, _ = run("dry-run", send=boom, sleep=lambda s: None, secrets=sec_)
        finally:
            sys.stdout = _stdout
        dl = out.getvalue()
        planned_ids = [ln.split()[1] for ln in dl.splitlines() if ln.startswith("[dry-run] dart-")]
        check("dry-run(캐시 dart-00~17 · 누계 18): 예정 dart-18~21 넷 · 남는 상한 1 · 누계 그대로",
              planned_ids == ["dart-18", "dart-19", "dart-20", "dart-21"]
              and "opendart: 누계 18 · 이번 예정 4 · 상한 23 · 예정 뒤 남는 상한 1" in dl
              and group_count(load_attempts(), "opendart") == 18 and "00138242" in dl and "00453488" in dl
              and "crtfc_key" not in dl)

        # 11) TTM 표: 필드 차이 표 · 두 값 관계(같음 · 다름 · 없음)만, 판단 문장 없음
        L = []
        ttm_shapes({"dart-03": [{"sj_div": "IS", "account_id": "ifrs-full_ProfitLoss", "account_nm": "당기순이익", "thstrm_amount": "4"}],
                    "dart-09": [{"sj_div": "CIS", "account_id": "ifrs-full_ProfitLoss", "account_nm": "분기순이익",
                                 "thstrm_nm": "제 58 기 1분기", "thstrm_amount": "3", "thstrm_add_amount": "3"}],
                    "dart-10": [{"sj_div": "IS", "account_id": "dart_OperatingIncomeLoss", "account_nm": "영업이익",
                                 "thstrm_amount": "1", "thstrm_add_amount": "2"}]}, L.append)
        t2 = "\n".join(L)
        check("TTM 표: 관계 · 필드 표 · 기간 이름, 판단 문장 없음",
              "→ 다름" in t2 and "→ 같음" in t2 and "→ thstrm_add_amount 없음" in t2
              and "| dart-10(005930 11012) | 있음 | 있음 |" in t2 and "| dart-03(005930 11011) | 있음 | 없음 |" in t2
              and "제 58 기 1분기" in t2 and "dart-04(005930 11014): 이 표본에 없음" in t2
              and "누적" not in t2 and "3개월" not in t2)

        # 12) frames 아홉: 고정 경로 · 404 는 그 단계만 「사실 없음(404)」 · 발췌 재계산 = 원문 · 칸 값 · 판단 단어 없음
        for q in raw_dir().glob("*"):
            q.unlink()
        attempts_path().write_text("{}")

        def fr(tag, rows):
            return json.dumps({"taxonomy": "us-gaap", "tag": tag, "ccp": "CY2025Q4I", "uom": "USD", "label": "L",
                               "description": "D", "pts": len(rows),
                               "data": [{"accn": f"0000000000-26-{i:06d}", "cik": c, "entityName": f"E{c}", "loc": "US-CA",
                                         "end": "2025-12-31", "val": v} for i, (c, v) in enumerate(rows)]}).encode()
        # 분모 Assets 1~6. 자본: SE 1·2·3(0 · 음수 포함) + 분모 밖 99, 비지배 포함 3·4. 유동: AC 1·2·3, LC 2·3·5
        # 배당: 지급 > 0 = 1·2·4·5, Declared 1(0.5) · 5(0) · 6(0), CashPaid 1 · 2
        bodies = {"Assets": fr("Assets", [(c, 1) for c in range(1, 7)]),
                  "StockholdersEquity": fr("StockholdersEquity", [(1, 10), (2, 0), (3, -5), (99, 1)]),
                  "StockholdersEquityIncludingPortionAttributableToNoncontrollingInterest": fr("X", [(3, 1), (4, 1)]),
                  "AssetsCurrent": fr("AssetsCurrent", [(1, 1), (2, 1), (3, 1)]),
                  "LiabilitiesCurrent": fr("LiabilitiesCurrent", [(2, 1), (3, 1), (5, 1)]),
                  "CommonStockDividendsPerShareDeclared": fr("D", [(1, 0.5), (5, 0), (6, 0)]),
                  "CommonStockDividendsPerShareCashPaid": fr("C", [(1, 0.2), (2, 0.3)]),
                  "PaymentsOfDividends": fr("P", [(1, 100), (2, 50), (3, 0), (4, 20), (5, 7)])}
        tickers = b'{"0":{"cik_str":320193,"ticker":"AAPL","title":"Apple"}}'

        def frames_fake(url, headers):
            calls.append(url)
            path = urllib.parse.urlsplit(url).path
            if "opendart" in url:
                return 200, [], b'{"status":"013","message":"none"}'
            if path.startswith(FRAMES_PATH):
                concept = path.split("/")[5]
                return (404, [], b"Not Found") if concept == "InventoryNet" else (200, [], bodies[concept])
            return 200, [], tickers if "company_tickers" in url else b"{}"
        calls.clear()
        res, ctx, halted, _ = run("live", send=frames_fake, sleep=lambda s: None, secrets=sec_)
        want = [f"{FRAMES_PATH}us-gaap/{c}/{u}/{p}.json" for _, c, u, p in FRAMES]
        got = [urllib.parse.urlsplit(c) for c in calls if FRAMES_PATH in c]
        check("frames 아홉: 정확히 그 경로 아홉(순서대로, data.sec.gov, 질의 없음)",
              [g.path for g in got] == want and all(g.hostname == "data.sec.gov" and not g.query for g in got)
              and want[0].endswith("/Assets/USD/CY2025Q4I.json") and want[6].endswith("/USD-per-shares/CY2025.json"))
        check("404(edgar-12) 는 멈춤 아님 · 뒤 단계(edgar-13~15) 요청됨",
              "edgar" not in halted and [g.path for g in got][-3:] == want[-3:]
              and group_count(load_attempts(), "edgar") == 13)
        by = {st.id: (st, r, b, n) for st, r, b, n in res}
        inp = frames_input(by)
        L = []
        frames_shapes(inp, L.append)
        t3 = "\n".join(L)
        check("요약: 404 단계는 「사실 없음(404)」, 재고 칸도 그 사유",
              inp["edgar-12"] == ("404", None) and "### edgar-12 InventoryNet / USD / CY2025Q4I\n\n- 사실 없음(404)" in t3
              and "- 재고: edgar-12 사실 없음(404)" in t3)
        check("요약 칸: 자본 넷 · 유동 셋 · 배당 셋 · Declared 0 · 자본 ≤ 0",
              "StockholdersEquity 만 2/6 (33.3%) · 비지배 포함 개념만 1/6 (16.7%) · 둘 다 1/6 (16.7%) · 둘 다 없음 2/6 (33.3%)" in t3
              and "둘 다 2/6 (33.3%) · 한쪽만 2/6 (33.3%)(AssetsCurrent 만 1 · LiabilitiesCurrent 만 1) · 둘 다 없음 2/6 (33.3%)" in t3
              and "- PaymentsOfDividends val > 0 인 회사: 4" in t3
              and "Declared 있음: 2/4 (50.0%)" in t3 and "CashPaid 만 있음: 1/4 (25.0%)" in t3
              and "둘 다 없음: 1/4 (25.0%)" in t3 and "Declared val == 0 인 회사: 2" in t3
              and "StockholdersEquity val ≤ 0 인 회사: 2 · 그중 분모 안 2" in t3
              and "- StockholdersEquity: 낸 회사 4 · 분모 안 3/6 (50.0%)" in t3)
        check("단계 모양: 최상위 키 · pts · data 길이 · 필드 합집합",
              "- 최상위 키: taxonomy, tag, ccp, uom, label, description, pts, data" in t3 and "- pts: 6" in t3
              and "- data 길이: 6 · 서로 다른 cik: 6 · val 이 수가 아닌 행: 0" in t3
              and "- data 행 필드(등장 순서 합집합): accn, cik, entityName, loc, end, val" in t3)
        inp2 = dict(inp)
        inp2["edgar-12"] = ("ok", frames_view(jload(fr("I", [(1, 1), (3, 1), (7, 1)]))))
        L = []
        frames_shapes(inp2, L.append)
        check("재고 칸: AssetsCurrent 낸 회사 중 InventoryNet 2/3", "InventoryNet 을 낸 수 2/3 (66.7%)" in "\n".join(L))
        # 발췌(1 MiB 넘을 때 커밋되는 것)만으로 같은 요약이 나와야 함 — 크기와 무관하게 규칙을 직접 적용
        ex_by = {}
        for sid, *_ in FRAMES:
            st, r, b, n = by[sid]
            if r is not None and r["http_status"] != 404:
                rule, ex = excerpt(r, b)
                ex_by[sid] = (st, r, ex, n)
                ex_rows = json.loads(ex)["rows"]
                if not ex_rows or any(set(x) != {"cik", "end", "val"} for x in ex_rows) or b"entityName\": \"E" in ex:
                    ex_by[sid] = None
        Lx = []
        ok_ex = all(v is not None for v in ex_by.values())
        if ok_ex:
            inp_x = {sid: (("ok", json.loads(ex_by[sid][2])) if sid in ex_by else inp[sid]) for sid, *_ in FRAMES}
            frames_shapes(inp_x, Lx.append)
        check("발췌 행은 cik · end · val 만, 발췌에서 다시 계산한 요약 = 원문 요약", ok_ex and "\n".join(Lx) == t3)
        s_live = summarize(res, ctx, halted, [])
        res_c, ctx_c, halted_c, _ = run("cache-only", send=boom, sleep=lambda s: None, secrets=sec_)
        s_cache = summarize(res_c, ctx_c, halted_c, [])
        # 건너뛴 단계(이 가짜에선 dart-02~12 · edgar-04 · 06)의 사유 문구는 live 「건너뜀」 · cache-only 「캐시 없음」으로
        # 원래 다름(frames 이전부터) — 그래서 §8 만 비교함(§9 감사의견의 건너뜀 사유도 같은 이유로 다름)
        s11 = s_live.split("## 11. ")[1] if "## 11. " in s_live else ""
        check("전체 요약 §11: 감사의견 비적정 표본 dart-18~21 만(§9 뒤, §10 다음)",
              s_live.index("## 9. ") < s_live.index("## 10. ") < s_live.index("## 11. ")
              and all(f"### {i} " in s11 for i in ("dart-18", "dart-19", "dart-20", "dart-21")) and "### dart-13 " not in s11)
        check("전체 요약: §8 있음 · §8 은 live = cache-only 바이트 같음",
              "## 8. EDGAR frames" in s_live and "## 9. " in s_live
              and s_live.split("## 8. ")[1].split("## 9. ")[0] == s_cache.split("## 8. ")[1].split("## 9. ")[0]
              and t3 in s_live)
        bad = [x for x in ("위험", "충분", "부족", "권장", "적합", "가능", "판정", "결론", "무배당", "잠식") if x in t3]
        check(f"frames 요약에 판단 단어 없음({bad or '없음'})", not bad)
    CACHE, OUT, SUMMARY = saved
    print(f"[self-test] {sum(ok)}/{len(ok)} 통과")
    return all(ok)


# ---------------------------------------------------------------- 진입점
def main():
    ap = argparse.ArgumentParser()
    g = ap.add_mutually_exclusive_group()
    g.add_argument("--dry-run", action="store_true")
    g.add_argument("--cache-only", action="store_true")
    g.add_argument("--self-test", action="store_true")
    g.add_argument("--self-check", action="store_true")
    ap.add_argument("--scan", nargs="*", default=[], help="--self-check 에 더할 파일(실행 로그 등)")
    a = ap.parse_args()
    if a.self_test:
        sys.exit(0 if self_test() else 1)
    secrets = load_secrets()  # 모든 모드에서 비밀 파일 규칙을 먼저 확인함
    if a.self_check:
        sys.exit(1 if self_check(secrets, a.scan) else 0)
    mode = "dry-run" if a.dry_run else "cache-only" if a.cache_only else "live"
    results, ctx, halted, _ = run(mode, secrets=secrets)
    if mode == "dry-run":
        return
    rules = publish(results)
    SUMMARY.write_text(summarize(results, ctx, halted, rules))
    print(f"[{mode}] 요약 sha256={hashlib.sha256(SUMMARY.read_bytes()).hexdigest()[:16]} 멈춤={halted or '없음'}")


if __name__ == "__main__":
    try:
        main()
    except SystemExit:
        raise
    except BaseException as e:  # noqa: BLE001 — 예외 문구에 URL 이 섞일 수 있어 종류 · 위치만 출력
        tb = traceback.extract_tb(e.__traceback__)
        print(f"중단: {type(e).__name__} at " + " <- ".join(f"{Path(f.filename).name}:{f.lineno}" for f in reversed(tb)), file=sys.stderr)
        sys.exit(2)
