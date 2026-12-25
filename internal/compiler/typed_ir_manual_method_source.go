package compiler

// Narrow explicit local value-receiver method source authority. The
// original checked receiver is a separate owned ABI slot, never a
// receiverless replacement of the original method or a native handle.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const typedIRManualValueReceiverMode = "value_receiver"

func typedIRManualValueReceiverType(owner *types.Package, name string) *types.Named {
	if owner == nil || !token.IsIdentifier(name) || name == "_" {
		return nil
	}
	obj, _ := owner.Scope().Lookup(name).(*types.TypeName)
	if obj == nil || obj.IsAlias() || obj.Pkg() != owner || obj.Parent() != owner.Scope() {
		return nil
	}
	named, _ := obj.Type().(*types.Named)
	if named == nil || named.Obj() != obj || named.Origin() != named ||
		typedIRParamLen(named.TypeParams()) != 0 || named.TypeArgs().Len() != 0 ||
		!typedIRManualValueType(named, map[types.Type]bool{}) {
		return nil
	}
	return named
}

func typedIRManualValueMethodSignature(sig *types.Signature, receiver *types.Named, modes []typedIRManualArgMode) error {
	if sig == nil || receiver == nil || receiver.Obj() == nil ||
		typedIRManualValueReceiverType(receiver.Obj().Pkg(), receiver.Obj().Name()) != receiver ||
		sig.Recv() == nil || types.Unalias(sig.Recv().Type()) != receiver ||
		sig.Recv().Name() == "" || sig.Recv().Name() == "_" ||
		sig.Variadic() || typedIRParamLen(sig.TypeParams()) != 0 ||
		typedIRParamLen(sig.RecvTypeParams()) != 0 || modes == nil {
		return fmt.Errorf("manual method needs an ordinary concrete owned value receiver")
	}
	// This is only the existing ordered ordinary argument/result
	// shape check. The actual method Signature and Receiver object
	// remain in the declaration, instance, symbol and typed shell.
	ordinary := types.NewSignatureType(nil, nil, nil, sig.Params(), sig.Results(), false)
	return typedIRManualSignature(ordinary, modes)
}

func typedIRManualValueMethodSelection(receiver *types.Named, origin *types.Func) *types.Selection {
	if receiver == nil || origin == nil || origin.Origin() != origin ||
		receiver.Obj() == nil || origin.Pkg() != receiver.Obj().Pkg() {
		return nil
	}
	s := types.NewMethodSet(receiver).Lookup(origin.Pkg(), origin.Name())
	if s == nil || s.Kind() != types.MethodVal || s.Obj() != origin ||
		!types.Identical(s.Recv(), receiver) || s.Indirect() || len(s.Index()) != 1 {
		return nil
	}
	return s
}

// Resolve the exact original method by its actual selected declaring
// package and canonical named receiver base. Neither a method name
// from a different base nor a matching Rust carrier is an identity.
func typedIRManualValueMethodOrigin(p *IRProgram, packagePath, receiverType, function string) (*types.Func, error) {
	return typedIRManualMethodOrigin(p, packagePath, receiverType, function, typedIRManualValueReceiverMode)
}

func typedIRManualMethodOrigin(p *IRProgram, packagePath, receiverType, function, mode string) (*types.Func, error) {
	fail := func() (*types.Func, error) {
		return nil, fmt.Errorf("missing actual maintained value method declaration")
	}
	if p == nil || packagePath == "" || strings.Contains(packagePath, "#") ||
		!token.IsIdentifier(function) || function == "_" || function == "main" || function == "init" {
		return fail()
	}
	var owner *types.Package
	for j := 1; j < len(p.Packages); j++ {
		row := &p.Packages[j]
		if row.Path != packagePath {
			continue
		}
		q := p.SourcePackage(IRPackageID(j))
		if owner != nil || q == nil || q.Type == nil || q.Type.Path() != packagePath ||
			row.ID != IRPackageID(j) || p.packageIDs[q.Type] != row.ID {
			return fail()
		}
		owner = q.Type
	}
	receiver := typedIRManualValueReceiverType(owner, receiverType)
	if receiver == nil {
		return fail()
	}
	var methodType types.Type = receiver
	switch mode {
	case typedIRManualValueReceiverMode:
	case typedIRManualPointerReceiverMode:
		methodType = types.NewPointer(receiver)
	default:
		return fail()
	}
	selection := types.NewMethodSet(methodType).Lookup(owner, function)
	if selection == nil {
		return fail()
	}
	origin, _ := selection.Obj().(*types.Func)
	if origin == nil || origin.Name() != function || typedIRManualMethodSelection(receiver, origin, mode) == nil {
		return fail()
	}
	return origin, nil
}

