package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// This is a checked source/IR observer shape, not a resource admission.
// Its receiver must later be provided as an independently authenticated
// same-live-owner snapshot. Neither nil receiver nor retired/error
// lifecycle semantics are inferred by this ordinary source receipt.
func typedIRTestOpenCursorValidShape(p *IRProgram,q *typedIRInterfacePlanner,origin *types.Func,validField,errorField *types.Var)(*IRFunction,error){
    fail:=func(detail string)(*IRFunction,error){return nil,fmt.Errorf("unproved neutral cursor valid source: %s",detail)}
    if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||
        origin==nil||origin.Origin()!=origin||validField==nil||errorField==nil{return fail("actual checked transaction and original fields")}
    b:=q.familyBindings
    pkg,_,decl,e:=typedIROwnedLifecycleSource(p,origin)
    if e!=nil||pkg==nil||pkg.Info==nil||decl==nil||decl.Body==nil||len(decl.Body.List)!=1{return fail("actual original one-return body")}
    ids:=b.Graph.byOrigin[origin]
    if len(ids)!=1{return fail("unique original ordinary method instance")}
    inst:=b.Graph.Instance(ids[0]);f:=p.Function(b.functions[ids[0]])
    if inst==nil||inst.Origin!=origin||inst.Signature==nil||inst.Signature.Recv()==nil||inst.External||f==nil||
        f.Instance!=inst.ID||f.Decl!=decl||f.Body!=decl.Body||f.Receiver==0||p.Symbols[f.Receiver].Object!=inst.Signature.Recv()||
        f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(f.Params)!=0||len(f.Results)!=1||inst.Signature.Params().Len()!=0||inst.Signature.Results().Len()!=1||
        !types.Identical(inst.Signature.Results().At(0).Type(),types.Typ[types.Bool]){return fail("actual direct local pointer observer frame")}
    ptr,ok:=types.Unalias(inst.Signature.Recv().Type()).(*types.Pointer)
    if !ok{return fail("actual pointer receiver")}
    named,ok:=types.Unalias(ptr.Elem()).(*types.Named)
    if !ok||named.Origin()!=named||named.Obj().Pkg()!=pkg.Type{return fail("actual original local nominal state")}
    record,ok:=named.Underlying().(*types.Struct)
    if !ok||!types.Identical(validField.Type(),types.Typ[types.Bool])||
        !types.Identical(errorField.Type(),types.Universe.Lookup("error").Type()){return fail("actual valid and ordinary error fields")}
    ret,ok:=decl.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return fail("actual return expression")}
    conjunction,ok:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
    if !ok||conjunction.Op!=token.LAND{return fail("actual source short-circuit conjunction")}
    eq,ok:=ast.Unparen(conjunction.Y).(*ast.BinaryExpr)
    if !ok||eq.Op!=token.EQL{return fail("actual right nil equality")}
    nilID,ok:=ast.Unparen(eq.Y).(*ast.Ident)
    if !ok||pkg.Info.Uses[nilID]!=types.Universe.Lookup("nil"){return fail("actual predeclared nil")}
    sourceField:=func(x ast.Expr,field *types.Var)(*ast.SelectorExpr,int,bool){
        sel,ok:=ast.Unparen(x).(*ast.SelectorExpr)
        if !ok{return nil,0,false}
        check:=pkg.Info.Selections[sel]
        base,ok:=ast.Unparen(sel.X).(*ast.Ident)
        if !ok||pkg.Info.Uses[base]!=inst.Signature.Recv()||check==nil||check.Kind()!=types.FieldVal||
            check.Obj()!=field||len(check.Index())!=1||!types.Identical(check.Recv(),ptr){return nil,0,false}
        index:=check.Index()[0]
        if index<0||index>=record.NumFields()||record.Field(index)!=field||field.Embedded(){return nil,0,false}
        return sel,index,true
    }
    validSource,validIndex,yes:=sourceField(conjunction.X,validField)
    errorSource,errorIndex,also:=sourceField(eq.X,errorField)
    if !yes||!also||validIndex==errorIndex{return fail("actual checked state field identities")}
    if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
    if len(f.Blocks)!=5||len(f.Values)!=8||len(f.Places)!=9||f.Entry==0||int(f.Entry)>=len(f.Blocks){return fail("exact ordinary short-circuit block roster")}
    entry:=f.Blocks[f.Entry]
    if entry.Term.Kind!=IRBranch||len(entry.Term.Targets)!=2||len(entry.Term.Inputs)!=1||entry.Term.Span!=p.SpanNode(conjunction)||
        len(entry.Instrs)!=5{return fail("actual left guard and synthetic result initialization")}
    rhsID,skipID:=entry.Term.Targets[0],entry.Term.Targets[1]
    if rhsID==0||skipID==0||rhsID==skipID||rhsID==f.Entry||skipID==f.Entry||int(rhsID)>=len(f.Blocks)||int(skipID)>=len(f.Blocks){
        return fail("distinct actual true and false targets")
    }
    rhs,skip:=f.Blocks[rhsID],f.Blocks[skipID]
    if len(rhs.Instrs)!=4||len(skip.Instrs)!=1||rhs.Term.Kind!=IRJump||skip.Term.Kind!=IRJump||
        len(rhs.Term.Targets)!=1||len(skip.Term.Targets)!=1||rhs.Term.Targets[0]!=skip.Term.Targets[0]||
        rhs.Term.Span!=p.SpanNode(conjunction)||skip.Term.Span!=p.SpanNode(conjunction){
        return fail("actual true arm evaluates error and false arm skips it")
    }
    doneID:=rhs.Term.Targets[0]
    if doneID==0||doneID==f.Entry||doneID==rhsID||doneID==skipID||int(doneID)>=len(f.Blocks){return fail("actual unique merge block")}
    done:=f.Blocks[doneID]
    if len(done.Instrs)!=1||done.Term.Kind!=IRReturn||done.Term.UseResultSlots||len(done.Term.Inputs)!=1||done.Term.Span!=p.SpanNode(ret){
        return fail("actual ordinary bool return from merge")
    }
    // No unrelated operation metadata or hidden storage/call route can
    // borrow this narrow observer shape. The exact instruction roster
    // below also accounts for every source value and place.
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||
            op.DeclaringReceiver!=0||len(op.FieldPath)!=0||op.Spread||op.Ellipsis||op.BoundMask!=0||
            len(op.CompositeKeys)!=0||op.Constant!=nil||op.Index!=0||len(op.SelectCases)!=0||op.SelectDefault||
            (op.Op!=IRDeclare&&op.Symbol!=0)||(op.Op!=IRIsNil&&op.Token!=token.ILLEGAL){
            return fail("unexpected actual observer instruction metadata")
        }
    }}
    same:=func(id IRTypeID,t types.Type)bool{return typedIRMethodSiteIdentical(typedIRMethodSiteType(p,id),t)}
    observed:=func(first,second IRInstr,sel *ast.SelectorExpr,index int,typ types.Type)(IRValueID,bool){
        if first.Op!=IRLoad||second.Op!=IRLoad||len(first.Places)!=1||len(second.Places)!=1||
            len(first.Results)!=1||len(second.Results)!=1||len(first.Inputs)!=0||len(second.Inputs)!=0||
            first.Span!=p.SpanNode(ast.Unparen(sel.X))||second.Span!=p.SpanNode(sel)||
            !same(first.Type,ptr)||!same(second.Type,typ)||!same(f.Values[first.Results[0]].Type,ptr)||!same(f.Values[second.Results[0]].Type,typ){
            return 0,false
        }
        slot:=f.Places[first.Places[0]]
        field:=f.Places[second.Places[0]]
        if slot.Kind!=IRPlaceSymbol||slot.Symbol!=f.Receiver||slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0||
            !same(slot.Type,ptr)||field.Kind!=IRPlaceField||field.Parent==0||field.Base!=0||field.Symbol!=0||field.Index!=0||
            len(field.Field)!=1||field.Field[0]!=index||!same(field.Type,typ)||field.Span!=p.SpanNode(sel){return 0,false}
        deref:=f.Places[field.Parent]
        if deref.Kind!=IRPlaceDeref||deref.Base!=first.Results[0]||deref.Parent!=0||deref.Symbol!=0||deref.Index!=0||
            len(deref.Field)!=0||!same(deref.Type,named)||deref.Span!=p.SpanNode(sel){return 0,false}
        return second.Results[0],true
    }
    left,yes:=observed(entry.Instrs[0],entry.Instrs[1],validSource,validIndex,types.Typ[types.Bool])
    right,also:=observed(rhs.Instrs[0],rhs.Instrs[1],errorSource,errorIndex,errorField.Type())
    if !yes||!also||entry.Term.Inputs[0]!=left{return fail("exact physical checked source receiver and field samples")}
    nilTest:=rhs.Instrs[2]
    if nilTest.Op!=IRIsNil||nilTest.Token!=token.EQL||len(nilTest.Inputs)!=1||nilTest.Inputs[0]!=right||len(nilTest.Results)!=1||
        len(nilTest.Places)!=0||nilTest.Symbol!=0||!same(nilTest.Type,types.Typ[types.Bool])||
        !same(f.Values[nilTest.Results[0]].Type,types.Typ[types.Bool])||nilTest.Span!=p.SpanNode(eq){return fail("exact actual nil error test")}
    declare,zero,initial:=entry.Instrs[2],entry.Instrs[3],entry.Instrs[4]
    if declare.Op!=IRDeclare||declare.Symbol==0||len(declare.Inputs)!=0||len(declare.Results)!=0||len(declare.Places)!=0||
        !same(declare.Type,types.Typ[types.Bool])||declare.Span!=p.SpanNode(conjunction)||
        len(f.Locals)!=1||f.Locals[0]!=declare.Symbol||declare.Symbol==f.Receiver||declare.Symbol==f.Results[0]||
        p.Symbols[declare.Symbol].Object!=nil||p.Symbols[declare.Symbol].Global||!same(p.Symbols[declare.Symbol].Type,types.Typ[types.Bool]){
        return fail("actual fresh private compiler bool result slot")
    }
    if zero.Op!=IRZero||zero.Symbol!=0||len(zero.Places)!=0||len(zero.Inputs)!=0||len(zero.Results)!=1||
        zero.Constant!=nil||!same(zero.Type,types.Typ[types.Bool])||!same(f.Values[zero.Results[0]].Type,types.Typ[types.Bool])||
        zero.Span!=p.SpanNode(conjunction){return fail("actual pure bool zero")}
    tempPlace:=func(id IRPlaceID)bool{
        if id==0||int(id)>=len(f.Places){return false}
        x:=f.Places[id]
        return x.Kind==IRPlaceSymbol&&x.Symbol==declare.Symbol&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0&&
            same(x.Type,types.Typ[types.Bool])&&x.Span==p.SpanNode(conjunction)
    }
    writes:=func(i IRInstr,v IRValueID)bool{return i.Op==IRStore&&i.Symbol==0&&len(i.Results)==0&&len(i.Inputs)==1&&i.Inputs[0]==v&&
        len(i.Places)==1&&tempPlace(i.Places[0])&&i.Span==p.SpanNode(conjunction)}
    if !writes(initial,zero.Results[0])||!writes(skip.Instrs[0],left)||!writes(rhs.Instrs[3],nilTest.Results[0])||
        initial.Places[0]==skip.Instrs[0].Places[0]||skip.Instrs[0].Places[0]!=rhs.Instrs[3].Places[0]{
        return fail("actual guarded scalar merge writes")
    }
    result:=done.Instrs[0]
    if result.Op!=IRLoad||len(result.Results)!=1||len(result.Inputs)!=0||len(result.Places)!=1||!tempPlace(result.Places[0])||result.Places[0]!=skip.Instrs[0].Places[0]||
        result.Span!=p.SpanNode(conjunction)||!same(result.Type,types.Typ[types.Bool])||
        !same(f.Values[result.Results[0]].Type,types.Typ[types.Bool])||done.Term.Inputs[0]!=result.Results[0]{
        return fail("actual scalar return from original merge")
    }
    return f,nil
}

