#!/usr/bin/env python3
"""a240 시험 하네스 — 감사보고서 「강조사항 등」 글을 로컬 모델이 읽어 낸 판정을 사람 라벨과 맞대 채점함.

사전 등록(design.md D1~D6)의 값을 그대로 옮긴 것이고, 등급만 내며 채택 판단은 사람이 함.
표준 라이브러리만 씀 · 생산 코드 import 0 · 모델 호출은 http://127.0.0.1 뿐.

명령:
  keyword --labels <jsonl>                         ③ 칸(키워드 규칙 두 벌) 재현 — 적힌 값과 어긋나면 rc 1
  run --labels … --model … --expect-digest … --think on|off --run-id … --out-anon … --out-raw …
                                                   채점 실행 — 미측정이면 rc 3
  smoke --model … --think on|off                   지어낸 글로 배관 점검(라벨 파일을 받지 않음)
rc: 0 정상 · 1 키워드 불일치 · 2 인자 · 경로 · 호스트 거부 · 3 미측정
run · smoke 는 건당 시한을 넘긴 건이 나오거나 SIGINT · SIGTERM 을 받으면 거기서 멈추고 미측정(rc 3).
시한은 요청 전체(연결 ~ 본문 끝)에 SIGALRM 으로 걸림 · 정리(모델 내림) · 결과 저장 중에 온 SIGINT · SIGTERM 은 무시함.
"""

from __future__ import annotations

import argparse
import hashlib
import http.client
import json
import os
import re
import signal
import sys
import time
import unicodedata
import urllib.error
import urllib.request
from datetime import datetime
from pathlib import Path

# design D2 시스템 글 전문 — 시험이 design.md 의 ```text 블록과 글자 단위로 같은지 단언함
SYSTEM_PROMPT = """너는 한국 상장회사 사업보고서의 감사의견 표에서 「강조사항 등」 칸에 적힌 글 한 편을 읽고, 아래 정의에 따라 판정한다.

발동: 글이 이 회사(또는 그 임직원)에 대해 다음 중 하나가 실제로 발생했거나 진행 중이라고 말한다.
A. 횡령 · 배임 — 혐의 발생, 사실확인 공시, 고소, 공소, 유죄. 단, 전기 이전에 발생해 끝난 사건이 미수금 계상이나 재무제표 재작성으로만 언급되면 발동이 아니다.
B. 상장 관련 제재 — 상장폐지 사유 발생, 상장폐지 의결 · 결정 · 확정, 매매거래 정지, 상장적격성 실질심사 대상 지정, 개선기간 부여.
C. 계속기업 — 계속기업으로서의 존속능력에 관한 중요한 불확실성.

미발동: 위 A · B · C 가 글에 없다. 재무제표 재작성, 특수관계자 거래, 지급보증, 손상평가, 회계추정의 불확실성, 감사인의 책임에 관한 상투 문구, 「가능성」 만 말하는 가정, 「해당사항 없음」 은 미발동이다.

모름: 글이 각주 표시뿐이거나 잘려 있어 판정할 수 없다.

답은 JSON 한 개만 낸다: {"verdict": "발동" 또는 "미발동" 또는 "모름", "evidence_quote": "...", "reason": "..."}
evidence_quote 는 판정의 근거가 된 부분을 글에서 한 글자도 바꾸지 않고 그대로 옮긴 것이다. 요약하거나 고쳐 쓰지 않는다. reason 은 한 문장이다."""

VERDICTS = ("발동", "미발동", "모름")
DECIDED = ("발동", "미발동")
ANSWER_KEYS = ("verdict", "evidence_quote", "reason")
# 서버 JSON 스키마 강제(design D2 — verdict 는 세 값 enum, 세 키 필수)
ANSWER_FORMAT = {
    "type": "object",
    "properties": {
        "verdict": {"type": "string", "enum": list(VERDICTS)},
        "evidence_quote": {"type": "string"},
        "reason": {"type": "string"},
    },
    "required": list(ANSWER_KEYS),
}
TIMEOUT_S = 180  # 건당 시간 제한(design D4) — 시험은 이 상수를 줄여 씀
TEST_TIMEOUT_ENV = "A240_TEST_TIMEOUT_S"  # 프로세스 밖 시험만 씀 — 쓰이면 stderr 경고

