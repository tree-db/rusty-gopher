package compiler

// Explicit ordinary library []byte,error return boundary. The public
// Rust result preserves both Go results. Only direct return alternatives
// whose error is canonical nil or an actual immutable initialized
// text-error singleton are admitted. No arbitrary Go error interface
// or dynamic equality/formatting capability crosses the boundary.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "sort"
    "slices"
    "strings"
)

type typedIRInitializedLibraryErrorRoot struct {
    Package,Variable string
    Symbol IRSymbolID
    Initializer IRSpan
    origin *types.Var
}
type typedIRInitializedLibraryErrorReturn struct {
    Source IRSpan
    Block IRBlockID
    ErrorValue IRValueID
    Root IRSymbolID // zero denotes actual canonical nil
}
type typedIRInitializedLibraryErrorTupleScope struct {
    roots []typedIRInitializedLibraryErrorRoot
    returns map[IRSymbolID][]typedIRInitializedLibraryErrorReturn
    flow *typedIRInitializedLibraryErrorFlow
}

func typedIRInitializedLibraryErrorTupleSignature(sig *types.Signature)bool{
    if sig==nil||sig.Results().Len()!=2{return false}
    first,second:=sig.Results().At(0),sig.Results().At(1)
    return first.Name()==""&&second.Name()==""&&typedIRInitializedLibraryByteSlice(first.Type())&&
        types.Identical(second.Type(),types.Universe.Lookup("error").Type())
}

func typedIRInitializedLibraryErrorReturnObject(expr ast.Expr,info *types.Info)types.Object{
    switch x:=ast.Unparen(expr).(type){
    case *ast.Ident:return info.Uses[x]
    case *ast.SelectorExpr:
        // Package-qualified original variable, not a field selector.
        if info.Selections[x]!=nil{return nil}
        pkg,ok:=ast.Unparen(x.X).(*ast.Ident);if !ok{return nil}
        if _,ok=info.Uses[pkg].(*types.PkgName);!ok{return nil}
        return info.Uses[x.Sel]
    }
    return nil
}

func typedIRInitializedLibraryDirectErrorTupleFor(p *IRProgram,roots []typedIRInitializedLibraryRoot,constructors *typedIRSelectedTextErrorCalls)(*typedIRInitializedLibraryErrorTupleScope,error){
    selected:=[]typedIRInitializedLibraryRoot{}
    for _,row:=range roots{if row.ByteErrorTuple{selected=append(selected,row)}}
    return typedIRInitializedLibraryDirectErrorResultsFor(p,selected,constructors,nil)
}

