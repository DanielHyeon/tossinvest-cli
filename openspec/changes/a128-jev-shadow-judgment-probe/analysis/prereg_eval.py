#!/usr/bin/env python3
"""a128 사전등록 가설 평가기 — J2 강한 경고(Jev) 와 공식 경고(F) 의 4 팔 + 맞대결.

정본 규칙: prereg-2026-10-22-j2-warning-hypotheses.md (같은 디렉터리).
이 스크립트는 그 문서의 규칙을 기계로 옮긴 것이며 규칙을 바꾸지 않음.

- 표준 라이브러리만 사용, 읽기 전용(원장·state 파일을 쓰거나 옮기지 않음).
- 주문·계좌·네트워크 접근 없음.
- 실행: python3 -I prereg_eval.py --window in-sample | out-of-sample
        python3 -I prereg_eval.py --self-test
        python3 -I prereg_eval.py --calibrate-x   (F 임계값 X 도출 과정 재현 — 감사용)
        python3 -I prereg_eval.py --d2            (D2 — prereg-2026-10-23-d2-twice-daily-index-correlation.md)
"""
from __future__ import annotations

import argparse
import datetime as dt
import json
import os
import statistics
import sys
from zoneinfo import ZoneInfo

HERE = os.path.dirname(os.path.abspath(__file__))
LEDGER = os.path.join(HERE, "shadow-ledger", "ledger.jsonl")
STATES = os.path.join(HERE, "shadow-ledger", "states")

J2 = "j2_hold_off_red_flag"
P_STRONG = 0.6  # Jev 강한 경고 문턱(p >= 0.6)

# F(공식) 강한 경고 문턱 — 표본 내 빈도 맞춤으로 2026-10-22 에 고정한 값(사전등록 문서 4절).
# 이후 변경 금지. --calibrate-x 는 도출 재현용이며 평가에 쓰이지 않음.
X_FROZEN = {"KR": -2.69, "US": -7.15}

# 왕복 비용 — 엔진이 쓰는 공유 비용 모델 costs.DefaultModel() 의 값(사전등록 문서 3절).
# KR: 매수 수수료 0.10% + 매도 수수료 0.10% + 매도 거래세 0.30% = 0.50%
# US: 매수 0.50% + 매도 0.50% + 매도 규제 수수료 0.10% + 환전 0.50% x 2 다리 = 2.10%
COST_RT = {"KR": 0.0050, "US": 0.0210}

N_MIN = {"KR": 20, "US": 15}  # 통과 조건 (3) 최소 신호 거래 수

IN_SAMPLE_END = "2026-10-22"  # 이 날짜 미만 세션 = 표본 내
OOS_NOMINAL = ["2026-10-22", "2026-10-23", "2026-10-26", "2026-10-27", "2026-10-28"]
OOS_EXTENSION = ["2026-10-29", "2026-10-30"]  # 결측 세션 대체 상한 2
KST = dt.timezone(dt.timedelta(hours=9))


# legacy 원장(shadow-ledger)의 J2 입력 판본 — 2026-12-06 실측(None · a128-s2 · a128-s3, a232 proposal). 밖의 판본이 오면 --window ·
# --calibrate-x · --d2 의 legacy 집계가 판본을 조용히 섞으므로 멈춤(a232 design D3). compare 경로는 D2_COMPARE_KNOWN_REVS 가 따로 봄.
LEGACY_KNOWN_REVS = frozenset({None, "a128-s2", "a128-s3"})

# ---------------------------------------------------------------- 적재(읽기 전용)

def parse_at(s: str) -> dt.datetime:
    """원장 시각(UTC, Z 접미) 을 aware datetime 으로 변환함."""
    return dt.datetime.fromisoformat(s.replace("Z", "+00:00"))


def load_ledger(path: str, state_rev=None, seen=None):
    """J2 판단 행과 라벨 행을 읽음.

    state_rev 를 주면 그 입력 판본의 J2 행과 그 행의 라벨만 남김(compare 원장용 — 스냅숏마다 입력 프로필별로
    J2 를 한 행씩 쓰므로). 기본값 None 은 거르지 않는 기존 동작임(legacy 원장·다른 호출자).
    seen(목록)을 주면 거르기 전 모든 J2 행의 {at, state_rev(없으면 None)} 를 담음 — 원장을 두 번 읽지 않고 판본 census 를 하려는 것임.
    창 판정·해시 가능 여부는 호출자가 봄(값을 그대로 담음).

    프로브가 지금도 덧붙이는 중이므로 마지막 줄이 잘려 있을 수 있음 — 마지막 줄의
    해석 실패만 건너뛰고 그 수를 셈. 중간 줄의 해석 실패는 원장 손상이므로 중단함.
    """
    with open(path, "rb") as fh:
        lines = fh.read().decode("utf-8").split("\n")
    j2, labels, skipped = [], {}, 0
    last = max((i for i, ln in enumerate(lines) if ln.strip()), default=-1)
    for i, ln in enumerate(lines):
        if not ln.strip():
            continue
        try:
            r = json.loads(ln)
        except json.JSONDecodeError:
            if i == last:
                skipped += 1
                continue
            raise
        if seen is not None and r.get("kind") == "judgment" and r.get("question_id") == J2:
            seen.append({"at": parse_at(r["at"]), "state_rev": r.get("state_rev")})
        if (r.get("kind") == "judgment" and r.get("question_id") == J2
                and (state_rev is None or r.get("state_rev") == state_rev)):
            j2.append({
                "id": r["id"], "at": parse_at(r["at"]), "market": r["market"],
                "symbol": r["symbol"], "p": float(r["p"]),
                "base_price": r.get("base_price"),
                "digest": r["state_digest"].split(":", 1)[1],
            })
        elif r.get("kind") == "label":
            labels[r["judgment_id"]] = r.get("realized_return")
    if state_rev is not None:
        # 라벨은 판단보다 나중 줄에 오므로 다 읽은 뒤 거름 — 다른 입력 프로필 판단의 라벨이 섞이지 않게 함
        kept = {j["id"] for j in j2}
        labels = {k: v for k, v in labels.items() if k in kept}
    return j2, labels, skipped


def legacy_rev_guard(path, seen):
    """legacy 원장 J2 의 판본 census(seen — load_ledger 한 번 읽기에서 모음)에 알려진 판본 밖 값이 있으면 경로 · 값 · 행 수로 종료함.

    창으로 한정하지 않음: legacy 경로의 세 명령(--window · --calibrate-x · --d2)이 모두 원장 전체를 읽으므로 어디든 섞이면 안 됨.
    알려진 값은 None 과 문자열뿐이라 그 검사를 먼저 함 — list 같은 해시 불가 값도 TypeError 없이 repr 로 밝힘(a181 n7 관례).
    """
    odd = {}
    for s in seen:
        v = s["state_rev"]
        if not ((v is None or isinstance(v, str)) and v in LEGACY_KNOWN_REVS):
            odd[repr(v)] = odd.get(repr(v), 0) + 1
    if odd:
        sys.exit(f"legacy 원장 J2 에 알 수 없는 state_rev {', '.join(f'{k} {n}행' for k, n in sorted(odd.items()))}: {path} "
                 f"(알려진 것 {sorted(LEGACY_KNOWN_REVS, key=repr)} — 입력 판본이 섞이므로 집계하지 않음)")


def load_states(dirpath: str, only=None):
    """state 파일을 digest(hex) → 필요한 필드로 읽음. 쓰는 중인 파일은 건너뛰고 셈.

    only(digest 집합)를 주면 그 digest 만 읽음 — compare 폴더에는 다른 입력 프로필의 state 가 함께 있고
    D2 의 build_bars·d2_index 는 넘겨받은 state 전부를 쓰기 때문임. 기본값 None 은 폴더 전체(기존 동작)임."""
    states, unreadable = {}, 0
    for name in sorted(os.listdir(dirpath)):
        if not name.endswith(".json") or (only is not None and name[:-5] not in only):
            continue
        try:
            with open(os.path.join(dirpath, name), "rb") as fh:
                d = json.loads(fh.read().decode("utf-8"))
        except (json.JSONDecodeError, UnicodeDecodeError):
            unreadable += 1
            continue
        intraday = d.get("intraday") or {}
        states[name[:-5]] = {
            "market": d.get("market"), "symbol": d.get("symbol"),
            "observed_at": parse_at(d["observed_at"]) if d.get("observed_at") else None,
            "minutes_since_open": d.get("minutes_since_open"),
            "change_pct": d.get("change_pct_vs_reference"),
            "bars": intraday.get("bars_1m") or [],
            "index_pct": index_pct(d),  # D2 전용 — 기존 네 팔은 읽지 않음
        }
    return states, unreadable


def index_pct(d):
    """D2 지수 등락(%) — KR: indices[symbol=KOSPI].change_today_pct, US: major_indices[code=SPX.CBI].change_pct_vs_base.
    값이 없으면 None(사전등록 D2 4절)."""
    mc = d.get("market_context")
    if not isinstance(mc, dict):
        return None
    if d.get("market") == "KR":
        rows, key, field, want = mc.get("indices") or [], "symbol", "change_today_pct", "KOSPI"
    else:
        rows, key, field, want = mc.get("major_indices") or [], "code", "change_pct_vs_base", "SPX.CBI"
    if not isinstance(rows, list):
        return None
    for r in rows:
        if isinstance(r, dict) and r.get(key) == want and r.get(field) is not None:
            try:
                return float(r[field])
            except (TypeError, ValueError):
                return None  # 숫자가 아닌 값 = 결측(기존 팔 적재를 멈추지 않음)
    return None


# ---------------------------------------------------------------- 규칙

def session_date(j) -> str:
    """세션 날짜 = 판단 시각의 UTC 날짜. KR 장(00:00~06:30Z)은 KST 날짜와 같고,
    US 장(13:30~20:00Z)은 개장일과 같음."""
    return j["at"].date().isoformat()


def stockday(j):
    return (j["market"], session_date(j), j["symbol"])


def in_window(j, states):
    """신호 창 판정. KR: 판단 시각 09:00~09:59 KST. US: state 의 minutes_since_open 30~60.
    US 에서 state 가 없으면 None(판정 불가 — 호출자가 셈)."""
    if j["market"] == "KR":
        return j["at"].astimezone(KST).hour == 9
    st = states.get(j["digest"])
    if st is None or st["minutes_since_open"] is None:
        return None
    return 30 <= st["minutes_since_open"] <= 60


def build_bars(states):
    """주식-일 (market, UTC 날짜, symbol) 별 1분봉 합집합.
    같은 라벨의 봉이 여러 state 에 있으면 가장 늦게 관측한 state 의 값을 씀
    (앞선 state 의 마지막 봉은 아직 형성 중일 수 있으므로)."""
    out = {}
    for st in states.values():
        if st["observed_at"] is None:
            continue
        key = (st["market"], st["observed_at"].date().isoformat(), st["symbol"])
        book = out.setdefault(key, {})
        for b in st["bars"]:
            prev = book.get(b["t"])
            if prev is None or st["observed_at"] > prev[0]:
                book[b["t"]] = (st["observed_at"], float(b["c"]))
    return out


