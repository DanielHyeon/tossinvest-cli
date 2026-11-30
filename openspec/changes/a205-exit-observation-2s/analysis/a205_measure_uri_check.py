#!/usr/bin/env python3
"""a205_measure.py 의 URI 주입 자체 점검 — 임시 scratch DB 로만 함(운영 저널에 닿지 않음).

사용: python3 -I a205_measure_uri_check.py
TOSSOS_JOURNAL 에 `…/x.db?mode=rw&x=` 를 넣었을 때 옛 조립(`"file:" + 경로 + "?mode=ro"`)은 쓰기 연결이 열리고,
고친 connect() 는 쓰기 연결을 못 여는지 실측함. 모든 단언이 맞으면 rc 0.
"""
import importlib.util
import os
import pathlib
import sqlite3
import tempfile

HERE = pathlib.Path(__file__).resolve().parent


def writes(mk) -> str:
    try:
        c = mk()
        c.execute("INSERT INTO t VALUES (1)")
        c.commit()
        return "WRITE_OK"
    except sqlite3.Error as e:
        return f"refused({type(e).__name__}: {e})"


def main() -> None:
    spec = importlib.util.spec_from_file_location("a205_measure", HERE / "a205_measure.py")
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    with tempfile.TemporaryDirectory() as d:
        db = os.path.join(d, "x.db")
        sqlite3.connect(db).execute("CREATE TABLE t(x)").connection.commit()
        os.environ["TOSSOS_JOURNAL"] = db + "?mode=rw&x="
        old = writes(lambda: sqlite3.connect("file:" + m.journal_path() + "?mode=ro", uri=True))
        new = writes(m.connect)
        os.environ["TOSSOS_JOURNAL"] = db
        plain = writes(m.connect)
        print(f"old_concat_with_injection={old}")
        print(f"fixed_connect_with_injection={new}")
        print(f"fixed_connect_plain_path={plain}")
        assert old == "WRITE_OK", "주입 재현 실패 — 점검이 대상에 닿지 않음(양성 대조군)"
        assert new != "WRITE_OK" and plain != "WRITE_OK", "고친 connect() 가 쓰기 연결을 엶"
    print("ok")


if __name__ == "__main__":
    main()
