package compiler

import (
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only ordinary direct Sprint qualification. No application,
// generated Rust build, callback execution or spread forwarding.
func TestTypedIRDirectSprintActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    prepare:=func(source string)(*IRProgram,*typedIRInterfacePlanner,error){
        t.Helper()
        dir:=t.TempDir()
        for name,data:=range map[string]string{"go.mod":"module example.test/ordinary-direct-sprint\n\ngo 1.23\n","main.go":source}{
            if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
        }
        p,err:=loadTypedIR(dir,".","omit");if err!=nil{return p,nil,err}
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        return p,q,err
    }
    p,q,err:=prepare(`package main
import "fmt"
func value(n int,s string) string {return fmt.Sprint(n,s,n)}
func main(){
    empty:=fmt.Sprint()
    println(empty,fmt.Sprint(1,2),value(3,"middle"))
    fmt.Sprint(true,"",uint64(7))
    println(fmt.Sprintf("%d",8))
}
`)
    if err!=nil||p==nil||q==nil||q.stock==nil||!q.stock.matches(p,q){t.Fatal("actual ordinary direct Sprint source prep",err)}
    pkg:=p.SourcePackage(p.Function(p.Entry).Package)
    if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual direct source package")}
    imported:=pkg.Type.Imports()[0]
    sprint,ok:=imported.Scope().Lookup("Sprint").(*types.Func)
    sprintf,yes:=imported.Scope().Lookup("Sprintf").(*types.Func)
    if !ok||!yes||imported.Path()!="fmt"||!q.ownsStandardImport(pkg.Type,imported){t.Fatal("actual canonical direct fmt startup use")}
    phase:=newTypedIRDirectSprintPhase(q)
    if phase==nil{t.Fatal("actual direct Sprint verified phase")}
    censuses:=map[*IRFunction]*typedIRFmtDomain{}
    calls,live,empty,discard,old:=0,0,0,0,0
    badComposite,badBox,badZero:=false,false,false
    var stringID IRTypeID
    for _,typ:=range p.Types[1:]{if types.Identical(typ.Go,types.Typ[types.String]){stringID=typ.ID;break}}
    if stringID==0{t.Fatal("actual checked string IR type")}
    for _,f:=range p.Functions{
        defs:=map[IRValueID]IRInstr{}
        for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{for _,v:=range i.Results{defs[v]=i}}}
        for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj==sprintf&&i.Op==IRCall{old++}
            if obj!=sprint{continue}
            plan,err:=q.standardInterfaceCall(i.Symbol)
            if err!=nil||plan==nil||plan.kind!=typedIRStdSprint||!q.directSprintSite(f,i)||len(i.Inputs)!=1{
                t.Fatal("actual canonical Sprint direct source receipt",err)
            }
            if !q.directSprintSiteWithPhase(f,i,phase){t.Fatal("actual indexed source receipt differs")}
            if err:=q.proveNativeFmtDomainWithSprintPhase(f,i,plan,phase);err!=nil{t.Fatal("actual shared physical proof differs",err)}
            cached:=phase.frames[f]
            if cached==nil||cached.census==nil{t.Fatal("actual frame census absent")}
            if prior:=censuses[f];prior!=nil&&prior!=cached.census{t.Fatal("actual frame census rebuilt for another site")}
            censuses[f]=cached.census
            if _,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:0,pack:i.Inputs[0],symbol:i.Symbol}];!ok{t.Fatal("actual plain Sprint pack receipt")}
            pack:=defs[i.Inputs[0]]
            if pack.Op==IRZero{empty++}else if pack.Op!=IRComposite{t.Fatal("actual private sequential Sprint argument pack")}
            if len(i.Results)==1{live++}else if len(i.Results)==0{discard++}else{t.Fatal("actual Sprint result shape")}
            find:=func(id IRValueID)*IRInstr{
                var out *IRInstr
                for bi:=range f.Blocks{for j:=range f.Blocks[bi].Instrs{
                    row:=&f.Blocks[bi].Instrs[j]
                    for _,v:=range row.Results{if v==id{if out!=nil{t.Fatal("duplicate actual producer")};out=row}}
                }}
                if out==nil{t.Fatal("missing actual typed producer")}
                return out
            }
            rejectMetadata:=func(label string,mutate func()func()){
                undo:=mutate()
                if !q.directSprintSite(f,i){undo();t.Fatal(label,"original direct checked call must still match")}
                bad:=q.proveNativeFmtDomain(f,i,plan)
                fresh:=newTypedIRDirectSprintPhase(q)
                indexedBad:=q.proveNativeFmtDomainWithSprintPhase(f,i,plan,fresh)
                undo()
                if bad==nil||indexedBad==nil{t.Fatal(label,"unproved instruction metadata admitted")}
                if err:=verifyTypedIR(p);err!=nil{t.Fatal(label,"restored actual IR",err)}
                if err:=q.proveNativeFmtDomain(f,i,plan);err!=nil{t.Fatal(label,"restored original proof",err)}
            }
            if pack.Op==IRComposite&&!badComposite{
                actual:=find(i.Inputs[0])
                rejectMetadata("wrong composite instruction type",func()func(){
                    saved:=actual.Type;actual.Type=stringID;return func(){actual.Type=saved}
                })
                badComposite=true
                if len(actual.Inputs)==0{t.Fatal("actual boxed pack elements")}
                box:=find(actual.Inputs[0])
                rejectMetadata("wrong box instruction type",func()func(){
                    saved:=box.Type;box.Type=stringID;return func(){box.Type=saved}
                })
                badBox=true
            }
            if pack.Op==IRZero&&!badZero{
                if len(f.Locals)==0{t.Fatal("actual adjacent local slot")}
                actual:=find(i.Inputs[0])
                rejectMetadata("storage form instead of empty value",func()func(){
                    saved:=actual.Symbol;actual.Symbol=f.Locals[0];return func(){actual.Symbol=saved}
                })
                badZero=true
            }
            changed:=i;changed.Ellipsis=true
            if q.directSprintSite(f,changed){t.Fatal("altered direct call gained explicit spread authority")}
            calls++
        }}
    }
    if calls!=4||live!=3||empty!=1||discard!=1||old!=1||!badComposite||!badBox||!badZero{t.Fatal("actual direct/default and old formatted source roster",calls,live,empty,discard,old)}
    if len(censuses)!=2||len(phase.frames)!=2||len(phase.files.files)!=1{t.Fatal("actual once-per-frame/file Sprint census",len(censuses),len(phase.frames),len(phase.files.files))}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary direct Sprint source emission",err)}
    mapped:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(mapped,"crate::go_interface_std::print_bytes(")!=4||
        strings.Count(mapped,"checked direct Go fmt.Sprint domain")!=4||
        !strings.Contains(mapped,"crate::go_fmt_scalar::render(")||
        strings.Contains(mapped,"crate::go_interface_std::print_discard(")||
        len(p.Compiler.files["src/go_interface_std.rs"])==0||len(p.Compiler.files["src/go_fmt_scalar.rs"])==0{
        t.Fatal("actual no-I/O Sprint result and existing Sprintf source/asset custody")
    }
    for _,row:=range []struct{name,source string}{
        {"spread",`package main
import "fmt"
func forward(v ...any)string{return fmt.Sprint(v...)}
func main(){println(forward(1,2))}
`},
        {"named-callback",`package main
import "fmt"
type Count int
func(Count)String()string{return "callback"}
func main(){println(fmt.Sprint(Count(3)))}
`},
        {"interface-load",`package main
import "fmt"
func main(){var x any=3;println(fmt.Sprint(x))}
`},
        {"retained",`package main
import "fmt"
func main(){saved:=fmt.Sprint;println(saved(1))}
`},
    }{
        t.Run(row.name,func(t *testing.T){
            p,q,err:=prepare(row.source)
            if p==nil{t.Fatal("adjacent actual checked source did not load",err)}
            if err==nil{err=emitTypedIR(p,q)}
            if err==nil||len(p.Compiler.files)!=0{t.Fatal("adjacent unproved ordinary Sprint scope admitted",err)}
        })
    }
}

 
// Source membership is compared against the old exact lookup in all
// original frame-owner forms, including lifted range bodies. No
// emission or application here.
func TestTypedIRDirectSprintIndexedSourceOwners(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    dir:=t.TempDir()
    source:=`package main
import "fmt"
var seed=fmt.Sprint(1)
func ordinary()string{return fmt.Sprint(2)}
func each(yield func(int)bool){if !yield(1){return}}
func iterator(label string)func(func(int)bool){return each}
func main(){
    f:=func()string{return fmt.Sprint(3)}
    println(seed,ordinary(),f())
    for v:=range iterator(fmt.Sprint(4)){println(v,fmt.Sprint(5))}
}
`
    for name,data:=range map[string]string{"go.mod":"module example.test/ordinary-sprint-source-owners\n\ngo 1.23\n","main.go":source}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("actual checked source owners",err)}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil||b==nil{t.Fatal("actual source owner graph",err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual lowered source owner graph",err)}
    q:=newTypedIRInterfacePlanner(p);q.familyBindings=b
    phase:=newTypedIRDirectSprintPhase(q);if phase==nil{t.Fatal("actual source owner index")}
    type site struct{f *IRFunction;span IRSpan;expr ast.Expr}
    var sites []site
    ordinary,init,closure,rangeBody:=0,0,0,0
    var initSite site
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Body==nil{t.Fatal("actual ordinary entry body")}
    var sourceRange *ast.RangeStmt
    for _,stmt:=range entry.Body.List{if r,ok:=stmt.(*ast.RangeStmt);ok{if sourceRange!=nil{t.Fatal("duplicate actual range statement")};sourceRange=r}}
    if sourceRange==nil{t.Fatal("actual range source")}
    factory,ok:=ast.Unparen(sourceRange.X).(*ast.CallExpr)
    if !ok||len(factory.Args)!=1{t.Fatal("actual iterator factory expression")}
    iteratorArg:=ast.Unparen(factory.Args[0])
    var iteratorSite,rangeSite site
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        if op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        fn,ok:=p.Symbols[op.Symbol].Object.(*types.Func)
        if !ok||fn.Pkg()==nil||fn.Pkg().Path()!="fmt"||fn.Name()!="Sprint"{continue}
        accept:=func(x ast.Expr)bool{
            call,yes:=ast.Unparen(x).(*ast.CallExpr);if !yes{return false}
            ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
            return yes&&ref.Kind==typedIRDirectFunction&&ref.Origin==fn&&ref.Instance==op.Instance
        }
        old,owner,parent,ok:=typedIRWorkerLocalSource(b,f,op.Span,accept)
        indexed,indexedOwner,indexedParent,valid:=phase.sourceLookup(q,f,op.Span,accept)
        if !ok||!valid||old==nil||indexed!=old||indexedOwner!=owner||indexedParent!=parent{
            t.Fatal("indexed actual source owner differs",f.Symbol,op.Span)
        }
        row:=site{f,op.Span,old};sites=append(sites,row)
        switch{case f.InitOwner:init++;initSite=row
        case f.Closure!=0:
            g:=b.Graph.Closure(f.Closure)
            if g==nil{t.Fatal("actual original closure source")}
            if g.Range!=nil{
                if g.Range!=sourceRange||f.Body!=sourceRange.Body{t.Fatal("different actual lifted range body")}
                rangeBody++;rangeSite=row
            }else{closure++}
        default:
            ordinary++
            if f==entry&&old==iteratorArg{iteratorSite=row}
        }
    }}}
    if ordinary!=2||init!=1||closure!=1||rangeBody!=1||len(phase.frames)!=5||len(phase.files.files)!=1||iteratorSite.f!=entry||rangeSite.f==nil||rangeSite.f==entry{
        t.Fatal("actual source frame coverage",ordinary,init,closure,rangeBody,len(phase.frames),len(phase.files.files))
    }
    // The iterator argument belongs to the enclosing frame; the
    // actual range-body call belongs only to the lifted callback.
    for _,pair:=range []struct{row site;other *IRFunction}{{iteratorSite,rangeSite.f},{rangeSite,entry}}{
        accept:=func(x ast.Expr)bool{return x==pair.row.expr}
        if _,_,_,old:=typedIRWorkerLocalSource(b,pair.other,pair.row.span,accept);old{t.Fatal("original wrong range frame accepted")}
        if _,_,_,indexed:=phase.sourceLookup(q,pair.other,pair.row.span,accept);indexed{t.Fatal("indexed wrong range frame accepted")}
    }
    for _,row:=range sites{for _,other:=range sites{
        if row.f==other.f{continue}
        accept:=func(x ast.Expr)bool{return x==row.expr}
        if _,_,_,old:=typedIRWorkerLocalSource(b,other.f,row.span,accept);old{t.Fatal("original other frame accepted")}
        if _,_,_,indexed:=phase.sourceLookup(q,other.f,row.span,accept);indexed{t.Fatal("indexed other frame accepted")}
    }}
    // A second original initializer root containing the exact same
    // checked expression must not turn membership into a boolean.
    info:=p.SourcePackage(initSite.f.Package).Info
    saved:=info.InitOrder
    if len(saved)!=1{t.Fatal("actual single checked initializer root")}
    info.InitOrder=append(append([]*types.Initializer(nil),saved...),saved[0])
    accept:=func(x ast.Expr)bool{return x==initSite.expr}
    _,_,_,old:=typedIRWorkerLocalSource(b,initSite.f,initSite.span,accept)
    _,_,_,indexed:=newTypedIRDirectSprintPhase(q).sourceLookup(q,initSite.f,initSite.span,accept)
    info.InitOrder=saved
    if old||indexed{t.Fatal("ambiguous actual initializer membership accepted")}
}