// Only the checked resource factory can request a pointer first result.
// The ordinary byte-result wrapper above cannot set that authority.
type typedIRInitializedLibraryResourceFactoryErrorSource struct {
    root typedIRInitializedLibraryResourceRoot
    pointer *types.Pointer
    nominal *types.Named
}
func typedIRInitializedLibraryDirectErrorResultsFor(p *IRProgram,selected []typedIRInitializedLibraryRoot,constructors *typedIRSelectedTextErrorCalls,factory *typedIRInitializedLibraryResourceFactoryErrorSource)(*typedIRInitializedLibraryErrorTupleScope,error){
    fail:=func(detail string)(*typedIRInitializedLibraryErrorTupleScope,error){return nil,fmt.Errorf("unproved actual initialized library byte/error result: %s",detail)}
    if len(selected)==0{return nil,nil}
    if factory!=nil&&(len(selected)!=1||factory.pointer==nil||factory.nominal==nil||!factory.root.PointerErrorPair||
        !types.Identical(types.Unalias(factory.pointer.Elem()),factory.nominal)){
        return fail("actual unique checked resource pointer/error factory")
    }
    if p==nil{return fail("actual initialized library program")}
    if factory!=nil&&constructors==nil{return fail("actual initialized singleton constructor proof")}
    var sites []typedIRSelectedTextErrorCallReceipt
    if constructors!=nil{
        if constructors.stock==nil||constructors.stock.program!=p{return fail("actual initialized singleton constructor proof")}
        if err:=constructors.revalidate(constructors.stock);err!=nil{return nil,err}
        sites=constructors.sites
    }
    byVar:=map[*types.Var]*typedIRSelectedTextErrorInitStore{}
    bySymbol:=map[IRSymbolID]*typedIRSelectedTextErrorInitStore{}
    for _,row:=range sites{
        init:=row.initializer
        if init==nil||init.variable==nil||init.symbol==0||row.site==nil||row.site.caller==nil||
            byVar[init.variable]!=nil||bySymbol[init.symbol]!=nil{return fail("actual distinct local singleton initializer stores")}
        byVar[init.variable],bySymbol[init.symbol]=init,init
    }
    if factory!=nil&&len(byVar)==0{return fail("at least one actual initialized singleton")}
    scope:=&typedIRInitializedLibraryErrorTupleScope{returns:map[IRSymbolID][]typedIRInitializedLibraryErrorReturn{}}
    used:=map[IRSymbolID]bool{}
    for _,row:=range selected{
        f:=row.frame
        if f==nil||p.Function(row.Symbol)!=f||row.origin==nil||f.Decl==nil||f.Body!=f.Decl.Body||
            f.Symbol!=row.Symbol||scope.returns[row.Symbol]!=nil{return fail("same unique actual checked return frame")}
        sig,_:=row.origin.Type().(*types.Signature)
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Info==nil{return fail("actual checked error result source")}
        if factory==nil{
            if !typedIRInitializedLibraryErrorTupleSignature(sig){return fail("exact unnamed checked []byte,error result signature")}
        }else{
            root:=factory.root
            if root.Symbol!=row.Symbol||root.Source!=row.Source||root.Instance!=row.Instance||root.origin!=row.origin||root.frame!=f||
                f.Receiver!=0||!typedIRInitializedLibraryResourceFactoryErrorSignature(sig,factory.pointer){
                return fail("same actual checked unnamed local pointer/error factory signature")
            }
        }
        // Enumerate every checked lexical return in the direct ordinary
        // root body; no nested callable receives this authority.
        returns:=map[IRSpan]*ast.ReturnStmt{}
        valid:=true
        ast.Inspect(f.Body,func(n ast.Node)bool{
            switch x:=n.(type){
            case *ast.FuncLit:valid=false;return false
            case *ast.ReturnStmt:
                span:=p.SpanNode(x)
                if len(x.Results)!=2||returns[span]!=nil{valid=false;return false}
                returns[span]=x
            }
            return valid
        })
        if !valid||len(returns)==0{return fail("all explicit original return alternatives")}
        producers:=map[IRValueID]IRInstr{}
        for _,block:=range f.Blocks[1:]{for _,inst:=range block.Instrs{
            for _,id:=range inst.Results{
                if _,ok:=producers[id];ok{return fail("unique actual error result value producer")}
                producers[id]=inst
            }
        }}
        actual:=[]typedIRInitializedLibraryErrorReturn{}
        for _,block:=range f.Blocks[1:]{
            term:=block.Term;if term.Kind!=IRReturn{continue}
            stmt:=returns[term.Span]
            if stmt==nil||term.UseResultSlots||len(term.Inputs)!=2{return fail("actual return CFG rejoins explicit checked source")}
            delete(returns,term.Span)
            errValue:=term.Inputs[1]
            producer,ok:=producers[errValue]
            if !ok||errValue==0||int(errValue)>=len(f.Values)||f.Values[errValue].Type==0||
                int(f.Values[errValue].Type)>=len(p.Types)||!types.Identical(p.Types[f.Values[errValue].Type].Go,types.Universe.Lookup("error").Type())||
                len(producer.Results)!=1||producer.Results[0]!=errValue||len(producer.Inputs)!=0||
                (producer.Span!=p.SpanNode(stmt.Results[1])&&producer.Span!=p.SpanNode(ast.Unparen(stmt.Results[1]))){
                return fail("same actual typed error return producer and original expression")
            }
            obj:=typedIRInitializedLibraryErrorReturnObject(stmt.Results[1],source.Info)
            var symbol IRSymbolID
            if obj==types.Universe.Lookup("nil"){
                if producer.Op!=IRZero||len(producer.Places)!=0{return fail("actual canonical nil error value")}
            }else{
                variable,_:=obj.(*types.Var)
                init:=byVar[variable]
                if init==nil||producer.Op!=IRLoad||len(producer.Places)!=1{return fail("only actual direct initialized text-error singleton or nil return")}
                placeID:=producer.Places[0]
                if placeID==0||int(placeID)>=len(f.Places){return fail("actual returned singleton global place")}
                place:=f.Places[placeID]
                if place.Kind!=IRPlaceSymbol||place.Symbol!=init.symbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{
                    return fail("actual returned singleton global load")
                }
                symbol=init.symbol;used[symbol]=true
            }
            actual=append(actual,typedIRInitializedLibraryErrorReturn{term.Span,block.ID,errValue,symbol})
        }
        if len(returns)!=0||len(actual)==0{return fail("complete actual checked source/return CFG census")}
        scope.returns[row.Symbol]=actual
    }
    if factory!=nil&&len(used)==0{return fail("no actual selected returned initialized singleton")}
    immutable,err:=typedIRInitializedLibraryImmutableErrorRoots(p,bySymbol,used)
    if err!=nil{return nil,err}
    scope.roots=immutable
    return scope,nil
}