BASE_WORDS = ("횡령", "배임", "상장폐지", "매매거래정지", "거래정지", "실질심사", "개선기간", "계속기업")
PLUS_WORDS = BASE_WORDS + ("상장적격성", "심사대상")

GRADE_REJECT = "불채택(문턱 미달)"
GRADE_UNDECIDED = "미결(근거 부족)"
STRATIFIED_NOTE = "층화 표본이므로 정확도를 실제 빈도로 환산하지 않는다."

LABEL_FIELDS = ("id", "stratum", "emphasis", "label", "ls1_on_opinion", "keyword_base", "keyword_plus")
DEFAULT_BASE = "http://127.0.0.1:11434"

# 배관 점검용 지어낸 글(실제 공시 문장 아님) — (꼴 이름, 글)
SMOKE_TEXTS = (
    ("발동 꼴", "가나다 주식회사는 당기 중 전 대표이사의 횡령 혐의로 고소를 제기하였으며, 그 결과는 아직 확정되지 않았습니다."),
    ("미발동 꼴", "재무제표에 대한 주석 12에서 설명하는 바와 같이, 회사는 특수관계자에게 지급보증을 제공하고 있습니다. 이 사항은 감사의견에 영향을 미치지 않습니다."),
    ("각주뿐 꼴", "(주석 7 참조)"),
    ("계속기업 꼴", "라마바 주식회사는 당기 영업손실이 발생하였고 유동부채가 유동자산을 초과하여 계속기업으로서의 존속능력에 유의적 의문을 제기할 만한 중요한 불확실성이 존재합니다."),
)


class UsageError(Exception):
    """인자 · 경로 · 호스트 거부(rc 2)."""


class Unmeasured(Exception):
    """서버에 닿지 못함 · 5xx 등 — 실행 전체를 「미측정」 으로 끝냄(rc 3)."""


# ---------------------------------------------------------------- 키워드 규칙


def norm(text: str) -> str:
    """NFKC 뒤 모든 공백 제거 — 「매매거래 정지」 · 줄바꿈 낀 꼴도 같은 낱말로 봄."""
    return "".join(unicodedata.normalize("NFKC", text).split())


def keyword_verdict(text: str, words) -> str:
    t = norm(text)
    return "발동" if any(norm(w) in t for w in words) else "미발동"


def keyword_stats(rows, words) -> dict:
    """사람 라벨이 발동 / 미발동인 줄(분모)에서 규칙의 TP · FP · FN · TN 을 셈."""
    s = {"tp": 0, "fp": 0, "fn": 0, "tn": 0, "wrong_ids": []}
    for r in rows:
        if r["label"] not in DECIDED:
            continue
        v = keyword_verdict(r["emphasis"], words)
        key = {("발동", "발동"): "tp", ("미발동", "발동"): "fp", ("발동", "미발동"): "fn", ("미발동", "미발동"): "tn"}[(r["label"], v)]
        s[key] += 1
        if v != r["label"]:
            s["wrong_ids"].append(r["id"])
    s["correct"] = s["tp"] + s["tn"]
    s["denominator"] = s["tp"] + s["fp"] + s["fn"] + s["tn"]
    return s


def keyword_mismatches(rows) -> list[str]:
    """파일에 적힌 keyword_base · keyword_plus 가 계산과 다른 줄 id(전체 줄)."""
    out = []
    for r in rows:
        if (keyword_verdict(r["emphasis"], BASE_WORDS) != r["keyword_base"]
                or keyword_verdict(r["emphasis"], PLUS_WORDS) != r["keyword_plus"]):
            out.append(r["id"])
    return out


# ---------------------------------------------------------------- 라벨 파일