// Verify the selected physical original declaration, checked receiver
// syntax and canonical receiver formal. Rust asset bytes and manifest
// ownership are rechecked by the containing existing manual plan.
func typedIRManualValueMethodSource(p *IRProgram, spec typedIRManualEntry) (*Package, IRFileID, *types.Func, *ast.FuncDecl, *types.Signature, *types.Named, error) {
	return typedIRManualMethodSource(p, spec, typedIRManualValueReceiverMode)
}

func typedIRManualMethodSource(p *IRProgram, spec typedIRManualEntry, mode string) (*Package, IRFileID, *types.Func, *ast.FuncDecl, *types.Signature, *types.Named, error) {
	fail := func() (*Package, IRFileID, *types.Func, *ast.FuncDecl, *types.Signature, *types.Named, error) {
		return nil, 0, nil, nil, nil, nil, fmt.Errorf("unproved actual selected manual value method source: %s.%s", spec.ReceiverType, spec.Function)
	}
	if p == nil || p.Compiler == nil || p.Compiler.fs == nil ||
		spec.ReceiverMode != mode ||
		!typedIRManualRelative(spec.GoFile, ".go") || strings.HasSuffix(spec.GoFile, "_test.go") ||
		!typedIRManualCanonicalDigest(spec.GoSHA256) || spec.Args == nil {
		return fail()
	}
	origin, err := typedIRManualMethodOrigin(p, spec.Package, spec.ReceiverType, spec.Function, mode)
	if err != nil {
		return fail()
	}
	var id IRFileID
	for j := 1; j < len(p.Files); j++ {
		file := p.Files[j]
		if file.Path != spec.GoFile {
			continue
		}
		if id != 0 || file.ID != IRFileID(j) || file.AST == nil || file.Source == nil ||
			p.fileIDs[file.AST] != file.ID || typedIRManualDigest(file.Source) != spec.GoSHA256 {
			return fail()
		}
		id = file.ID
	}
	if id == 0 {
		return fail()
	}
	file := p.Files[id]
	pkg := p.SourcePackage(file.Package)
	if pkg == nil || pkg.Type != origin.Pkg() || pkg.Info == nil ||
		p.packageIDs[pkg.Type] != file.Package || p.Packages[file.Package].Path != spec.Package {
		return fail()
	}
	inFiles, inRows := 0, 0
	for _, f := range pkg.Files {
		if f == file.AST {
			inFiles++
		}
	}
	for _, f := range p.Packages[file.Package].Files {
		if f == id {
			inRows++
		}
	}
	if inFiles != 1 || inRows != 1 {
		return fail()
	}
	receiver := typedIRManualValueReceiverType(pkg.Type, spec.ReceiverType)
	sig, _ := origin.Type().(*types.Signature)
	if err := typedIRManualMethodSignature(sig, receiver, spec.Args, mode); err != nil {
		return fail()
	}
	var decl *ast.FuncDecl
	for _, node := range file.AST.Decls {
		d, ok := node.(*ast.FuncDecl)
		if !ok || d.Name == nil || pkg.Info.Defs[d.Name] != origin {
			continue
		}
		if decl != nil || d.Body == nil || d.Name.Name != origin.Name() ||
			d.Name.Pos() != origin.Pos() || d.Recv == nil || len(d.Recv.List) != 1 {
			return fail()
		}
		field := d.Recv.List[0]
		receiverExpr := ast.Unparen(field.Type)
		if mode == typedIRManualPointerReceiverMode {
			pointer, ok := receiverExpr.(*ast.StarExpr)
			if !ok {
				return fail()
			}
			receiverExpr = ast.Unparen(pointer.X)
		}
		receiverName, ok := receiverExpr.(*ast.Ident)
		if !ok || len(field.Names) != 1 ||
			pkg.Info.Uses[receiverName] != receiver.Obj() ||
			pkg.Info.Defs[field.Names[0]] != sig.Recv() ||
			field.Names[0].Name != sig.Recv().Name() {
			return fail()
		}
		decl = d
	}
	if decl == nil || typedIRManualMethodSelection(receiver, origin, mode) == nil {
		return fail()
	}
	if p.Entry != 0 && int(p.Entry) < len(p.Symbols) && p.Symbols[p.Entry].Object == origin {
		return fail()
	}
	for _, root := range p.TestRoots {
		if root.Object == origin {
			return fail()
		}
	}
	if mode == typedIRManualPointerReceiverMode && !typedIRManualPointerReceiverLocalUses(pkg.Info, decl, sig) {
		return fail()
	}
	return pkg, id, origin, decl, sig, receiver, nil
}