def pick_close(book, target: str, lo: str):
    """라벨 target 봉의 종가, 없으면 [lo, target] 안의 가장 가까운 이전 봉 종가, 없으면 None.
    KR 봉 라벨은 KST "HH:MM" 이고 자정을 넘지 않으므로 문자열 비교로 충분함."""
    cands = [t for t in book if lo <= t <= target]
    return book[max(cands)][1] if cands else None


def kr_trade(book):
    """KR 거래: 10:00 봉 종가 진입 → 14:10 봉 종가 청산. (총수익률, 결측 사유)."""
    entry = pick_close(book, "10:00", "09:55")
    if entry is None:
        return None, "entry_missing"
    exit_ = pick_close(book, "14:10", "14:05")
    if exit_ is None:
        return None, "exit_missing"
    return exit_ / entry - 1.0, None


def jev_flag(j, states):
    return j["p"] >= P_STRONG


def make_f_flag(x):
    """F 경고: 판단 시점 state 의 change_pct_vs_reference <= X. state·값이 없으면 경고 아님."""
    def flag(j, states):
        st = states.get(j["digest"])
        if st is None or st["change_pct"] is None:
            return False
        return float(st["change_pct"]) <= x
    return flag


def run_arm(market, window_js, flag, bars, labels, states):
    """한 팔(신호 대 기준선)의 거래 목록을 만듦.

    window_js: 해당 시장·창 안의 J2 판단(시각순).
    KR: 창 안에서 한 번이라도 경고된 주식-일 = 신호, 나머지 주식-일 = 기준선. 거래는 주식-일당 하나.
    US: 경고된 첫 판단 = 신호(base_price 진입, 그 판단의 60분 라벨 청산).
        경고가 하나도 없는 주식-일의 첫 판단 = 기준선.
    반환: {"signal": {sd: ret}, "base": {sd: ret}, "missing": {사유: 수}}
    """
    groups = {}
    for j in window_js:
        groups.setdefault(stockday(j), []).append(j)
    res = {"signal": {}, "base": {}, "missing": {}}

    def miss(reason):
        res["missing"][reason] = res["missing"].get(reason, 0) + 1

    for sd, js in sorted(groups.items()):
        js.sort(key=lambda j: j["at"])
        flagged = [j for j in js if flag(j, states)]
        side = "signal" if flagged else "base"
        if market == "KR":
            ret, why = kr_trade(bars.get(sd, {}))
        else:
            pick = flagged[0] if flagged else js[0]
            if pick["id"] not in labels:
                ret, why = None, "label_pending"
            elif labels[pick["id"]] is None:
                ret, why = None, "label_null"
            else:
                ret, why = float(labels[pick["id"]]), None
        if ret is None:
            miss(f"{side}:{why}")
            continue
        res[side][sd] = ret
    return res


def mean(xs):
    return statistics.fmean(xs) if xs else None


def verdict(market, sig, base):
    """통과 규칙: (1) 신호 순평균 > 0, (2) 신호 순평균 > 기준선 순평균, (3) n >= N_MIN."""
    if len(sig) < N_MIN[market]:
        return "INSUFFICIENT"
    if not base:
        return "INSUFFICIENT"  # 기준선 0 이면 (2) 판정 불가
    ms, mb = mean(sig), mean(base)
    return "PASS" if ms > 0 and ms > mb else "FAIL"


# ---------------------------------------------------------------- 평가

def select_sessions(window, market, js_by_date):
    """평가 세션 목록과 상태 문구를 정함.
    표본 내: 2026-10-22 미만 전부.
    표본 외: 명목 5 세션 + 대체 2 세션 후보 중, 신호 창 안 J2 판단이 있는 날짜의 앞 5개.
    (휴장·프로브 실패로 빈 명목 세션은 자동으로 다음 후보로 대체됨. 미래 세션은 아직 빈 것.)"""
    if window == "in-sample":
        ds = sorted(d for d in js_by_date if d < IN_SAMPLE_END)
        return ds, f"표본 내 세션 {len(ds)}개"
    cands = OOS_NOMINAL + OOS_EXTENSION
    present = [d for d in cands if js_by_date.get(d)][:5]
    missing = [d for d in OOS_NOMINAL if d not in present]
    ext = [d for d in present if d in OOS_EXTENSION]
    status = "COMPLETE" if len(present) == 5 else "INCOMPLETE(판정 잠정 — 세션 미충족)"
    return present, (f"표본 외 세션 {len(present)}/5 {status}; 명목 결측={missing or '없음'}; "
                     f"대체 사용={ext or '없음'}")


def evaluate(j2, labels, states, window, out=print):
    """전체 평가. 출력 문자열을 out 으로 보내고 결과 dict 를 반환함(자가 시험용)."""
    bars = build_bars(states)
    results = {}
    for market in ("KR", "US"):
        no_state = 0
        by_date = {}
        for j in j2:
            if j["market"] != market:
                continue
            w = in_window(j, states)
            if w is None:
                no_state += 1
                continue
            if w:
                by_date.setdefault(session_date(j), []).append(j)
        sessions, status = select_sessions(window, market, by_date)
        window_js = [j for d in sessions for j in by_date[d]]
        arms = {
            "Jev": run_arm(market, window_js, jev_flag, bars, labels, states),
            "F": run_arm(market, window_js, make_f_flag(X_FROZEN[market]), bars, labels, states),
        }
        results[market] = {"sessions": sessions, "arms": arms}
        out(f"\n=== {market} — {status}; 창 판정 불가(state 없음) {no_state}건; "
            f"왕복 비용 {COST_RT[market]*100:.2f}% ===")
        for name, arm in arms.items():
            label = {"Jev": f"H-{market} (Jev J2 p>={P_STRONG})",
                     "F": f"F-{market} (change_pct <= {X_FROZEN[market]:.2f})"}[name]
            out(f"\n-- {label}")
            out(f"{'session':<11} {'n_sig':>5} {'sig_net%':>9} {'n_base':>6} {'base_net%':>9}")
            pos = 0
            for d in sessions:
                s = [r - COST_RT[market] for sd, r in arm["signal"].items() if sd[1] == d]
                b = [r - COST_RT[market] for sd, r in arm["base"].items() if sd[1] == d]
                pos += 1 if s and mean(s) > 0 else 0
                out(f"{d:<11} {len(s):>5} {fmt(mean(s)):>9} {len(b):>6} {fmt(mean(b)):>9}")
            sig = [r - COST_RT[market] for r in arm["signal"].values()]
            base = [r - COST_RT[market] for r in arm["base"].values()]
            gross = [r for r in arm["signal"].values()]
            up = sum(1 for r in gross if r > 0)
            v = verdict(market, sig, base)
            arm["verdict"], arm["sig_net"], arm["base_net"] = v, mean(sig), mean(base)
            out(f"{'TOTAL':<11} {len(sig):>5} {fmt(mean(sig)):>9} {len(base):>6} {fmt(mean(base)):>9}")
            out(f"신호 총(gross) 평균 {fmt(mean(gross))}%, 상승 비율 {up}/{len(gross)}; "
                f"신호 순평균>0 세션 {pos}/{len(sessions)}(보고용); 결측 {arm['missing'] or '없음'}")
            out(f"판정: {v} (n 최소 {N_MIN[market]})")
        results[market]["h2h"] = head_to_head(market, arms, out)
    out("\n주의: PASS 는 추가 그림자 시험을 할 근거일 뿐 수익성 결론이 아님. 어떤 거래도 하지 않음.")
    return results


def head_to_head(market, arms, out):
    """Jev 팔 대 F 팔 맞대결. 셀: 둘 다 / Jev 만 / F 만 경고된 주식-일.
    둘 다 셀에서 US 는 두 팔이 다른 판단을 고를 수 있어 팔별 평균을 따로 보임."""
    c = COST_RT[market]
    js, fs = arms["Jev"]["signal"], arms["F"]["signal"]
    both = sorted(set(js) & set(fs))
    jonly = [js[k] - c for k in js if k not in fs]
    fonly = [fs[k] - c for k in fs if k not in js]
    mj, mf = mean([r - c for r in js.values()]), mean([r - c for r in fs.values()])
    mjo, mfo = mean(jonly), mean(fonly)
    adds = (mj is not None and mf is not None and mjo is not None and mfo is not None
            and mj > mf and mjo > mfo)
    out(f"\n-- 맞대결 {market}: Jev 순평균 {fmt(mj)}% vs F 순평균 {fmt(mf)}%, 차이 "
        f"{fmt(None if mj is None or mf is None else mj - mf)}%p")
    out(f"   둘 다 n={len(both)} (Jev 거래 {fmt(mean([js[k]-c for k in both]))}% / "
        f"F 거래 {fmt(mean([fs[k]-c for k in both]))}%); Jev 만 n={len(jonly)} {fmt(mjo)}%; "
        f"F 만 n={len(fonly)} {fmt(mfo)}%")
    # 어느 팔이든 신호 거래가 0 이면 비교 대상 자체가 없으므로 판정 불가로 표시함
    # (한 팔은 있고 Jev 만·F 만 셀이 빈 경우는 사전등록 규칙대로 "formula is enough")
    v = ("판정 불가(팔 신호 0)" if mj is None or mf is None
         else "Jev adds value" if adds else "formula is enough")
    out(f"   맞대결 판정: {v}")
    return {"verdict": v, "both": len(both), "jev_only": len(jonly), "f_only": len(fonly)}


def fmt(x):
    return "-" if x is None else f"{x*100:+.2f}"


# ---------------------------------------------------------------- D2(사전등록 2026-10-23)
# 정본: prereg-2026-10-23-d2-twice-daily-index-correlation.md. 기존 네 팔과 독립 — 위 함수들의 동작을 바꾸지 않음.



def d2_tz(market):
    """KR = KST, US = America/New_York(서머타임 자동). ZoneInfo 는 D2 경로에서만 만듦 — import 시 tzdata 의존을 피함."""
    return KST if market == "KR" else ZoneInfo("America/New_York")

D2_START, D2_END = "2026-10-23", "2026-12-24"
# 창 끝 = US 12-24 세션 13:00 ET 진입의 +60분 청산 시각(14:00 EST = 19:00Z). 이 시각 전 실행은 중간 집계(판정 아님).
D2_FINAL_AFTER = dt.datetime(2026, 12, 24, 19, 0, tzinfo=dt.timezone.utc)
D2_ENTRIES = ("10:00", "13:00")
D2_LAG_MAX = dt.timedelta(minutes=10)   # 지수 관측 차이 상한(프로브 회차 간격 600초)
D2_BAR_WINDOW = dt.timedelta(minutes=5)  # [T-5분, T] 안 가장 가까운 이전 봉
D2_DATES_MIN = 5                        # B1·B3 각 날짜 수 하한
D2_BINS = ("B1 <=-3", "B2 (-3,-1]", "B3 (-1,0)", "B4 >=0")
D2_TYPE_GROUP = {"STOCK": "STOCK", "FOREIGN_STOCK": "STOCK", "ETF": "ETF", "FOREIGN_ETF": "ETF", "ETN": "ETN",
                 "DEPOSITARY_RECEIPT": "기타", "INFRASTRUCTURE_FUND": "기타", "REIT": "기타", "STOCK_WARRANTS": "기타"}
