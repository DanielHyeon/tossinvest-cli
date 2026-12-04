#!/usr/bin/env python3
"""a219 1.3 (d) — 주석만 바꾼 줄이 gate ⑤ 의 「편집된 기존 함수」 로 잡히는지 게이트 자신의 함수로 잼.

check_analysis.py 의 `go_functions`(함수 범위 = tools/logic-map --list 의 start/end), `HUNK`(훅 머리 정규식),
`intersects`(훅 ∩ 함수 범위 판정)를 그대로 import 하고, 훅은 게이트와 같은 깃발(`--unified=0 --inter-hunk-context=0`)의
`git diff --no-index` 로 얻음. 저장소 파일은 건드리지 않음 — 편집은 임시 디렉터리의 사본에만.
편집 하나씩 따로 재서 귀속을 가름. 양성 대조군(본문 한 줄)이 그 함수를 요구해야 계측기가 눈멀지 않은 것.
사용: GOFLAGS=-trimpath GOCACHE=<scratch>/gocache python3 -I doc_comment_range_probe.py <worktree> <scratch-dir>
"""
import importlib.util
import subprocess
import sys
from pathlib import Path

ROOT = Path(sys.argv[1]).resolve()
SCRATCH = Path(sys.argv[2]).resolve()
sys.path.insert(0, str(ROOT / "tools/logic-map"))
spec = importlib.util.spec_from_file_location("check_analysis", ROOT / "tools/logic-map/check_analysis.py")
ca = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ca)

TF = "internal/app/engine/a218_trailing_floor.go"
GB = "internal/app/engine/a218_giveback.go"
EL = "internal/app/engine/exitloop.go"
EW = "internal/app/engine/exitwiring.go"
# (이름, 파일, 1 기반 줄, 동작, 새 줄들) — 동작 replace = 그 줄을 바꿈, insert = 그 줄 뒤에 넣음.
EDITS = [
    ("파일 머리 주석(하한)", TF, 3, "replace", ["// a218 · a219 — KR · US 의 모든 관리 포지션에 고점을 따라 올라가는 손절 하한을 판정 입력에 겹침."]),
    ("const 블록에 새 상수(본전 여유)", TF, 22, "insert", ["\t// trailingFloorUSBreakEvenMargin 는 US 무장 여유 배율임(a219 U2).", "\ttrailingFloorUSBreakEvenMargin = \"1.007\""]),
    ("raiseTrailingFloor doc 주석", TF, 66, "replace", ["// raiseTrailingFloor 는 KR · US 추적 하한을 판정 입력 보호선에 겹침(a218 D1 · a219 D1). 토글 거짓 · 격리 재판정 주기 · KR·US 아님 · 무장 전 ·"]),
    ("trailingFloorWatermark doc 주석", TF, 113, "replace", ["// trailingFloorWatermark 는 watermark 와 무장 여부(KR: ≥ 진입가 × 1.012, US: 그리고 ≥ 본전 × 1.007)를 냄."]),
    ("눌림 파일 머리 주석", GB, 5, "replace", ["// 무장(하한과 같은 판정)된 KR · US 포지션에서 giveback 이 0.5 · 1.0 · 1.5 · 2.0% 를 처음 지날 때 한 행씩."]),
    ("givebackMarksFor doc 주석", GB, 34, "replace", ["// givebackMarksFor 는 포지션 하나의 이번 관측에서 지난 눌림 임계를 냄(순수 함수 — KR·US 아님 · 무장 전 · 계산 실패면 없음)."]),
    ("givebackCycle 필드 주석(타입 선언)", GB, 63, "replace", ["\t// judged 는 판정에 들어간 포지션 id → 그 판정이 쓴 시세임(a219: 본전은 기록 쪽에서 계산)."]),
    ("recordGivebackMarks doc 주석", GB, 69, "replace", ["// recordGivebackMarks 는 이번 주기의 새 눌림 첫 통과를 전용 핸들로 한 번에 씀(a219: 본전 포함 같은 무장 판정)."]),
    ("ExitObserverOptions 필드 주석(타입 선언)", EL, 265, "replace", ["\t// TrailingFloor 는 KR · US 추적 손절 하한 토글임(a218 design D6 · a219)."]),
    ("judge 본문 안 주석", EL, 1072, "replace", ["\t// a218 D1 · a219: KR · US 추적 하한 — 본전이 계산된 뒤에만, 토글 거짓 · 재판정 주기면 무동작."]),
    ("함수 사이 빈 줄 뒤에 새 함수 삽입(raiseTrailingFloor 끝 } 다음 빈 줄)", TF, 112, "insert", ["// usArmed 는 예시임.", "func usArmed() bool { return false }", ""]),
    ("파일 끝(마지막 함수 } 뒤)에 새 함수 삽입", GB, 164, "insert", ["", "// usArmed 는 예시임.", "func usArmed() bool { return false }"]),
    ("doc 주석 바로 위(빈 줄 자리)에 새 함수 삽입 — trailingFloorWatermark doc 앞", TF, 111, "insert", ["", "// usArmed 는 예시임.", "func usArmed() bool { return false }"]),
    ("Context.ExitObserver 본문 안 주석(토글 배선)", EW, 362, "replace", ["\t// a218 D6 · D5 · a219: KR · US 추적 하한 토글 · 눌림 기록 전용 핸들(토글 참일 때만 엶) · 그 실패 줄 싱크 — 기동 때 로드된 설정으로 호출자 값과"]),
    ("양성 대조군: raiseTrailingFloor 본문 한 줄", TF, 73, "replace", ["\tif market, err := clock.ParseMarket(m.position.Market); err != nil || (market != clock.MarketKR && market != clock.MarketUS) {"]),
    ("양성 대조군: givebackMarksFor 본문 한 줄", GB, 36, "replace", ["\tif market, err := clock.ParseMarket(m.position.Market); err != nil || (market != clock.MarketKR && market != clock.MarketUS) {"]),
]


