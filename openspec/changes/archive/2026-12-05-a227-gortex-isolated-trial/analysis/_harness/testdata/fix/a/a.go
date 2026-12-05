package a

type I interface{ M() }

type T struct{}

func (T) M() {}

func (t *T) P() {}

func F() int { return 1 }

func G[X any](x X) X { return x }

type L[X any] struct{ x X }

func (l L[X]) Get() X { return l.x }

var V = F()

func init() { F() }

func Caller() {
	F()
	_ = G[int](1)
	_ = G(2)
	func() { F() }()
	var i I = T{}
	i.M()
	f := F
	_ = f
	t := &T{}
	g := t.P
	g()
	var l L[int]
	_ = l.Get()
}
