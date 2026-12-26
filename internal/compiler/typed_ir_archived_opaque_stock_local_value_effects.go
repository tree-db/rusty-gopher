package compiler

// Bounded checked stock private-source local construction census. A
// successful row admits only the eager expression grammar here, not
// original Go runtime allocation/identity/closure behavior or its
// package's transitive effects. Explicit init bodies, opaque calls,
// host/process effects, and unknown expressions remain unresolved.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "sort"
)

type typedIROwnedArchivedStockLocalDependencyValue struct {
    Package string `json:"actual_direct_stock_dependency"`
    Name string `json:"actual_checked_dependency_object"`
    Type string `json:"actual_checked_dependency_type"`
    Kind string `json:"checked_dependency_read_or_deferred_callable"`
    Start,End int
    SHA256 string `json:"actual_physical_dependency_operand_sha256"`
}
type typedIROwnedArchivedStockLocalCanonicalError struct {
    Message string `json:"actual_checked_constant_message"`
    Start,End int
    SHA256 string `json:"actual_physical_canonical_error_call_sha256"`
}
type typedIROwnedArchivedStockLocalValueEffect struct {
    Ordinal int `json:"checked_native_local_initorder_ordinal"`
    File string `json:"physical_source_file"`
    Start,End int
    RHS_SHA256 string `json:"physical_rhs_sha256"`
    LHS []string `json:"actual_checked_local_global_names"`
    PriorStorageReads []string `json:"actual_prior_or_zero_local_storage_reads,omitempty"`
    DirectDependencyValues []typedIROwnedArchivedStockLocalDependencyValue `json:"actual_direct_dependency_value_observations,omitempty"`
    CanonicalTextErrorAllocations []typedIROwnedArchivedStockLocalCanonicalError `json:"actual_canonical_text_error_allocations,omitempty"`
    DeferredCallableValues int `json:"deferred_callable_source_values"`
    FreshStorageNodes int `json:"fresh_storage_nodes"`
    ExpressionNodes int `json:"checked_eager_expression_nodes"`
    Status string `json:"checked_local_source_effect_candidate"`
    Failure string `json:"unmodeled_original_local_source_effect,omitempty"`
}
type typedIROwnedArchivedStockLocalValueEffects struct {
    Status string `json:"status_no_execution_or_omission_authority"`
    Roots []typedIROwnedArchivedStockLocalValueEffect `json:"actual_local_initorder_rows"`
    ExplicitInits int `json:"actual_explicit_init_functions_unresolved"`
    AllLocalValueConstructionCandidate bool `json:"all_local_startup_roots_checked_value_construction_candidate"`
}

