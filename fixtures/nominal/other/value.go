package other

type Code string

func (c Code) Byte(i int) byte { return c[i] }