def load_labels(path: str) -> tuple[list[dict], str]:
    """쓰는 칸만 골라 새 dict 로 옮김 — 다른 칸(corp · filing_id 등)은 어디로도 흘러가지 않음.

    오류 문구에는 줄 번호 · 칸 이름만 넣고 내용은 넣지 않음."""
    try:
        data = Path(path).read_bytes()
    except OSError as e:
        raise UsageError(f"라벨 파일을 읽지 못함: {e.strerror}") from None
    allowed = {"label": VERDICTS, "ls1_on_opinion": DECIDED, "keyword_base": DECIDED, "keyword_plus": DECIDED}
    try:
        lines = data.decode("utf-8").splitlines()
    except UnicodeDecodeError:
        raise UsageError("라벨 파일이 UTF-8 이 아님") from None
    rows, seen = [], set()
    for n, line in enumerate(lines, 1):
        if not line.strip():
            continue
        try:
            obj = json.loads(line)
        except ValueError:
            raise UsageError(f"라벨 파일 {n}번째 줄이 JSON 이 아님") from None
        if not isinstance(obj, dict) or any(not isinstance(obj.get(k), str) for k in LABEL_FIELDS):
            raise UsageError(f"라벨 파일 {n}번째 줄: 필요한 칸이 없거나 글자열이 아님")
        for k, ok in allowed.items():
            if obj[k] not in ok:
                raise UsageError(f"라벨 파일 {n}번째 줄: {k} 값이 허용 밖")
        if obj["id"] in seen:
            raise UsageError(f"라벨 파일 {n}번째 줄: id 중복")
        seen.add(obj["id"])
        rows.append({k: obj[k] for k in LABEL_FIELDS})
    if not rows:
        raise UsageError("라벨 파일에 줄이 없음")
    return rows, hashlib.sha256(data).hexdigest()


# ---------------------------------------------------------------- 답 판정(design D4)


def judge_answer(emphasis: str, content) -> dict:
    """모델 답 글자열 → 강등 전 · 최종 판정, 인용 일치 둘, 표시.

    스키마 위반 · 빈 답은 강등 전부터 「모름」. 인용이 문자 그대로(앞뒤 공백 뗀 뒤 두 글자 이상 +
    원문의 부분 글자열)가 아니면 최종 「모름」. 느슨한 일치(NFKC · 공백 제거)는 참고 값일 뿐 강등에 안 씀."""
    j = {"verdict_pre": "모름", "verdict_final": "모름", "quote_verbatim": False, "quote_loose": False,
         "flags": [], "evidence_quote": None, "reason": None}
    if not isinstance(content, str) or not content.strip():
        j["flags"].append("no_answer")
        return j
    try:
        obj = json.loads(content)
    except ValueError:
        obj = None
    # 세 키가 다 있고 전부 글자열이며 verdict 가 세 값 중 하나여야 함(남는 키는 판정에 안 씀)
    if (not isinstance(obj, dict) or any(not isinstance(obj.get(k), str) for k in ANSWER_KEYS)
            or obj["verdict"] not in VERDICTS):
        j["flags"].append("schema_violation")
        return j
    quote = obj["evidence_quote"].strip()
    j["evidence_quote"], j["reason"] = obj["evidence_quote"], obj["reason"]
    # 빈 글자열은 어떤 글에도 들어 있으므로 두 글자 문턱을 둠(design D4)
    j["quote_verbatim"] = len(quote) >= 2 and quote in emphasis
    nq = norm(quote)
    j["quote_loose"] = len(nq) >= 2 and nq in norm(emphasis)
    j["verdict_pre"] = obj["verdict"]
    j["verdict_final"] = obj["verdict"] if j["quote_verbatim"] else "모름"
    # 강등 = 값이 실제로 바뀐 경우만(모델이 낸 「모름」 은 인용이 없어도 강등으로 세지 않음)
    if j["verdict_pre"] in DECIDED and not j["quote_verbatim"]:
        j["flags"].append("demoted")
    return j


# ---------------------------------------------------------------- 집계 · 등급(design D4)


