package compiler

// First explicit value-initializer route. Retain the actual ordered
// checker rows while lowering an affected synthetic owner. One real
// straight-line entry block makes the once/order proof structural;
// other package initializers and the v1 body route remain unchanged.

import (
    "fmt"
    "go/ast"
    "go/types"
    "strconv"
    "strings"
)

type typedIRManualInitRow struct {
    init *types.Initializer
    ordinal,begin,end,manualID int // ordered half-open instruction interval
    places []IRPlaceID // exact original destination Places, including blank 0
    omitted *typedIRSelectedPrivateInitializerReceipt // explicit source only, no instruction or Place
}
type typedIRManualInitOwner struct {
    function *IRFunction
    bindings *typedIRInstanceBindings
    rows []typedIRManualInitRow
    emission *typedIRManualInitEmission // actual physical renderer receipt, bound only during emission
}

// Absolute UTF-8 byte offsets in the actual original Rust counterpart.
// Each boundary is captured while writing an actual IR instruction;
// no second render or inferred statement boundaries are used.
type typedIRManualInitEmission struct {
    owner *typedIRManualInitOwner
    file IRFileID
    functionStart,functionEnd int
    boundaries []int
}

func(l *irASTLower) beginManualInitOwner() *typedIRManualInitOwner {
    p:=l.program
    if p.manualPlan==nil||len(p.manualPlan.initializers)==0{return nil}
    selected:=false
    for _,d:=range p.manualPlan.initializers{if d!=nil&&d.pkg==l.p{selected=true;break}}
    if !selected{return nil}
    if l.binding==nil||l.binding.Program!=p||l.binding.Graph==nil||
        l.binding.Graph.manualPlan!=p.manualPlan||l.fn==nil||!l.fn.InitOwner||
        p.Function(l.fn.Symbol)!=l.fn||p.manualInitializerOwners==nil||
        p.manualInitializers==nil||p.manualInitializerOwners[l.fn.Symbol]!=nil{
        l.bad(nil,"missing actual manual initializer owner")
    }
    owner:=&typedIRManualInitOwner{function:l.fn,bindings:l.binding}
    l.manualInitBoundary(nil,owner)
    p.manualInitializerOwners[l.fn.Symbol]=owner
    return owner
}

func(l *irASTLower) manualInitBoundary(init *types.Initializer,owner *typedIRManualInitOwner) int {
    if owner==nil{return 0}
    f:=owner.function
    if f!=l.fn||f.Entry!=1||l.cur!=f.Entry||len(f.Blocks)!=2||
        f.Blocks[1].ID!=f.Entry||f.Blocks[1].Term.Kind!=IRTermInvalid{
        if init!=nil{l.bad(init.Rhs,"manual value initializer owner requires one actual straight-line entry block")}
        l.bad(nil,"manual value initializer owner requires one actual straight-line entry block")
    }
    return len(f.Blocks[1].Instrs)
}

func(l *irASTLower) manualInitValue(owner *typedIRManualInitOwner,init *types.Initializer,
    ordinal int,places []IRPlaceID)([]IRValueID,int){
    if owner==nil{return nil,0}
    p:=l.program
    g:=owner.bindings.Graph
    inst:=g.Instance(l.fn.Instance)
    d,err:=g.checkedManualInitializer(inst,init,ordinal)
    if err!=nil{l.bad(init.Rhs,err.Error())}
    if d==nil{return nil,0}
    b,err:=p.manualPlan.bindInitializer(owner.bindings,l.fn,d)
    if err!=nil{l.bad(init.Rhs,err.Error())}
    if b==nil||b.decl!=d||len(places)!=1||places[0]==0||
        int(places[0])>=len(l.fn.Places)||l.fn.Places[places[0]].Symbol!=b.symbol||
        p.manualInitializers[d.id]!=nil{
        l.bad(init.Rhs,"different actual manual initializer destination or duplicate binding")
    }
    p.manualInitializers[d.id]=b
    values:=l.emit(init.Rhs,IRInstr{Op:IRManualInit,Symbol:b.symbol,
        Instance:l.fn.Instance,Type:b.result,Index:d.id},d.result)
    return values,d.id
}