func typedIRInitializedLibraryImmutableErrorRoots(p *IRProgram,bySymbol map[IRSymbolID]*typedIRSelectedTextErrorInitStore,used map[IRSymbolID]bool)([]typedIRInitializedLibraryErrorRoot,error){
    fail:=func(detail string)([]typedIRInitializedLibraryErrorRoot,error){return nil,fmt.Errorf("unproved actual initialized library byte/error result: %s",detail)}
    roots:=[]typedIRInitializedLibraryErrorRoot{}
    // Complete actual lowered reachable ordinary source/initializer graph.
    // For selected original sentinel global slots only: one original
    // initialization store; all other uses must be loads. Address
    // production and any derived place/access invalidate the proof.
    stores:=map[IRSymbolID]int{}
    for _,f:=range p.Functions{
        if f==nil{return fail("complete actual lowered initialized-library frames")}
        places:=map[IRPlaceID]IRSymbolID{}
        for _,place:=range f.Places[1:]{
            if used[place.Symbol]{
                if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{
                    return fail("only actual direct singleton global places")
                }
                places[place.ID]=place.Symbol
            }
        }
        for _,place:=range f.Places[1:]{
            if places[place.Parent]!=0{return fail("no derived singleton global place")}
        }
        for _,block:=range f.Blocks[1:]{for index,inst:=range block.Instrs{
            if used[inst.Symbol]{return fail("unexpected direct singleton global symbol operation")}
            for _,place:=range inst.Places{
                symbol:=places[place]
                if symbol==0{continue}
                if inst.Op==IRLoad&&len(inst.Places)==1{continue}
                init:=bySymbol[symbol]
                if inst.Op!=IRStore||!f.InitOwner||p.Packages[f.Package].InitFunction!=f.Symbol||
                    p.SourcePackage(f.Package)!=init.source||block.ID!=init.block||index!=init.storeIndex||
                    len(inst.Places)!=1||place!=init.place||len(inst.Inputs)!=1||inst.Inputs[0]!=init.value{
                    return fail("immutable returned singleton: unexpected write or address/escape")
                }
                stores[symbol]++
            }
        }}
    }
    for symbol:=range used{
        init:=bySymbol[symbol]
        if stores[symbol]!=1{return fail("actual unique immutable singleton initializer store")}
        roots=append(roots,typedIRInitializedLibraryErrorRoot{init.variable.Pkg().Path(),init.variable.Name(),symbol,p.SpanNode(init.initializer.Rhs),init.variable})
    }
    sort.Slice(roots,func(i,j int)bool{
        a,b:=roots[i],roots[j]
        if a.Package!=b.Package{return a.Package<b.Package}
        return a.Variable<b.Variable
    })
    return roots,nil
}

func typedIRInitializedLibraryErrorTupleScopeSame(a,b *typedIRInitializedLibraryErrorTupleScope)bool{
    if a==nil||b==nil{return a==b}
    if !slices.Equal(a.roots,b.roots)||len(a.returns)!=len(b.returns)||!reflect.DeepEqual(a.flow,b.flow){return false}
    for k,v:=range a.returns{if !slices.Equal(v,b.returns[k]){return false}}
    return true
}

func typedIRInitializedLibraryWriteErrorTuple(e irRustEmitter,root *strings.Builder,row typedIRInitializedLibraryRoot,scope *typedIRInitializedLibraryErrorTupleScope)error{
    if scope==nil||!row.ByteErrorTuple{return fmt.Errorf("missing actual byte/error result proof")}
    root.WriteString("        let (value, error) = result;\n")
    if err:=typedIRInitializedLibraryWriteErrorIdentity(e,root,row.Symbol,scope);err!=nil{return err}
    root.WriteString("        let value = if value.is_nil() { None } else { Some(value.to_vec()) };\n")
    root.WriteString("        let result = (value, error);\n")
    return nil
}

