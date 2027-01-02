package compiler

import (
	"go/types"
	"testing"
)

const typedIRGuardedLocalErrorTupleSource = `package main
import ("errors"; "fmt")
func checked(v int) (int,error) {
 if v==0 {return 0,errors.New("empty")}
 return v,nil
}
func check(v int) error {
 n,err:=checked(v)
 if err!=nil {return fmt.Errorf("first %d: %w",n,err)}
 n,err=checked(n+1)
 if err!=nil {return fmt.Errorf("second %d: %w",n,err)}
 return nil
}
func main(){println(check(4)==nil)}
`

const typedIRGuardedLocalErrorShortSource = `package main
import ("errors"; "fmt")
func checked(v int) error {
 if v==0 {return errors.New("empty")}
 return nil
}
func work(v int) error {
 if issue:=checked(v); issue!=nil {return fmt.Errorf("context: %w",issue)}
 return nil
}
func main(){println(work(7)==nil)}
`

// Checked ordinary source-only observations. No target program or dormant
// error branch is executed by this test.
func TestTypedIRGuardedLocalErrorWrapSource(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		count  int
	}{
		{"tuple-reassignment", typedIRGuardedLocalErrorTupleSource, 2},
		{"short-declaration", typedIRGuardedLocalErrorShortSource, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := readableStraightActualSource(t, tc.source)
			b, err := prepareTypedIRReachableFunctions(p)
			if err != nil || b == nil || b.Graph == nil {
				t.Fatal("actual reachable graph", err)
			}
			if err := lowerTypedIRInstances(p, b); err != nil {
				t.Fatal(err)
			}
			if err := verifyTypedIR(p); err != nil {
				t.Fatal(err)
			}
			q := &typedIRInterfacePlanner{program: p, familyBindings: b}
			count := 0
			for _, f := range p.Functions {
				if f == nil || f.Body == nil || len(f.Blocks) < 2 {
					continue
				}
				d, err := q.nativeFmtDomainCensus(f)
				if err != nil {
					t.Fatal(err)
				}
				for _, block := range f.Blocks[1:] {
					for _, call := range block.Instrs {
						if call.Op != IRCall || call.Symbol == 0 || int(call.Symbol) >= len(p.Symbols) {
							continue
						}
						origin, _ := p.Symbols[call.Symbol].Object.(*types.Func)
						if origin == nil || origin.Pkg() == nil || origin.Pkg().Path() != "fmt" ||
							origin.Name() != "Errorf" || origin.Pkg().Scope().Lookup("Errorf") != origin {
							continue
						}
						if len(call.Inputs) != 2 {
							t.Fatal("actual normalized Errorf call")
						}
						pack, _, ok := typedIRSelectedValueProducer(f, call.Inputs[1])
						if !ok || pack.Op != IRComposite || len(pack.Inputs) == 0 {
							t.Fatal("actual sequential argument pack")
						}
						wrapped := pack.Inputs[len(pack.Inputs)-1]
						value := wrapped
						seen := make(map[IRValueID]bool)
						var slot IRSymbolID
						for {
							if seen[value] {
								t.Fatal("actual wrapped value cycle")
							}
							seen[value] = true
							op, _, ok := typedIRSelectedValueProducer(f, value)
							if !ok {
								t.Fatal("missing actual wrapped operand")
							}
							if op.Op == IRLoad && len(op.Places) == 1 && op.Places[0] != 0 && int(op.Places[0]) < len(f.Places) {
								slot = f.Places[op.Places[0]].Symbol
								break
							}
							if (op.Op != IRBox && op.Op != IRConvert) || len(op.Inputs) != 1 {
								t.Fatal("actual wrapped local sample", op.Op)
							}
							value = op.Inputs[0]
						}
						if d.definite[value] || !d.provedGuardedLocalErrorOperand(value, slot) {
							t.Fatal("actual guarded lexical sample not proved", f.Symbol, value, slot)
						}
						if err := d.wrapErrorOperand(wrapped, map[IRValueID]bool{}); err != nil {
							t.Fatal("actual ordinary wrap nonnil domain", err)
						}
						count++
					}
				}
			}
			if count != tc.count {
				t.Fatal("different actual guarded source roster", count)
			}
			if err := p.checkSourceSnapshot(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