def aggregate(results, kw_plus_correct: int) -> dict:
    """results: label · verdict_pre · verdict_final · quote_verbatim · flags 를 가진 건별 dict."""
    total = len(results)
    scored = [r for r in results if r["label"] in DECIDED]
    correct = sum(r["verdict_final"] == r["label"] for r in scored)
    fp_ids = [r.get("id") for r in scored if r["label"] == "미발동" and r["verdict_final"] == "발동"]
    miss_ids = [r.get("id") for r in scored if r["label"] == "발동" and r["verdict_final"] == "미발동"]
    unknown_total = sum(r["verdict_final"] == "모름" for r in results)
    quoted = [r for r in results if r["verdict_pre"] in DECIDED]
    q_ok = sum(r["quote_verbatim"] for r in quoted)
    count = lambda flag: sum(flag in r["flags"] for r in results)  # noqa: E731

    a = {
        "total": total,
        "denominator": len(scored),
        "correct": correct,
        "false_positive": len(fp_ids),
        "false_positive_ids": fp_ids,
        "miss": len(miss_ids),
        "miss_ids": miss_ids,
        "unknown_in_denominator": sum(r["verdict_final"] == "모름" for r in scored),
        "unknown_total": unknown_total,
        "unknown_rate": f"{unknown_total}/{total}",
        # 20% 초과 = 정수 비교(부동소수 경계 오차 회피) — 30건이면 7건부터 실패
        "unknown_over_20pct": unknown_total * 5 > total,
        "quote_denominator": len(quoted),
        "quote_verbatim": q_ok,
        "quote_rate": f"{q_ok}/{len(quoted)}" if quoted else "측정 불가",
        "quote_rate_below_90pct": bool(quoted) and q_ok * 10 < len(quoted) * 9,
        "quote_loose": sum(r["quote_loose"] for r in quoted),
        "demoted": count("demoted"),
        "schema_violation": count("schema_violation"),
        "no_answer": count("no_answer"),
        "timeout": count("timeout"),
        "keyword_plus_correct": kw_plus_correct,
    }
    reasons = []
    if a["false_positive"] >= 1:
        reasons.append(f"오탐 {a['false_positive']}건(1 이상)")
    if not quoted:
        reasons.append("인용 성공률 측정 불가(강등 전 발동 / 미발동 답 0건)")
    elif a["quote_rate_below_90pct"]:
        reasons.append(f"인용 성공률 {a['quote_rate']}(90% 미만)")
    if a["unknown_over_20pct"]:
        reasons.append(f"「모름」 {a['unknown_rate']}(20% 초과)")
    if correct <= kw_plus_correct:
        reasons.append(f"맞은 수 {correct} ≤ 키워드 보강 규칙 {kw_plus_correct}")
    a["grade"] = GRADE_REJECT if reasons else GRADE_UNDECIDED
    a["grade_reasons"] = reasons
    return a


# ---------------------------------------------------------------- 서버 호출


def check_base_url(url: str) -> str:
    """호스트가 글자 그대로 127.0.0.1 인 http 주소만 받음(이름 localhost · 다른 주소 · https 거부)."""
    m = re.fullmatch(r"http://127\.0\.0\.1:(\d{1,5})/?", url)
    if not m or not 0 < int(m.group(1)) < 65536:
        raise UsageError("--base-url 은 http://127.0.0.1:<포트> 꼴만 허용함")
    return f"http://127.0.0.1:{int(m.group(1))}"


def _on_alarm(signum, frame):
    """요청 전체 시한 도달 — 어디서 막혀 있든(연결 · 헤더 · 본문 읽기) TimeoutError 로 끊음."""
    raise TimeoutError


class _DeadlineOpener:
    """open 이 받은 시한 그대로 SIGALRM 타이머를 걸어 요청 전체를 벽시계로 묶음(끄는 것은 _request 의 finally).

    소켓 시한은 읽기 한 번의 시한이라, 서버가 그보다 짧은 간격으로 조금씩 흘리면 끝나지 않음 — 그 구멍을 막음.
    signal 모듈 제약으로 주 스레드 전용(하네스는 단일 스레드)."""

    # 환경 변수의 프록시를 타지 않게 함 — 외부 전송 0
    _inner = urllib.request.build_opener(urllib.request.ProxyHandler({}))

    def open(self, req, timeout):
        signal.signal(signal.SIGALRM, _on_alarm)
        signal.setitimer(signal.ITIMER_REAL, timeout)
        return self._inner.open(req, timeout=timeout)


_OPENER = _DeadlineOpener()


def _request(base: str, method: str, path: str, body=None, timeout=None) -> bytes:
    """200 이면 본문 bytes. 시간 초과(소켓 · 요청 전체)는 TimeoutError, 그 밖의 실패(닿지 못함 · 200 아닌 상태)는 Unmeasured."""
    data = None if body is None else json.dumps(body, ensure_ascii=False).encode("utf-8")
    req = urllib.request.Request(base + path, data=data, method=method,
                                 headers={"Content-Type": "application/json"})
    try:
        with _OPENER.open(req, timeout=TIMEOUT_S if timeout is None else timeout) as resp:
            return resp.read()
    except urllib.error.HTTPError as e:
        raise Unmeasured(f"{method} {path} → HTTP {e.code}") from None
    except urllib.error.URLError as e:
        if isinstance(e.reason, TimeoutError):
            raise TimeoutError from None
        raise Unmeasured(f"{method} {path} → 서버에 닿지 못함({type(e.reason).__name__})") from None
    except TimeoutError:
        raise
    except (OSError, http.client.HTTPException) as e:
        raise Unmeasured(f"{method} {path} → 연결 실패({type(e).__name__})") from None
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)  # 끝난 요청의 타이머가 뒤 코드에서 터지지 않게 끔


