package compiler

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "strconv"
)

// A separate, Itoa-only, original unit receipt.  The command route,
// canonical selected strconv source and existing startup authority do
// not change.  Only actual post-bind Test-reachable direct calls count.
type typedIRItoaUnitPoint struct{ f *IRFunction; block IRBlockID; row int }
// The same lexical direct call may be instantiated in distinct callers,
// but one actual caller instance must own exactly one physical call row.
type typedIRItoaInvocationKey struct{ caller IRInstanceID; call *ast.CallExpr }
type typedIRItoaInvocationEdge struct{
    point typedIRItoaUnitPoint
    source *Package
    target *typedIRInstance
    instruction IRInstr
}
type typedIRItoaUnitReceipt struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    profile *typedIRStockProfile
    source *Package
    stock *types.Package
    origin *types.Func
    roots []IRTestRoot
    testing []byte
    reach map[IRSymbolID]bool
    invocations map[typedIRItoaInvocationKey]typedIRItoaInvocationEdge
    sites map[typedIRItoaUnitPoint]*typedIRCheckedExternalFunctionSite
}

func(r *typedIRItoaUnitReceipt) matches(o *typedIRNumErrorOwner)bool{
    if r==nil||o==nil||o.q==nil||o.stockTxn==nil||r.program==nil{return false}
    p:=r.program
    return o.q.program==p&&o.stockTxn.program==p&&o.stockTxn.owner==o.q&&
        o.stockTxn.bindings==r.bindings&&r.bindings!=nil&&r.bindings.Program==p&&
        o.stockTxn.profile==r.profile&&o.profile==r.profile&&p.StockProfile==r.profile&&
        r.stock==o.stock&&r.origin==o.itoa&&r.source!=nil&&len(p.Packages)==2&&
        p.Packages[1].Source==r.source&&typedIRChannelOrdinaryOwnership(p)&&
        typedIRMathPureOrdinaryUnit(p,r.profile)&&reflect.DeepEqual(r.roots,p.TestRoots)&&
        bytes.Equal(r.testing,p.TestingProfile)&&r.invocations!=nil&&len(r.sites)!=0
}
func(r *typedIRItoaUnitReceipt) checkedSite(f *IRFunction,block IRBlockID,row int)(*typedIRCheckedExternalFunctionSite,error){
    bad:=func()(*typedIRCheckedExternalFunctionSite,error){return nil,fmt.Errorf("unproved actual ordinary unit Itoa source/sample")}
    if r==nil||r.program==nil||r.bindings==nil||r.source==nil||r.source.Info==nil||f==nil||r.program.Function(f.Symbol)!=f||
        !r.reach[f.Symbol]||f.ManualAdapter!=0||r.program.SourcePackage(f.Package)!=r.source{return bad()}
    site,err:=typedIRCheckedDirectDependencyFunctionCall(r.bindings,f,block,row,r.origin)
    if err!=nil{return nil,err}
    if site.source!=r.source||site.expression==nil||len(site.expression.Args)!=1||
        len(site.instruction.Inputs)!=1||!types.Identical(r.source.Info.TypeOf(site.expression),types.Typ[types.String]){return bad()}
    sel,ok:=ast.Unparen(site.expression.Fun).(*ast.SelectorExpr)
    if !ok||r.source.Info.Uses[sel.Sel]!=r.origin{return bad()}
    qual,ok:=ast.Unparen(sel.X).(*ast.Ident)
    if !ok{return bad()}
    imp,_:=r.source.Info.Uses[qual].(*types.PkgName)
    if imp==nil||imp.Pkg()!=r.source.Type||imp.Imported()!=r.stock{return bad()}
    frame:=typedIRStockScalarProducerFrame(r.program,f,nil)
    if frame==nil{return bad()}
    at:=typedIRFormatFloatPoint{block:block,row:row}
    v:=site.instruction.Inputs[0]
    expr:=site.expression.Args[0]
    want:=types.Typ[types.Int]
    _,sample,ok:=typedIRStockSampledScalarArgument(r.program,f,frame,site.instruction,at,expr,v,want,false)
    budget,last:=256,-1
    if !ok||!typedIRStockSampledScalarDynamicArgument(r.program,r.bindings,f,frame,at,sample,expr,v,want,0,&budget,&last){return bad()}
    return site,nil
}
func(r *typedIRItoaUnitReceipt) checkSite(o *typedIRNumErrorOwner,f *IRFunction,i IRInstr)error{
    if !r.matches(o)||f==nil{return irUnsupported(i.Span,"different actual ordinary unit Itoa owner")}
    count:=0
    for key,saved:=range r.sites{
        if key.f!=f||saved.instruction.Span!=i.Span{continue}
        fresh,err:=r.checkedSite(f,key.block,key.row)
        if err!=nil{return err}
        if !saved.same(fresh)||!reflect.DeepEqual(fresh.instruction,i){return irUnsupported(i.Span,"different actual ordinary unit Itoa site")}
        count++
    }
    if count!=1{return irUnsupported(i.Span,"missing complete ordinary unit Itoa physical site")}
    return nil
}