D2_RECEIPTS = os.path.join(HERE, "d2-receipts")
# a179(2026-10-31) 뒤 live 원장이 compare 로 옮겨 감. legacy 와 입력이 같은 a128-s3 행만 D2 에 더함(D2 사전등록 부록 A).
D2_COMPARE_LEDGER = os.path.join(HERE, "shadow-ledger-compare", "ledger.jsonl")
D2_COMPARE_STATES = os.path.join(HERE, "shadow-ledger-compare", "states")
D2_COMPARE_STATE_REV = "a128-s3"
# compare J2 의 알려진 입력 판본(실측 2026-12-06: 이 둘뿐, state_rev 없는 행 0). 밖의 값(없음 포함)이 보이면 멈춤.
D2_COMPARE_KNOWN_REVS = frozenset({"a128-s3", "initial-fields-v1"})


def d2_bin(v):
    """지수 등락 v(%) 의 구간. B1: v<=-3, B2: -3<v<=-1, B3: -1<v<0, B4: v>=0."""
    return D2_BINS[0] if v <= -3 else D2_BINS[1] if v <= -1 else D2_BINS[2] if v < 0 else D2_BINS[3]


def d2_type(sym, types):
    """securityType → 갈래. enum 밖·조회 실패·영수증 없음 = 미분류(사전등록 D2 7절)."""
    return D2_TYPE_GROUP.get(types.get(sym), "미분류")


def d2_label_time(market, date, label):
    """state 봉 라벨(KST "HH:MM") → aware 시각. KR 은 세션 날짜 그대로.
    US 세션(UTC 13:30~21:00)은 KST 22:30~06:00 이라 자정을 넘음 — 12시 이후 라벨은 세션 날짜, 그 전은 다음 날."""
    h, m = map(int, label.split(":"))
    day = dt.date.fromisoformat(date)
    if market == "US" and h < 12:
        day += dt.timedelta(days=1)
    return dt.datetime(day.year, day.month, day.day, h, m, tzinfo=KST)


def d2_books(states, receipts):
    """주식-일별 1분봉 책 두 개(state 합집합, 영수증). 키 = 시각, 값 = 종가. state 는 build_bars 관례(늦은 관측 우선)."""
    sbook = {sd: {d2_label_time(sd[0], sd[1], t): c for t, (_, c) in b.items()}
             for sd, b in build_bars(states).items()}
    rbook = {}
    for (market, date), rows in receipts.items():
        for sym, bars in rows.items():
            rbook[(market, date, sym)] = {parse_at(b["time"]): float(b["close"]) for b in bars}
    return sbook, rbook


def d2_pick(sbook, rbook, sd, t):
    """시각 t 의 [t-5분, t] 안 가장 가까운 이전 봉 종가와 출처. state 를 먼저, 없을 때만 영수증. 둘 다 없으면 (None, None)."""
    for src, book in (("state", sbook), ("receipt", rbook)):
        b = book.get(sd) or {}
        cands = [x for x in b if t - D2_BAR_WINDOW <= x <= t]
        if cands:
            return b[max(cands)], src
    return None, None


def d2_index(states):
    """(market, 세션 날짜) → [(관측 시각, 지수 등락)] 시각순. 값 없는 state 는 뺌."""
    out = {}
    for st in states.values():
        if st["observed_at"] is None or st.get("index_pct") is None:
            continue
        out.setdefault((st["market"], st["observed_at"].date().isoformat()), []).append(
            (st["observed_at"], st["index_pct"]))
    for v in out.values():
        v.sort()
    return out


def spearman(xs, ys):
    """스피어만 ρ(동순위 평균 순위). 표본 3 미만·분산 0 이면 None."""
    if len(xs) < 3:
        return None

    def ranks(v):
        order = sorted(range(len(v)), key=lambda i: v[i])
        r = [0.0] * len(v)
        i = 0
        while i < len(order):
            k = i
            while k + 1 < len(order) and v[order[k + 1]] == v[order[i]]:
                k += 1
            for x in order[i:k + 1]:
                r[x] = (i + k) / 2 + 1
            i = k + 1
        return r
    rx, ry = ranks(xs), ranks(ys)
    mx, my = statistics.fmean(rx), statistics.fmean(ry)
    sxy = sum((a - mx) * (b - my) for a, b in zip(rx, ry))
    sxx, syy = sum((a - mx) ** 2 for a in rx), sum((b - my) ** 2 for b in ry)
    return None if sxx == 0 or syy == 0 else sxy / (sxx * syy) ** 0.5


def d2_verdict(day_means_by_bin):
    """가설: B1 날짜 평균 순수익의 평균 > B3 의 것. B1·B3 날짜 수 각 5 이상일 때만."""
    b1, b3 = day_means_by_bin.get(D2_BINS[0], []), day_means_by_bin.get(D2_BINS[2], [])
    if len(b1) < D2_DATES_MIN or len(b3) < D2_DATES_MIN:
        return "INSUFFICIENT"
    return "SUPPORTED" if mean(b1) > mean(b3) else "NOT_SUPPORTED"


def d2_trades(j2, states, receipts, types):
    """D2 가상 거래 목록과 결측 집계. 반환: (trades, missing). trade = dict(market, entry, date, symbol,
    signal, type, net, idx, lag_min, src)."""
    sbook, rbook = d2_books(states, receipts)
    idx = d2_index(states)
    lists = {}  # (market, date) → {symbol: 목록 회차 J2 p}
    ran = set()  # 판단이 하나라도 있는 (market, date) — 목록 없는 날을 세려고
    for j in sorted(j2, key=lambda j: j["at"]):  # 같은 회차 같은 종목 판단이 둘이면 시각 첫 행
        d = session_date(j)
        if not (D2_START <= d <= D2_END):
            continue
        ran.add((j["market"], d))
        loc = j["at"].astimezone(d2_tz(j["market"]))
        if loc.hour == 10 and loc.minute < 10:
            row = lists.setdefault((j["market"], d), {})
            row.setdefault(j["symbol"], j["p"])
    trades, missing = [], {}

    def miss(key):
        missing[key] = missing.get(key, 0) + 1

    for market, d in sorted(ran - set(lists)):
        miss(f"{market}:no_list_dates")  # 프로브는 돌았지만 10:00 회차가 없음 → 그날 두 진입 모두 결측

    for (market, d), syms in sorted(lists.items()):
        tz = d2_tz(market)
        day = dt.date.fromisoformat(d)
        for entry in D2_ENTRIES:
            h, m = map(int, entry.split(":"))
            t_in = dt.datetime(day.year, day.month, day.day, h, m, tzinfo=tz)
            t_out = (dt.datetime(day.year, day.month, day.day, 14, 10, tzinfo=tz) if market == "KR"
                     else t_in + dt.timedelta(minutes=60))
            obs = [(o, v) for o, v in idx.get((market, d), []) if o <= t_in]
            if not obs or t_in - obs[-1][0] > D2_LAG_MAX:
                miss(f"{market}-{entry}:index_missing_dates")
                continue
            o, v = obs[-1]
            for sym, p in sorted(syms.items()):
                sd = (market, d, sym)
                pin, sin = d2_pick(sbook, rbook, sd, t_in)
                if pin is None:
                    miss(f"{market}-{entry}:entry_missing")
                    continue
                pout, sout = d2_pick(sbook, rbook, sd, t_out)
                if pout is None:
                    miss(f"{market}-{entry}:exit_missing")
                    continue
                trades.append({"market": market, "entry": entry, "date": d, "symbol": sym,
                               "signal": p >= P_STRONG, "type": d2_type(sym, types),
                               "net": pout / pin - 1.0 - COST_RT[market], "idx": v,
                               "lag_min": (t_in - o).total_seconds() / 60, "src": (sin, sout)})
    return trades, missing


def d2_load_receipts(root=D2_RECEIPTS):
    """영수증(읽기 전용). minute-bars/<MARKET>-<YYYY-MM-DD>.json = {"bars": {sym: [{"time": ISO, "close": n}]}, ...},
    security-types.json = {"types": {sym: securityType}, ...}. 없으면 빈 값 — 유형은 전부 미분류, 보충 없음."""
    receipts, types = {}, {}
    mdir = os.path.join(root, "minute-bars")
    if os.path.isdir(mdir):
        for name in sorted(os.listdir(mdir)):
            if name.endswith(".json"):
                market, date = name[:-5].split("-", 1)
                with open(os.path.join(mdir, name), "rb") as fh:
                    receipts[(market, date)] = json.loads(fh.read().decode("utf-8")).get("bars") or {}
    tpath = os.path.join(root, "security-types.json")
    if os.path.isfile(tpath):
        with open(tpath, "rb") as fh:
            raw = json.loads(fh.read().decode("utf-8"))
        # 문서(7절) 형식 = 평면 {"<symbol>": "<securityType>"}(+ 조회 시각·호출 수 칸). {"types": {...}} 래퍼도 받음.
        flat = raw.get("types") if isinstance(raw.get("types"), dict) else raw
        types = {k: v for k, v in flat.items() if isinstance(v, str)}
    return receipts, types


