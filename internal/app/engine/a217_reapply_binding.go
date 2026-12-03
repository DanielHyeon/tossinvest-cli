package engine

// a217 M3 — REAPPLY capability 결속.

import "github.com/JungHoonGhae/tossinvest-cli/internal/positionpolicy"

// bindReapplyExpectation 은 REAPPLY preview 가 읽은 exit 진행 값을 요청의 Expected 로 묶음. 콘솔 · 브라우저가 보낸 Expected 는
// 버리고 엔진이 본 값만 씀. preview 에 Reapply 절이 없으면 Expected 가 비어 원장이 apply 를 거부함(fail-closed).
func bindReapplyExpectation(req positionpolicy.Request, preview positionpolicy.Preview) positionpolicy.Request {
	if req.Action != positionpolicy.ActionReapply {
		return req
	}
	bound := positionpolicy.ReapplyRequest{}
	if req.Reapply != nil {
		bound.LowerProtection = req.Reapply.LowerProtection
	}
	if preview.Reapply != nil {
		expected := preview.Reapply.Before
		bound.Expected = &expected
	}
	req.Reapply = &bound
	return req
}
