# a221 수리 후보를 exitloop.go 사본(작업 트리)에 적용함 — 실행 뒤 git checkout 으로 되돌리고 sha256 로 원복 확인.
import sys
cand = sys.argv[1]
p = sys.argv[2]
s = open(p).read()
def rep(old, new, count=1):
    global s
    assert s.count(old) == count, (old[:60], s.count(old))
    s = s.replace(old, new)

# 공통(A · AQ · B): 이 주기에 취소 접수된 매도만 남은 미완료면 원장을 한 번 다시 읽어 종결 증거를 확인함.
rep('''	res := clearResult{cleared: true, countable: true}
	for _, order := range live {''', '''	res := clearResult{cleared: true, countable: true}
	cancelledSells := map[string]bool{} // a221 후보: 이 주기에 엔진 취소가 접수된 매도
	otherBlock := false                 // a221 후보: 그 밖의 사유로 치우지 못함
	for _, order := range live {''')
rep('''			o.noteClearCancelFailure(m, order, "", exitClearCancelLookupFailed, false)
			res.cleared = false
			continue''', '''			o.noteClearCancelFailure(m, order, "", exitClearCancelLookupFailed, false)
			res.cleared = false
			otherBlock = true
			continue''')
rep('''		if accepted {
			if !buy {
				res.cleared, res.awaitingClose = false, true
			}
			continue
		}''', '''		if accepted {
			if !buy {
				res.cleared, res.awaitingClose = false, true
				otherBlock = true
			}
			continue
		}''')
rep('''			o.noteClearCancelFailure(m, order, "", exitClearCancelOrderUnreadable, false)
			res.cleared = false
			continue''', '''			o.noteClearCancelFailure(m, order, "", exitClearCancelOrderUnreadable, false)
			res.cleared = false
			otherBlock = true
			continue''')
rep('''			o.noteClearCancelFailure(m, order, "", exitClearCancelDecisionFailed, false)
			res.cleared = false
			continue''', '''			o.noteClearCancelFailure(m, order, "", exitClearCancelDecisionFailed, false)
			res.cleared = false
			otherBlock = true
			continue''')
rep('''			o.noteClearCancelFailure(m, order, out.State, string(out.Reason), out.AttemptID != "")
			res.cleared = false
			continue''', '''			o.noteClearCancelFailure(m, order, out.State, string(out.Reason), out.AttemptID != "")
			res.cleared = false
			otherBlock = true
			continue''')
rep('''		if !buy {
			// 매도의 취소 접수는 치움의 증거가 아님 — 취소 전에 얼마나 체결됐는지는 종결 체결 기록만 말함(D−4.3).
			res.cleared, res.awaitingClose = false, true
		}
	}
	if !res.cleared {
		return res, nil
	}''', '''		if !buy {
			// 매도의 취소 접수는 치움의 증거가 아님 — 취소 전에 얼마나 체결됐는지는 종결 체결 기록만 말함(D−4.3).
			res.cleared, res.awaitingClose = false, true
			cancelledSells[order.OrderID] = true
		}
	}
	if !res.cleared && !otherBlock && len(cancelledSells) > 0 {
		// a221 후보: 같은 주기 재확인 — 원장만 다시 읽음(브로커 호출 0). 종결 증거가 이미 있으면 치움으로 봄.
		again, aerr := o.opts.Journal.LiveOrdersForSymbol(ctx, o.opts.AccountRef, m.position.Market, m.position.Symbol)
		unsettled2, uerr := o.opts.Submit.UnsettledOnSymbol(ctx, m.position.Market, m.position.Symbol)
		still := aerr != nil || uerr != nil || len(unsettled2) > 0
		for _, order := range again {
			if cancelledSells[order.OrderID] {
				still = true
			}
		}
		if !still {
			res.cleared, res.awaitingClose, res.reread = true, false, true
		}
	}
	if !res.cleared {
		return res, nil
	}''')

