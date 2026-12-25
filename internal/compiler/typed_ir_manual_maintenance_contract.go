package compiler

// This maintenance identity describes an actual selected, checked local
// declaration. It is not admission to the manual ABI, an import or operation
// grant, or evidence that an original Go body can be translated. All existing
// source/manifest, binding, verifier and Rust bridge checks remain required.
import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"strings"
)

type typedIRManualContractRow struct {
	ID                string                 `json:"id"`
	Package           string                 `json:"package"`
	Function          string                 `json:"function"`
	ReceiverType      string                 `json:"receiver_type,omitempty"`
	ReceiverMode      string                 `json:"receiver_mode,omitempty"`
	GoFile            string                 `json:"go_file"`
	GoSHA256          string                 `json:"go_sha256"`
	GoFileVersion     string                 `json:"go_file_version"`
	DeclarationSHA256 string                 `json:"declaration_sha256"`
	BodySHA256        string                 `json:"body_sha256"`
	SignatureSHA256   string                 `json:"signature_sha256"`
	GoSignature       string                 `json:"go_signature"` // display only
	Modes             []typedIRManualArgMode `json:"argument_modes"`
	ResultModes       []typedIRManualResultMode `json:"result_modes,omitempty"`
	CheckedResultSemanticsSHA256 string `json:"checked_result_semantics_sha256,omitempty"`
}

// Contract encoding has a separate version from declaration identity. The
// encoding uses ordered JSON arrays, not Go printer text, file positions,
// ephemeral IR IDs, or Rust carrier spellings. Nominal identities and
// structural layouts are both retained: a named record can change layout
// while its displayed function signature stays unchanged.
func typedIRManualMaintenanceType(t types.Type, readonly bool, active map[types.Type]bool) ([]any, error) {
	if t == nil {
		return nil, fmt.Errorf("missing checked maintenance contract type")
	}
	t = types.Unalias(t)
	if active[t] {
		return nil, fmt.Errorf("recursive maintenance contract type")
	}
	active[t] = true
	defer delete(active, t)
	switch x := t.(type) {
	case *types.Named:
		obj := x.Obj()
		if obj == nil || obj.IsAlias() || obj.Pkg() == nil || obj.Pkg().Path() == "" ||
			obj.Parent() != obj.Pkg().Scope() || obj.Pkg().Scope().Lookup(obj.Name()) != obj ||
			x.Origin() != x || typedIRParamLen(x.TypeParams()) != 0 {
			return nil, fmt.Errorf("unproved nominal maintenance contract type")
		}
		shape, err := typedIRManualMaintenanceType(x.Underlying(), readonly, active)
		if err != nil {
			return nil, err
		}
		return []any{"named", obj.Pkg().Path(), obj.Name(), shape}, nil
	case *types.Basic:
		switch x.Kind() {
		case types.Bool, types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
			types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64,
			types.Float32, types.Float64, types.String:
			// byte/rune aliases have the corresponding canonical basic kind.
			return []any{"basic", types.Typ[x.Kind()].Name()}, nil
		}
	case *types.Slice:
		if readonly && types.Identical(x.Elem(), types.Typ[types.Uint8]) {
			return []any{"readonly-visible-slice", []any{"basic", "uint8"}}, nil
		}
	case *types.Array:
		if x.Len() < 0 {
			return nil, fmt.Errorf("invalid maintenance contract array length")
		}
		elem, err := typedIRManualMaintenanceType(x.Elem(), false, active)
		if err != nil {
			return nil, err
		}
		return []any{"array", x.Len(), elem}, nil
	case *types.Struct:
		fields := make([]any, 0, x.NumFields())
		for j := 0; j < x.NumFields(); j++ {
			field := x.Field(j)
			pkgPath := ""
			// Exported field identity is independent of its declaring
			// package. Unexported fields retain actual package identity.
			if !field.Exported() {
				if field.Pkg() == nil || field.Pkg().Path() == "" {
					return nil, fmt.Errorf("unproved unexported maintenance contract field")
				}
				pkgPath = field.Pkg().Path()
			}
			shape, err := typedIRManualMaintenanceType(field.Type(), false, active)
			if err != nil {
				return nil, err
			}
			// Go tags are byte strings, including escaped non-UTF-8 bytes.
			// JSON string encoding can normalize invalid bytes; byte-slice
			// base64 encoding preserves their exact checked identity.
			fields = append(fields, []any{field.Name(), pkgPath, field.Embedded(), []byte(x.Tag(j)), shape})
		}
		return []any{"struct", fields}, nil
	}
	return nil, fmt.Errorf("unsupported maintenance contract type %T", t)
}

