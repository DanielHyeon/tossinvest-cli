package engine

import "github.com/JungHoonGhae/tossinvest-cli/internal/obs"

// givebackWarn 은 a218 눌림 기록 실패 줄 하나를 그 쓰기만 감싼 recover 안에서 씀(a129 규칙 — exit_order_log.go 머리 주석).
// 이 줄은 recordGivebackMarks 의 패닉 처리기(L79)도 쓰므로, 무보호면 싱크 패닉이 처리기에서 다시 패닉해 ObserveOnce 밖으로 나가
// 엔진(손절 루프)을 내림 — 회수하면 그 줄 하나만 유실. 회수 안에서 같은 줄을 다시 쓰지 않음(쓰기 대상이 원인일 수 있음).
// 래치(종류 · 반복 수 · 마지막 줄 시각) 갱신은 호출자 givebackFailed 가 종전 순서대로 함 — 쓰기 헬퍼가 돌아온 뒤 초기화가 돌게
// 함수 전체가 아니라 쓰기 하나만 감쌈(함수 전체 defer 면 반복 줄 패닉 때 초기화를 건너뛰어 다음 주기에 곧바로 다시 씀).
func (o *ExitObserver) givebackWarn(args ...any) {
	defer func() { _ = recover() }()
	o.opts.GivebackLog.Warn(obs.EventExitGivebackMarkFailed, args...)
}
