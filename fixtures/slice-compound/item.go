package item

func Signed(a []int8, i int, v int8, count int, op int) {
	switch op {
	case 0:
		a[i] += v
	case 1:
		a[i] -= v
	case 2:
		a[i] *= v
	case 3:
		a[i] /= v
	case 4:
		a[i] %= v
	case 5:
		a[i] &= v
	case 6:
		a[i] |= v
	case 7:
		a[i] ^= v
	case 8:
		a[i] &^= v
	case 9:
		a[i] <<= count
	default:
		a[i] >>= count
	}
}

func Unsigned(a []uint64, i int, v uint64, count uint64, op int) {
	switch op {
	case 0:
		a[i] += v
	case 1:
		a[i] -= v
	case 2:
		a[i] *= v
	case 3:
		a[i] /= v
	case 4:
		a[i] %= v
	case 5:
		a[i] &= v
	case 6:
		a[i] |= v
	case 7:
		a[i] ^= v
	case 8:
		a[i] &^= v
	case 9:
		a[i] <<= count
	default:
		a[i] >>= count
	}
}

func Float(a []float64, i int, v float64, op int) {
	switch op {
	case 0:
		a[i] += v
	case 1:
		a[i] -= v
	case 2:
		a[i] *= v
	default:
		a[i] /= v
	}
}

type Word uint16
type Words []Word

func WordStore(a Words, i int, v Word) { a[i] ^= v }

func Pack(a []byte, i int) { a[i>>3] |= byte(1 << uint(i&7)) }
func SharedRead(a []int, i, j int) {
	a[i] |= a[j]
}

func host(a, trace []int) []int {
	trace[0] = trace[0]*10 + 1
	return a
}
func index(i int, trace []int) int {
	trace[0] = trace[0]*10 + 2
	return i
}
func rhs(a, trace []int, v int) int {
	trace[0] = trace[0]*10 + 3
	if len(a) != 0 {
		a[0] = 100
	}
	return v
}

func ViaCalls(a, trace []int, i int)        { host(a, trace)[index(i, trace)] += rhs(a, trace, 3) }
func FreeTrap(a []int, i, d int)            { a[i] += 1 / d }
func RequiredTrap(a, trace []int, i, d int) { a[i] += rhs(a, trace, 1/d) }
func hiddenDivide(d int) int                { return 1 / d }
func HiddenRHS(a []int, i, d int)           { a[i] += hiddenDivide(d) }
func HiddenIndex(a, trace []int, d int)     { a[hiddenDivide(d)] += rhs(a, trace, 3) }
