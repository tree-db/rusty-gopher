package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// A fresh ordinary source-only observation of standard maps.Clone.
// The checked instantiated input/output map identity is separate
// from executable provider eligibility. The source distinguishes nil
// and allocated empty maps, independent cloned entry storage, and
// shallow alias identity of pointer-valued entries. It is not run.
func TestTypedIRStockMapsCloneCurrentSourceBoundary(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("ordinary selected maps source profile unavailable")
    }
    root:=t.TempDir()
    source:="package main\nimport \"maps\"\ntype Counts map[uint64]uint32\ntype Cell struct{value int}\ntype Cells map[uint64]*Cell\n"+
        "func main(){var absent Counts;empty:=make(Counts);original:=Counts{1:12,2:20};"+
        "nilClone:=maps.Clone(absent);emptyClone:=maps.Clone(empty);own:=maps.Clone(original);"+
        "println(nilClone==nil,emptyClone!=nil,len(emptyClone)==0);"+
        "emptyClone[7]=5;own[2]=99;delete(own,1);println(len(empty)==0,original[1]==12,original[2]==20,own[1]==0,own[2]==99);"+
        "left:=&Cell{value:17};other:=&Cell{value:29};pointers:=Cells{1:left};shallow:=maps.Clone(pointers);"+
        "println(shallow[1]==left);shallow[1]=other;println(pointers[1]==left,shallow[1]==other)}\n"
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/mapcloneboundary\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{
        t.Fatal("actual ordinary selected maps source",e)
    }
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil{
        t.Fatal("actual ordinary instantiated maps callable graph",e)
    }
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual locally lowered maps.Clone call graph",e)}
    var main *IRFunction
    for _,f:=range p.Functions{
        if f==nil||f.Decl==nil||f.Decl.Name==nil||f.Decl.Name.Name!="main"{continue}
        if main!=nil{t.Fatal("ambiguous actual checked root")}
        main=f
    }
    if main==nil||main.Closure!=0{t.Fatal("actual ordinary checked main")}
    inst:=b.Graph.Instance(main.Instance)
    if inst==nil||inst.Decl!=main.Decl||inst.Package==nil||inst.Package.Info==nil||inst.Package.Type==nil{
        t.Fatal("actual checked ordinary source owner")
    }
    info:=inst.Package.Info
    var stock *types.Package
    for _,dep:=range inst.Package.Type.Imports(){
        if dep.Path()=="maps"{
            if stock!=nil{t.Fatal("duplicate actual checked maps import")}
            stock=dep
        }
    }
    if stock==nil||!stock.Complete()||!p.StockPaths["maps"]||p.packageIDs[stock]!=0{
        t.Fatal("actual selected external stock maps owner")
    }
    canonical,ok:=stock.Scope().Lookup("Clone").(*types.Func)
    if !ok||canonical==nil||canonical.Pkg()!=stock||canonical.Origin()!=canonical{
        t.Fatal("actual canonical standard maps.Clone declaration")
    }
    signature,ok:=canonical.Type().(*types.Signature)
    if !ok||signature.Recv()!=nil||signature.TypeParams().Len()!=3||signature.Params().Len()!=1||
        signature.Results().Len()!=1||signature.Variadic(){t.Fatal("actual original generic maps.Clone signature")}
    // Distinct source witnesses for a nil map, allocated-empty map,
    // scalar entries and ordinary shallow pointer-valued entries.
    definitions:=map[string]*types.Var{}
    var nilDecl *ast.ValueSpec
    var emptyMake *ast.CallExpr
    ast.Inspect(main.Body,func(node ast.Node)bool{
        switch x:=node.(type){
        case *ast.ValueSpec:
            if len(x.Names)==1&&x.Names[0].Name=="absent"{
                v,ok:=info.Defs[x.Names[0]].(*types.Var)
                if !ok||x.Type==nil||len(x.Values)!=0{t.Fatal("actual checked nil-map declaration")}
                definitions["absent"]=v;nilDecl=x
            }
        case *ast.AssignStmt:
            if x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
            id,ok:=x.Lhs[0].(*ast.Ident)
            if !ok{return true}
            if id.Name!="empty"&&id.Name!="original"&&id.Name!="pointers"{return true}
            v,ok:=info.Defs[id].(*types.Var)
            if !ok||definitions[id.Name]!=nil{t.Fatal("different actual source map declaration")}
            definitions[id.Name]=v
            if id.Name=="empty"{
                call,ok:=x.Rhs[0].(*ast.CallExpr)
                if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){t.Fatal("actual allocated-empty map source")}
                fn,ok:=call.Fun.(*ast.Ident)
                if !ok||info.Uses[fn]!=types.Universe.Lookup("make")||!info.Types[call.Args[0]].IsType(){
                    t.Fatal("actual canonical allocated-empty map initializer")
                }
                emptyMake=call
            }else{
                lit,ok:=x.Rhs[0].(*ast.CompositeLit)
                if !ok||len(lit.Elts)==0{t.Fatal("actual original nonempty map composite")}
            }
        }
        return true
    })
    if len(definitions)!=4||nilDecl==nil||emptyMake==nil||
        !types.Identical(definitions["absent"].Type(),definitions["empty"].Type())||
        !types.Identical(definitions["absent"].Type(),definitions["original"].Type())||
        types.Identical(definitions["original"].Type(),definitions["pointers"].Type()){
        t.Fatal("actual distinct nominal map source cases")
    }
    type callFact struct{call *ast.CallExpr;argument *ast.Ident;object *types.Var;target IRInstanceID;mapType types.Type}
    calls:=map[IRSpan]callFact{}
    instances:=map[IRInstanceID]types.Type{}
    ast.Inspect(main.Body,func(node ast.Node)bool{
        call,ok:=node.(*ast.CallExpr)
        if !ok{return true}
        selector,ok:=call.Fun.(*ast.SelectorExpr)
        if !ok||info.Uses[selector.Sel]!=canonical{return true}
        if len(call.Args)!=1||call.Ellipsis.IsValid(){t.Fatal("actual maps.Clone direct source arity")}
        argument,ok:=call.Args[0].(*ast.Ident)
        if !ok{t.Fatal("actual local map argument")}
        obj,ok:=info.Uses[argument].(*types.Var)
        if !ok||definitions[argument.Name]!=obj||!types.Identical(info.TypeOf(argument),obj.Type())||
            !types.Identical(info.TypeOf(call),obj.Type()){t.Fatal("actual nominal map input/clone result identity")}
        named,ok:=obj.Type().(*types.Named)
        if !ok{t.Fatal("actual named map argument")}
        underlying,ok:=named.Underlying().(*types.Map)
        if !ok||!types.Identical(underlying.Key(),types.Typ[types.Uint64]){
            t.Fatal("actual concrete scalar map key type")
        }
        ref,ok:=b.Graph.Resolve(main.Instance,selector)
        if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=canonical||ref.Instance==0||ref.Indirect||
            ref.DynamicInterface||ref.Closure!=0||ref.Signature==nil||ref.Signature.Params().Len()!=1||
            ref.Signature.Results().Len()!=1||!types.Identical(ref.Signature.Params().At(0).Type(),obj.Type())||
            !types.Identical(ref.Signature.Results().At(0).Type(),obj.Type()){
            t.Fatal("actual instantiated standard maps.Clone callable identity")
        }
        actual:=b.Graph.Instance(ref.Instance)
        if actual==nil||!actual.External||actual.Origin!=canonical||actual.Signature==nil||
            len(actual.Args)!=3||!types.Identical(actual.Args[0],obj.Type())||
            !types.Identical(actual.Args[1],underlying.Key())||!types.Identical(actual.Args[2],underlying.Elem())||
            !types.Identical(actual.Signature,ref.Signature){
            t.Fatal("actual selected checker-validated concrete maps.Clone instantiation")
        }
        checked,ok:=info.Instances[selector.Sel]
        if !ok||checked.TypeArgs.Len()!=3||!types.Identical(checked.TypeArgs.At(0),obj.Type())||
            !types.Identical(checked.TypeArgs.At(1),underlying.Key())||
            !types.Identical(checked.TypeArgs.At(2),underlying.Elem()){
            t.Fatal("actual original Go checker maps.Clone type arguments")
        }
        span:=p.SpanNode(call)
        if span.File==0||calls[span].call!=nil{t.Fatal("actual unique clone invocation source span")}
        calls[span]=callFact{call,argument,obj,ref.Instance,obj.Type()}
        if old:=instances[ref.Instance];old!=nil&&!types.Identical(old,obj.Type()){
            t.Fatal("different actual nominal map type under one instantiated target")
        }
        instances[ref.Instance]=obj.Type()
        return true
    })
    if len(calls)!=4||len(instances)!=2{t.Fatal("actual four direct source calls and two concrete nominal map specializations",len(calls),len(instances))}
    used:=map[IRSpan]bool{}
    sampled:=map[IRSymbolID]bool{}
    resultType:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(main.Values){return nil}
        t:=main.Values[id].Type
        if t==0||int(t)>=len(p.Types){return nil}
        return p.Types[t].Go
    }
    for _,block:=range main.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRCall||instances[i.Instance]==nil{continue}
        fact:=calls[i.Span]
        target:=b.Graph.Instance(i.Instance)
        if fact.call==nil||used[i.Span]||fact.target!=i.Instance||target==nil||target.Origin!=canonical||
            i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=canonical||
            b.functions[i.Instance]!=i.Symbol||len(i.Inputs)!=1||len(i.Results)!=1||
            !types.Identical(resultType(i.Inputs[0]),fact.mapType)||!types.Identical(resultType(i.Results[0]),fact.mapType)||
            !typedIRDiagnosticDirectCallSource(b,main,i,target){
            t.Fatal("actual checked source and instantiated clone call/typed result IR binding")
        }
        slot:=b.locals[main.Instance][fact.object]
        if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=fact.object||sampled[slot]{
            t.Fatal("actual distinct original local map header argument")
        }
        count:=0
        for k,op:=range block.Instrs{
            if op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=i.Inputs[0]{continue}
            if k>=j||op.Span!=p.SpanNode(fact.argument)||len(op.Places)!=1||op.Places[0]==0||
                int(op.Places[0])>=len(main.Places){t.Fatal("actual sampled map argument before clone")}
            pl:=main.Places[op.Places[0]]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Span!=op.Span||pl.Parent!=0||pl.Base!=0{
                t.Fatal("actual exact original map argument place")
            }
            count++
        }
        if count!=1{t.Fatal("actual unique evaluated map argument")}
        used[i.Span]=true;sampled[slot]=true
    }}
    if len(used)!=4||len(sampled)!=4{t.Fatal("actual complete typed clone invocation census")}
    if e=verifyTypedIRFunction(p,main);e!=nil{t.Fatal("actual independently locally checked map source body",e)}
    inventory,e:=collectTypedIRInterfaceInventory(p,b)
    if e!=nil{t.Fatal("actual ordinary maps interface inventory",e)}
    roots,e:=inventory.localRoots()
    if e!=nil||len(roots)!=0{t.Fatal("unexpected additional source roots",e)}
    q,e:=inventory.finish()
    if e!=nil{t.Fatal("actual ordinary maps interface plan",e)}
    if _,e=prepareTypedIRStock(q,b);e!=nil{t.Fatal("actual stock preparation before selected maps startup",e)}
    roots,e=q.dynamicMethodRoots()
    if e!=nil||len(roots)!=0{t.Fatal("unexpected actual dynamic maps roots",e)}
    if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    if e=q.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary mapped local IR",e)}
    e=emitTypedIR(p,q)
    if e==nil||!strings.Contains(e.Error(),"typed-ir external package initialization not yet lowered: maps")||
        len(p.Compiler.files["src/main.rs"])!=0{
        t.Fatal("expected precise current selected maps stock startup refusal, not successful emission",e)
    }
}