def d2_add_compare(j2, states, ledger, states_dir, out=print):
    """legacy J2·state 에 compare 원장의 a128-s3 J2 행과 그 행의 state 만 더해 돌려줌. 라벨은 D2 가 안 쓰므로 버림.

    종료하는 경우(조용한 대체가 고치려는 결함 — 2026-10-30 에서 멈춤 — 자체이므로):
    compare 원장 파일·state 폴더 없음 / D2 창 안 compare J2 에 알려진 판본(D2_COMPARE_KNOWN_REVS) 밖 state_rev(없음 포함) —
    프로브가 판본 이름을 바꾸면 옛 a128-s3 행이 남아 0행 가드는 못 잡음 / a128-s3 J2 행 0 — 처음부터 그 판본이 없는 원장 /
    같은 (market, UTC 세션 날짜) 가 D2 창 안에서 두 출처에 있음.
    판본·겹침 가드를 창 안으로 한정하는 이유: 창 끝 뒤에도 프로브가 원장에 덧붙이므로, 창 밖 행이 사전등록된
    「창 끝 뒤 한 번 판정」을 멈추게 하면 안 됨(gstack G1). 창 밖 행은 D2 집계(d2_trades)에도 안 들어감.
    state 미적재·읽기 실패는 종료하지 않고 세어 출처 줄에 밝힘(legacy 적재 관례와 같음).
    """
    def in_d2(js):
        """D2 창(UTC 세션 날짜 D2_START~D2_END) 안 행만 남김 — d2_trades 의 창 판정과 같은 정의."""
        return [j for j in js if D2_START <= session_date(j) <= D2_END]

    for path, exists in ((ledger, os.path.isfile), (states_dir, os.path.isdir)):
        if not exists(path):
            sys.exit(f"D2 compare 입력 없음: {path} (legacy 만으로 집계하지 않음)")
    seen = []
    cj2, _, skipped = load_ledger(ledger, state_rev=D2_COMPARE_STATE_REV, seen=seen)
    # 알려진 판본은 문자열뿐이라 str 검사를 먼저 함 — list 같은 해시 불가 값도 TypeError 없이 repr 로 밝혀 멈춤(gstack n7)
    odd = sorted({repr(s["state_rev"]) for s in in_d2(seen)
                  if not (isinstance(s["state_rev"], str) and s["state_rev"] in D2_COMPARE_KNOWN_REVS)})
    if odd:
        sys.exit(f"D2 compare 원장의 D2 창({D2_START}~{D2_END}) 안 J2 에 알 수 없는 state_rev {', '.join(odd)}: {ledger} "
                 f"(알려진 것 {sorted(D2_COMPARE_KNOWN_REVS)} — 창 안 입력 판본이 바뀐 것이므로 부록 A 부터 고칠 것)")
    if not cj2:
        sys.exit(f"D2 compare 원장에 state_rev={D2_COMPARE_STATE_REV} J2 행이 없음: {ledger}")
    digests = {j["digest"] for j in cj2}
    cstates, unreadable = load_states(states_dir, only=digests)

    def sessions(js):
        return {(j["market"], session_date(j)) for j in js}

    # 같은 (market, UTC 세션 날짜) 가 두 출처에서 오면 그날 목록이 섞임 — 어느 쪽이 맞는지 임의로 고르지 않고 멈춤
    both = sorted(sessions(in_d2(j2)) & sessions(in_d2(cj2)))
    if both:
        sys.exit(f"D2 입력 겹침: 같은 (market, UTC 세션 날짜) 가 D2 창 안에서 legacy 와 compare 에 모두 있음: {both}")

    def summary(js):
        inside = in_d2(js)
        ds = sessions(inside)
        per = " / ".join(f"{m} 시장-날짜 {sum(1 for x, _ in ds if x == m)}개(마지막 {max((d for x, d in ds if x == m), default='-')})"
                         for m in sorted({"KR", "US"} | {x for x, _ in ds}))
        return f"J2 {len(inside)}건 · {per}"

    # 미적재 = 파일이 없는 digest 만 — 읽기 실패(깨진 파일)는 따로 세므로 빼서 이중 계산을 막음(gstack G2)
    out(f"D2 입력 출처(창 안): legacy {summary(j2)}; compare(state_rev={D2_COMPARE_STATE_REV}) {summary(cj2)}; "
        f"compare state {len(cstates)}개(미적재 {len(digests) - len(cstates) - unreadable}, 읽기 실패 {unreadable}), "
        f"compare 잘린 마지막 줄 {skipped}")
    return j2 + cj2, {**states, **cstates}


def evaluate_d2(j2, states, receipts, types, now, out=print):
    """D2 평가. 칸(시장×진입 시각)마다 날짜 단위 주 분석 + 종목 단위 보조. 반환: {칸: {verdict, rho, bins, dates}}."""
    trades, missing = d2_trades(j2, states, receipts, types)
    final = now >= D2_FINAL_AFTER
    out(f"\n=== D2 — 창 {D2_START}~{D2_END}; "
        f"{'최종 판정' if final else '중간 집계(서술용, 판정 아님)'}; 거래 {len(trades)}건; 유형 영수증 "
        f"{'있음' if types else '없음(전부 미분류)'} ===")
    srcs = {}
    for t in trades:
        for s in t["src"]:
            srcs[s] = srcs.get(s, 0) + 1
    out(f"봉 출처(진입+청산) {srcs or '없음'}; 결측 {missing or '없음'}")
    res = {}
    for market in ("KR", "US"):
        for entry in D2_ENTRIES:
            cell = [t for t in trades if t["market"] == market and t["entry"] == entry]
            by_day = {}
            for t in cell:
                by_day.setdefault(t["date"], []).append(t)
            days = sorted(by_day)
            dv = [by_day[d][0]["idx"] for d in days]
            dm = [mean([t["net"] for t in by_day[d]]) for d in days]
            bins = {}
            for v, m in zip(dv, dm):
                bins.setdefault(d2_bin(v), []).append(m)
            rho = spearman(dv, dm)
            v = d2_verdict(bins)
            key = f"{market}-{entry}"
            res[key] = {"verdict": v if final else None, "interim": None if final else v, "rho": rho,
                         "dates": len(days), "bins": {b: len(x) for b, x in bins.items()}}
            out(f"\n-- {key} ({'KST' if market == 'KR' else 'ET'}; 비용 {COST_RT[market]*100:.2f}%) — 날짜 {len(days)}개, "
                f"스피어만 ρ(날짜) {'-' if rho is None else f'{rho:+.3f}'}")
            for b in D2_BINS:
                xs = bins.get(b, [])
                out(f"   {b:<11} 날짜 {len(xs):>3}  날짜 평균 순수익의 평균 {fmt(mean(xs)):>7}%")
            for d, v_, m_ in zip(days, dv, dm):
                lags = sorted({t["lag_min"] for t in by_day[d]})
                out(f"   {d} 지수 {v_:+.2f}% 차이 {'/'.join(f'{x:g}' for x in lags)}분 n={len(by_day[d])} 날짜 평균 {fmt(m_)}%")
            out(f"   가설(B1 > B3, 각 날짜 >= {D2_DATES_MIN}): "
                f"{v if final else v + ' — 중간 집계(판정 아님)'}")
            # 보조(서술용): 종목 단위 ρ 와 갈래별 평균
            srho = spearman([t["idx"] for t in cell], [t["net"] for t in cell])
            out(f"   보조 종목 단위: n={len(cell)} ρ {'-' if srho is None else f'{srho:+.3f}'}")
            groups = {}
            for t in cell:
                groups.setdefault((("신호" if t["signal"] else "비신호"), t["type"]), []).append(t["net"])
            for g in sorted(groups):
                out(f"     {g[0]}/{g[1]}: n={len(groups[g])} 평균 순수익 {fmt(mean(groups[g]))}%")
    out("\n주의: D2 는 가상 매수 집계임. 실주문 0. SUPPORTED 도 수익성 결론이 아님.")
    return res


# ---------------------------------------------------------------- X 도출(감사용 재현)

def calibrate_x(j2, states, out=print):
    """표본 내 빈도 맞춤: 창 안 J2 판단 중 p>=0.6 비율 q 를 구하고,
    change_pct 오름차순 k=round(q*N) 번째 값을 X 로 삼음(<= X 이면 정확히 k 개 이상 경고)."""
    xs = {}
    for market in ("KR", "US"):
        js = [j for j in j2 if j["market"] == market and session_date(j) < IN_SAMPLE_END
              and in_window(j, states)]
        vals = sorted(float(states[j["digest"]]["change_pct"]) for j in js
                      if j["digest"] in states and states[j["digest"]]["change_pct"] is not None)
        q = sum(1 for j in js if j["p"] >= P_STRONG) / len(js)
        k = round(q * len(vals))
        x = vals[k - 1]
        share = sum(1 for v in vals if v <= round(x, 2)) / len(vals)
        xs[market] = round(x, 2)
        out(f"{market}: 창 안 J2 {len(js)}건(change_pct 있음 {len(vals)}), Jev 경고 비율 q={q:.4f}, "
            f"k={k}, X={x:.4f} → 고정값 {round(x, 2):.2f} (F 경고 비율 {share:.4f})")
    return xs


# ---------------------------------------------------------------- 자가 시험