// The shared possible-call traversal intentionally counts formation of
// function/method/closure values. Retain that conservative traversal for
// startup exclusion and asynchronous Test refusal, but it cannot prove
// that a Test actually has an invocation edge to the Itoa-containing
// body. This narrower first route follows only ordinary direct local
// function invocations, joined to their actual source call/instance.
// Indirect calls, deferred calls, method values and closure formation
// grant no reachability here.
func typedIRItoaUnitInvocationReach(p *IRProgram,b *typedIRInstanceBindings,possible map[IRSymbolID]bool)(map[IRSymbolID]bool,error){
    reach,_,err:=typedIRItoaUnitInvocationFacts(p,b,possible)
    return reach,err
}
func typedIRItoaUnitInvocationFacts(p *IRProgram,b *typedIRInstanceBindings,possible map[IRSymbolID]bool)(map[IRSymbolID]bool,map[typedIRItoaInvocationKey]typedIRItoaInvocationEdge,error){
    bad:=func() (map[IRSymbolID]bool,map[typedIRItoaInvocationKey]typedIRItoaInvocationEdge,error){return nil,nil,fmt.Errorf("different actual direct ordinary unit Itoa invocation graph")}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||len(possible)==0{return bad()}
    tests,_,err:=typedIRTestingShortRoots(p)
    if err!=nil{return nil,nil,err}
    seen:=map[IRSymbolID]bool{}
    edges:=map[typedIRItoaInvocationKey]typedIRItoaInvocationEdge{}
    work:=append([]IRSymbolID(nil),tests...)
    files:=newTypedIRRecursiveMethodFileIndex(p)
    for head:=0;head<len(work);head++{
        id:=work[head]
        if seen[id]{continue}
        f:=p.Function(id)
        if !possible[id]||f==nil||f.Symbol!=id||f.ManualAdapter!=0||f.Entry==0||int(f.Entry)>=len(f.Blocks){return bad()}
        seen[id]=true
        blocks,ok:=typedIRStaticCallableReach(f,0)
        if !ok{return bad()}
        for j,block:=range f.Blocks{
            if j==0{continue}
            if block.ID!=IRBlockID(j){return bad()}
            // A retained disconnected source instruction after return
            // is not an invocation edge from this Test-root body.
            // Both successors of a checked branch remain possible.
            if !blocks[block.ID]{continue}
            for row,i:=range block.Instrs{
                if i.Op!=IRCall||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone{continue}
                target:=p.Function(i.Symbol)
                if target==nil||!possible[i.Symbol]{continue}
                // Only a checked ordinary direct local function, not
                // a dynamically selected method/closure/instance.
                if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||target.Symbol!=i.Symbol||target.Instance==0||
                    i.Instance!=target.Instance||b.functions[i.Instance]!=i.Symbol||target.ManualAdapter!=0{return bad()}
                instance:=b.Graph.Instance(i.Instance)
                if instance==nil||instance.ID!=i.Instance||instance.External||instance.InitOwner||
                    instance.Decl==nil||target.Decl!=instance.Decl||instance.Signature==nil||instance.Origin==nil||
                    p.Symbols[i.Symbol].Object!=instance.Origin{return bad()}
                expr,owner,_,ok:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,func(x ast.Expr)bool{
                    call,yes:=ast.Unparen(x).(*ast.CallExpr)
                    if !yes{return false}
                    ref,valid:=b.Graph.Resolve(f.Instance,call.Fun)
                    return valid&&ref.Kind==typedIRDirectFunction&&ref.Instance==instance.ID&&
                        ref.Origin==instance.Origin&&ref.Signature!=nil&&types.Identical(ref.Signature,instance.Signature)&&
                        !ref.Indirect&&!ref.DynamicInterface
                },files)
                if !ok||expr==nil||owner!=p.SourcePackage(f.Package){return bad()}
                call,ok:=ast.Unparen(expr).(*ast.CallExpr)
                if !ok||f.Instance==0{return bad()}
                key:=typedIRItoaInvocationKey{f.Instance,call}
                if _,duplicate:=edges[key];duplicate{return nil,nil,fmt.Errorf("duplicate physical ordinary unit Itoa invocation source occurrence")}
                edges[key]=typedIRItoaInvocationEdge{typedIRItoaUnitPoint{f,block.ID,row},owner,instance,typedIRMethodSiteCloneInstruction(i)}
                if !seen[i.Symbol]{work=append(work,i.Symbol)}
            }
        }
    }
    return seen,edges,nil
}