def _get_json(base: str, path: str) -> dict:
    try:
        obj = json.loads(_request(base, "GET", path))
    except TimeoutError:
        raise Unmeasured(f"GET {path} → 시간 초과") from None
    except ValueError:
        raise Unmeasured(f"GET {path} → JSON 이 아닌 응답") from None
    if not isinstance(obj, dict):
        raise Unmeasured(f"GET {path} → 객체가 아닌 응답")
    return obj


def _find_model(models, tag: str):
    for m in models if isinstance(models, list) else []:
        if isinstance(m, dict) and tag in (m.get("name"), m.get("model")):
            return m
    return None


def gen_options(think: bool) -> dict:
    return {"temperature": 0, "seed": 240, "num_ctx": 8192, "num_predict": 4096 if think else 512}


def ask(base: str, model: str, text: str, think: bool) -> dict:
    """한 건 묻기 → 답 글자열 · thinking · 서버 지연 값. 시간 초과는 timeout 표시로 돌려줌(멈춤은 호출자가 함)."""
    body = {
        "model": model,
        "messages": [{"role": "system", "content": SYSTEM_PROMPT},
                     {"role": "user", "content": "글:\n<<<\n" + text + "\n>>>"}],
        "stream": False,
        "think": think,
        "format": ANSWER_FORMAT,
        "options": gen_options(think),
    }
    t0 = time.monotonic()
    out = {"content": None, "thinking": None, "total_duration_ns": None, "eval_count": None,
           "done_reason": None, "timeout": False}
    try:
        raw = _request(base, "POST", "/api/chat", body)
    except TimeoutError:
        raw = None
    elapsed = time.monotonic() - t0
    out["wall_ms"] = round(elapsed * 1000)
    # 둘째 벽 — 요청 전체 시한(SIGALRM)이 끊지 못한 경우에도 벽시계로 다시 재서 늦게 온 답은 버림
    if raw is None or elapsed > TIMEOUT_S:
        out["timeout"] = True
        return out
    # 서버가 규약 밖 응답을 주면 모델 답으로 치지 않고 실행을 미측정으로 끝냄
    try:
        env = json.loads(raw)
    except ValueError:
        raise Unmeasured("POST /api/chat → JSON 이 아닌 응답") from None
    if not isinstance(env, dict) or "error" in env:
        raise Unmeasured("POST /api/chat → 오류 응답")
    msg = env.get("message") if isinstance(env.get("message"), dict) else {}
    out["content"] = msg.get("content")
    out["thinking"] = msg.get("thinking") if isinstance(msg.get("thinking"), str) else None
    for k, src in (("total_duration_ns", "total_duration"), ("eval_count", "eval_count"), ("done_reason", "done_reason")):
        out[k] = env.get(src)
    return out


def unload(base: str, model: str) -> None:
    """모델 내림(keep_alive 0) — 실패해도 결과에는 영향 없으므로 경고만."""
    try:
        _request(base, "POST", "/api/generate", {"model": model, "keep_alive": 0}, timeout=60)
    except (Unmeasured, TimeoutError) as e:
        print(f"경고: 모델 내림 실패 — {e or '시간 초과'}", file=sys.stderr)


def now() -> str:
    return datetime.now().astimezone().isoformat(timespec="seconds")


# ---------------------------------------------------------------- 결과 파일


def inside_git_worktree(path: str) -> bool:
    """경로를 올라가며 .git 이 보이면 참 — 원문 포함 결과가 저장소에 들어가는 것을 막음."""
    p = Path(path).resolve()
    return any(os.path.lexists(d / ".git") for d in p.parents)


def write_new(path: str, obj, mode: int) -> None:
    """이미 있으면 거부(O_EXCL — 앞 실행을 덮어쓰지 않음, 심링크도 거부)."""
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, mode)
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        json.dump(obj, f, ensure_ascii=False, indent=2)
        f.write("\n")


