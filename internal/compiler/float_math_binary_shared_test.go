package compiler

import (
	"strings"
	"testing"
)

func TestExactStockBinary64ValueSharesCanonicalGoReturns(t *testing.T) {
	for _, op := range []string{"Hypot", "Min", "Max", "Nextafter", "Remainder"} {
		got := exactStockBinaryFloatValue(op, "original_left()", "original_right()")
		if strings.Count(got, "original_left()") != 1 || strings.Count(got, "original_right()") != 1 ||
			strings.Index(got, "original_left()") >= strings.Index(got, "original_right()") ||
			strings.Count(got, canonicalGoNaNFloat64Expr) != 1 || strings.Contains(got, "f64::NAN") {
			t.Fatalf("%s did not preserve one ordered operand and the canonical Go return: %s", op, got)
		}
	}
	if exactStockBinaryFloatValue("Pow", "x", "y") != "" ||
		exactStockBinaryFloatValue("Max", "x", "") != "" {
		t.Fatal("unowned binary or missing operand gained the exact stock renderer")
	}
}
