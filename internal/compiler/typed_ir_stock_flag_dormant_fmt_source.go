package compiler

// Private, source-only dormant import certificate. The fmt import and
// its full original dependency graph stay present; no stock operation,
// initializer or emitted startup permission is granted by this proof.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
)

type typedIRFlagDormantFmtCall struct {
    declaration *ast.FuncDecl
    function *types.Func
    call *ast.CallExpr
    qualifier *types.PkgName
    qualifierUse,memberUse *ast.Ident
    span IRSpan
}
type typedIRFlagDormantFmtSource struct {
    p *IRProgram
    b *typedIRInstanceBindings
    edge typedIRFlagBoundaryEdge
    earlier,entry *Package
    stock,number *types.Package
    fmtFunction *types.Func
    files []typedIRFlagRedundantFile
    declarations []*ast.FuncDecl
    dormant []*types.Func
    calls []typedIRFlagDormantFmtCall
    earlierFrames []*IRFunction
}
func(r *typedIRFlagDormantFmtSource) same(now *typedIRFlagDormantFmtSource)bool{
    if r==nil||now==nil{return r==now}
    if r.p!=now.p||r.b!=now.b||r.edge!=now.edge||r.earlier!=now.earlier||r.entry!=now.entry||
       r.stock!=now.stock||r.number!=now.number||r.fmtFunction!=now.fmtFunction||
       len(r.files)!=len(now.files)||len(r.declarations)!=len(now.declarations)||len(r.dormant)!=len(now.dormant)||
       len(r.calls)!=len(now.calls)||len(r.earlierFrames)!=len(now.earlierFrames){return false}
    for i,x:=range r.files{if x!=now.files[i]{return false}}
    for i,x:=range r.declarations{if x!=now.declarations[i]{return false}}
    for i,x:=range r.dormant{if x!=now.dormant[i]{return false}}
    for i,x:=range r.calls{if x!=now.calls[i]{return false}}
    for i,x:=range r.earlierFrames{if x!=now.earlierFrames[i]{return false}}
    return true
}

