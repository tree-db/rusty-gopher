package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"math/bits"
	"strings"
	"testing"
)

const externalFixedTableSource = `package sample_test
type measure = struct { leading int; parity uint8; negative int8 }
var readings [12]measure
func init() {
	readings[0] = measure{4, 0, -1}
	for row := 1; row < len(readings); row++ {
		bits := uint8(row)
		count := 0
		for bits&8 == 0 {
			bits <<= 1
			count++
		}
		readings[row].leading = count
		parity := uint8(0)
		bits = uint8(row)
		for bits != 0 {
			parity += bits & 1
			bits >>= 1
		}
		readings[row].parity = parity & 1
		value := int8(row)
		value <<= 7
		value >>= 80
		readings[row].negative = value
	}
}
func leadingAt(row uint8) int { return readings[row].leading }
func parityAt(row int) uint8 { return readings[row].parity }
func negativeAt(row int) int8 { return (readings[row]).negative }
`

func TestExternalFixedTableInit(t *testing.T) {
	for _, tt := range []struct {
		name, source, reason string
	}{
		{"all rows", externalFixedTableSource, ""},
		{"large false constant guard", strings.Replace(externalFixedTableSource, "count := 0", "count := 0; for 1<<63 < 0 { count++ }", 1), ""},
		{"pre-init helper read", externalFixedTableSource + "var early = leadingAt(3)\n", "pre-init fixture"},
		{"pre-init direct read", externalFixedTableSource + "var early = readings[3].leading\n", "after init"},
		{"divergent shift", strings.Replace(externalFixedTableSource, "bits <<= 1", "bits <<= 0", 1), "terminate"},
		{"large true constant guard", strings.Replace(externalFixedTableSource, "count := 0", "count := 0; for 0 < 1<<63 { count++ }", 1), "terminate"},
		{"negative shift", strings.Replace(externalFixedTableSource, "value >>= 80", "count = -1; value >>= count", 1), "negative shift"},
		{"out of range", strings.Replace(externalFixedTableSource, "readings[row].leading", "readings[row+12].leading", 1), "current row"},
		{"shadowed counter", strings.Replace(externalFixedTableSource, "bits <<= 1", "bits := bits; bits <<= 1; _ = bits", 1), "local"},
		{"body global write", strings.Replace(externalFixedTableSource, "count++", "observed++; count++", 1) + "var observed int\n", "local"},
		{"dead effect", strings.Replace(externalFixedTableSource, "bits <<= 1", "bits <<= 1; for bits < 0 { println(bits) }", 1), "guarded"},
		{"pre-init other init", externalFixedTableSource + "func init() { println(readings[3].leading) }\n", "after init"},
		{"escaped row", externalFixedTableSource + "func escape() *int { return &readings[3].leading }\n", "after init"},
		{"escaped array", externalFixedTableSource + "func escape() []measure { return readings[:] }\n", "after init"},
		{"written field", externalFixedTableSource + "func mutate() { readings[3].leading++ }\n", "after init"},
		{"other alias use", externalFixedTableSource + "func unrelated() measure { return measure{} }\n", "alias"},
		{"incomplete row", strings.Replace(externalFixedTableSource, "readings[row].negative = value", "count = int(value)", 1), "every field"},
		{"out of row budget", strings.Replace(externalFixedTableSource, "[12]measure", "[4097]measure", 1), "row budget"},
		{"out of byte budget", strings.ReplaceAll(strings.Replace(externalFixedTableSource, "[12]measure", "[1024]measure", 1), "negative", strings.Repeat("a", 1500)), "byte budget"},
		{"out of operation budget", strings.Replace(strings.Replace(externalFixedTableSource, "[12]measure", "[2048]measure", 1), "bits := uint8(row)", "ticks := 0; for ticks != 128 { ticks++ }; for ticks != 0 { ticks-- }; bits := uint8(row|1)", 1), "operation budget"},
		{"out of inline budget", strings.Replace(externalFixedTableSource, "[12]measure", "[4096]measure", 1), "inline budget"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, p := lexicalTestRecordProbe(t, map[string][]byte{"fixture_test.go": []byte(tt.source)})
			f := p.Files[0]
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Name.Name != "init" {
					continue
				}
				table, plan, reason := c.planExternalTableInit(p, f, fn)
				if tt.reason != "" {
					if table != nil || plan != nil || !strings.Contains(reason, tt.reason) {
						t.Fatalf("want refusal containing %q, got table=%v plan=%v reason=%q", tt.reason, table, plan != nil, reason)
					}
					return
				}
				if table == nil || plan == nil || reason != "" {
					t.Fatalf("fixed table refused: %q", reason)
				}
				want := [3]int64{4, 0, -1}
				for row := 0; row < 12; row++ {
					if row != 0 {
						want = [3]int64{int64(4 - bits.Len8(uint8(row))), int64(bits.OnesCount8(uint8(row)) % 2), -int64(row % 2)}
					}
					for f, value := range want {
						if got := int64(plan.fixed.values[row*len(want)+f]); got != value {
							t.Fatalf("row %d field %d: got %d, want %d", row, f, got, value)
						}
					}
				}
				return
			}
			t.Fatal("missing fixture init")
		})
	}
}

