package widths

import "testing"

func TestWidths(t *testing.T) {
	if Neg8(0) != 0 || Neg8(1) != 255 || Neg8(255) != 1 || Neg8(128) != 128 {
		t.Fatal("byte negation stays at byte width")
	}
	if Neg16(1) != 65535 || Neg16(0x8000) != 0x8000 ||
		Neg32(1) != 4294967295 || Neg32(0x80000000) != 0x80000000 {
		t.Fatal("negation wraps at 16 and 32 bits")
	}
	if Neg64(1) != ^uint64(0) || NegWord(1) != ^uint(0) ||
		Neg64(0x8000000000000000) != 0x8000000000000000 {
		t.Fatal("uint64 and amd64 uint negation wrap at 64 bits")
	}
}

func TestNamedRegister(t *testing.T) {
	if got := Register(3).Negate(); got != 65533 {
		t.Fatal("named unsigned operand preserves its type and width")
	}
}

func TestSideEffectOnce(t *testing.T) {
	s := []uint16{6}
	if got := NegNext(s); got != 65529 {
		t.Fatal("negation wraps the exact value returned by the operand")
	}
	if s[0] != 7 {
		t.Fatal("unary negation must evaluate its operand once")
	}
}
