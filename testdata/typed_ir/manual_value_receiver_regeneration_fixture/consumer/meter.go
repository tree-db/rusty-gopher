package main

type Meter struct {
	Base uint32
	Step uint32
}

func (m Meter) Add(value uint32) uint32 {
	m.Base += value
	return m.Base + m.Step
}

func (m Meter) Scale(value uint32) uint32 {
	return m.Base*m.Step + value
}

func Combine(m Meter, value uint32) uint32 {
	return m.Add(value) + m.Scale(value)
}

func sample(m *Meter) Meter {
	return *m
}

func bump(m *Meter) uint32 {
	m.Base++
	return 7
}