func TestExternalFixedTableReadOrder(t *testing.T) {
	const source = externalFixedTableSource + `
var observed int
const rowZero = 0
func mark() int { observed++; return observed }
func markValue(value int) int { return value + mark() }
func sum(a, b int) int { return a + b }
`
	for _, tt := range []struct {
		name, body string
		refuse     bool
	}{
		{"call after read", "return readings[i].leading + mark()", true},
		{"call before read", "return mark() + readings[i].leading", true},
		{"sibling arguments", "return sum(readings[i].leading, mark())", true},
		{"call after constant read", "return readings[0].leading + mark()", false},
		{"call before constant read", "return mark() + readings[0].leading", false},
		{"constant in sibling arguments", "return sum((readings[(rowZero)]).leading, mark())", false},
		{"unrelated trap in sibling arguments", "return sum(readings[0].leading + 1/i, mark())", true},
		{"read alone", "return readings[i].leading + 1", false},
		{"sequenced statements", "value := readings[i].leading; return value + mark()", false},
		{"call owns the read", "return markValue(readings[i].leading)", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, p := lexicalTestRecordProbe(t, map[string][]byte{
				"fixture_test.go": []byte(source + "func probe(i int) int { " + tt.body + " }\n"),
			})
			file := p.Files[0]
			var probe *ast.FuncDecl
			var fixed *externalFixedTableInit
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				switch fn.Name.Name {
				case "init":
					table, plan, reason := c.planExternalTableInit(p, file, fn)
					if table == nil || plan == nil || plan.fixed == nil || reason != "" {
						t.Fatalf("fixed table refused: %q", reason)
					}
					p.externalTables = map[*types.Var]*externalTableInit{table: plan}
					fixed = plan.fixed
				case "probe":
					probe = fn
				}
			}
			var read *ast.IndexExpr
			for index := range fixed.reads {
				if probe.Pos() <= index.Pos() && index.End() <= probe.End() {
					read = index
				}
			}
			if read == nil {
				t.Fatal("probe does not read the proved fixed table")
			}
			var trap ast.Node = read
			ast.Inspect(probe.Body, func(n ast.Node) bool {
				if div, ok := n.(*ast.BinaryExpr); ok && div.Op == token.QUO {
					trap = div
				}
				return true
			})
			defer func() {
				got := recover()
				if !tt.refuse && got == nil {
					return
				}
				at := c.fs.Position(trap.Pos())
				want := Reject{"unsupported", at.Filename, at.Line, at.Column, "fixed record table graph mixes calls with potentially trapping operands"}
				if !tt.refuse || got != want {
					t.Fatalf("sibling trap check: got %#v, want refusal=%v at %v", got, tt.refuse, at)
				}
			}()
			(Emitter{c: c, p: p}).checkMapOrder(probe.Body)
		})
	}
}
