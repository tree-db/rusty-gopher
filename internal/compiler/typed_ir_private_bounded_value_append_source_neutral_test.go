package compiler

// Independent ordinary checked-source vectors for the bounded private
// nonspread append proof. These use an actual Go parser and types.Info.
// They do not fabricate IR or execute the neutral source.
import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const typedIRPrivateAppendNeutral = `package neutral

type ticket struct {
	priority uint32
	label [2]byte
}

func unknown(_ []ticket) {}

func gather() uint32 {
	var candidates []ticket
	for i := 0; i < 3; i++ {
		if i != 1 {
			candidates = append(candidates, ticket{priority: uint32(3-i), label: [2]byte{byte(i), 1}})
		}
	}
	order := func(items []ticket) {
		for a := 0; a < len(items); a++ {
			for b := a+1; b < len(items); b++ {
				if items[b].priority > items[a].priority {
					items[a], items[b] = items[b], items[a]
				}
			}
		}
	}
	order(candidates)
	order(candidates)
	var total uint32
	for _, item := range candidates {
		total += item.priority
	}
	if len(candidates) > 0 {
		total += candidates[0].priority
	}
	return total
}
`

type typedIRPrivateAppendNeutralChecked struct {
	pkg *Package
	decl *ast.FuncDecl
	call *ast.CallExpr
	loop *ast.ForStmt
	info *types.Info
}

func typedIRCheckNeutralPrivateAppend(t *testing.T, source string) typedIRPrivateAppendNeutralChecked {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "gather.go", source, parser.AllErrors)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Scopes: map[ast.Node]*types.Scope{},
		Instances: map[*ast.Ident]types.Instance{},
		FileVersions: map[*ast.File]string{},
	}
	config := types.Config{Sizes: types.SizesFor("gc", "amd64")}
	checked, err := config.Check("example.invalid/ticketgather", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	out := typedIRPrivateAppendNeutralChecked{
		pkg: &Package{Type: checked, Info: info, Files: []*ast.File{file}},
		info: info,
	}
	for _, d := range file.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "gather" {
			if out.decl != nil {
				t.Fatal("duplicate actual original declaration")
			}
			out.decl = fd
		}
	}
	if out.decl == nil || out.decl.Body == nil ||
		info.Defs[out.decl.Name] != checked.Scope().Lookup("gather") {
		t.Fatal("missing actual canonical checked original declaration")
	}
	for _, stmt := range out.decl.Body.List {
		if f, ok := stmt.(*ast.ForStmt); ok {
			if out.loop != nil {
				t.Fatal("duplicate selected original top-level growth loop")
			}
			out.loop = f
		}
	}
	if out.loop == nil {
		t.Fatal("missing original top-level growth loop")
	}
	// Select the actual original append inside its growth loop. A separate
	// append elsewhere in a negative source remains visible to the helper.
	count := 0
	ast.Inspect(out.loop.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		name, ok := call.Fun.(*ast.Ident)
		if ok && info.Uses[name] == types.Universe.Lookup("append") && !call.Ellipsis.IsValid() {
			count++
			out.call = call
		}
		return true
	})
	if count != 1 || out.call == nil {
		t.Fatal("missing actual original selected nonspread append")
	}
	return out
}

func typedIRNeutralPrivateAppendEdit(t *testing.T, source, old, next string) string {
	t.Helper()
	if strings.Count(source, old) != 1 {
		t.Fatal("different exact neutral source edit")
	}
	return strings.Replace(source, old, next, 1)
}

