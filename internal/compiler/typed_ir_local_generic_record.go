package compiler

// Ordinary local generic record identities. A local nominal belongs
// to its original lexical declaration and its concrete enclosing
// function instance. An independent inner type argument tuple
// chooses a further concrete nominal within that same instance.

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
)

type typedIRLocalGenericRecord struct {
    args []types.Type
    concrete *types.Named
    building bool
}

// This capability is attached only to the actual ordinary command
// source graph. All existing other graph callers retain their former
// behavior; no nonordinary source disposition can opt into it.
func typedIRLocalGenericOrdinaryProgram(p *IRProgram)bool{
    return typedIRCheckedConstantEarlyReturnOrdinaryProgram(p)&&p.Entry!=0&&len(p.TestRoots)==0&&
        p.archiveSource==nil&&p.manualPlan==nil&&p.manualOrdinaryResources==nil&&
        p.manualLocalResourcePlan==nil&&p.manualLocalResourceSource==nil&&
        p.ownedV7==nil&&p.externalPlan==nil&&p.dependencyCapsuleInput==nil&&
        p.selectedSourceDispositions==nil&&p.privateInitializerPartition==nil&&
        p.privateBoundedValueAppend==nil&&p.privateBoundedValueAppendPhases==nil&&
        p.boundedSpreadAppend==nil&&p.Compiler.heapClasses==""&&
        !p.Compiler.typedIRReadableLocals&&!p.Compiler.typedIRReadableModules
}

func typedIRLocalGenericGraphProgram(p *IRProgram,order []*Package,roots []typedIRRoot)bool{
    if !typedIRLocalGenericOrdinaryProgram(p)||len(order)!=len(p.InitPackages)||len(roots)!=1||
        int(p.Entry)>=len(p.Symbols)||roots[0].Func==nil||len(roots[0].TypeArgs)!=0{return false}
    entry,ok:=p.Symbols[p.Entry].Object.(*types.Func)
    if !ok||entry!=roots[0].Func{return false}
    for j,id:=range p.InitPackages{if order[j]==nil||p.SourcePackage(id)!=order[j]{return false}}
    return true
}

// Authenticate the original local generic TypeSpec, not a candidate
// spelling or a type with the same underlying fields. Only a type
// physically declared in the selected outer generic function body
// itself is in this first ordinary scope; nested closures and methods
// retain their existing behavior.
func(s *typedIRSubstitution) checkedLocalGenericOrigin(origin *types.Named)(*ast.TypeSpec,bool){
    if s==nil||!typedIRLocalGenericOrdinaryProgram(s.localGenericProgram)||s.owner==nil||
        s.owner.Recv!=nil||s.owner.Type==nil||s.owner.Type.TypeParams==nil||s.owner.Body==nil||
        origin==nil||origin.Origin()!=origin||origin.Obj()==nil||origin.Obj().IsAlias()||
        typedIRParamLen(origin.TypeParams())==0||origin.TypeArgs().Len()!=0{return nil,false}
    obj:=origin.Obj()
    if s.templateLocalOwners[obj]!=s.owner||obj.Pkg()==nil||obj.Parent()==obj.Pkg().Scope(){return nil,false}
    if spec:=s.localGenericOrigins[obj];spec!=nil{return spec,true}
    p:=s.localGenericProgram
    source:=p.SourcePackage(p.packageIDs[obj.Pkg()])
    if source==nil||source.Type!=obj.Pkg()||source.Info==nil{return nil,false}
    fn,ok:=source.Info.Defs[s.owner.Name].(*types.Func)
    if !ok||fn==nil||fn.Origin()!=fn{return nil,false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())==0||typedIRParamLen(sig.TypeParams())!=len(s.bindings){return nil,false}
    for j:=0;j<sig.TypeParams().Len();j++{
        actual:=s.bindings[sig.TypeParams().At(j)]
        if actual==nil{return nil,false}
    }
    var found *ast.TypeSpec
    count:=0
    ast.Inspect(s.owner.Body,func(n ast.Node)bool{
        if _,ok:=n.(*ast.FuncLit);ok{return false}
        if spec,ok:=n.(*ast.TypeSpec);ok&&source.Info.Defs[spec.Name]==obj{
            found=spec;count++
        }
        return true
    })
    if count!=1||found==nil||found.TypeParams==nil||
        found.TypeParams.NumFields()!=origin.TypeParams().Len(){return nil,false}
    // The independent inner declaration parameters must be the
    // actual checker binders, distinct from the outer function's.
    at:=0
    for _,field:=range found.TypeParams.List{
        for _,name:=range field.Names{
            if at>=origin.TypeParams().Len()||source.Info.Defs[name]!=origin.TypeParams().At(at).Obj(){return nil,false}
            for j:=0;j<sig.TypeParams().Len();j++{if origin.TypeParams().At(at)==sig.TypeParams().At(j){return nil,false}}
            at++
        }
    }
    if at!=origin.TypeParams().Len(){return nil,false}
    if s.localGenericOrigins==nil{s.localGenericOrigins=map[*types.TypeName]*ast.TypeSpec{}}
    s.localGenericOrigins[obj]=found
    return found,true
}