func(l *irASTLower) recordManualInitRow(owner *typedIRManualInitOwner,init *types.Initializer,
    ordinal,begin,manualID int,places []IRPlaceID){
    if owner==nil{return}
    end:=l.manualInitBoundary(init,owner)
    if ordinal!=len(owner.rows)||begin>end{
        l.bad(init.Rhs,"different actual manual initializer row interval")
    }
    owner.rows=append(owner.rows,typedIRManualInitRow{
        init:init,ordinal:ordinal,begin:begin,end:end,manualID:manualID,
        places:append([]IRPlaceID(nil),places...),
    })
}

// Keep source ordinals complete, even when the explicit generated subset
// excludes one private unobserved closure-record source row. An omitted
// row has no fake symbol, Place, call, Store or emitted byte.
func(l *irASTLower) recordOmittedManualInitRow(owner *typedIRManualInitOwner,init *types.Initializer,
    ordinal int,receipt *typedIRSelectedPrivateInitializerReceipt){
    if owner==nil{return}
    part:=l.program.privateInitializerPartition
    if part==nil||receipt==nil||part.byInitializer[init]!=receipt||
        !part.omitsInitializer(l.p,init,ordinal)||ordinal!=len(owner.rows){
        l.bad(init.Rhs,"different actual selected private initializer source row")
    }
    boundary:=l.manualInitBoundary(init,owner)
    owner.rows=append(owner.rows,typedIRManualInitRow{init:init,ordinal:ordinal,
        begin:boundary,end:boundary,omitted:receipt})
}