def self_test():
    """작은 합성 픽스처로 규칙 갈래를 단언함(실제 원장 미사용)."""
    utc = dt.timezone.utc

    def at(d, hm):
        h, m = map(int, hm.split(":"))
        return dt.datetime.fromisoformat(d).replace(hour=h, minute=m, tzinfo=utc)

    def bars(*pairs):
        return [{"t": t, "o": c, "h": c, "l": c, "c": c, "v": 1} for t, c in pairs]

    d = "2026-10-22"
    states = {
        # KR A: 09:10 KST(00:10Z) p 0.7, 하락 -3% → Jev·F 모두 경고. 10:00 봉 100, 14:10 봉 110.
        "a1": {"market": "KR", "symbol": "A", "observed_at": at(d, "00:10"), "minutes_since_open": 10,
               "change_pct": -3.0, "bars": bars(("09:10", 99))},
        "a2": {"market": "KR", "symbol": "A", "observed_at": at(d, "01:00"), "minutes_since_open": 60,
               "change_pct": -3.0, "bars": bars(("10:00", 95))},  # 형성 중 값 — 늦은 state 가 덮어씀
        "a3": {"market": "KR", "symbol": "A", "observed_at": at(d, "01:10"), "minutes_since_open": 70,
               "change_pct": -3.0, "bars": bars(("10:00", 100))},
        "a4": {"market": "KR", "symbol": "A", "observed_at": at(d, "05:20"), "minutes_since_open": 320,
               "change_pct": -1.0, "bars": bars(("14:10", 110))},
        # KR B: p 0.3, 하락 -5% → F 만 경고. 10:00 없음 → 09:58 대체, 14:10 없음 → 14:07 대체.
        "b1": {"market": "KR", "symbol": "B", "observed_at": at(d, "00:20"), "minutes_since_open": 20,
               "change_pct": -5.0, "bars": bars(("09:58", 50), ("14:07", 45))},
        # KR C: p 0.2, 상승 → 기준선. 14:10·14:05~14:10 봉 없음 → exit_missing.
        "c1": {"market": "KR", "symbol": "C", "observed_at": at(d, "00:30"), "minutes_since_open": 30,
               "change_pct": 1.0, "bars": bars(("10:00", 10), ("14:04", 11))},
        # KR D: 10:00 KST 판단(창 밖) → 무시.
        "d1": {"market": "KR", "symbol": "D", "observed_at": at(d, "01:00"), "minutes_since_open": 60,
               "change_pct": -9.0, "bars": bars(("10:00", 1), ("14:10", 2))},
        # US E: msince 20(창 밖) p 0.9, msince 40 p 0.7(첫 신호), msince 50 p 0.8.
        "e0": {"market": "US", "symbol": "E", "observed_at": at(d, "13:50"), "minutes_since_open": 20,
               "change_pct": -4.0, "bars": []},
        "e1": {"market": "US", "symbol": "E", "observed_at": at(d, "14:10"), "minutes_since_open": 40,
               "change_pct": 0.5, "bars": []},
        "e2": {"market": "US", "symbol": "E", "observed_at": at(d, "14:20"), "minutes_since_open": 50,
               "change_pct": -4.0, "bars": []},
        # US G: p 0.1 두 번 → 기준선(첫 판단 라벨 null → 결측으로 셈).
        "g1": {"market": "US", "symbol": "G", "observed_at": at(d, "14:00"), "minutes_since_open": 30,
               "change_pct": 0.0, "bars": []},
        "g2": {"market": "US", "symbol": "G", "observed_at": at(d, "14:30"), "minutes_since_open": 60,
               "change_pct": 0.0, "bars": []},
    }

    def jd(i, dig, mkt, sym, hm, p):
        return {"id": i, "at": at(d, hm), "market": mkt, "symbol": sym, "p": p,
                "base_price": 1.0, "digest": dig}

    j2 = [jd("a", "a1", "KR", "A", "00:10", 0.7), jd("b", "b1", "KR", "B", "00:20", 0.3),
          jd("c", "c1", "KR", "C", "00:30", 0.2), jd("d", "d1", "KR", "D", "01:00", 0.9),
          jd("e0", "e0", "US", "E", "13:50", 0.9), jd("e1", "e1", "US", "E", "14:10", 0.7),
          jd("e2", "e2", "US", "E", "14:20", 0.8), jd("g1", "g1", "US", "G", "14:00", 0.1),
          jd("g2", "g2", "US", "G", "14:30", 0.1)]
    labels = {"e0": 0.5, "e1": 0.02, "e2": -0.03, "g1": None, "g2": 0.01}

    saved = dict(X_FROZEN)
    X_FROZEN.update({"KR": -2.0, "US": -2.0})
    try:
        r = evaluate(j2, labels, states, "out-of-sample", out=lambda s: None)
    finally:
        X_FROZEN.clear()
        X_FROZEN.update(saved)

    kr, us = r["KR"]["arms"], r["US"]["arms"]
    A, B, C = ("KR", d, "A"), ("KR", d, "B"), ("KR", d, "C")
    # Jev KR: A 신호, 늦은 state 의 10:00 봉(100) 진입 → 14:10(110) 청산 = +10%
    assert abs(kr["Jev"]["signal"][A] - 0.10) < 1e-12, kr["Jev"]
    # B 는 기준선, 09:58/14:07 대체 봉 사용 = -10%; C 는 청산 결측; D(10:00 판단) 는 창 밖
    assert abs(kr["Jev"]["base"][B] + 0.10) < 1e-12
    assert kr["Jev"]["missing"] == {"base:exit_missing": 1}, kr["Jev"]["missing"]
    assert ("KR", d, "D") not in kr["Jev"]["signal"] and ("KR", d, "D") not in kr["Jev"]["base"]
    # F KR: A(-3) 와 B(-5) 모두 X=-2 이하 → 신호, C 는 기준선(결측)
    assert set(kr["F"]["signal"]) == {A, B} and kr["F"]["base"] == {}
    # US Jev: 창 밖 e0 무시, 첫 신호 e1 라벨 +2%; G 기준선 첫 판단 g1 라벨 null → 결측
    E = ("US", d, "E")
    assert us["Jev"]["signal"] == {E: 0.02}, us["Jev"]
    assert us["Jev"]["missing"] == {"base:label_null": 1}
    # US F: e1(+0.5) 은 경고 아님, 첫 F 경고는 e2(-4) → 라벨 -3%
    assert us["F"]["signal"] == {E: -0.03}, us["F"]
    # 판정: n 부족 → INSUFFICIENT
    assert kr["Jev"]["verdict"] == "INSUFFICIENT" and us["F"]["verdict"] == "INSUFFICIENT"
    # 맞대결 셀: KR 둘 다 A, F 만 B, Jev 만 0 → Jev 만 셀이 비어 "formula is enough"
    h = r["KR"]["h2h"]
    assert (h["both"], h["jev_only"], h["f_only"]) == (1, 0, 1) and h["verdict"] == "formula is enough"
    assert r["US"]["h2h"]["verdict"] == "formula is enough"  # US: 둘 다 E, 단독 셀 0
    assert head_to_head("KR", {"Jev": {"signal": {}}, "F": {"signal": {A: 0.1}}},
                        lambda s: None)["verdict"] == "판정 불가(팔 신호 0)"
    assert head_to_head("KR", {"Jev": {"signal": {A: 0.1, B: 0.05}}, "F": {"signal": {A: 0.1, C: 0.0}}},
                        lambda s: None)["verdict"] == "Jev adds value"
    # 통과 규칙 갈래 직접 확인
    assert verdict("US", [0.01] * 15, [0.0]) == "PASS"
    assert verdict("US", [0.01] * 15, [0.02]) == "FAIL"
    assert verdict("US", [-0.01] * 15, [-0.02]) == "FAIL"
    assert verdict("US", [0.01] * 14, [0.0]) == "INSUFFICIENT"
    assert verdict("KR", [0.01] * 20, []) == "INSUFFICIENT"
    # 표본 외 세션 선택: 명목 22 결측 → 대체 29 사용
    by = {k: [1] for k in ["2026-10-23", "2026-10-26", "2026-10-27", "2026-10-28", "2026-10-29"]}
    s, _ = select_sessions("out-of-sample", "KR", by)
    assert s == ["2026-10-23", "2026-10-26", "2026-10-27", "2026-10-28", "2026-10-29"]
    by["2026-10-14"] = [1]
    assert "2026-10-14" not in select_sessions("out-of-sample", "KR", by)[0]
    assert select_sessions("in-sample", "KR", by)[0] == ["2026-10-14"]
    d2_self_test()
    d2_compare_self_test()
    print("self-test OK")


