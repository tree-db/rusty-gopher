package compiler

import (
    "go/ast"
    "go/types"
    "testing"
)

func TestTypedIRPrivateLocalErrorWriteObservation(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
type problem int
func(problem)Error()string{return "problem"}
func produce(n int)error {if n==0{return nil};return problem(n)}
func observe(e error)int {if e==nil{return 0};return 1}
func sample(n int)int{
    var err error
    err=produce(n)
    if err!=nil{
        r:=observe(err)
        err=produce(0)
        return r
    }
    if n<0{err=produce(2)}
    return observe(err)
}
func loop(n int)int{
    var err error
    total:=0
    for i:=0;i<n;i++{
        err=produce(i)
        if err!=nil{total+=observe(err)}
    }
    return total
}
func main(){println(sample(1),loop(3))}
`
    p:=readableStraightActualSource(t,source)
    q,_,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil{t.Fatal("actual ordinary checked source",e)}
    b:=q.familyBindings
    seen:=0
    for _,f:=range p.Functions{
        if f.Decl==nil||f.Decl.Name.Name!="sample"&&f.Decl.Name.Name!="loop"{continue}
        seen++
        t.Run(f.Decl.Name.Name,func(t *testing.T){
            src:=p.SourcePackage(f.Package)
            var obj *types.Var
            ast.Inspect(f.Body,func(n ast.Node)bool{
                if id,ok:=n.(*ast.Ident);ok&&id.Name=="err"{
                    if v,ok:=src.Info.Defs[id].(*types.Var);ok{if obj!=nil&&obj!=v{t.Fatal("unexpected authored lexical shadow")};obj=v}
                }
                return true
            })
            if obj==nil{t.Fatal("actual authored lexical slot")}
            // Independent positive oracle: bind the actual source assignment
            // to the exact original direct producer call and sampled
            // argument. Do not derive the expected writer from the proof.
            producer,pok:=src.Type.Scope().Lookup("produce").(*types.Func)
            observer,ook:=src.Type.Scope().Lookup("observe").(*types.Func)
            if !pok||!ook||producer.Origin()!=producer||observer.Origin()!=observer||producer.Pkg()!=src.Type||observer.Pkg()!=src.Type{
                t.Fatal("missing exact authored checked callable declarations")
            }
            var argument *types.Var
            if f.Decl.Name.Name=="sample"{
                if len(f.Decl.Type.Params.List)!=1||len(f.Decl.Type.Params.List[0].Names)!=1{t.Fatal("actual sample param")}
                argument,_=src.Info.Defs[f.Decl.Type.Params.List[0].Names[0]].(*types.Var)
            }else{
                ast.Inspect(f.Body,func(n ast.Node)bool{
                    st,yes:=n.(*ast.ForStmt);if !yes{return true}
                    init,yes:=st.Init.(*ast.AssignStmt)
                    if !yes||len(init.Lhs)!=1{t.Fatal("actual loop initialization")}
                    id,yes:=init.Lhs[0].(*ast.Ident);if !yes{t.Fatal("actual loop counter")}
                    v,yes:=src.Info.Defs[id].(*types.Var);if !yes||argument!=nil{t.Fatal("actual unique loop counter")}
                    argument=v
                    return true
                })
            }
            if argument==nil{t.Fatal("actual intended producer argument")}
            var assignment *ast.AssignStmt
            var call *ast.CallExpr
            var lhs *ast.Ident
            ast.Inspect(f.Body,func(n ast.Node)bool{
                a,yes:=n.(*ast.AssignStmt)
                if !yes||len(a.Lhs)!=1||len(a.Rhs)!=1{return true}
                l,yes:=a.Lhs[0].(*ast.Ident);if !yes||src.Info.Uses[l]!=obj{return true}
                c,yes:=a.Rhs[0].(*ast.CallExpr);if !yes||len(c.Args)!=1{return true}
                fn,yes:=c.Fun.(*ast.Ident);if !yes||src.Info.Uses[fn]!=producer{return true}
                arg,yes:=c.Args[0].(*ast.Ident);if !yes||src.Info.Uses[arg]!=argument{return true}
                if assignment!=nil{t.Fatal("ambiguous original intended assignment")}
                assignment,call,lhs=a,c,l
                return true
            })
            if assignment==nil||call==nil||lhs==nil||assignment.Tok.String()!="="{
                t.Fatal("missing exact source assignment to actual local error")
            }
            assignmentSpan,callSpan,lhsSpan:=p.SpanNode(assignment),p.SpanNode(call),p.SpanNode(lhs)
            if assignmentSpan.File==0||int(assignmentSpan.File)>=len(p.Files)||
                callSpan.File!=assignmentSpan.File||lhsSpan.File!=assignmentSpan.File{
                t.Fatal("different actual assignment/call source custody")
            }
            text:=p.Files[assignmentSpan.File].Source
            witness:="err=produce(n)";if f.Decl.Name.Name=="loop"{witness="err=produce(i)"}
            if assignmentSpan.Start<0||assignmentSpan.End>len(text)||assignmentSpan.Start>=assignmentSpan.End||
                string(text[assignmentSpan.Start:assignmentSpan.End])!=witness||
                callSpan.Start!=assignmentSpan.Start+len("err=")||callSpan.End!=assignmentSpan.End||
                lhsSpan.Start!=assignmentSpan.Start||lhsSpan.End!=assignmentSpan.Start+len("err"){
                t.Fatal("different exact authored assignment and call spans")
            }
            ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
            if !yes||ref.Kind!=typedIRDirectFunction||ref.Origin!=producer||ref.Instance==0||ref.Signature==nil||
                !types.Identical(ref.Signature,producer.Type()){
                t.Fatal("different original intended producer instance")
            }
            var producerBlock IRBlockID
            producerRow:=-1
            var exactValue IRValueID
            for _,block:=range f.Blocks[1:]{
                for row,op:=range block.Instrs{
                    if op.Span!=callSpan||op.Op!=IRCall{continue}
                    if producerRow>=0||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=producer||
                        b.functions[ref.Instance]!=op.Symbol||op.Instance!=ref.Instance||op.Callee!=0||op.Receiver!=IRReceiverNone||
                        op.Closure!=0||len(op.Inputs)!=1||len(op.Results)!=1{
                        t.Fatal("different physical original source call")
                    }
                    v:=op.Results[0]
                    typ,err:=irInterfaceValueType(p,f,v)
                    if v==0||err!=nil||!types.Identical(typ,obj.Type()){t.Fatal("different actual producer result",err)}
                    producerBlock,producerRow,exactValue=block.ID,row,v
                }
            }
            if producerRow<0||exactValue==0{t.Fatal("missing unique actual producer value")}
            type site struct {block IRBlockID;row int;arg IRValueID}
            var uses []site
            for _,block:=range f.Blocks[1:]{
                for row,i:=range block.Instrs{
                    if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==observer{
                        if len(i.Inputs)!=1{t.Fatal("actual sampled call input")}
                        uses=append(uses,site{block.ID,row,i.Inputs[0]})
                    }
                }
            }
            want:=2;if f.Decl.Name.Name=="loop"{want=1}
            if len(uses)!=want{t.Fatal("different actual observation count",len(uses),want)}
            // Sort by source spans, not physical block numbering: the
            // true branch observation comes before the join observation.
            for i:=0;i<len(uses);i++{for j:=i+1;j<len(uses);j++{
                a,z:=uses[i],uses[j]
                if f.Blocks[a.block].Instrs[a.row].Span.Start>f.Blocks[z.block].Instrs[z.row].Span.Start{
                    uses[i],uses[j]=z,a
                }
            }}
            got,ok:=typedIRObserveLocalErrorWrite(p,b,f,obj,uses[0].arg)
            if !ok||got.Block==uses[0].block||got.Block!=producerBlock||got.Row<=producerRow||got.Value!=exactValue{
                t.Fatalf("missing genuine earlier block store observation: %+v %v",got,ok)
            }
            writer:=f.Blocks[got.Block].Instrs[got.Row]
            if writer.Op!=IRStore||writer.Span!=assignmentSpan||got.Ordinal!=0||len(writer.Inputs)!=1||
                writer.Inputs[0]!=exactValue||len(writer.Places)!=1||writer.Places[0]==0||
                int(writer.Places[0])>=len(f.Places){
                t.Fatal("different actual store of exact authored source call value")
            }
            place:=f.Places[writer.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol!=b.locals[f.Instance][obj]||place.Span!=lhsSpan{
                t.Fatal("different actual authored error destination")
            }
            if want==2{
                if _,safe:=typedIRObserveLocalErrorWrite(p,b,f,obj,uses[1].arg);safe{
                    t.Fatal("two distinct possible branch stores became one")
                }
            }
            // Captured local evidence is a hard refusal even though
            // the original physical store and guard are identical.
            slot:=b.locals[f.Instance][obj]
            old:=append([]IRSymbolID(nil),f.CapturedCells...)
            f.CapturedCells=append(f.CapturedCells,slot)
            _,safe:=typedIRObserveLocalErrorWrite(p,b,f,obj,uses[0].arg)
            f.CapturedCells=old
            restored,again:=typedIRObserveLocalErrorWrite(p,b,f,obj,uses[0].arg)
            if safe||!again||restored!=got||verifyTypedIR(p)!=nil{
                t.Fatal("copied escaped slot or exact inverse")
            }
        })
    }
    if seen!=2{t.Fatal("missing actual distinct authored frames",seen)}
}

func TestTypedIRDirectFamiliesPreciseOrdinaryLocalErrorLoads(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
type firstIssue int
func(firstIssue) Error()string{return "first"}
type laterIssue int
func(laterIssue) Error()string{return "later"}
func firstValue(n int)error{return firstIssue(n)}
func laterValue(n int)error{return laterIssue(n)}
func sink(e error)int{if e==nil{return 0};return 1}
func sample(flag,choose bool)int{
    var err error
    err=firstValue(1)
    shadow:=laterValue(9)
    _=shadow
    if flag{
        n:=sink(err)
        err=laterValue(2)
        return n
    }
    if choose{err=laterValue(3)}
    return sink(err)
}
func alias(flag bool)int{
    var err error
    err=firstValue(4)
    if flag{
        n:=sink(err)
        _=&err
        return n
    }
    err=laterValue(5)
    return sink(err)
}
func repeated(n int)int{
    var err error
    total:=0
    for i:=0;i<n;i++{
        err=firstValue(i)
        if i&1==0{total+=sink(err)}
        err=laterValue(i)
    }
    return total
}
func main(){println(sample(true,false),alias(true),repeated(3))}
`
    p:=readableStraightActualSource(t,source)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||q.familyBindings==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary family graph",err)}
    b:=q.familyBindings
    if !typedIRLocalErrorOrdinaryProfile(p,b)||q.nativeReturned!=nil{t.Fatal("different ordinary default source profile")}
    type loadSite struct{load IRValueID;place IRPlaceID;span IRSpan}
    type frame struct{f *IRFunction;src *Package;slot,shadow IRSymbolID;producer IRValueID;loads []loadSite}
    producerOf:=func(f *IRFunction,id IRValueID)(IRInstr,bool){
        var found IRInstr;count:=0
        for _,block:=range f.Blocks{for _,op:=range block.Instrs{for _,v:=range op.Results{
            if v==id{found=op;count++}
        }}}
        return found,count==1
    }
    actualFrame:=func(name string)frame{
        t.Helper()
        var out frame
        for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name==name{if out.f!=nil{t.Fatal("ambiguous actual source frame",name)};out.f=f}}
        if out.f==nil{t.Fatal("missing actual frame",name)}
        f:=out.f;src:=p.SourcePackage(f.Package);out.src=src
        var errVar,shadowVar *types.Var
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if id,ok:=n.(*ast.Ident);ok{
                if v,ok:=src.Info.Defs[id].(*types.Var);ok{
                    switch id.Name{case "err":if errVar!=nil{t.Fatal("ambiguous actual local error")};errVar=v
                    case "shadow":if shadowVar!=nil{t.Fatal("ambiguous actual shadow")};shadowVar=v}
                }
            }
            return true
        })
        if errVar==nil||!types.Identical(errVar.Type(),types.Universe.Lookup("error").Type()){t.Fatal("missing actual checked error local")}
        out.slot=b.locals[f.Instance][errVar]
        if shadowVar!=nil{out.shadow=b.locals[f.Instance][shadowVar]}
        if out.slot==0{t.Fatal("missing actual bound err slot")}
        first,sink:=src.Type.Scope().Lookup("firstValue"),src.Type.Scope().Lookup("sink")
        if first==nil||sink==nil{t.Fatal("missing checked source callees")}
        var calls []*ast.CallExpr
        var firstCall *ast.CallExpr
        ast.Inspect(f.Body,func(n ast.Node)bool{
            call,ok:=n.(*ast.CallExpr);if !ok{return true}
            id,ok:=call.Fun.(*ast.Ident);if !ok{return true}
            if src.Info.Uses[id]==first{
                if firstCall!=nil{t.Fatal("ambiguous actual first producer")};firstCall=call
            }
            if src.Info.Uses[id]==sink{
                if len(call.Args)!=1{t.Fatal("different actual sink argument")}
                arg,ok:=call.Args[0].(*ast.Ident)
                if !ok||src.Info.Uses[arg]!=errVar{t.Fatal("different actual sink error slot")}
                calls=append(calls,call)
            }
            return true
        })
        if firstCall==nil||len(calls)==0{t.Fatal("missing actual intended producer or sink calls")}
        for _,block:=range f.Blocks{for _,op:=range block.Instrs{
            if op.Op==IRCall&&op.Span==p.SpanNode(firstCall){
                if out.producer!=0||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=first||
                    len(op.Results)!=1{t.Fatal("different actual first producer operation")}
                out.producer=op.Results[0]
            }
        }}
        if out.producer==0{t.Fatal("missing unique actual first result")}
        for _,call:=range calls{
            count:=0;var site loadSite
            for _,block:=range f.Blocks{for _,op:=range block.Instrs{
                if op.Op!=IRCall||op.Span!=p.SpanNode(call){continue}
                count++
                if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=sink||len(op.Inputs)!=1{t.Fatal("different actual selected sink call")}
                v:=op.Inputs[0]
                load,ok:=producerOf(f,v)
                if !ok||load.Op!=IRLoad||len(load.Places)!=1||load.Span!=p.SpanNode(call.Args[0]){
                    t.Fatal("missing actual sampled sink local")
                }
                pl:=f.Places[load.Places[0]]
                if pl.Kind!=IRPlaceSymbol||pl.Symbol!=out.slot||pl.Span!=load.Span{t.Fatal("different actual selected local place")}
                site=loadSite{v,pl.ID,load.Span}
            }}
            if count!=1{t.Fatal("missing unique actual sink call")}
            out.loads=append(out.loads,site)
        }
        return out
    }
    sample,alias,loop:=actualFrame("sample"),actualFrame("alias"),actualFrame("repeated")
    if len(sample.loads)!=2||len(alias.loads)!=2||len(loop.loads)!=1||sample.shadow==0||sample.shadow==sample.slot{
        t.Fatal("different authored current load roster")
    }
    // Independently keep the old frame index before the new refinement,
    // to ensure the positive is a genuine cross-block improvement.
    for _,x:=range []frame{sample,alias,loop}{
        old:=directFamilyFunction(p,x.f)
        if old==nil||old.lastLoad[x.loads[0].load]!=0||len(old.writes[x.slot])<2{
            t.Fatal("not an actual old cross-block all-writes fallback",x.f.Decl.Name.Name)
        }
    }
    families:=prepareTypedIRDirectFamilies(q)
    firstType:=sample.src.Type.Scope().Lookup("firstIssue").Type()
    laterType:=sample.src.Type.Scope().Lookup("laterIssue").Type()
    singleFirst:=func(m *typedIRDirectFunctionFamily,id IRValueID)bool{
        if m==nil||len(m.values[id])!=1{return false}
        for atom:=range m.values[id]{
            return atom.kind==directFamilyConcrete&&atom.typ!=0&&int(atom.typ)<len(p.Types)&&
                types.Identical(p.Types[atom.typ].Go,firstType)
        }
        return false
    }
    for _,x:=range []frame{sample,loop}{
        m:=families.functions[x.f]
        if m==nil||m.lastLoad[x.loads[0].load]!=x.producer||!singleFirst(m,x.loads[0].load){
            t.Fatal("actual refined load not solely the original first concrete family",x.f.Decl.Name.Name)
        }
    }
    // Multiple predecessor definitions still use the previous conservative
    // initial-nil/all-writes semantics, including the later nominal family.
    m:=families.functions[sample.f]
    merge:=sample.loads[1].load
    hasNil,hasFirst,hasLater:=false,false,false
    for atom:=range m.values[merge]{
        if atom.kind==directFamilyNil{hasNil=true;continue}
        if atom.kind!=directFamilyConcrete||atom.typ==0||int(atom.typ)>=len(p.Types){t.Fatal("different actual fallback family atom",atom)}
        if types.Identical(p.Types[atom.typ].Go,firstType){hasFirst=true}else if types.Identical(p.Types[atom.typ].Go,laterType){hasLater=true}else{t.Fatal("different actual fallback concrete family",atom)}
    }
    if m.lastLoad[merge]!=0||len(m.values[merge])!=3||!hasNil||!hasFirst||!hasLater{
        t.Fatal("ambiguous actual branch join must retain conservative fallback")
    }
    aliased:=families.functions[alias.f]
    if aliased==nil||!aliased.escaped[alias.slot]||aliased.lastLoad[alias.loads[0].load]!=0{
        t.Fatal("actual addressed error slot incorrectly refined")
    }

    // Independent copied mode bits exercise the consumer gate, not
    // synthetic archived transactions. Keep all other actual checked
    // ordinary graph ownership and source unchanged in each control.
    controls:=[]struct{name string;enter,leave func()}{
        {"archive",func(){p.archiveSource=&typedIROrdinaryArchivedSource{}},func(){p.archiveSource=nil}},
        {"readable",func(){p.Compiler.typedIRReadableModules=true},func(){p.Compiler.typedIRReadableModules=false}},
        {"disposable-terminal",func(){p.archiveDisposableTerminal=&typedIROwnedV12DisposableTerminal{}},func(){p.archiveDisposableTerminal=nil}},
        {"startup-preview",func(){p.archiveStartupPreview=&typedIROwnedArchivedRetainedStartupSelection{}},func(){p.archiveStartupPreview=nil}},
        {"archive-cut",func(){b.Graph.archiveCutObservation=&typedIROwnedV11GraphObservation{}},func(){b.Graph.archiveCutObservation=nil}},
        {"selected-source",func(){b.Graph.selectedSourceProgram=p},func(){b.Graph.selectedSourceProgram=nil}},
        {"manual-graph",func(){b.Graph.manualPlan=&typedIRManualPlan{}},func(){b.Graph.manualPlan=nil}},
    }
    for _,control:=range controls{
        func(){
            control.enter();defer control.leave()
            if typedIRLocalErrorOrdinaryProfile(p,b){t.Fatal("copied mode acquired ordinary consumer scope",control.name)}
            trial:=directFamilyFunction(p,sample.f)
            if trial==nil{t.Fatal("missing actual frame in copied mode",control.name)}
            typedIRRefineDirectLocalErrorLoads(q,trial)
            if trial.lastLoad[sample.loads[0].load]!=0{t.Fatal("copied disallowed profile refined local error",control.name)}
        }()
    }
    if !typedIRLocalErrorOrdinaryProfile(p,b){t.Fatal("ordinary source authority failed exact mode restoration")}

    // Same effective type and valid SSA/physical IR, but the checked AST
    // source still names err. Retargeting the load place to the actual
    // same-typed shadow local cannot obtain the new proof.
    checked:=sample.loads[0];place:=&sample.f.Places[checked.place];saved:=*place
    if p.Symbols[sample.shadow].Type!=saved.Type{t.Fatal("different same-typed shadow place")}
    place.Symbol=sample.shadow
    ordinary:=verifyTypedIR(p)
    copied:=prepareTypedIRDirectFamilies(q)
    bad:=copied.functions[sample.f]
    refused:=bad!=nil&&bad.lastLoad[checked.load]==0
    *place=saved
    restored:=prepareTypedIRDirectFamilies(q).functions[sample.f]
    if ordinary!=nil||!refused||restored==nil||restored.lastLoad[checked.load]!=sample.producer||
        !singleFirst(restored,checked.load)||verifyTypedIR(p)!=nil||q.nativeReturned!=nil||len(p.Compiler.files)!=0{
        t.Fatal("copied same-type local proof or exact inverse, no provider or emission",ordinary)
    }
    t.Log("actual ordinary local error family: 2 earlier singleton producers; 1 ambiguous nil/all-writes fallback; 1 addressed-slot fallback; 7 copied profile refusals; 1 verifier-valid same-type load retarget refused; exact inverse; no native provider or runtime")
}