# 공통: 재확인으로 치워진 주기에는 종결 체결의 적용 훅(ApplyExitFill)이 같은 주기에 발의를 이미 풀었을 수 있음(ProposalFilled).
# 그때 ReleaseClearedExitProposal 은 판정 ORDERS_CLOSED · released=false 를 돌려줌 — 원장을 다시 읽어 발의가 비었으면 치움으로 봄.
rep('''		if !released {
			return clearResult{countable: true, awaitingClose: verdict == journal.ExitIntentAwaitingClose}, nil
		}''', '''		if !released {
			if res.reread && verdict == journal.ExitIntentOrdersClosed {
				if now, err := o.opts.Journal.ExitState(ctx, m.position.ID); err == nil && !now.Pending() {
					return res, nil
				}
			}
			return clearResult{countable: true, awaitingClose: verdict == journal.ExitIntentAwaitingClose}, nil
		}''')

if cand in ("AQ", "B"):
    # record: 재확인으로 치워졌으면 판정 입력(수량)이 낡았을 수 있음.
    if cand == "AQ":
        rep('''			} else {
				o.clearDelay(m.position.ID)
				o.endClearStreak(m.position.ID)
			}''', '''			} else if cleared.reread && !o.a221SameQuantity(ctx, m) {
				// a221 후보 AQ: 취소 전 체결로 수량이 바뀌었으면 낡은 수량으로 무장하지 않음 — 지금처럼 다음 주기로 미룸.
				orderable = false
				judgement.ArmSuppressedReason = journal.ArmSuppressedWorkingOrder
			} else {
				o.clearDelay(m.position.ID)
				o.endClearStreak(m.position.ID)
			}''')
        s += '''
// a221SameQuantity 는 후보 AQ 의 수량 재확인임 — 원장의 현재 수량이 판정 입력 수량과 같은가.
func (o *ExitObserver) a221SameQuantity(ctx context.Context, m managed) bool {
	p, err := o.opts.Journal.CurrentPosition(ctx, m.position.AccountRef, m.position.Market, m.position.Symbol)
	if err != nil || p.ID != m.position.ID {
		return false
	}
	c, err := riskcalc.CompareDecimal(p.Quantity, m.position.Quantity)
	return err == nil && c == 0
}
'''
    else:  # B: 재확인으로 치워졌으면 이 판정은 무장하지 않고 같은 주기에 새 원장으로 다시 판정함.
        rep('''			} else {
				o.clearDelay(m.position.ID)
				o.endClearStreak(m.position.ID)
			}''', '''			} else if cleared.reread {
				// a221 후보 B: 치움이 원장을 바꿨으므로(발의 해제 · 종결 체결) 이 판정은 기록하지 않고 같은 주기에 새로 읽어 다시 판정함.
				return errA221JudgeAgain
			} else {
				o.clearDelay(m.position.ID)
				o.endClearStreak(m.position.ID)
			}''')
        rep('''		if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {
			cycle.Err = err
		}
	}''', '''		if err := o.judge(ctx, state, quote, observation, &cycle); errors.Is(err, errA221JudgeAgain) {
			again[state.position.ID] = true
		} else if err != nil && cycle.Err == nil {
			cycle.Err = err
		}
	}
	if len(again) > 0 {
		// a221 후보 B: 치움 뒤 한 번만 — 작업 집합을 새로 읽어(수량 · 상태 · 발의) 같은 시세로 다시 판정함.
		fresh, err := o.workingSet(ctx, &ExitCycle{})
		if err != nil && cycle.Err == nil {
			cycle.Err = err
		}
		for _, state := range fresh {
			if !again[state.position.ID] {
				continue
			}
			quote, ok := quotes[strings.ToUpper(strings.TrimSpace(state.position.Symbol))]
			if !ok || !o.quoteUsable(quote) {
				continue
			}
			if err := o.judge(ctx, state, quote, observation, &cycle); err != nil && cycle.Err == nil {
				cycle.Err = err
			}
		}
	}''')
        rep('''	cycle.Observed = len(quotes)
''', '''	cycle.Observed = len(quotes)
	again := map[string]bool{}
''')
        s += '''
var errA221JudgeAgain = errors.New("a221: judge again after the clear moved the ledger")
'''
open(p, 'w').write(s)