def d2_self_test():
    """D2 합성 픽스처: 하락일/상승일/지수 결측·차이 초과/ETF·ETN·미분류/영수증 보충/US 자정 넘는 창/서머타임."""
    utc = dt.timezone.utc

    def z(s):
        return dt.datetime.fromisoformat(s).replace(tzinfo=utc)

    def st(mkt, sym, obs, bars=(), idx=None):
        return {"market": mkt, "symbol": sym, "observed_at": z(obs), "minutes_since_open": 0, "change_pct": 0.0,
                "bars": [{"t": t, "o": c, "h": c, "l": c, "c": c, "v": 1} for t, c in bars], "index_pct": idx}

    states = {
        # KR 10-23: 10:00 KOSPI -3.5(B1, 차이 0분), 13:00 -0.5(B3, 차이 5분)
        "k1": st("KR", "IDX", "2026-10-23T01:00:00", idx=-3.5),
        "k2": st("KR", "IDX", "2026-10-23T03:55:00", idx=-0.5),
        "x1": st("KR", "X", "2026-10-23T01:00:00", [("10:00", 100)]),
        "x2": st("KR", "X", "2026-10-23T05:10:00", [("13:00", 110), ("14:10", 121)]),
        "y1": st("KR", "Y", "2026-10-23T01:00:00", [("09:57", 50)]),   # 10:00 없음 → 09:57 대체, 청산은 영수증
        "z1": st("KR", "Z", "2026-10-23T01:00:00", [("10:00", 10)]),   # 청산 결측
        "w1": st("KR", "W", "2026-10-23T00:50:00", [("10:00", 5), ("14:10", 6)]),  # 09:50 회차만 → 목록 밖
        "w2": st("KR", "W2", "2026-10-23T05:10:00", [("10:00", 5), ("13:00", 5), ("14:10", 6)]),  # 10:10 회차만 → 목록 밖
        # KR 10-26: 지수 관측이 09:40 뿐 → 10:00 차이 20분 > 10 → 결측
        "k3": st("KR", "IDX", "2026-10-26T00:40:00", idx=-5.0),
        "x3": st("KR", "X", "2026-10-26T05:10:00", [("10:00", 1), ("13:00", 1), ("14:10", 2)]),
        # KR 10-22: 창 밖
        "k0": st("KR", "IDX", "2026-10-22T01:00:00", idx=-9.0),
        "x0": st("KR", "X", "2026-10-22T05:10:00", [("10:00", 1), ("14:10", 2)]),
        # US 10-23(EDT): 10:00 ET = 14:00Z = 23:00 KST, 11:00 ET = 00:00 KST(다음 날), 13:00 ET = 02:00 KST, 14:00 ET = 03:00 KST
        "s1": st("US", "IDX", "2026-10-23T14:00:00", idx=-1.5),
        "s2": st("US", "IDX", "2026-10-23T16:55:00", idx=0.2),
        "u1": st("US", "U", "2026-10-23T14:00:00", [("23:00", 20)]),
        "u2": st("US", "U", "2026-10-23T15:10:00", [("23:57", 22)]),   # [23:55, 00:00] 창 — 자정 앞 봉
        "u3": st("US", "U", "2026-10-23T18:00:00", [("02:00", 30), ("03:00", 27)]),
        # US 11-02(EST): 10:00 ET = 15:00Z. 14:00Z 판단(09:00 ET)은 목록 밖
        "s3": st("US", "IDX", "2026-11-02T15:00:00", idx=-4.0),
        "v1": st("US", "V", "2026-11-02T16:00:00", [("00:00", 40), ("01:00", 44)]),
        "v2": st("US", "V2", "2026-11-02T16:00:00", [("00:00", 40), ("01:00", 44)]),
    }

    def jd(sym, mkt, at, p):
        return {"id": sym + at, "at": z(at), "market": mkt, "symbol": sym, "p": p, "base_price": 1.0, "digest": "-"}

    j2 = [jd("X", "KR", "2026-10-23T01:00:00", 0.7), jd("Y", "KR", "2026-10-23T01:00:00", 0.2),
          jd("Z", "KR", "2026-10-23T01:00:00", 0.3), jd("W", "KR", "2026-10-23T00:50:00", 0.9),
          jd("W2", "KR", "2026-10-23T01:10:00", 0.9),
          jd("X", "KR", "2026-10-26T01:00:00", 0.1), jd("X", "KR", "2026-10-22T01:00:00", 0.1),
          jd("U", "US", "2026-10-23T14:00:00", 0.65), jd("V", "US", "2026-11-02T15:00:00", 0.1),
          jd("V2", "US", "2026-11-02T14:00:00", 0.1)]
    receipts = {("KR", "2026-10-23"): {"Y": [{"time": "2026-10-23T14:08:00+09:00", "close": 55}]}}
    types = {"X": "ETF", "Y": "ETN", "U": "FOREIGN_STOCK", "Q": "WEIRD"}
    trades, missing = d2_trades(j2, states, receipts, types)
    got = {(t["market"], t["entry"], t["date"], t["symbol"]): t for t in trades}
    c_kr, c_us = COST_RT["KR"], COST_RT["US"]
    # KR X: 10:00 진입 100 → 14:10 121, 13:00 진입 110 → 121. ETF, 신호(p 0.7). 지수 10:00=-3.5(B1), 13:00=-0.5(차이 5분)
    x10, x13 = got[("KR", "10:00", "2026-10-23", "X")], got[("KR", "13:00", "2026-10-23", "X")]
    assert abs(x10["net"] - (0.21 - c_kr)) < 1e-12 and x10["idx"] == -3.5 and x10["lag_min"] == 0
    assert abs(x13["net"] - (0.10 - c_kr)) < 1e-12 and x13["idx"] == -0.5 and x13["lag_min"] == 5
    assert x10["type"] == "ETF" and x10["signal"] and x13["signal"]  # 13:00 도 목록 회차 분류
    # KR Y: 09:57 대체 진입(state) + 영수증 14:08 청산, ETN, 비신호. 13:00 진입은 봉 없음 → 결측
    y10 = got[("KR", "10:00", "2026-10-23", "Y")]
    assert abs(y10["net"] - (0.10 - c_kr)) < 1e-12 and y10["src"] == ("state", "receipt") and y10["type"] == "ETN"
    assert not y10["signal"]
    # Z 는 청산 결측(미분류), W 는 09:50 회차라 목록 밖, 10-22 는 창 밖, 10-26 은 지수 차이 초과
    assert ("KR", "10:00", "2026-10-23", "Z") not in got and ("KR", "10:00", "2026-10-23", "W") not in got
    assert not any(k[3] == "W2" for k in got)  # 10:10 회차는 목록 회차가 아님
    assert not any(k[2] in ("2026-10-22", "2026-10-26") for k in got)
    assert missing == {"KR-10:00:exit_missing": 1, "KR-13:00:entry_missing": 2,
                       "KR-10:00:index_missing_dates": 1, "KR-13:00:index_missing_dates": 1,
                       "US-13:00:index_missing_dates": 1}, missing
    assert d2_type("Z", types) == "미분류" and d2_type("Q", types) == "미분류" and d2_type("U", types) == "STOCK"
    # US U(EDT): 10:00 ET 23:00 KST 진입 20 → 11:00 ET 창의 23:57 봉 22(자정 앞), 13:00 ET 30 → 14:00 ET 27
    u10, u13 = got[("US", "10:00", "2026-10-23", "U")], got[("US", "13:00", "2026-10-23", "U")]
    assert abs(u10["net"] - (0.10 - c_us)) < 1e-12 and u10["idx"] == -1.5 and u10["signal"]
    assert abs(u13["net"] - (-0.10 - c_us)) < 1e-12 and u13["idx"] == 0.2 and u13["lag_min"] == 5
    # US V(EST): 10:00 ET = 15:00Z 회차만 목록. V2(14:00Z = 09:00 EST)는 목록 밖
    assert abs(got[("US", "10:00", "2026-11-02", "V")]["net"] - (0.10 - c_us)) < 1e-12
    assert not any(k[3] == "V2" for k in got)
    # 구간 경계와 판정·상관
    assert [d2_bin(v) for v in (-3.0, -2.9999, -1.0, -0.0001, 0.0, 1.0)] == [
        D2_BINS[0], D2_BINS[1], D2_BINS[1], D2_BINS[2], D2_BINS[3], D2_BINS[3]]
    assert d2_verdict({D2_BINS[0]: [0.02] * 5, D2_BINS[2]: [0.01] * 5}) == "SUPPORTED"
    assert d2_verdict({D2_BINS[0]: [0.01] * 5, D2_BINS[2]: [0.01] * 5}) == "NOT_SUPPORTED"
    assert d2_verdict({D2_BINS[0]: [0.02] * 4, D2_BINS[2]: [0.01] * 9}) == "INSUFFICIENT"
    assert d2_verdict({D2_BINS[0]: [0.02] * 9}) == "INSUFFICIENT"
    assert spearman([1, 2, 3], [3, 2, 1]) == -1.0 and spearman([1, 2], [1, 2]) is None
    assert abs(spearman([1, 1, 2], [1, 2, 3]) - 0.8660254037844387) < 1e-12
    assert spearman([1, 1, 1], [1, 2, 3]) is None
    # 창 끝 전 = 중간 집계 표시, 뒤 = 최종
    lines = []
    r = evaluate_d2(j2, states, receipts, types, z("2026-12-24T18:59:00"), out=lines.append)
    assert "중간 집계(서술용, 판정 아님)" in lines[0]
    assert r["KR-10:00"]["verdict"] is None and r["KR-10:00"]["interim"] == "INSUFFICIENT"
    assert any(s.startswith("   2026-10-23 지수 -3.50% 차이 0분 n=2") for s in lines), lines
    assert any("— 중간 집계(판정 아님)" in s for s in lines)
    lines = []
    r = evaluate_d2(j2, states, receipts, types, D2_FINAL_AFTER, out=lines.append)
    assert r["KR-10:00"]["verdict"] == "INSUFFICIENT" and r["KR-10:00"]["interim"] is None
    assert "최종 판정" in lines[0] and not any("— 중간 집계(판정 아님)" in s for s in lines)
    assert index_pct({"market": "KR", "market_context": {"indices": [{"symbol": "KOSDAQ", "change_today_pct": 1},
                                                                     {"symbol": "KOSPI", "change_today_pct": -2}]}}) == -2.0
    assert index_pct({"market": "US", "market_context": {"major_indices": [{"code": "SPX.CBI",
                                                                            "change_pct_vs_base": 0.5}]}}) == 0.5
    assert index_pct({"market": "US", "market_context": {}}) is None
    assert index_pct({"market": "KR", "market_context": "x"}) is None
    assert index_pct({"market": "KR", "market_context": {"indices": [{"symbol": "KOSPI", "change_today_pct": "n/a"}]}}) is None
    assert index_pct({"market": "US", "market_context": {"major_indices": None}}) is None
    # 같은 회차 중복 판단은 시각 첫 행(원장 순서 무관), 목록 없는 날은 세어 보고
    dup = [jd("X", "KR", "2026-10-23T01:05:00", 0.1), jd("X", "KR", "2026-10-23T01:00:00", 0.7)]
    t2, m2 = d2_trades(dup + [jd("Q", "KR", "2026-10-27T00:50:00", 0.1)], states, {}, {})
    assert all(t["signal"] for t in t2 if t["symbol"] == "X") and m2.get("KR:no_list_dates") == 1, m2
    # 유형 영수증: 평면 맵(문서 7절)과 {"types": …} 래퍼 둘 다, 파일 없으면 빈 값(전부 미분류)
    import tempfile
    with tempfile.TemporaryDirectory() as tmp:
        assert d2_load_receipts(tmp) == ({}, {})
        tpath = os.path.join(tmp, "security-types.json")
        for body in ({"X": "ETF", "fetched_at": "2026-10-23T06:00:00Z", "calls": 1}, {"types": {"X": "ETF"}, "calls": 1}):
            with open(tpath, "w", encoding="utf-8") as fh:
                json.dump(body, fh)
            assert d2_type("X", d2_load_receipts(tmp)[1]) == "ETF"

    # a230: 창 끝 경계 — 12-24 세션은 안, 12-25 세션은 밖(d2_trades). 위 픽스처와 섞지 않고 따로 돌림(위 missing 단언 보존).
    # KR 10:00 KST = 01:00Z, US 10:00 EST = 15:00Z(목록 회차). 세션 날짜 = UTC 날짜.
    edge_states, edge_j2 = {}, []
    for day in ("2026-12-24", "2026-12-25"):
        n = day[-2:]
        edge_states.update({
            f"ki{n}": st("KR", "IDX", f"{day}T01:00:00", idx=-4.0),
            f"kb{n}": st("KR", "K", f"{day}T05:10:00", [("10:00", 100), ("14:10", 110)]),
            f"ui{n}": st("US", "IDX", f"{day}T15:00:00", idx=-4.0),
            # US 라벨(KST): 10:00 ET = 다음 날 00:00 KST, 11:00 ET = 01:00 KST(d2_label_time 이 다음 날로 넘김)
            f"ub{n}": st("US", "S", f"{day}T16:10:00", [("00:00", 40), ("01:00", 44)]),
        })
        edge_j2 += [jd("K", "KR", f"{day}T01:00:00", 0.7), jd("S", "US", f"{day}T15:00:00", 0.7)]
    t3, m3 = d2_trades(edge_j2, edge_states, {}, {})
    # <=→< 이면 12-24 거래가 빠지고, 창을 넓히면 12-25 거래·결측이 섞임
    assert {(t["market"], t["entry"], t["date"], t["symbol"]) for t in t3} == {
        ("KR", "10:00", "2026-12-24", "K"), ("US", "10:00", "2026-12-24", "S")}, ("끝 거래", t3)
    assert all(abs(t["net"] - (0.10 - COST_RT[t["market"]])) < 1e-12 for t in t3), ("끝 거래", t3)
    # 13:00 진입은 지수 결측으로 빠짐(관측이 10:00 회차뿐 — 3시간 전) — exit_missing 규칙은 이 시험 범위 밖. 12-24 하루치만 세어야 함
    assert m3 == {"KR-13:00:index_missing_dates": 1, "US-13:00:index_missing_dates": 1}, ("끝 결측", m3)
    # 창 끝은 시각(D2_FINAL_AFTER 19:00Z)이 아니라 UTC 날짜임: 12-24 US 18:59 ET(23:59:59Z) 행도 「프로브가 돈 날」로 셈.
    # 목록 회차가 아닌 행이라 거래는 없고 결측(no_list_dates)으로만 드러남. 바로 다음 순간(12-25 00:00Z)은 밖.
    t4, m4 = d2_trades([jd("S", "US", "2026-12-24T23:59:59", 0.7), jd("S", "US", "2026-12-25T00:00:00", 0.7)],
                       edge_states, {}, {})
    assert t4 == [] and m4 == {"US:no_list_dates": 1}, ("늦은 행 결측", t4, m4)
    # 12-25 00:00Z 행 하나만이면 거래 · 결측 모두 0 — 세션 날짜가 시장 현지 날짜(ET 12-24 19:00)로 바뀌면 창 안으로 들어와 걸림
    t5 = d2_trades([jd("S", "US", "2026-12-25T00:00:00", 0.7)], edge_states, {}, {})
    assert t5 == ([], {}), ("자정 뒤 행 밖", t5)

    # a230: in_d2(compare 가드)의 두 경계. 안쪽 시각의 낯선 판본·두 출처 겹침은 종료, 바깥 시각만이면 진행.
    # 시작 경계도 함께 둠 — 기존 compare 픽스처(d2_compare_self_test)에는 10-22·10-23 행이 없어 in_d2 시작 비교를 아무도 안 잼.
    # UTC 자정 양옆(23:59:59Z / 00:00:00Z) 쌍은 「창 = UTC 날짜」를 고정함 — 시각 기준(19:00Z 미만 등)으로 바뀌면 걸림.
    def guard(cmp_rows, legacy_j2, lines=None):
        """compare 원장을 임시 파일로 써서 d2_add_compare 를 돌림. 반환: SystemExit 문구, 종료 안 하면 None."""
        with tempfile.TemporaryDirectory() as root:
            os.makedirs(os.path.join(root, "states"))
            led = os.path.join(root, "ledger.jsonl")
            with open(led, "w", encoding="utf-8") as fh:
                fh.write("".join(json.dumps(r) + "\n" for r in cmp_rows))
            try:
                d2_add_compare(legacy_j2, {}, led, os.path.join(root, "states"),
                               out=(lambda s: None) if lines is None else lines.append)
            except SystemExit as e:
                return str(e.code)
            return None

    def crow(i, at, mkt, rev):
        return {"kind": "judgment", "question_id": J2, "id": i, "at": at + "Z", "market": mkt, "symbol": i, "p": 0.1,
                "base_price": 1.0, "state_digest": "sha256:" + i, "state_rev": rev}

    base_row = crow("base", "2026-11-03T01:00:00", "KR", "a128-s3")  # 창 한가운데 a128-s3 행 — 0행 가드에 안 걸리게 함
    for mkt, inside, outside in (("KR", "2026-12-24T01:00:00", "2026-12-25T01:00:00"),
                                 ("US", "2026-12-24T15:00:00", "2026-12-25T15:00:00"),
                                 ("US", "2026-12-24T23:59:59", "2026-12-25T00:00:00"),
                                 ("KR", "2026-10-23T01:00:00", "2026-10-22T01:00:00"),
                                 ("US", "2026-10-23T15:00:00", "2026-10-22T15:00:00"),
                                 ("US", "2026-10-23T00:00:00", "2026-10-22T23:59:59")):
        odd_in = guard([base_row, crow("odd", inside, mkt, "a128-s4")], [])
        assert odd_in is not None and "a128-s4" in odd_in, ("판본 안", inside, mkt, odd_in)
        assert guard([base_row, crow("odd", outside, mkt, "a128-s4")], []) is None, ("판본 밖", outside, mkt)
        for at, stop in ((inside, True), (outside, False)):
            both = guard([base_row, crow("c", at, mkt, "a128-s3")], [jd("L", mkt, at, 0.1)])
            assert (both is not None) == stop, ("겹침", at, mkt, both)
            assert not stop or ("D2 입력 겹침" in both and f"('{mkt}', '{at[:10]}')" in both), ("겹침", both)
    # 출처 줄(summary)도 같은 창 — 겹침 없는 12-24 늦은 US 행은 세고 12-25 자정 행은 안 셈(집계 수치가 아닌 출처 줄만 봄)
    lines = []
    assert guard([base_row, crow("u24", "2026-12-24T23:59:59", "US", "a128-s3"),
                  crow("u25", "2026-12-25T00:00:00", "US", "a128-s3")], [], lines) is None, ("출처 줄", lines)
    want = ("compare(state_rev=a128-s3) J2 2건 · KR 시장-날짜 1개(마지막 2026-11-03) / "
            "US 시장-날짜 1개(마지막 2026-12-24);")
    assert len(lines) == 1 and want in lines[0], ("출처 줄", lines)