func TestTypedIROrdinaryOpenCursorValidSource(t *testing.T){
    dir:=t.TempDir()
    source:=`package main
type Failure int
func(Failure) Error() string {return "unavailable"}
type Cursor struct {current bool; problem error; other bool; alternate error}
func(c *Cursor) Healthy() bool {return c.current && c.problem == nil}
func main(){
    a:=&Cursor{current:true}
    b:=&Cursor{current:false,other:true}
    c:=&Cursor{current:true,problem:Failure(3)}
    println(a.Healthy(),b.Healthy(),c.Healthy())
}
`
    for name,data:=range map[string]string{"go.mod":"module example.test/open-cursor-valid\n\ngo 1.26.0\n","main.go":source}{
        if e:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil{t.Fatal("actual ordinary source",e)}
    q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil{t.Fatal("actual ordinary source closed graph",e)}
    pkg:=p.SourcePackage(p.Function(p.Entry).Package)
    named:=pkg.Type.Scope().Lookup("Cursor").Type().(*types.Named)
    row:=named.Underlying().(*types.Struct)
    method:=types.NewMethodSet(types.NewPointer(named)).Lookup(pkg.Type,"Healthy").Obj().(*types.Func)
    f,e:=typedIRTestOpenCursorValidShape(p,q,method,row.Field(0),row.Field(1))
    if e!=nil||f==nil{t.Fatal("actual neutral typed valid observer source",e)}
    for _,pair:=range [][2]*types.Var{{row.Field(2),row.Field(1)},{row.Field(0),row.Field(3)}}{
        if got,e:=typedIRTestOpenCursorValidShape(p,q,method,pair[0],pair[1]);got!=nil||e==nil{t.Fatal("different same-typed checked source fields accepted",got,e)}
    }
    check:=func(label string,mutate func()func()){
        t.Helper()
        undo:=mutate();defer undo()
        if e:=verifyTypedIR(p);e!=nil{t.Fatal(label,"actual verifier-valid mutation",e)}
        if got,e:=typedIRTestOpenCursorValidShape(p,q,method,row.Field(0),row.Field(1));got!=nil||e==nil{
            t.Fatal(label,"unproved physical source shape",got,e)
        }
    }
    for _,from:=range []int{0,1}{
        check("same-typed physical field retarget",func()func(){
            for i:=range f.Places{
                place:=&f.Places[i]
                if place.Kind==IRPlaceField&&len(place.Field)==1&&place.Field[0]==from{
                    original:=append([]int(nil),place.Field...)
                    place.Field=[]int{from+2};return func(){place.Field=original}
                }
            }
            t.Fatal("actual physical field sample",from);return func(){}
        })
    }
    check("reversed short-circuit branches",func()func(){
        targets:=f.Blocks[f.Entry].Term.Targets
        targets[0],targets[1]=targets[1],targets[0]
        return func(){targets[0],targets[1]=targets[1],targets[0]}
    })
    check("opposite nil error test",func()func(){
        for bi:=range f.Blocks{for j:=range f.Blocks[bi].Instrs{
            op:=&f.Blocks[bi].Instrs[j]
            if op.Op==IRIsNil{
                saved:=op.Token;op.Token=token.NEQ;return func(){op.Token=saved}
            }
        }}
        t.Fatal("actual nil error test");return func(){}
    })
    if got,e:=typedIRTestOpenCursorValidShape(p,q,method,row.Field(0),row.Field(1));got!=f||e!=nil{t.Fatal("restored actual source shape",got,e)}
}