// Only ordinary, already checked, two-local-package flag source. A
// formatter reference in a never-selected receiverless declaration is
// not a physical fmt operation in that source package. This proof does
// not rely on the declaration's name, signature shape, numeric radix,
// format text or caller's literal inputs. Require selected source and
// complete graph/IR contact absence independently.
func prepareTypedIRFlagDormantFmtSource(r *typedIRFlagStartupBoundary,edge typedIRFlagBoundaryEdge)(*typedIRFlagDormantFmtSource,error){
    fail:=func(s string)(*typedIRFlagDormantFmtSource,error){return nil,fmt.Errorf("unproved dormant ordinary flag fmt source: %s",s)}
    if r==nil||r.p==nil||r.b==nil||r.nomination==nil||r.nomination.p!=r.p||r.nomination.b!=r.b||
       !typedIRFlagBoolProfile(r.p,r.b)||len(r.order)!=2||len(r.prior)!=1||edge.id!=r.prior[0]||
       edge.source==nil||edge.dep==nil||edge.dep.Path()!="fmt"||edge.dep!=r.nomination.console{return fail("same bounded ordinary source boundary")}
    p,b:=r.p,r.b;g:=b.Graph
    if g==nil||g.constantEarlyReturnProgram!=p||g.expanded!=len(g.instances)||len(g.order)!=2||g.order[0]!=p.SourcePackage(edge.id)||
       g.order[1]!=p.SourcePackage(r.owner)||len(p.Packages)!=3||r.order[0]!=edge.id||r.order[1]!=r.owner{
        return fail("complete earlier-to-entry source order and expanded graph")
    }
    nedge:=0;for _,e:=range r.edges{if e==edge{nedge++}}
    if nedge!=1{return fail("actual earlier fmt source edge")}
    src,entry:=p.SourcePackage(edge.id),p.SourcePackage(r.owner)
    if src==nil||src.Type!=edge.source||src.Info==nil||entry==nil||entry.Type==nil||entry.Info==nil||
       entry!=r.nomination.registration.source||p.packageIDs[src.Type]!=edge.id||p.packageIDs[entry.Type]!=r.owner||
       g.packages[src.Type]!=src||g.packages[entry.Type]!=entry||len(p.Packages[edge.id].Globals)!=0||
       len(p.Packages[edge.id].InitOrder)!=0||len(p.Packages[edge.id].InitFuncs)!=0||p.Packages[edge.id].InitFunction!=0||
       len(src.Info.InitOrder)!=0||g.initOwners[src.Type]!=0{return fail("actual earlier stateless local source")}
    stock,err:=typedIRFlagBoundaryCanonicalStock(p,"fmt")
    if err!=nil||stock!=edge.dep{return fail("canonical fmt export")}
    number,err:=typedIRFlagBoundaryCanonicalStock(p,"strconv")
    if err!=nil{return nil,err}
    formatter,ok:=stock.Scope().Lookup("Sprintf").(*types.Func)
    if !ok||formatter.Pkg()!=stock||formatter.Origin()!=formatter{return fail("canonical dormant direct formatter")}
    imported:=func(a,d *types.Package)bool{
        n:=0;for _,x:=range a.Imports(){if x==d{n++}else if x==nil||x.Path()==d.Path(){return false}};return n==1
    }
    if len(src.Type.Imports())!=2||!imported(src.Type,stock)||!imported(src.Type,number)||
       !typedIRStockInventorySameSet(src.Imports,[]string{"fmt","strconv"})||
       !imported(entry.Type,src.Type)||!imported(entry.Type,stock){
        return fail("same actual local and stock import edges")
    }
    result:=&typedIRFlagDormantFmtSource{p:p,b:b,edge:edge,earlier:src,entry:entry,stock:stock,number:number,fmtFunction:formatter}
    dormant:=map[*types.Func]bool{};deadDecls:=map[ast.Node]bool{};deadBodies:=map[*ast.BlockStmt]bool{}
    allowedQuals:=map[*types.PkgName]bool{}
    allowedQualUses:=map[*ast.Ident]*types.PkgName{};allowedMemberUses:=map[*ast.Ident]bool{}
    checkType:=func(t types.Type)bool{return typedIRFlagRedundantTypeContact(t,stock,map[types.Type]bool{})}
    for _,row:=range p.Packages[1:]{
        sp:=row.Source
        if sp==nil||sp.Type==nil||sp.Info==nil||len(row.Files)!=len(sp.Files){return fail("complete local selected source files")}
        remaining:=map[*ast.File]bool{}
        for _,f:=range sp.Files{if f==nil||remaining[f]{return fail("actual local file census")};remaining[f]=true}
        for _,fid:=range row.Files{
            if fid==0||int(fid)>=len(p.Files){return fail("actual physical file ID")}
            f:=p.Files[fid]
            if f.ID!=fid||f.Package!=row.ID||f.AST==nil||!remaining[f.AST]||p.fileIDs[f.AST]!=fid||
               f.Source==nil||!filepath.IsAbs(f.Physical){return fail("same physical checked source file")}
            delete(remaining,f.AST)
            path,e:=filepath.EvalSymlinks(f.Physical);st,se:=os.Lstat(f.Physical);raw,re:=os.ReadFile(f.Physical)
            if e!=nil||path!=f.Physical||se!=nil||!st.Mode().IsRegular()||re!=nil||!bytes.Equal(raw,f.Source)||
               p.Compiler.fs.File(f.AST.Pos())==nil||p.Compiler.fs.File(f.AST.Pos()).Size()!=len(raw){return fail("actual checked source bytes")}
            result.files=append(result.files,typedIRFlagRedundantFile{fid,f.AST,externalSHA(raw)})
            if sp!=src{continue}
            var qual *types.PkgName
            for _,im:=range f.AST.Imports{
                pn:=src.Info.PkgNameOf(im)
                if pn==nil||pn.Pkg()!=src.Type||pn.Imported()==nil{return fail("actual earlier import object")}
                if pn.Imported().Path()!="fmt"{continue}
                if qual!=nil||pn.Imported()!=stock||pn.Name()=="_"||pn.Name()=="."{return fail("ordinary direct fmt qualifier")}
                qual=pn;allowedQuals[pn]=true
            }
            for _,d:=range f.AST.Decls{
                if gen,ok:=d.(*ast.GenDecl);ok{if gen.Tok!=token.IMPORT{return fail("earlier top-level state/type")};continue}
                decl,ok:=d.(*ast.FuncDecl)
                if !ok||decl.Recv!=nil||decl.Body==nil||decl.Name.Name=="init"||decl.Type.TypeParams!=nil{return fail("earlier ordinary receiverless declaration")}
                fn,ok:=src.Info.Defs[decl.Name].(*types.Func)
                if !ok||fn.Pkg()!=src.Type||fn.Origin()!=fn||fn.Parent()!=src.Type.Scope()||src.Type.Scope().Lookup(fn.Name())!=fn||
                   checkType(fn.Type()){return fail("actual earlier callable declaration")}
                result.declarations=append(result.declarations,decl)
                start:=len(result.calls)
                malformed:=false
                ast.Inspect(decl.Body,func(n ast.Node)bool{
                    if _,ok:=n.(*ast.FuncLit);ok{malformed=true;return false}
                    if sel,ok:=n.(*ast.SelectorExpr);ok&&qual!=nil{
                        if id,ok:=ast.Unparen(sel.X).(*ast.Ident);ok&&id.Name==qual.Name(){
                            ob:=src.Info.Uses[id]
                            if ob==nil||ob==qual&&(src.Info.Uses[sel.Sel]!=formatter||src.Info.Selections[sel]!=nil){malformed=true}
                        }
                    }
                    call,ok:=n.(*ast.CallExpr);if !ok{return true}
                    sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||src.Info.Selections[sel]!=nil||src.Info.Uses[sel.Sel]!=formatter{return true}
                    id,ok:=ast.Unparen(sel.X).(*ast.Ident)
                    if !ok||qual==nil||src.Info.Uses[id]!=qual{return true}
                    // Only actual checked direct function invocations;
                    // no fmt function value or non-call source observer.
                    allowedQualUses[id]=qual;allowedMemberUses[sel.Sel]=true
                    result.calls=append(result.calls,typedIRFlagDormantFmtCall{decl,fn,call,qual,id,sel.Sel,p.SpanNode(call)})
                    return true
                })
                if malformed{return fail("earlier nested callback or incomplete canonical fmt selector")}
                if len(result.calls)>start{
                    dormant[fn]=true;deadDecls[decl]=true;deadBodies[decl.Body]=true
                    result.dormant=append(result.dormant,fn)
                    if d,ok:=g.decls[fn];!ok||d.p!=src||d.decl!=decl||len(g.byOrigin[fn])!=0||p.symbolIDs[fn]!=0{
                        return fail("formatter declaration selected by actual demand graph")
                    }
                }
            }
        }
        if len(remaining)!=0{return fail("missing selected source file")}
    }
    if len(allowedQuals)==0||len(result.dormant)==0||len(result.calls)==0||len(result.declarations)<=len(result.dormant){return fail("actual dormant and live source declarations")}
    // Complete lexical census including unselected declarations and
    // nested bodies in both source packages. No use of a dormant
    // callable, including a source-only reference in another function.
    observedQuals:=map[*types.PkgName]bool{}
    for _,row:=range p.Packages[1:]{
        sp:=row.Source
        for id,o:=range sp.Info.Uses{
            if fn,ok:=o.(*types.Func);ok&&dormant[fn]{return fail("local dormant callable source observation")}
            if sp!=src||o==nil{continue}
            if pn,ok:=o.(*types.PkgName);ok&&pn.Imported()!=nil&&pn.Imported().Path()=="fmt"{
                if !allowedQuals[pn]||allowedQualUses[id]!=pn{return fail("additional earlier fmt qualifier observation")}
                observedQuals[pn]=true
            }
            if o.Pkg()!=nil&&o.Pkg().Path()=="fmt"&&(o!=formatter||!allowedMemberUses[id]){return fail("additional earlier fmt member observation")}
        }
    }
    if len(observedQuals)!=len(allowedQuals){return fail("fmt import has no exact dormant call contact")}
    checkObject:=func(o types.Object)bool{
        if typedIRImportOnlyAbsent(o){return false}
        if fn,ok:=o.(*types.Func);ok&&dormant[fn]{return true}
        if o.Pkg()!=nil&&o.Pkg().Path()=="fmt"{return true}
        if pn,ok:=o.(*types.PkgName);ok{return pn.Imported()!=nil&&pn.Imported().Path()=="fmt"}
        return checkType(o.Type())
    }
    // Close both source demand and checked typed physical demand. In
    // particular, fmt reachable from the entry is not evidence at the
    // earlier importer, and cannot repair an earlier physical fmt use.
    for _,inst:=range g.Instances(){
        if inst==nil||dormant[inst.Origin]||deadDecls[inst.Decl]{return fail("actual dormant instance demand")}
        if inst.Package!=src{continue}
        if inst.External||inst.InitOwner||inst.Manual!=nil||inst.LocalResource!=nil||len(inst.Args)!=0||inst.Signature==nil||checkType(inst.Signature){return fail("earlier local callable type demand")}
    }
    for _,cl:=range g.Closures(){
        if cl==nil||cl.Package==src||deadDecls[cl.LexicalOwner]{return fail("earlier callback/capture demand")}
    }
    for id,refs:=range g.refs{
        inst:=g.Instance(id);if inst==nil{return fail("actual reference owner")}
        for _,ref:=range refs{
            if dormant[ref.Origin]{return fail("actual dormant reference")}
            if inst.Package==src&&(ref.Kind!=typedIRDirectFunction||checkObject(ref.Origin)||checkType(ref.Signature)||
               checkType(ref.ReceiverType)||checkType(ref.DeclaredReceiver)||ref.Selection!=nil||ref.Closure!=0){return fail("earlier fmt or opaque callable reference")}
        }
    }
    for _,sym:=range p.Symbols[1:]{
        if fn,ok:=sym.Object.(*types.Func);ok&&dormant[fn]{return fail("retained dormant IR symbol")}
        if sym.Package==edge.id&&checkObject(sym.Object){return fail("earlier fmt symbol")}
    }
    typeID:=func(id IRTypeID)bool{return id!=0&&(int(id)>=len(p.Types)||p.Types[id].Go==nil||checkType(p.Types[id].Go))}
    symbolID:=func(id IRSymbolID)bool{return id!=0&&(int(id)>=len(p.Symbols)||checkObject(p.Symbols[id].Object)||typeID(p.Symbols[id].Type))}
    for _,f:=range p.Functions{
        if f==nil||deadDecls[f.Decl]||deadBodies[f.Body]{return fail("actual dormant IR body")}
        if f.Package==edge.id{
            if f.InitOwner||f.Receiver!=0||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||f.ManualAdapter!=0||
               f.localResource!=nil||typeID(f.Signature)||symbolID(f.Symbol){return fail("earlier local physical frame")}
            result.earlierFrames=append(result.earlierFrames,f)
            for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{if symbolID(id){return fail("earlier local slot")}}}
            for _,v:=range f.Values[1:]{if typeID(v.Type){return fail("earlier local value type")}}
            for _,pl:=range f.Places[1:]{if symbolID(pl.Symbol)||typeID(pl.Type){return fail("earlier local place")}}
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Symbol!=0&&int(i.Symbol)>=len(p.Symbols){return fail("invalid physical symbol")}
            if i.Symbol!=0{if fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func);ok&&dormant[fn]{return fail("physical dormant symbol")}}
            if f.Package!=edge.id{continue}
            if symbolID(i.Symbol)||typeID(i.Type)||typeID(i.DeclaringReceiver)||i.Callee!=0||i.Closure!=0||
               len(i.SelectCases)!=0||i.SelectDefault{return fail("earlier physical fmt or opaque callable/type use")}
            if i.Instance!=0{
                inst:=g.Instance(i.Instance)
                if inst==nil||checkObject(inst.Origin)||checkType(inst.Signature){return fail("earlier actual external instance contact")}
            }
        }}
    }
    if len(result.earlierFrames)==0{return fail("no actual earlier callable frame")}
    return result,nil
}