func TestTypedIRNeutralPrivateBoundedValueAppendSource(t *testing.T) {
	grouped := typedIRNeutralPrivateAppendEdit(t, typedIRPrivateAppendNeutral,
		"var candidates []ticket", "var (\n\t\tcandidates []ticket\n\t)")
	grouped = typedIRNeutralPrivateAppendEdit(t, grouped, "for i := 0; i < 3; i++ {", "for i := 1; i < 4; i++ {")
	for _, tc := range []struct {
		name string
		source string
		start, bound int64
	}{
		{"private-record-slice-and-known-post-order", typedIRPrivateAppendNeutral, 0, 3},
		{"grouped-original-local-and-nonzero-start", grouped, 1, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actual := typedIRCheckNeutralPrivateAppend(t, tc.source)
			proof, err := typedIRPrivateBoundedValueAppendSourceFor(actual.pkg, actual.decl, actual.call)
			if err != nil || proof == nil {
				t.Fatalf("refused actual ordinary private bounded append source: %v", err)
			}
			spec := actual.decl.Body.List[0].(*ast.DeclStmt).Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
			loop := actual.loop
			init := loop.Init.(*ast.AssignStmt)
			counter := actual.info.Defs[init.Lhs[0].(*ast.Ident)].(*types.Var)
			dst := actual.info.Defs[spec.Names[0]].(*types.Var)
			branch := loop.Body.List[0].(*ast.IfStmt)
			assignment := branch.Body.List[0].(*ast.AssignStmt)
			if proof.dst != dst || proof.counter != counter || proof.spec != spec ||
				proof.loop != loop || proof.init != init || proof.cond != loop.Cond ||
				proof.post != loop.Post || proof.appendCall != actual.call ||
				proof.appendAssign != assignment || assignment.Rhs[0] != actual.call ||
				proof.start != tc.start || proof.bound != tc.bound {
				t.Fatal("proof did not preserve exact actual checked variables/loop/append source regions")
			}
			order := actual.decl.Body.List[2].(*ast.AssignStmt)
			known := actual.info.Defs[order.Lhs[0].(*ast.Ident)].(*types.Var)
			literal := order.Rhs[0].(*ast.FuncLit)
			parameter := actual.info.Defs[literal.Type.Params.List[0].Names[0]].(*types.Var)
			if len(proof.postCalls) != 2 {
				t.Fatal("did not retain both actual direct post-growth callable source sites")
			}
			for i, site := range proof.postCalls {
				call := actual.decl.Body.List[3+i].(*ast.ExprStmt).X.(*ast.CallExpr)
				if site.call != call || site.callee.variable != known ||
					site.callee.parameter != parameter || site.callee.assign != order ||
					site.callee.literal != literal ||
					actual.info.Uses[call.Fun.(*ast.Ident)] != known ||
					actual.info.Uses[call.Args[0].(*ast.Ident)] != dst {
					t.Fatal("different exact source of independently sampled post-growth callable")
				}
			}
		})
	}
}

func TestTypedIRNeutralPrivateBoundedValueAppendSourceRefusesObservers(t *testing.T) {
	for _, tc := range []struct {
		name string
		old, next string
	}{
		{"cap_during_growth", "if i != 1 {", "if i != 1 {\n\t\t\t_ = cap(candidates)"},
		{"pre_growth_header_alias", "var candidates []ticket", "var candidates []ticket\n\tbefore := candidates\n\t_ = before"},
		{"late_append", "order(candidates)\n\tvar total", "order(candidates)\n\tcandidates = append(candidates, ticket{})\n\tvar total"},
		{"unknown_slice_callable", "order(candidates)\n\tvar total", "order(candidates)\n\tunknown(candidates)\n\tvar total"},
		{"callback_capacity_observer", "order := func(items []ticket) {", "order := func(items []ticket) {\n\t\t_ = cap(items)"},
		{"callback_capture", "order := func(items []ticket) {", "observed := uint32(0)\n\torder := func(items []ticket) {\n\t\tobserved++"},
		{"counter_mutation", "if i != 1 {", "if i != 1 {\n\t\t\ti++"},
		{"post_growth_header_alias", "order(candidates)\n\tvar total", "order(candidates)\n\tlater := candidates\n\t_ = later\n\tvar total"},
		{"post_growth_slice_view", "order(candidates)\n\tvar total", "order(candidates)\n\t_ = candidates[:1]\n\tvar total"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := typedIRNeutralPrivateAppendEdit(t, typedIRPrivateAppendNeutral, tc.old, tc.next)
			actual := typedIRCheckNeutralPrivateAppend(t, source)
			proof, err := typedIRPrivateBoundedValueAppendSourceFor(actual.pkg, actual.decl, actual.call)
			if err == nil || proof != nil {
				t.Fatal("unproved actual ordinary source received private bounded append classification")
			}
		})
	}
}
