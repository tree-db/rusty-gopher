package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

const typedIRRefusalLocationBytes = "native bytes comparison does not own stock named storage type"

func TestTypedIRRefusalLocationBytes(t *testing.T) {
	// Keep the earliest witness on Reader as checked Buffer cases are admitted.
	const source = "package a\nimport \"bytes\"\nfunc Size() int {\n\treader := bytes.NewReader(nil)\n\treturn reader.Len()\n}\n"
	const other = "package z\nimport \"bytes\"\nfunc Size() int { return bytes.NewBuffer(nil).Len() }\n"
	for _, redirect := range []bool{false, true} {
		t.Run(fmt.Sprintf("reverse=%t", redirect), func(t *testing.T) {
			module := "example.test/storage"
			call := "a.Size() + z.Size()"
			line := 4
			contents := source
			if redirect {
				module = "example.test/moved"
				call = "z.Size() + a.Size()"
				contents = "\n//line misleading.go:100\n" + source
				line += 2
			}
			files := []refusalLocationFile{
				{"go.mod", "module " + module + "\n\ngo 1.23\n"},
				{"case.go", fmt.Sprintf(`package main
import (
	"bytes"
	%q
	%q
)
func unused() int { return bytes.NewBuffer(nil).Len() }
func main() { println(%s) }
`, module+"/a", module+"/z", call)},
				{"a/case.go", contents},
				{"z/case.go", other},
			}
			if redirect {
				slices.Reverse(files)
			}
			checkTypedIRRefusalLocation(t, files, "omit", Reject{
				Code: "typed-ir-unsupported", Path: "a/case.go", Line: line, Column: 12,
				Detail: typedIRRefusalLocationBytes,
			})
		})
	}
}

func TestTypedIRRefusalLocationDiscardedResult(t *testing.T) {
	checkTypedIRRefusalLocation(t, []refusalLocationFile{
		{"go.mod", "module example.test/discarded\n\ngo 1.23\n"},
		{"call.go", `package main
import "bytes"
func unused(){ bytes.NewReader(nil) }
func main(){
	bytes.NewReader(nil)
}
`},
	}, "omit", Reject{
		Code: "typed-ir-unsupported", Path: "call.go", Line: 5, Column: 2,
		Detail: typedIRRefusalLocationBytes,
	})
}

func TestTypedIRRefusalLocationInitializer(t *testing.T) {
	checkTypedIRRefusalLocation(t, []refusalLocationFile{
		{"go.mod", "module example.test/initializers\n\ngo 1.23\n"},
		{"first.go", `package main
func seed() int { return 1 }
var first = seed()
func main(){ println(second) }
`},
		{"second.go", `package main
import "fmt"
var second = fmt.Sprintf("%d %d", first, nil)
`},
	}, "omit", Reject{
		Code: "typed-ir-unsupported", Path: "second.go", Line: 3, Column: 42,
		Detail: "typed fmt nil directive is not yet implemented",
	})
}

func TestTypedIRRefusalLocationFileOwnership(t *testing.T) {
	p := &IRProgram{Files: []IRFile{
		{},
		{ID: 1, Package: 1, Source: []byte("pair()")},
		{ID: 2, Package: 1, Source: []byte("pair()")},
		{ID: 3, Package: 2, Source: []byte("pair()")},
	}}
	fn := &IRFunction{File: 1, Package: 1}
	for _, synthetic := range []bool{false, true} {
		fn.InitOwner = synthetic
		for _, id := range []IRFileID{0, 1, 2, 3, 4} {
			span := IRSpan{File: id, End: 6}
			if p.ownsRefusalSpan(fn, span) != (id == 1 || synthetic && id == 2) {
				t.Errorf("unexpected ownership for synthetic=%t file=%d", synthetic, id)
			}
		}
	}
}

func TestTypedIRRefusalLocationBytesInitializer(t *testing.T) {
	for _, tc := range []struct {
		name, init, helper string
		column             int
	}{
		{"discard first", "_, second = pair()", "func pair() (*bytes.Reader, int) { return nil, first }", 17},
		{"discard last", "second, _ = pair()", "func pair() (int, *bytes.Reader) { return first, nil }", 17},
		{"single", "second = bytes.NewReader(nil)", "", 14},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTypedIRRefusalLocation(t, []refusalLocationFile{
				{"go.mod", "module example.test/initializers\n\ngo 1.23\n"},
				{"first.go", `package main
import "bytes"
func seed() int { return 1 }
var first = seed()
func unused(){ bytes.NewReader(nil) }
`},
				{"second.go", "package main\nimport \"bytes\"\nvar " + tc.init + "\n" + tc.helper + "\n"},
				{"third.go", "package main\nfunc main(){ _ = second }\n"},
			}, "omit", Reject{
				Code: "typed-ir-unsupported", Path: "second.go", Line: 3, Column: tc.column,
				Detail: typedIRRefusalLocationBytes,
			})
		})
	}
}