// Concrete ordinary records and their nonrecursive component types.
// This first scope does not grant an interface, callable, channel,
// native/foreign, opaque, recursive or raw carrier.
func typedIRLocalGenericConcrete(p *IRProgram,t types.Type,active map[types.Type]bool)bool{
    if p==nil||t==nil{return false}
    t=types.Unalias(t)
    if active[t]{return false}
    active[t]=true;defer delete(active,t)
    switch x:=t.(type){
    case *types.Basic:
        return x.Kind()!=types.UnsafePointer&&x.Info()&types.IsUntyped==0&&
            x.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)!=0
    case *types.Named:
        if x.Obj()==nil||x.Obj().Pkg()==nil||p.packageIDs[x.Obj().Pkg()]==0||
            typedIRParamLen(x.TypeParams())!=x.TypeArgs().Len()||x.NumMethods()!=0{return false}
        for j:=0;j<x.TypeArgs().Len();j++{if !typedIRLocalGenericConcrete(p,x.TypeArgs().At(j),active){return false}}
        return typedIRLocalGenericConcrete(p,x.Underlying(),active)
    case *types.Pointer:return typedIRLocalGenericConcrete(p,x.Elem(),active)
    case *types.Slice:return typedIRLocalGenericConcrete(p,x.Elem(),active)
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{
            field:=x.Field(j)
            if field==nil||field.Name()=="_"||field.Embedded()||!typedIRLocalGenericConcrete(p,field.Type(),active){return false}
        }
        return true
    }
    return false
}

