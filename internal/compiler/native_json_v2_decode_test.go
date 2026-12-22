package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestJSONV2RecordDecodeCertificate(t *testing.T) {
	record := &jsonV2RecordPlan{fields: []jsonV2RecordField{
		{member: "code", render: "int"},
		{member: "active", render: "bool"},
		{member: "note", render: "string"},
		{member: "items", render: "strings"},
	}}
	for _, tc := range []struct {
		name, text string
		ok         bool
	}{
		{"all", `{"items":["café","back\\slash","a\"b",null],"note":"inside","active":true,"code":-9223372036854775808}`, true},
		{"missing", `{}`, true},
		{"null-root", `null`, true},
		{"null-members", `{"code":null,"active":null,"note":null,"items":null}`, true},
		{"empty-list", `{"items":[]}`, true},
		{"unsupported-escaped-unicode", `{"note":"\u0061"}`, false},
		{"unsupported-duplicate-name", `{"note":"one","note":"two"}`, false},
		{"unsupported-unrecognized-name", `{"NOTE":"upper"}`, false},
		{"unsupported-wrong-kind", `{"items":[false]}`, false},
		{"unsupported-integer-representation", `{"code":2e1}`, false},
		{"unsupported-integer-range", `{"code":9223372036854775808}`, false},
		{"unexpected-extra-value", `{} {}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := jsonV2ValidRecordInput(tc.text, record); got != tc.ok {
				t.Fatalf("certificate = %v, want %v", got, tc.ok)
			}
		})
	}
}

func TestJSONV2RecordDecodeSliceObservationBoundary(t *testing.T) {
	// These are only ordinary well-typed ASTs. No input is translated or
	// executed. The slot has one safe element even in the indexing case.
	for _, tc := range []struct {
		name, after string
		ok          bool
	}{
		{"element", `_ = r.Items[0]`, true},
		{"length", `_ = len(r.Items)`, true},
		{"nility", `_ = r.Items == nil`, true},
		{"range", `for _, s := range r.Items { _ = s }`, true},
		{"capacity", `_ = cap(r.Items)`, false},
		{"slice-header", `other := r.Items; _ = other`, false},
		{"subslice", `_ = r.Items[:1]`, false},
		{"append", `_ = append(r.Items, "second")`, false},
		{"full-record-escape", `other := r; _ = other`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			src := "package recordcheck\ntype row struct { Items []string }\nfunc f() {\nr := row{Items: []string{\"first\"}}\n_ = &r\n" + tc.after + "\n}\n"
			f, err := parser.ParseFile(fset, "record.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			pkg, err := (&types.Config{}).Check("example.invalid/recordcheck", fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			b := f.Decls[1].(*ast.FuncDecl).Body
			loc := b.List[0].(*ast.AssignStmt).Lhs[0].(*ast.Ident)
			addr := b.List[1].(*ast.AssignStmt)
			addressUse := addr.Rhs[0].(*ast.UnaryExpr).X.(*ast.Ident)
			owner := info.Defs[loc].(*types.Var)
			if got := (&Compiler{}).jsonV2RecordAfterDecode(&Package{Type: pkg, Info: info}, owner, addressUse, addr, parentNodes(f)); got != tc.ok {
				t.Fatalf("post-decode admission = %v, want %v", got, tc.ok)
			}
		})
	}
}

func TestJSONV2RecordStdoutLegacyScope(t *testing.T) {
	pkg := types.NewPackage("example.invalid/jsonstdout", "jsonstdout")
	p := &Package{Type: pkg}
	named := func(name string, fields []*types.Var, tags []string) *types.Named {
		obj := types.NewTypeName(token.NoPos, pkg, name, nil)
		n := types.NewNamed(obj, types.NewStruct(fields, tags), nil)
		pkg.Scope().Insert(obj)
		return n
	}
	plain := named("Plain", []*types.Var{types.NewField(token.NoPos, pkg, "Page", types.Typ[types.Int], false)}, nil)
	decoded := named("Decoded", []*types.Var{
		types.NewField(token.NoPos, pkg, "Page", types.Typ[types.Int], false),
		types.NewField(token.NoPos, pkg, "Items", types.NewSlice(types.Typ[types.String]), false),
	}, []string{"json:\"page\"", "json:\"items\""})
	c := &Compiler{jsonV2Buffer: &jsonV2BufferPlan{decodedRecords: map[*types.Named]bool{decoded: true}}}

	if row, label := advancedFormatRecord(p, plain); row == nil || label != "jsonstdout.Plain" {
		t.Fatalf("advanced scalar-record path changed: row=%v label=%q", row, label)
	}
	if shape := recordStdoutType(p, decoded); shape.row != nil {
		t.Fatal("legacy scalar classifier admitted the tagged string-slice record")
	}
	if row, label := advancedFormatRecord(p, decoded); row != nil || label != "" {
		t.Fatalf("advanced formatter admitted fields it cannot format: row=%v label=%q", row, label)
	}
	if shape := c.recordStdoutType(p, decoded); shape.row == nil || shape.pointer {
		t.Fatal("ordinary Println lost the certified decoded value record")
	}
	if shape := c.recordStdoutType(p, types.NewPointer(decoded)); shape.row != nil {
		t.Fatal("decoded-record exception leaked to pointer formatting")
	}
}