func TestTypedIRRefusalLocationCallForms(t *testing.T) {
	for _, test := range []struct {
		name, src, detail string
		line, column      int
	}{
		{"go", "import \"bytes\"\nfunc main(){ go bytes.NewReader(nil) }", typedIRRefusalLocationBytes, 3, 17},
		{"defer", "import \"bytes\"\nfunc main(){ defer bytes.NewReader(nil) }", typedIRRefusalLocationBytes, 3, 20},
		{"interface", "import \"bytes\"\ntype I interface { Get() *bytes.Reader }\nfunc use(x I){x.Get()}\nfunc main(){use(nil)}", typedIRRefusalLocationBytes, 4, 15},
		{"multiple", "import \"bytes\"\ntype I interface { Get() (*bytes.Reader, int) }\nfunc use(x I){_, n := x.Get(); _ = n}\nfunc main(){use(nil)}", typedIRRefusalLocationBytes, 4, 23},
		{"multiple second", "import \"bytes\"\ntype I interface { Get() (int, *bytes.Reader) }\nfunc unused(x I){x.Get()}\nfunc use(x I){n, _ := x.Get(); _ = n}\nfunc main(){use(nil)}", typedIRRefusalLocationBytes, 5, 23},
		{"named variadic", "import \"bytes\"\nfunc observe(xs ...bytes.Reader){}\nfunc main(){observe()}", typedIRRefusalLocationBytes, 3, 17},
		{"tuple operand", "import \"fmt\"\nfunc pair() (int, *int) { return 1, nil }\nfunc main(){ fmt.Println(pair()) }", "typed-ir native fmt directive for dynamic *int is not yet implemented", 4, 26},
		{"wrapped", "import \"fmt\"\nfunc main(){ fmt.Errorf(\"%d %w\", 1, nil) }", "typed fmt.Errorf %w requires a proved nonnil dynamic error operand", 3, 37},
		{"deferredFmt", "import \"fmt\"\nfunc main(){ defer fmt.Printf(\"%d\", nil) }", "typed fmt nil directive is not yet implemented", 3, 37},
		{"formatOnly", "import \"fmt\"\nfunc main(){ fmt.Errorf(\"%+w\", nil) }", "typed fmt.Errorf requires at most one ordinary %w directive", 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := "site.go"
			if test.line == 0 {
				path = ""
			}
			checkTypedIRRefusalLocation(t, []refusalLocationFile{
				{"go.mod", "module example.test/case\n\ngo 1.23\n"},
				{"site.go", "package main\n" + test.src + "\n"},
			}, "omit", Reject{Code: "typed-ir-unsupported", Path: path, Line: test.line, Column: test.column, Detail: test.detail})
		})
	}
}

func TestTypedIRRefusalLocationBytesAnnotation(t *testing.T) {
	checkTypedIRRefusalLocation(t, []refusalLocationFile{
		{"go.mod", "module example.test/annotation\n\ngo 1.23\n"},
		{"binding.go", `package main
import "bytes"
func main() {
	var reader bytes.Reader
	println(reader.Len())
}
`},
	}, "omit", Reject{
		Code: "typed-ir-unsupported", Path: "binding.go", Line: 4, Column: 13,
		Detail: typedIRRefusalLocationBytes,
	})
}

func TestTypedIRRefusalLocationUnnamed(t *testing.T) {
	checkTypedIRRefusalLocation(t, []refusalLocationFile{
		{"go.mod", "module example.test/unnamed\n\ngo 1.23\n"},
		{"binding.go", `package main
import "bytes"
func unused(...bytes.Reader){}
func observe(...bytes.Reader){}
func main(){observe()}
`},
	}, "omit", Reject{
		Code: "typed-ir-unsupported", Path: "binding.go", Line: 4, Column: 14,
		Detail: typedIRRefusalLocationBytes,
	})
}

