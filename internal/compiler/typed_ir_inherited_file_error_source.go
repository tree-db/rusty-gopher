package compiler

// Non-granting nominal error identity for inherited File Read/Write.
// Do not map an actual PathError or syscall.Errno to a private text
// error TypeKey, invent a package, or authorize dynamic dispatch here.
import (
	"fmt"
	"go/types"
)

type typedIRInheritedFileErrorSourceReceipt struct {
	operation                      *typedIRInheritedFileSourceReceipt
	planner                        *typedIRInterfacePlanner
	fs, syscall                    *types.Package
	pathAlias, pathName, errnoName *types.TypeName
	pathPointer, errno             types.Type
	pathFields                     []*types.Var
	pathMethods, errnoMethods      []*types.Selection
	eof, unexpectedEOF             *types.Var
}

func typedIRInheritedFileActualErrorMethod(receiver types.Type, pkg *types.Package, name string, params, results []types.Type) (*types.Selection, error) {
	selected := types.NewMethodSet(receiver).Lookup(pkg, name)
	if selected == nil || selected.Kind() != types.MethodVal || !types.Identical(selected.Recv(), receiver) || len(selected.Index()) != 1 {
		return nil, fmt.Errorf("different actual canonical error method selection %s", name)
	}
	f, _ := selected.Obj().(*types.Func)
	if f == nil || f.Pkg() != pkg || f.Name() != name || f.Origin() != f {
		return nil, fmt.Errorf("different actual canonical error method declaration %s", name)
	}
	declared, _ := f.Type().(*types.Signature)
	if declared == nil || declared.Recv() == nil || !types.Identical(declared.Recv().Type(), receiver) || !irStdSignature(typedIRSignatureWithoutReceiver(selected.Type()), false, params, results) {
		return nil, fmt.Errorf("different actual canonical error method ABI %s", name)
	}
	return selected, nil
}
func authenticateTypedIRInheritedFileErrorSource(q *typedIRInterfacePlanner, o *typedIRInheritedFileSourceReceipt) (*typedIRInheritedFileErrorSourceReceipt, error) {
	bad := func(why string) (*typedIRInheritedFileErrorSourceReceipt, error) {
		return nil, fmt.Errorf("unproved inherited File nominal error source: %s", why)
	}
	if q == nil || q.program == nil || o == nil || o.program != q.program || o.bindings != q.familyBindings || o.os == nil || o.io == nil {
		return bad("different actual selected source/operation owner")
	}
	if err := o.revalidate(); err != nil {
		return nil, err
	}
	fs, err := q.actualStockPackage("io/fs")
	if err != nil {
		return nil, err
	}
	sys, err := q.actualStockPackage("syscall")
	if err != nil {
		return nil, err
	}
	// An incomplete checked stock export package is not authority to
	// fabricate a type or run a new importer. The caller must separately
	// own canonical completion through the same selected export loader.
	if fs == nil || sys == nil || !fs.Complete() || !sys.Complete() || fs.Path() != "io/fs" || sys.Path() != "syscall" || q.program.packageIDs[fs] != 0 || q.program.packageIDs[sys] != 0 {
		return bad("missing complete actual io/fs or syscall checked export")
	}
	r := &typedIRInheritedFileErrorSourceReceipt{operation: o, planner: q, fs: fs, syscall: sys}
	r.pathAlias, _ = o.os.Scope().Lookup("PathError").(*types.TypeName)
	r.pathName, _ = fs.Scope().Lookup("PathError").(*types.TypeName)
	r.errnoName, _ = sys.Scope().Lookup("Errno").(*types.TypeName)
	if r.pathAlias == nil || r.pathName == nil || r.errnoName == nil || !r.pathAlias.IsAlias() || r.pathAlias.Pkg() != o.os ||
		r.pathName.Pkg() != fs || r.pathName.IsAlias() || r.errnoName.Pkg() != sys || r.errnoName.IsAlias() ||
		!types.Identical(types.Unalias(r.pathAlias.Type()), r.pathName.Type()) {
		return bad("different actual os.PathError alias or errno nominal identity")
	}
	pn, ok := r.pathName.Type().(*types.Named)
	if !ok || pn.Obj() != r.pathName {
		return bad("different actual fs.PathError nominal type")
	}
	rec, ok := pn.Underlying().(*types.Struct)
	errType := types.Universe.Lookup("error").Type()
	if !ok || rec.NumFields() != 3 {
		return bad("different actual fs.PathError record")
	}
	want := []struct {
		name string
		t    types.Type
	}{{"Op", types.Typ[types.String]}, {"Path", types.Typ[types.String]}, {"Err", errType}}
	for j, x := range want {
		f := rec.Field(j)
		if f == nil || f.Pkg() != fs || f.Name() != x.name || f.Embedded() || !f.Exported() || rec.Tag(j) != "" || !types.Identical(f.Type(), x.t) {
			return bad("different actual PathError field identity")
		}
		r.pathFields = append(r.pathFields, f)
	}
	r.pathPointer = types.NewPointer(pn)
	n, ok := r.errnoName.Type().(*types.Named)
	if !ok || n.Obj() != r.errnoName || !types.Identical(n.Underlying(), types.Typ[types.Uintptr]) {
		return bad("different canonical syscall.Errno underlying uintptr")
	}
	r.errno = n
	if !types.AssignableTo(r.pathPointer, errType) || !types.AssignableTo(r.errno, errType) {
		return bad("different canonical error interface implementation")
	}
	str, booltype := types.Typ[types.String], types.Typ[types.Bool]
	for _, m := range []struct {
		receiver        types.Type
		pkg             *types.Package
		name            string
		params, results []types.Type
	}{
		{r.pathPointer, fs, "Error", nil, []types.Type{str}},
		{r.pathPointer, fs, "Unwrap", nil, []types.Type{errType}},
		{r.pathPointer, fs, "Timeout", nil, []types.Type{booltype}},
		{r.errno, sys, "Error", nil, []types.Type{str}},
		{r.errno, sys, "Is", []types.Type{errType}, []types.Type{booltype}},
		{r.errno, sys, "Temporary", nil, []types.Type{booltype}},
		{r.errno, sys, "Timeout", nil, []types.Type{booltype}},
	} {
		selected, err := typedIRInheritedFileActualErrorMethod(m.receiver, m.pkg, m.name, m.params, m.results)
		if err != nil {
			return nil, err
		}
		if m.pkg == fs {
			r.pathMethods = append(r.pathMethods, selected)
		} else {
			r.errnoMethods = append(r.errnoMethods, selected)
		}
	}
	if types.NewMethodSet(r.pathPointer).Len() != len(r.pathMethods) || types.NewMethodSet(r.errno).Len() != len(r.errnoMethods) {
		return bad("different full canonical returned error method roster")
	}
	r.eof, _ = o.io.Scope().Lookup("EOF").(*types.Var)
	r.unexpectedEOF, _ = o.io.Scope().Lookup("ErrUnexpectedEOF").(*types.Var)
	if r.eof == nil || r.unexpectedEOF == nil || r.eof == r.unexpectedEOF || r.eof.Pkg() != o.io || r.unexpectedEOF.Pkg() != o.io ||
		!types.Identical(r.eof.Type(), errType) || !types.Identical(r.unexpectedEOF.Type(), errType) {
		return bad("different canonical io EOF/UnexpectedEOF singleton objects")
	}
	// No q.concrete, q.Box, demand insertion, native dynamic method
	// registration, startup owner, or type/rust emission occurs here.
	return r, nil
}
