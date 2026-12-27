package compiler

// Candidate-only owned byte-copy observer. It authenticates the exact checked
// source expression; it does not activate the original owner, borrow, append,
// or unsafe-view path. The separately admitted live-owner snapshot must
// distinguish nil from non-nil empty and sample the proved field on that owner.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIROwnedByteCopyCandidate struct {
    Declaration, ViewDeclaration string
    FileSHA256, DeclarationSHA256, BodySHA256 string
    ViewFileSHA256, ViewDeclarationSHA256, ViewBodySHA256 string
    GoVersion, ViewGoVersion string
    GeneratedABI, SnapshotABI, ByteGrowthProfile string
    ViewField string
    ViewOrdinal int
    Rust string
    NeedsIndependentLiveOwnerSnapshot, NeedsQualifiedByteGrowth bool
    LowerSourceABI string `json:",omitempty"`
    LowerStateAccess string `json:",omitempty"`
    LowerDescriptorSHA256 string `json:",omitempty"`
    NeedsIndependentLowerEffectAdmission bool `json:",omitempty"`
}

func typedIROwnedByteCopyCandidateFor(pkg *Package, fs *token.FileSet, captured map[*ast.File][]byte, origin *types.Func, wrapper, child, snapshot string)(*typedIROwnedByteCopyCandidate,error){
    return typedIROwnedByteCopyCandidateForLower(pkg,fs,captured,origin,wrapper,child,snapshot,nil)
}