func typedIRManualMaintenanceSignatureSHA(sig *types.Signature, modes []typedIRManualArgMode) (string, error) {
	// The first maintenance vertical has exactly the existing v1 concrete
	// local function ABI. A digest is not a way to extend that ABI.
	if modes == nil {
		return "", fmt.Errorf("missing explicit maintenance argument modes")
	}
	if err := typedIRManualSignature(sig, modes); err != nil {
		return "", err
	}
	args := make([]any, 0, sig.Params().Len())
	for j, mode := range modes {
		shape, err := typedIRManualMaintenanceType(sig.Params().At(j).Type(),
			mode == typedIRManualVisibleBytesArg, map[types.Type]bool{})
		if err != nil {
			return "", err
		}
		args = append(args, []any{string(mode), shape})
	}
	results := make([]any, 0, sig.Results().Len())
	for j := 0; j < sig.Results().Len(); j++ {
		shape, err := typedIRManualMaintenanceType(sig.Results().At(j).Type(), false, map[types.Type]bool{})
		if err != nil {
			return "", err
		}
		results = append(results, shape)
	}
	raw, err := json.Marshal([]any{"go2rust.manual-function-contract/v1", args, results})
	if err != nil {
		return "", err
	}
	return typedIRManualDigest(raw), nil
}

func typedIRManualValueMethodMaintenanceSignatureSHA(sig *types.Signature, receiver *types.Named, modes []typedIRManualArgMode) (string, error) {
	return typedIRManualMethodMaintenanceSignatureSHA(sig, receiver, modes, typedIRManualValueReceiverMode)
}

func typedIRManualMethodMaintenanceSignatureSHA(sig *types.Signature, receiver *types.Named, modes []typedIRManualArgMode, mode string) (string, error) {
	if err := typedIRManualMethodSignature(sig, receiver, modes, mode); err != nil {
		return "", err
	}
	recv, err := typedIRManualMaintenanceType(receiver, false, map[types.Type]bool{})
	if err != nil {
		return "", err
	}
	args := make([]any, 0, sig.Params().Len())
	for j, mode := range modes {
		shape, err := typedIRManualMaintenanceType(sig.Params().At(j).Type(),
			mode == typedIRManualVisibleBytesArg, map[types.Type]bool{})
		if err != nil {
			return "", err
		}
		args = append(args, []any{string(mode), shape})
	}
	results := make([]any, 0, sig.Results().Len())
	for j := 0; j < sig.Results().Len(); j++ {
		shape, err := typedIRManualMaintenanceType(sig.Results().At(j).Type(), false, map[types.Type]bool{})
		if err != nil {
			return "", err
		}
		results = append(results, shape)
	}
	// The receiver is a real separate ABI position with its actual
	// canonical nominal type and owned layout, not an additional
	// ordinary parameter or an erased method signature.
	raw, err := json.Marshal([]any{"go2rust.manual-method-contract/v1",
		[]any{mode, recv}, args, results})
	if err != nil {
		return "", err
	}
	return typedIRManualDigest(raw), nil
}

func typedIRManualValueMethodMaintenanceCheckedContract(p *IRProgram, pkg *Package, fileID IRFileID,
	decl *ast.FuncDecl, origin *types.Func, sig *types.Signature, receiver *types.Named,
	modes []typedIRManualArgMode) (typedIRManualContractRow, error) {
	return typedIRManualMethodMaintenanceCheckedContract(p, pkg, fileID, decl, origin, sig, receiver, modes, typedIRManualValueReceiverMode)
}