func(s *typedIRSubstitution) localParameterizedRecord(x *types.Named)(types.Type,error){
    if x==nil{return nil,fmt.Errorf("missing actual local generic record")}
    origin:=x.Origin()
    if origin==nil||origin.Obj()==nil{return nil,fmt.Errorf("missing original local generic record identity")}
    spec,ok:=s.checkedLocalGenericOrigin(origin)
    if !ok||spec==nil||x==origin||x.TypeArgs().Len()==0||
        x.TypeArgs().Len()!=origin.TypeParams().Len()||x.Obj()!=origin.Obj(){
        return nil,fmt.Errorf("generic local type with its own type parameters is not yet lowered: %s",origin.Obj().Name())
    }
    if _,ok:=origin.Underlying().(*types.Struct);!ok{
        return nil,fmt.Errorf("local generic nominal requires an ordinary record: %s",origin.Obj().Name())
    }
    // Resolve type arguments before constructing a tuple row, but
    // still refuse recursion in that argument graph. This initial
    // ordinary family does not expand a nested occurrence of the
    // same source local generic origin (even with a different tuple).
    obj:=origin.Obj()
    if s.localGenericActive==nil{s.localGenericActive=map[*types.TypeName]bool{}}
    if s.localGenericActive[obj]{return nil,fmt.Errorf("recursive local generic record expansion is not yet lowered: %s",obj.Name())}
    s.localGenericActive[obj]=true;defer delete(s.localGenericActive,obj)
    // go/types already instantiated the inner source type argument
    // bindings. Substitute their actual outer lexical arguments, and
    // independently require a finite concrete ordinary argument shape.
    args:=make([]types.Type,x.TypeArgs().Len())
    for j:=range args{
        actual,err:=s.Type(x.TypeArgs().At(j))
        if err!=nil{return nil,err}
        if !typedIRLocalGenericConcrete(s.localGenericProgram,actual,map[types.Type]bool{}){
            return nil,fmt.Errorf("unproved concrete local generic record type argument: %s",origin.Obj().Name())
        }
        args[j]=actual
    }
    if s.localGenericRows==nil{s.localGenericRows=map[*types.TypeName][]*typedIRLocalGenericRecord{}}
    for _,row:=range s.localGenericRows[obj]{
        if row==nil{return nil,fmt.Errorf("missing local generic record instance row")}
        if !typedIRSameArgs(row.args,args){continue}
        if row.building||row.concrete==nil{
            return nil,fmt.Errorf("recursive local generic record expansion is not yet lowered: %s",obj.Name())
        }
        // Distinct source instantiations (e.g. Cell[A] and Cell[int])
        // may converge under the actual outer arguments. Rejoin the
        // same underlying substituted record rather than infer identity
        // from an underlying record alone.
        underlying,err:=s.Type(x.Underlying())
        if err!=nil{return nil,err}
        if !types.Identical(underlying,row.concrete.Underlying()){
            return nil,fmt.Errorf("different underlying record for the same actual local generic argument tuple: %s",obj.Name())
        }
        return row.concrete,nil
    }
    row:=&typedIRLocalGenericRecord{args:append([]types.Type{},args...),building:true}
    s.localGenericRows[obj]=append(s.localGenericRows[obj],row)
    completed:=false
    defer func(){
        if completed{return}
        rows:=s.localGenericRows[obj]
        for j,r:=range rows{
            if r==row{
                s.localGenericRows[obj]=append(rows[:j],rows[j+1:]...)
                break
            }
        }
    }()
    // No unfinished concrete type is placed in the memo. A recursive
    // source expansion reaches the building row and is refused.
    underlying,err:=s.Type(x.Underlying())
    if err!=nil{return nil,err}
    record,ok:=underlying.(*types.Struct)
    if !ok||!typedIRLocalGenericConcrete(s.localGenericProgram,record,map[types.Type]bool{}){
        return nil,fmt.Errorf("unproved concrete local generic record storage: %s",obj.Name())
    }
    actualName:=types.NewTypeName(obj.Pos(),obj.Pkg(),obj.Name(),nil)
    if s.localGenericNominals==nil||s.localGenericNominals[actualName]{
        return nil,fmt.Errorf("missing or duplicate actual local generic graph identity")
    }
    row.concrete=types.NewNamed(actualName,record,nil)
    // Publish only a completed nominal, in this exact ordinary
    // graph's identity set, before any caller can intern an actual
    // callee argument that contains it.
    s.localGenericNominals[actualName]=true
    row.building=false
    completed=true
    return row.concrete,nil
}

// A checked local generic declaration is type-only in the selected
// concrete outer function. Its raw, uninstantiated checker type is not
// a storage TypeID. All reached concrete uses still follow ordinary
// actual type substitution and lowering.
func(l *irASTLower) localGenericDeclarationTypeOnly(spec *ast.TypeSpec)bool{
    if l==nil||spec==nil||spec.Name==nil||spec.TypeParams==nil||l.binding==nil||l.fn==nil||
        l.fn.Closure!=0||l.fn.Decl==nil||l.fn.Receiver!=0||l.binding.Graph==nil||l.binding.Program!=l.program||
        l.binding.Graph.localGenericProgram!=l.program||!typedIRLocalGenericOrdinaryProgram(l.program){return false}
    inst:=l.binding.Graph.Instance(l.fn.Instance)
    if inst==nil||inst.Decl!=l.fn.Decl||inst.Package!=l.p||inst.sub==nil||inst.sub.localGenericProgram!=l.program{return false}
    obj,ok:=l.p.Info.Defs[spec.Name].(*types.TypeName)
    if !ok||obj==nil||obj.IsAlias(){return false}
    named,ok:=obj.Type().(*types.Named)
    if !ok||named.Origin()!=named||named.Obj()!=obj{return false}
    checked,ok:=inst.sub.checkedLocalGenericOrigin(named)
    return ok&&checked==spec
}


