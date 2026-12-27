package compiler

// A candidate-only renderer for a checked boolean observer. This does not
// admit a hand provider, establish resource lifetime, or authorize emission
// by the ordinary compiler. The independent snapshot provider must establish
// the original receiver's two observations in a single live-owner borrow.
import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type typedIROwnedBoolObserverCandidate struct {
	Wrapper,Child,Snapshot string
	Declaration string
	FileSHA256 string
	DeclarationSHA256 string
	BodySHA256 string
	GoVersion string
	GeneratedABI string
	RetainedABI string
	SnapshotABI string
	BoolOrdinal int
	ErrorOrdinal int
	BoolField string
	ErrorField string
	Rust string
	NeedsIndependentLiveOwnerSnapshot bool
}

func typedIROwnedBoolObserverCandidateFor(pkg *Package, fs *token.FileSet, captured map[*ast.File][]byte, origin *types.Func, wrapper, child, snapshot string)(*typedIROwnedBoolObserverCandidate,error){
	fail:=func(detail string)(*typedIROwnedBoolObserverCandidate,error){return nil,fmt.Errorf("unsupported checked owned bool observer: %s",detail)}
	if pkg==nil||pkg.State!=2||pkg.Type==nil||!pkg.Type.Complete()||pkg.Info==nil||fs==nil||origin==nil||origin.Origin()!=origin||origin.Pkg()!=pkg.Type{return fail("checked package or method")}
	if !typedIROwnedLifecycleRustIdent(wrapper)||!typedIROwnedLifecycleRustIdent(child)||!typedIROwnedLifecycleRustPath(snapshot){return fail("candidate Rust ABI names")}
	sig,ok:=origin.Type().(*types.Signature)
	if !ok||sig.Recv()==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||sig.Params().Len()!=0||sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return fail("observer signature")}
	ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer)
	if !ok{return fail("pointer receiver")}
	owner,ok:=types.Unalias(ptr.Elem()).(*types.Named)
	if !ok{return fail("nominal receiver")}
	ownerID,ok:=typedIROwnedLifecycleNominal(owner)
	if !ok||owner.Obj().Pkg()!=pkg.Type{return fail("nominal owner")}
	record,ok:=owner.Underlying().(*types.Struct)
	if !ok{return fail("struct receiver")}
	method:=types.NewMethodSet(ptr).Lookup(pkg.Type,origin.Name())
	if method==nil||method.Obj()!=origin||len(method.Index())!=1||!types.Identical(method.Recv(),ptr){return fail("actual direct method")}
	var file *ast.File
	var decl *ast.FuncDecl
	for _,f:=range pkg.Files{
		if f==nil{return fail("source file")}
		for _,node:=range f.Decls{
			d,ok:=node.(*ast.FuncDecl)
			if !ok||d.Name==nil||pkg.Info.Defs[d.Name]!=origin{continue}
			if decl!=nil{return fail("duplicate method")}
			file,decl=f,d
		}
	}
	if decl==nil||decl.Body==nil||decl.Recv==nil||len(decl.Recv.List)!=1||len(decl.Recv.List[0].Names)!=1||
		pkg.Info.Defs[decl.Recv.List[0].Names[0]]!=sig.Recv()||len(decl.Body.List)!=1{return fail("single checked receiver and return")}
	ret,ok:=decl.Body.List[0].(*ast.ReturnStmt)
	if !ok||len(ret.Results)!=1{return fail("single return")}
	unparen:=func(e ast.Expr)ast.Expr{
		for {p,ok:=e.(*ast.ParenExpr);if !ok{return e};e=p.X}
	}
	both,ok:=unparen(ret.Results[0]).(*ast.BinaryExpr)
	if !ok||both.Op!=token.LAND||!types.Identical(pkg.Info.TypeOf(both),types.Typ[types.Bool]){return fail("short-circuit conjunction")}
	field:=func(e ast.Expr,want types.Type)(int,*types.Var,bool){
		x,ok:=unparen(e).(*ast.SelectorExpr);if !ok{return 0,nil,false}
		id,ok:=unparen(x.X).(*ast.Ident);if !ok||pkg.Info.Uses[id]!=sig.Recv(){return 0,nil,false}
		sel:=pkg.Info.Selections[x]
		if sel==nil||sel.Kind()!=types.FieldVal||!types.Identical(sel.Recv(),ptr)||len(sel.Index())!=1{return 0,nil,false}
		i:=sel.Index()[0];if i<0||i>=record.NumFields(){return 0,nil,false}
		f:=record.Field(i)
		if sel.Obj()!=f||pkg.Info.Uses[x.Sel]!=f||!types.Identical(f.Type(),want)||!types.Identical(pkg.Info.TypeOf(x),want){return 0,nil,false}
		return i,f,true
	}
	bi,bf,ok:=field(both.X,types.Typ[types.Bool]);if !ok{return fail("direct bool field")}
	eq,ok:=unparen(both.Y).(*ast.BinaryExpr)
	if !ok||eq.Op!=token.EQL||!types.Identical(pkg.Info.TypeOf(eq),types.Typ[types.Bool]){return fail("error nil comparison")}
	nilID,ok:=unparen(eq.Y).(*ast.Ident);if !ok||pkg.Info.Uses[nilID]!=types.Universe.Lookup("nil"){return fail("canonical nil")}
	ei,ef,ok:=field(eq.X,types.Universe.Lookup("error").Type());if !ok||ei==bi{return fail("direct error field")}
	content:=captured[file]
	tf:=fs.File(file.Pos())
	lang:=pkg.Info.FileVersions[file]
	if tf==nil||len(content)!=tf.Size()||lang==""||fs.File(decl.Pos())!=tf||fs.File(decl.End())!=tf{return fail("captured selected source")}
	lo,hi:=tf.Offset(decl.Pos()),tf.Offset(decl.End())
	bl,bh:=tf.Offset(decl.Body.Pos()),tf.Offset(decl.Body.End())
	if lo<0||hi>len(content)||lo>=bl||bl>=bh||bh>hi{return fail("source spans")}
	id:="go.method/v1:"+ownerID+"."+origin.Name()
	shape,err:=typedIROwnedLifecycleInterfaceMethodShape(origin);if err!=nil{return nil,err}
	abi:=func(mode string,results []any)(string,error){
		raw,err:=json.Marshal([]any{"go2rust.owned-resource-lifecycle-abi/v2",ownerID,id,mode,[]any{},results});if err!=nil{return "",err}
		return typedIRManualDigest(raw),nil
	}
	generated,err:=abi("generated_method",[]any{[]any{"ordinary_generated_checked_signature",shape}});if err!=nil{return nil,err}
	retained,err:=abi("observe_scalar",[]any{[]any{"value","bool"}});if err!=nil{return nil,err}
	snap,err:=json.Marshal([]any{"go2rust.owned-bool-observer-snapshot/v1",ownerID,id,[]any{bi,bf.Name(),"bool"},[]any{ei,ef.Name(),"error_interface_is_nil"}});if err!=nil{return nil,err}
	out:=fmt.Sprintf(`pub(crate) fn %s(receiver: &%s) -> Outcome<bool, RootRole> {
    match checked_derived_read(receiver,
        ReceiverErrorPolicy { nil: None, retired: None },
        ReceiverErrorPolicy { nil: None, retired: None },
        |parent, state| %s(parent, state)) {
        Outcome::Success(observer_snapshot) => Outcome::Success((observer_snapshot.0 && observer_snapshot.1)),
        Outcome::SourceError(_) => Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unselected source error role")),
        Outcome::Unsupported(fault) => Outcome::Unsupported(fault),
    }
}
`,wrapper,child,snapshot)
	return &typedIROwnedBoolObserverCandidate{
		Wrapper:wrapper,Child:child,Snapshot:snapshot,Declaration:id,FileSHA256:typedIRManualDigest(content),DeclarationSHA256:typedIRManualDigest(content[lo:hi]),BodySHA256:typedIRManualDigest(content[bl:bh]),GoVersion:lang,
		GeneratedABI:generated,RetainedABI:retained,SnapshotABI:typedIRManualDigest(snap),
		BoolOrdinal:bi,ErrorOrdinal:ei,BoolField:bf.Name(),ErrorField:ef.Name(),Rust:out,NeedsIndependentLiveOwnerSnapshot:true,
	},nil
}