// A source-only certificate is not startup authority. Retain exactly
// the complementary effect transaction, and rejoin both at final use.
type typedIRFlagDormantFmtReceipt struct{
    source *typedIRFlagDormantFmtSource
    effects *typedIRFlagDormantFmtEffects
}
func(r *typedIRFlagDormantFmtReceipt) same(now *typedIRFlagDormantFmtReceipt)bool{
    if r==nil||now==nil{return r==now}
    return r.source!=nil&&r.effects!=nil&&now.source!=nil&&now.effects!=nil&&
        r.source.edge==r.effects.edge&&now.source.edge==now.effects.edge&&
        r.source.same(now.source)&&r.effects.same(now.effects)
}
func(r *typedIRFlagBoolProvider) ownsDormantFmt(source,dep *types.Package)bool{
    if r==nil||r.boundary==nil||r.boundary.dormantFmt==nil||!r.finalOwner(r.transaction){return false}
    d:=r.boundary.dormantFmt
    if d.source==nil||d.effects==nil||d.source.edge!=d.effects.edge{return false}
    edge:=d.source.edge
    if edge.source!=source||edge.dep!=dep||r.transaction.owner.standardUses[source][dep]{return false}
    return r.boundary.revalidateExistingOwners(r.transaction,r)==nil
}
