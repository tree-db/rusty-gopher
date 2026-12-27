package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Fresh ordinary source eligibility for nullable callable fields in a
// concrete local record. Checked field values, nil branches, indirect
// argument/result tuples and actual local capture identity are kept
// separate from source function names. No source program runs.
func TestTypedIROrdinaryNullableRecordCallableFieldSource(t *testing.T){
    root:=t.TempDir()
    source:=`package main
type LocalFault int
func (LocalFault) Error() string {return "local fault"}
type Callbacks struct {
    read func(int)(int,error)
    mark func(int)
}
func invoke(c *Callbacks,n int)(int,error){
    if c==nil{return 0,nil}
    if c.read==nil{return 0,nil}
    value,err:=c.read(n)
    if err!=nil{return value,err}
    if c.mark!=nil{c.mark(value)}
    return value,nil
}
func main(){
    offset:=3
    marked:=0
    c:=Callbacks{
        read:func(n int)(int,error){if n==0{return n,LocalFault(1)};return n+offset,nil},
        mark:func(v int){marked=v},
    }
    v,e:=invoke(&c,5)
    println(v,e==nil,marked)
    v,e=invoke(&c,0)
    println(v,e!=nil,marked)
    var empty Callbacks
    v,e=invoke(&empty,1)
    println(v,e==nil)
    v,e=invoke(nil,1)
    println(v,e==nil)
}
`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/nullablecallablefields\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual ordinary nullable callable field source preparation",e)}
    owner:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{t.Fatal("actual checked ordinary owner")}
    sourceFn:=typedIRNamedFunction(t,owner,"invoke")
    original:=b.Graph.decls[sourceFn].decl
    if original==nil||original.Body==nil||len(original.Body.List)!=6||
        len(original.Type.Params.List)!=2{t.Fatal("actual original checked invocation function")}
    info:=owner.Info
    cObj,ok:=info.Defs[original.Type.Params.List[0].Names[0]].(*types.Var)
    nObj,ok2:=info.Defs[original.Type.Params.List[1].Names[0]].(*types.Var)
    callbackObject,ok3:=owner.Type.Scope().Lookup("Callbacks").(*types.TypeName)
    if !ok||!ok2||!ok3{t.Fatal("actual checked formals and record")}
    callbackNamed,ok:=callbackObject.Type().(*types.Named)
    receiver,ok2:=cObj.Type().(*types.Pointer)
    if !ok||!ok2||!types.Identical(receiver.Elem(),callbackNamed){t.Fatal("actual ordinary concrete pointer to callbacks")}
    record,ok:=callbackNamed.Underlying().(*types.Struct)
    if !ok||record.NumFields()!=2||record.Field(0).Name()!="read"||record.Field(1).Name()!="mark"{
        t.Fatal("actual checked ordinary function fields")
    }
    readSig,ok:=record.Field(0).Type().(*types.Signature)
    markSig,ok2:=record.Field(1).Type().(*types.Signature)
    intType,errorType:=types.Typ[types.Int],types.Universe.Lookup("error").Type()
    if !ok||!ok2||readSig.Recv()!=nil||readSig.Variadic()||readSig.Params().Len()!=1||readSig.Results().Len()!=2||
        !types.Identical(readSig.Params().At(0).Type(),intType)||!types.Identical(readSig.Results().At(0).Type(),intType)||
        !types.Identical(readSig.Results().At(1).Type(),errorType)||markSig.Recv()!=nil||markSig.Variadic()||
        markSig.Params().Len()!=1||markSig.Results().Len()!=0||!types.Identical(markSig.Params().At(0).Type(),intType){
        t.Fatal("actual exact ordinary field function tuples")
    }
    var f *IRFunction
    for _,actual:=range p.Functions{if actual!=nil&&actual.Decl==original{
        if f!=nil{t.Fatal("duplicate ordinary selected invocation frame")};f=actual
    }}
    if f==nil||len(f.Params)!=2||p.Symbols[f.Params[0]].Object!=cObj||p.Symbols[f.Params[1]].Object!=nObj{
        t.Fatal("actual selected checked ordinary formals")
    }
    instance:=b.Graph.Instance(f.Instance)
    if instance==nil||instance.Origin!=sourceFn||b.functions[f.Instance]!=f.Symbol{t.Fatal("actual original selected invocation binding")}
    guardRead,ok:=original.Body.List[1].(*ast.IfStmt)
    sample,ok2:=original.Body.List[2].(*ast.AssignStmt)
    guardError,ok3:=original.Body.List[3].(*ast.IfStmt)
    guardMark,ok4:=original.Body.List[4].(*ast.IfStmt)
    if !ok||!ok2||!ok3||!ok4||len(sample.Rhs)!=1||len(sample.Lhs)!=2||len(guardMark.Body.List)!=1{
        t.Fatal("actual source guard and tuple assignment roster")
    }
    valueObj,ok:=info.Defs[sample.Lhs[0].(*ast.Ident)].(*types.Var)
    errorObj,ok2:=info.Defs[sample.Lhs[1].(*ast.Ident)].(*types.Var)
    readCall,ok3:=sample.Rhs[0].(*ast.CallExpr)
    markExpr,ok4:=guardMark.Body.List[0].(*ast.ExprStmt)
    if !ok||!ok2||!ok3||!ok4||!types.Identical(valueObj.Type(),intType)||!types.Identical(errorObj.Type(),errorType){
        t.Fatal("actual read tuple source identities")
    }
    markCall,ok:=markExpr.X.(*ast.CallExpr)
    if !ok{t.Fatal("actual optional second invocation")}
    type located struct{op IRInstr; block IRBlockID; at int}
    find:=func(kind IROp,n ast.Node)located{
        var found located
        count:=0
        for _,bb:=range f.Blocks[1:]{for at,i:=range bb.Instrs{
            if i.Op==kind&&i.Span==p.SpanNode(n){found=located{i,bb.ID,at};count++}
        }}
        if count!=1{t.Fatalf("actual unique source/IR operation %v count %d",kind,count)}
        return found
    }
    local:=func(obj *types.Var)IRSymbolID{
        var id IRSymbolID
        for _,s:=range f.Locals{if p.Symbols[s].Object==obj{
            if id!=0{t.Fatal("duplicate actual local",obj.Name())};id=s
        }}
        if id==0{t.Fatal("missing actual local",obj.Name())};return id
    }
    localPlace:=func(id IRPlaceID,s IRSymbolID)bool{
        if id==0||int(id)>=len(f.Places){return false}
        x:=f.Places[id]
        return x.ID==id&&x.Kind==IRPlaceSymbol&&x.Symbol==s&&x.Parent==0&&x.Base==0&&x.Index==0
    }
    load:=func(n ast.Expr,slot IRSymbolID)located{
        id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=p.Symbols[slot].Object{t.Fatal("actual source sampled local")}
        x:=find(IRLoad,n)
        if len(x.op.Places)!=1||len(x.op.Results)!=1||!localPlace(x.op.Places[0],slot){
            t.Fatal("actual sampled local load")
        }
        return x
    }
    fieldLoad:=func(n ast.Expr,ordinal int)located{
        s,ok:=n.(*ast.SelectorExpr)
        if !ok{t.Fatal("actual checked callable field selector")}
        selection:=info.Selections[s]
        if selection==nil||selection.Kind()!=types.FieldVal||selection.Obj()!=record.Field(ordinal)||
            !selection.Indirect()||len(selection.Index())!=1||selection.Index()[0]!=ordinal{
            t.Fatal("actual exact pointer-record source field identity")
        }
        base:=load(s.X,f.Params[0])
        x:=find(IRLoad,n)
        if len(x.op.Places)!=1||len(x.op.Results)!=1||base.block!=x.block||base.at>=x.at{
            t.Fatal("actual field loaded through sampled original receiver")
        }
        place:=f.Places[x.op.Places[0]]
        if place.Kind!=IRPlaceField||place.Parent==0||place.Base!=0||len(place.Field)!=1||place.Field[0]!=ordinal{
            t.Fatal("actual typed field projection")
        }
        deref:=f.Places[place.Parent]
        if deref.Kind!=IRPlaceDeref||deref.Parent!=0||deref.Base!=base.op.Results[0]||
            !types.Identical(p.Types[deref.Type].Go,callbackNamed)||
            !types.Identical(p.Types[place.Type].Go,record.Field(ordinal).Type())||
            f.Values[x.op.Results[0]].Type!=place.Type{
            t.Fatal("actual concrete receiver and callable field place types")
        }
        return x
    }
    branches:=func(stmt *ast.IfStmt,actual located)IRTerminator{
        term:=f.Blocks[actual.block].Term
        if term.Kind!=IRBranch||term.Span!=p.SpanNode(stmt)||len(term.Inputs)!=1||len(term.Targets)!=2||
            len(actual.op.Results)!=1||term.Inputs[0]!=actual.op.Results[0]{
            t.Fatal("actual checked nil/error condition controls CFG branch")
        }
        return term
    }
    reaches:=func(from,to IRBlockID)bool{
        pending:=[]IRBlockID{from};seen:=map[IRBlockID]bool{}
        for len(pending)!=0{
            id:=pending[len(pending)-1];pending=pending[:len(pending)-1]
            if id==to{return true}
            if id==0||int(id)>=len(f.Blocks)||seen[id]{continue}
            seen[id]=true
            pending=append(pending,f.Blocks[id].Term.Targets...)
        }
        return false
    }
    functionGuard:=func(stmt *ast.IfStmt,ordinal int,tokenWant token.Token)(located,IRTerminator){
        cmp,ok:=stmt.Cond.(*ast.BinaryExpr)
        if !ok||cmp.Op!=tokenWant{t.Fatal("actual checked function nil comparison")}
        nilName,ok:=cmp.Y.(*ast.Ident)
        if !ok||info.Uses[nilName]!=types.Universe.Lookup("nil"){t.Fatal("actual canonical nil operand")}
        field:=fieldLoad(cmp.X,ordinal)
        actual:=find(IRIsNil,cmp)
        if actual.op.Token!=tokenWant||len(actual.op.Inputs)!=1||actual.op.Inputs[0]!=field.op.Results[0]||
            field.block!=actual.block||field.at>=actual.at{t.Fatal("actual function nil operation uses exact sampled field")}
        return actual,branches(stmt,actual)
    }
    readNil,readBranch:=functionGuard(guardRead,0,token.EQL)
    markNil,markBranch:=functionGuard(guardMark,1,token.NEQ)
    call:=func(c *ast.CallExpr,ordinal int,argSlot IRSymbolID,sig *types.Signature)located{
        ref,ok:=b.Graph.Resolve(instance.ID,c.Fun)
        if !ok||ref.Kind!=typedIRIndirectFunction||ref.Origin!=nil||ref.Instance!=0||!types.Identical(ref.Signature,sig)||
            len(c.Args)!=1{t.Fatal("actual checked indirect callable field reference")}
        receiverField:=fieldLoad(c.Fun,ordinal)
        arg:=load(c.Args[0],argSlot)
        actual:=find(IRCall,c)
        if actual.op.Callee!=receiverField.op.Results[0]||actual.op.Symbol!=0||actual.op.Instance!=0||
            len(actual.op.Inputs)!=1||actual.op.Inputs[0]!=arg.op.Results[0]||len(actual.op.Results)!=sig.Results().Len()||
            receiverField.block!=actual.block||arg.block!=actual.block||!(receiverField.at<arg.at&&arg.at<actual.at){
            t.Fatal("actual indirect call consumes separately sampled field and argument")
        }
        for i,v:=range actual.op.Results{
            if !types.Identical(p.Types[f.Values[v].Type].Go,sig.Results().At(i).Type()){
                t.Fatal("actual concrete callable result tuple")
            }
        }
        return actual
    }
    read:=call(readCall,0,f.Params[1],readSig)
    mark:=call(markCall,1,local(valueObj),markSig)
    if reaches(readBranch.Targets[0],read.block)||!reaches(readBranch.Targets[1],read.block)||
        !reaches(markBranch.Targets[0],mark.block)||reaches(markBranch.Targets[1],mark.block){
        t.Fatal("actual optional call controlled by correct function nil edge")
    }
    stores:=map[IRSymbolID]IRValueID{}
    for _,i:=range f.Blocks[read.block].Instrs{
        if i.Op==IRStore&&i.Span==p.SpanNode(sample)&&len(i.Places)==1&&len(i.Inputs)==1{
            pl:=f.Places[i.Places[0]]
            if pl.Kind==IRPlaceSymbol{stores[pl.Symbol]=i.Inputs[0]}
        }
    }
    if stores[local(valueObj)]!=read.op.Results[0]||stores[local(errorObj)]!=read.op.Results[1]{
        t.Fatal("actual read result tuple stored into original separate local slots")
    }
    errorCmp,ok:=guardError.Cond.(*ast.BinaryExpr)
    if !ok||errorCmp.Op!=token.NEQ{t.Fatal("actual checked optional error observation")}
    errLoad:=load(errorCmp.X,local(errorObj))
    errNil:=find(IRIsNil,errorCmp)
    if len(errNil.op.Inputs)!=1||errNil.op.Inputs[0]!=errLoad.op.Results[0]||errNil.op.Token!=token.NEQ{
        t.Fatal("actual returned error interface nil check")
    }
    errorBranch:=branches(guardError,errNil)
    if reaches(errorBranch.Targets[0],mark.block)||!reaches(errorBranch.Targets[1],mark.block){
        t.Fatal("actual error edge bypasses mark callback")
    }
    // The two callable fields originate in different real local
    // closure captures. Check these actual source/IR edges independently
    // of the invocation function's indirect signature.
    mainFn:=p.Function(p.Entry)
    if mainFn==nil||mainFn.Decl==nil||mainFn.Decl.Body==nil||len(mainFn.Decl.Body.List)<3{
        t.Fatal("actual selected ordinary closure construction owner")
    }
    mainInst:=b.Graph.Instance(mainFn.Instance)
    if mainInst==nil||mainInst.Decl!=mainFn.Decl||b.functions[mainFn.Instance]!=mainFn.Symbol{
        t.Fatal("actual selected ordinary source constructor frame")
    }
    defs:=[]*types.Var{}
    for _,stmt:=range mainFn.Decl.Body.List[:2]{
        a,ok:=stmt.(*ast.AssignStmt)
        if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1{t.Fatal("actual checked captured local declarations")}
        id,ok:=a.Lhs[0].(*ast.Ident)
        if !ok{t.Fatal("actual checked captured variable")}
        v,ok:=info.Defs[id].(*types.Var)
        if !ok{t.Fatal("actual original capture variable")}
        defs=append(defs,v)
    }
    construct,ok:=mainFn.Decl.Body.List[2].(*ast.AssignStmt)
    if !ok||len(construct.Rhs)!=1||defs[0]==defs[1]{t.Fatal("actual ordinary callable record construction")}
    lit,ok:=construct.Rhs[0].(*ast.CompositeLit)
    if !ok||len(lit.Elts)!=2||!types.Identical(info.TypeOf(lit),callbackNamed){
        t.Fatal("actual checked two-field callable record literal")
    }
    for ordinal,elt:=range lit.Elts{
        keyed,ok:=elt.(*ast.KeyValueExpr)
        if !ok{t.Fatal("actual source keyed callable field")}
        fieldName,ok:=keyed.Key.(*ast.Ident)
        lambda,ok2:=keyed.Value.(*ast.FuncLit)
        if !ok||!ok2||info.Uses[fieldName]!=record.Field(ordinal){t.Fatal("actual checked keyed callable source identity")}
        closureID:=b.Graph.closureIDs[mainInst.ID][lambda]
        closure:=b.Graph.Closure(closureID)
        if closure==nil||closure.Literal!=lambda||closure.Instance!=mainInst.ID||
            len(closure.Captures)!=1||closure.Captures[0].Var!=defs[ordinal]||
            !types.Identical(closure.Signature,record.Field(ordinal).Type()){
            t.Fatal("actual selected distinct closure capture")
        }
        count:=0
        for _,bb:=range mainFn.Blocks[1:]{for _,i:=range bb.Instrs{
            if i.Op!=IRMakeClosure||i.Closure!=closureID{continue}
            if i.Span!=p.SpanNode(lambda)||len(i.Places)!=1||len(i.Results)!=1||
                mainFn.Places[i.Places[0]].Kind!=IRPlaceSymbol||
                p.Symbols[mainFn.Places[i.Places[0]].Symbol].Object!=defs[ordinal]{
                t.Fatal("actual retained callable construction capture place")
            }
            count++
        }}
        if count!=1{t.Fatal("actual unique checked closure constructor")}
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary nullable callable field source eligibility",e)}
    rust:=string(p.Compiler.files["src/go/main.rs"])
    renderer:=irRustEmitter{p:p,interfaces:q,fn:f}
    marker:="pub fn "+renderer.unqualified(f.Symbol)+"("
    if strings.Count(rust,marker)!=1{t.Fatal("missing actual unique ordinary invocation body")}
    body:=rust[strings.Index(rust,marker):]
    if i:=strings.Index(body[len(marker):],"\npub fn ");i>=0{body=body[:len(marker)+i]}
    // Independently literal expected syntax from actual evaluated SSA.
    lines:=[]string{
        fmt.Sprintf("t_%d = t_%d.is_nil();",readNil.op.Results[0],readNil.op.Inputs[0]),
        fmt.Sprintf("let (_g_call_result_0, _g_call_result_1) = t_%d.call_or((t_%d.clone(),), crate::go_callable::nil_call);",read.op.Callee,read.op.Inputs[0]),
        fmt.Sprintf("t_%d = _g_call_result_0;",read.op.Results[0]),
        fmt.Sprintf("t_%d = _g_call_result_1;",read.op.Results[1]),
        fmt.Sprintf("t_%d = !t_%d.is_nil();",markNil.op.Results[0],markNil.op.Inputs[0]),
        fmt.Sprintf("let _ = t_%d.call_or((t_%d.clone(),), crate::go_callable::nil_call);",mark.op.Callee,mark.op.Inputs[0]),
    }
    if strings.Count(body,".call_or(")!=2{t.Fatal("actual exact two indirect field calls")}
    for _,line:=range lines{if strings.Count(body,line)!=1{t.Fatal("actual independently expected field callback physical syntax",line)}}
}