ANON_ROW_FIELDS = ("id", "stratum", "label", "ls1_on_opinion", "keyword_base", "keyword_plus",
                   "verdict_pre", "verdict_final", "quote_verbatim", "quote_loose", "flags",
                   "total_duration_ns", "eval_count", "done_reason", "wall_ms", "thinking_chars")


# ---------------------------------------------------------------- 명령

STOP_SIGNALS = (signal.SIGINT, signal.SIGTERM)


def _hold_stop_signals() -> dict:
    """정리 · 저장 구간 시작 — SIGINT · SIGTERM 을 무시로 바꾸고 앞 처리기를 돌려줌.

    무시(SIG_IGN)라 그 사이 온 신호는 버려짐 — 구간이 끝나도 늦게 터지지 않아 rc 는 신호가 없을 때와 같음.
    SIGALRM 은 건드리지 않음(요청 시한이 모델 내림을 끊어야 정리가 끝남). SIGKILL 은 못 막음."""
    return {s: signal.signal(s, signal.SIG_IGN) for s in STOP_SIGNALS}


def _release_stop_signals(old: dict) -> None:
    """정리 · 저장 구간 끝 — 앞 처리기로 되돌림(시험처럼 같은 프로세스에서 main 을 다시 부를 때를 위함)."""
    for s, h in old.items():
        signal.signal(s, h)


def cmd_keyword(a) -> int:
    rows, _ = load_labels(a.labels)
    mism = keyword_mismatches(rows)
    print(json.dumps({"base": keyword_stats(rows, BASE_WORDS), "plus": keyword_stats(rows, PLUS_WORDS),
                      "mismatches": mism}, ensure_ascii=False, indent=2))
    if mism:
        print(f"적힌 keyword_base · keyword_plus 와 계산이 다른 줄: {', '.join(mism)}", file=sys.stderr)
        return 1
    return 0