func typedIRManualMethodMaintenanceCheckedContract(p *IRProgram, pkg *Package, fileID IRFileID,
	decl *ast.FuncDecl, origin *types.Func, sig *types.Signature, receiver *types.Named,
	modes []typedIRManualArgMode, mode string) (typedIRManualContractRow, error) {
	signatureSHA, err := typedIRManualMethodMaintenanceSignatureSHA(sig, receiver, modes, mode)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	declarationSHA, err := typedIRManualMaintenanceRegionSHA(p, fileID, decl)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	bodySHA, err := typedIRManualMaintenanceRegionSHA(p, fileID, decl.Body)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	file := p.Files[fileID]
	effective := pkg.Info.FileVersions[file.AST]
	if !version.IsValid(effective) {
		return typedIRManualContractRow{}, fmt.Errorf("missing actual checked maintenance file language version")
	}
	path, base := pkg.Type.Path(), receiver.Obj().Name()
	return typedIRManualContractRow{
		ID: "go.method/v1:" + path + "#" + base + "." + origin.Name(),
		Package: path, Function: origin.Name(), ReceiverType: base, ReceiverMode: mode,
		GoFile: file.Path, GoSHA256: typedIRManualDigest(file.Source), GoFileVersion: effective,
		DeclarationSHA256: declarationSHA, BodySHA256: bodySHA, SignatureSHA256: signatureSHA,
		GoSignature: types.TypeString(sig, func(q *types.Package) string {
			if q == nil {
				return ""
			}
			return q.Path()
		}),
		Modes: append([]typedIRManualArgMode{}, modes...),
	}, nil
}

// Both current manual bindings and prospective generated bindings must
// resolve through the same actual selected package, checked object, original
// physical declaration AST and parser input bytes. A source path or displayed
// signature by itself never locates a declaration.
func typedIRManualMaintenanceSource(p *IRProgram, origin *types.Func) (*Package, IRFileID, *ast.FuncDecl, error) {
	fail := func() (*Package, IRFileID, *ast.FuncDecl, error) {
		return nil, 0, nil, fmt.Errorf("unproved selected local maintenance declaration")
	}
	if p == nil || p.Compiler == nil || p.Compiler.fs == nil || origin == nil ||
		origin.Origin() != origin || origin.Pkg() == nil || !token.IsIdentifier(origin.Name()) ||
		origin.Name() == "_" || origin.Name() == "init" || origin.Name() == "main" {
		return fail()
	}
	checkerPkg := origin.Pkg()
	packagePath := checkerPkg.Path()
	if packagePath == "" || strings.Contains(packagePath, "#") ||
		origin.Parent() != checkerPkg.Scope() || checkerPkg.Scope().Lookup(origin.Name()) != origin {
		return fail()
	}
	pkgID := p.packageIDs[checkerPkg]
	pkg := p.SourcePackage(pkgID)
	if pkg == nil || pkg.Type != checkerPkg || pkg.Info == nil ||
		p.Packages[pkgID].ID != pkgID || p.Packages[pkgID].Path != packagePath {
		return fail()
	}
	if p.Entry != 0 {
		if int(p.Entry) >= len(p.Symbols) || p.Symbols[p.Entry].Object == origin {
			return fail()
		}
	}
	for _, root := range p.TestRoots {
		if root.Object == origin {
			return fail()
		}
	}
	var found *ast.FuncDecl
	var fileID IRFileID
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
			d, ok := node.(*ast.FuncDecl)
			if !ok || d.Name == nil || pkg.Info.Defs[d.Name] != origin {
				continue
			}
			if found != nil || d.Recv != nil || d.Body == nil || d.Name.Name != origin.Name() ||
				d.Name.Pos() != origin.Pos() || file.Source == nil ||
				!typedIRManualRelative(file.Path, ".go") || strings.HasSuffix(file.Path, "_test.go") {
				return fail()
			}
			found, fileID = d, id
		}
	}
	if found == nil {
		return fail()
	}
	return pkg, fileID, found, nil
}

