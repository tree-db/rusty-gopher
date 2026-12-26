package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// A new ordinary source-only generic full-capacity reuse observation.
// The callers retain nonzero backing capacity and deliberately place
// values beyond their current length. This is neither a stock pool
// implementation nor a runtime parity claim.
func TestTypedIRGenericFullCapacityClearSource(t *testing.T){
    root:=t.TempDir()
    source:=`package main
type Cell struct { n int }
func recycle[T any](s []T, limit int) []T {
    if cap(s)>limit { return nil }
    full:=s[:cap(s)]
    clear(full)
    return full[:0]
}
func main(){
    a:=make([]int,2,5)
    all:=a[:cap(a)]
    all[4]=67
    result:=recycle(a,5)
    println(result!=nil,len(result),cap(result),all[4]==0)
    c:=&Cell{n:19}
    b:=make([]*Cell,1,4)
    cells:=b[:cap(b)]
    cells[3]=c
    p:=recycle(b,4)
    println(p!=nil,len(p),cap(p),cells[3]==nil,c.n==19)
    keep:=make([]int,1,3)
    keep[0]=8
    rejected:=recycle(keep,2)
    println(rejected==nil,keep[0]==8)
}`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/fullcapclear\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual ordinary generic source preparation",e)}
    specializations:=map[IRInstanceID]types.Type{}
    type selectedEmission struct{ fn *IRFunction; lines []string; views [2]IRInstr }
    selected:=map[IRInstanceID]selectedEmission{}
    for _,f:=range p.Functions{
        if f==nil||f.Decl==nil||f.Decl.Name==nil||f.Decl.Name.Name!="recycle"{continue}
        inst:=b.Graph.Instance(f.Instance)
        if inst==nil||inst.Origin==nil||inst.Decl!=f.Decl||inst.Package==nil||inst.Package.Info==nil||
            len(inst.Args)!=1||inst.Signature==nil||inst.Signature.Params().Len()!=2||inst.Signature.Results().Len()!=1||
            len(f.Params)!=2||specializations[f.Instance]!=nil{
            t.Fatal("actual independent generic concrete recycle frame")
        }
        arg:=inst.Args[0]
        slice:=types.NewSlice(arg)
        if !types.Identical(inst.Signature.Params().At(0).Type(),slice)||
            !types.Identical(inst.Signature.Results().At(0).Type(),slice){
            t.Fatal("actual concrete slice header ABI")
        }
        specializations[f.Instance]=arg
        info:=inst.Package.Info
        var capCall,clearCall *ast.CallExpr
        var fullView,zeroView *ast.SliceExpr
        var fullObject *types.Var
        var ret *ast.ReturnStmt
        var guard *ast.IfStmt
        ast.Inspect(f.Body,func(n ast.Node)bool{
            switch x:=n.(type){
            case *ast.IfStmt:
                if guard!=nil{t.Fatal("actual unique recycle capacity guard")};guard=x
            case *ast.AssignStmt:
                if x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
                id,ok:=x.Lhs[0].(*ast.Ident)
                view,ok2:=x.Rhs[0].(*ast.SliceExpr)
                if !ok||!ok2||id.Name!="full"{return true}
                fullObject,_=info.Defs[id].(*types.Var)
                fullView=view
                capCall,_=view.High.(*ast.CallExpr)
            case *ast.CallExpr:
                id,ok:=x.Fun.(*ast.Ident)
                if ok&&info.Uses[id]==types.Universe.Lookup("clear"){clearCall=x}
            case *ast.ReturnStmt:
                if len(x.Results)==1{
                    if view,ok:=x.Results[0].(*ast.SliceExpr);ok{zeroView=view;ret=x}
                }
            }
            return true
        })
        if fullObject==nil||fullView==nil||capCall==nil||clearCall==nil||zeroView==nil||ret==nil||
            fullView.Low!=nil||fullView.Slice3||zeroView.Low!=nil||zeroView.Slice3{
            t.Fatal("actual source full-cap clear and zero-length view syntax")
        }
        if len(capCall.Args)!=1||len(clearCall.Args)!=1{t.Fatal("actual canonical single argument observations")}
        capIdent,ok:=capCall.Fun.(*ast.Ident)
        sIdent,ok2:=fullView.X.(*ast.Ident)
        capArg,ok3:=capCall.Args[0].(*ast.Ident)
        clearArg,ok4:=clearCall.Args[0].(*ast.Ident)
        zeroArg,ok5:=zeroView.X.(*ast.Ident)
        sourceParam:=info.Uses[sIdent]
        if !ok||!ok2||!ok3||!ok4||!ok5||len(capCall.Args)!=1||len(clearCall.Args)!=1||
            info.Uses[capIdent]!=types.Universe.Lookup("cap")||sourceParam==nil||info.Uses[capArg]!=sourceParam||
            info.Uses[clearArg]!=fullObject||info.Uses[zeroArg]!=fullObject{
            t.Fatal("actual canonical capacity and clear source objects")
        }
        zeroConst:=info.Types[zeroView.High].Value
        if zeroConst==nil||zeroConst.Kind()!=constant.Int||constant.Sign(zeroConst)!=0{t.Fatal("actual literal zero length return")}
        fullSlot:=b.locals[f.Instance][fullObject]
        if fullSlot==0||p.Symbols[fullSlot].Object!=fullObject||p.Symbols[f.Params[0]].Object!=sourceParam{
            t.Fatal("actual concrete declaration and source formal slots")
        }
        type point struct{ block IRBlockID; index int; op IRInstr }
        find:=func(op IROp,n ast.Node)point{
            var found point
            count:=0
            for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
                if i.Op==op&&i.Span==p.SpanNode(n){found=point{bb.ID,j,i};count++}
            }}
            if count!=1{t.Fatalf("actual unique typed source operation %v count %d",op,count)}
            return found
        }
        capIR:=find(IRCap,capCall)
        fullIR:=find(IRSliceView,fullView)
        clearIR:=find(IRClear,clearCall)
        zeroIR:=find(IRSliceView,zeroView)
        fullLoad:=find(IRLoad,fullView.X)
        capLoad:=find(IRLoad,capCall.Args[0])
        clearLoad:=find(IRLoad,clearCall.Args[0])
        zeroLoad:=find(IRLoad,zeroView.X)
        slotLoad:=func(x point,slot IRSymbolID)bool{
            if len(x.op.Places)!=1||len(x.op.Results)!=1||x.op.Places[0]==0||
                int(x.op.Places[0])>=len(f.Places){return false}
            pl:=f.Places[x.op.Places[0]]
            return pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Span==x.op.Span
        }
        if !slotLoad(fullLoad,f.Params[0])||!slotLoad(capLoad,f.Params[0])||
            !slotLoad(clearLoad,fullSlot)||!slotLoad(zeroLoad,fullSlot){
            t.Fatal("actual original/evaluated slice header loads")
        }
        if capIR.block!=fullIR.block||fullLoad.block!=fullIR.block||capLoad.block!=fullIR.block||
            !(fullLoad.index<capLoad.index&&capLoad.index<capIR.index&&capIR.index<fullIR.index)||
            len(capIR.op.Inputs)!=1||len(capIR.op.Results)!=1||capIR.op.Inputs[0]!=capLoad.op.Results[0]||
            capIR.op.Symbol==0||p.Symbols[capIR.op.Symbol].Object!=types.Universe.Lookup("cap")||
            fullIR.op.BoundMask!=2||len(fullIR.op.Inputs)!=2||len(fullIR.op.Results)!=1||len(fullIR.op.Places)!=0||
            fullIR.op.Inputs[0]!=fullLoad.op.Results[0]||fullIR.op.Inputs[1]!=capIR.op.Results[0]{
            t.Fatal("actual source evaluation order and capacity-bound view operands")
        }
        if fullIR.block!=clearIR.block||clearLoad.block!=clearIR.block||zeroLoad.block!=zeroIR.block||
            zeroIR.block!=clearIR.block||!(fullIR.index<clearLoad.index&&clearLoad.index<clearIR.index&&clearIR.index<zeroLoad.index&&zeroLoad.index<zeroIR.index)||
            len(clearIR.op.Inputs)!=1||len(clearIR.op.Results)!=0||clearIR.op.Inputs[0]!=clearLoad.op.Results[0]||
            clearIR.op.Symbol==0||p.Symbols[clearIR.op.Symbol].Object!=types.Universe.Lookup("clear")||
            zeroIR.op.BoundMask!=2||len(zeroIR.op.Inputs)!=2||len(zeroIR.op.Results)!=1||
            zeroIR.op.Inputs[0]!=zeroLoad.op.Results[0]{
            t.Fatal("actual clear-before-zero-length-view custody")
        }
        stores,returned:=0,0
        var fullStore IRInstr
        var returnTerm IRTerminator
        for _,bb:=range f.Blocks[1:]{
            for j,i:=range bb.Instrs{
                if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1&&i.Places[0]!=0&&int(i.Places[0])<len(f.Places)&&f.Places[i.Places[0]].Symbol==fullSlot{
                    if bb.ID!=fullIR.block||j<=fullIR.index||j>=clearLoad.index||i.Inputs[0]!=fullIR.op.Results[0]{
                        t.Fatal("actual full-cap header stored before clear")
                    }
                    fullStore=i
                    stores++
                }
            }
            if bb.Term.Kind==IRReturn&&bb.Term.Span==p.SpanNode(ret)&&len(bb.Term.Inputs)==1&&
                bb.Term.Inputs[0]==zeroIR.op.Results[0]{returnTerm=bb.Term;returned++}
        }
        zero:=find(IRConst,zeroView.High)
        if zero.block!=zeroIR.block||zero.index>=zeroIR.index||len(zero.op.Results)!=1||
            zero.op.Results[0]!=zeroIR.op.Inputs[1]||zero.op.Constant==nil||constant.Sign(zero.op.Constant)!=0||
            stores!=1||returned!=1{t.Fatal("actual literal zero high bound and full-cap return")}
        // Rejoin the checked strict capacity gate to the exact
        // sampled header and limit formal. The selected false edge
        // must reach the complete clear-and-return path above.
        if guard==nil||guard.Init!=nil||guard.Else!=nil||len(guard.Body.List)!=1{t.Fatal("actual original recycle capacity guard")}
        condition,ok:=guard.Cond.(*ast.BinaryExpr)
        if !ok||condition.Op!=token.GTR{t.Fatal("actual strict source capacity limit")}
        guardCap,ok:=condition.X.(*ast.CallExpr)
        guardLimit,ok2:=condition.Y.(*ast.Ident)
        if !ok||!ok2||len(guardCap.Args)!=1||guardCap.Ellipsis.IsValid(){t.Fatal("actual checked capacity guard operands")}
        guardFun,ok:=guardCap.Fun.(*ast.Ident)
        guardArg,ok2:=guardCap.Args[0].(*ast.Ident)
        if !ok||!ok2||info.Uses[guardFun]!=types.Universe.Lookup("cap")||
            info.Uses[guardArg]!=sourceParam||info.Uses[guardLimit]!=p.Symbols[f.Params[1]].Object{
            t.Fatal("actual source guard original header and checked limit formal")
        }
        guardLoad:=find(IRLoad,guardCap.Args[0])
        guardCapacity:=find(IRCap,guardCap)
        limitLoad:=find(IRLoad,guardLimit)
        gt:=find(IRBinary,condition)
        if !slotLoad(guardLoad,f.Params[0])||!slotLoad(limitLoad,f.Params[1])||
            len(guardCapacity.op.Inputs)!=1||len(guardCapacity.op.Results)!=1||
            guardCapacity.op.Symbol==0||p.Symbols[guardCapacity.op.Symbol].Object!=types.Universe.Lookup("cap")||
            guardCapacity.op.Inputs[0]!=guardLoad.op.Results[0]||gt.op.Token!=token.GTR||
            len(gt.op.Inputs)!=2||len(gt.op.Results)!=1||gt.op.Inputs[0]!=guardCapacity.op.Results[0]||gt.op.Inputs[1]!=limitLoad.op.Results[0]||
            guardLoad.block!=gt.block||guardCapacity.block!=gt.block||limitLoad.block!=gt.block||
            !(guardLoad.index<guardCapacity.index&&guardCapacity.index<limitLoad.index&&limitLoad.index<gt.index){
            t.Fatal("actual selected strict capacity guard source/IR dataflow")
        }
        branch:=f.Blocks[gt.block].Term
        if f.Entry!=gt.block||branch.Kind!=IRBranch||branch.Span!=p.SpanNode(guard)||len(branch.Inputs)!=1||branch.Inputs[0]!=gt.op.Results[0]||
            len(branch.Targets)!=2||branch.Targets[0]==0||branch.Targets[1]==0||branch.Targets[0]==branch.Targets[1]||
            int(branch.Targets[0])>=len(f.Blocks)||int(branch.Targets[1])>=len(f.Blocks){
            t.Fatal("actual selected strict capacity guard branch")
        }
        trueBlock,falseBlock:=f.Blocks[branch.Targets[0]],f.Blocks[branch.Targets[1]]
        yes,ok:=guard.Body.List[0].(*ast.ReturnStmt)
        if !ok||len(yes.Results)!=1||trueBlock.Term.Kind!=IRReturn||trueBlock.Term.Span!=p.SpanNode(yes)||len(trueBlock.Term.Inputs)!=1||
            falseBlock.Term.Kind!=IRJump||falseBlock.Term.Span!=p.SpanNode(guard)||len(falseBlock.Term.Targets)!=1||
            falseBlock.Term.Targets[0]!=fullIR.block||len(falseBlock.Instrs)!=0{
            t.Fatal("actual over-limit nil return and false edge to selected full-cap clearing body")
        }
        nilIdent,ok:=yes.Results[0].(*ast.Ident)
        if !ok||info.Uses[nilIdent]!=types.Universe.Lookup("nil"){t.Fatal("actual checked guard returns nil")}
        nilResult:=trueBlock.Term.Inputs[0]
        if nilResult==0||int(nilResult)>=len(f.Values){t.Fatal("actual guard returned value")}
        nilType:=f.Values[nilResult].Type
        if nilType==0||int(nilType)>=len(p.Types)||p.Types[nilType].Go==nil||!types.Identical(p.Types[nilType].Go,slice){
            t.Fatal("actual typed nil result slice")
        }
        nilCount:=0
        for _,i:=range trueBlock.Instrs{
            if i.Op==IRZero&&len(i.Results)==1&&i.Results[0]==nilResult&&len(i.Inputs)==0&&len(i.Places)==0&&i.Symbol==0{
                nilCount++
            }
        }
        if nilCount!=1{t.Fatal("actual selected typed nil return producer")}
        // The two concrete slices have ordinary i64 and ordinary
        // typed Cell pointer storage. Recover the exact record ID
        // from the checked nominal, not the instruction renderer.
        nilElement:="i64"
        if !types.Identical(arg,types.Typ[types.Int]){
            ptr,ok:=arg.(*types.Pointer)
            if !ok{t.Fatal("actual expected pointer element specialization")}
            var rid IRTypeID
            for _,row:=range p.Types[1:]{
                if row.Go!=nil&&types.Identical(row.Go,ptr.Elem()){
                    if rid!=0{t.Fatal("actual unique checked pointer record carrier")};rid=row.ID
                }
            }
            if rid==0{t.Fatal("actual pointer record carrier")}
            nilElement=fmt.Sprintf("crate::go_memory::Ptr<crate::go_memory_types::Record_%d>",rid)
        }
        if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("actual ordinary generic concrete function",e)}
        // Build the expected physical operations independently from
        // the exact source-authenticated SSA results and local slots.
        // Only the repository's stable identifier naming convention
        // is shared; no instruction or terminator renderer is used.
        localName:=func(slot IRSymbolID)string{
            return fmt.Sprintf("v_%d_%s",slot,name(p.Symbols[slot].Name))
        }
        original:=localName(f.Params[0])
        saved:=localName(fullSlot)
        loadLine:=func(result IRValueID,slot string)string{
            return fmt.Sprintf("t_%d = (%s).load();",result,slot)
        }
        viewLine:=func(view IRInstr)string{
            return fmt.Sprintf("t_%d = (t_%d).view(None, Some(i64::try_from(t_%d.clone()).unwrap_or(-1)), None);",
                view.Results[0],view.Inputs[0],view.Inputs[1])
        }
        selected[f.Instance]=selectedEmission{f,[]string{
            fmt.Sprintf("let mut pc: u32 = %d;\nloop {\nmatch pc {",gt.block),
            fmt.Sprintf("\n%d => {\n",gt.block),
            loadLine(guardLoad.op.Results[0],original),
            fmt.Sprintf("t_%d = (t_%d).cap();",guardCapacity.op.Results[0],guardCapacity.op.Inputs[0]),
            loadLine(limitLoad.op.Results[0],localName(f.Params[1])),
            fmt.Sprintf("t_%d = (t_%d > t_%d);",gt.op.Results[0],gt.op.Inputs[0],gt.op.Inputs[1]),
            fmt.Sprintf("pc = if t_%d { %d } else { %d };",gt.op.Results[0],trueBlock.ID,falseBlock.ID),
            fmt.Sprintf("\n%d => {\n",trueBlock.ID),
            fmt.Sprintf("t_%d = <crate::go_memory::Slice<%s>>::default();",nilResult,nilElement),
            fmt.Sprintf("return t_%d.clone();",nilResult),
            fmt.Sprintf("\n%d => {\n",falseBlock.ID),
            fmt.Sprintf("pc = %d;",fullIR.block),
            fmt.Sprintf("\n%d => {\n",fullIR.block),
            loadLine(fullLoad.op.Results[0],original),
            loadLine(capLoad.op.Results[0],original),
            fmt.Sprintf("t_%d = (t_%d).cap();",capIR.op.Results[0],capIR.op.Inputs[0]),
            viewLine(fullIR.op),
            fmt.Sprintf("(%s).store((t_%d).clone());",saved,fullStore.Inputs[0]),
            loadLine(clearLoad.op.Results[0],saved),
            fmt.Sprintf("(t_%d).clear();",clearIR.op.Inputs[0]),
            loadLine(zeroLoad.op.Results[0],saved),
            fmt.Sprintf("t_%d = (0i64);",zero.op.Results[0]),
            viewLine(zeroIR.op),
            fmt.Sprintf("return t_%d.clone();",returnTerm.Inputs[0]),
        },[2]IRInstr{fullIR.op,zeroIR.op}}
    }
    if len(specializations)!=2{t.Fatal("actual distinct scalar and pointer element instantiations",len(specializations))}
    scalar,pointer:=0,0
    for _,arg:=range specializations{
        if types.Identical(arg,types.Typ[types.Int]){scalar++;continue}
        if ptr,ok:=arg.(*types.Pointer);ok{
            if named,ok:=ptr.Elem().(*types.Named);ok&&named.Obj().Name()=="Cell"{pointer++}
        }
    }
    if scalar!=1||pointer!=1{t.Fatal("actual concrete int and local pointer element source roots")}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual generic full-capacity clearing ordinary source emission",e)}
    rust:=string(p.Compiler.files["src/go/main.rs"])
    // Physical emission must belong to each concrete instance, not
    // a count shared across main or a different specialization.
    if len(selected)!=2{t.Fatal("actual selected emission roster")}
    for id,plan:=range selected{
        if plan.fn==nil||plan.fn.Instance!=id||b.functions[id]!=plan.fn.Symbol{
            t.Fatal("actual emitted concrete function identity")
        }
        renderer:=irRustEmitter{p:p,interfaces:q,fn:plan.fn}
        marker:="pub fn "+renderer.unqualified(plan.fn.Symbol)+"("
        if strings.Count(rust,marker)!=1{t.Fatal("actual unique concrete function source marker",id,marker)}
        at:=strings.Index(rust,marker)
        body:=rust[at:]
        if next:=strings.Index(body[len(marker):],"\npub fn ");next>=0{
            body=body[:len(marker)+next]
        }
        if strings.Count(body,".clear()")!=1||strings.Count(body,".view(")!=2{
            t.Fatal("actual distinct clear and two views in concrete specialization",id)
        }
        // Independent physical operand oracle: this expected syntax
        // is not obtained from the production instruction renderer.
        // The high-bound SSA values were individually authenticated
        // above from the source cap and zero literal, respectively.
        lastView:=-1
        for _,view:=range plan.views{
            if view.Op!=IRSliceView||view.BoundMask!=2||len(view.Inputs)!=2||len(view.Results)!=1{
                t.Fatal("actual checked explicit high-only source view",id)
            }
            want:=fmt.Sprintf("t_%d = (t_%d).view(None, Some(i64::try_from(t_%d.clone()).unwrap_or(-1)), None);",
                view.Results[0],view.Inputs[0],view.Inputs[1])
            where:=strings.Index(body,want)
            if strings.Count(body,want)!=1||where<=lastView{
                t.Fatal("actual independent capacity/zero high-bound operands in specialization",id,want)
            }
            lastView=where
        }
        consumed:=0
        for _,line:=range plan.lines{
            if line==""||strings.Count(body,line)!=1{
                t.Fatal("actual single independently expected physical source operation",id,line)
            }
            relative:=strings.Index(body[consumed:],line)
            if relative<0{t.Fatal("actual ordered independently expected physical source operation",id,line)}
            consumed+=relative+len(line)
        }
    }
}
