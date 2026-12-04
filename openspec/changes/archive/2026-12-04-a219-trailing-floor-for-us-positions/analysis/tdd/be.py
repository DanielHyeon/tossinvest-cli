# a219 3.1 — US 본전 · 경계 리터럴의 독립 계산(Go 비용 모형 · ScaledPrice 를 부르지 않음).
# 본전은 costs.BreakEvenSellPriceWithFloor 의 float64 식(DefaultModel US 요율)을 같은 IEEE 754 연산 순서로 재현, 경계(× 1.007)는 Decimal 정확 곱.
# 실행: python3 be.py
from decimal import Decimal, getcontext
getcontext().prec = 60
def fmt(v):  # strconv.FormatFloat(v,'f',-1,64) 와 같은 최단 표기(지수 없이)
    d = Decimal(repr(v))
    s = format(d, 'f')
    return s
def be(entry, qty, buy=0.005, fx=0.005, sell=0.005, reg=0.001):
    p, q = float(entry), float(qty)
    notional = p*q
    commission = notional*buy; tax = 0.0; f = notional*fx
    total = float(fmt(commission + tax + f))
    rate = sell + reg + fx
    return fmt((notional + total + 0.0) / (q*(1-rate)))
for e,qn in [("70000","10"),("100","1"),("0.5123","1000"),("23.45","3"),("200","1"),("50","2")]:
    b = be(e,qn)
    m = Decimal(b)*Decimal("1.007")
    print(e, qn, "BE", b, "BEx1.007", format(m,'f'), "BE/0.98", format(Decimal(b)/Decimal("0.98"),'f')[:20], "entryx1.012", format(Decimal(e)*Decimal("1.012"),'f'))
