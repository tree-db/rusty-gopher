package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestNativeBigIntOwnedApplicationOperands(t *testing.T) {
	src := `package ordinary
import (
	"encoding/json"
	"math/big"
)
func parsed(n json.Number) any {
	if v, ok := new(big.Int).SetString(n.String(), 10); ok { return v }
	return nil
}
func separate(n string) any {
	v, ok := new(big.Int).SetString(n, 10)
	if ok { return v }
	return nil
}
func makeWord(n int) *big.Int { return big.NewInt(int64(n)) }
func makeUnsigned(n uint) *big.Int { return new(big.Int).SetUint64(uint64(n)) }
func word(x int64) int64 { return x }
func effectfulWord(n int64) *big.Int { return big.NewInt(word(n)) }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "operand.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("example.invalid/native-int-operand-custody", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	shapes := proposeNativeBigIntShapes([]*Package{p})
	parents := parentNodes(f)
	seen := map[string]bool{}
	for call, fact := range shapes.calls {
		if fact.target == nil {
			continue
		}
		var owner *ast.FuncDecl
		for node := parents[call]; node != nil; node = parents[node] {
			if x, ok := node.(*ast.FuncDecl); ok {
				owner = x
				break
			}
		}
		if owner == nil {
			t.Fatal("did not find exact owning function declaration")
		}
		name := owner.Name.Name
		var approved bool
		switch fact.target.Name() {
		case "SetString":
			approved = nativeBigIntOwnedDecimal(p, fact, call, parents)
		case "NewInt":
			approved = nativeBigIntWordOperand(p, call.Args[0], types.Typ[types.Int64])
		case "SetUint64":
			approved = nativeBigIntWordOperand(p, call.Args[0], types.Typ[types.Uint64])
		default:
			t.Fatalf("unexpected operation %s", fact.target.Name())
		}
		switch name {
		case "parsed", "makeWord", "makeUnsigned":
			if !approved {
				t.Errorf("ordinary owned typed operands were not approved for %s", name)
			}
		case "separate", "effectfulWord":
			if approved {
				t.Errorf("unproved conditional or call operand was approved for %s", name)
			}
		default:
			t.Fatalf("unexpected owner %s", name)
		}
		seen[name] = true
	}
	if len(seen) != 5 {
		t.Fatalf("did not independently exercise all five exact constructor consumers: %v", seen)
	}
}