type typedIRManualInitializerLHSReceipt struct {
    Name string `json:"name"`
    Span IRSpan `json:"span"`
    Symbol IRSymbolID `json:"symbol"`
}
type typedIRManualInitializerRowReceipt struct {
    Ordinal int `json:"ordinal"`
    GoFile string `json:"go_file"`
    Span IRSpan `json:"span"`
    LHS []typedIRManualInitializerLHSReceipt `json:"lhs"`
    Role string `json:"role"`
    OmittedID string `json:"omitted_id,omitempty"`
    Begin int `json:"begin"`
    End int `json:"end"`
    ManualID int `json:"manual_id"`
    RustStart int `json:"rust_start"`
    RustEnd int `json:"rust_end"`
    RustSHA256 string `json:"rust_sha256"`
}
type typedIRManualInitializerOwnerReceipt struct {
    Package string `json:"package"`
    PackageID IRPackageID `json:"package_id"`
    PackageName string `json:"package_name"`
    Symbol IRSymbolID `json:"symbol"`
    Instance IRInstanceID `json:"instance"`
    GoFile string `json:"go_file"`
    FileID IRFileID `json:"file_id"`
    Rust string `json:"rust"`
    EntryBlock IRBlockID `json:"entry_block"`
    Operations int `json:"operations"`
    RustFunctionStart int `json:"rust_function_start"`
    RustFunctionEnd int `json:"rust_function_end"`
    RustOperationsStart int `json:"rust_operations_start"`
    RustOperationsEnd int `json:"rust_operations_end"`
    Rows []typedIRManualInitializerRowReceipt `json:"rows"`
}
type typedIRManualInitializerStartupReceipt struct {
    Package string `json:"package"`
    PackageID IRPackageID `json:"package_id"`
    PackageName string `json:"package_name"`
    Symbol IRSymbolID `json:"symbol"`
    Kind string `json:"kind"`
    GoName string `json:"go_name"`
}
type typedIRManualInitializerSiteReceipt struct {
    *typedIRManualInitializerArtifact
    ID int `json:"id"`
    OwnerSymbol IRSymbolID `json:"owner_symbol"`
    ResultType IRTypeID `json:"result_type"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Result IRValueID `json:"result"`
    StoreInstruction int `json:"store_instruction"`
    Place IRPlaceID `json:"place"`
    VariableSpan IRSpan `json:"variable_span"`
    OwnerFile string `json:"owner_file"`
    OwnerFileID IRFileID `json:"owner_file_id"`
}
type typedIRManualInitializerAssetReceipt struct {
    typedIRManualAssetReceipt
    Initializers []*typedIRManualInitializerSiteReceipt `json:"initializers"`
    InitializerOwners []typedIRManualInitializerOwnerReceipt `json:"initializer_owners"`
    Startup []typedIRManualInitializerStartupReceipt `json:"startup"`
    ManualInitializerActions int `json:"manual_initializer_actions"`
    MixedPackageInitializerOwners int `json:"mixed_package_initializer_owners"`
    FullyGeneratedPackageInitializerOwners int `json:"fully_generated_package_initializer_owners"`
    ManualInitializerBridgeOperations int `json:"manual_initializer_bridge_operations"`
}

type typedIRManualInitCheckedSite struct {
    bound *typedIRManualInitializerBinding
    row typedIRManualInitRow
    result IRValueID
}
type typedIRManualInitProof struct {
    bindings *typedIRInstanceBindings
    sites map[int]typedIRManualInitCheckedSite
    owners []typedIRManualInitializerOwnerReceipt
    startup []typedIRManualInitializerStartupReceipt
}

func typedIRManualInitSpan(p *IRProgram,span IRSpan,pkg IRPackageID) bool {
    return span.File!=0&&int(span.File)<len(p.Files)&&p.Files[span.File].Package==pkg&&
        p.Files[span.File].Source!=nil&&span.Start>=0&&span.End>span.Start&&span.End<=len(p.Files[span.File].Source)
}

func typedIRManualInitDestination(p *IRProgram,f *IRFunction,v *types.Var,placeID IRPlaceID,span IRSpan)(IRSymbolID,error){
    if v==nil||v.Pkg()!=p.SourcePackage(f.Package).Type{
        return 0,fmt.Errorf("different actual package initializer destination")
    }
    if v.Name()=="_"{
        if placeID!=0{return 0,fmt.Errorf("blank initializer acquired a global Place")}
        return 0,nil
    }
    id:=p.symbolIDs[v]
    if id==0||int(id)>=len(p.Symbols)||placeID==0||int(placeID)>=len(f.Places){
        return 0,fmt.Errorf("missing actual initializer global Place")
    }
    sym,place:=p.Symbols[id],f.Places[placeID]
    if sym.ID!=id||sym.Object!=v||sym.Kind!=IRSymbolVar||!sym.Global||sym.External||
        sym.Package!=f.Package||sym.Type==0||int(sym.Type)>=len(p.Types)||
        p.Types[sym.Type].Go==nil||!types.Identical(p.Types[sym.Type].Go,v.Type())||
        place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=id||place.Type!=sym.Type||
        place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=span{
        return 0,fmt.Errorf("different actual initializer global Place/type")
    }
    found:=0
    for _,x:=range p.Packages[f.Package].Globals{if x==id{found++}}
    if found!=1{return 0,fmt.Errorf("different actual initializer global root")}
    return id,nil
}

// The synthetic owner has no ordinary call sites. The existing entry
// renderer invokes every actual local package in dependency-first order,
// its original variable initializer then explicit init functions.
func typedIRManualInitStartup(p *IRProgram)([]typedIRManualInitializerStartupReceipt,error){
    if p.Entry==0||len(p.TestRoots)!=0||len(p.InitPackages)!=len(p.Packages)-1{
        return nil,fmt.Errorf("different actual manual initializer command root")
    }
    seenPkg:=map[IRPackageID]bool{}
    seenFn:=map[IRSymbolID]bool{}
    startupFns:=map[IRSymbolID]bool{}
    var rows []typedIRManualInitializerStartupReceipt
    appendRoot:=func(id IRPackageID,symbol IRSymbolID,kind string)error{
        f:=p.Function(symbol)
        if symbol==0||int(symbol)>=len(p.Symbols)||seenFn[symbol]||f==nil||
            f.Package!=id||f.Symbol!=symbol||f.Closure!=0||f.Receiver!=0||
            f.ManualAdapter!=0||len(f.Params)!=0||len(f.Results)!=0{
            return fmt.Errorf("different actual initialization callable")
        }
        sym:=p.Symbols[symbol]
        if sym.ID!=symbol||sym.Kind!=IRSymbolFunc||sym.Package!=id||sym.External{
            return fmt.Errorf("different actual startup symbol")
        }
        switch kind{
        case "package_initializer":
            if !f.InitOwner||f.Decl!=nil||sym.Name!="init_vars_"+strconv.Itoa(int(id)){
                return fmt.Errorf("different actual synthetic init owner")
            }
        case "explicit_init","entry":
            want:="init";if kind=="entry"{want="main"}
            source:=p.SourcePackage(id)
            if f.InitOwner||f.Decl==nil||f.Decl.Name==nil||f.Decl.Name.Name!=want||
                source==nil||source.Info==nil||sym.Object!=source.Info.Defs[f.Decl.Name]||sym.Name!=want{
                return fmt.Errorf("different actual original startup function")
            }
        default:return fmt.Errorf("unknown actual startup role")
        }
        seenFn[symbol]=true
        if kind!="entry"{startupFns[symbol]=true}
        rows=append(rows,typedIRManualInitializerStartupReceipt{p.Packages[id].Path,id,p.Packages[id].Name,symbol,kind,sym.Name})
        return nil
    }
    for _,id:=range p.InitPackages{
        if id==0||int(id)>=len(p.Packages)||seenPkg[id]{return nil,fmt.Errorf("different actual initialization package order")}
        pkg:=p.Packages[id]
        if pkg.ID!=id||pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil||
            p.packageIDs[pkg.Source.Type]!=id||len(pkg.InitOrder)!=len(pkg.Source.Info.InitOrder){
            return nil,fmt.Errorf("different actual initialization package")
        }
        // Reproduce the existing deterministic dependency-first source
        // package choice, not a manifest-defined or emitter-defined order.
        best:=IRPackageID(0)
        for j:=1;j<len(p.Packages);j++{
            candidate:=p.Packages[j]
            if seenPkg[candidate.ID]{continue}
            if candidate.ID!=IRPackageID(j)||candidate.Source==nil||candidate.Source.Type==nil{
                return nil,fmt.Errorf("different actual initialization package candidate")
            }
            ready:=true
            for _,dep:=range candidate.Source.Type.Imports(){
                if depID:=p.packageIDs[dep];depID!=0&&!seenPkg[depID]{ready=false;break}
            }
            if ready&&(best==0||candidate.Path<p.Packages[best].Path){best=candidate.ID}
        }
        if best!=id{return nil,fmt.Errorf("different deterministic dependency-first initialization order")}
        for j,init:=range pkg.InitOrder{
            if init==nil||init.Rhs==nil||init!=pkg.Source.Info.InitOrder[j]{return nil,fmt.Errorf("different actual checked initialization order")}
        }
        seenPkg[id]=true
        if (pkg.InitFunction!=0)!=(len(pkg.InitOrder)!=0){return nil,fmt.Errorf("missing actual package initializer")}
        if pkg.InitFunction!=0{if err:=appendRoot(id,pkg.InitFunction,"package_initializer");err!=nil{return nil,err}}
        // Explicit init functions remain the original ordered checked
        // source declarations, including their complete physical files.
        initIndex:=0
        for _,fileID:=range pkg.Files{
            if fileID==0||int(fileID)>=len(p.Files)||p.Files[fileID].Package!=id||p.Files[fileID].AST==nil{
                return nil,fmt.Errorf("different actual startup source file")
            }
            for _,decl:=range p.Files[fileID].AST.Decls{
                d,ok:=decl.(*ast.FuncDecl)
                if !ok||d.Recv!=nil||d.Name==nil||d.Name.Name!="init"{continue}
                obj,_:=pkg.Source.Info.Defs[d.Name].(*types.Func)
                if obj==nil||initIndex>=len(pkg.InitFuncs)||p.symbolIDs[obj]!=pkg.InitFuncs[initIndex]{
                    return nil,fmt.Errorf("different actual original explicit init order")
                }
                symbol:=pkg.InitFuncs[initIndex]
                function:=p.Function(symbol)
                if function==nil||function.Decl!=d||function.File!=fileID{return nil,fmt.Errorf("different actual original explicit init body")}
                if err:=appendRoot(id,symbol,"explicit_init");err!=nil{return nil,err}
                initIndex++
            }
        }
        if initIndex!=len(pkg.InitFuncs){return nil,fmt.Errorf("different complete explicit init census")}
    }
    entry:=p.Function(p.Entry)
    if entry==nil||!seenPkg[entry.Package]{return nil,fmt.Errorf("different actual manual command entry")}
    if err:=appendRoot(entry.Package,p.Entry,"entry");err!=nil{return nil,err}
    for _,f:=range p.Functions{
        if f==nil{return nil,fmt.Errorf("missing actual lowered function")}
        if f.InitOwner&&!startupFns[f.Symbol]{return nil,fmt.Errorf("unowned synthetic initializer")}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if startupFns[i.Symbol]{return nil,irUnsupported(i.Span,"original startup callable has an ordinary instruction reference")}
        }}
    }
    return rows,nil
}

func typedIRManualInitResultUses(f *IRFunction,id IRValueID) int {
    uses:=0
    for _,place:=range f.Places[1:]{if place.Base==id{uses++};if place.Index==id{uses++}}
    for _,block:=range f.Blocks[1:]{
        for _,i:=range block.Instrs{
            for _,v:=range i.Inputs{if v==id{uses++}}
            if i.Callee==id{uses++}
        }
        for _,v:=range block.Term.Inputs{if v==id{uses++}}
    }
    return uses
}

// Independently rebind the original source and all actual row intervals,
// then prove exact sole-result Store, complete selected operation census,
// and one structural entry-to-return execution at the real startup root.
func verifyTypedIRManualInitializers(p *IRProgram)(*typedIRManualInitProof,error){
    if p==nil{return nil,fmt.Errorf("missing manual initializer verification owner")}
    n:=0
    if p.manualPlan!=nil{n=len(p.manualPlan.initializers)}
    if n==0{
        if len(p.manualInitializers)!=0||len(p.manualInitializerOwners)!=0{return nil,fmt.Errorf("unexpected manual initializer metadata")}
        for _,f:=range p.Functions{
            if f==nil{return nil,fmt.Errorf("missing actual lowered function")}
            for _,b:=range f.Blocks{for _,i:=range b.Instrs{if i.Op==IRManualInit{return nil,irUnsupported(i.Span,"unowned manual initializer operation")}}}
        }
        return nil,nil
    }
    if len(p.manualInitializers)!=n||len(p.manualInitializerOwners)==0{return nil,fmt.Errorf("incomplete actual manual initializer census")}
    if p.privateInitializerPartition!=nil{
        if p.selectedSubsetUse==nil{return nil,fmt.Errorf("missing final selected private initializer observer proof")}
        if err:=p.selectedSubsetUse.revalidate();err!=nil{return nil,err}
    }
    result:=&typedIRManualInitProof{sites:make(map[int]typedIRManualInitCheckedSite)}
    startup,err:=typedIRManualInitStartup(p);if err!=nil{return nil,err}
    result.startup=startup
    actualOwners:=map[IRSymbolID]bool{}
    for _,pkgID:=range p.InitPackages{
        pkg:=p.Packages[pkgID]
        owner:=p.manualInitializerOwners[pkg.InitFunction]
        if owner==nil{continue}
        f:=owner.function
        if f==nil||f.Symbol!=pkg.InitFunction||p.Function(f.Symbol)!=f||!f.InitOwner||
            f.Package!=pkgID||f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Package!=pkgID||
            f.Entry!=1||len(f.Blocks)!=2||f.Blocks[1].ID!=f.Entry||
            owner.bindings==nil||owner.bindings.Program!=p||owner.bindings.Graph==nil||
            owner.bindings.Graph.manualPlan!=p.manualPlan||actualOwners[f.Symbol]||
            len(owner.rows)!=len(pkg.InitOrder)||len(owner.rows)==0{
            return nil,fmt.Errorf("different actual straight-line manual initializer owner")
        }
        if result.bindings==nil{result.bindings=owner.bindings}
        if result.bindings!=owner.bindings{return nil,fmt.Errorf("different actual manual initializer graph")}
        actualOwners[f.Symbol]=true
        g:=owner.bindings.Graph
        inst:=g.Instance(f.Instance)
        block:=f.Blocks[1]
        var last *types.Initializer
        for j:=len(owner.rows)-1;j>=0;j--{
            if owner.rows[j].omitted==nil{last=pkg.InitOrder[j];break}
        }
        if last==nil||last.Rhs==nil||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||
            len(block.Term.Inputs)!=0||len(block.Term.Targets)!=0||block.Term.Span!=p.SpanNode(last.Rhs){
            return nil,fmt.Errorf("different actual single initializer return")
        }
        file:=p.Files[f.File]
        ownerReceipt:=typedIRManualInitializerOwnerReceipt{Package:pkg.Path,PackageID:pkgID,
            PackageName:pkg.Name,Symbol:f.Symbol,Instance:f.Instance,GoFile:file.Path,FileID:f.File,
            Rust:"src/go/"+strings.TrimSuffix(file.Path,".go")+".rs",EntryBlock:f.Entry,
            Operations:len(block.Instrs)}
        pos,manualCount:=0,0
        for ordinal,row:=range owner.rows{
            init:=pkg.InitOrder[ordinal]
            if init==nil||init.Rhs==nil||row.init!=init||init!=pkg.Source.Info.InitOrder[ordinal]||
                row.ordinal!=ordinal||row.begin!=pos||row.end<row.begin||row.end>len(block.Instrs)||
                len(init.Lhs)==0{return nil,fmt.Errorf("different actual ordered initializer row")}
            span:=p.SpanNode(init.Rhs)
            if !typedIRManualInitSpan(p,span,pkgID){return nil,fmt.Errorf("missing actual initializer RHS span")}
            d,err:=g.checkedManualInitializer(inst,init,ordinal);if err!=nil{return nil,err}
            wantID:=0;if d!=nil{wantID=d.id}
            if row.manualID!=wantID{return nil,fmt.Errorf("different actual selected initializer row role")}
            rowReceipt:=typedIRManualInitializerRowReceipt{Ordinal:ordinal,GoFile:p.Files[span.File].Path,Span:span,
                Role:"generated",Begin:row.begin,End:row.end,ManualID:wantID}
            part:=p.privateInitializerPartition
            omitted:=part!=nil&&part.omitsInitializer(pkg.Source,init,ordinal)
            if omitted{
                r:=part.byInitializer[init]
                if r==nil||row.omitted!=r||p.selectedSubsetUse==nil||
                    !p.selectedSubsetUse.omitsInitializer(pkg.Source,init,ordinal)||
                    len(init.Lhs)!=1||init.Lhs[0]!=r.variable||!p.selectedSubsetUse.omitsVar(pkg.Source,r.variable)||
                    wantID!=0||row.begin!=row.end||len(row.places)!=0||p.symbolIDs[r.variable]!=0{
                    return nil,fmt.Errorf("different actual source-only private initializer row or observer proof")
                }
                varSpan:=p.objectSpan(r.variable)
                if !typedIRManualInitSpan(p,varSpan,pkgID){return nil,fmt.Errorf("missing actual omitted initializer LHS span")}
                rowReceipt.Role="source_only_private_initializer"
                rowReceipt.OmittedID=r.id
                rowReceipt.LHS=append(rowReceipt.LHS,typedIRManualInitializerLHSReceipt{r.variable.Name(),varSpan,0})
                ownerReceipt.Rows=append(ownerReceipt.Rows,rowReceipt)
                // No generated instructions or storage; preserve this
                // original source ordinal at the same physical boundary.
                pos=row.end
                continue
            }
            if row.omitted!=nil||len(row.places)!=len(init.Lhs){return nil,fmt.Errorf("different actual represented initializer row destinations")}
            var stores []IRPlaceID
            for j,v:=range init.Lhs{
                symbol,err:=typedIRManualInitDestination(p,f,v,row.places[j],span);if err!=nil{return nil,err}
                varSpan:=p.objectSpan(v)
                if !typedIRManualInitSpan(p,varSpan,pkgID){return nil,fmt.Errorf("missing actual initializer LHS span")}
                rowReceipt.LHS=append(rowReceipt.LHS,typedIRManualInitializerLHSReceipt{v.Name(),varSpan,symbol})
                if symbol!=0{stores=append(stores,row.places[j])}
            }
            if len(stores)>row.end-row.begin{return nil,fmt.Errorf("missing actual initializer destination stores")}
            for j,place:=range stores{
                op:=block.Instrs[row.end-len(stores)+j]
                if len(op.Inputs)!=1||!typedIRSameManualInstruction(op,IRInstr{Op:IRStore,
                    Inputs:op.Inputs,Places:[]IRPlaceID{place},Span:span}){
                    return nil,fmt.Errorf("different actual final initializer destination store")
                }
            }
            if wantID!=0{
                manualCount++
                rowReceipt.Role="manual_initializer"
                if row.end-row.begin!=2||len(stores)!=1||result.sites[wantID].bound!=nil{
                    return nil,fmt.Errorf("different actual single manual initializer invocation/store")
                }
                op:=block.Instrs[row.begin]
                b,err:=verifyTypedIRManualInitInstruction(p,f,op);if err!=nil{return nil,err}
                if b.decl!=d||b.bindings!=owner.bindings||b.symbol!=f.Places[stores[0]].Symbol||
                    block.Instrs[row.begin+1].Inputs[0]!=op.Results[0]||
                    typedIRManualInitResultUses(f,op.Results[0])!=1{
                    return nil,fmt.Errorf("manual initializer result does not solely store into its original global")
                }
                result.sites[wantID]=typedIRManualInitCheckedSite{b,row,op.Results[0]}
            }else{
                for _,op:=range block.Instrs[row.begin:row.end]{
                    if op.Op==IRManualInit{return nil,irUnsupported(op.Span,"ordinary initializer row contains a manual invocation")}
                }
            }
            pos=row.end
            ownerReceipt.Rows=append(ownerReceipt.Rows,rowReceipt)
        }
        if pos!=len(block.Instrs)||manualCount==0{return nil,fmt.Errorf("incomplete actual initializer row partition")}
        result.owners=append(result.owners,ownerReceipt)
    }
    if result.bindings==nil||len(actualOwners)!=len(p.manualInitializerOwners)||len(result.sites)!=n{
        return nil,fmt.Errorf("omitted actual manual initializer owner or invocation")
    }
    for _,d:=range p.manualPlan.initializers{
        if d==nil||result.sites[d.id].bound==nil||result.sites[d.id].bound.decl!=d||
            result.sites[d.id].bound!=p.manualInitializers[d.id]{
            return nil,fmt.Errorf("omitted actual manual initializer manifest entry")
        }
    }
    actualOps:=0
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if op.Op!=IRManualInit{continue}
        actualOps++
        site:=result.sites[op.Index]
        if site.bound==nil||site.bound.function!=f||block.ID!=f.Entry||j!=site.row.begin{
            return nil,irUnsupported(op.Span,"different actual complete manual initializer operation census")
        }
    }}}
    if actualOps!=n{return nil,fmt.Errorf("different actual manual initializer count")}
    return result,nil
}

// Complete the actual emitted proof for every source row, not only
// manually owned rows. These byte ranges partition the real generated
// entry-arm instruction text, including ordinary and blank RHS work.
func typedIRBindManualInitEmissions(p *IRProgram,proof *typedIRManualInitProof,out map[string][]byte)error{
    for index:=range proof.owners{
        receipt:=&proof.owners[index]
        owner:=p.manualInitializerOwners[receipt.Symbol]
        if owner==nil||owner.emission==nil{return fmt.Errorf("missing actual initializer emitted row receipt")}
        emission:=owner.emission
        raw:=out[receipt.Rust]
        fs,fe:=emission.functionStart,emission.functionEnd
        if emission.owner!=owner||emission.file!=receipt.FileID||owner.function!=p.Function(receipt.Symbol)||
            len(raw)==0||fs<0||fe<=fs||fe>len(raw)||len(emission.boundaries)!=receipt.Operations+1{
            return fmt.Errorf("different actual initializer emitted function/operation range")
        }
        offsets:=emission.boundaries
        if offsets[0]<fs||offsets[len(offsets)-1]>=fe{return fmt.Errorf("different actual initializer emitted arm range")}
        for j,pos:=range offsets{
            if pos<fs||pos>=fe||j>0&&pos<offsets[j-1]{return fmt.Errorf("different actual initializer instruction byte order")}
        }
        receipt.RustFunctionStart=fs;receipt.RustFunctionEnd=fe
        receipt.RustOperationsStart=offsets[0];receipt.RustOperationsEnd=offsets[len(offsets)-1]
        pos:=receipt.RustOperationsStart
        for j:=range receipt.Rows{
            row:=&receipt.Rows[j]
            if row.Begin<0||row.End<row.Begin||row.End>=len(offsets){return fmt.Errorf("different actual emitted initializer row interval")}
            start,end:=offsets[row.Begin],offsets[row.End]
            if start!=pos||end<start||(row.Begin!=row.End&&end==start){
                return fmt.Errorf("nonempty original initializer row lacks actual emitted work")
            }
            row.RustStart=start;row.RustEnd=end;row.RustSHA256=typedIRManualDigest(raw[start:end])
            pos=end
        }
        if pos!=receipt.RustOperationsEnd{return fmt.Errorf("incomplete emitted original initializer row partition")}
    }
    return nil
}

func appendTypedIRManualInitializerAssets(e irRustEmitter,root *strings.Builder,out map[string][]byte,
    receipt typedIRManualAssetReceipt,add func(string,[]byte)error)(typedIRManualInitializerAssetReceipt,error){
    p:=e.p
    proof,err:=verifyTypedIRManualInitializers(p)
    if err!=nil{return typedIRManualInitializerAssetReceipt{},err}
    if proof==nil||len(proof.sites)==0{return typedIRManualInitializerAssetReceipt{},fmt.Errorf("missing actual manual initializer asset proof")}
    if err:=typedIRBindManualInitEmissions(p,proof,out);err!=nil{return typedIRManualInitializerAssetReceipt{},err}
    receipt.Schema="go2rust-manual-adapters/receipt-v2"
    if receipt.Adapters==nil{receipt.Adapters=make([]*typedIRManualArtifact,0)}
    // The synthetic function remains a real original package init owner,
    // but each manually supplied RHS and its exact bridge Store are not
    // fully generated operations.
    n:=len(proof.sites)
    mixed:=len(proof.owners)
    if receipt.GeneratedOperations<2*n||receipt.GeneratedPackageInitializers<mixed{
        return typedIRManualInitializerAssetReceipt{},fmt.Errorf("different actual manual initializer accounting")
    }
    receipt.GeneratedOperations-=2*n
    result:=typedIRManualInitializerAssetReceipt{typedIRManualAssetReceipt:receipt,
        InitializerOwners:proof.owners,Startup:proof.startup,ManualInitializerActions:n,
        MixedPackageInitializerOwners:mixed,
        FullyGeneratedPackageInitializerOwners:receipt.GeneratedPackageInitializers-mixed,
        ManualInitializerBridgeOperations:2*n}
    for _,d:=range p.manualPlan.initializers{
        site:=proof.sites[d.id]
        bound:=site.bound
        local:=e;local.fn=bound.function
        artifact,err:=p.manualPlan.initializerArtifact(local,bound)
        if err!=nil{return result,err}
        if artifact==nil||artifact.Role!="manual_initializer"||artifact.Symbol!=bound.symbol||
            artifact.Instance!=bound.function.Instance||artifact.InitOrdinal!=site.row.ordinal||
            len(out[artifact.OriginalRust])==0||len(out[artifact.InitOwnerRust])==0{
            return result,fmt.Errorf("missing actual manual initializer source/owner counterpart")
        }
        if err:=add(artifact.WrapperPath,artifact.Wrapper);err!=nil{return result,err}
        if err:=add(artifact.SourcePath,artifact.Source);err!=nil{return result,err}
        fmt.Fprintf(root,"mod %s;\n",artifact.Module)
        f:=bound.function
        result.Initializers=append(result.Initializers,&typedIRManualInitializerSiteReceipt{
            typedIRManualInitializerArtifact:artifact,ID:d.id,OwnerSymbol:f.Symbol,ResultType:bound.result,
            Block:f.Entry,Instruction:site.row.begin,Result:site.result,StoreInstruction:site.row.begin+1,
            Place:site.row.places[0],VariableSpan:p.Symbols[bound.symbol].Span,
            OwnerFile:p.Files[f.File].Path,OwnerFileID:f.File,
        })
    }
    return result,nil
}