// These predicates recognize the newly materialized checker nominal
// identities only. Ordinary unrelated existing types and operations
// keep their current behavior.
func typedIRLocalGenericContains(t types.Type,nominals map[*types.TypeName]bool,seen map[types.Type]bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    if seen[t]{return false};seen[t]=true
    visit:=func(x types.Type)bool{return typedIRLocalGenericContains(x,nominals,seen)}
    tuple:=func(x *types.Tuple)bool{
        if x==nil{return false}
        for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
        return false
    }
    switch x:=t.(type){
    case *types.Named:
        if nominals[x.Obj()]{return true}
        for j:=0;j<x.TypeArgs().Len();j++{if visit(x.TypeArgs().At(j)){return true}}
        if visit(x.Underlying()){return true}
        for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}}
    case *types.Pointer:return visit(x.Elem())
    case *types.Slice:return visit(x.Elem())
    case *types.Array:return visit(x.Elem())
    case *types.Map:return visit(x.Key())||visit(x.Elem())
    case *types.Chan:return visit(x.Elem())
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
    case *types.Signature:
        if x.Recv()!=nil&&visit(x.Recv().Type()){return true}
        if tuple(x.Params())||tuple(x.Results()){return true}
        for _,list:=range []*types.TypeParamList{x.TypeParams(),x.RecvTypeParams()}{
            if list!=nil{for j:=0;j<list.Len();j++{if visit(list.At(j)){return true}}}
        }
    case *types.Tuple:return tuple(x)
    case *types.Interface:
        x.Complete()
        for j:=0;j<x.NumEmbeddeds();j++{if visit(x.EmbeddedType(j)){return true}}
        for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}}
    case *types.TypeParam:return visit(x.Constraint())
    case *types.Union:
        for j:=0;j<x.Len();j++{if visit(x.Term(j).Type()){return true}}
    }
    return false
}

// Keep the exact source-origin recursion boundary ahead of memo
// lookup. A previously completed type, or a containing warm type,
// must not bypass an active same-origin expansion.
func(s *typedIRSubstitution) activeLocalGenericExpansion(t types.Type)error{
    if len(s.localGenericActive)==0{return nil}
    for obj,active:=range s.localGenericActive{
        if !active||obj==nil{continue}
        typesByOrigin:=map[*types.TypeName]bool{obj:true}
        for _,row:=range s.localGenericRows[obj]{
            if row!=nil&&row.concrete!=nil&&row.concrete.Obj()!=nil{typesByOrigin[row.concrete.Obj()]=true}
        }
        if typedIRLocalGenericContains(t,typesByOrigin,map[types.Type]bool{}){
            return fmt.Errorf("recursive local generic record expansion is not yet lowered")
        }
    }
    return nil
}

const typedIRLocalGenericStorageRefusal = "local generic record requires proven ordinary local storage"

// The final IR storage validator is deliberately not the first escape
// fence. A caller-specific nominal passed as an actual type argument
// could mint new specialization keys indefinitely during expansion.
// Check the exact graph-local completed identities before callee
// lookup, signature construction or instance insertion.
func(q *typedIRInstanceGraph) localGenericCalleeArgument(t types.Type)error{
    if q==nil||q.localGenericProgram==nil{return nil}
    if q.localGenericNominals==nil||!typedIRLocalGenericOrdinaryProgram(q.localGenericProgram){
        return fmt.Errorf("missing actual ordinary local generic graph identity set")
    }
    if len(q.localGenericNominals)!=0&&typedIRLocalGenericContains(t,q.localGenericNominals,map[types.Type]bool{}){
        return fmt.Errorf("%s: type argument escapes the original outer instance before callee interning",typedIRLocalGenericStorageRefusal)
    }
    return nil
}


