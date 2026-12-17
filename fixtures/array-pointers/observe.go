package arrayptr

type Cell struct {
	Words [4]uint32
	Bytes [8]byte
}

func (c *Cell) Ptr() *[4]uint32 { return &c.Words }

func (c Cell) editCopy(value uint32) (uint32, *[4]uint32) {
	p := c.Ptr()
	p[0] = value
	return c.Words[0], p
}

func AliasAndReplace(x, y uint32) (uint32, uint32, uint32, uint32, int, int) {
	var c Cell
	a := &c.Words
	b := a
	window := b[1:3:4]
	a[1] = x
	b[2] = y
	oldX, oldY := window[0], window[1]
	c.Words = [4]uint32{2, 3, 5, 7}
	after := a[1]
	a[0], a[1] = a[1], a[0]
	return oldX, oldY, after, c.Words[0], len(window), cap(window)
}

func ReceiverCopy(before, after uint32) (uint32, uint32, uint32) {
	var c Cell
	c.Words[0] = before
	seen, p := c.editCopy(after)
	return seen, c.Words[0], p[0]
}

func Fresh(head uint32) *[4]uint32 {
	var c Cell
	c.Words[0] = head
	return &c.Words
}

func Write(p *[4]uint32, i int, value uint32) { p[i] = value }

func Window(p *[4]uint32) []uint32 { return p[0:3] }

func IsNil(p *[4]uint32) bool { return p == nil }

func mark(trace []int, digit int, result int) int {
	trace[0] = trace[0]*10 + digit
	return result
}

func Index(p *[4]uint32, trace []int, i int) uint32 { return p[mark(trace, 2, i)] }

func Slice(p *[4]uint32, trace []int, lo, hi int) []uint32 {
	return p[mark(trace, 3, lo):mark(trace, 4, hi)]
}

func Store(p *[4]uint32, trace []int, i int) {
	p[mark(trace, 5, i)] = uint32(mark(trace, 6, 7))
}

func noteEmpty(trace []int) *[4]uint32 {
	trace[0] = 8
	return nil
}

func NonDerefSizes(trace []int) (int, int) {
	var empty *[4]uint32
	l := len(noteEmpty(trace))
	return l, cap(empty)
}

func Empty() *[4]uint32 { return nil }

func PlainPointerParameter(p *[4]uint32) bool { return p != nil }

// In a live array-pointer graph, this explicit-capacity copy is still
// supported. The pointer and existing view refer to the same field.
func ContentControl(text string, payload uint32) (uint32, int, int) {
	var c Cell
	p := &c.Words
	w := p[0:2]
	p[0] = payload
	b := make([]byte, len(text))
	copy(b, []byte(text))
	return w[0], len(b), cap(b)
}
