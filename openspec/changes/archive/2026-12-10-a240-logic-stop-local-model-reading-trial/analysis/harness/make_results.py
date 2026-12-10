#!/usr/bin/env python3
"""a240 결과 표 생성 — run_trial.py 가 쓴 결과 JSON 을 읽어 표 · 집계를 마크다운으로 냄(손으로 옮겨 적지 않으려는 것).

  make_results.py anon <첫 실행.anon.json> <둘째 실행.anon.json>     저장소에 넣는 익명 표(표준 출력)
  make_results.py raw  <첫 실행.raw.json>  <저장소 밖 출력.md>       원문 포함 판(0600, 이미 있으면 거부 · git 작업 트리 안이면 거부)
모델 호출 0 · 표준 라이브러리만.
"""
import json
import os
import statistics
import sys

from run_trial import inside_git_worktree  # run --out-raw 와 같은 판정을 씀(따로 쓰지 않음)

DECIDED = ("발동", "미발동")


def confusion(rows, key):
    """사람 라벨이 발동 / 미발동인 줄에서 key 칸의 TP · FP · FN · TN · 모름."""
    c = {"TP": 0, "FP": 0, "FN": 0, "TN": 0, "모름": 0}
    for r in rows:
        if r["label"] not in DECIDED:
            continue
        v = r[key]
        if v == "모름":
            c["모름"] += 1
        else:
            c[{("발동", "발동"): "TP", ("미발동", "발동"): "FP", ("발동", "미발동"): "FN", ("미발동", "미발동"): "TN"}[(r["label"], v)]] += 1
    c["맞음"] = c["TP"] + c["TN"]
    return c


def anon(p1, p2):
    a, b = json.load(open(p1, encoding="utf-8")), json.load(open(p2, encoding="utf-8"))
    rows, run, ag = a["rows"], a["run"], a["aggregate"]
    print(f"실행 `{run['run_id']}`: 모델 `{run['model']}` · digest `{run['digest'][:12]}` · {run['model_details']['quantization_level']} · "
          f"{run['model_details']['parameter_size']} · 생각 {'켬' if run['think'] else '끔'} · 서버 {run['server_version']} · "
          f"설정 {json.dumps(run['options'])} · 건당 제한 {run['timeout_s']}초")
    print(f"- 시작 {run['started_at']} · 끝 {run['ended_at']} · 라벨 파일 sha256 앞 16자 `{run['labels_sha256'][:16]}` · "
          f"시스템 글 sha256 앞 16자 `{run['system_prompt_sha256'][:16]}`")
    print(f"- 메모리(`/api/ps`): size {run['memory']['size']:,} B · size_vram {run['memory']['size_vram']:,} B · 실행 전 올라와 있던 모델 {run['loaded_before']}")
    for nm, d in ((run["run_id"], a), (b["run"]["run_id"], b)):
        w = [r["wall_ms"] / 1000 for r in d["rows"]]
        print(f"- `{nm}` 지연(초): 중앙 {statistics.median(w):.1f} · 최소 {min(w):.1f} · 최대 {max(w):.1f} · 합 {sum(w):.0f} · "
              f"eval_count 중앙 {statistics.median(r['eval_count'] for r in d['rows'])} · 끝난 까닭 {sorted({str(r['done_reason']) for r in d['rows']})}")
    same = sum((x["verdict_pre"], x["verdict_final"], x["quote_verbatim"], x["quote_loose"]) ==
               (y["verdict_pre"], y["verdict_final"], y["quote_verbatim"], y["quote_loose"]) for x, y in zip(rows, b["rows"]))
    print(f"- 반복 일치(`{b['run']['run_id']}` — 강등 전 판정 · 최종 판정 · 인용 일치 둘): {same}/{len(rows)} · 둘째 실행 등급 {b['grade']}")
    print()
    print("| id | 층 | ① 사람 | ② LS1(감사의견 칸) | ③ 키워드 기본 | ③ 키워드 보강 | ④ 모델 강등 전 | ④ 모델 최종 | 인용 문자 그대로 | 인용 느슨한 일치 | 표시 |")
    print("|---|---|---|---|---|---|---|---|---|---|---|")
    for r in rows:
        print(f"| {r['id']} | {r['stratum'].split()[0]} | {r['label']} | {r['ls1_on_opinion']} | {r['keyword_base']} | {r['keyword_plus']} | "
              f"{r['verdict_pre']} | {r['verdict_final']} | {'예' if r['quote_verbatim'] else '아니오'} | {'예' if r['quote_loose'] else '아니오'} | {' '.join(r['flags'])} |")
    print()
    print("| 칸 | 맞음/28 | TP | FP(오탐) | FN(놓침) | TN | 모름(분모 안) |")
    print("|---|---|---|---|---|---|---|")
    for name, key in (("② LS1(감사의견 칸 — 입력이 다름)", "ls1_on_opinion"), ("③ 키워드 기본", "keyword_base"), ("③ 키워드 보강(문턱)", "keyword_plus"),
                      ("④ 모델 최종(사전 등록 채점)", "verdict_final"), ("④ 모델 강등 전(참고)", "verdict_pre")):
        c = confusion(rows, key)
        print(f"| {name} | {c['맞음']} | {c['TP']} | {c['FP']} | {c['FN']} | {c['TN']} | {c['모름']} |")
    print()
    print(f"- 사전 등록 집계: 맞음 {ag['correct']}/{ag['denominator']} · 오탐 {ag['false_positive']} {ag['false_positive_ids']} · 놓침 {ag['miss']} {ag['miss_ids']} · "
          f"「모름」 {ag['unknown_rate']}(20% 초과 {ag['unknown_over_20pct']}) · 인용 성공률 {ag['quote_rate']}(90% 미만 {ag['quote_rate_below_90pct']}) · "
          f"강등 {ag['demoted']} · 스키마 위반 {ag['schema_violation']} · 답 없음 {ag['no_answer']} · 시간 초과 {ag['timeout']}")
    print(f"- 참고(강등에 안 씀): 인용 느슨한 일치(NFKC · 공백 제거 뒤) {ag['quote_loose']}/{ag['quote_denominator']}")
    print(f"- 등급: **{ag['grade']}** — {' · '.join(ag['grade_reasons'])}")
    pre_wrong = [(r["id"], r["label"], r["verdict_pre"]) for r in rows if r["label"] in DECIDED and r["verdict_pre"] != r["label"]]
    print(f"- 강등 전 판정이 사람 라벨과 다른 줄: {pre_wrong}")
    print(f"- 사람 라벨 「모름」 2건에서 모델이 낸 것: {[(r['id'], r['verdict_pre'], r['verdict_final']) for r in rows if r['label'] == '모름']}")
    print(f"- 강등된 줄: {[r['id'] for r in rows if 'demoted' in r['flags']]}")


