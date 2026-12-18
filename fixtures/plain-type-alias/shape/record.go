package shape

type Record struct {
	File uint32
	Off  uint64
	Hint uint32
	Sub  uint16
}

func (p Record) Packed() uint64 {
	return p.Off ^ uint64(p.File)<<32 ^ uint64(p.Hint)<<16 ^ uint64(p.Sub)
}

func New(file uint32, off uint64, hint uint32, sub uint16) Record {
	return Record{File: file, Off: off, Hint: hint, Sub: sub}
}
