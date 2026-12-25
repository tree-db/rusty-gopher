package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// These tests build real checked source objects from independent ordinary
// source files. They test maintenance metadata, not translation qualification.
func typedIRMaintenanceTestProgram(t *testing.T, path, funcFile, function, record string) (*IRProgram, *types.Func) {
	t.Helper()
	return typedIRMaintenanceTestProgramVersion(t, path, funcFile, function, record, "go1.26")
}

func typedIRMaintenanceTestProgramVersion(t *testing.T, path, funcFile, function, record, language string) (*IRProgram, *types.Func) {
	t.Helper()
	p := typedIRMaintenanceCheckedTestProgramVersion(t, path, funcFile, function, record, language)
	fn, ok := p.Packages[1].Source.Type.Scope().Lookup("Fold").(*types.Func)
	if !ok {
		t.Fatal("missing actual tested function")
	}
	return p, fn
}

// Shared actual checked source setup, independent of the ordinary
// function-name assertion in the Fold-specific tests above. Method
// source proofs also require the checker's real field selections.
func typedIRMaintenanceCheckedTestProgramVersion(t *testing.T, path, funcFile, function, record, language string) *IRProgram {
	t.Helper()
	fs := token.NewFileSet()
	names := []string{funcFile}
	input := []string{function}
	if record != "" {
		names = append(names, "record.go")
		input = append(input, record)
	}
	asts := make([]*ast.File, 0, len(names))
	for j, name := range names {
		f, err := parser.ParseFile(fs, name, input[j], parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		asts = append(asts, f)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, FileVersions: map[*ast.File]string{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{GoVersion: language}
	checked, err := conf.Check(path, fs, asts, info)
	if err != nil {
		t.Fatal(err)
	}
	pkg := &Package{GoPackage: GoPackage{ImportPath: path, Name: checked.Name()}, Type: checked, Info: info, Files: asts}
	p := &IRProgram{
		Compiler: &Compiler{fs: fs}, Packages: []IRPackage{{}, {ID: 1, Path: path, Name: pkg.Name, Source: pkg}},
		Files: []IRFile{{}}, packageIDs: map[*types.Package]IRPackageID{checked: 1},
		fileIDs: map[*ast.File]IRFileID{},
	}
	for j, f := range asts {
		id := IRFileID(j + 1)
		p.fileIDs[f] = id
		p.Files = append(p.Files, IRFile{ID: id, Package: 1, Path: names[j], Physical: names[j], AST: f, Source: []byte(input[j])})
		p.Packages[1].Files = append(p.Packages[1].Files, id)
	}
	return p
}

func TestTypedIRManualMaintenanceContractIdentity(t *testing.T) {
	const path = "example.invalid/maintenance"
	const function = "func Fold(data []byte) uint32 { return uint32(len(data)) }\n"
	modes := []typedIRManualArgMode{typedIRManualVisibleBytesArg}
	p, fn := typedIRMaintenanceTestProgram(t, path, "one.go", "package main\n"+function, "")
	a, err := typedIRManualMaintenanceContractForOrigin(p, fn, modes)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != "go.func/v1:"+path+"#Fold" || a.GoFile != "one.go" ||
		a.GoSHA256 == "" || a.DeclarationSHA256 == "" || a.BodySHA256 == "" || a.SignatureSHA256 == "" {
		t.Fatalf("incomplete or different checked identity: %+v", a)
	}
	// File relocation and a preceding unrelated declaration affect source
	// provenance but do not define a different logical function.
	moved, movedFn := typedIRMaintenanceTestProgram(t, path, "other.go", "package main\nconst x = 2\n"+function, "")
	b, err := typedIRManualMaintenanceContractForOrigin(moved, movedFn, modes)
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != a.ID || b.SignatureSHA256 != a.SignatureSHA256 ||
		b.DeclarationSHA256 != a.DeclarationSHA256 || b.BodySHA256 != a.BodySHA256 ||
		b.GoFile == a.GoFile || b.GoSHA256 == a.GoSHA256 {
		t.Fatalf("identity or source provenance conflated: %+v / %+v", a, b)
	}
	body, bodyFn := typedIRMaintenanceTestProgram(t, path, "one.go",
		"package main\nfunc Fold(data []byte) uint32 { return uint32(len(data))+1 }\n", "")
	c, err := typedIRManualMaintenanceContractForOrigin(body, bodyFn, modes)
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != a.ID || c.SignatureSHA256 != a.SignatureSHA256 ||
		c.GoSHA256 == a.GoSHA256 || c.DeclarationSHA256 == a.DeclarationSHA256 || c.BodySHA256 == a.BodySHA256 {
		t.Fatalf("body edit not distinguished from ABI change: %+v / %+v", a, c)
	}
	newPkg, newFn := typedIRMaintenanceTestProgram(t, path+"/other", "one.go", "package main\n"+function, "")
	d, err := typedIRManualMaintenanceContractForOrigin(newPkg, newFn, modes)
	if err != nil {
		t.Fatal(err)
	}
	if d.ID == a.ID || d.SignatureSHA256 != a.SignatureSHA256 {
		t.Fatalf("package identity or ordinary ABI conflated: %+v / %+v", a, d)
	}
	// A lookalike checked function object from another program must never
	// resolve merely by the same name/package/signature.
	if _, err := typedIRManualMaintenanceContractForOrigin(p, movedFn, modes); err == nil {
		t.Fatal("admitted foreign checked function object")
	}
	// The active manual row must be the same actual original source as
	// a candidate query, not a physical source pin refreshed by discovery.
	pkg, fid, decl, err := typedIRManualMaintenanceSource(p, fn)
	if err != nil {
		t.Fatal(err)
	}
	manual := &typedIRManualDecl{program: p, pkg: pkg, file: fid, origin: fn, decl: decl,
		signature: fn.Type().(*types.Signature), spec: typedIRManualEntry{
			Package: a.Package, Function: a.Function, GoFile: a.GoFile, GoSHA256: a.GoSHA256, Args: modes,
		}}
	active, err := typedIRManualMaintenanceContract(manual)
	if err != nil || active.ID != a.ID || active.SignatureSHA256 != a.SignatureSHA256 ||
		active.DeclarationSHA256 != a.DeclarationSHA256 {
		t.Fatalf("different actual maintenance binding: %+v %v", active, err)
	}
	stale := *manual
	stale.spec.GoSHA256 = c.GoSHA256
	if _, err := typedIRManualMaintenanceContract(&stale); err == nil {
		t.Fatal("silently refreshed stale manual source pin")
	}
	modes[0] = typedIRManualValueArg
	if a.Modes[0] != typedIRManualVisibleBytesArg || active.Modes[0] != typedIRManualVisibleBytesArg {
		t.Fatal("receipt retains a caller's mutable modes slice")
	}
}

func TestTypedIRManualMaintenanceCheckedFileVersion(t *testing.T) {
	const path = "example.invalid/maintenance"
	const function = "package main\nfunc Fold(data []byte) uint32 { return uint32(len(data)) }\n"
	modes := []typedIRManualArgMode{typedIRManualVisibleBytesArg}
	first, firstFn := typedIRMaintenanceTestProgramVersion(t, path, "one.go", function, "", "go1.21")
	second, secondFn := typedIRMaintenanceTestProgramVersion(t, path, "one.go", function, "", "go1.22")
	a, err := typedIRManualMaintenanceContractForOrigin(first, firstFn, modes)
	if err != nil {
		t.Fatal(err)
	}
	b, err := typedIRManualMaintenanceContractForOrigin(second, secondFn, modes)
	if err != nil {
		t.Fatal(err)
	}
	firstInfo := first.Packages[1].Source.Info
	secondInfo := second.Packages[1].Source.Info
	if a.GoFileVersion != firstInfo.FileVersions[first.Files[1].AST] ||
		b.GoFileVersion != secondInfo.FileVersions[second.Files[1].AST] ||
		a.GoFileVersion == b.GoFileVersion || a.ID != b.ID ||
		a.GoSHA256 != b.GoSHA256 || a.SignatureSHA256 != b.SignatureSHA256 ||
		a.DeclarationSHA256 != b.DeclarationSHA256 || a.BodySHA256 != b.BodySHA256 {
		t.Fatalf("actual checked language version conflated with declaration or ABI: %+v / %+v", a, b)
	}
	delete(firstInfo.FileVersions, first.Files[1].AST)
	if _, err := typedIRManualMaintenanceContractForOrigin(first, firstFn, modes); err == nil {
		t.Fatal("admitted missing actual checked file language version")
	}
}

func TestTypedIRManualMaintenanceDeepSignature(t *testing.T) {
	const path = "example.invalid/maintenance"
	const function = "package main\nfunc Fold(data []byte) Record { return Record{} }\n"
	const record = "package main\ntype Record struct { A uint32; B uint16 }\n"
	modes := []typedIRManualArgMode{typedIRManualVisibleBytesArg}
	row := func(f, r string) typedIRManualContractRow {
		t.Helper()
		p, fn := typedIRMaintenanceTestProgram(t, path, "one.go", f, r)
		a, err := typedIRManualMaintenanceContractForOrigin(p, fn, modes)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := row(function, record)
	alias := row("package main\nfunc Fold(input []uint8) Record { return Record{} }\n", record)
	if alias.ID != a.ID || alias.SignatureSHA256 != a.SignatureSHA256 {
		t.Fatal("alias spelling or parameter name changed the checked ABI")
	}
	for _, changed := range []string{
		"package main\ntype Record struct { B uint16; A uint32 }\n",
		"package main\ntype Record struct { A uint64; B uint16 }\n",
		"package main\ntype Record struct { A uint32 `json:\"a\"`; B uint16 }\n",
	} {
		b := row(function, changed)
		if b.ID != a.ID || b.GoSignature != a.GoSignature ||
			b.GoSHA256 != a.GoSHA256 || b.DeclarationSHA256 != a.DeclarationSHA256 ||
			b.BodySHA256 != a.BodySHA256 || b.SignatureSHA256 == a.SignatureSHA256 {
			t.Fatalf("same printed signature concealed deep ABI drift: %+v / %+v", a, b)
		}
	}
	// Go permits arbitrary escaped bytes in string-literal struct tags.
	// Distinct invalid UTF-8 bytes must not collapse through JSON's
	// replacement-character normalization.
	tagA := row(function, "package main\ntype Record struct { A uint32 \"\\xff\"; B uint16 }\n")
	tagB := row(function, "package main\ntype Record struct { A uint32 \"\\xfe\"; B uint16 }\n")
	if tagA.ID != tagB.ID || tagA.GoSignature != tagB.GoSignature ||
		tagA.SignatureSHA256 == tagB.SignatureSHA256 {
		t.Fatal("different checked raw struct tag bytes conflated")
	}
	other := row("package main\nfunc Fold(input []byte) Other { return Other{} }\n",
		"package main\ntype Other struct { A uint32; B uint16 }\n")
	if other.ID != a.ID || other.SignatureSHA256 == a.SignatureSHA256 {
		t.Fatal("different named Go types conflated by the same structural carrier")
	}
	// An actual pointer output is outside the existing manual v1 ABI.
	ptr, fn := typedIRMaintenanceTestProgram(t, path, "one.go",
		"package main\nfunc Fold(data []byte) *uint32 { return nil }\n", "")
	if _, err := typedIRManualMaintenanceContractForOrigin(ptr, fn, modes); err == nil {
		t.Fatal("maintenance digest broadened the actual manual ABI")
	}
}
