package compiler

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/types"
    "strconv"
)

// A disposable diagnostic program is never returned or made available to
// ordinary emission. Its one actual checked source body and canonical
// opaque stock call boundaries are locally lowered and verified only.

type typedIRArchiveDiagnosticLocalBodyCall struct {
    Site typedIRArchiveDiagnosticSourceCall `json:"site"`
    Signature string `json:"signature"`
    Inputs []string `json:"input_types"`
    Results []string `json:"result_types"`
}
type typedIRArchiveLocalIRSpan struct {
    Known bool `json:"known"`
    Start int `json:"go_start,omitempty"`
    End int `json:"go_end,omitempty"`
}
type typedIRArchiveLocalIRFormal struct {
    Index int `json:"index"`
    Symbol IRSymbolID `json:"symbol"`
    Name string `json:"name"`
    Type string `json:"type"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRValue struct {
    ID IRValueID `json:"id"`
    Type string `json:"type"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRPlace struct {
    ID IRPlaceID `json:"id"`
    Kind string `json:"kind"`
    Type string `json:"type"`
    ArrayLength *int64 `json:"array_length,omitempty"`
    Symbol IRSymbolID `json:"symbol,omitempty"`
    Name string `json:"name,omitempty"`
    Parent IRPlaceID `json:"parent,omitempty"`
    Base IRValueID `json:"base,omitempty"`
    Index IRValueID `json:"index,omitempty"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRInstruction struct {
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    Op string `json:"op"`
    Type string `json:"type,omitempty"`
    Symbol IRSymbolID `json:"symbol,omitempty"`
    Name string `json:"name,omitempty"`
    Inputs []IRValueID `json:"inputs"`
    Results []IRValueID `json:"results"`
    Places []IRPlaceID `json:"places"`
    BoundMask uint8 `json:"bound_mask"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRReturn struct {
    Block IRBlockID `json:"block"`
    Inputs []IRValueID `json:"inputs"`
    UseResultSlots bool `json:"use_result_slots"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveDiagnosticLocalBodyReport struct {
    Schema string `json:"schema"`
    Root string `json:"root"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Declaration *typedIRArchiveDiagnosticSourceDeclaration `json:"declaration,omitempty"`
    StartupExpanded bool `json:"startup_expanded"`
    EmissionAuthority bool `json:"emission_authority"`
    Blocks int `json:"blocks"`
    Instructions int `json:"instructions"`
    Values int `json:"values"`
    Places int `json:"places"`
    Operations map[string]int `json:"operations"`
    Calls []typedIRArchiveDiagnosticLocalBodyCall `json:"calls"`
    FormalRows []typedIRArchiveLocalIRFormal `json:"formal_rows"`
    ValueRows []typedIRArchiveLocalIRValue `json:"value_rows"`
    PlaceRows []typedIRArchiveLocalIRPlace `json:"place_rows"`
    InstructionRows []typedIRArchiveLocalIRInstruction `json:"instruction_rows"`
    Returns []typedIRArchiveLocalIRReturn `json:"returns"`
}

type typedIRArchiveFocusLocalScope struct {
    program *IRProgram
    root *typedIRArchiveFocusDecl
}
func(s *typedIRArchiveFocusLocalScope)matches(order []*Package,roots []typedIRRoot)bool{
    if s==nil||s.program==nil||s.root==nil||s.root.owner==nil||s.root.owner.Info==nil||
        s.root.decl==nil||s.root.decl.Body==nil||s.root.origin==nil||
        len(order)!=1||order[0]!=s.root.owner||len(roots)!=1||roots[0].Func!=s.root.origin||len(roots[0].TypeArgs)!=0||
        s.root.owner.Info.Defs[s.root.decl.Name]!=s.root.origin||s.root.origin.Origin()!=s.root.origin||
        s.program.Entry!=0||len(s.program.InitPackages)!=0||len(s.program.Packages)!=2||
        s.program.SourcePackage(1)!=s.root.owner||s.program.packageIDs[s.root.owner.Type]!=1||len(s.program.Files)!=2||
        s.program.fileIDs[s.root.file]!=1||s.program.Files[1].AST!=s.root.file||
        s.program.manualPlan!=nil||s.program.archiveSource!=nil||s.program.externalPlan!=nil||
        len(s.program.Functions)!=0||len(s.program.Symbols)!=1||len(s.program.Types)!=1{
        return false
    }
    sig,_:=s.root.origin.Type().(*types.Signature)
    return sig!=nil&&sig.Recv()==nil&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0
}

func typedIRArchiveDiagnosticLocalBody(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    root *typedIRArchiveFocusDecl,idx *typedIRArchiveFocusIndex,focus *typedIRArchiveDiagnosticFocusedCalls,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveDiagnosticLocalBodyReport){
    out=&typedIRArchiveDiagnosticLocalBodyReport{Schema:"go2rust-archive-diagnostic-focused-local-ir/v1",Status:"refused",
        Operations:map[string]int{},Calls:[]typedIRArchiveDiagnosticLocalBodyCall{},FormalRows:[]typedIRArchiveLocalIRFormal{},ValueRows:[]typedIRArchiveLocalIRValue{},
        PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},Returns:[]typedIRArchiveLocalIRReturn{}}
    if root!=nil{out.Root=root.row.ID}
    fail:=func(reason string)*typedIRArchiveDiagnosticLocalBodyReport{
        r:=&typedIRArchiveDiagnosticLocalBodyReport{Schema:out.Schema,Root:out.Root,Declaration:out.Declaration,
            Status:"refused",Failure:reason,Operations:map[string]int{},Calls:[]typedIRArchiveDiagnosticLocalBodyCall{},FormalRows:[]typedIRArchiveLocalIRFormal{},ValueRows:[]typedIRArchiveLocalIRValue{},
            PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},Returns:[]typedIRArchiveLocalIRReturn{}}
        return r
    }
    defer func(){if recover()!=nil{out=fail("independent local typed IR diagnostic interrupted")}}()
    if l==nil||l.c==nil||l.sizes==nil||root==nil||idx==nil||root.owner==nil||root.decl==nil||root.origin==nil||
        focus==nil||!focus.Complete||focus.Status!="complete_static_census"||focus.Root!=root.row.ID||
        len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||idx.byID[root.row.ID]!=root||idx.byOrigin[root.origin]!=root||
        root.owner.Info==nil||root.owner.Type==nil||root.owner.Info.Defs[root.decl.Name]!=root.origin||
        root.row.Role!="function"||root.row.Generic||root.row.Status!="source_checked_unprobed"||root.decl.Body==nil||root.decl.Recv!=nil{
        return fail("local body requires one exact ordinary receiverless non-generic checked focus")
    }
    if err:=budget.spendReceipt(0,root.row.ID,root.row.Function,root.row.Role,root.row.GoFile,root.row.GoSHA256,root.row.GoFileVersion,
        root.row.DeclarationSHA256,root.row.BodySHA256,root.row.Signature,root.row.Status);err!=nil{return fail(err.Error())}
    decl:=root.row;out.Declaration=&decl
    if focus.VisitedNodes<=0||focus.VisitedNodes>4096||root.row.End-root.row.Start>64<<10{return fail("focused local source body exceeds bound")}
    sig,_:=root.origin.Type().(*types.Signature)
    if sig==nil||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||root.origin.Parent()!=root.owner.Type.Scope()||
        root.owner.Type.Scope().Lookup(root.origin.Name())!=root.origin{return fail("different actual ordinary checked local body origin")}
    info:=root.owner.Info
    std:=map[string]*types.Package{}
    checkStock:=func(pkg *types.Package)bool{
        if pkg==nil{return false}
        name:=pkg.Path()
        if name=="unsafe"||name=="C"||entries[name]!=nil||!rows[name].Standard||!rows[name].Goroot{return false}
        if old:=std[name];old!=nil{return old==pkg}
        actual,err:=l.check(name)
        if err!=nil||actual!=pkg||!pkg.Complete(){return false}
        std[name]=pkg;return true
    }
    localVars:=map[*types.Var]bool{}
    localConsts:=map[*types.Const]bool{}
    for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{
        if tuple!=nil{for j:=0;j<tuple.Len();j++{localVars[tuple.At(j)]=true}}
    }
    focusSites:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
    for _,edge:=range focus.Sites{
        site:=edge.Site
        if site.Owner!=root.row.ID||site.GoFile!=root.row.GoFile||site.GoSHA256!=root.fileSHA||
            site.ClosureDepth!=0||site.Invocation!="call"||site.Generic||
            site.Start<root.row.Start||site.End<=site.Start||site.End>root.row.End{
            return fail("different actual focused local body call site")
        }
        switch site.Kind{
        case "opaque_callable":
            if edge.Boundary!="opaque_package"||site.Target!=""||site.Receiver!=""||len(site.Selection)!=0{return fail("local body requires direct canonical opaque stock call only")}
        case "builtin","conversion":
            if edge.Boundary!=""{return fail("local body requires ordinary builtin or conversion")}
        default:return fail("local body has a non-ordinary focused call boundary")
        }
        key:=[2]int{site.Start,site.End};if _,ok:=focusSites[key];ok{return fail("duplicate actual focused local call")}
        focusSites[key]=edge
    }
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual focused local physical file")}
    callNames:=map[*ast.Ident]types.Object{}
    stockCalls:=map[[2]int]*types.Func{}
    matched:=map[[2]int]bool{}
    problem:=""
    ast.Inspect(root.decl.Body,func(node ast.Node)bool{
        if node==nil||problem!=""{return problem==""}
        switch x:=node.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt:
            problem="local body has closure or concurrent/deferred source";return false
        case *ast.Ident:
            if v,ok:=info.Defs[x].(*types.Var);ok&&v!=nil{
                if v.IsField()||v.Pkg()!=root.owner.Type||v.Parent()==root.owner.Type.Scope(){problem="local body declaration is not an ordinary private slot";return false}
                localVars[v]=true
            }
            if v,ok:=info.Defs[x].(*types.Const);ok&&v!=nil{
                if v.Pkg()!=root.owner.Type||v.Parent()==root.owner.Type.Scope()||v.Pos()!=x.Pos()||v.Name()!=x.Name||v.Val()==nil{
                    problem="local body constant is not an exact private checked declaration";return false
                }
                localConsts[v]=true
            }
        case *ast.SelectorExpr:
            if info.Selections[x]!=nil{problem="local body has an unproved method or field selection";return false}
        case *ast.CallExpr:
            if l.c.fs.File(x.Pos())!=tf||l.c.fs.File(x.End())!=tf{problem="different actual local call extent";return false}
            key:=[2]int{tf.Offset(x.Pos()),tf.Offset(x.End())}
            edge,ok:=focusSites[key]
            if !ok||matched[key]{problem="different local focus call roster";return false};matched[key]=true
            obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,x.Fun)
            if sel!=nil||generic{problem="local body has method or generic call";return false}
            if kind=="conversion"{
                if edge.Site.Kind!="conversion"{problem="different checked local conversion";return false}
                return true
            }
            var ident *ast.Ident
            switch fun:=ast.Unparen(x.Fun).(type){
            case *ast.Ident:ident=fun
            case *ast.SelectorExpr:ident=fun.Sel
            }
            if ident==nil||info.Uses[ident]!=obj||obj==nil{problem="different actual checked local callable object";return false}
            if _,exists:=callNames[ident];exists{problem="duplicate local callable source identity";return false}
            callNames[ident]=obj
            switch kind{
            case "builtin":
                if edge.Site.Kind!="builtin"||obj.Parent()!=types.Universe{problem="different checked local builtin object";return false}
            case "direct_function":
                fn,ok:=obj.(*types.Func)
                if !ok||fn.Origin()!=fn||!checkStock(fn.Pkg())||fn.Pkg().Scope().Lookup(fn.Name())!=fn||
                    edge.Site.Kind!="opaque_callable"||edge.Site.Package!=fn.Pkg().Path()||edge.Site.Name!=fn.Name(){
                    problem="local body lacks canonical checked opaque stock function";return false
                }
                stockCalls[key]=fn
            default:problem="local body has a non-direct checked callable";return false
            }
        }
        return true
    })
    if problem!=""||len(matched)!=len(focusSites){if problem==""{problem="incomplete actual local focus call roster"};return fail(problem)}
    ast.Inspect(root.decl.Body,func(node ast.Node)bool{
        if node==nil||problem!=""{return problem==""}
        id,ok:=node.(*ast.Ident);if !ok{return true}
        if info.Defs[id]!=nil||id.Name=="_"{return true}
        obj:=info.Uses[id]
        switch v:=obj.(type){
        case *types.Var:
            if !localVars[v]{problem="local body references non-private variable"}
        case *types.Func,*types.Builtin:
            if callNames[id]!=obj{problem="local body references non-call function object"}
        case *types.Const:
            if v.Pkg()==nil{
                if v.Parent()!=types.Universe||types.Universe.Lookup(v.Name())!=v{problem="local body references noncanonical predeclared constant"}
            }else if !localConsts[v]&&!checkStock(v.Pkg()){problem="local body references non-stock package constant"}
        case *types.Nil:
            if v!=types.Universe.Lookup("nil"){problem="local body references noncanonical nil object"}
        case *types.TypeName:
            basic,ok:=types.Unalias(v.Type()).(*types.Basic)
            if !ok||basic.Kind()==types.UnsafePointer||v.Pkg()!=nil||v.Parent()!=types.Universe{problem="local body has unproved local or opaque type name"}
        case *types.PkgName:
            if !checkStock(v.Imported()){problem="local body imports non-stock source owner"}
        default:problem="local body has unproved lexical object"
        }
        return problem==""
    })
    if problem!=""{return fail(problem)}
    // Retain original checker identities and exact captured source bytes
    // only. This is a new disposable table, with no ordinary entry,
    // generated globals, source dispositions, provider or Startup roots.
    width:=l.sizes.Sizeof(types.Typ[types.Int])*8
    if width!=32&&width!=64{return fail("different local checker target width")}
    p:=&IRProgram{Compiler:l.c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
        Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:l.sizes,StockPaths:map[string]bool{},
        packageIDs:map[*types.Package]IRPackageID{root.owner.Type:1},fileIDs:map[*ast.File]IRFileID{},
        symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    if len(info.InitOrder)>4096{return fail("focused local checked initializer metadata exceeds bound")}
    p.Packages[1]=IRPackage{ID:1,Path:root.owner.ImportPath,Name:root.owner.Name,Source:root.owner,
        InitOrder:append([]*types.Initializer(nil),info.InitOrder...)}
    for name:=range std{p.StockPaths[name]=true}
    file,ok:=idx.files[root.file]
    if !ok||root.file==nil||file.raw.logical!=root.raw.logical||file.sha!=root.fileSHA||
        len(file.raw.raw)>8<<20||!bytes.Equal(file.raw.raw,root.raw.raw){
        return fail("different actual focused local checked source file")
    }
    p.fileIDs[root.file]=1
    p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:file.raw.logical,
        Physical:l.c.fs.PositionFor(root.file.Pos(),false).Filename,Source:bytes.Clone(file.raw.raw),AST:root.file})
    p.Packages[1].Files=[]IRFileID{1}
    scope:=&typedIRArchiveFocusLocalScope{program:p,root:root}
    graph,err:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{root.owner},[]typedIRRoot{{Func:root.origin}},nil,nil,nil,nil,scope)
    if err!=nil{return fail("focused local checked instance graph: "+err.Error())}
    if graph==nil||graph.expanded!=len(graph.instances)||len(graph.initOwners)!=0||len(graph.closures)!=0{
        return fail("different actual non-startup focused local instance graph")
    }
    for _,inst:=range graph.Instances(){
        if inst==nil||inst.InitOwner||inst.Manual!=nil{return fail("focused local graph acquired another source authority")}
        if !inst.External{if inst.Origin!=root.origin||inst.Decl!=root.decl{return fail("focused local graph acquired another body")}
        }else if inst.Origin==nil||!checkStock(inst.Origin.Pkg())||inst.Origin.Pkg().Scope().Lookup(inst.Origin.Name())!=inst.Origin{
            return fail("focused local graph acquired an unproved opaque call")
        }
    }
    bindings,err:=newTypedIRInstanceBindings(p,graph);if err!=nil{return fail(err.Error())}
    if err=bindings.AddConcreteBodies();err!=nil{return fail(err.Error())}
    if len(p.Functions)!=1||p.Functions[0].Decl!=root.decl||p.Functions[0].Body!=root.decl.Body||
        p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0{
        return fail("different actual one-body non-startup diagnostic shell")
    }
    scratch:=&typedIRBodyDiagnosticScratch{p:p,b:bindings}
    result,err:=scratch.probe(root.origin)
    if err!=nil{return fail(err.Error())}
    if result.failure!=nil{return fail(result.stage+": "+result.failure.Error())}
    frame:=result.function
    if result.stage!="local_ir_checked"||result.bindings!=bindings||len(result.frames)!=1||frame!=p.Functions[0]||
        result.frames[0]!=frame||frame.Decl!=root.decl||frame.Body!=root.decl.Body||frame.Receiver!=0||frame.InitOwner||
        p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0{return fail("different actual locally verified root body")}
    if len(frame.Blocks)>257||len(frame.Values)>8193||len(frame.Places)>8193{return fail("focused local typed IR extent exceeds bound")}
    spanRow:=func(span IRSpan)(typedIRArchiveLocalIRSpan,error){
        if span.File==0{return typedIRArchiveLocalIRSpan{},nil}
        if span.File!=p.fileIDs[root.file]||span.Start<root.row.Start||span.End<span.Start||span.End>root.row.End{
            return typedIRArchiveLocalIRSpan{},fmt.Errorf("different verified local IR source span")
        }
        return typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End},nil
    }
    typeName:=func(id IRTypeID)(string,error){
        if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{return "",fmt.Errorf("different actual local IR type")}
        return budget.typeText(p.Types[id].Go)
    }
    // The original checked formal and the actual fresh symbol/slot
    // are one identity. A later independent consumer can join loads
    // to this row rather than inferring a formal from an SSA type.
    if len(frame.Params)!=sig.Params().Len(){return fail("different actual local IR formal roster")}
    for j,id:=range frame.Params{
        param:=sig.Params().At(j)
        if id==0||int(id)>=len(p.Symbols)||param==nil||p.Symbols[id].Object!=param||
            p.Symbols[id].Kind!=IRSymbolVar||p.Symbols[id].Global||p.Symbols[id].Name!=param.Name(){
            return fail("different actual checked local IR formal symbol")
        }
        actualType:=p.Symbols[id].Type
        if actualType==0||int(actualType)>=len(p.Types)||p.Types[actualType].Go==nil||!types.Identical(p.Types[actualType].Go,param.Type()){
            return fail("different actual checked local IR formal type")
        }
        display,e:=typeName(actualType);if e!=nil{return fail(e.Error())}
        var span typedIRArchiveLocalIRSpan
        if param.Name()!=""{
            var named *ast.Ident
            if root.decl.Type==nil||root.decl.Type.Params==nil{return fail("missing actual checked formal source list")}
            for _,field:=range root.decl.Type.Params.List{
                for _,name:=range field.Names{
                    if info.Defs[name]==param{
                        if named!=nil||name.Name!=param.Name()||name.Pos()!=param.Pos(){return fail("different actual checked formal source identity")}
                        named=name
                    }
                }
            }
            if named==nil{return fail("missing actual checked named formal source")}
            span,e=spanRow(p.SpanNode(named));if e!=nil||!span.Known{return fail("different actual checked formal source span")}
        }
        if e=budget.spendReceipt(0,param.Name(),display);e!=nil{return fail(e.Error())}
        out.FormalRows=append(out.FormalRows,typedIRArchiveLocalIRFormal{Index:j,Symbol:id,Name:param.Name(),Type:display,Span:span})
    }
    for _,value:=range frame.Values[1:]{
        display,e:=typeName(value.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(value.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,display);e!=nil{return fail(e.Error())}
        out.ValueRows=append(out.ValueRows,typedIRArchiveLocalIRValue{ID:value.ID,Type:display,Span:span})
    }
    for _,place:=range frame.Places[1:]{
        name:=""
        if place.Kind==IRPlaceSymbol{
            if place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Global{return fail("focused local IR acquired global storage")}
            name=p.Symbols[place.Symbol].Name
        }
        display,e:=typeName(place.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(place.Span);if e!=nil{return fail(e.Error())}
        var arrayLength *int64
        if a,ok:=types.Unalias(p.Types[place.Type].Go).Underlying().(*types.Array);ok{length:=a.Len();arrayLength=&length}
        kind:=typedIRArchiveLocalPlaceName(place.Kind)
        if e=budget.spendReceipt(0,display,name,kind);e!=nil{return fail(e.Error())}
        out.PlaceRows=append(out.PlaceRows,typedIRArchiveLocalIRPlace{ID:place.ID,Kind:kind,Type:display,ArrayLength:arrayLength,
            Symbol:place.Symbol,Name:name,Parent:place.Parent,Base:place.Base,Index:place.Index,Span:span})
    }
    typeNames:=func(ids []IRValueID)([]string,error){
        names:=[]string{}
        for _,id:=range ids{
            if id==0||int(id)>=len(frame.Values){return nil,fmt.Errorf("different actual local IR call operand")}
            t:=frame.Values[id].Type
            if t==0||int(t)>=len(p.Types)||p.Types[t].Go==nil{return nil,fmt.Errorf("different actual local IR operand type")}
            name,e:=budget.typeText(p.Types[t].Go);if e!=nil{return nil,e};names=append(names,name)
        }
        return names,nil
    }
    seenCalls:=map[[2]int]bool{}
    for _,block:=range frame.Blocks[1:]{
        for index,op:=range block.Instrs{
            out.Instructions++
            if out.Instructions>8192{return fail("focused local typed IR instruction extent exceeds bound")}
            kind:=typedIRArchiveLocalOpName(op.Op)
            out.Operations[kind]++
            display,name:="",""
            var e error
            if op.Type!=0{display,e=typeName(op.Type);if e!=nil{return fail(e.Error())}}
            if op.Symbol!=0{
                if int(op.Symbol)>=len(p.Symbols){return fail("different local IR operation symbol")}
                name=p.Symbols[op.Symbol].Name
            }
            span,e:=spanRow(op.Span);if e!=nil{return fail(e.Error())}
            if e=budget.spendReceipt(len(op.Inputs)+len(op.Results)+len(op.Places),kind,display,name);e!=nil{return fail(e.Error())}
            out.InstructionRows=append(out.InstructionRows,typedIRArchiveLocalIRInstruction{Block:block.ID,Index:index,Op:kind,Type:display,
                Symbol:op.Symbol,Name:name,Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...),
                Places:append([]IRPlaceID{},op.Places...),BoundMask:op.BoundMask,Span:span})
            if op.Op!=IRCall{continue}
            if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||op.Callee!=0||op.Closure!=0||op.Receiver!=IRReceiverNone{return fail("focused local IR acquired indirect call")}
            if _,ok:=p.Symbols[op.Symbol].Object.(*types.Builtin);ok{continue}
            fn,ok:=p.Symbols[op.Symbol].Object.(*types.Func)
            key:=[2]int{op.Span.Start,op.Span.End}
            if !ok||fn!=stockCalls[key]||seenCalls[key]||op.Span.File!=p.fileIDs[root.file]||
                op.Type==0||int(op.Type)>=len(p.Types)||p.Types[op.Type].Go==nil{return fail("different exact checked stock call in verified local IR")}
            decl,callable:=typedIRStockFunctionSignatures(fn,p.Types[op.Type].Go)
            if decl==nil||callable==nil||!types.Identical(decl,callable){return fail("different verified local stock callable signature")}
            seenCalls[key]=true
            signature,e:=budget.typeText(callable);if e!=nil{return fail(e.Error())}
            inputs,e:=typeNames(op.Inputs);if e!=nil{return fail(e.Error())}
            results,e:=typeNames(op.Results);if e!=nil{return fail(e.Error())}
            fs:=focusSites[key].Site
            fields:=[]string{signature,fs.Owner,fs.Kind,fs.Invocation,fs.Target,fs.Package,fs.Name,fs.GoFile,fs.GoSHA256,fs.SHA256}
            fields=append(fields,inputs...);fields=append(fields,results...)
            if e=budget.spendReceipt(0,fields...);e!=nil{return fail(e.Error())}
            out.Calls=append(out.Calls,typedIRArchiveDiagnosticLocalBodyCall{Site:fs,Signature:signature,Inputs:inputs,Results:results})
        }
        if block.Term.Kind==IRReturn{
            span,e:=spanRow(block.Term.Span);if e!=nil{return fail(e.Error())}
            if e=budget.spendReceipt(len(block.Term.Inputs));e!=nil{return fail(e.Error())}
            out.Returns=append(out.Returns,typedIRArchiveLocalIRReturn{Block:block.ID,Inputs:append([]IRValueID{},block.Term.Inputs...),
                UseResultSlots:block.Term.UseResultSlots,Span:span})
        }
    }
    if len(seenCalls)!=len(stockCalls){return fail("incomplete verified local IR stock call inventory")}
    out.Blocks=len(frame.Blocks)-1;out.Values=len(frame.Values)-1;out.Places=len(frame.Places)-1
    out.Status="local_ir_checked"
    return out
}

func typedIRArchiveLocalPlaceName(kind IRPlaceKind)string{
    switch kind{
    case IRPlaceSymbol:return "symbol"
    case IRPlaceBlank:return "blank"
    case IRPlaceIndex:return "index"
    case IRPlaceField:return "field"
    case IRPlaceDeref:return "deref"
    default:return "place_"+strconv.Itoa(int(kind))
    }
}
func typedIRArchiveLocalOpName(op IROp)string{
    switch op{
    case IRConst:return "const"
    case IRDeclare:return "declare"
    case IRZero:return "zero"
    case IRLoad:return "load"
    case IRStore:return "store"
    case IRConvert:return "convert"
    case IRCall:return "call"
    case IRSliceView:return "slice_view"
    case IRLen:return "len"
    case IRCap:return "cap"
    case IRUnary:return "unary"
    case IRBinary:return "binary"
    default:return "op_"+strconv.Itoa(int(op))
    }
}