func typedIRManualMaintenanceRegionSHA(p *IRProgram, id IRFileID, n ast.Node) (string, error) {
	if p == nil || p.Compiler == nil || p.Compiler.fs == nil || n == nil ||
		id == 0 || int(id) >= len(p.Files) || !n.Pos().IsValid() || !n.End().IsValid() {
		return "", fmt.Errorf("missing original maintenance source region")
	}
	file := p.Files[id]
	if file.AST == nil || file.Source == nil {
		return "", fmt.Errorf("missing captured maintenance source")
	}
	fs := p.Compiler.fs
	tf := fs.File(file.AST.Pos())
	if tf == nil || tf != fs.File(n.Pos()) || tf != fs.File(n.End()) ||
		tf.Size() != len(file.Source) {
		return "", fmt.Errorf("different actual physical maintenance source file")
	}
	// Check exact bounds before slicing rather than accepting clamped
	// token.File.Offset for a mismatched position.
	start, end := int(n.Pos())-tf.Base(), int(n.End())-tf.Base()
	if start < 0 || end <= start || end > len(file.Source) {
		return "", fmt.Errorf("invalid actual maintenance source region")
	}
	return typedIRManualDigest(file.Source[start:end]), nil
}

// Explicit pointer scope only. The existing ordinary/v4 discovery path never
// promotes a pointer method to an owned value receiver or an eligible v4 body.
func typedIRManualPointerMethodMaintenanceContractForOrigin(p *IRProgram, origin *types.Func, modes []typedIRManualArgMode) (typedIRManualContractRow, error) {
	pkg, fileID, decl, checked, receiver, err := typedIRManualMethodSourceForOrigin(p, origin, modes, typedIRManualPointerReceiverMode)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	return typedIRManualMethodMaintenanceCheckedContract(p, pkg, fileID, decl, origin, checked, receiver, modes, typedIRManualPointerReceiverMode)
}

func typedIRManualMaintenanceContractForOrigin(p *IRProgram, origin *types.Func, modes []typedIRManualArgMode) (typedIRManualContractRow, error) {
	if origin != nil {
		if sig, ok := origin.Type().(*types.Signature); ok && sig.Recv() != nil {
			pkg, fileID, decl, checked, receiver, err := typedIRManualValueMethodSourceForOrigin(p, origin, modes)
			if err != nil {
				return typedIRManualContractRow{}, err
			}
			return typedIRManualValueMethodMaintenanceCheckedContract(p, pkg, fileID, decl, origin, checked, receiver, modes)
		}
	}
	pkg, fileID, decl, err := typedIRManualMaintenanceSource(p, origin)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	return typedIRManualMaintenanceCheckedContract(p, pkg, fileID, decl, origin, modes)
}

func typedIRManualMaintenanceCheckedContract(p *IRProgram, pkg *Package, fileID IRFileID, decl *ast.FuncDecl,
	origin *types.Func, modes []typedIRManualArgMode) (typedIRManualContractRow, error) {
	return typedIRManualMaintenanceCheckedContractWithResults(p,pkg,fileID,decl,origin,modes,nil)
}

func typedIRManualFreshResultMaintenanceContractForOrigin(p *IRProgram,origin *types.Func,modes []typedIRManualArgMode,results []typedIRManualResultMode)(typedIRManualContractRow,error){
	pkg,fileID,decl,err:=typedIRManualMaintenanceSource(p,origin);if err!=nil{return typedIRManualContractRow{},err}
	if !typedIRManualFreshBytesErrorModes(results){return typedIRManualContractRow{},fmt.Errorf("missing explicit mediated result modes")}
	return typedIRManualMaintenanceCheckedContractWithResults(p,pkg,fileID,decl,origin,modes,results)
}

