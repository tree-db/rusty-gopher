package main

type Counter struct {
	Base uint32
	Step uint32
}

func (m *Counter) Add(delta uint32) uint32 {
	if m == nil {
		return delta + 1
	}
	m.Base += delta * m.Step
	return m.Base
}

func Scale(value uint32) uint32 {
	return value*2 + 1
}

func sample(pointer *Counter) *Counter {
	return pointer
}

func repoint(slot **Counter, next *Counter) uint32 {
	old := *slot
	old.Step += 3
	*slot = next
	return 4
}

func Combine(pointer *Counter, value uint32) uint32 {
	return pointer.Add(value) + Scale(value)
}