func TestTypedIRRefusalLocationGenericStorage(t *testing.T) {
	for _, tc := range []struct {
		name, declaration, body string
		line, column            int
	}{
		{"parameter", "func consume[T any](T) {}", "consume[*bytes.Reader](nil)", 5, 21},
		{"empty variadic", "func consume[T any](...T) {}", "consume[*bytes.Reader]()", 5, 21},
		{"discarded result", "func produce[T any]() T { var value T; return value }", "_ = produce[*bytes.Reader]()", 5, 25},
		{"inferred", "func consume[T any](T) {}", "consume((*bytes.Reader)(nil))", 5, 13},
		{"explicit decoy ordinal", "func consume[A, B any](B) {}", "consume[int, *bytes.Reader](nil)", 5, 26},
		{"repeated concrete argument", "func consume[A, B any](B) {}", "consume[*bytes.Reader, *bytes.Reader](nil)", 5, 36},
		{"partial explicit inference", "func consume[A, B any](B) {}", "consume[*bytes.Reader]((*bytes.Reader)(nil))", 5, 13},
		{"composite slot", "func consume[T any](*T) {}", "consume[bytes.Reader](nil)", 5, 13},
		{"concrete declaration", "func consume[T any](*bytes.Reader) {}", "consume[int](nil)", 4, 21},
		{"ordinary variadic", "func consume(...bytes.Reader) {}", "consume()", 4, 14},
		{"body literal", "func size[T any]() int { return len([]T{}) }", "size[bytes.Reader]()", 4, 37},
		{"body multiple instances", "func size[T any]() int { return len([]T{}) }", "size[int](); size[bytes.Reader]()", 4, 37},
		{"body place", "func size[T any]() int { var s []T; return len(s) }", "size[bytes.Reader]()", 4, 32},
		{"body declaration", "func drop[T any]() { var held T; _ = held }", "drop[bytes.Reader]()", 4, 31},
		{"body closure", "func size[T any]() int { return func() int { return len([]T{}) }() }", "size[bytes.Reader]()", 4, 57},
		{"body allocation", "func size[T any]() int { return len(make([]T, 0)) }", "size[bytes.Reader]()", 4, 37},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTypedIRRefusalLocation(t, []refusalLocationFile{
				{"go.mod", "module example.test/generic\n\ngo 1.23\n"},
				{"ahead.go", "package main\nimport \"bytes\"\nfunc decoy[T any](T) {}\nfunc unused() { decoy[*bytes.Reader](nil) }\n"},
				{"binding.go", "package main\nimport \"bytes\"\n\n" + tc.declaration + "\nfunc main(){" + tc.body + "}\n"},
			}, "omit", Reject{
				Code: "typed-ir-unsupported", Path: "binding.go", Line: tc.line, Column: tc.column,
				Detail: typedIRRefusalLocationBytes,
			})
		})
	}
}

func TestTypedIRRefusalLocationGenericEvidence(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p := readableStraightActualSource(t, `package main
import "bytes"
func produce[T any]() T { var value T; return value }
func decoy[T any]() T { var value T; return value }
func unused() { decoy[int]() }
func main() { produce[*bytes.Reader]() }
`)
	bindings, err := prepareTypedIRReachableFunctions(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := lowerTypedIRInstances(p, bindings); err != nil {
		t.Fatal(err)
	}
	main := readableStraightActualFunction(t, p, "main")
	owner := p.SourcePackage(main.Package)
	info := owner.Info
	source := main.Decl.Body.List[0].(*ast.ExprStmt).X.(*ast.CallExpr)
	index := source.Fun.(*ast.IndexExpr)
	id := index.X.(*ast.Ident)
	var instruction *IRInstr
	for _, block := range main.Blocks {
		for i := range block.Instrs {
			if block.Instrs[i].Op == IRCall && block.Instrs[i].Span == p.SpanNode(source) {
				instruction = &block.Instrs[i]
			}
		}
	}
	if instruction == nil || instruction.Instance == 0 || len(instruction.Results) != 0 {
		t.Fatal("missing actual discarded generic call")
	}
	stock := owner.Type.Imports()[0]
	if stock.Path() != "bytes" {
		t.Fatal("missing canonical stock package")
	}
	q := &typedIRBytesProvider{program: p, stock: stock}
	if got, want := q.stockStorageUse(bindings), p.SpanNode(index.Index); got != want {
		t.Fatalf("original location = %+v, want %+v", got, want)
	}
	original := *instruction
	checked := info.Instances[id]
	origin := info.Uses[id]
	var differentArgs *types.TypeList
	for key, instance := range info.Instances {
		if key.Name == "decoy" {
			differentArgs = instance.TypeArgs
		}
	}
	if differentArgs == nil {
		t.Fatal("missing independent checked argument list")
	}
	for _, tc := range []struct {
		name   string
		change func()
	}{
		{"different lowered instance", func() { instruction.Instance = main.Instance }},
		{"foreign source span", func() { instruction.Span.File++ }},
		{"different physical offset", func() { instruction.Span.Start++ }},
		{"same signature different origin", func() { info.Uses[id] = owner.Type.Scope().Lookup("decoy") }},
		{"missing instance", func() { delete(info.Instances, id) }},
		{"different checked instance signature", func() {
			info.Instances[id] = types.Instance{TypeArgs: checked.TypeArgs, Type: p.Types[main.Signature].Go}
		}},
		{"checked type argument differs", func() { info.Instances[id] = types.Instance{TypeArgs: differentArgs, Type: checked.Type} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() {
				*instruction = original
				info.Instances[id] = checked
				info.Uses[id] = origin
			})
			tc.change()
			if got := q.stockStorageUse(bindings); got != (IRSpan{}) {
				t.Fatalf("inconsistent evidence acquired location %+v", got)
			}
		})
	}
}

