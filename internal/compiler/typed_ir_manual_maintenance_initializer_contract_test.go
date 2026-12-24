package compiler

import (
	"go/types"
	"testing"
)

func typedIRMaintenanceTestInitializer(t *testing.T, source string) (*IRProgram, *types.Var, typedIRManualInitializerContractRow) {
	t.Helper()
	return typedIRMaintenanceTestInitializerVersion(t, source, "go1.26")
}

func typedIRMaintenanceTestInitializerVersion(t *testing.T, source, language string) (*IRProgram, *types.Var, typedIRManualInitializerContractRow) {
	t.Helper()
	const path = "example.invalid/maintenance"
	p, fn := typedIRMaintenanceTestProgramVersion(t, path, "seed.go",
		"package main\n"+source+"\nfunc Fold() uint32 { return 1 }\n", "", language)
	pkg := p.Packages[1].Source
	p.Packages[1].InitOrder = append([]*types.Initializer(nil), pkg.Info.InitOrder...)
	v, ok := fn.Pkg().Scope().Lookup("Seed").(*types.Var)
	if !ok {
		t.Fatal("missing actual tested initializer variable")
	}
	row, err := typedIRManualMaintenanceContractForInitializer(p, v)
	if err != nil {
		t.Fatal(err)
	}
	return p, v, row
}

func TestTypedIRManualMaintenanceInitializerContract(t *testing.T) {
	const value = "Seed = (func() uint32 { return 9 }())"
	const before = "var " + value
	p, v, a := typedIRMaintenanceTestInitializer(t, before)
	if a.ID != "go.init-value/v1:example.invalid/maintenance#Seed" || a.InitOrdinal != 0 ||
		a.GoFile != "seed.go" || a.GoResult != "uint32" ||
		a.GoFileVersion != p.Packages[1].Source.Info.FileVersions[p.Files[1].AST] ||
		a.DeclarationSHA256 != typedIRManualDigest([]byte(value)) ||
		a.RHSSHA256 != typedIRManualDigest([]byte("(func() uint32 { return 9 }())")) ||
		a.BodySHA256 != typedIRManualDigest([]byte("{ return 9 }")) ||
		a.SignatureSHA256 != typedIRManualDigest([]byte("[\"go2rust.manual-initializer-contract/v1\",[\"basic\",\"uint32\"]]")) {
		t.Fatalf("different actual initializer contract: %+v", a)
	}
	// Earlier original initialization changes actual order/context, not
	// the selected logical variable or its typed result/RHS contract.
	reordered, otherVar, b := typedIRMaintenanceTestInitializer(t, "var earlier = uint32(2)\n"+before)
	if b.ID != a.ID || b.InitOrdinal != a.InitOrdinal+1 ||
		b.SignatureSHA256 != a.SignatureSHA256 ||
		b.DeclarationSHA256 != a.DeclarationSHA256 || b.RHSSHA256 != a.RHSSHA256 ||
		b.BodySHA256 != a.BodySHA256 || b.GoSHA256 == a.GoSHA256 {
		t.Fatalf("initializer order/context conflated with declaration identity: %+v / %+v", a, b)
	}
	_, _, body := typedIRMaintenanceTestInitializer(t, "var Seed = (func() uint32 { return 8 }())")
	if body.ID != a.ID || body.SignatureSHA256 != a.SignatureSHA256 ||
		body.RHSSHA256 == a.RHSSHA256 || body.BodySHA256 == a.BodySHA256 ||
		body.DeclarationSHA256 == a.DeclarationSHA256 {
		t.Fatal("initializer body change not distinguished from result ABI")
	}
	_, _, result := typedIRMaintenanceTestInitializer(t, "var Seed = (func() uint64 { return 9 }())")
	if result.ID != a.ID || result.SignatureSHA256 == a.SignatureSHA256 {
		t.Fatal("initializer result ABI change not distinguished from declaration identity")
	}
	if _, err := typedIRManualMaintenanceContractForInitializer(p, otherVar); err == nil {
		t.Fatal("admitted foreign checked initializer object")
	}
	source, err := typedIRManualMaintenanceInitializerSourceForVar(p, v)
	if err != nil {
		t.Fatal(err)
	}
	d := &typedIRManualInitializerDecl{
		program: p, pkg: source.pkg, file: source.file, variable: v,
		init: source.init, ordinal: source.ordinal, rhs: source.rhs, literal: source.literal, result: source.result,
		spec: typedIRManualInitializerEntry{Package: a.Package, Variable: a.Variable, GoFile: a.GoFile, GoSHA256: a.GoSHA256},
	}
	active, err := typedIRManualMaintenanceInitializerContract(d)
	if err != nil || active != a {
		t.Fatalf("different actual manual initializer maintenance binding: %+v %v", active, err)
	}
	stale := *d
	stale.ordinal++
	if _, err := typedIRManualMaintenanceInitializerContract(&stale); err == nil {
		t.Fatal("admitted stale actual initializer order in an existing binding")
	}
	stale = *d
	stale.spec.GoSHA256 = b.GoSHA256
	if _, err := typedIRManualMaintenanceInitializerContract(&stale); err == nil {
		t.Fatal("silently refreshed stale manual initializer source pin")
	}
	// The exact current checked language version is separate from the
	// stable Var identity and typed owned result, even for an unchanged RHS.
	older, olderVar, language := typedIRMaintenanceTestInitializerVersion(t, before, "go1.21")
	if language.GoFileVersion != older.Packages[1].Source.Info.FileVersions[older.Files[1].AST] ||
		language.GoFileVersion == a.GoFileVersion || language.ID != a.ID ||
		language.GoSHA256 != a.GoSHA256 || language.SignatureSHA256 != a.SignatureSHA256 ||
		language.DeclarationSHA256 != a.DeclarationSHA256 || language.RHSSHA256 != a.RHSSHA256 ||
		language.BodySHA256 != a.BodySHA256 {
		t.Fatal("initializer file language version conflated with identity or ABI")
	}
	delete(older.Packages[1].Source.Info.FileVersions, older.Files[1].AST)
	if _, err := typedIRManualMaintenanceContractForInitializer(older, olderVar); err == nil {
		t.Fatal("admitted missing actual checked initializer file language version")
	}
	order := reordered.Packages[1].InitOrder
	order[0], order[1] = order[1], order[0]
	if _, err := typedIRManualMaintenanceContractForInitializer(reordered, otherVar); err == nil {
		t.Fatal("admitted a positional order not backed by the original checker")
	}
}