def hunks_of(old: Path, new: Path) -> list[tuple[int, int, int, int]]:
    out = subprocess.run(["git", "diff", "--no-index", "--no-ext-diff", "--no-textconv", "--no-color", "--unified=0",
                          "--inter-hunk-context=0", str(old), str(new)], capture_output=True, text=True)
    found = []
    for line in out.stdout.splitlines():
        m = ca.HUNK.match(line)
        if m:
            found.append((int(m.group(1)), int(m.group(2) or 1), int(m.group(3)), int(m.group(4) or 1)))
    return found


def main() -> None:
    SCRATCH.mkdir(parents=True, exist_ok=True)
    head = subprocess.run(["git", "-C", str(ROOT), "rev-parse", "HEAD"], capture_output=True, text=True, check=True).stdout.strip()
    print(f"# a219 1.3 (d) 주석 줄 · gate ⑤ 함수 범위 탐침 — worktree HEAD {head[:9]}(Go 소스 = base 2a7fa2cad 와 같은 바이트)")
    print("# 함수 범위 = check_analysis.go_functions(tools/logic-map --list), 훅 = git diff --no-index --unified=0 --inter-hunk-context=0, 판정 = check_analysis.intersects")
    ranges: dict[str, list[dict]] = {}
    for rel in (TF, GB, EL, EW):
        ranges[rel] = ca.go_functions(ROOT / rel, ROOT)
    for name, rel, line, how, new_lines in EDITS:
        src = (ROOT / rel).read_text(encoding="utf-8").split("\n")
        old_text = src[line - 1]
        edited = src[: line - 1] + new_lines + src[line:] if how == "replace" else src[:line] + new_lines + src[line:]
        old = SCRATCH / ("old_" + Path(rel).name)
        new = SCRATCH / ("new_" + Path(rel).name)
        old.write_text("\n".join(src), encoding="utf-8")
        new.write_text("\n".join(edited), encoding="utf-8")
        hs = hunks_of(old, new)
        hit = [ca.qualified(f) + f"({f['start']['line']}-{f['end']['line']})" for f in ranges[rel]
               if any(ca.intersects(int(f["start"]["line"]), int(f["end"]["line"]), o, oc) for o, oc, _, _ in hs)]
        print(f"- {name}: {rel}:{line} {how} — 옛 줄 `{old_text.strip()[:70]}` · 훅 {hs} → 요구 함수 {hit or '없음'}")


if __name__ == "__main__":
    main()