func typedIROwnedArchivedStockLocalValueEffectsFor(p *IRProgram,checked *typedIRCheckedStockStartupSource,receipt typedIROwnedArchivedStockLocalSourceReceipt,providers ...*typedIROwnedArchivedCombinedErrorPlan)(*typedIROwnedArchivedStockLocalValueEffects,error){
    fail:=func(detail string)(*typedIROwnedArchivedStockLocalValueEffects,error){return nil,fmt.Errorf("unproved exact selected stock local source value construction: %s",detail)}
    if p==nil||p.GoSizes==nil||checked==nil||checked.owner==nil||checked.checked==nil||checked.info==nil||checked.fs==nil||
        checked.owner.Path()!=receipt.Original.Package||checked.owner==checked.checked||!receipt.CheckedSourceInitOrder||
        len(checked.info.InitOrder)!=receipt.InitializerCount||len(receipt.Blockers)!=0||!receipt.PhysicalSourceAuthenticated{
        return fail("actual private stock source checker and physical custody")
    }
    if len(providers)>1{return fail("one exact optional canonical local error operation source proof")}
    var provider *typedIROwnedArchivedCombinedErrorPlan
    if len(providers)==1{provider=providers[0]}
    if provider!=nil&&(provider.program!=p||provider.constructor==nil||provider.dependency==nil||
        provider.constructor.source==nil||provider.constructor.source.graph!=provider.dependency||
        provider.constructor.exportedNew==nil||provider.constructor.exportedNew.Pkg()!=provider.dependency.owners["errors"]){
        return fail("actual exact canonical source constructor operation provider")
    }
    directDependencies:=map[string]*types.Package{}
    if checked.node!=nil{
        for _,dep:=range checked.node.deps{
            if dep==nil||!dep.Complete()||directDependencies[dep.Path()]!=nil{return fail("actual unique canonical checked direct stock dependency")}
            directDependencies[dep.Path()]=dep
        }
    }
    out:=&typedIROwnedArchivedStockLocalValueEffects{Status:"all_local_source_effect_rows_classified_no_execution_or_omission_authority",
        Roots:[]typedIROwnedArchivedStockLocalValueEffect{},ExplicitInits:receipt.ExplicitInitCount}
    if len(checked.info.InitOrder)>4096{return fail("bounded actual stock local InitOrder")}
    fileByName:=map[string][]byte{}
    for _,file:=range checked.files{
        tf:=checked.fs.File(file.Pos());if tf==nil{return fail("actual checked physical source file")}
        name:=filepath.Base(tf.Name());pin:=receipt.SourceSHA[name]
        if !typedIRManualCanonicalDigest(pin)||fileByName[name]!=nil{return fail("unique exact selected source file pin")}
        raw,e:=os.ReadFile(tf.Name());if e!=nil||len(raw)!=tf.Size()||typedIRManualDigest(raw)!=pin{return fail("different current physical checked stock source")}
        fileByName[name]=raw
    }
    allLHS:=map[*types.Var]bool{}
    available:=map[*types.Var]bool{}
    for _,init:=range checked.info.InitOrder{
        if init==nil||init.Rhs==nil||len(init.Lhs)==0{return fail("actual ordered checked stock initializer")}
        for _,v:=range init.Lhs{
            if v==nil||v.Pkg()!=checked.checked{return fail("actual initializer local object")}
            if v.Name()!="_"{
                if v.Parent()!=checked.checked.Scope()||checked.checked.Scope().Lookup(v.Name())!=v||allLHS[v]{return fail("actual unique local initializer object")}
                allLHS[v]=true
            }
        }
    }
    for _,name:=range checked.checked.Scope().Names(){
        if v,ok:=checked.checked.Scope().Lookup(name).(*types.Var);ok&&!allLHS[v]{available[v]=true}
    }
    sizeBound:=func(t types.Type,n int64)(ok bool){
        defer func(){if recover()!=nil{ok=false}}()
        if t==nil||n<0||n>1<<18{return false}
        size:=p.GoSizes.Sizeof(t);return size>=0&&size<=32<<20&&(n==0||size==0||n<=(32<<20)/size)
    }
    // Expression grammar intentionally excludes a call to any ordinary
    // function (even a local helper), pointer dereference, map lookup,
    // runtime arithmetic, effectful conversion, unsafe or imported
    // mutable-variable read. A stored function value is not executed.
    goodCount:=0;totalNodes:=0
    for ordinal,init:=range checked.info.InitOrder{
        tf:=checked.fs.File(init.Rhs.Pos())
        if tf==nil||checked.fs.File(init.Rhs.End())!=tf{return fail("actual physical initializer extent")}
        name:=filepath.Base(tf.Name());raw:=fileByName[name];start,end:=tf.Offset(init.Rhs.Pos()),tf.Offset(init.Rhs.End())
        if raw==nil||start<0||end<=start||end>len(raw){return fail("actual physical initializer RHS")}
        row:=typedIROwnedArchivedStockLocalValueEffect{Ordinal:ordinal,File:name,Start:start,End:end,RHS_SHA256:typedIRManualDigest(raw[start:end]),LHS:[]string{},
            Status:"unresolved_original_checked_stock_local_initializer_effect"}
        for _,v:=range init.Lhs{row.LHS=append(row.LHS,v.Name())}
        reads:=map[string]bool{}
        failExpr:=func(reason string)bool{if row.Failure==""{row.Failure=reason};return false}
        constUint:=func(e ast.Expr,max uint64)(uint64,bool){
            tv,ok:=checked.info.Types[e];if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int{return 0,false}
            n,ok:=constant.Uint64Val(tv.Value);return n,ok&&n<=max
        }
        physical:=func(e ast.Expr)(int,int,string,bool){
            if e==nil||checked.fs.File(e.Pos())!=tf||checked.fs.File(e.End())!=tf{return 0,0,"",false}
            a,b:=tf.Offset(e.Pos()),tf.Offset(e.End())
            if a<start||b>end||b<=a{return 0,0,"",false}
            return a,b,typedIRManualDigest(raw[a:b]),true
        }
        importedObject:=func(sel *ast.SelectorExpr)types.Object{
            id,ok:=sel.X.(*ast.Ident);if !ok{return nil}
            pkg,ok:=checked.info.Uses[id].(*types.PkgName);if !ok||pkg.Imported()==nil{return nil}
            dep:=pkg.Imported();if directDependencies[dep.Path()]!=dep{return nil}
            obj:=checked.info.Uses[sel.Sel]
            if obj==nil||obj.Pkg()!=dep||dep.Scope().Lookup(obj.Name())!=obj{return nil}
            return obj
        }
        var visit func(ast.Expr,int)bool
        visit=func(expr ast.Expr,depth int)bool{
            row.ExpressionNodes++;totalNodes++
            if expr==nil||depth>64||row.ExpressionNodes>1<<19||totalNodes>2<<20{return failExpr("bounded eager source expression")}
            tv,typed:=checked.info.Types[expr]
            if typed&&tv.Value!=nil{
                if tv.Value.Kind()==constant.String&&len(constant.StringVal(tv.Value))>16<<20{return failExpr("bounded checked source constant")}
                return true
            }
            switch x:=expr.(type){
            case *ast.ParenExpr:return visit(x.X,depth+1)
            case *ast.Ident:
                obj:=checked.info.Uses[x]
                if obj==types.Universe.Lookup("nil"){return true}
                if v,ok:=obj.(*types.Var);ok&&v.Pkg()==checked.checked&&v.Parent()==checked.checked.Scope()&&available[v]{reads[v.Name()]=true;return true}
                if fn,ok:=obj.(*types.Func);ok&&fn.Pkg()==checked.checked&&fn.Origin()==fn{
                    sig,ok:=fn.Type().(*types.Signature)
                    if ok&&sig.Recv()==nil&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0{row.DeferredCallableValues++;return true}
                }
                return failExpr("unmodeled local or imported source value")
            case *ast.SelectorExpr:
                if obj:=importedObject(x);obj!=nil{
                    a,b,digest,ok:=physical(x);if !ok{return failExpr("exact checked direct dependency operand source")}
                    kind:=""
                    switch o:=obj.(type){
                    case *types.Var:
                        if o.Parent()!=o.Pkg().Scope()||!typed||tv.Type==nil||!types.Identical(tv.Type,o.Type()){return failExpr("actual checked canonical direct dependency global value")}
                        kind="direct_dependency_global_value_read"
                    case *types.Func:
                        sig,ok:=o.Type().(*types.Signature)
                        if !ok||o.Origin()!=o||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return failExpr("unmodeled imported callable value")}
                        row.DeferredCallableValues++;kind="direct_dependency_deferred_callable_value"
                    default:return failExpr("unmodeled imported source value")
                    }
                    row.DirectDependencyValues=append(row.DirectDependencyValues,typedIROwnedArchivedStockLocalDependencyValue{
                        obj.Pkg().Path(),obj.Name(),typedIRDiagnosticTypeDisplay(obj.Type()),kind,a,b,digest})
                    return true
                }
                selected:=checked.info.Selections[x]
                if selected==nil||selected.Kind()!=types.FieldVal||selected.Indirect()||!typed||tv.Type==nil{return failExpr("unmodeled runtime selector")}
                recv:=checked.info.TypeOf(x.X)
                if recv==nil{return failExpr("actual checked source record field receiver")}
                if _,ok:=types.Unalias(recv).Underlying().(*types.Struct);!ok{return failExpr("only direct value record field reads")}
                return visit(x.X,depth+1)
            case *ast.FuncLit:
                if !typed||tv.Type==nil{return failExpr("untyped deferred callable")}
                sig,ok:=tv.Type.(*types.Signature)
                if !ok||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return failExpr("unmodeled deferred callable type")}
                row.DeferredCallableValues++;return true
            case *ast.UnaryExpr:
                if x.Op.String()!="&"{return failExpr("unmodeled runtime unary expression")}
                if _,ok:=ast.Unparen(x.X).(*ast.CompositeLit);!ok{return failExpr("address of nonfresh storage")}
                row.FreshStorageNodes++;return visit(x.X,depth+1)
            case *ast.CompositeLit:
                if !typed||tv.Type==nil{return failExpr("actual checked composite type")}
                elems:=len(x.Elts);if elems>1<<18{return failExpr("bounded literal slots")}
                switch t:=types.Unalias(tv.Type).Underlying().(type){
                case *types.Struct:
                    if !sizeBound(tv.Type,1)||elems>t.NumFields(){return failExpr("actual checked record field count")}
                    for _,el:=range x.Elts{
                        if kv,ok:=el.(*ast.KeyValueExpr);ok{if _,ok:=kv.Key.(*ast.Ident);!ok||!visit(kv.Value,depth+1){return failExpr("actual record field value")}}else if !visit(el,depth+1){return false}
                    }
                case *types.Array,*types.Slice:
                    limit:=uint64(1<<18)
                    if a,ok:=t.(*types.Array);ok{
                        if a.Len()<0||a.Len()>int64(limit)||!sizeBound(a.Elem(),a.Len()){return failExpr("bounded checked array size")};limit=uint64(a.Len())
                    }else{
                        if !sizeBound(t.(*types.Slice).Elem(),int64(limit)){return failExpr("bounded checked sparse slice storage")}
                        row.FreshStorageNodes++
                    }
                    for _,el:=range x.Elts{
                        if kv,ok:=el.(*ast.KeyValueExpr);ok{
                            if n,ok:=constUint(kv.Key,limit);!ok||n>=limit||!visit(kv.Value,depth+1){return failExpr("bounded exact literal index/value")}
                        }else if !visit(el,depth+1){return false}
                    }
                case *types.Map:
                    basic,ok:=types.Unalias(t.Key()).Underlying().(*types.Basic);if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0{return failExpr("bounded pure map key type")}
                    if !sizeBound(t.Key(),int64(elems))||!sizeBound(t.Elem(),int64(elems)){return failExpr("bounded map literal storage")}
                    row.FreshStorageNodes++
                    for _,el:=range x.Elts{kv,ok:=el.(*ast.KeyValueExpr);if !ok{return failExpr("actual checked map literal key/value")}
                        key:=checked.info.Types[kv.Key];if key.Value==nil||!visit(kv.Key,depth+1)||!visit(kv.Value,depth+1){return failExpr("bounded constant map key/value")}
                    }
                default:return failExpr("unmodeled checked literal storage type")
                }
                return true
            case *ast.CallExpr:
                if sel,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);ok&&provider!=nil&&importedObject(sel)==provider.constructor.exportedNew{
                    if x.Ellipsis.IsValid()||len(x.Args)!=1||!typed||tv.Type==nil||types.Universe.Lookup("error")==nil||
                        !types.Identical(tv.Type,types.Universe.Lookup("error").Type()){return failExpr("exact canonical local text error constructor ABI")}
                    arg:=checked.info.Types[x.Args[0]]
                    if arg.Value==nil||arg.Value.Kind()!=constant.String{return failExpr("actual canonical checked constant error message")}
                    a,b,digest,ok:=physical(x);if !ok{return failExpr("exact canonical local error source extent")}
                    message:=constant.StringVal(arg.Value);if len(message)>1<<20{return failExpr("bounded canonical local error text")}
                    row.CanonicalTextErrorAllocations=append(row.CanonicalTextErrorAllocations,typedIROwnedArchivedStockLocalCanonicalError{message,a,b,digest})
                    return true
                }
                if x.Ellipsis.IsValid()||len(x.Args)==0||!typed||tv.Type==nil{return failExpr("unmodeled call or spread")}
                id,ok:=ast.Unparen(x.Fun).(*ast.Ident);if !ok{return failExpr("eager original function call")}
                obj:=checked.info.Uses[id]
                typeValue:=checked.info.Types[x.Args[0]]
                if obj==types.Universe.Lookup("new")&&len(x.Args)==1&&typeValue.IsType(){
                    if pointer,ok:=types.Unalias(tv.Type).(*types.Pointer);ok&&types.Identical(pointer.Elem(),typeValue.Type)&&sizeBound(pointer.Elem(),1){
                        row.FreshStorageNodes++;return true
                    }
                }
                if obj!=types.Universe.Lookup("make")||len(x.Args)>3||!typeValue.IsType(){return failExpr("eager original function/unknown conversion")}
                switch types.Unalias(tv.Type).Underlying().(type){
                case *types.Slice:if len(x.Args)<2{return failExpr("bounded make slice length")}
                case *types.Map:if len(x.Args)>2{return failExpr("bounded make map capacity")}
                default:return failExpr("unmodeled make storage type")
                }
                var prior uint64
                for i,a:=range x.Args[1:]{n,ok:=constUint(a,1<<18);if !ok||i>0&&n<prior{return failExpr("bounded checked constant make extent")};prior=n}
                switch t:=types.Unalias(tv.Type).Underlying().(type){
                case *types.Slice:if !sizeBound(t.Elem(),int64(prior)){return failExpr("bounded make slice storage")}
                case *types.Map:if !sizeBound(t.Key(),int64(prior))||!sizeBound(t.Elem(),int64(prior)){return failExpr("bounded make map storage")}
                }
                row.FreshStorageNodes++;return true
            default:return failExpr("unmodeled eager checked source expression")
            }
        }
        if len(init.Lhs)==1&&visit(init.Rhs,0){
            row.Status="actual_checked_local_value_storage_or_deferred_callable_construction_candidate"
            goodCount++
        }else if row.Failure==""{row.Failure="unmodeled tuple or eager source initializer"}
        for name:=range reads{row.PriorStorageReads=append(row.PriorStorageReads,name)}
        sort.Strings(row.PriorStorageReads)
        // Actual source InitOrder is retained; later reads do not
        // themselves turn a previously unresolved root into a proof.
        for _,v:=range init.Lhs{if v.Name()!="_"{available[v]=true}}
        out.Roots=append(out.Roots,row)
    }
    out.AllLocalValueConstructionCandidate=len(out.Roots)>0&&goodCount==len(out.Roots)&&out.ExplicitInits==0
    return out,nil
}