// Shared original checked upper copy grammar for read-only direct fields
// and separately authenticated mutable view lowerings. No lower effect is
// inferred from the copy method or its name.
func typedIROwnedByteCopyCandidateForLower(pkg *Package, fs *token.FileSet, captured map[*ast.File][]byte, origin *types.Func, wrapper, child, snapshot string, lower *typedIROwnedByteCopyMutableLower)(*typedIROwnedByteCopyCandidate,error){
    fail:=func(detail string)(*typedIROwnedByteCopyCandidate,error){return nil,fmt.Errorf("unsupported checked owned byte-copy observer: %s",detail)}
    if pkg==nil||pkg.State!=2||pkg.Type==nil||!pkg.Type.Complete()||pkg.Info==nil||fs==nil||origin==nil||origin.Origin()!=origin||origin.Pkg()!=pkg.Type{return fail("checked package or method")}
    if !typedIROwnedLifecycleWrapperRole(wrapper)||!typedIROwnedLifecycleRustIdent(child)||!typedIROwnedLifecycleRustPath(snapshot){return fail("candidate Rust ABI names")}
    byteSlice:=types.NewSlice(types.Typ[types.Uint8])
    sig,ok:=origin.Type().(*types.Signature)
    if !ok||sig.Recv()==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||sig.Params().Len()!=1||sig.Results().Len()!=1||!types.Identical(sig.Params().At(0).Type(),byteSlice)||!types.Identical(sig.Results().At(0).Type(),byteSlice){return fail("byte-copy signature")}
    ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer);if !ok{return fail("pointer receiver")}
    owner,ok:=types.Unalias(ptr.Elem()).(*types.Named);if !ok||owner.Obj().Pkg()!=pkg.Type{return fail("nominal owner")}
    ownerID,ok:=typedIROwnedLifecycleNominal(owner);if !ok{return fail("owner identity")}
    record,ok:=owner.Underlying().(*types.Struct);if !ok{return fail("record owner")}
    method:=types.NewMethodSet(ptr).Lookup(pkg.Type,origin.Name())
    if method==nil||method.Obj()!=origin||len(method.Index())!=1||!types.Identical(method.Recv(),ptr){return fail("direct method")}
    declFor:=func(fn *types.Func)(*ast.File,*ast.FuncDecl,bool){
        var file *ast.File;var decl *ast.FuncDecl
        for _,f:=range pkg.Files{if f==nil{return nil,nil,false};for _,node:=range f.Decls{
            d,ok:=node.(*ast.FuncDecl);if !ok||d.Name==nil||pkg.Info.Defs[d.Name]!=fn{continue}
            if decl!=nil{return nil,nil,false};file,decl=f,d
        }}
        return file,decl,decl!=nil&&decl.Body!=nil&&decl.Recv!=nil&&len(decl.Recv.List)==1&&len(decl.Recv.List[0].Names)==1
    }
    unparen:=func(e ast.Expr)ast.Expr{for{p,ok:=e.(*ast.ParenExpr);if !ok{return e};e=p.X}}
    use:=func(e ast.Expr,o types.Object)bool{id,ok:=unparen(e).(*ast.Ident);return ok&&pkg.Info.Uses[id]==o}
    exprType:=func(e ast.Expr,t types.Type)bool{return e!=nil&&pkg.Info.TypeOf(e)!=nil&&types.Identical(pkg.Info.TypeOf(e),t)}
    nilReturn:=func(s ast.Stmt, match func(ast.Expr)bool)bool{
        i,ok:=s.(*ast.IfStmt);if !ok||i.Init!=nil||i.Else!=nil||i.Body==nil||len(i.Body.List)!=1{return false}
        cmp,ok:=unparen(i.Cond).(*ast.BinaryExpr);if !ok||cmp.Op!=token.EQL||!(exprType(cmp,types.Typ[types.Bool])||exprType(cmp,types.Typ[types.UntypedBool]))||!match(cmp.X)||!use(cmp.Y,types.Universe.Lookup("nil")){return false}
        r,ok:=i.Body.List[0].(*ast.ReturnStmt);return ok&&len(r.Results)==1&&use(r.Results[0],types.Universe.Lookup("nil"))
    }
    file,decl,ok:=declFor(origin)
    if !ok||pkg.Info.Defs[decl.Recv.List[0].Names[0]]!=sig.Recv()||len(decl.Body.List)!=3||decl.Type.Params==nil||len(decl.Type.Params.List)!=1||len(decl.Type.Params.List[0].Names)!=1||pkg.Info.Defs[decl.Type.Params.List[0].Names[0]]!=sig.Params().At(0){return fail("checked receiver and formal/body")}
    assign,ok:=decl.Body.List[0].(*ast.AssignStmt);if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail("single snapshot sample")}
    local,ok:=assign.Lhs[0].(*ast.Ident);if !ok{return fail("sample local")}
    v,ok:=pkg.Info.Defs[local].(*types.Var);if !ok||!types.Identical(v.Type(),byteSlice){return fail("sample object")}
    call,ok:=unparen(assign.Rhs[0]).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=0||!exprType(call,byteSlice){return fail("direct snapshot call")}
    target,ok:=unparen(call.Fun).(*ast.SelectorExpr);if !ok||!use(target.X,sig.Recv()){return fail("snapshot receiver sample")}
    sel:=pkg.Info.Selections[target];if sel==nil||sel.Kind()!=types.MethodVal||len(sel.Index())!=1||!types.Identical(sel.Recv(),ptr){return fail("snapshot direct method")}
    view,ok:=sel.Obj().(*types.Func);if !ok||view==origin||view.Origin()!=view||view.Pkg()!=pkg.Type||pkg.Info.Uses[target.Sel]!=view{return fail("snapshot original method")}
    vs,ok:=view.Type().(*types.Signature);if !ok||vs.Recv()==nil||!types.Identical(vs.Recv().Type(),ptr)||vs.Variadic()||typedIRParamLen(vs.TypeParams())!=0||typedIRParamLen(vs.RecvTypeParams())!=0||vs.Params().Len()!=0||vs.Results().Len()!=1||!types.Identical(vs.Results().At(0).Type(),byteSlice){return fail("snapshot method signature")}
    if !nilReturn(decl.Body.List[1],func(e ast.Expr)bool{return use(e,v)&&exprType(e,byteSlice)}){return fail("snapshot nil return")}
    ret,ok:=decl.Body.List[2].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return fail("copy return")}
    appendCall,ok:=unparen(ret.Results[0]).(*ast.CallExpr)
    if !ok||!appendCall.Ellipsis.IsValid()||len(appendCall.Args)!=2||!use(appendCall.Fun,types.Universe.Lookup("append"))||!exprType(appendCall,byteSlice)||!use(appendCall.Args[1],v){return fail("canonical spread append")}
    slice,ok:=unparen(appendCall.Args[0]).(*ast.SliceExpr)
    if !ok||slice.Slice3||slice.Low!=nil||slice.High==nil||slice.Max!=nil||!use(slice.X,sig.Params().At(0))||!exprType(slice,byteSlice){return fail("destination slice reset")}
    literal,ok:=unparen(slice.High).(*ast.BasicLit);if !ok||literal.Kind!=token.INT{return fail("destination literal zero bound")}
    hi:=pkg.Info.Types[literal].Value
    if hi==nil||hi.Kind()!=constant.Int{return fail("destination zero bound")}
    n,exact:=constant.Int64Val(hi);if !exact||n!=0{return fail("destination zero bound")}
    vf,vd,ok:=declFor(view);if !ok||pkg.Info.Defs[vd.Recv.List[0].Names[0]]!=vs.Recv(){return fail("checked snapshot declaration")}
    ord,fieldName:=-1,""
    runtime:="checked_derived_read"
    if lower==nil {
        if len(vd.Body.List)!=2{return fail("checked snapshot declaration")}
        field:=func(e ast.Expr)(int,*types.Var,bool){
            f,ok:=unparen(e).(*ast.SelectorExpr);if !ok||!use(f.X,vs.Recv())||!exprType(f,byteSlice){return 0,nil,false}
            s:=pkg.Info.Selections[f];if s==nil||s.Kind()!=types.FieldVal||len(s.Index())!=1||!types.Identical(s.Recv(),ptr){return 0,nil,false}
            i:=s.Index()[0];if i<0||i>=record.NumFields(){return 0,nil,false};o:=record.Field(i)
            return i,o,s.Obj()==o&&pkg.Info.Uses[f.Sel]==o&&types.Identical(o.Type(),byteSlice)
        }
        vr,ok:=vd.Body.List[1].(*ast.ReturnStmt);if !ok||len(vr.Results)!=1{return fail("snapshot direct field return")}
        i,fo,ok:=field(vr.Results[0]);if !ok{return fail("snapshot direct field")}
        ord,fieldName=i,fo.Name()
        if !nilReturn(vd.Body.List[0],func(e ast.Expr)bool{i,o,ok:=field(e);return ok&&i==ord&&o==fo}){return fail("snapshot field nil guard")}
    }else{
        if lower.pkg!=pkg||lower.origin!=origin||lower.view!=view||lower.snapshot!=snapshot||
            lower.descriptor.StateAccess!="parent_read_child_write"||lower.descriptor.Hand!=lower.viewRow.Hand{
            return fail("exact independently authenticated mutable lower receipt")
        }
        runtime="checked_derived_write"
    }
    digest:=func(f *ast.File,d *ast.FuncDecl)(string,string,string,string,bool){
        content:=captured[f];tf:=fs.File(f.Pos());lang:=pkg.Info.FileVersions[f]
        if tf==nil||len(content)!=tf.Size()||lang==""||fs.File(d.Pos())!=tf||fs.File(d.End())!=tf{return "","","","",false}
        lo,hi:=tf.Offset(d.Pos()),tf.Offset(d.End());bl,bh:=tf.Offset(d.Body.Pos()),tf.Offset(d.Body.End())
        if lo<0||hi>len(content)||lo>=bl||bl>=bh||bh>hi{return "","","","",false}
        return typedIRManualDigest(content),typedIRManualDigest(content[lo:hi]),typedIRManualDigest(content[bl:bh]),lang,true
    }
    f,d,b,lang,ok:=digest(file,decl);if !ok{return fail("captured copy source")}
    vfs,vds,vbs,vlang,ok:=digest(vf,vd);if !ok{return fail("captured snapshot source")}
    id:="go.method/v1:"+ownerID+"."+origin.Name();viewID:="go.method/v1:"+ownerID+"."+view.Name()
    const growthProfile="independent-go1.26.3-linux-amd64-v1-stock-byte-heap-classes"
    generated,err:=json.Marshal([]any{"go2rust.owned-byte-copy-observer/v1",ownerID,id,[]any{"[]uint8"},[]any{"[]uint8"},"nil-or-sufficient-capacity",growthProfile});if err!=nil{return nil,err}
    snapshotShape:=[]any{"go2rust.owned-byte-copy-snapshot/v1",ownerID,viewID,[]any{ord,fieldName,"optional-checked-readonly-byte-view"}}
    if lower!=nil{
        if lower.copyRow.ID!=id||lower.viewRow.ID!=viewID||lower.copyRow.GoSHA256!=f||lower.copyRow.DeclarationSHA256!=d||lower.copyRow.BodySHA256!=b||
            lower.viewRow.GoSHA256!=vfs||lower.viewRow.DeclarationSHA256!=vds||lower.viewRow.BodySHA256!=vbs{return fail("actual source byte-copy and mutable lower source custody")}
        snapshotShape=[]any{"go2rust.owned-byte-copy-mutable-snapshot/v1",ownerID,viewID,lower.viewRow.ABISHA256,lower.descriptor.StateAccess,lower.descriptorSHA256,"optional-checked-readonly-byte-view"}
    }
    snap,err:=json.Marshal(snapshotShape);if err!=nil{return nil,err}
    out:=fmt.Sprintf(`pub(crate) fn %s(receiver: &%s, dst: Slice<u8>, classes: &[usize]) -> Outcome<Slice<u8>, RootRole> {
    let sampled: Outcome<Option<Vec<u8>>, RootRole> = %s(receiver,
        ReceiverErrorPolicy { nil: None, retired: None },
        ReceiverErrorPolicy { nil: None, retired: None },
        |parent, state| match %s(parent, state) {
            Outcome::Success(None) => Outcome::Success(None),
            Outcome::Success(Some(view)) => {
                let extent = view.len();
                if extent > 32760 { return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unselected byte-copy extent")); }
                let mut values = Vec::new();
                for i in 0..extent {
                    match view.get(i) {
                        Some(value) => values.push(value),
                        None => return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unproved view extent")),
                    }
                }
                Outcome::Success(Some(values))
            }
            Outcome::SourceError(_) => Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unselected source error role")),
            Outcome::Unsupported(fault) => Outcome::Unsupported(fault),
        });
    match sampled {
        Outcome::Success(None) => Outcome::Success(Slice::default()),
        Outcome::Success(Some(values)) => {
            if !dst.is_nil() && values.len() > dst.cap() as usize {
                return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unselected nonnil destination growth"));
            }
            Outcome::Success(dst.view(None, Some(0), None).append_values(values, |old, new_len|
                crate::go_memory::qualified_heap_capacity(old, new_len, 1, false, classes)))
        }
        Outcome::SourceError(_) => Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unselected source error role")),
        Outcome::Unsupported(fault) => Outcome::Unsupported(fault),
    }
}
`,wrapper,child,runtime,snapshot)
    result:=&typedIROwnedByteCopyCandidate{Declaration:id,ViewDeclaration:viewID,FileSHA256:f,DeclarationSHA256:d,BodySHA256:b,ViewFileSHA256:vfs,ViewDeclarationSHA256:vds,ViewBodySHA256:vbs,GoVersion:lang,ViewGoVersion:vlang,GeneratedABI:typedIRManualDigest(generated),SnapshotABI:typedIRManualDigest(snap),ByteGrowthProfile:growthProfile,ViewField:fieldName,ViewOrdinal:ord,Rust:out,NeedsIndependentLiveOwnerSnapshot:true,NeedsQualifiedByteGrowth:true}
    if lower!=nil{
        result.LowerSourceABI=lower.viewRow.ABISHA256
        result.LowerStateAccess=lower.descriptor.StateAccess
        result.LowerDescriptorSHA256=lower.descriptorSHA256
        result.NeedsIndependentLowerEffectAdmission=true
    }
    return result,nil
}