def cmd_run(a) -> int:
    # 요청 · 파일 쓰기 전에 거부할 것을 모두 먼저 봄
    base = check_base_url(a.base_url)
    if not re.fullmatch(r"[0-9a-f]{12,64}", a.expect_digest):
        raise UsageError("--expect-digest 는 소문자 16진 12~64자")
    for p in (a.out_anon, a.out_raw):
        if os.path.lexists(p):
            raise UsageError(f"결과 파일이 이미 있음(덮어쓰지 않음): {p}")
    if inside_git_worktree(a.out_raw):
        raise UsageError("--out-raw 가 git 작업 트리 안임 — 원문 포함 결과는 저장소 밖에만 둠")
    rows, labels_sha = load_labels(a.labels)
    mism = keyword_mismatches(rows)
    if mism:
        print(f"적힌 키워드 판정과 계산이 다른 줄: {', '.join(mism)} — 실행하지 않음", file=sys.stderr)
        return 1
    kw_plus_correct = keyword_stats(rows, PLUS_WORDS)["correct"]
    think = a.think == "on"

    info = {
        "run_id": a.run_id, "model": a.model, "expect_digest": a.expect_digest, "digest": None,
        "model_details": None, "server_version": None, "base_url": base, "think": think,
        "options": gen_options(think), "format": ANSWER_FORMAT, "timeout_s": TIMEOUT_S,
        "system_prompt_sha256": hashlib.sha256(SYSTEM_PROMPT.encode("utf-8")).hexdigest(),
        "labels_sha256": labels_sha, "loaded_before": None, "memory": "미측정",
        "started_at": now(), "ended_at": None,
    }
    results, raw_rows, asked = [], [], False
    status, reason = "완료", None
    try:
        info["server_version"] = _get_json(base, "/api/version").get("version")
        m = _find_model(_get_json(base, "/api/tags").get("models"), a.model)
        if m is None:
            raise Unmeasured(f"태그 없음: {a.model}")
        digest = str(m.get("digest", "")).removeprefix("sha256:")
        info["digest"] = digest
        d = m.get("details") if isinstance(m.get("details"), dict) else {}
        info["model_details"] = {k: d.get(k) for k in ("quantization_level", "parameter_size", "family", "format")}
        if not digest.startswith(a.expect_digest):
            raise Unmeasured(f"digest 불일치: 기대 {a.expect_digest} · 서버 {digest[:16]}")
        ps = _get_json(base, "/api/ps").get("models")
        info["loaded_before"] = [x.get("name") for x in ps if isinstance(x, dict)] if isinstance(ps, list) else []
        if info["loaded_before"]:
            print(f"경고: 실행 전 올라와 있는 모델 {info['loaded_before']} — design D2 「한 번에 하나」", file=sys.stderr)

        for r in rows:
            asked = True
            got = ask(base, a.model, r["emphasis"], think)
            j = judge_answer(r["emphasis"], got["content"])
            if got["timeout"]:
                j["flags"] = ["timeout"]
            res = {**r, **{k: j[k] for k in ("verdict_pre", "verdict_final", "quote_verbatim", "quote_loose", "flags")},
                   "total_duration_ns": got["total_duration_ns"], "eval_count": got["eval_count"],
                   "done_reason": got["done_reason"], "wall_ms": got["wall_ms"],
                   "thinking_chars": len(got["thinking"]) if got["thinking"] else 0}
            results.append(res)
            raw_rows.append({**{k: res[k] for k in ANON_ROW_FIELDS}, "emphasis": r["emphasis"],
                             "answer_content": got["content"], "thinking": got["thinking"],
                             "evidence_quote": j["evidence_quote"], "reason": j["reason"]})
            print(f"{r['id']}: {j['verdict_pre']} → {j['verdict_final']} {j['flags'] or ''}", flush=True)
            if got["timeout"]:
                # 사람 조건(2026-12-10): 시한을 넘긴 건이 나오면 거기서 멈춤 — 뒤 건은 묻지 않음
                raise Unmeasured(f"건당 시한 초과 — {r['id']} 에서 멈춤")

        # 메모리는 모델이 올라와 있는 동안 잼 — 실패해도 채점은 유효하므로 「미측정」 으로만 적음
        try:
            pm = _find_model(_get_json(base, "/api/ps").get("models"), a.model)
            if pm is not None:
                info["memory"] = {"size": pm.get("size"), "size_vram": pm.get("size_vram")}
        except Unmeasured as e:
            print(f"경고: 실행 뒤 /api/ps 실패 — 메모리 미측정({e})", file=sys.stderr)
    except (Unmeasured, KeyboardInterrupt) as e:
        status, reason = "미측정", str(e) or "종료 신호(SIGINT)"
    finally:
        held = _hold_stop_signals()  # 여기부터 두 결과 파일을 다 쓸 때까지 SIGINT · SIGTERM 무시
        if asked:
            unload(base, a.model)
        info["ended_at"] = now()

    raw_doc = {"note": STRATIFIED_NOTE, "status": status, "run": info, "rows": raw_rows}
    anon_doc = {"note": STRATIFIED_NOTE, "status": status, "run": info}
    if status == "미측정":
        # 집계 · 등급을 내지 않음(0 으로 채우지 않음) — 받은 건은 원문 포함 결과에만 남김
        raw_doc["unmeasured_reason"] = anon_doc["unmeasured_reason"] = reason
        raw_doc["rows_received"] = anon_doc["rows_received"] = len(results)
    else:
        agg = aggregate(results, kw_plus_correct)
        # 참고 값 — D4 채택 기준의 「놓침이 규칙보다 적을 것」 을 사람이 대조할 수 있게 함(등급에는 안 씀)
        agg["keyword_base_correct"] = keyword_stats(rows, BASE_WORDS)["correct"]
        agg["keyword_plus_miss"] = keyword_stats(rows, PLUS_WORDS)["fn"]
        anon_doc["rows"] = [{k: res[k] for k in ANON_ROW_FIELDS} for res in results]
        for doc in (raw_doc, anon_doc):
            doc["aggregate"] = agg
            doc["grade"] = agg["grade"]
            doc["grade_reasons"] = agg["grade_reasons"]
    write_new(a.out_raw, raw_doc, 0o600)
    write_new(a.out_anon, anon_doc, 0o644)
    _release_stop_signals(held)

    if status == "미측정":
        print(f"미측정: {reason}", file=sys.stderr)
        return 3
    agg = anon_doc["aggregate"]
    print(f"맞음 {agg['correct']}/{agg['denominator']} · 오탐 {agg['false_positive']} · 놓침 {agg['miss']} · "
          f"모름 {agg['unknown_rate']} · 인용 {agg['quote_rate']} · 강등 {agg['demoted']} · "
          f"키워드 보강 {agg['keyword_plus_correct']} → {agg['grade']}")
    return 0


