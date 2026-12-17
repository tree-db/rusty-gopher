package scope

const (
	Public  int16  = 23
	Local          = 2
	Block   int64  = -19
	Result  uint32 = 40
	For            = 17
	Branch         = 31
	Receive        = 19
	Across  int    = 7
	Plain   bool   = true
	Field          = 33
	Folded         = 5
	Ω       int16  = 8
)

func Parameter(Public int16) int16 { return Public }
func SliceLocal(buf []byte) byte {
	Local := buf[0]
	return Local
}
func PackageLocal() int { return Local }

func BlockScope() (int64, int64, int64) {
	before := Block
	var inner int64
	{
		Block := int64(71)
		inner = Block
	}
	return before, inner, Block
}
func NamedResult() (Result uint32) { Result = 6; return }

func ForScope() (int, int) {
	sum := 0
	for For := 0; For < 4; For++ {
		sum += For
	}
	return sum, For
}

type Code int64

func (c Code) Error() string { return "code" }
func Select(err error) int {
	switch Branch := err.(type) {
	case Code:
		return int(Branch)
	default:
		return BranchCode()
	}
}
func BranchCode() int { return Branch }

type Card struct{ Field int }

func (Receive Card) Number() int { return Receive.Field }
func CardNumber() int            { return Card{Field: 13}.Number() }
func Flag(Plain bool) bool       { return Plain }
func Unicode(Ω int16) int16      { return Ω }
func LocalConstant() int         { const Folded = 13; return Folded }