// Classify an actual already sampled checked Go error privately. The
// enclosing selected result boundary keeps the session poisoned until
// error identity and its independent result value are both sampled.
func typedIRInitializedLibraryWriteErrorIdentity(e irRustEmitter,root *strings.Builder,symbol IRSymbolID,scope *typedIRInitializedLibraryErrorTupleScope)error{
    if scope==nil||symbol==0{return fmt.Errorf("missing actual checked result error identity proof")}
    allowed:=map[IRSymbolID]bool{}
    allowNil:=true // preserve the previously qualified direct path exactly
    direct,hasDirect:=scope.returns[symbol]
    if hasDirect{
        if len(direct)==0||scope.flow!=nil&&scope.flow.selected[symbol]!=nil{return fmt.Errorf("missing distinct actual direct byte/error return proof")}
        for _,site:=range direct{if site.Root!=0{allowed[site.Root]=true}}
    }else{
        if scope.flow==nil{return fmt.Errorf("missing actual direct byte/error return proof")}
        allowNil=false
        sites:=scope.flow.selected[symbol]
        if len(sites)==0{return fmt.Errorf("missing actual compositional byte/error return proof")}
        for _,site:=range sites{for _,symbol:=range site.PossibleRoots{
            if symbol==0{allowNil=true}else{allowed[symbol]=true}
        }}
    }
    if allowNil{
        root.WriteString("        let error = if error.is_nil() { None }")
    }else{
        root.WriteString("        let error = if error.is_nil() { panic!(\"nil outside checked Go library error result domain\") }")
    }
    for _,sentinel:=range scope.roots{
        if !allowed[sentinel.Symbol]{continue}
        if sentinel.Symbol==0||int(sentinel.Symbol)>=len(e.p.Symbols)||e.p.Symbols[sentinel.Symbol].Object!=sentinel.origin{
            return fmt.Errorf("different actual returned singleton global symbol")
        }
        for _,value:=range []string{sentinel.Package,sentinel.Variable}{
            if value==""{return fmt.Errorf("missing actual singleton identity label")}
            for _,c:=range value{if c<0x21||c>0x7e{return fmt.Errorf("unsupported non-ASCII public singleton identity label")}}
        }
        // The checked immutable original singleton value remains in
        // the private generated global Place. Compare actual pointer
        // identity in the existing interface runtime, never error text
        // or a synthetic errors.Is invocation. There are no custom
        // callbacks in this admitted return domain.
        fmt.Fprintf(root," else if error.go_equal(&%s.with(|slot| slot.load())).expect(\"Go library error identity\") { Some(GoLibraryErrorClass { package: %q, variable: %q }) }",
            e.symbol(sentinel.Symbol),sentinel.Package,sentinel.Variable)
        delete(allowed,sentinel.Symbol)
    }
    if len(allowed)!=0{return fmt.Errorf("missing actual returned singleton classification")}
    root.WriteString(" else { panic!(\"unclassified Go library error result\") };\n")
    return nil
}

func typedIRInitializedLibraryErrorTupleReceipt(plan *typedIRInitializedLibraryPlan)([]byte,error){
    type exportRow struct{
        Name string
        InputParameters []int
        Returns []typedIRInitializedLibraryErrorReturn
    }
    if plan==nil||plan.errorTupleScope==nil{return nil,fmt.Errorf("missing actual initialized library byte/error receipt")}
    if plan.errorTupleScope.flow!=nil{
        if len(plan.errorTupleScope.returns)!=0{return typedIRInitializedLibraryMixedErrorReceipt(plan)}
        return typedIRInitializedLibraryErrorFlowReceipt(plan)
    }
    exports:=[]exportRow{}
    for _,root:=range plan.roots{if root.ByteErrorTuple{
        exports=append(exports,exportRow{root.Name,append([]int{},root.byteInputParameters...),plan.errorTupleScope.returns[root.Symbol]})
    }}
    receipt:=struct{
        Schema,Status string
        Exports []exportRow
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        PreservesSimultaneousValueAndError,RustOwnedByteCopy,PreservesNilEmpty,ActualErrorIdentity,PublicRawGoErrors bool
    }{"go2rust-initialized-library-byte-error-results/v1","actual_checked_byte_and_initialized_error_identity_result_emission_not_executed",
        exports,plan.errorTupleScope.roots,true,true,true,true,false}
    raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}
