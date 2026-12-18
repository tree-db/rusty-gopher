package fields

type state struct {
	x int
	b []byte
}

func (s *state) tick(n int) { s.x += n }
func Mark() int {
	v := state{x: 5, b: []byte{7, 8}}
	v.tick(3)
	p := &v
	old := p.b
	p.b = []byte{15, 16}
	old[0] = 30
	remaining := p.b
	remaining[1] = 17
	before := p.x
	p.tick(10)
	return before*100000 + v.x*1000 + int(p.b[1])*10 + int(old[0])
}
func NilRead() int { var s *state; return s.x }

type explicitOnly struct{ x int }

func (s *explicitOnly) tick()       { s.x++ }
func NoWitness(p *explicitOnly) int { return p.x }

// The optimization applies only to an identifier receiver. Keep calls and
// dereference ordering on the ordinary read path.
func through(p *state) *state { p.tick(2); return p }
func Through() int            { s := state{x: 4}; return through(&s).x }

type Public struct{ x int }

func (s *Public) Tick() { s.x++ }
func PublicRead() int   { s := Public{x: 41}; s.Tick(); return s.x }