// A newly materialized local generic nominal has exact checker
// identity, but this initial scope does not grant runtime type-name
// observation, dynamic dispatch or foreign/code-ownership escape.
// Check the actual final ordinary operations, including nominal
// containment in a record or synthetic IR carrier. No unrelated type
// or operation is affected when the new row set is empty.
func validateTypedIRLocalGenericStorage(p *IRProgram,b *typedIRInstanceBindings)error{
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.localGenericProgram==nil{return nil}
    if b.Graph.localGenericProgram!=p||!typedIRLocalGenericOrdinaryProgram(p){
        return fmt.Errorf("different actual ordinary local generic storage graph")
    }
    graph:=b.Graph
    nominals:=map[*types.TypeName]bool{}
    for _,inst:=range graph.Instances(){
        if inst==nil||inst.sub==nil{continue}
        for obj,rows:=range inst.sub.localGenericRows{
            if obj==nil||inst.sub.localGenericProgram!=p{return fmt.Errorf("different actual local generic record row owner")}
            for _,row:=range rows{
                if row==nil||row.building||row.concrete==nil||row.concrete.Obj()==nil||nominals[row.concrete.Obj()]{
                    return fmt.Errorf("incomplete or duplicate actual local generic nominal row")
                }
                nominals[row.concrete.Obj()]=true
            }
        }
    }
    if graph.localGenericNominals==nil||len(graph.localGenericNominals)!=len(nominals){
        return fmt.Errorf("different actual local generic graph identity census")
    }
    for obj:=range nominals{
        if !graph.localGenericNominals[obj]{return fmt.Errorf("missing actual completed local generic graph identity")}
    }
    // Layout observations can disappear during the ordinary constant
    // lowering, including when no concrete record row was materialized.
    // Use checked original declarations, not the set of completed rows.
    byOwner:=map[*ast.FuncDecl][]*types.TypeName{}
    for obj,owner:=range graph.templateLocalOwners{
        if obj!=nil&&owner!=nil{byOwner[owner]=append(byOwner[owner],obj)}
    }
    for _,inst:=range graph.Instances(){
        if inst==nil||inst.Decl==nil||inst.Decl.Body==nil||inst.Package==nil||inst.Package.Info==nil||inst.sub==nil||inst.sub.localGenericProgram!=p{continue}
        rawOrigins:=map[*types.TypeName]bool{}
        for _,obj:=range byOwner[inst.Decl]{
            if inst.sub.templateLocalOwners[obj]!=inst.Decl{continue}
            original,ok:=obj.Type().(*types.Named)
            if !ok||original.Origin()!=original||typedIRParamLen(original.TypeParams())==0{continue}
            if _,ok:=inst.sub.checkedLocalGenericOrigin(original);ok{rawOrigins[obj]=true}
        }
        if len(rawOrigins)==0{continue}
        observes:=func(t types.Type)bool{return typedIRLocalGenericContains(t,rawOrigins,map[types.Type]bool{})}
        info:=inst.Package.Info
        var failure error
        var checkQuery func(*ast.CallExpr,typedIRGoLayoutOp)
        scanBoundQueries:=func(expr ast.Expr,checked bool){
            if expr==nil||failure!=nil{return}
            ast.Inspect(expr,func(raw ast.Node)bool{
                if failure!=nil{return false}
                if _,ok:=raw.(*ast.FuncLit);ok{return false}
                call,ok:=raw.(*ast.CallExpr)
                if !ok{return true}
                kind,layout:=typedIRGoLayoutCall(inst.Package,call)
                if !layout{return true}
                if !checked{
                    failure=irUnsupported(p.SpanNode(call),"unproved checked compile-time layout bound")
                }else{checkQuery(call,kind)}
                return false
            })
        }
        var scanCheckedBounds func(ast.Node)
        scanCheckedBounds=func(root ast.Node){
            if root==nil||failure!=nil{return}
            ast.Inspect(root,func(node ast.Node)bool{
                if failure!=nil{return false}
                if literal,ok:=node.(*ast.FuncLit);ok{
                    // A function body's values do not determine its
                    // result layout. Only its declared result types
                    // can contribute checked source type syntax.
                    if literal.Type!=nil&&literal.Type.Results!=nil{scanCheckedBounds(literal.Type.Results)}
                    return false
                }
                if expr,ok:=node.(ast.Expr);ok{
                    tv,exists:=info.Types[expr]
                    if exists&&tv.IsType()&&tv.Type!=nil{
                        // Fixed-size descriptors do not charge their
                        // referents. Do not mistake an array bound in
                        // a pointee or other descriptor payload for
                        // the containing aggregate's physical layout.
                        switch types.Unalias(tv.Type).Underlying().(type){
                        case *types.Pointer,*types.Slice,*types.Map,*types.Chan,*types.Signature,*types.Interface:
                            return false
                        }
                    }
                }
                array,ok:=node.(*ast.ArrayType)
                if !ok{return true}
                // A constant nested layout observation can disappear
                // into a checked array's numeric length. Authenticate
                // the type syntax and the exact checker constant.
                if array.Len!=nil{
                    if _,inferred:=array.Len.(*ast.Ellipsis);!inferred{
                        tv,exists:=info.Types[array]
                        bound:=info.Types[array.Len]
                        checked:=false
                        if exists&&tv.IsType()&&tv.Type!=nil&&bound.Value!=nil{
                            if actual,ok:=types.Unalias(tv.Type).Underlying().(*types.Array);ok{
                                value,exact:=constant.Int64Val(constant.ToInt(bound.Value))
                                checked=exact&&value==actual.Len()
                            }
                        }
                        scanBoundQueries(array.Len,checked)
                    }
                }
                scanCheckedBounds(array.Elt)
                return false
            })
        }
        // For an ellipsis array literal, the checked length depends on
        // the greatest element index, including the unkeyed run after
        // an explicit key. Authenticate that actual constant index
        // sequence without inspecting element values or smaller keys.
        scanInferredArray:=func(lit *ast.CompositeLit){
            syntax,ok:=ast.Unparen(lit.Type).(*ast.ArrayType)
            if !ok||syntax.Len==nil{return}
            if _,ok:=syntax.Len.(*ast.Ellipsis);!ok{return}
            raw:=info.TypeOf(lit)
            tv,exists:=info.Types[syntax]
            if raw==nil||!exists||!tv.IsType()||tv.Type==nil||!types.Identical(tv.Type,raw){
                failure=irUnsupported(p.SpanNode(lit),"unproved checked inferred array layout");return
            }
            actual,ok:=types.Unalias(raw).Underlying().(*types.Array)
            if !ok{failure=irUnsupported(p.SpanNode(lit),"unproved checked inferred array layout");return}
            next,maxIndex:=int64(0),int64(-1)
            var runKey,maxKey ast.Expr
            for _,element:=range lit.Elts{
                index:=next
                if keyed,ok:=element.(*ast.KeyValueExpr);ok{
                    bound:=info.Types[keyed.Key]
                    if bound.Value==nil{failure=irUnsupported(p.SpanNode(lit),"unproved checked inferred array key");return}
                    value,exact:=constant.Int64Val(constant.ToInt(bound.Value))
                    if !exact{failure=irUnsupported(p.SpanNode(lit),"unproved checked inferred array key");return}
                    index=value;runKey=keyed.Key
                }
                if index<0||index>=actual.Len(){
                    failure=irUnsupported(p.SpanNode(lit),"different checked inferred array length");return
                }
                if index>maxIndex{maxIndex=index;maxKey=runKey}
                next=index+1
            }
            if maxIndex+1!=actual.Len(){
                failure=irUnsupported(p.SpanNode(lit),"different checked inferred array maximum");return
            }
            scanBoundQueries(maxKey,true)
        }
        // A checked named call with an identical original result type
        // has fixed source type provenance: unevaluated arguments do
        // not determine its layout. A generic result whose original
        // type differs from the actual result does not obtain this
        // proof merely from the instantiated signature.
        fixedCallResult:=func(call *ast.CallExpr,actual types.Type)bool{
            if actual==nil{return false}
            callType:=info.TypeOf(call.Fun)
            if callType==nil{return false}
            sig,ok:=types.Unalias(callType).Underlying().(*types.Signature)
            if !ok||sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),actual){return false}
            fun:=ast.Unparen(call.Fun)
            var explicit bool
            switch indexed:=fun.(type){
            case *ast.IndexExpr:fun=ast.Unparen(indexed.X);explicit=true
            case *ast.IndexListExpr:fun=ast.Unparen(indexed.X);explicit=true
            }
            var identifier *ast.Ident
            var fn *types.Func
            switch x:=fun.(type){
            case *ast.Ident:
                identifier=x;fn,_=info.Uses[x].(*types.Func)
            case *ast.SelectorExpr:
                identifier=x.Sel
                if selection:=info.Selections[x];selection!=nil{fn,_=selection.Obj().(*types.Func)}else{fn,_=info.Uses[x.Sel].(*types.Func)}
            }
            if fn==nil||identifier==nil{return false}
            if explicit{
                selected,ok:=info.Instances[identifier]
                if !ok||selected.Type==nil||!types.Identical(selected.Type,callType){return false}
            }
            origin:=fn.Origin()
            if origin==nil{return false}
            original,ok:=origin.Type().(*types.Signature)
            if !ok||original.Results().Len()!=1||!types.Identical(original.Results().At(0).Type(),actual){return false}
            if decl,ok:=graph.decls[origin];ok{
                if decl.p==nil||decl.p.Info==nil||decl.decl==nil||decl.p.Info.Defs[decl.decl.Name]!=origin{return false}
            }
            return true
        }
        scanOperandBounds:=func(expr ast.Expr,layoutType types.Type){
            if expr==nil||layoutType==nil||failure!=nil{return}
            // A scalar or fixed descriptor result has no array-bound
            // layout provenance. Unrelated arguments or unevaluated
            // bodies cannot change that checked result layout.
            switch types.Unalias(layoutType).Underlying().(type){
            case *types.Array,*types.Struct:
            default:return
            }
            actual:=info.TypeOf(expr)
            exact:=func(root ast.Expr)bool{
                if root==nil||actual==nil{return false}
                tv,ok:=info.Types[root]
                return ok&&tv.IsType()&&tv.Type!=nil&&types.Identical(tv.Type,actual)
            }
            scanExact:=func(root ast.Expr){
                // Only the Offsetof root can ask for an aggregate
                // layout from an already checked pointer expression.
                // Authenticate that one direct source type projection;
                // nested descriptor fields still stop traversal.
                if actual!=nil{
                    if ptr,ok:=types.Unalias(actual).Underlying().(*types.Pointer);ok&&types.Identical(ptr.Elem(),layoutType){
                        if star,ok:=ast.Unparen(root).(*ast.StarExpr);ok{
                            tv,exists:=info.Types[star.X]
                            if exists&&tv.IsType()&&tv.Type!=nil&&types.Identical(tv.Type,layoutType){
                                scanCheckedBounds(star.X);return
                            }
                        }
                        // A nonexplicit pointee type is established
                        // elsewhere in checked source; preserve the
                        // bounded conservative type-syntax check.
                    }
                }
                scanCheckedBounds(root)
            }
            switch operand:=ast.Unparen(expr).(type){
            case *ast.CompositeLit:
                if exact(operand.Type){
                    scanInferredArray(operand)
                    scanExact(operand.Type);return
                }
            case *ast.CallExpr:
                // A type conversion's target expression is the
                // actual result type. An immediately written
                // function's result type is similarly explicit.
                if exact(operand.Fun){scanExact(operand.Fun);return}
                if literal,ok:=ast.Unparen(operand.Fun).(*ast.FuncLit);ok&&literal.Type!=nil&&literal.Type.Results!=nil{
                    if sig,ok:=info.TypeOf(literal).(*types.Signature);ok&&sig.Results().Len()==1&&
                        types.Identical(sig.Results().At(0).Type(),actual)&&len(literal.Type.Results.List)==1{
                        result:=literal.Type.Results.List[0].Type
                        if exact(result){scanExact(result);return}
                    }
                }
                if fixedCallResult(operand,actual){return}
            }
            // No unique explicit or fixed checked result-type
            // provenance was proved. Conservatively inspect checked
            // type-level bounds in the aggregate operand, not bodies.
            scanCheckedBounds(expr)
        }
        checkQuery=func(call *ast.CallExpr,kind typedIRGoLayoutOp){
            if failure!=nil||len(call.Args)!=1{return}
            observed:=false
            switch kind{
            case typedIRGoSizeof,typedIRGoAlignof:
                operandType:=info.TypeOf(call.Args[0])
                observed=observes(operandType)
                if !observed{scanOperandBounds(call.Args[0],operandType)}
            case typedIRGoOffsetof:
                if sel,ok:=ast.Unparen(call.Args[0]).(*ast.SelectorExpr);ok{
                    if selection:=info.Selections[sel];selection!=nil&&selection.Kind()==types.FieldVal{
                        current:=selection.Recv()
                        receiver:=current
                        observed=observes(current)
                        for _,ordinal:=range selection.Index(){
                            if current==nil{break}
                            if ptr,ok:=types.Unalias(current).(*types.Pointer);ok{current=ptr.Elem()}
                            record,ok:=types.Unalias(current).Underlying().(*types.Struct)
                            if !ok||ordinal<0||ordinal>=record.NumFields(){break}
                            current=record.Field(ordinal).Type()
                            observed=observed||observes(current)
                        }
                        if !observed&&receiver!=nil{
                            layoutReceiver:=receiver
                            if ptr,ok:=types.Unalias(receiver).Underlying().(*types.Pointer);ok{layoutReceiver=ptr.Elem()}
                            scanOperandBounds(sel.X,layoutReceiver)
                        }
                    }
                }
            }
            if observed&&failure==nil{failure=irUnsupported(p.SpanNode(call),typedIRLocalGenericStorageRefusal)}
        }
        ast.Inspect(inst.Decl.Body,func(n ast.Node)bool{
            if failure!=nil{return false}
            call,ok:=n.(*ast.CallExpr)
            if !ok{return true}
            kind,layout:=typedIRGoLayoutCall(inst.Package,call)
            if !layout{return true}
            checkQuery(call,kind)
            // No runtime expression or function body is evaluated by
            // an observed Go layout query.
            return false
        })
        if failure!=nil{return failure}
    }
    if len(nominals)==0{return nil}
    goContains:=func(t types.Type)bool{return typedIRLocalGenericContains(t,nominals,map[types.Type]bool{})}
    for _,inst:=range graph.Instances(){
        if inst==nil{return fmt.Errorf("missing actual selected generic instance")}
        for _,arg:=range inst.Args{if goContains(arg){return fmt.Errorf("%s: type argument escapes the original outer instance",typedIRLocalGenericStorageRefusal)}}
    }
    contains:=map[IRTypeID]bool{}
    for _,t:=range p.Types[1:]{if goContains(t.Go){contains[t.ID]=true}}
    // Actual synthetic carrier links must also be observed even when
    // their own Go type is absent. Reverse closure is monotonic.
    for changed:=true;changed;{
        changed=false
        for _,t:=range p.Types[1:]{
            if contains[t.ID]{continue}
            links:=[]IRTypeID{t.Underlying,t.Elem,t.Key,t.Receiver,t.RangeSource,t.RangeKey,t.RangeValue}
            links=append(links,t.Params...);links=append(links,t.Results...)
            for _,field:=range t.Fields{links=append(links,field.Type)}
            for _,id:=range links{if contains[id]{contains[t.ID]=true;changed=true;break}}
        }
    }
    ordinary:=func(id IRTypeID)bool{
        return id!=0&&int(id)<len(p.Types)&&typedIRLocalGenericConcrete(p,p.Types[id].Go,map[types.Type]bool{})
    }
    symType:=func(id IRSymbolID)IRTypeID{
        if id==0||int(id)>=len(p.Symbols){return 0}
        return p.Symbols[id].Type
    }
    locals:=map[IRSymbolID]bool{}
    for _,f:=range p.Functions{
        if f==nil{return fmt.Errorf("missing actual local generic storage frame")}
        for _,id:=range f.Locals{if contains[symType(id)]{locals[id]=true}}
    }
    for _,symbol:=range p.Symbols[1:]{
        if !contains[symbol.Type]{continue}
        if symbol.Kind==IRSymbolType&&!symbol.External&&ordinary(symbol.Type){continue}
        if symbol.Kind!=IRSymbolVar||symbol.Global||symbol.External||!locals[symbol.ID]||!ordinary(symbol.Type){
            return irUnsupported(symbol.Span,typedIRLocalGenericStorageRefusal)
        }
    }
    for _,f:=range p.Functions{
        if contains[f.Signature]||contains[symType(f.Receiver)]{return irUnsupported(p.SpanNode(f.Body),typedIRLocalGenericStorageRefusal)}
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
            for _,id:=range group{if contains[symType(id)]{return irUnsupported(p.Symbols[id].Span,typedIRLocalGenericStorageRefusal)}}
        }
        valueType:=func(id IRValueID)IRTypeID{if id==0||int(id)>=len(f.Values){return 0};return f.Values[id].Type}
        touches:=false
        for _,v:=range f.Values[1:]{
            if contains[v.Type]{
                touches=true
                if !ordinary(v.Type){return irUnsupported(v.Span,typedIRLocalGenericStorageRefusal)}
            }
        }
        derived:=map[IRPlaceID]bool{}
        for _,place:=range f.Places[1:]{
            if contains[place.Type]&&!ordinary(place.Type){return irUnsupported(place.Span,typedIRLocalGenericStorageRefusal)}
            if contains[place.Type]||contains[valueType(place.Base)]||derived[place.Parent]{
                touches=true
                derived[place.ID]=true
            }
        }
        if touches&&(f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||f.Decl==nil){
            return irUnsupported(p.SpanNode(f.Body),typedIRLocalGenericStorageRefusal)
        }
        for _,bb:=range f.Blocks[1:]{
            for _,i:=range bb.Instrs{
                affected:=contains[i.Type]||contains[symType(i.Symbol)]||contains[valueType(i.Callee)]||contains[i.DeclaringReceiver]
                for _,group:=range [][]IRValueID{i.Inputs,i.Results}{
                    for _,v:=range group{affected=affected||contains[valueType(v)]}
                }
                for _,place:=range i.Places{affected=affected||derived[place]}
                for _,c:=range i.SelectCases{affected=affected||contains[valueType(c.Channel)]||contains[valueType(c.Send)]}
                if !affected{continue}
                switch i.Op{
                case IRDeclare,IRZero,IRLoad,IRStore,IRComposite:
                    // Existing independently checked ordinary storage.
                default:
                    return irUnsupported(i.Span,typedIRLocalGenericStorageRefusal)
                }
            }
            for _,v:=range bb.Term.Inputs{if contains[valueType(v)]{return irUnsupported(bb.Term.Span,typedIRLocalGenericStorageRefusal)}}
        }
    }
    return nil
}