func prepareTypedIRItoaUnitReceipt(o *typedIRNumErrorOwner)(*typedIRItoaUnitReceipt,error){
    bad:=func(detail string)(*typedIRItoaUnitReceipt,error){return nil,fmt.Errorf("unproved ordinary Itoa unit source: %s",detail)}
    if o==nil||o.q==nil||o.stockTxn==nil||o.source==nil||o.stock==nil||o.itoa==nil{return bad("actual source owner")}
    p,b:=o.q.program,o.stockTxn.bindings
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||o.stockTxn.program!=p||o.stockTxn.owner!=o.q||
        o.stockTxn.profile!=o.profile||o.profile!=p.StockProfile||p.IntBits!=64||!typedIRChannelOrdinaryOwnership(p)||
        !typedIRMathPureOrdinaryUnit(p,o.profile)||len(p.Packages)!=2||p.Compiler==nil||p.Compiler.ext==nil||
        o.stock.Path()!="strconv"||!o.stock.Complete()||p.packageIDs[o.stock]!=0||!p.StockPaths["strconv"]||
        o.itoa.Pkg()!=o.stock||o.itoa.Origin()!=o.itoa||o.stock.Scope().Lookup("Itoa")!=o.itoa{return bad("actual checked original unit profile")}
    canonical,err:=p.Compiler.ext.Import("strconv")
    if err!=nil||canonical!=o.stock{return bad("different actual canonical strconv owner")}
    pkg:=p.Packages[1]
    source:=p.SourcePackage(pkg.ID)
    if source==nil||source!=pkg.Source||source.Type==nil||source.Info==nil||p.packageIDs[source.Type]!=pkg.ID||
        !p.testingOwnsStandardImport(source.Type,p.TestingPackage)||len(source.Type.Imports())!=2{return bad("complete actual local strconv/testing roots")}
    roots:=map[*types.Package]bool{}
    for _,dep:=range source.Type.Imports(){
        if dep!=o.stock&&dep!=p.TestingPackage||roots[dep]{return bad("different actual local direct roots")}
        roots[dep]=true
    }
    if !roots[o.stock]||!roots[p.TestingPackage]{return bad("different actual direct root inverse")}
    possible,err:=typedIRMathPureUnitReach(p,o.profile)
    if err!=nil{return nil,err}
    reach,invocations,err:=typedIRItoaUnitInvocationFacts(p,b,possible)
    if err!=nil{return nil,err}
    for _,test:=range p.TestRoots{
        if test.Package!=pkg.ID||test.Object==nil||test.Object.Pkg()!=source.Type||!reach[test.Symbol]{return bad("different bound Test root")}
    }
    r:=&typedIRItoaUnitReceipt{p,b,o.profile,source,o.stock,o.itoa,append([]IRTestRoot(nil),p.TestRoots...),
        append([]byte(nil),p.TestingProfile...),reach,invocations,map[typedIRItoaUnitPoint]*typedIRCheckedExternalFunctionSite{}}
    owned:=func(obj types.Object)bool{
        if obj==nil{return false}
        if owner:=obj.Pkg();owner!=nil&&owner.Path()==o.stock.Path(){return true}
        imp,_:=obj.(*types.PkgName)
        return imp!=nil&&imp.Imported()!=nil&&imp.Imported().Path()==o.stock.Path()
    }
    used:=map[*ast.Ident]bool{}
    for _,f:=range p.Functions{
        if f==nil||p.Function(f.Symbol)!=f{return bad("different physical function owner")}
        for _,place:=range f.Places[1:]{if owned(o.symbol(place.Symbol)){return bad("stock address/place use")}}
        for _,id:=range append(append([]IRSymbolID(nil),f.Captures...),f.CapturedCells...){if owned(o.symbol(id)){return bad("stock capture use")}}
        for j,bb:=range f.Blocks{
            if j==0{continue}
            if bb.ID!=IRBlockID(j){return bad("different physical block")}
            for k,i:=range bb.Instrs{
                if possible[f.Symbol]{
                    switch i.Op{case IRGo,IRGoClosure,IRGoIndirect,IRGoMethod:return bad("unproved asynchronous Test invocation")}
                }
                obj:=o.symbol(i.Symbol)
                if !owned(obj){continue}
                if obj!=o.itoa{return bad("unsupported other stock member")}
                site,err:=r.checkedSite(f,bb.ID,k)
                if err!=nil{return nil,err}
                key:=typedIRItoaUnitPoint{f,bb.ID,k}
                if r.sites[key]!=nil{return bad("duplicate physical stock site")}
                r.sites[key]=site
                sel:=ast.Unparen(site.expression.Fun).(*ast.SelectorExpr)
                used[sel.Sel]=true
                used[ast.Unparen(sel.X).(*ast.Ident)]=true
            }
        }
    }
    if len(r.sites)==0{return bad("missing selected Itoa operation")}
    files:=map[IRFileID]bool{}
    if len(source.Files)!=len(pkg.Files){return bad("different selected file census")}
    for _,id:=range pkg.Files{
        if id==0||int(id)>=len(p.Files)||files[id]||p.Files[id].Package!=pkg.ID||p.Files[id].ID!=id{return bad("different physical file row")}
        files[id]=true
    }
    seen:=map[*ast.Ident]bool{}
    imports:=map[*types.PkgName]bool{}
    lexicalRoots:=map[*types.Package]bool{}
    for _,file:=range source.Files{
        if file==nil{return bad("missing checked source file")}
        id:=p.fileIDs[file]
        if !files[id]||p.Files[id].AST!=file{return bad("different selected source file")}
        delete(files,id)
        fileImports:=map[*types.PkgName]bool{}
        for _,spec:=range file.Imports{
            if spec==nil||spec.Path==nil{return bad("missing actual checked direct import")}
            var obj types.Object
            if spec.Name!=nil{obj=source.Info.Defs[spec.Name]}else{obj=source.Info.Implicits[spec]}
            imp,_:=obj.(*types.PkgName)
            if imp==nil||imp.Pkg()!=source.Type||!roots[imp.Imported()]||imp.Name()=="_"||imp.Name()=="."{return bad("different checked direct import")}
            path,e:=strconv.Unquote(spec.Path.Value)
            if e!=nil||path!=imp.Imported().Path()||fileImports[imp]{return bad("different checked direct import path")}
            lexicalRoots[imp.Imported()]=true
            fileImports[imp]=true
            if imp.Imported()==o.stock{imports[imp]=false}
        }
        valid:=true
        ast.Inspect(file,func(n ast.Node)bool{
            ident,ok:=n.(*ast.Ident)
            if !ok||!owned(source.Info.Uses[ident]){return true}
            if seen[ident]||!used[ident]{valid=false;return false}
            if imp,ok:=source.Info.Uses[ident].(*types.PkgName);ok{
                if !fileImports[imp]{valid=false;return false}
                imports[imp]=true
            }
            seen[ident]=true
            return true
        })
        if !valid{return bad("unentered or retained checked strconv source use")}
    }
    if len(files)!=0||len(pkg.Files)!=len(p.Files)-1||len(seen)!=len(used)||len(imports)==0||!lexicalRoots[o.stock]||!lexicalRoots[p.TestingPackage]{return bad("different actual source/file/operation inverse")}
    for _,used:=range imports{if !used{return bad("unconsumed canonical strconv import")}}
    for id,obj:=range source.Info.Uses{
        if owned(obj)&&(id==nil||!seen[id]){return bad("detached checked stock source use")}
    }
    return r,nil
}

func(r *typedIRItoaUnitReceipt) revalidate(o *typedIRNumErrorOwner)error{
    if !r.matches(o){return fmt.Errorf("different final ordinary unit Itoa source owner")}
    fresh,err:=prepareTypedIRItoaUnitReceipt(o)
    if err!=nil{return err}
    if fresh.source!=r.source||!reflect.DeepEqual(fresh.reach,r.reach)||len(fresh.sites)!=len(r.sites)||
        len(fresh.invocations)!=len(r.invocations){return fmt.Errorf("different final ordinary unit Itoa census")}
    for key,saved:=range r.invocations{
        now,ok:=fresh.invocations[key]
        if !ok||saved.point!=now.point||saved.source!=now.source||saved.target!=now.target||
            !reflect.DeepEqual(saved.instruction,now.instruction){return fmt.Errorf("different final ordinary unit Itoa invocation census")}
    }
    for key,site:=range r.sites{
        if !site.same(fresh.sites[key]){return fmt.Errorf("different final ordinary unit Itoa site")}
    }
    return nil
}
