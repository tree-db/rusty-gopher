package scalariface

type Meter interface {
	Step(int) int
	Value() int
}

type Plus struct{ N int }

func (p *Plus) Step(v int) int {
	if p == nil {
		return -v
	}
	p.N += v
	return p.N
}
func (p *Plus) Value() int {
	if p == nil {
		return -99
	}
	return p.N
}

type Twice struct{ N int }

func (p *Twice) Step(v int) int {
	if p == nil {
		return 100 + v
	}
	p.N += 2 * v
	return p.N
}
func (p *Twice) Value() int {
	if p == nil {
		return -89
	}
	return p.N
}

// This third compatible implementation is not boxed in the program.
type Unused struct{ N int }

func (p *Unused) Step(v int) int { return p.N + v + 1000 }
func (p *Unused) Value() int     { return p.N }

func New(mode, initial int) Meter {
	switch mode {
	case 0:
		return nil
	case 1:
		var a *Plus
		return a
	case 2:
		var b *Twice
		return b
	case 3:
		return &Plus{initial}
	default:
		return &Twice{initial}
	}
}

func Echo(m Meter) Meter      { return m }
func Nil(m Meter) bool        { return m == nil }
func Step(m Meter, n int) int { return m.Step(n) }
func Read(m Meter) int        { return m.Value() }

func Concrete(a *Plus) Meter { return a }

func SharedMark(initial, change int) (int, int, int) {
	c := &Plus{initial}
	m := Concrete(c)
	copy := Echo(m)
	before := copy.Value()
	m.Step(change)
	c.Step(2)
	return before, m.Value(), copy.Value()
}

func mark(trace []int, k int) int {
	trace[0] = 10*trace[0] + k
	return k
}

func fetch(m Meter, t []int) Meter { mark(t, 3); return m }

func Invoke(m Meter, t []int) int {
	return fetch(m, t).Step(mark(t, 4))
}

type Gauge struct{ F float64 }

func (g *Gauge) rhs(trace []int, replace float64) float64 { mark(trace, 7); g.F = replace; return 1.0 }

func FloatFields(initial, replacement, divisor float64, t []int) (float64, float64, float64, float64) {
	g := &Gauge{initial}
	g.F += g.rhs(t, replacement)
	a := g.F
	g.F -= 2
	b := g.F
	g.F *= 3
	c := g.F
	g.F /= divisor
	return a, b, c, g.F
}

func Sequenced(m Meter, t []int, divisor int) (int, int) {
	got := Invoke(m, t)
	return 1 / divisor, got
}