func TestTypedIRRefusalLocationNestedGenericStorage(t *testing.T) {
	for _, tc := range []struct {
		name, declaration, wrapper, calls string
		column                            int
	}{
		{"explicit empty variadic", "func consume[T any](...T) {}", "consume[U]()", "wrap[bytes.Reader]()", 30},
		{"inferred", "func consume[T any](...T) {}", "consume(([]U)(nil)...)", "wrap[bytes.Reader]()", 22},
		{"multiple owners", "func consume[T any](...T) {}", "consume[U]()", "wrap[int](); wrap[bytes.Reader]()", 30},
		{"composite slot", "func consume[T any](...*T) {}", "consume[U]()", "wrap[bytes.Reader]()", 22},
		{"lexical closure", "func consume[T any](...T) {}", "func() { consume[U]() }()", "wrap[bytes.Reader]()", 39},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkTypedIRRefusalLocation(t, []refusalLocationFile{
				{"go.mod", "module example.test/nested\n\ngo 1.23\n"},
				{"binding.go", "package main\nimport \"bytes\"\n" + tc.declaration +
					"\nfunc wrap[U any]() { " + tc.wrapper + " }\nfunc main() { " + tc.calls + " }\n"},
			}, "omit", Reject{
				Code: "typed-ir-unsupported", Path: "binding.go", Line: 4, Column: tc.column,
				Detail: typedIRRefusalLocationBytes,
			})
		})
	}
}

func TestTypedIRRefusalLocationBodyEvidence(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p := readableStraightActualSource(t, `package main
import "bytes"
func size[T any]() int { return len([]T{}) }
func main() { size[int](); size[bytes.Reader]() }
`)
	b, err := prepareTypedIRReachableFunctions(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := lowerTypedIRInstances(p, b); err != nil {
		t.Fatal(err)
	}
	var use refusalStorageUse
	var other *IRFunction
	for _, f := range p.Functions {
		inst := b.Graph.Instance(f.Instance)
		if inst.Origin == nil || inst.Origin.Name() != "size" {
			continue
		}
		if types.Identical(inst.Args[0], types.Typ[types.Int]) {
			other = f
		} else {
			use = refusalStorageUse{owner: f, typ: types.NewSlice(inst.Args[0])}
		}
	}
	if use.owner == nil || other == nil {
		t.Fatal("missing size instances")
	}
	info := p.SourcePackage(use.owner.Package).Info
	expr := use.owner.Decl.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr).Args[0]
	span := p.SpanNode(expr)
	if !p.refusalBodyUse(b, info, expr, span, use) ||
		p.refusalBodyUse(nil, info, expr, span, use) ||
		p.refusalBodyUse(b, info, expr, span, refusalStorageUse{owner: other, typ: use.typ}) ||
		p.refusalBodyUse(b, info, expr, span, refusalStorageUse{owner: use.owner, typ: types.Typ[types.Int]}) {
		t.Fatal("storage evidence did not match its exact frame and checked type")
	}
}