def cmd_smoke(a) -> int:
    base = check_base_url(a.base_url)
    think = a.think == "on"
    asked = False
    try:
        print(f"서버 판: {_get_json(base, '/api/version').get('version')}")
        m = _find_model(_get_json(base, "/api/tags").get("models"), a.model)
        if m is None:
            raise Unmeasured(f"태그 없음: {a.model}")
        print(f"모델: {a.model} · digest {str(m.get('digest', '')).removeprefix('sha256:')[:16]} · think {think}")
        for shape, text in SMOKE_TEXTS:
            asked = True
            got = ask(base, a.model, text, think)
            j = judge_answer(text, got["content"])
            if got["timeout"]:
                j["flags"] = ["timeout"]
            schema_ok = not ({"schema_violation", "no_answer", "timeout"} & set(j["flags"]))
            print(f"[{shape}] {j['verdict_pre']} → {j['verdict_final']} · 스키마 통과 {schema_ok} · "
                  f"인용 일치 {j['quote_verbatim']} · 표시 {j['flags']} · 지연 {got['wall_ms']} ms · "
                  f"total_duration {got['total_duration_ns']} ns · eval_count {got['eval_count']} · "
                  f"thinking {len(got['thinking'] or '')}자")
            print(f"    답: {got['content']!r}")
            if got["timeout"]:
                raise Unmeasured(f"건당 시한 초과 — [{shape}] 에서 멈춤")
    except (Unmeasured, KeyboardInterrupt) as e:
        print(f"미측정: {str(e) or '종료 신호(SIGINT)'}", file=sys.stderr)
        return 3
    finally:
        held = _hold_stop_signals()  # 모델 내림 중 신호가 return 값을 덮어 예외로 새지 않게 함
        if asked:
            unload(base, a.model)
        _release_stop_signals(held)
    return 0


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="cmd", required=True)
    k = sub.add_parser("keyword")
    k.add_argument("--labels", required=True)
    r = sub.add_parser("run")
    for name in ("--labels", "--model", "--expect-digest", "--run-id", "--out-anon", "--out-raw"):
        r.add_argument(name, required=True)
    r.add_argument("--think", required=True, choices=("on", "off"))
    r.add_argument("--base-url", default=DEFAULT_BASE)
    s = sub.add_parser("smoke")  # 라벨 인자 없음 — 표본에 닿을 길을 만들지 않음
    s.add_argument("--model", required=True)
    s.add_argument("--think", required=True, choices=("on", "off"))
    s.add_argument("--base-url", default=DEFAULT_BASE)
    return p


def _on_sigterm(signum, frame):
    """SIGTERM 을 예외로 바꿈 — finally 의 모델 내림 · 결과 쓰기가 돌고 미측정(rc 3)으로 끝남."""
    raise KeyboardInterrupt("종료 신호(SIGTERM)")


def main(argv=None) -> int:
    global TIMEOUT_S
    # 비대화형 셸이 「&」 로 띄우면 SIGINT 가 무시로 물려 옴(2026-12-10 사고) — 바깥 감시의 신호를 듣게 되돌림
    signal.signal(signal.SIGINT, signal.default_int_handler)
    signal.signal(signal.SIGTERM, _on_sigterm)
    a = build_parser().parse_args(argv)
    try:
        if TEST_TIMEOUT_ENV in os.environ:
            # 시험 전용 — 사전 등록 값(180)은 그대로, 줄이는 것만 받고 결과의 timeout_s 에 그 값이 남음
            try:
                v = float(os.environ[TEST_TIMEOUT_ENV])
            except ValueError:
                v = 0.0
            if not 0 < v < TIMEOUT_S:
                raise UsageError(f"{TEST_TIMEOUT_ENV} 는 0 초과 {TIMEOUT_S} 미만의 초여야 함")
            print(f"경고: {TEST_TIMEOUT_ENV}={v:g} — 건당 시한을 시험용으로 줄임(사전 등록 값 아님)", file=sys.stderr)
            TIMEOUT_S = v
        return {"keyword": cmd_keyword, "run": cmd_run, "smoke": cmd_smoke}[a.cmd](a)
    except UsageError as e:
        print(f"거부: {e}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
