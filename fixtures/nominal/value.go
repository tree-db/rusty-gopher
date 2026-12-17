package nominal

import "fixtures.test/nominal/other"

type Code string
type Backup string
type Count uint8

const Default Count = 255

func (c Code) Byte(i int) byte   { return c[i] }
func (b Backup) Byte(i int) byte { return b[i] + 1 }
func (c Count) Next() Count      { return c + 1 }
func SampleValues() (byte, byte, byte, Count) {
	var a = Code("ABC")
	var b = Backup(a[1:])
	var c = other.Code("Z")
	return a.Byte(0), b.Byte(0), c.Byte(0), Default.Next()
}