func TestTypedIRRefusalLocationNestedGenericEvidence(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p := readableStraightActualSource(t, `package main
import "bytes"
func consume[A, B, T any](...T) {}
func wrap[A, B, U any]() { consume[A, B, U]() }
func main() {
	wrap[int, string, bytes.Reader]()
	wrap[string, int, bytes.Reader]()
}
`)
	b, err := prepareTypedIRReachableFunctions(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := lowerTypedIRInstances(p, b); err != nil {
		t.Fatal(err)
	}
	main := readableStraightActualFunction(t, p, "main")
	info := p.SourcePackage(main.Package).Info
	var source *ast.CallExpr
	var selected, swapped refusalLoweredCall
	for _, f := range p.Functions {
		caller := b.Graph.Instance(f.Instance)
		if caller.Origin == nil || caller.Origin.Name() != "wrap" {
			continue
		}
		source = f.Decl.Body.List[0].(*ast.ExprStmt).X.(*ast.CallExpr)
		for _, block := range f.Blocks {
			for _, instr := range block.Instrs {
				if instr.Op != IRCall || instr.Span != p.SpanNode(source) {
					continue
				}
				call := refusalLoweredCall{owner: f, instr: instr}
				if types.Identical(caller.Args[0], types.Typ[types.Int]) {
					selected = call
				} else {
					swapped = call
				}
			}
		}
	}
	if selected.owner == nil || swapped.owner == nil || selected.instr.Span != swapped.instr.Span ||
		selected.instr.Instance == swapped.instr.Instance || selected.instr.Type != swapped.instr.Type ||
		source == nil || len(selected.instr.Results) != 0 {
		t.Fatal("missing distinct same-signature calls at the same physical syntax")
	}
	target := b.Graph.Instance(selected.instr.Instance)
	expr := ast.Unparen(source.Fun)
	id, args, generic := refusalInstanceSyntax(info, expr)
	_, raw := refusalGenericOrigin(info.Uses[id])
	if !generic || raw == nil || len(args) != 3 {
		t.Fatal("missing exact checked source use")
	}
	slots := []*types.TypeParam{raw.TypeParams().At(2)}
	for _, call := range []refusalLoweredCall{selected, swapped} {
		if got, want := p.refusalInstanceUse(b, info, source, call, id, args, slots), p.SpanNode(args[2]); got != want {
			t.Fatalf("location in instance %d = %+v, want %+v", call.owner.Instance, got, want)
		}
	}
	refs := b.Graph.refs[selected.owner.Instance]
	originalRef := refs[expr]
	checkedOrigin, originalArgs := info.Uses[id], target.Args
	for _, tc := range []struct {
		name   string
		change func(*refusalLoweredCall)
	}{
		{"missing owner", func(call *refusalLoweredCall) { call.owner = nil }},
		{"other specialization's owner", func(call *refusalLoweredCall) { call.owner = swapped.owner }},
		{"missing graph association", func(*refusalLoweredCall) { delete(refs, expr) }},
		{"missing checked origin", func(*refusalLoweredCall) { delete(info.Uses, id) }},
		{"forged graph origin", func(*refusalLoweredCall) {
			ref := originalRef
			ref.Origin = b.Graph.Instance(main.Instance).Origin
			refs[expr] = ref
		}},
		{"swapped unused target arguments", func(*refusalLoweredCall) {
			target.Args = b.Graph.Instance(swapped.instr.Instance).Args
		}},
		{"forged edge and IR target with identical signature", func(call *refusalLoweredCall) {
			refs[expr] = b.Graph.refs[swapped.owner.Instance][expr]
			call.instr = swapped.instr
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() {
				refs[expr] = originalRef
				info.Uses[id] = checkedOrigin
				target.Args = originalArgs
			})
			call := selected
			tc.change(&call)
			if got := p.refusalInstanceUse(b, info, source, call, id, args, slots); got != (IRSpan{}) {
				t.Fatalf("inconsistent evidence acquired location %+v", got)
			}
		})
	}
}

func TestTypedIRRefusalLocationTupleOrdinal(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	checkRefusalTupleOrdinal(t, "main", "pair()", `package main
import "fmt"
func pair() (int, int) { return 3, 4 }
func main() { fmt.Println(pair()) }
`)
	checkRefusalTupleOrdinal(t, "show", "pair[T]()", `package main
import "fmt"
func pair[T any]() (T, T) { var v T; return v, v }
func show[T any]() { fmt.Println(pair[T]()) }
func main() { show[int]() }
`)
}

