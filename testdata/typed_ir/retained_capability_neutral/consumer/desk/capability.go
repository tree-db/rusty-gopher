package desk

type reader interface {
	At(uint32) uint32
}

type writer interface {
	Set(uint32, uint32)
}

type sized interface {
	Size() uint32
}

type rich interface {
	At(uint32) uint32
	Set(uint32, uint32)
	Size() uint32
}

type panel struct {
	values [2]uint32
}

func (p *panel) At(i uint32) uint32 {
	if p == nil {
		return 1000
	}
	return p.values[i]
}

func (p *panel) Set(i, value uint32) {
	if p != nil {
		p.values[i] = value
	}
}

func (p *panel) Size() uint32 {
	if p == nil {
		return 0
	}
	return uint32(len(p.values))
}

type simple struct {
	value uint32
}

func (s *simple) At(_ uint32) uint32 {
	return s.value
}

type retained struct {
	current reader
	change writer
	extent sized
	full rich
	writeOK bool
	sizeOK bool
	richOK bool
}

func hold(r reader) *retained {
	return holdWithGate(r, true)
}

func holdWithGate(r reader, fullEnabled bool) *retained {
	out := &retained{current: r}
	if w, ok := r.(writer); ok {
		out.change = w
		out.writeOK = true
	}
	if s, ok := r.(sized); ok {
		out.extent = s
		out.sizeOK = true
	}
	if fullEnabled {
		if f, ok := r.(rich); ok {
			out.full = f
			out.richOK = true
		}
	}
	return out
}

func pair(r reader, w writer, i, value uint32) (uint32, uint32) {
	before := r.At(i)
	w.Set(i, value)
	return before, r.At(i)
}

func sample(h *retained) reader {
	return h.current
}

func repoint(h *retained, replacement reader, old writer) uint32 {
	h.current = replacement
	old.Set(1, 29)
	return 1
}
