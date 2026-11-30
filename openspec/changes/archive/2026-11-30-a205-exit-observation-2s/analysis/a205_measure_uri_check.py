#!/usr/bin/env python3
"""a205_measure.py 의 URI 주입 자체 점검 — 임시 scratch DB 로만 함(운영 저널에 닿지 않음).

사용: python3 -I a205_measure_uri_check.py
TOSSOS_JOURNAL 에 `…/x.db?mode=rw&x=` 를 넣었을 때:
- 옛 조립(`"file:" + 경로 + "?mode=ro"`)은 x.db 에 쓰기 연결이 열림(양성 대조군 — 점검이 대상에 닿는지).
- 고친 connect() 는 그 문자열을 파일 이름 그대로 엶(같은 이름의 미끼 DB 를 둠): 쓰기는 `readonly` 로 거절되고 같은 연결의 SELECT 는 미끼 표를 읽음.
- 주입 없는 정상 경로도 쓰기는 `readonly` 로 거절, 같은 연결의 SELECT 는 x.db 의 행 수를 그대로 읽음.
- 변이 대조군: 다른 DB 를 여는 connect 로 같은 판정을 돌리면 실패해야 함(판정이 「다른 DB 를 읽기 전용으로 연 경우」를 통과시키지 않는지).
모든 단언이 맞으면 rc 0.
"""
import importlib.util
import os
import pathlib
import sqlite3
import tempfile

HERE = pathlib.Path(__file__).resolve().parent


def ro_on(mk, table: str, expect: int) -> str:
    # 쓰기가 readonly 로 거절되고, 같은 연결에서 table 의 행 수가 expect 이면 "ok", 아니면 사유
    try:
        c = mk()
    except sqlite3.Error as e:
        return f"open failed: {e}"
    try:
        c.execute(f"INSERT INTO {table} VALUES (99)")
        c.commit()
        return "WRITE_OK"
    except sqlite3.Error as e:
        if "readonly" not in str(e):
            return f"write refused for another reason: {e}"
    try:
        n = c.execute(f"SELECT count(*) FROM {table}").fetchone()[0]
    except sqlite3.Error as e:
        return f"select failed: {e}"
    return "ok" if n == expect else f"select read {n} rows, expected {expect}"


def make_db(path: str, table: str, rows: int) -> None:
    c = sqlite3.connect(path)
    c.execute(f"CREATE TABLE {table}(x)")
    c.executemany(f"INSERT INTO {table} VALUES (?)", [(i,) for i in range(rows)])
    c.commit()
    c.close()


def main() -> None:
    spec = importlib.util.spec_from_file_location("a205_measure", HERE / "a205_measure.py")
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    with tempfile.TemporaryDirectory() as d:
        db = os.path.join(d, "x.db")
        injected = db + "?mode=rw&x="
        make_db(db, "t", 1)
        make_db(injected, "decoy", 3)       # 주입 문자열과 같은 이름의 파일 — 고친 URI 가 이것을 열어야 함
        other = os.path.join(d, "other.db")
        make_db(other, "unrelated", 0)

        os.environ["TOSSOS_JOURNAL"] = injected
        try:
            c = sqlite3.connect("file:" + m.journal_path() + "?mode=ro", uri=True)
            c.execute("INSERT INTO t VALUES (2)")
            c.commit()
            old = "WRITE_OK"
        except sqlite3.Error as e:
            old = f"refused({e})"
        fixed_injected = ro_on(m.connect, "decoy", 3)
        os.environ["TOSSOS_JOURNAL"] = db
        fixed_plain = ro_on(m.connect, "t", 2)   # 옛 조립이 쓴 한 행까지 2 행
        mutant = ro_on(lambda: sqlite3.connect(pathlib.Path(other).as_uri() + "?mode=ro", uri=True), "t", 2)

        print(f"old_concat_with_injection={old}")
        print(f"fixed_connect_with_injection(opens the literal file, read-only)={fixed_injected}")
        print(f"fixed_connect_plain_path(read-only, same db)={fixed_plain}")
        print(f"mutant_connect_opening_another_db={mutant}")
        assert old == "WRITE_OK", "주입 재현 실패 — 점검이 대상에 닿지 않음(양성 대조군)"
        assert fixed_injected == "ok", fixed_injected
        assert fixed_plain == "ok", fixed_plain
        assert mutant != "ok", "변이 대조군이 통과함 — 판정이 다른 DB 를 못 가림"
    print("ok")


if __name__ == "__main__":
    main()