func typedIRManualMaintenanceCheckedContractWithResults(p *IRProgram, pkg *Package, fileID IRFileID, decl *ast.FuncDecl,
	origin *types.Func, modes []typedIRManualArgMode,results []typedIRManualResultMode) (typedIRManualContractRow, error) {
	sig, _ := origin.Type().(*types.Signature)
	signatureSHA, err := typedIRManualMaintenanceSignatureSHAWithResults(sig, modes,results)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	declarationSHA, err := typedIRManualMaintenanceRegionSHA(p, fileID, decl)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	bodySHA, err := typedIRManualMaintenanceRegionSHA(p, fileID, decl.Body)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	file := p.Files[fileID]
	// The same source bytes and Go signature can acquire different
	// language semantics under a changed module or per-file version.
	// Record the actual checked file version, never infer a fallback.
	effective := pkg.Info.FileVersions[file.AST]
	if !version.IsValid(effective) {
		return typedIRManualContractRow{}, fmt.Errorf("missing actual checked maintenance file language version")
	}
	semanticSHA:=""
	if results!=nil{
		proof,err:=typedIRManualFreshResultCheckedBody(pkg,origin,decl,modes,results);if err!=nil{return typedIRManualContractRow{},err}
		if proof==nil||!typedIRManualCanonicalDigest(proof.checkedSemanticsSHA){return typedIRManualContractRow{},fmt.Errorf("missing actual checked result semantic witness")}
		semanticSHA=proof.checkedSemanticsSHA
	}
	path := pkg.Type.Path()
	return typedIRManualContractRow{
		ID: "go.func/v1:" + path + "#" + origin.Name(),
		Package: path, Function: origin.Name(), GoFile: file.Path,
		GoSHA256: typedIRManualDigest(file.Source), GoFileVersion: effective,
		DeclarationSHA256: declarationSHA, BodySHA256: bodySHA,
		SignatureSHA256: signatureSHA,
		GoSignature: types.TypeString(sig, func(q *types.Package) string {
			if q == nil {
				return ""
			}
			return q.Path()
		}),
		Modes: append([]typedIRManualArgMode{}, modes...),
		ResultModes:append([]typedIRManualResultMode(nil),results...),CheckedResultSemanticsSHA256:semanticSHA,
	}, nil
}

func typedIRManualMaintenanceContract(d *typedIRManualDecl) (typedIRManualContractRow, error) {
	if d == nil || d.program == nil || d.origin == nil || d.signature == nil ||
		d.origin.Type() != d.signature {
		return typedIRManualContractRow{}, fmt.Errorf("missing actual manual maintenance declaration")
	}
	if d.receiver != nil {
		pkg, fileID, origin, decl, sig, receiver, err := typedIRManualMethodSource(d.program, d.spec, d.spec.ReceiverMode)
		if err != nil {
			return typedIRManualContractRow{}, err
		}
		if pkg != d.pkg || fileID != d.file || origin != d.origin || decl != d.decl || sig != d.signature || receiver != d.receiver {
			return typedIRManualContractRow{}, fmt.Errorf("different actual manual value method maintenance declaration")
		}
		row, err := typedIRManualMethodMaintenanceCheckedContract(d.program, pkg, fileID, decl, origin, sig, receiver, d.spec.Args, d.spec.ReceiverMode)
		if err != nil {
			return typedIRManualContractRow{}, err
		}
		if row.Package != d.spec.Package || row.Function != d.spec.Function || row.GoFile != d.spec.GoFile ||
			row.GoSHA256 != d.spec.GoSHA256 || row.ReceiverType != d.spec.ReceiverType || row.ReceiverMode != d.spec.ReceiverMode {
			return typedIRManualContractRow{}, fmt.Errorf("different pinned manual value method maintenance source")
		}
		return row, nil
	}
	pkg, fileID, decl, err := typedIRManualMaintenanceSource(d.program, d.origin)
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	if pkg != d.pkg || fileID != d.file || decl != d.decl {
		return typedIRManualContractRow{}, fmt.Errorf("different actual manual maintenance declaration")
	}
	if (d.spec.Results!=nil)!=(d.freshResult!=nil){return typedIRManualContractRow{},fmt.Errorf("missing actual mediated result source proof")}
	if d.freshResult!=nil{if err:=d.freshResult.revalidate();err!=nil{return typedIRManualContractRow{},err}}
	row, err := typedIRManualMaintenanceCheckedContractWithResults(d.program, pkg, fileID, decl, d.origin, d.spec.Args,d.spec.Results)
	if err==nil&&d.freshResult!=nil&&row.CheckedResultSemanticsSHA256!=d.freshResult.checkedSemanticsSHA{return typedIRManualContractRow{},fmt.Errorf("different actual mediated result semantic witness")}
	if err != nil {
		return typedIRManualContractRow{}, err
	}
	if row.Package != d.spec.Package || row.Function != d.spec.Function ||
		row.GoFile != d.spec.GoFile || row.GoSHA256 != d.spec.GoSHA256 {
		return typedIRManualContractRow{}, fmt.Errorf("different pinned manual maintenance source")
	}
	return row, nil
}
