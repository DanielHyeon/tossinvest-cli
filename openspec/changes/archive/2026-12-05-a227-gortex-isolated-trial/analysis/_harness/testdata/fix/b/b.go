package b

// U 는 a.I 를 a 를 import 하지 않고 구조적으로 구현함(universeImpls 가 잡아야 함).
type U struct{}

func (U) M() {}