def raw(p, out):
    # 원문(실제 공시 글) · 모델 인용 · 사유가 저장소에 들어가지 않게 파일을 만들기 전에 거절함 — rc 1 · stderr
    if inside_git_worktree(out):
        sys.exit(f"거부: 출력 경로가 git 작업 트리 안임 — 원문 포함 판은 저장소 밖에만 둠: {out}")
    d = json.load(open(p, encoding="utf-8"))
    L = [f"# a240 원문 포함 결과 — {d['run']['run_id']}(저장소 밖 전용 · 실제 공시 글이 들어 있음)", "",
         f"모델 `{d['run']['model']}` · 생각 {'켬' if d['run']['think'] else '끔'} · 등급 {d.get('grade')} · {d.get('grade_reasons')}", ""]
    for r in d["rows"]:
        mark = "" if r["label"] not in DECIDED else ("맞음" if r["verdict_final"] == r["label"] else "틀림/모름")
        L += [f"## {r['id']} — 사람 {r['label']} · 모델 강등 전 {r['verdict_pre']} → 최종 {r['verdict_final']} {mark} · 키워드 기본 {r['keyword_base']} / 보강 {r['keyword_plus']} · LS1 {r['ls1_on_opinion']}",
              "", f"- 층: {r['stratum']} · 인용 문자 그대로 {r['quote_verbatim']} · 느슨한 일치 {r['quote_loose']} · 표시 {r['flags']} · 지연 {r['wall_ms']} ms",
              f"- 모델 인용: {r['evidence_quote']!r}", f"- 모델 사유: {r['reason']!r}", "", "원문(repr — 줄바꿈 · 공백이 보이게):", "", "```text", repr(r["emphasis"]), "```", ""]
    fd = os.open(out, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        f.write("\n".join(L) + "\n")
    print("씀", out)


if __name__ == "__main__":
    {"anon": anon, "raw": raw}[sys.argv[1]](*sys.argv[2:4])