def d2_compare_self_test():
    """D2 compare 입력(a181) 합성 픽스처. 판정 경로(main --d2)를 통째로 돌려 출력·종료로 단언함.

    함수를 직접 부르지 않고 main 을 거치는 이유: 편집 전 스크립트에서도 같은 시험이 돌아
    「compare 를 안 읽고 legacy 만으로 조용히 집계함」이라는 결함 자체로 실패해야 RED 가 되기 때문임.
    시나리오마다 실패 이유를 모아 한 번에 보고함 — 첫 실패만 보이면 나머지 갈래의 상태를 모름.
    """
    import contextlib
    import io
    import tempfile

    def row(i, at, sym, p, dig, rev="a128-s3", q=J2, market="KR"):
        r = {"kind": "judgment", "question_id": q, "id": i, "at": at, "market": market, "symbol": sym, "p": p,
             "base_price": 1.0, "state_digest": "sha256:" + dig}
        return {**r, "state_rev": rev} if rev else r

    def label(jid, ret):
        return {"kind": "label", "judgment_id": jid, "realized_return": ret}

    def state(sym, obs, bars, idx, market="KR"):
        return {"market": market, "symbol": sym, "observed_at": obs, "minutes_since_open": 60,
                "change_pct_vs_reference": 0.0,
                "intraday": {"bars_1m": [{"t": t, "o": c, "h": c, "l": c, "c": c, "v": 1} for t, c in bars]},
                "market_context": {"indices": [{"symbol": "KOSPI", "change_today_pct": idx}]}}

    def put(root, rows, bodies):
        os.makedirs(os.path.join(root, "states"))
        with open(os.path.join(root, "ledger.jsonl"), "w", encoding="utf-8") as fh:
            fh.write("".join(json.dumps(r) + "\n" for r in rows))
        for dig, body in bodies.items():
            with open(os.path.join(root, "states", dig + ".json"), "w", encoding="utf-8") as fh:
                json.dump(body, fh)
        return os.path.join(root, "ledger.jsonl"), os.path.join(root, "states")

    old_at, new_at = "2026-10-30T01:00:00Z", "2026-11-03T01:00:00Z"   # 둘 다 KST 10:00 = 목록 회차
    # legacy: state_rev 가 없거나 a128-s3 가 아니어도 지금처럼 전부 읽어야 함(편집 전 결과 유지)
    legacy_rows = [row("L1", old_at, "L", 0.7, "l1", rev=None), row("L2", old_at, "L2", 0.1, "l2", rev="a128-s2")]
    legacy_states = {"l1": state("L", old_at, [("10:00", 10), ("14:10", 11)], -1.0),
                     "l2": state("L2", old_at, [("10:00", 20), ("14:10", 20)], -1.0)}
    # compare: 같은 회차에 initial 행을 a128-s3 행보다 먼저 둠 — state_rev 거름이 빠지면 첫 행 p 0.1 이 뽑혀 신호가 뒤집힘.
    # initial state(i1)는 더 늦게 관측했고 종가 999 라 digest 거름이 빠지면 build_bars 가 그 봉을 골라 순수익이 바뀜.
    # J1 질문 행(J)은 들어오면 날짜 줄의 n 이 늘어남.
    # 출처 줄용 a128-s3 행: K2(KR 11-04)·U1(US 11-05)는 창 안이지만 목록 회차가 아니라(KST 12:00 · ET 13:00) 거래가 안 생김 —
    # KR 날짜가 둘이라 「마지막」이 max 인지, US 가 따로 세어지는지 가림. X(12-28)는 창 밖이라 출처 줄 건수에서 빠져야 함.
    late_kr, late_us, outside = "2026-11-04T03:00:00Z", "2026-11-05T18:00:00Z", "2026-12-28T01:00:00Z"
    compare_rows = [row("I", new_at, "N", 0.1, "i1", rev="initial-fields-v1"), row("S", new_at, "N", 0.7, "s1"),
                    row("J", new_at, "J", 0.9, "j1", q="j1_up_within_horizon"),
                    row("K2", late_kr, "K2", 0.9, "k2"), row("U1", late_us, "U1", 0.9, "u1", market="US"),
                    row("X", outside, "X", 0.9, "x1")]
    compare_states = {"i1": state("N", "2026-11-03T01:05:00Z", [("10:00", 999), ("14:10", 999)], -9.0),
                      "s1": state("N", new_at, [("10:00", 30), ("14:10", 33)], -2.0),
                      "j1": state("J", new_at, [("10:00", 50), ("14:10", 50)], -2.0),
                      "k2": state("K2", late_kr, [], -2.0), "u1": state("U1", late_us, [], 0.0, market="US"),
                      "x1": state("X", outside, [], -2.0)}
    labels = [label("I", 0.5), label("S", -0.5), label("M", 0.25), label("J", 0.125)]
    # 알려진 판본({a128-s3, initial-fields-v1}) 밖 compare J2 — 이름이 바뀐 판본(a128-s4)·state_rev 없는 행(M)
    renamed_rows = [row("S", new_at, "N", 0.7, "s1"), row("R1", new_at, "R1", 0.9, "r1", rev="a128-s4"),
                    row("R2", late_kr, "R2", 0.9, "r2", rev="a128-s4")]
    missing_rev_rows = compare_rows + [row("M", new_at, "M", 0.9, "m1", rev=None)]
    # gstack G1: 창 끝 뒤(12-28) 의 낯선 판본·state_rev 없는 행과 그날의 두 출처 겹침은 「창 끝 뒤 한 번 판정」을 멈추면 안 됨
    late_odd_rows = compare_rows + [row("Z1", outside, "Z1", 0.9, "z1", rev="a128-s4"),
                                    row("Z2", outside, "Z2", 0.9, "z2", rev=None)]
    # gstack n7: 해시할 수 없는 state_rev(list) 도 TypeError 가 아니라 경로·값 문구로 멈춰야 함
    unhashable_rows = compare_rows + [row("H", new_at, "H", 0.9, "h1", rev=["a128-s3"])]
    # gstack G2: 깨진 state(b1)·없는 state(q1)·잘린 마지막 줄을 각각 하나씩 — 출처 줄이 0 이 아닌 값을 따로 세는지
    holes_rows = compare_rows + [row("B", late_kr, "B", 0.9, "b1"), row("Q", late_kr, "Q", 0.9, "q1")]

    with tempfile.TemporaryDirectory() as tmp:
        legacy = put(os.path.join(tmp, "legacy"), legacy_rows, legacy_states)
        compare = put(os.path.join(tmp, "compare"), compare_rows + labels, compare_states)
        compare_nolabel = put(os.path.join(tmp, "compare-nolabel"), compare_rows, compare_states)
        renamed = put(os.path.join(tmp, "renamed"), renamed_rows, {"s1": compare_states["s1"]})
        missing_rev = put(os.path.join(tmp, "missing-rev"), missing_rev_rows, compare_states)
        late_odd = put(os.path.join(tmp, "late-odd"), late_odd_rows, compare_states)
        # legacy 에 창 끝 뒤 KR 12-28 행(LX) — compare 의 X(KR 12-28)와 창 밖에서만 겹침
        late_overlap = put(os.path.join(tmp, "late-overlap"),
                           legacy_rows + [row("LX", outside, "LX", 0.2, "lx", rev=None)], legacy_states)
        unhashable = put(os.path.join(tmp, "unhashable"), unhashable_rows, compare_states)
        holes = put(os.path.join(tmp, "holes"), holes_rows, compare_states)
        with open(os.path.join(holes[1], "b1.json"), "w", encoding="utf-8") as fh:
            fh.write("{깨짐")
        with open(holes[0], "a", encoding="utf-8") as fh:
            fh.write('{"kind": "judg')   # 프로브가 쓰는 중인 마지막 줄
        only_initial = put(os.path.join(tmp, "only-initial"), compare_rows[:1] + labels[:1], {"i1": compare_states["i1"]})
        overlap = put(os.path.join(tmp, "overlap"), legacy_rows + [row("O", new_at, "O", 0.2, "o1", rev=None)],
                      {**legacy_states, "o1": state("O", new_at, [("10:00", 1), ("14:10", 1)], -2.0)})
        kr_at, us_at = "2026-10-20T00:30:00Z", "2026-10-20T14:00:00Z"   # --calibrate-x 는 표본 내 창 안 KR·US 판단이 있어야 돎
        calib = put(os.path.join(tmp, "calib"),
                    [row("CK", kr_at, "K", 0.7, "c1"), row("CU", us_at, "U", 0.7, "c2", market="US")],
                    {"c1": state("K", kr_at, [], 0.0), "c2": state("U", us_at, [], 0.0, market="US")})
        absent = os.path.join(tmp, "absent")
        # a232: legacy 원장에 알려진 판본({None, a128-s2, a128-s3}) 밖 J2 두 행 — 어느 명령이든 집계 없이 경로 · 값 · 수로 멈춰야 함.
        # 같은 판본의 J1 행만이면 판본 census(J2) 밖이라 지금처럼 돎.
        legacy_new_rev = put(os.path.join(tmp, "legacy-new-rev"),
                             legacy_rows + [row("L5", old_at, "L5", 0.9, "l5", rev="a128-s5"),
                                            row("L6", old_at, "L6", 0.9, "l6", rev="a128-s5")], legacy_states)
        # 빈 문자열 · 옛 이름 밖 판본(a128-s4)도 알려진 판본이 아님 — 집합에 잘못 들어가면 걸리게(적대 리뷰 1차 G-d)
        legacy_odd_revs = put(os.path.join(tmp, "legacy-odd-revs"),
                              legacy_rows + [{**row("L8", old_at, "L8", 0.9, "l8", rev=None), "state_rev": ""},   # row() 는 빈 판본을 빼므로 직접 넣음
                                             row("L9", old_at, "L9", 0.9, "l9", rev="a128-s4")], legacy_states)
        # 해시할 수 없는 값(list)도 TypeError 가 아니라 경로 · repr 값 · 수로 멈춰야 함(gstack #5 — compare 가드 n7 과 같은 모양)
        legacy_unhashable_rev = put(os.path.join(tmp, "legacy-unhashable-rev"),
                                    legacy_rows + [row("LH", old_at, "LH", 0.9, "lh", rev=["a128-s3"])], legacy_states)
        legacy_new_rev_j1 = put(os.path.join(tmp, "legacy-new-rev-j1"),
                                legacy_rows + [row("L7", old_at, "L7", 0.9, "l7", rev="a128-s5", q="j1_up_within_horizon")],
                                legacy_states)

        def run(argv, leg=legacy, cmp=compare):
            """전역 경로를 픽스처로 바꿔 main 을 돌림. 반환: (종료 코드 또는 SystemExit 문구, stdout)."""
            g = globals()
            keys = ("LEDGER", "STATES", "D2_COMPARE_LEDGER", "D2_COMPARE_STATES", "d2_load_receipts")
            saved = {k: g.get(k) for k in keys}
            g.update(LEDGER=leg[0], STATES=leg[1], D2_COMPARE_LEDGER=cmp[0], D2_COMPARE_STATES=cmp[1],
                     d2_load_receipts=lambda: ({}, {}))
            buf = io.StringIO()
            try:
                with contextlib.redirect_stdout(buf):
                    try:
                        res = main(argv)
                    except SystemExit as e:
                        res = str(e.code)
            finally:
                for k, v in saved.items():
                    if v is None:
                        g.pop(k, None)
                    else:
                        g[k] = v
            return res, buf.getvalue()

        def refused(argv, want, **kw):
            """fail-closed 종료여야 하고 문구에 want 가 모두 있어야 함. 집계로 끝나면 결함임."""
            res, text = run(argv, **kw)
            assert isinstance(res, str), f"종료하지 않고 rc={res} 로 집계함(legacy 만으로 조용히 진행)"
            for w in want:
                assert w in res, (w, res)
            assert "=== D2" not in text, "종료 전에 D2 집계를 출력함"

        def a_ledger_absent():
            refused(["--d2"], [absent], cmp=(absent, compare[1]))

        def a_states_absent():
            refused(["--d2"], [absent], cmp=(compare[0], absent))

        def a_ledger_is_dir():
            # 원장 자리에 폴더 — 「있음」이 아니라 「파일임」을 봐야 함
            refused(["--d2"], [compare[1]], cmp=(compare[1], compare[1]))

        def a_states_is_file():
            refused(["--d2"], [compare[0]], cmp=(compare[0], compare[0]))

        def f_unknown_state_rev():
            # a128-s3 행이 남아 있어도 낯선 판본이 섞이면 멈춰야 함(0행 가드는 이 경우를 못 잡음)
            refused(["--d2"], ["a128-s4", renamed[0]], cmp=renamed)

        def f_missing_state_rev():
            refused(["--d2"], ["None", missing_rev[0]], cmp=missing_rev)
            # 로더 자체도 state_rev 없는 행을 a128-s3 로 치지 않음(집합 가드 뒤의 거름)
            assert {j["id"] for j in load_ledger(missing_rev[0], state_rev="a128-s3")[0]} == {"S", "K2", "U1", "X"}

        def b_no_a128s3_rows():
            refused(["--d2"], [only_initial[0]], cmp=only_initial)

        def c_overlap():
            refused(["--d2"], ["KR", "2026-11-03"], leg=overlap)

        def d_only_a128s3_and_its_state():
            res, text = run(["--d2"])
            assert res == 0, res
            # 10-30 은 legacy 두 행(L +9.5%, L2 -0.5%), 11-03 은 compare a128-s3 한 행(N 30→33 = +9.5%)뿐이어야 함
            for want in ("   2026-10-30 지수 -1.00% 차이 0분 n=2 날짜 평균 +4.50%",
                         "   2026-11-03 지수 -2.00% 차이 0분 n=1 날짜 평균 +9.50%",
                         # N 은 a128-s3 행의 p 0.7 로 신호여야 함(initial 행 p 0.1 이 섞이면 비신호가 됨)
                         "     신호/미분류: n=2 ", "     비신호/미분류: n=1 "):
                assert want in text, f"출력에 없음: {want!r}"

        def e_source_counts_line():
            res, text = run(["--d2"])
            lines = [s for s in text.splitlines() if s.startswith("D2 입력 출처")]
            # 줄 전체를 단언 — 창 거름(X 제외)·시장별 분리·「마지막」= 가장 늦은 날짜·state 수까지 함께 고정함
            assert lines == ["D2 입력 출처(창 안): "
                             "legacy J2 2건 · KR 시장-날짜 1개(마지막 2026-10-30) / US 시장-날짜 0개(마지막 -); "
                             "compare(state_rev=a128-s3) J2 3건 · KR 시장-날짜 2개(마지막 2026-11-04) / "
                             "US 시장-날짜 1개(마지막 2026-11-05); "
                             "compare state 4개(미적재 0, 읽기 실패 0), compare 잘린 마지막 줄 0"], lines

        # 창 안의 같은 모양(f_unknown_state_rev·f_missing_state_rev·c_overlap)은 종료 — 창 밖은 집계까지 가야 함
        def g1_outside_window_odd_rev_does_not_stop():
            res, text = run(["--d2"], cmp=late_odd)
            assert res == 0 and "=== D2" in text, res

        def g1_outside_window_overlap_does_not_stop():
            res, text = run(["--d2"], leg=late_overlap)
            assert res == 0 and "=== D2" in text, res

        def g2_source_line_counts_holes():
            res, text = run(["--d2"], cmp=holes)
            assert res == 0, res
            want = "compare state 4개(미적재 1, 읽기 실패 1), compare 잘린 마지막 줄 1"
            lines = [s for s in text.splitlines() if s.startswith("D2 입력 출처")]
            assert len(lines) == 1 and lines[0].endswith(want), lines

        def n7_unhashable_state_rev():
            refused(["--d2"], ["['a128-s3']", unhashable[0]], cmp=unhashable)

        def n1_labels_do_not_mix():
            # D2 집계는 라벨을 쓰지 않음 — compare 라벨이 있든 없든 --d2 출력이 같아야 함
            assert run(["--d2"]) == run(["--d2"], cmp=compare_nolabel)
            # 로더도 a128-s3 판단의 라벨만 돌려줌 — 다른 프로필 라벨이 나중 소비자에게 새지 않게
            assert load_ledger(compare[0], state_rev="a128-s3")[1] == {"S": -0.5}
            # 인자 없는 호출(기존 소비자)은 지금처럼 라벨 전부
            assert load_ledger(compare[0])[1] == {"I": 0.5, "S": -0.5, "M": 0.25, "J": 0.125}

        def l_legacy_unknown_state_rev_stops_every_command():
            for argv in (["--window", "in-sample"], ["--calibrate-x"], ["--d2"]):
                res, text = run(argv, leg=legacy_new_rev)
                assert isinstance(res, str), (argv, f"종료하지 않고 rc={res} 로 집계함(legacy 판본을 섞음)")
                for w in ("'a128-s5' 2행", legacy_new_rev[0]):
                    assert w in res, (argv, w, res)
                assert text == "", (argv, "종료 전에 출력함", text)
            res, text = run(["--window", "in-sample"], leg=legacy_odd_revs)
            assert isinstance(res, str) and "'' 1행" in res and "'a128-s4' 1행" in res and text == "", (res, text)

        def l_legacy_unhashable_state_rev():
            res, text = run(["--window", "in-sample"], leg=legacy_unhashable_rev)
            assert isinstance(res, str), f"종료하지 않고 rc={res} 로 집계함"
            assert "['a128-s3'] 1행" in res and legacy_unhashable_rev[0] in res and text == "", (res, text)

        def l_legacy_known_revs_and_j1_do_not_stop():
            res, text = run(["--d2"], leg=legacy_new_rev_j1)
            assert res == 0 and "=== D2" in text, res

        def window_and_calibrate_ignore_compare():
            res, text = run(["--window", "in-sample"], cmp=(absent, absent))
            assert res == 0 and "compare" not in text, (res, text)
            res, text = run(["--calibrate-x"], leg=calib, cmp=(absent, absent))
            assert res == 0 and "compare" not in text, (res, text)

        fails = []
        for check in (a_ledger_absent, a_states_absent, a_ledger_is_dir, a_states_is_file, f_unknown_state_rev,
                      f_missing_state_rev, b_no_a128s3_rows, c_overlap, d_only_a128s3_and_its_state,
                      e_source_counts_line, g1_outside_window_odd_rev_does_not_stop,
                      g1_outside_window_overlap_does_not_stop, g2_source_line_counts_holes,
                      n7_unhashable_state_rev, n1_labels_do_not_mix, window_and_calibrate_ignore_compare,
                      l_legacy_unknown_state_rev_stops_every_command, l_legacy_unhashable_state_rev,
                      l_legacy_known_revs_and_j1_do_not_stop):
            try:
                check()
            except Exception as e:  # 시나리오별 이유를 모음 — 문구가 RED 의 증거임
                fails.append(f"{check.__name__}: {type(e).__name__}: {str(e)[:300]}")
        assert not fails, "D2 compare 시나리오 실패:\n" + "\n".join(fails)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    g = ap.add_mutually_exclusive_group(required=True)
    g.add_argument("--window", choices=["in-sample", "out-of-sample"])
    g.add_argument("--self-test", action="store_true")
    g.add_argument("--calibrate-x", action="store_true")
    g.add_argument("--d2", action="store_true")
    a = ap.parse_args(argv)
    if a.self_test:
        self_test()
        return 0
    seen = []
    j2, labels, skipped = load_ledger(LEDGER, seen=seen)
    legacy_rev_guard(LEDGER, seen)
    states, unreadable = load_states(STATES)
    print(f"원장 J2 {len(j2)}건, 라벨 {len(labels)}건, 잘린 마지막 줄 {skipped}, "
          f"state {len(states)}개(읽기 실패 {unreadable})")
    if a.calibrate_x:
        calibrate_x(j2, states)
        return 0
    if a.d2:
        j2, states = d2_add_compare(j2, states, D2_COMPARE_LEDGER, D2_COMPARE_STATES)
        receipts, types = d2_load_receipts()
        evaluate_d2(j2, states, receipts, types, dt.datetime.now(dt.timezone.utc))
        return 0
    evaluate(j2, labels, states, a.window)
    return 0


if __name__ == "__main__":
    sys.exit(main())
