package optimization

// a216 D2 — 최적화 적용의 확정 단계. 외부 쓰기(콘솔의 config 저장)를 이력 commit 직전, 같은 SQLite 쓰기 tx 안에서 부름.

import (
	"database/sql"
	"fmt"
)

// commitApply 는 적용 tx 를 확정함. 호출자(Store.apply)는 모든 검사와 CAS UPDATE(첫 쓰기 = 쓰기 잠금) · insert 를 마친 뒤에만
// 부르므로, 훅은 쓰기 잠금을 쥔 채 돌아 다른 연결의 적용과 직렬화됨. 훅 오류면 commit 하지 않고 돌려줘 호출자의 defer
// Rollback 이 이력을 되돌림. 훅 성공 뒤 commit 실패는 따로 구분해 「외부 쓰기는 남았을 수 있음」을 호출자가 말하게 함.
func commitApply(tx *sql.Tx, beforeCommit func(Snapshot) error, next Snapshot) error {
	if beforeCommit == nil {
		return tx.Commit()
	}
	if err := beforeCommit(cloneSnapshot(next)); err != nil {
		return fmt.Errorf("%w: %w", ErrExternalCommitFailed, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: %w", ErrCommitAfterExternal, err)
	}
	return nil
}
