package compiler

// Ordinary local generic record identities. A local nominal belongs
// to its original lexical declaration and its concrete enclosing
// function instance. An independent inner type argument tuple
// chooses a further concrete nominal within that same instance.

import (
    "fmt"
    "go/ast"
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
// Each exact concrete shape traversal has two separate states.
// Completed successes are reusable within that traversal, while an
// edge to an active type is still rejected. A shared acyclic named
// type graph does not expand once for every incoming path.
type typedIRLocalGenericConcreteTraversal struct{
    program *IRProgram
    active map[types.Type]bool
    complete map[types.Type]bool
    expanded int
    layout *typedIRGoLayoutMemo
}

func newTypedIRLocalGenericConcreteTraversal(p *IRProgram,active map[types.Type]bool,layout ...*typedIRGoLayoutMemo)*typedIRLocalGenericConcreteTraversal{
    if active==nil{active=map[types.Type]bool{}}
    var memo *typedIRGoLayoutMemo
    if len(layout)==1{memo=layout[0]}
    if p!=nil{memo=typedIRGoLayoutMemoFor(p.GoSizes,memo)}
    return &typedIRLocalGenericConcreteTraversal{program:p,active:active,complete:map[types.Type]bool{},layout:memo}
}

func typedIRLocalGenericConcrete(p *IRProgram,t types.Type,active map[types.Type]bool,layout ...*typedIRGoLayoutMemo)bool{
    return newTypedIRLocalGenericConcreteTraversal(p,active,layout...).visit(t)
}

func(v *typedIRLocalGenericConcreteTraversal) visit(t types.Type)(accepted bool){
    if v==nil||v.program==nil||t==nil{return false}
    p:=v.program
    t=types.Unalias(t)
    if v.active[t]{return false}
    if v.complete[t]{return true}
    v.expanded++
    v.active[t]=true
    defer func(){
        delete(v.active,t)
        if accepted{v.complete[t]=true}
    }()
    switch x:=t.(type){
    case *types.Basic:
        return x.Kind()!=types.UnsafePointer&&x.Info()&types.IsUntyped==0&&
            x.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)!=0
    case *types.Named:
        if x.Obj()==nil||x.Obj().Pkg()==nil||p.packageIDs[x.Obj().Pkg()]==0||
            typedIRParamLen(x.TypeParams())!=x.TypeArgs().Len()||x.NumMethods()!=0{return false}
        for j:=0;j<x.TypeArgs().Len();j++{if !v.visit(x.TypeArgs().At(j)){return false}}
        return v.visit(x.Underlying())
    case *types.Pointer:return v.visit(x.Elem())
    case *types.Slice:return v.visit(x.Elem())
    case *types.Array:
        // Existing ordinary fixed-array value storage, including its
        // element-wise value copy and indexed Place. Admit only a
        // positive checked extent with a concrete finite component
        // and a valid selected Go target layout.
        return x.Len()>0&&v.visit(x.Elem())&&v.layout!=nil&&v.layout.sizeof(x)>=0
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{
            field:=x.Field(j)
            if field==nil||field.Name()=="_"||field.Embedded()||!v.visit(field.Type()){return false}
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
        if !typedIRLocalGenericConcrete(s.localGenericProgram,actual,map[types.Type]bool{},s.localGenericLayoutMemo){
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
    if !ok||!typedIRLocalGenericConcrete(s.localGenericProgram,record,map[types.Type]bool{},s.localGenericLayoutMemo){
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
    // Canonical Go layout observations are source metadata, not
    // runtime nominal identity or Rust representation observations.
    // The existing complete layout-only unsafe source import census
    // remains authoritative (including unevaluated operands). Direct
    // canonical layout values in the ordinary graph use the shared
    // checker/target-size route; folded checker constants retain their
    // exact source type/value. The following validation still fences
    // every actual local nominal storage/escape operation.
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
        return id!=0&&int(id)<len(p.Types)&&typedIRLocalGenericConcrete(p,p.Types[id].Go,map[types.Type]bool{},graph.localGenericLayoutMemo)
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
