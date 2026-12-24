package compiler

// Maintenance metadata for the existing explicit local whole-value
// initializer ABI. The actual original checked InitOrder and final
// manual initializer invocation/store verifier remain authoritative.
// This helper neither chooses a manual row nor proves generated support.
import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"strings"
)

type typedIRManualInitializerContractRow struct {
	ID                string `json:"id"`
	Package           string `json:"package"`
	Variable          string `json:"variable"`
	GoFile            string `json:"go_file"`
	GoSHA256          string `json:"go_sha256"`
	GoFileVersion     string `json:"go_file_version"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	RHSSHA256         string `json:"rhs_sha256"`
	BodySHA256        string `json:"body_sha256"`
	SignatureSHA256   string `json:"signature_sha256"`
	GoResult          string `json:"go_result"` // display only
	InitOrdinal       int    `json:"init_ordinal"` // current original checked order, not identity
}

type typedIRManualMaintenanceInitializerSource struct {
	pkg      *Package
	file     IRFileID
	variable *types.Var
	spec     *ast.ValueSpec
	init     *types.Initializer
	ordinal  int
	rhs      *ast.CallExpr
	literal  *ast.FuncLit
	result   types.Type
}

// Resolve only an actual selected original package variable and its
// original singleton initializer row; never locate an arbitrary
// initializer by an ordinal, source substring or display type.
func typedIRManualMaintenanceInitializerSourceForVar(p *IRProgram, variable *types.Var) (*typedIRManualMaintenanceInitializerSource, error) {
	fail := func() (*typedIRManualMaintenanceInitializerSource, error) {
		return nil, fmt.Errorf("unproved selected local maintenance initializer")
	}
	if p == nil || p.Compiler == nil || p.Compiler.fs == nil || variable == nil ||
		variable.Pkg() == nil || variable.IsField() || !token.IsIdentifier(variable.Name()) ||
		variable.Name() == "_" {
		return fail()
	}
	checkerPkg := variable.Pkg()
	path := checkerPkg.Path()
	if path == "" || strings.Contains(path, "#") ||
		variable.Parent() != checkerPkg.Scope() || checkerPkg.Scope().Lookup(variable.Name()) != variable {
		return fail()
	}
	pkgID := p.packageIDs[checkerPkg]
	pkg := p.SourcePackage(pkgID)
	if pkg == nil || pkg.Type != checkerPkg || pkg.Info == nil ||
		p.Packages[pkgID].ID != pkgID || p.Packages[pkgID].Path != path ||
		len(p.Packages[pkgID].Files) != len(pkg.Files) {
		return fail()
	}
	out := &typedIRManualMaintenanceInitializerSource{pkg: pkg, variable: variable, ordinal: -1}
	seen := map[IRFileID]bool{}
	for _, id := range p.Packages[pkgID].Files {
		if id == 0 || int(id) >= len(p.Files) || seen[id] {
			return fail()
		}
		seen[id] = true
		file := p.Files[id]
		if file.ID != id || file.Package != pkgID || file.AST == nil ||
			p.fileIDs[file.AST] != id {
			return fail()
		}
		inPackage := 0
		for _, source := range pkg.Files {
			if source == file.AST {
				inPackage++
			}
		}
		if inPackage != 1 {
			return fail()
		}
		for _, node := range file.AST.Decls {
			decl, ok := node.(*ast.GenDecl)
			if !ok || decl.Tok != token.VAR {
				continue
			}
			for _, node := range decl.Specs {
				vs, ok := node.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					if pkg.Info.Defs[name] != variable {
						continue
					}
					if out.spec != nil || len(vs.Names) != 1 || len(vs.Values) != 1 ||
						name.Name != variable.Name() || name.Pos() != variable.Pos() ||
						file.Source == nil || !typedIRManualRelative(file.Path, ".go") ||
						strings.HasSuffix(file.Path, "_test.go") {
						return fail()
					}
					out.file, out.spec = id, vs
				}
			}
		}
	}
	if out.spec == nil {
		return fail()
	}
	order := pkg.Info.InitOrder
	actual := p.Packages[pkgID].InitOrder
	if len(order) == 0 || len(order) != len(actual) {
		return fail()
	}
	for j, item := range order {
		if item == nil || item != actual[j] || item.Rhs == nil {
			return fail()
		}
		for _, lhs := range item.Lhs {
			if lhs != variable {
				continue
			}
			if out.init != nil || len(item.Lhs) != 1 || item.Rhs != out.spec.Values[0] {
				return fail()
			}
			out.init, out.ordinal = item, j
		}
	}
	if out.init == nil || out.ordinal < 0 || p.SpanNode(out.init.Rhs).File != out.file {
		return fail()
	}
	if rhs, ok := ast.Unparen(out.init.Rhs).(*ast.CallExpr); ok &&
		len(rhs.Args) == 0 && !rhs.Ellipsis.IsValid() {
		out.rhs = rhs
	} else {
		return fail()
	}
	if literal, ok := ast.Unparen(out.rhs.Fun).(*ast.FuncLit); ok && literal.Body != nil {
		out.literal = literal
	} else {
		return fail()
	}
	sig, _ := pkg.Info.TypeOf(out.literal).(*types.Signature)
	if err := typedIRManualSignature(sig, []typedIRManualArgMode{}); err != nil {
		return nil, err
	}
	out.result = variable.Type()
	if sig.Results().Len() != 1 || pkg.Info.TypeOf(out.init.Rhs) == nil ||
		!types.Identical(sig.Results().At(0).Type(), out.result) ||
		!types.Identical(pkg.Info.TypeOf(out.init.Rhs), out.result) ||
		!typedIRManualInitializerLocalUses(pkg, out.literal) {
		return fail()
	}
	return out, nil
}

func typedIRManualMaintenanceInitializerCheckedContract(p *IRProgram, source *typedIRManualMaintenanceInitializerSource) (typedIRManualInitializerContractRow, error) {
	// Only the checked one owned result crosses the current initializer
	// bridge. Use a different signature domain from a no-argument function.
	shape, err := typedIRManualMaintenanceType(source.result, false, map[types.Type]bool{})
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	raw, err := json.Marshal([]any{"go2rust.manual-initializer-contract/v1", shape})
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	declSHA, err := typedIRManualMaintenanceRegionSHA(p, source.file, source.spec)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	rhsSHA, err := typedIRManualMaintenanceRegionSHA(p, source.file, source.init.Rhs)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	bodySHA, err := typedIRManualMaintenanceRegionSHA(p, source.file, source.literal.Body)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	file := p.Files[source.file]
	// The exact checked language version is contextual evidence, not
	// inferred from source spelling or part of the stable variable ID.
	effective := source.pkg.Info.FileVersions[file.AST]
	if !version.IsValid(effective) {
		return typedIRManualInitializerContractRow{}, fmt.Errorf("missing actual checked maintenance initializer file language version")
	}
	path, name := source.pkg.Type.Path(), source.variable.Name()
	return typedIRManualInitializerContractRow{
		ID: "go.init-value/v1:" + path + "#" + name, Package: path, Variable: name,
		GoFile: file.Path, GoSHA256: typedIRManualDigest(file.Source), GoFileVersion: effective,
		DeclarationSHA256: declSHA, RHSSHA256: rhsSHA, BodySHA256: bodySHA,
		SignatureSHA256: typedIRManualDigest(raw),
		GoResult: types.TypeString(source.result, func(q *types.Package) string {
			if q == nil {
				return ""
			}
			return q.Path()
		}),
		InitOrdinal: source.ordinal,
	}, nil
}

func typedIRManualMaintenanceContractForInitializer(p *IRProgram, variable *types.Var) (typedIRManualInitializerContractRow, error) {
	source, err := typedIRManualMaintenanceInitializerSourceForVar(p, variable)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	return typedIRManualMaintenanceInitializerCheckedContract(p, source)
}

func typedIRManualMaintenanceInitializerContract(d *typedIRManualInitializerDecl) (typedIRManualInitializerContractRow, error) {
	if d == nil || d.program == nil || d.variable == nil || d.result == nil {
		return typedIRManualInitializerContractRow{}, fmt.Errorf("missing actual manual maintenance initializer")
	}
	source, err := typedIRManualMaintenanceInitializerSourceForVar(d.program, d.variable)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	if source.pkg != d.pkg || source.file != d.file || source.variable != d.variable ||
		source.init != d.init || source.ordinal != d.ordinal || source.rhs != d.rhs ||
		source.literal != d.literal || !types.Identical(source.result, d.result) {
		return typedIRManualInitializerContractRow{}, fmt.Errorf("different actual manual maintenance initializer")
	}
	row, err := typedIRManualMaintenanceInitializerCheckedContract(d.program, source)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	if row.Package != d.spec.Package || row.Variable != d.spec.Variable ||
		row.GoFile != d.spec.GoFile || row.GoSHA256 != d.spec.GoSHA256 {
		return typedIRManualInitializerContractRow{}, fmt.Errorf("different pinned manual maintenance initializer source")
	}
	return row, nil
}