// A generated declaration can describe the same stable method contract
// without a handwritten implementation or a manifest selection.
func typedIRManualValueMethodSourceForOrigin(p *IRProgram, origin *types.Func, modes []typedIRManualArgMode) (*Package, IRFileID, *ast.FuncDecl, *types.Signature, *types.Named, error) {
	return typedIRManualMethodSourceForOrigin(p, origin, modes, typedIRManualValueReceiverMode)
}

func typedIRManualMethodSourceForOrigin(p *IRProgram, origin *types.Func, modes []typedIRManualArgMode, mode string) (*Package, IRFileID, *ast.FuncDecl, *types.Signature, *types.Named, error) {
	fail := func() (*Package, IRFileID, *ast.FuncDecl, *types.Signature, *types.Named, error) {
		return nil, 0, nil, nil, nil, fmt.Errorf("missing actual selected value method source")
	}
	if p == nil || origin == nil || origin.Pkg() == nil || origin.Origin() != origin {
		return fail()
	}
	sig, _ := origin.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return fail()
	}
	receiverType := types.Unalias(sig.Recv().Type())
	if mode == typedIRManualPointerReceiverMode {
		pointer, ok := receiverType.(*types.Pointer)
		if !ok {
			return fail()
		}
		receiverType = types.Unalias(pointer.Elem())
	}
	receiver, _ := receiverType.(*types.Named)
	if receiver == nil || receiver.Obj() == nil || receiver.Obj().Pkg() != origin.Pkg() {
		return fail()
	}
	var file IRFileID
	for j := 1; j < len(p.Files); j++ {
		f := p.Files[j]
		q := p.SourcePackage(f.Package)
		if q == nil || q.Type != origin.Pkg() {
			continue
		}
		if q.Info == nil || f.AST == nil || f.Source == nil {
			return fail()
		}
		for _, node := range f.AST.Decls {
			d, ok := node.(*ast.FuncDecl)
			if !ok || d.Name == nil || q.Info.Defs[d.Name] != origin {
				continue
			}
			if file != 0 || f.ID != IRFileID(j) {
				return fail()
			}
			file = f.ID
		}
	}
	if file == 0 {
		return fail()
	}
	f := p.Files[file]
	spec := typedIRManualEntry{Package: origin.Pkg().Path(), GoFile: f.Path,
		GoSHA256: typedIRManualDigest(f.Source), Function: origin.Name(), Args: modes,
		ReceiverType: receiver.Obj().Name(), ReceiverMode: mode}
	q, id, actual, decl, checked, named, err := typedIRManualMethodSource(p, spec, mode)
	if err != nil || actual != origin || id != file || checked != sig || named != receiver {
		return fail()
	}
	return q, id, decl, checked, named, nil
}
