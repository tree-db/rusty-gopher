package compiler

import (
	"go/token"
	"go/types"
	"testing"
)

func TestExampleFixedBinary64PrecisionUsesTheRealFormatCursor(t *testing.T) {
	e := Emitter{}
	one := "%.2f"
	if end, ok := e.exampleFixedFloatPrecision(one, 1, types.Typ[types.Float64]); !ok || end != len(one)-1 {
		t.Fatalf("one fixed float did not consume its real verb: %d, %v", end, ok)
	}
	zeroFlagWithoutWidth := "%0.2f"
	if end, ok := e.exampleFixedFloatPrecision(zeroFlagWithoutWidth, 1, types.Typ[types.Float64]); !ok || end != len(zeroFlagWithoutWidth)-1 {
		t.Fatalf("fixed float with a zero flag but no width did not consume its real verb: %d, %v", end, ok)
	}
	two := "%.2f, %.2f\n"
	var ends []int
	for i := range two {
		if two[i] == '%' {
			end, ok := e.exampleFixedFloatPrecision(two, i+1, types.Typ[types.Float64])
			if !ok || two[end] != 'f' {
				t.Fatalf("fixed float %d in the two-lane Example did not advance: %d, %v", i, end, ok)
			}
			ends = append(ends, end)
		}
	}
	if len(ends) != 2 || ends[0] != 3 || ends[1] != 9 {
		t.Fatalf("incorrect fixed width cursors for both original operands: %v", ends)
	}
	n := types.NewNamed(types.NewTypeName(token.NoPos, nil, "Named", nil), types.Typ[types.Float64], nil)
	for _, tc := range []struct {
		format string
		t      types.Type
	}{
		{"%.*f", types.Typ[types.Float64]},
		{"%.33f", types.Typ[types.Float64]},
		{"%.2x", types.Typ[types.Float64]},
		{"%05.2f", types.Typ[types.Float64]},
		{"%.2f", types.Typ[types.Float32]},
		{"%.2f", types.Typ[types.Int]},
		{"%.2f", n},
	} {
		if _, ok := e.exampleFixedFloatPrecision(tc.format, 1, tc.t); ok {
			t.Fatalf("accepted unsupported example format %q with %s", tc.format, tc.t)
		}
	}
}
