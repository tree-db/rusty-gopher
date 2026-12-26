package compiler

// Explicit source roles for the original nil-only lower append path.
// Source object identities and pinned physical declarations are supplied
// by the projected overlay; none is inferred from a TreeDB package name.
// The proof is capacity/source-only. It does not replace the original
// reader implementation or authorize nonnil destination/unknown errors.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "io"
    "reflect"
    "sort"
)

type typedIRArchivedNilAppendConstSpec struct{
    Package string `json:"package"`
    Name string `json:"name"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclarationSHA256 string `json:"declaration_sha256"`
}
type typedIRArchivedNilAppendCapacitySpec struct{
    Lookup typedIRArchivedProjectedDeclarationSpec `json:"lookup"`
    PointerAppend typedIRArchivedProjectedDeclarationSpec `json:"pointer_append"`
    StoreAppend typedIRArchivedProjectedDeclarationSpec `json:"store_append"`
    StatsInline typedIRArchivedProjectedDeclarationSpec `json:"stats_inline"`
    StatsPointer typedIRArchivedProjectedDeclarationSpec `json:"stats_pointer"`
    Store typedIRArchivedProjectedNominalSpec `json:"store"`
    StatsGuard typedIRArchivedNilAppendConstSpec `json:"stats_guard"`
    DisabledStats typedIRArchivedNilAppendConstSpec `json:"disabled_stats"`
    OwnerStoreField string `json:"owner_store_field"`
    AppenderField string `json:"appender_field"`
    KeyAppenderField string `json:"key_appender_field"`
    KeyReaderField string `json:"key_reader_field"`
    PointerFlag int `json:"pointer_flag"`
    TombstoneFlag int `json:"tombstone_flag"`
}

func typedIRArchivedNilAppendCapacitySpecDecode(raw []byte)(*typedIRArchivedNilAppendCapacitySpec,error){
    fail:=func()(*typedIRArchivedNilAppendCapacitySpec,error){return nil,fmt.Errorf("invalid explicit original nil-append capacity source descriptor")}
    d:=json.NewDecoder(bytes.NewReader(raw));if e:=typedIRManualJSONValue(d);e!=nil{return nil,e};if _,e:=d.Token();e!=io.EOF{return fail()}
    top,e:=typedIRDependencyCapsuleKeys(raw,"lookup","pointer_append","store_append","stats_inline","stats_pointer","store",
        "stats_guard","disabled_stats","owner_store_field","appender_field","key_appender_field","key_reader_field","pointer_flag","tombstone_flag")
    if e!=nil{return nil,e}
    for _,name:=range []string{"lookup","pointer_append","store_append","stats_inline","stats_pointer"}{
        if _,e=typedIRDependencyCapsuleKeys(top[name],"id","package","function","go_file","go_sha256","declaration_sha256","body_sha256");e!=nil{return nil,e}
    }
    if _,e=typedIRDependencyCapsuleKeys(top["store"],"package","type","go_file","go_sha256","type_sha256");e!=nil{return nil,e}
    for _,name:=range []string{"stats_guard","disabled_stats"}{
        if _,e=typedIRDependencyCapsuleKeys(top[name],"package","name","go_file","go_sha256","declaration_sha256");e!=nil{return nil,e}
    }
    var s typedIRArchivedNilAppendCapacitySpec
    d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if e=d.Decode(&s);e!=nil{return nil,e}
    ident:=func(v string)bool{return token.IsIdentifier(v)&&v!="_"}
    ids:=map[string]bool{}
    for _,x:=range []typedIRArchivedProjectedDeclarationSpec{s.Lookup,s.PointerAppend,s.StoreAppend,s.StatsInline,s.StatsPointer}{
        if x.ID==""||ids[x.ID]||!typedIRExternalPackagePath(x.Package)||!ident(x.Function)||!typedIRManualRelative(x.GoFile,".go")||
            !typedIRManualCanonicalDigest(x.GoSHA256)||!typedIRManualCanonicalDigest(x.DeclarationSHA256)||!typedIRManualCanonicalDigest(x.BodySHA256){return fail()}
        ids[x.ID]=true
    }
    x:=s.Store
    if !typedIRExternalPackagePath(x.Package)||!ident(x.Type)||!typedIRManualRelative(x.GoFile,".go")||
        !typedIRManualCanonicalDigest(x.GoSHA256)||!typedIRManualCanonicalDigest(x.TypeSHA256){return fail()}
    for _,x:=range []typedIRArchivedNilAppendConstSpec{s.StatsGuard,s.DisabledStats}{
        if !typedIRExternalPackagePath(x.Package)||!ident(x.Name)||!typedIRManualRelative(x.GoFile,".go")||
            !typedIRManualCanonicalDigest(x.GoSHA256)||!typedIRManualCanonicalDigest(x.DeclarationSHA256){return fail()}
    }
    fields:=map[string]bool{}
    for _,name:=range []string{s.OwnerStoreField,s.AppenderField,s.KeyAppenderField,s.KeyReaderField}{
        if !ident(name)||fields[name]{return fail()}
        fields[name]=true
    }
    single:=func(n int)bool{return n>0&&n<=255&&n&(n-1)==0}
    if !single(s.PointerFlag)||!single(s.TombstoneFlag)||s.PointerFlag&s.TombstoneFlag!=0{return fail()}
    return &s,nil
}

type typedIRArchivedNilAppendLowerCapacitySource struct{
    Status string
    Capacity *typedIRArchivedNilByteSpreadCapacity
    Lower,Lookup,PointerAppend,StoreAppend typedIRDiagnosticDeclaration
    StatsInline,StatsPointer typedIRDiagnosticDeclaration
    Store typedIRArchivedProjectedNominalSpec
    StatsGuard,DisabledStats typedIRArchivedNilAppendConstSpec
    OtherSourceMutators []string
    SourceAuthority bool
    source *IRProgram
    child *typedIRArchivedNilAppendGetSource
    owner *typedIRArchivedGuardedOwnerProjectionSource
    nonnil *typedIRArchivedProjectedOwnerNonNilSource
    spec *typedIRArchivedNilAppendCapacitySpec
    mutatorOrigins map[*types.Func]string
}

func typedIRArchivedNilAppendExactDecl(source *IRProgram,spec typedIRArchivedProjectedDeclarationSpec,receiver *types.Named)(*Package,*typedIRDiagnosticDeclaration,error){
    fail:=func()(*Package,*typedIRDiagnosticDeclaration,error){return nil,nil,fmt.Errorf("different exact checked nil-append source declaration %s",spec.ID)}
    if source==nil||source.Compiler==nil{return fail()}
    pkg:=source.Compiler.pkgs[spec.Package]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Type.Path()!=spec.Package{return fail()}
    var fn *types.Func
    if receiver==nil{fn,_=pkg.Type.Scope().Lookup(spec.Function).(*types.Func)}else{
        if receiver.Obj().Pkg()!=pkg.Type{return fail()}
        sel:=types.NewMethodSet(types.NewPointer(receiver)).Lookup(pkg.Type,spec.Function)
        if sel==nil||len(sel.Index())!=1{return fail()}
        fn,_=sel.Obj().(*types.Func)
    }
    if fn==nil||fn.Origin()!=fn||fn.Pkg()!=pkg.Type{return fail()}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        (receiver==nil)!=(sig.Recv()==nil)||receiver!=nil&&!types.Identical(sig.Recv().Type(),types.NewPointer(receiver)){return fail()}
    owner,file,d,e:=typedIROwnedLifecycleSource(source,fn)
    if e!=nil{return nil,nil,e}
    if owner!=pkg||d.Body==nil{return fail()}
    row,e:=typedIRDiagnosticDeclarationFor(source,file,d)
    if e!=nil{return nil,nil,e}
    if row.ID!=spec.ID||row.Package!=spec.Package||row.Function!=spec.Function||row.GoFile!=spec.GoFile||row.GoSHA256!=spec.GoSHA256||
        row.DeclarationSHA256!=spec.DeclarationSHA256||row.BodySHA256!=spec.BodySHA256||row.origin!=fn{return fail()}
    return pkg,&row,nil
}

func typedIRArchivedNilAppendExactConst(source *IRProgram,spec typedIRArchivedNilAppendConstSpec)(*types.Const,*ast.ValueSpec,*Package,error){
    fail:=func()(*types.Const,*ast.ValueSpec,*Package,error){return nil,nil,nil,fmt.Errorf("different exact checked disabled stats source constant")}
    if source==nil||source.Compiler==nil{return fail()}
    pkg:=source.Compiler.pkgs[spec.Package]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil{return fail()}
    c,ok:=pkg.Type.Scope().Lookup(spec.Name).(*types.Const)
    if !ok||c.Pkg()!=pkg.Type||c.Val()==nil||c.Val().Kind()!=constant.Bool||constant.BoolVal(c.Val()){return fail()}
    var found *ast.ValueSpec
    for _,file:=range pkg.Files{
        fid:=source.fileIDs[file];if fid==0||int(fid)>=len(source.Files){return fail()}
        for _,node:=range file.Decls{
            gen,ok:=node.(*ast.GenDecl);if !ok||gen.Tok!=token.CONST{continue}
            for _,raw:=range gen.Specs{
                v,ok:=raw.(*ast.ValueSpec);if !ok{continue}
                for _,name:=range v.Names{if pkg.Info.Defs[name]==c{
                    if found!=nil||len(v.Names)!=1||len(v.Values)!=1{return fail()}
                    span:=source.Span(fid,v);physical:=source.Files[fid]
                    if physical.Path!=spec.GoFile||typedIRManualDigest(physical.Source)!=spec.GoSHA256||
                        span.Start<0||span.End<=span.Start||span.End>len(physical.Source)||typedIRManualDigest(physical.Source[span.Start:span.End])!=spec.DeclarationSHA256{return fail()}
                    found=v
                }}
            }
        }
    }
    if found==nil{return fail()}
    return c,found,pkg,nil
}


type typedIRArchivedNilAppendSourceCheck struct{ info *types.Info }
func(s typedIRArchivedNilAppendSourceCheck)local(x ast.Expr,v *types.Var)bool{return v!=nil&&typedIROwnedLifecycleLocal(s.info,x,v)}
func(s typedIRArchivedNilAppendSourceCheck)nilExpr(x ast.Expr)bool{return typedIROwnedLifecycleNil(s.info,x)}
func(s typedIRArchivedNilAppendSourceCheck)def(x ast.Expr)*types.Var{
    id,ok:=x.(*ast.Ident);if !ok||id.Name=="_"{return nil}
    v,_:=s.info.Defs[id].(*types.Var);return v
}
func(s typedIRArchivedNilAppendSourceCheck)use(x ast.Expr)types.Object{
    switch id:=ast.Unparen(x).(type){case *ast.Ident:return s.info.Uses[id];case *ast.SelectorExpr:return s.info.Uses[id.Sel]}
    return nil
}
func(s typedIRArchivedNilAppendSourceCheck)integer(x ast.Expr,n int)bool{
    v:=s.info.Types[ast.Unparen(x)].Value
    if v==nil||v.Kind()!=constant.Int{return false}
    actual,ok:=constant.Int64Val(v);return ok&&actual==int64(n)
}
func(s typedIRArchivedNilAppendSourceCheck)boolean(x ast.Expr,b bool)bool{
    v:=s.info.Types[ast.Unparen(x)].Value
    return v!=nil&&v.Kind()==constant.Bool&&constant.BoolVal(v)==b
}
func(s typedIRArchivedNilAppendSourceCheck)builtin(x ast.Expr,name string,n int,spread bool)*ast.CallExpr{
    call,ok:=ast.Unparen(x).(*ast.CallExpr)
    if !ok||len(call.Args)!=n||call.Ellipsis.IsValid()!=spread||s.use(call.Fun)!=types.Universe.Lookup(name){return nil}
    return call
}
func(s typedIRArchivedNilAppendSourceCheck)method(x ast.Expr,recv *types.Var,fn *types.Func,n int)*ast.CallExpr{
    call,ok:=ast.Unparen(x).(*ast.CallExpr)
    if !ok||len(call.Args)!=n||call.Ellipsis.IsValid(){return nil}
    sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok||!s.local(sel.X,recv){return nil}
    selected:=s.info.Selections[sel]
    if selected==nil||selected.Kind()!=types.MethodVal||selected.Obj()!=fn||len(selected.Index())!=1{return nil}
    return call
}
func(s typedIRArchivedNilAppendSourceCheck)direct(x ast.Expr,fn *types.Func,n int)*ast.CallExpr{
    call,ok:=ast.Unparen(x).(*ast.CallExpr)
    if !ok||len(call.Args)!=n||call.Ellipsis.IsValid()||s.use(call.Fun)!=fn{return nil}
    return call
}
func(s typedIRArchivedNilAppendSourceCheck)field(x ast.Expr,recv,field *types.Var)bool{
    sel,ok:=ast.Unparen(x).(*ast.SelectorExpr)
    if !ok||!s.local(sel.X,recv)||s.info.Uses[sel.Sel]!=field{return false}
    selection:=s.info.Selections[sel]
    return selection!=nil&&selection.Kind()==types.FieldVal&&selection.Obj()==field&&len(selection.Index())==1
}
func(s typedIRArchivedNilAppendSourceCheck)ifOnly(stmt ast.Stmt,n int)(*ast.IfStmt,*ast.BinaryExpr){
    q,ok:=stmt.(*ast.IfStmt)
    if !ok||q.Init!=nil||q.Else!=nil||q.Body==nil||len(q.Body.List)!=n{return nil,nil}
    cond,_:=ast.Unparen(q.Cond).(*ast.BinaryExpr)
    return q,cond
}
func(s typedIRArchivedNilAppendSourceCheck)ret(stmt ast.Stmt,n int)*ast.ReturnStmt{
    r,ok:=stmt.(*ast.ReturnStmt);if !ok||len(r.Results)!=n{return nil}
    return r
}
func(s typedIRArchivedNilAppendSourceCheck)nilCompare(x *ast.BinaryExpr,v *types.Var,op token.Token)bool{
    return x!=nil&&x.Op==op&&s.local(x.X,v)&&s.nilExpr(x.Y)
}
func(s typedIRArchivedNilAppendSourceCheck)lenOf(x ast.Expr,v *types.Var)bool{
    call:=s.builtin(x,"len",1,false);return call!=nil&&s.local(call.Args[0],v)
}
func(s typedIRArchivedNilAppendSourceCheck)mask(x ast.Expr,v *types.Var,mask int,op token.Token)bool{
    outer,ok:=ast.Unparen(x).(*ast.BinaryExpr)
    if !ok||outer.Op!=op||!s.integer(outer.Y,0){return false}
    inner,ok:=ast.Unparen(outer.X).(*ast.BinaryExpr)
    return ok&&inner.Op==token.AND&&s.local(inner.X,v)&&s.integer(inner.Y,mask)
}
func(s typedIRArchivedNilAppendSourceCheck)stats(stmt ast.Stmt,fn *types.Func,predicate func(ast.Expr)bool)bool{
    es,ok:=stmt.(*ast.ExprStmt);if !ok{return false}
    call:=s.direct(es.X,fn,1)
    return call!=nil&&predicate(call.Args[0])
}
func(s typedIRArchivedNilAppendSourceCheck)spread(x ast.Expr,dst,val *types.Var)bool{
    call:=s.builtin(x,"append",2,true)
    return call!=nil&&s.local(call.Args[0],dst)&&s.local(call.Args[1],val)
}

// Original lower control shape, independently from the physical leaf and
// value reader replacement. Capacity paths are explicit: already appended
// direct, original dst on miss/empty, pointer delegate, or one nil spread.
func typedIRArchivedNilAppendCheckLowerShape(pkg *Package,decl *ast.FuncDecl,fn,lookup,pointer,stats *types.Func,missing *types.Var,spec *typedIRArchivedNilAppendCapacitySpec)error{
    fail:=func(detail string)error{return fmt.Errorf("unproved original nil-append lower control source: %s",detail)}
    if pkg==nil||pkg.Info==nil||decl==nil||decl.Body==nil||len(decl.Body.List)!=8||fn==nil||lookup==nil||pointer==nil||stats==nil||missing==nil{return fail("actual exact eight statement lower source")}
    sig:=fn.Type().(*types.Signature)
    if sig.Recv()==nil||sig.Params().Len()!=2{return fail("actual lower source signature")}
    key,dst:=sig.Params().At(0),sig.Params().At(1)
    s:=typedIRArchivedNilAppendSourceCheck{pkg.Info}
    body:=decl.Body.List
    a,ok:=body[0].(*ast.AssignStmt)
    if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=6||len(a.Rhs)!=1{return fail("actual six-result original leaf provider assignment")}
    val,ptr,flags,direct,errLocal:=s.def(a.Lhs[0]),s.def(a.Lhs[1]),s.def(a.Lhs[2]),s.def(a.Lhs[4]),s.def(a.Lhs[5])
    blank,bok:=a.Lhs[3].(*ast.Ident)
    lookupCall:=s.method(a.Rhs[0],sig.Recv(),lookup,3)
    if val==nil||ptr==nil||flags==nil||direct==nil||errLocal==nil||!bok||blank.Name!="_"||lookupCall==nil||
        !s.local(lookupCall.Args[0],key)||!s.local(lookupCall.Args[1],dst)||!s.boolean(lookupCall.Args[2],true){return fail("actual key/dst/append-mode true and paired checked source locals")}
    q,cond:=s.ifOnly(body[1],1)
    if q==nil||!s.nilCompare(cond,errLocal,token.NEQ){return fail("actual nonnil lower error guard")}
    r:=s.ret(q.Body.List[0],2)
    if r==nil||!s.local(r.Results[0],dst)||!s.local(r.Results[1],errLocal){return fail("actual lower error preserves original dst and error")}
    q,cond=s.ifOnly(body[2],2)
    if q==nil||!s.local(q.Cond,direct){return fail("actual direct appended result guard")}
    if !s.stats(q.Body.List[0],stats,func(x ast.Expr)bool{
        sub,ok:=ast.Unparen(x).(*ast.BinaryExpr);return ok&&sub.Op==token.SUB&&s.lenOf(sub.X,val)&&s.lenOf(sub.Y,dst)
    }){return fail("actual disabled direct append statistics argument")}
    r=s.ret(q.Body.List[1],2)
    if r==nil||!s.local(r.Results[0],val)||!s.nilExpr(r.Results[1]){return fail("actual directly appended slice return")}
    q,_=s.ifOnly(body[3],1)
    if q==nil||!s.mask(q.Cond,flags,spec.TombstoneFlag,token.NEQ){return fail("actual tombstone flag branch")}
    r=s.ret(q.Body.List[0],2)
    if r==nil||!s.local(r.Results[0],dst)||s.use(r.Results[1])!=missing{return fail("actual original missing singleton and unchanged dst")}
    q,_=s.ifOnly(body[4],1)
    if q==nil||!s.mask(q.Cond,flags,spec.PointerFlag,token.NEQ){return fail("actual pointer flag branch")}
    r=s.ret(q.Body.List[0],1)
    if r==nil{return fail("actual direct pointer append tuple return")}
    pc:=s.method(r.Results[0],sig.Recv(),pointer,3)
    if pc==nil||!s.local(pc.Args[0],key)||!s.local(pc.Args[1],ptr)||!s.local(pc.Args[2],dst){return fail("actual original pointer/key/dst tuple delegation")}
    q,cond=s.ifOnly(body[5],2)
    if q==nil||!s.nilCompare(cond,val,token.EQL)||!s.stats(q.Body.List[0],stats,func(x ast.Expr)bool{return s.integer(x,0)}){
        return fail("actual nil inline value guard and disabled statistics")
    }
    r=s.ret(q.Body.List[1],2)
    if r==nil||!s.local(r.Results[0],dst)||!s.nilExpr(r.Results[1]){return fail("actual nil inline preserves original dst")}
    if !s.stats(body[6],stats,func(x ast.Expr)bool{return s.lenOf(x,val)}){return fail("actual disabled inline statistics")}
    r=s.ret(body[7],2)
    if r==nil||!s.spread(r.Results[0],dst,val)||!s.nilExpr(r.Results[1]){return fail("actual final one-spread inline result")}
    return nil
}

func typedIRArchivedNilAppendCheckLookupShape(pkg *Package,decl *ast.FuncDecl,fn *types.Func,spec *typedIRArchivedNilAppendCapacitySpec)error{
    fail:=func(detail string)error{return fmt.Errorf("unproved original nil-append direct leaf result source: %s",detail)}
    sig:=fn.Type().(*types.Signature)
    if decl.Body==nil||sig.Params().Len()!=3||sig.Results().Len()!=6{return fail("actual leaf result signature")}
    dst,appendMode:=sig.Params().At(1),sig.Params().At(2)
    s:=typedIRArchivedNilAppendSourceCheck{pkg.Info}
    var file *ast.File
    for _,candidate:=range pkg.Files{
        if candidate==nil{return fail("actual checked source file")}
        for _,d:=range candidate.Decls{
            if d==decl{
                if file!=nil{return fail("duplicate actual original lookup declaration")}
                file=candidate
            }
        }
    }
    if file==nil{return fail("actual original lookup owning source file")}
    parents:=typedIRDiagnosticParents(file)
    if len(parents.ambiguous)!=0{return fail("ambiguous actual source parent relation")}
    var direct *ast.ReturnStmt
    invalid:=false
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if invalid{return false}
        switch x:=n.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.LabeledStmt:invalid=true;return false
        case *ast.BranchStmt:if x.Tok==token.GOTO{invalid=true;return false}
        case *ast.ReturnStmt:
            if len(x.Results)!=6{invalid=true;return false}
            if s.boolean(x.Results[4],true){if direct!=nil{invalid=true;return false};direct=x
            }else if !s.boolean(x.Results[4],false){invalid=true;return false}
        }
        return true
    })
    if invalid||direct==nil||!s.nilExpr(direct.Results[5]){return fail("unique actual explicit appended-direct true return, all others false")}
    block,ok:=parents.parent[direct].(*ast.BlockStmt)
    if !ok||len(block.List)<3||block.List[len(block.List)-1]!=direct{return fail("actual direct branch terminal return")}
    branch,ok:=parents.parent[block].(*ast.IfStmt)
    if !ok||branch.Init!=nil||branch.Else!=nil||branch.Body!=block{return fail("actual original leaf append branch")}
    cond,ok:=ast.Unparen(branch.Cond).(*ast.BinaryExpr)
    flagID,flagOK:=ast.Unparen(direct.Results[2]).(*ast.Ident)
    flags,_:=pkg.Info.Uses[flagID].(*types.Var)
    if !ok||!flagOK||flags==nil||cond.Op!=token.LAND||!s.local(cond.X,appendMode)||
        !s.mask(cond.Y,flags,spec.PointerFlag|spec.TombstoneFlag,token.EQL){return fail("actual append-mode true and neither pointer nor tombstone branch")}
    a,ok:=block.List[0].(*ast.AssignStmt)
    if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1||!s.local(a.Rhs[0],dst){return fail("actual direct result starts as original dst")}
    out:=s.def(a.Lhs[0])
    q,c:=s.ifOnly(block.List[1],1)
    if out==nil||q==nil||c==nil||c.Op!=token.NEQ||!s.nilExpr(c.Y){return fail("actual nonnil leaf value conditional spread")}
    valueID,ok:=ast.Unparen(c.X).(*ast.Ident)
    if !ok{return fail("actual checked leaf value local")}
    val,_:=pkg.Info.Uses[valueID].(*types.Var)
    store,ok:=q.Body.List[0].(*ast.AssignStmt)
    if val==nil||!ok||store.Tok!=token.ASSIGN||len(store.Lhs)!=1||len(store.Rhs)!=1||!s.local(store.Lhs[0],out)||
        !s.spread(store.Rhs[0],dst,val)||!s.local(direct.Results[0],out){return fail("actual single spread assignment and terminal direct result")}
    spread:=s.builtin(store.Rhs[0],"append",2,true)
    allowed:=map[*ast.Ident]bool{}
    for _,expr:=range []ast.Expr{a.Rhs[0],store.Lhs[0],spread.Args[0],direct.Results[0]}{
        id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return fail("actual direct dst/result uses")};allowed[id]=true
    }
    uses:=0
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        id,ok:=n.(*ast.Ident)
        if ok&&(pkg.Info.Uses[id]==dst||pkg.Info.Uses[id]==out){uses++;if !allowed[id]{invalid=true;return false}}
        return !invalid
    })
    if invalid||uses!=len(allowed){return fail("complete actual direct dst/result source use census")}
    return nil
}


func typedIRArchivedNilAppendCheckPointerShape(pkg *Package,decl *ast.FuncDecl,fn,storeAppend,stats *types.Func,
    appender,keyAppender,keyReader *types.Var,store *types.Named)error{
    fail:=func(detail string)error{return fmt.Errorf("unproved original nil pointer-append source path: %s",detail)}
    sig:=fn.Type().(*types.Signature)
    if decl.Body==nil||len(decl.Body.List)<3||sig.Params().Len()!=3{return fail("actual pointer append source signature")}
    ptr,dst:=sig.Params().At(1),sig.Params().At(2)
    s:=typedIRArchivedNilAppendSourceCheck{pkg.Info}
    checkFieldGuard:=func(stmt ast.Stmt,field *types.Var)*ast.IfStmt{
        q,ok:=stmt.(*ast.IfStmt);if !ok||q.Init!=nil||q.Else!=nil||q.Body==nil{return nil}
        c,ok:=ast.Unparen(q.Cond).(*ast.BinaryExpr)
        if !ok||c.Op!=token.NEQ||!s.field(c.X,sig.Recv(),field)||!s.nilExpr(c.Y){return nil}
        return q
    }
    if checkFieldGuard(decl.Body.List[0],keyAppender)==nil||checkFieldGuard(decl.Body.List[1],keyReader)==nil{return fail("actual earlier key-aware interface guards")}
    q:=checkFieldGuard(decl.Body.List[2],appender)
    if q==nil||len(q.Body.List)<4{return fail("actual ordinary appender nonnil branch")}
    body:=q.Body.List
    a,ok:=body[0].(*ast.AssignStmt)
    if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1||!s.lenOf(a.Rhs[0],dst){return fail("actual old destination length definition")}
    oldLen:=s.def(a.Lhs[0])
    a,ok=body[1].(*ast.AssignStmt)
    if oldLen==nil||!ok||a.Tok!=token.DEFINE||len(a.Lhs)!=2||len(a.Rhs)!=1{return fail("actual paired ordinary appender result")}
    tail,errLocal:=s.def(a.Lhs[0]),s.def(a.Lhs[1])
    call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
    if tail==nil||errLocal==nil||!ok||call.Ellipsis.IsValid()||len(call.Args)!=2||!s.local(call.Args[0],ptr){return fail("actual ordinary appender pointer argument")}
    sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok||!s.field(sel.X,sig.Recv(),appender){return fail("actual checked appender field receiver")}
    selected:=pkg.Info.Selections[sel]
    if selected==nil||selected.Kind()!=types.MethodVal||len(selected.Index())!=1{return fail("actual checked ordinary appender method selection")}
    ifaceMethod,ok:=selected.Obj().(*types.Func)
    iface,io:=types.Unalias(appender.Type()).Underlying().(*types.Interface)
    storePtr:=types.NewPointer(store)
    if !ok||!io||!types.Implements(storePtr,iface)||ifaceMethod.Name()!=storeAppend.Name(){return fail("actual selected concrete ordinary appender method set")}
    concrete:=types.NewMethodSet(storePtr).Lookup(ifaceMethod.Pkg(),ifaceMethod.Name())
    if concrete==nil||concrete.Obj()!=storeAppend||len(concrete.Index())!=1{return fail("actual ordinary concrete source append method")}
    view,ok:=ast.Unparen(call.Args[1]).(*ast.SliceExpr)
    if !ok||view.Slice3||view.Max!=nil||view.Low==nil||view.High==nil||!s.local(view.X,dst)||
        !s.local(view.Low,oldLen)||!s.local(view.High,oldLen){return fail("actual original dst[oldLen:oldLen] header, nil when original dst nil")}
    errorGuard,ec:=s.ifOnly(body[2],1)
    if errorGuard==nil||!s.nilCompare(ec,errLocal,token.NEQ){return fail("actual ordinary appender error guard")}
    r:=s.ret(errorGuard.Body.List[0],2)
    if r==nil||!s.local(r.Results[0],dst)||!s.local(r.Results[1],errLocal){return fail("actual original dst and returned error")}
    zeroGuard,zc:=s.ifOnly(body[3],2)
    if zeroGuard==nil||zc==nil||zc.Op!=token.EQL||!s.local(zc.X,oldLen)||!s.integer(zc.Y,0)||
        !s.stats(zeroGuard.Body.List[0],stats,func(x ast.Expr)bool{return s.lenOf(x,tail)}){
        return fail("actual original zero old-length branch before any nonnil-dst logic")
    }
    r=s.ret(zeroGuard.Body.List[1],2)
    if r==nil||!s.local(r.Results[0],tail)||!s.nilExpr(r.Results[1]){return fail("actual original zero-length returns ordinary appender slice header directly")}
    return nil
}

func typedIRArchivedNilAppendCheckStoreAppend(pkg *Package,decl *ast.FuncDecl,fn *types.Func)error{
    fail:=func(detail string)error{return fmt.Errorf("unproved actual selected value reader direct byte spread source: %s",detail)}
    sig:=fn.Type().(*types.Signature)
    if decl.Body==nil||len(decl.Body.List)!=3||sig.Params().Len()!=2||sig.Recv()==nil{return fail("actual selected three-statement append source")}
    ptr,dst:=sig.Params().At(0),sig.Params().At(1)
    s:=typedIRArchivedNilAppendSourceCheck{pkg.Info}
    a,ok:=decl.Body.List[0].(*ast.AssignStmt)
    if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=3||len(a.Rhs)!=1{return fail("actual raw value reader tuple")}
    val,errLocal:=s.def(a.Lhs[0]),s.def(a.Lhs[2])
    blank,bok:=a.Lhs[1].(*ast.Ident)
    call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
    if val==nil||errLocal==nil||!bok||blank.Name!="_"||!ok||call.Ellipsis.IsValid()||len(call.Args)!=3||!s.local(call.Args[0],ptr)||
        !s.nilExpr(call.Args[1])||!s.boolean(call.Args[2],false){return fail("actual raw value read arguments and checked result local")}
    read,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok||!s.local(read.X,sig.Recv()){return fail("actual original value reader same receiver call")}
    selected:=pkg.Info.Selections[read]
    if selected==nil||selected.Kind()!=types.MethodVal||len(selected.Index())!=1{return fail("actual checked reader method")}
    guard,cond:=s.ifOnly(decl.Body.List[1],1)
    if guard==nil||!s.nilCompare(cond,errLocal,token.NEQ){return fail("actual read error guard")}
    r:=s.ret(guard.Body.List[0],2)
    if r==nil||!s.nilExpr(r.Results[0])||!s.local(r.Results[1],errLocal){return fail("actual read error nil bytes and same error")}
    r=s.ret(decl.Body.List[2],2)
    if r==nil||!s.spread(r.Results[0],dst,val)||!s.nilExpr(r.Results[1]){return fail("actual one byte spread into original dst and nil error")}
    return nil
}

func typedIRArchivedNilAppendCheckStatsDisabled(pkg *Package,decl *ast.FuncDecl,c *types.Const)bool{
    if pkg==nil||pkg.Info==nil||decl==nil||decl.Body==nil||len(decl.Body.List)==0||c==nil||
        c.Val()==nil||c.Val().Kind()!=constant.Bool||constant.BoolVal(c.Val()){return false}
    q,ok:=decl.Body.List[0].(*ast.IfStmt)
    if !ok||q.Init!=nil||q.Else!=nil||q.Body==nil||len(q.Body.List)!=1{return false}
    neg,ok:=ast.Unparen(q.Cond).(*ast.UnaryExpr)
    if !ok||neg.Op!=token.NOT{return false}
    s:=typedIRArchivedNilAppendSourceCheck{pkg.Info}
    return s.use(neg.X)==c&&s.ret(q.Body.List[0],0)!=nil
}


func typedIRArchivedNilAppendField(n *types.Named,name string)*types.Var{
    if n==nil{return nil}
    st,ok:=n.Underlying().(*types.Struct);if !ok{return nil}
    var found *types.Var
    for i:=0;i<st.NumFields();i++{
        f:=st.Field(i)
        if f.Name()==name{
            if found!=nil||f.Embedded()||f.Pkg()!=n.Obj().Pkg(){return nil}
            found=f
        }
    }
    return found
}

// Actual owner factory call passes the same concrete store local to the
// original selected pointer factory on both branches. Go interface dynamic
// type is thus the checked pointer's method set, not an inferred name.
func typedIRArchivedNilAppendOwnerStoreFor(source *IRProgram,owner *typedIRArchivedGuardedOwnerProjectionSource,
    nonnil *typedIRArchivedProjectedOwnerNonNilSource,store *types.Named,fieldName string)error{
    fail:=func(detail string)error{return fmt.Errorf("unproved original projected owner concrete append reader source: %s",detail)}
    if source==nil||owner==nil||nonnil==nil||owner.source!=source||nonnil.source!=source||nonnil.projection!=owner||
        owner.constructor==nil||owner.constructorField==nil||len(nonnil.Factories)!=2{return fail("same exact actual owner constructor and selected factories")}
    pkg,file,decl,e:=typedIROwnedLifecycleSource(source,owner.constructor);if e!=nil{return e}
    parents:=typedIRDiagnosticParents(source.Files[file].AST)
    if len(parents.ambiguous)!=0{return fail("actual owner source parent relation")}
    literal,ok:=parents.parent[owner.constructorField].(*ast.CompositeLit)
    if !ok{return fail("actual original owner keyed construction")}
    projectedID,ok:=ast.Unparen(owner.constructorField.Value).(*ast.Ident)
    if !ok{return fail("actual projected pointer local")}
    projected,_:=pkg.Info.Uses[projectedID].(*types.Var)
    if projected==nil{return fail("actual checked projected pointer local")}
    var storeLocal *types.Var
    for _,raw:=range literal.Elts{
        kv,ok:=raw.(*ast.KeyValueExpr);if !ok{continue}
        id,ok:=kv.Key.(*ast.Ident);if !ok{continue}
        field,ok:=pkg.Info.Uses[id].(*types.Var)
        if !ok||!field.IsField()||field.Name()!=fieldName{continue}
        vID,ok:=ast.Unparen(kv.Value).(*ast.Ident)
        if !ok||storeLocal!=nil||!types.Identical(field.Type(),types.NewPointer(store)){return fail("exact original concrete keyed reader field")}
        storeLocal,_=pkg.Info.Uses[vID].(*types.Var)
    }
    if storeLocal==nil||!types.Identical(storeLocal.Type(),types.NewPointer(store)){return fail("actual checked concrete reader local")}
    factories:=map[*types.Func]bool{}
    for _,f:=range nonnil.Factories{
        if f.origin==nil||f.program!=source||factories[f.origin]{return fail("actual checked distinct factory source")}
        factories[f.origin]=true
    }
    counts:=map[*types.Func]int{}
    invalid:=false
    check:=typedIRArchivedNilAppendSourceCheck{pkg.Info}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if invalid{return false}
        a,ok:=n.(*ast.AssignStmt);if !ok{return true}
        for _,lhs:=range a.Lhs{
            if !check.local(lhs,projected){continue}
            if a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{invalid=true;return false}
            call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
            if !ok||call.Ellipsis.IsValid()||len(call.Args)<2||!check.local(call.Args[1],storeLocal){invalid=true;return false}
            fn,_:=typedIROwnedFactoryTarget(pkg.Info,call)
            if !factories[fn]{invalid=true;return false}
            counts[fn]++
        }
        return true
    })
    if invalid||len(counts)!=len(factories){return fail("actual exhaustive projected factory same concrete reader argument")}
    for _,count:=range counts{if count!=1{return fail("unique actual original factory assignment")}}
    return nil
}

// The ordinary appender assertion must execute before every normal return.
// This narrow source profile excludes jumps and deferred/recovered control
// transfers rather than inferring dominance from a top-level count.
func typedIRArchivedNilAppendFactoryAssertionDominatesReturns(decl *ast.FuncDecl,branch *ast.IfStmt)bool{
    if decl==nil||decl.Body==nil||branch==nil{return false}
    index:=-1
    for i,stmt:=range decl.Body.List{if stmt==branch{if index!=-1{return false};index=i}}
    if index<1{return false}
    valid,returns:=true,0
    for i,stmt:=range decl.Body.List{
        ast.Inspect(stmt,func(n ast.Node)bool{
            if !valid{return false}
            switch x:=n.(type){
            case *ast.LabeledStmt,*ast.DeferStmt,*ast.GoStmt,*ast.FuncLit:
                valid=false
            case *ast.BranchStmt:
                if x.Tok==token.GOTO{valid=false}
            case *ast.ReturnStmt:
                if i<=index{valid=false}else{returns++}
            }
            return valid
        })
        if !valid{return false}
    }
    return returns>0
}

// An interface parameter's object identity alone does not prove its incoming
// dynamic value survives. Require every actual use in the checked factory to
// be a read, not an assignment, address or capture. Passing the interface by
// value is allowed; mutations of its dynamic referent are not proved here.
func typedIRArchivedNilAppendFactoryReaderStable(info *types.Info,decl *ast.FuncDecl,reader *types.Var,parents typedIRDiagnosticSourceParents)bool{
    if info==nil||decl==nil||decl.Body==nil||reader==nil||len(parents.ambiguous)!=0{return false}
    origin,ok:=info.Defs[decl.Name].(*types.Func)
    if !ok{return false}
    sig,ok:=origin.Type().(*types.Signature)
    if !ok||sig.Params().Len()<2||sig.Params().At(1)!=reader{return false}
    if _,ok:=types.Unalias(reader.Type()).Underlying().(*types.Interface);!ok{return false}
    valid,uses:=true,0
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if !valid{return false}
        id,ok:=n.(*ast.Ident)
        if !ok||info.Uses[id]!=reader{return true}
        uses++
        if typedIRArchiveDiagnosticGlobalAccess(id,parents)!="read"{valid=false;return false}
        for cur:=ast.Node(id);cur!=decl.Body;{
            parent:=parents.parent[cur]
            if parent==nil{valid=false;return false}
            if _,ok:=parent.(*ast.FuncLit);ok{valid=false;return false}
            cur=parent
        }
        return true
    })
    return valid&&uses>0
}

// A fresh nominal pointer alone does not imply its selected fields start
// zero. Only the exact checked keyed, or empty, literal proves omission.
func typedIRArchivedNilAppendFreshSelectedInterfacesZero(info *types.Info,assignment *ast.AssignStmt,
    child *types.Named,selected []*types.Var)bool{
    if info==nil||assignment==nil||len(assignment.Lhs)!=1||len(assignment.Rhs)!=1||child==nil||len(selected)==0{return false}
    addr,ok:=ast.Unparen(assignment.Rhs[0]).(*ast.UnaryExpr)
    if !ok||addr.Op!=token.AND{return false}
    literal,ok:=ast.Unparen(addr.X).(*ast.CompositeLit)
    if !ok||!types.Identical(info.TypeOf(literal),child){return false}
    st,ok:=child.Underlying().(*types.Struct)
    if !ok{return false}
    direct:=map[*types.Var]bool{}
    for i:=0;i<st.NumFields();i++{direct[st.Field(i)]=true}
    omitted:=map[*types.Var]bool{}
    for _,field:=range selected{
        if !direct[field]||omitted[field]{return false}
        omitted[field]=true
    }
    seen:=map[*types.Var]bool{}
    for _,expr:=range literal.Elts{
        kv,ok:=expr.(*ast.KeyValueExpr)
        if !ok{return false}
        key,ok:=kv.Key.(*ast.Ident)
        if !ok{return false}
        field,ok:=info.Uses[key].(*types.Var)
        if !ok||!direct[field]||seen[field]||omitted[field]{return false}
        seen[field]=true
    }
    return true
}

// A checked whole nominal child can be overwritten through any pointer
// expression, not just the receiver formal. Address formation or derived
// write effects are conservatively retained as possible mutator sources.
func typedIRArchivedNilAppendWholeChildAccess(info *types.Info,star *ast.StarExpr,child *types.Named,
    parents typedIRDiagnosticSourceParents)bool{
    return info!=nil&&star!=nil&&child!=nil&&types.Identical(info.TypeOf(star),child)&&
        typedIRArchiveDiagnosticGlobalAccess(star,parents)!="read"
}

// Rejoin each selected interface assignment in the actual fresh source
// factory. Other source mutators are retained explicitly and must be absent
// from the final actual combined executable graph. This is deliberately
// not a package-wide immutable Tree theorem.
func typedIRArchivedNilAppendFactoryInterfacesFor(source *IRProgram,nonnil *typedIRArchivedProjectedOwnerNonNilSource,
    child,store *types.Named,fields []*types.Var)(map[*types.Func]string,error){
    fail:=func(detail string)(map[*types.Func]string,error){return nil,fmt.Errorf("unproved actual nil-append factory interface source: %s",detail)}
    if nonnil==nil||len(nonnil.Factories)!=2||len(fields)!=3{return fail("actual two factory and three interface roles")}
    first,second:=nonnil.Factories[0],nonnil.Factories[1]
    if first.origin==nil||second.origin==nil||first.nominal!=child||second.nominal!=child||first.Kind!="fresh_checked_nominal_pointer"||
        second.Kind!="direct_prior_non_nil_factory"{return fail("exact fresh then direct prior factory source")}
    pkg,file,decl,e:=typedIROwnedLifecycleSource(source,first.origin);if e!=nil{return nil,e}
    sp,secondFile,sd,e:=typedIROwnedLifecycleSource(source,second.origin);if e!=nil{return nil,e}
    if sp!=pkg||pkg.Type!=child.Obj().Pkg()||decl.Body==nil||sd.Body==nil{return fail("actual source factory owner")}
    firstSig,secondSig:=first.origin.Type().(*types.Signature),second.origin.Type().(*types.Signature)
    if firstSig.Params().Len()<2||secondSig.Params().Len()<2||!types.Identical(firstSig.Params().At(1).Type(),secondSig.Params().At(1).Type()){return fail("actual original reader interface parameter")}
    reader:=firstSig.Params().At(1)
    s:=typedIRArchivedNilAppendSourceCheck{pkg.Info}
    a,ok:=decl.Body.List[0].(*ast.AssignStmt)
    secondAssign,sok:=sd.Body.List[0].(*ast.AssignStmt)
    if !ok||!sok||len(a.Lhs)!=1||len(secondAssign.Rhs)!=1{return fail("actual fresh local and direct factory call")}
    fresh:=s.def(a.Lhs[0])
    call,ok:=ast.Unparen(secondAssign.Rhs[0]).(*ast.CallExpr)
    if fresh==nil||!ok||len(call.Args)<2||!s.local(call.Args[1],secondSig.Params().At(1)){return fail("actual prior factory receives same original reader")}
    callee,_:=typedIROwnedFactoryTarget(pkg.Info,call)
    if callee!=first.origin{return fail("actual exact prior factory identity")}
    storePtr:=types.NewPointer(store)
    wanted:=map[*types.Var]int{}
    for i,field:=range fields{
        if field==nil||wanted[field]!=0{return fail("distinct actual selected interface field")}
        iface,ok:=types.Unalias(field.Type()).Underlying().(*types.Interface)
        if !ok||types.Implements(storePtr,iface)!=(i==0){return fail("actual concrete reader implements ordinary appender and not key-aware reader/appender")}
        wanted[field]=i+1
    }
    if !typedIRArchivedNilAppendFreshSelectedInterfacesZero(pkg.Info,a,child,fields){return fail("actual fresh keyed or empty literal omits every selected interface field")}
    parents:=typedIRDiagnosticParents(source.Files[file].AST)
    secondParents:=typedIRDiagnosticParents(source.Files[secondFile].AST)
    if !typedIRArchivedNilAppendFactoryReaderStable(pkg.Info,decl,reader,parents)||
        !typedIRArchivedNilAppendFactoryReaderStable(pkg.Info,sd,secondSig.Params().At(1),secondParents){return fail("actual incoming reader interface parameter read-only without address or capture in both factories")}
    matched:=map[*types.Var]int{}
    var ordinaryBranch *ast.IfStmt
    var invalid bool
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if invalid{return false}
        id,ok:=n.(*ast.Ident);if !ok{return true}
        field,ok:=pkg.Info.Uses[id].(*types.Var)
        if !ok||wanted[field]==0{return true}
        sel,ok:=parents.parent[id].(*ast.SelectorExpr)
        if !ok||sel.Sel!=id||!s.field(sel,fresh,field){invalid=true;return false}
        // The fresh local fields start Go-zero in the actual original
        // keyed literal and only these checked interface assertions assign.
        assign,ok:=parents.parent[sel].(*ast.AssignStmt)
        if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||assign.Lhs[0]!=sel{invalid=true;return false}
        block,ok:=parents.parent[assign].(*ast.BlockStmt)
        if !ok||len(block.List)!=1{invalid=true;return false}
        branch,ok:=parents.parent[block].(*ast.IfStmt)
        if !ok||branch.Body!=block||branch.Else!=nil||branch.Init==nil{invalid=true;return false}
        init,ok:=branch.Init.(*ast.AssignStmt)
        if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=2||len(init.Rhs)!=1{invalid=true;return false}
        v,flag:=s.def(init.Lhs[0]),s.def(init.Lhs[1])
        assertion,ok:=ast.Unparen(init.Rhs[0]).(*ast.TypeAssertExpr)
        if v==nil||flag==nil||!ok||assertion.Type==nil||!s.local(assertion.X,reader)||
            !types.Identical(pkg.Info.TypeOf(assertion.Type),field.Type())||!s.local(branch.Cond,flag)||!s.local(assign.Rhs[0],v){
            invalid=true;return false
        }
        if wanted[field]==1{
            if parents.parent[branch]!=decl.Body||ordinaryBranch!=nil{invalid=true;return false}
            ordinaryBranch=branch
        }
        matched[field]++
        return true
    })
    if invalid||len(matched)!=3{return fail("actual exact checked fresh factory field assignment from reader interface assertions")}
    for _,field:=range fields{if matched[field]!=1{return fail("unique actual interface assignment in fresh factory")}}
    if !typedIRArchivedNilAppendFactoryAssertionDominatesReturns(decl,ordinaryBranch){return fail("actual ordinary appender assertion precedes every factory return without control transfer bypass")}
    // The original source may include Reset/rebind methods elsewhere.
    // Account for their actual checked source identities rather than
    // silently treating their effects as absent for all programs.
    mutators:=map[*types.Func]string{}
    for _,f:=range pkg.Files{
        fid:=source.fileIDs[f];if fid==0||int(fid)>=len(source.Files){return fail("actual selected source field census")}
        up:=typedIRDiagnosticParents(f);if len(up.ambiguous)!=0{return fail("actual source parent relation")}
        for _,raw:=range f.Decls{
            d,ok:=raw.(*ast.FuncDecl);if !ok||d.Body==nil||d==decl{continue}
            fn,_:=pkg.Info.Defs[d.Name].(*types.Func)
            if fn==nil{return fail("actual checked source declaration")}
            sig,_:=fn.Type().(*types.Signature)
            mutated:=false
            ast.Inspect(d.Body,func(n ast.Node)bool{
                if mutated{return false}
                id,ok:=n.(*ast.Ident);if !ok{return true}
                if field,ok:=pkg.Info.Uses[id].(*types.Var);ok&&wanted[field]!=0{
                    switch x:=up.parent[id].(type){
                    case *ast.SelectorExpr:
                        if x.Sel!=id||typedIRArchiveDiagnosticGlobalAccess(x,up)!="read"{mutated=true;return false}
                    case *ast.KeyValueExpr:mutated=true;return false
                    default:mutated=true;return false
                    }
                }
                if sig!=nil&&sig.Recv()!=nil&&types.Identical(sig.Recv().Type(),types.NewPointer(child))&&pkg.Info.Uses[id]==sig.Recv(){
                    if star,ok:=up.parent[id].(*ast.StarExpr);ok&&star.X==id&&typedIRArchiveDiagnosticGlobalAccess(star,up)!="read"{mutated=true;return false}
                }
                return true
            })
            if mutated{
                if fn==second.origin{return fail("actual delegating factory does not mutate selected interface fields")}
                row,e:=typedIRDiagnosticDeclarationFor(source,fid,d);if e!=nil{return nil,e}
                if row.origin!=fn||row.ID==""{return fail("actual checked mutator source identity")}
                mutators[fn]=row.ID
            }
        }
    }
    // Search all actual selected original source packages for exact
    // whole-child typed writes. Exported child values may be overwritten
    // via parameters or aliases in other checked packages, even though
    // the individual selected fields are private.
    for _,physical:=range source.Files[1:]{
        if physical.AST==nil{return fail("actual selected source whole-child access census")}
        owner:=source.SourcePackage(physical.Package)
        if owner==nil||owner.Info==nil||source.fileIDs[physical.AST]!=physical.ID{return fail("actual checked source whole-child access owner")}
        parents:=typedIRDiagnosticParents(physical.AST)
        if len(parents.ambiguous)!=0{return fail("actual whole-child source parent relation")}
        var problem error
        ast.Inspect(physical.AST,func(n ast.Node)bool{
            if problem!=nil{return false}
            star,ok:=n.(*ast.StarExpr)
            if !ok||!typedIRArchivedNilAppendWholeChildAccess(owner.Info,star,child,parents){return true}
            var declaration *ast.FuncDecl
            for node:=ast.Node(star);node!=nil;node=parents.parent[node]{
                if d,ok:=node.(*ast.FuncDecl);ok{declaration=d;break}
            }
            if declaration==nil{problem=fmt.Errorf("unproved actual original whole-child access outside checked callable source");return false}
            fn,_:=owner.Info.Defs[declaration.Name].(*types.Func)
            if fn==nil||fn==first.origin||fn==second.origin{problem=fmt.Errorf("unproved actual selected factory whole-child mutation");return false}
            row,e:=typedIRDiagnosticDeclarationFor(source,physical.ID,declaration)
            if e!=nil{problem=e;return false}
            if row.origin!=fn||row.ID==""{problem=fmt.Errorf("different actual original whole-child mutator source");return false}
            mutators[fn]=row.ID
            return true
        })
        if problem!=nil{return nil,problem}
    }
    return mutators,nil
}


func typedIRArchivedNilAppendCapacityFor(source *IRProgram,child *typedIRArchivedNilAppendGetSource,
    owner *typedIRArchivedGuardedOwnerProjectionSource,nonnil *typedIRArchivedProjectedOwnerNonNilSource,
    missing *types.Var,spec *typedIRArchivedNilAppendCapacitySpec,maximum int)(*typedIRArchivedNilAppendLowerCapacitySource,error){
    fail:=func(detail string)(*typedIRArchivedNilAppendLowerCapacitySource,error){return nil,fmt.Errorf("unproved original bounded nil-append capacity source profile: %s",detail)}
    if source==nil||child==nil||owner==nil||nonnil==nil||missing==nil||spec==nil||child.SourceAuthority||
        child.Status!="checked_original_nil_append_owned_byte_result_source_only_no_provider_authority"||
        child.operation==nil||child.receiver==nil||owner.source!=source||nonnil.source!=source||nonnil.projection!=owner||
        owner.shape==nil||owner.shape.method!=child.origin||owner.shape.child==nil{return fail("same actual original guarded owner, child source and concrete capacity descriptor")}
    tree:=owner.shape.child
    if !types.Identical(child.receiver.Type(),types.NewPointer(tree))||missing.Pkg()!=tree.Obj().Pkg(){return fail("same exact original projected receiver and missing source global")}
    pkg,file,decl,e:=typedIROwnedLifecycleSource(source,child.operation)
    if e!=nil{return nil,e}
    lower,e:=typedIRDiagnosticDeclarationFor(source,file,decl)
    if e!=nil{return nil,e}
    lp,lookup,e:=typedIRArchivedNilAppendExactDecl(source,spec.Lookup,tree)
    if e!=nil{return nil,e}
    pp,pointer,e:=typedIRArchivedNilAppendExactDecl(source,spec.PointerAppend,tree)
    if e!=nil{return nil,e}
    ip,inline,e:=typedIRArchivedNilAppendExactDecl(source,spec.StatsInline,nil)
    if e!=nil{return nil,e}
    xp,pointerStats,e:=typedIRArchivedNilAppendExactDecl(source,spec.StatsPointer,nil)
    if e!=nil{return nil,e}
    if pkg!=lp||pkg!=pp||pkg!=ip||pkg!=xp{return fail("actual same checked source lower and helper owner")}
    store,e:=typedIROwnedV11CheckedNamed(source,spec.Store.Package,spec.Store.Type)
    if e!=nil{return nil,e}
    pin,_,e:=typedIROwnedProjectionNominal(source,store)
    if e!=nil{return nil,e}
    if pin.GoFile!=spec.Store.GoFile||pin.GoSHA256!=spec.Store.GoSHA256||pin.TypeSHA256!=spec.Store.TypeSHA256{return fail("exact checked concrete reader nominal source")}
    sp,storeAppend,e:=typedIRArchivedNilAppendExactDecl(source,spec.StoreAppend,store)
    if e!=nil{return nil,e}
    guard,guardSpec,gp,e:=typedIRArchivedNilAppendExactConst(source,spec.StatsGuard)
    if e!=nil{return nil,e}
    disabled,disabledSpec,dp,e:=typedIRArchivedNilAppendExactConst(source,spec.DisabledStats)
    if e!=nil{return nil,e}
    guardCheck:=typedIRArchivedNilAppendSourceCheck{gp.Info}
    disabledCheck:=typedIRArchivedNilAppendSourceCheck{dp.Info}
    if gp!=pkg||guard==disabled||guardCheck.use(guardSpec.Values[0])!=disabled||!disabledCheck.boolean(disabledSpec.Values[0],false)||
        !typedIRArchivedNilAppendCheckStatsDisabled(ip,inline.decl,guard)||!typedIRArchivedNilAppendCheckStatsDisabled(xp,pointerStats.decl,guard){
        return fail("actual checked selected disabled stats constant and early return source")
    }
    if e=typedIRArchivedNilAppendCheckLowerShape(pkg,decl,child.operation,lookup.origin,pointer.origin,inline.origin,missing,spec);e!=nil{return nil,e}
    if e=typedIRArchivedNilAppendCheckLookupShape(lp,lookup.decl,lookup.origin,spec);e!=nil{return nil,e}
    appender:=typedIRArchivedNilAppendField(tree,spec.AppenderField)
    keyAppender:=typedIRArchivedNilAppendField(tree,spec.KeyAppenderField)
    keyReader:=typedIRArchivedNilAppendField(tree,spec.KeyReaderField)
    if appender==nil||keyAppender==nil||keyReader==nil||appender==keyAppender||appender==keyReader||keyAppender==keyReader{return fail("actual distinct selected reader interface fields")}
    if e=typedIRArchivedNilAppendCheckPointerShape(pp,pointer.decl,pointer.origin,storeAppend.origin,pointerStats.origin,appender,keyAppender,keyReader,store);e!=nil{return nil,e}
    if e=typedIRArchivedNilAppendCheckStoreAppend(sp,storeAppend.decl,storeAppend.origin);e!=nil{return nil,e}
    if e=typedIRArchivedNilAppendOwnerStoreFor(source,owner,nonnil,store,spec.OwnerStoreField);e!=nil{return nil,e}
    mutators,e:=typedIRArchivedNilAppendFactoryInterfacesFor(source,nonnil,tree,store,[]*types.Var{appender,keyAppender,keyReader})
    if e!=nil{return nil,e}
    capProof,e:=typedIRArchivedNilByteSpreadCapacityFor(source,maximum)
    if e!=nil{return nil,e}
    ids:=[]string{}
    for _,id:=range mutators{ids=append(ids,id)}
    sort.Strings(ids)
    return &typedIRArchivedNilAppendLowerCapacitySource{Status:"checked_original_nil_append_capacity_source_profile_only_no_provider_authority",
        Capacity:capProof,Lower:lower,Lookup:*lookup,PointerAppend:*pointer,StoreAppend:*storeAppend,StatsInline:*inline,StatsPointer:*pointerStats,
        Store:spec.Store,StatsGuard:spec.StatsGuard,DisabledStats:spec.DisabledStats,OtherSourceMutators:ids,
        source:source,child:child,owner:owner,nonnil:nonnil,spec:spec,mutatorOrigins:mutators},nil
}

// Final same-graph join for this narrow source profile. Source mutations
// in unentered original dependencies are not erased or universally
// prohibited. They cannot be present as actual selected current callable
// instances; the surrounding projected observer separately owns exact
// hand-replaced direct consumers and actual resource lifetime/asset proof.
func(x *typedIRArchivedNilAppendLowerCapacitySource)matchesActual(source,p *IRProgram,b *typedIRInstanceBindings,
    child *typedIRArchivedNilAppendGetIR)bool{
    if source==nil||p==nil||b==nil||x==nil||x.Status!="checked_original_nil_append_capacity_source_profile_only_no_provider_authority"||x.SourceAuthority||
        x.source!=source||x.child==nil||x.Capacity==nil||x.Capacity.source!=source||x.Capacity.stock!=source.StockProfile||
        child==nil||child.source!=source||child.program!=p||child.bindings!=b||child.checked!=x.child||
        child.Status!="checked_actual_archived_nil_append_owned_byte_result_ir_only_no_provider_authority"||
        !typedIROwnedArchivedCombinedIRScope(p,b,source)||b.Graph==nil||b.Graph.archiveCutObservation==nil{return false}
    lower:=b.Graph.Instance(child.Lower)
    if lower==nil||lower.Origin!=x.child.operation||b.Graph.archiveCutObservation.seen[lower.ID]!=x.Lower.ID{return false}
    for fn:=range x.mutatorOrigins{
        if len(b.Graph.byOrigin[fn])!=0{return false}
    }
    // Re-authenticate the same captured SDK source profile before any
    // final caller may consume its exact size class table.
    current,e:=typedIRArchivedNilByteSpreadCapacityFor(source,x.Capacity.Maximum)
    return e==nil&&reflect.DeepEqual(current,x.Capacity)
}
