package shape

type First = Record
type Second = First

func Copy(p First) Second {
	p.File++
	return p
}

func Zero() First {
	var result Second
	return result
}

func (p *First) SetSub(sub uint16) {
	p.Sub = sub
}

func (p First) AliasPacked() uint64 {
	return p.Packed()
}