func checkRefusalTupleOrdinal(t *testing.T, name, expected, source string) {
	t.Helper()
	p := readableStraightActualSource(t, source)
	q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil {
		t.Fatal(err)
	}
	f := readableStraightActualFunction(t, p, name)
	d, err := q.nativeFmtDomainCensus(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range f.Blocks[1:] {
		for _, i := range block.Instrs {
			if i.Op != IRCall || len(i.Inputs) != 1 {
				continue
			}
			args, err := d.packedValues(i.Inputs[0])
			if err != nil || len(args) != 2 {
				t.Fatal("missing checked pair", err)
			}
			refusal := fmt.Errorf("unlocated second value")
			located, ok := d.locateOperandRefusal(i, args, 1, refusal).(*irRustError)
			if !ok || located.span == i.Span || located.span.File != i.Span.File ||
				string(p.Files[located.span.File].Source[located.span.Start:located.span.End]) != expected {
				t.Fatal("lost inner call span")
			}
			if d.locateOperandRefusal(i, []IRValueID{args[1], args[0]}, 1, refusal) != refusal {
				t.Fatal("accepted same-type sibling with the same producer and span")
			}
			return
		}
	}
	t.Fatal("missing packed call")
}

func TestTypedIRRefusalLocationFmt(t *testing.T) {
	const source = `package operand
import "testing"
func TestOperand(t *testing.T) {
	var value any
	if t != nil {
		value = 7
	}
	t.Errorf("%d", value)
}
`
	for _, test := range []struct {
		name   string
		prefix string
		line   int
	}{
		{"original", "", 8},
		{"moved", "\n\n", 10},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkTypedIRRefusalLocation(t, []refusalLocationFile{
				{"go.mod", "module example.test/operand\n\ngo 1.23\n"},
				{"operand.go", "package operand\n"},
				{"operand_test.go", test.prefix + source},
			}, "unit", Reject{
				Code: "typed-ir-unsupported", Path: "operand_test.go", Line: test.line, Column: 17,
				Detail: "typed fmt possibly nil local argument is not yet proved",
			})
		})
	}
}

func TestTypedIRRefusalLocationFmtNil(t *testing.T) {
	checkTypedIRRefusalLocation(t, []refusalLocationFile{
		{"go.mod", "module example.test/niloperand\n\ngo 1.23\n"},
		{"operand.go", "package operand\n"},
		{"operand_test.go", `package operand
import "testing"
func TestOperand(t *testing.T) {
	t.Errorf("%d", nil)
}
`},
	}, "unit", Reject{
		Code: "typed-ir-unsupported", Path: "operand_test.go", Line: 4, Column: 17,
		Detail: "typed fmt nil directive is not yet implemented",
	})
}

type refusalLocationFile struct {
	name string
	body string
}

func checkTypedIRRefusalLocation(t *testing.T, files []refusalLocationFile, mode string, want Reject) {
	t.Helper()
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	root := t.TempDir()
	source, output := filepath.Join(root, "source"), filepath.Join(root, "output")
	for _, file := range files {
		name := filepath.Join(source, filepath.FromSlash(file.name))
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(file.body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "-test.run=^TestTypedIRRefusalLocationCLIChild$", "--",
		"translate", "--source", source, "--package", ".", "--postprocess", "none", "--out", output,
		"--backend", "typed-ir", "--tests", mode)
	cmd.Env = append(os.Environ(), "RG_REFUSAL_LOCATION_CHILD=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 2 || stdout.Len() != 0 {
		t.Fatalf("expected one refusal: %v\nstdout: %s\nstderr: %s", err, &stdout, &stderr)
	}
	var got Reject
	if err := json.Unmarshal(stderr.Bytes(), &got); err != nil {
		t.Fatalf("expected JSON refusal: %v\n%s", err, &stderr)
	}
	if got != want {
		t.Errorf("refusal = %+v, want %+v", got, want)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Errorf("refusal published output: %v", err)
	}
}

func TestTypedIRRefusalLocationCLIChild(t *testing.T) {
	if os.Getenv("RG_REFUSAL_LOCATION_CHILD") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"go2rust"}, os.Args[i+1:]...)
			if status := Run(); status != 0 {
				os.Exit(status)
			}
			return
		}
	}
	t.Fatal("missing CLI arguments")
}
