package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
    "slices"
    "sort"
)

// Checked globals for a shared-interface worker. A Rust thread-local cell is
// not a shared Go variable. Snapshot only by-value, read-only worker inputs;
// parent-only scalar cells never leave the parent. No references cross this
// boundary and no worker may observe a later write.
type typedIRWorkerGlobals struct {
    frozen *typedIRFrozenArrayPlan
    roots map[IRSymbolID]bool
}
func(g *typedIRWorkerGlobals) allows(id IRSymbolID)bool{return g!=nil&&g.roots[id]}
func typedIRWorkerPlainGlobal(p *IRProgram,t types.Type)(size int64, array bool, ok bool){
    if t==nil||p.GoSizes==nil{return}
    basic:=func(x types.Type)bool{
        if n,named:=types.Unalias(x).(*types.Named);named&&(n.TypeArgs().Len()!=0||n.TypeParams().Len()!=0){return false}
        b,yes:=x.Underlying().(*types.Basic)
        return yes&&b.Kind()!=types.Uintptr&&b.Info()&types.IsUntyped==0&&b.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat)!=0
    }
    if n,named:=types.Unalias(t).(*types.Named);named&&(n.TypeArgs().Len()!=0||n.TypeParams().Len()!=0){return}
    if a,yes:=t.Underlying().(*types.Array);yes{
        if a.Len()<=0||a.Len()>16384||!basic(a.Elem()){return};array=true
    }else if !basic(t){return}
    size=p.GoSizes.Sizeof(t);ok=size>0&&size<=16384;return
}

func prepareTypedIRWorkerGlobals(p *IRProgram,q *typedIRInterfacePlanner,m *typedIRParentMaps)(*typedIRWorkerGlobals,bool){return prepareTypedIRWorkerGlobalsWithCalls(p,q,m,nil)}
func prepareTypedIRWorkerGlobalsWithCalls(p *IRProgram,q *typedIRInterfacePlanner,m *typedIRParentMaps,calls *typedIRParentCalls)(*typedIRWorkerGlobals,bool){return prepareTypedIRWorkerGlobalsWithRegion(p,q,m,calls,nil)}
func prepareTypedIRWorkerGlobalsWithRegion(p *IRProgram,q *typedIRInterfacePlanner,m *typedIRParentMaps,calls *typedIRParentCalls,region *typedIRParentRegion)(*typedIRWorkerGlobals,bool){
    // Do not widen programs with no globals or workers that solely use pointers.
    has:=false
    for _,s:=range p.Symbols[1:]{if s.Kind==IRSymbolVar&&(s.Global||s.External)&&!m.ordinaryGlobal(s.ID)&&!calls.ordinaryGlobal(s.ID)&&!calls.blankGlobal(s.ID)&&!m.blankGlobal(s.ID)&&!region.globalSlot(s.ID)&&!region.blankGlobal(s.ID){has=true;break}}
    if !has{return nil,true}
    if len(p.Packages)!=2||p.Entry==0||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.familyBindings==nil||q.familyBindings.Graph==nil||p.checkSourceSnapshot()!=nil{return nil,false}
    if region.globalScope(){if !typedIRRegionStartupNoWorkersWithRegion(p,region){return nil,false}}else if !typedIRSharedChannelStartupNoWorkers(p){return nil,false}
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Decl==nil||entry.Body==nil||entry.Package!=1{return nil,false}
    owner:=p.SourcePackage(1)
    if owner==nil||owner.Info==nil||owner.Type==nil||!owner.Type.Complete()||len(owner.Type.Imports())!=0{return nil,false}
    parents,ok:=typedIRFrozenArraySourceParents(p,1,nil);if !ok{return nil,false}
    fr:=&typedIRFrozenArrayPlan{program:p,workers:map[*IRFunction]map[IRSymbolID]bool{},spawns:map[typedIRFrozenArraySpawnKey]typedIRFrozenArraySpawn{}}
    g:=&typedIRWorkerGlobals{fr,map[IRSymbolID]bool{}}
    origins:=map[IRSymbolID]*types.Var{}
    sizes:=map[IRSymbolID]int64{}
    for _,s:=range p.Symbols[1:]{
        if s.Kind!=IRSymbolVar||!s.Global&&!s.External||m.ordinaryGlobal(s.ID)||calls.ordinaryGlobal(s.ID)||calls.blankGlobal(s.ID)||m.blankGlobal(s.ID)||region.globalSlot(s.ID)||region.blankGlobal(s.ID){continue}
        if s.External||s.Package!=1||s.Type==0||int(s.Type)>=len(p.Types){return nil,false}
        obj,yes:=s.Object.(*types.Var)
        if !yes||obj.Pkg()!=owner.Type||obj.Parent()!=owner.Type.Scope()||owner.Type.Scope().Lookup(obj.Name())!=obj||!types.Identical(obj.Type(),p.Types[s.Type].Go){return nil,false}
        size,_,yes:=typedIRWorkerPlainGlobal(p,obj.Type());if !yes{return nil,false}
        count:=0;for _,id:=range p.Packages[1].Globals{if id==s.ID{count++}};if count!=1{return nil,false}
        g.roots[s.ID]=true;origins[s.ID]=obj;sizes[s.ID]=size
    }
    workerSpans:=map[IRSpan]*IRFunction{}
    for _,f:=range p.Functions {
        if calls.owns(f)||region.owns(f){continue}
        if f==nil||f.Body==nil&&!f.InitOwner||f.Receiver!=0||f.ManualAdapter!=0||f.RangeDeferOwner!=0||f.Package!=1{return nil,false}
        for _,b:=range f.Blocks {for at,i:=range b.Instrs{
            switch i.Op{
            case IRGo,IRGoClosure:
                if f!=entry{return nil,false}
                w:=p.Function(i.Symbol);if w==nil||w==entry||w.Body==nil||w.InitOwner{return nil,false}
                if i.Op==IRGo {
                    if verifyTypedIRGoInstruction(p,f,i)!=nil||w.Decl==nil||w.Closure!=0{return nil,false}
                }else if verifyTypedIRGoClosureBinding(q.stock.bindings,f,i,true)!=nil||w.Closure==0{return nil,false}
                if len(fr.workers[w])!=0{return nil,false}
                if fr.workers[w]==nil{fr.workers[w]=map[IRSymbolID]bool{}}
                k:=typedIRFrozenArraySpawnKey{f,b.ID,at}
                if _,dup:=fr.spawns[k];dup{return nil,false}
                copied:=i;copied.Inputs=slices.Clone(i.Inputs);fr.spawns[k]=typedIRFrozenArraySpawn{instruction:copied}
                if prior:=workerSpans[i.Span];prior!=nil{return nil,false};workerSpans[i.Span]=w
            case IRMethodRef:
                if region.immediateMethodTarget(f,b.ID,at,i)!=nil{continue}
                return nil,false
            case IRCallInterface:
                if region.dynamicCall(f,b.ID,at,i){continue}
                return nil,false
            case IRMakeClosure:
                if region.immediateClosureTarget(f,b.ID,at,i)!=nil{continue}
                return nil,false
            case IRGoMethod,IRGoIndirect,IRDefer,IRFuncRef:
                return nil,false
            case IRCall:
                if calls.call(f,b.ID,at,i)||region.at(f,b.ID,at,i)&&region.owns(p.Function(i.Symbol))||region.immediateMethodTarget(f,b.ID,at,i)!=nil||region.immediateClosureTarget(f,b.ID,at,i)!=nil{continue}
                // No transitive worker/global/callable effects. Stock scalar
                // conversions are already lowered to IRConvert.
                if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin{return nil,false}
            }
        }}
    }
    if len(fr.spawns)==0{return nil,false}
    for _,f:=range p.Functions {if f!=entry&&!f.InitOwner&&!fr.worker(f)&&!calls.owns(f)&&!region.owns(f){return nil,false}}
    byBody:=map[*ast.BlockStmt][]*IRFunction{}
    for _,f:=range p.Functions{
        if f==nil{return nil,false}
        if f.InitOwner{continue}
        if f.Body==nil{return nil,false}
        byBody[f.Body]=append(byBody[f.Body],f)
    }
    // Multiple physical generic instances may share one lexical Go
    // body only when every one is independently ordinary. Evaluated
    // frozen-root references in such a body remain outside this proof.
    // A checker-folded reference must be proved in every physical
    // instance; the complete physical root census visits every one.
    for _,frames:=range byBody{if len(frames)>1{for _,f:=range frames{if !region.owns(f){return nil,false}}}}
    // A mixed ordinary startup is allowed to consume plain worker snapshot
    // roots by value only at an exact original checked InitOrder RHS. It is
    // not a grant to any ordinary helper, arbitrary init effect or alias.
    initExpr:=map[ast.Node]bool{}
    var mixedInit *IRFunction
    if calls!=nil&&len(calls.mixedStartup)>0{
        pkg:=&p.Packages[1];mixedInit=p.Function(pkg.InitFunction)
        if len(pkg.InitOrder)!=len(owner.Info.InitOrder){return nil,false}
        if pkg.InitFunction!=0{
            if mixedInit==nil||!mixedInit.InitOwner||!calls.owns(mixedInit){return nil,false}
        }else if len(pkg.InitOrder)!=0{return nil,false}
        for j,row:=range pkg.InitOrder{
            if row==nil||row!=owner.Info.InitOrder[j]||row.Rhs==nil||initExpr[row.Rhs]{return nil,false}
            initExpr[row.Rhs]=true
        }
    }
    // A certified ordinary global-header initializer can sample a plain
    // frozen root by value. Rejoin the exact Go checked InitOrder RHS and
    // actual synthetic owner. All ordinary stores still require their
    // separately proved header-flow plan, not a shared global interface.
    var headerInit *IRFunction
    headerRHS:=map[ast.Node]bool{}
    if m!=nil&&m.headers!=nil&&m.headers.global!=nil{
        h:=m.headers.global;pkg:=&p.Packages[1]
        headerInit=p.Function(pkg.InitFunction)
        if h.p!=p||h.init!=headerInit||len(pkg.InitOrder)!=len(owner.Info.InitOrder){return nil,false}
        for j,row:=range pkg.InitOrder{
            if row==nil||row!=owner.Info.InitOrder[j]||row.Rhs==nil{return nil,false}
            if h.initRHS[row.Rhs]{
                if headerInit==nil||!headerInit.InitOwner||headerRHS[row.Rhs]{return nil,false}
                headerRHS[row.Rhs]=true
            }
        }
    }
    // A mixed representation region can sample only the exact shared
    // by-value root consumed in an original checked startup RHS; the
    // physical root/store census and all per-launch write fences below
    // still apply unchanged.
    var regionInit *IRFunction
    var regionRHS map[ast.Node]bool
    if region.globalScope(){
        if region.p!=p||region.census.init!=p.Function(p.Packages[1].InitFunction){return nil,false}
        regionInit=region.census.init;regionRHS=region.census.initRHS
    }
    for id,obj:=range origins{
        sy:=p.Symbols[id]
        // Every variable reference in checked Go must reappear as exactly one
        // physical whole-root load/store in the same lexical frame. No
        // escape or derived place is admitted, even from the parent.
        type useKey struct{f *IRFunction;span IRSpan}
        type useMode struct{write bool}
        uses:=map[useKey]useMode{}
        initial:=0
        for _,fid:=range p.Packages[1].Files {for _,decl:=range p.Files[fid].AST.Decls{
            gd,yes:=decl.(*ast.GenDecl);if !yes||gd.Tok!=token.VAR{continue}
            for _,spec:=range gd.Specs{vs,yes:=spec.(*ast.ValueSpec);if !yes{continue};for _,name:=range vs.Names{
                if owner.Info.Defs[name]!=obj{continue}
                if len(vs.Names)!=1||len(vs.Values)>1{return nil,false};initial++
                if len(vs.Values)==1{
                    init:=ast.Unparen(vs.Values[0]);tv:=owner.Info.Types[init]
                    if tv.Value==nil{
                        lit,ok:=init.(*ast.CompositeLit);if !ok{return nil,false};a,ok:=obj.Type().Underlying().(*types.Array)
                        if !ok||len(lit.Elts)>int(a.Len())||!types.Identical(tv.Type,obj.Type()){return nil,false}
                        for _,item:=range lit.Elts{if owner.Info.Types[item].Value==nil{return nil,false}}
                    }
                }
            }}
        }}
        if initial!=1{return nil,false}
        lexicalUses:
        for use,actual:=range owner.Info.Uses{
            if actual!=obj{continue}
            if typedIRGlobalDeclarationOnlyUse(p,q.familyBindings,owner,id,use,parents){continue}
            // Only uses that are independently tied to an emitted lexical owner.
            var f *IRFunction
            var lexicalOwner ast.Node
            for n:=ast.Node(use);n!=nil;n=parents[n]{
                if body,yes:=n.(*ast.BlockStmt);yes&&len(byBody[body])!=0{
                    frames:=byBody[body]
                    if len(frames)>1{
                        for _,frame:=range frames{if !region.owns(frame)||!typedIRFoldedGlobalUse(p,q.familyBindings,owner,frame,id,use,parents){return nil,false}}
                        continue lexicalUses
                    }
                    f=frames[0];break
                }
                if mixedInit!=nil&&initExpr[n]{f=mixedInit;break}
                if headerInit!=nil&&headerRHS[n]{f=headerInit;break}
                if regionInit!=nil&&regionRHS[n]{f=regionInit;break}
                switch n.(type){case *ast.FuncDecl,*ast.FuncLit:lexicalOwner=n;goto ownerFound}
            }
        ownerFound:
            if f==nil{if typedIRGlobalUnemittedLexicalOwner(p,q.familyBindings,owner,parents,lexicalOwner){continue};return nil,false}
            if typedIRFoldedGlobalUse(p,q.familyBindings,owner,f,id,use,parents){continue}
            if f.InitOwner&&!(f==mixedInit&&calls.startupShared(id)||f==headerInit&&headerInit!=nil||f==regionInit&&region.startupShared(id)){return nil,false}
            var n ast.Node=use
            for{par,yes:=parents[n].(*ast.ParenExpr);if !yes||par.X!=n{break};n=par}
            write:=false
            switch outer:=parents[n].(type){
            case *ast.AssignStmt:
                for _,lhs:=range outer.Lhs{if lhs==n{if f!=entry||outer.Tok!=token.ASSIGN||len(outer.Lhs)!=1||len(outer.Rhs)!=1{return nil,false};write=true}}
            case *ast.IncDecStmt,*ast.SelectorExpr,*ast.IndexExpr,*ast.SliceExpr:return nil,false
            case *ast.UnaryExpr:if outer.Op==token.AND{return nil,false}
            }
            span:=p.SpanNode(use);k:=useKey{f,span};if _,dup:=uses[k];dup||span.File==0{return nil,false}
            uses[k]=useMode{write};if fr.worker(f){fr.workers[f][id]=true}
        }
        var stores []typedIRFrozenArrayStore
        seen:=map[useKey]int{}
        for _,f:=range p.Functions{
            roots:=map[IRPlaceID]useKey{}
            initRoots:=map[IRPlaceID]bool{}
            for _,pl:=range f.Places[1:]{
                if _,derived:=roots[pl.Parent];derived||initRoots[pl.Parent]{return nil,false}
                if pl.Symbol!=id{continue}
                if pl.Kind!=IRPlaceSymbol||pl.Type!=sy.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return nil,false}
                k:=useKey{f,pl.Span}
                if f.InitOwner{
                    if _,isRead:=uses[k];!isRead{initRoots[pl.ID]=true;continue}
                    if !(f==mixedInit&&calls.startupShared(id)||f==headerInit&&headerInit!=nil||f==regionInit&&region.startupShared(id)){return nil,false}
                }
                if _,found:=uses[k];!found{return nil,false};roots[pl.ID]=k
            }
            for _,b:=range f.Blocks {for at,i:=range b.Instrs{
                if i.Symbol==id{return nil,false}
                for _,pid:=range i.Places{
                    if initRoots[pid]{if i.Op!=IRStore||len(i.Places)!=1||len(i.Inputs)!=1{return nil,false};continue}
                    k,found:=roots[pid];if !found{continue}
                    if len(i.Places)!=1{return nil,false}
                    u:=uses[k]
                    if u.write{
                        if f!=entry||i.Op!=IRStore||len(i.Inputs)!=1||len(i.Results)!=0{return nil,false}
                        stores=append(stores,typedIRFrozenArrayStore{b.ID,at})
                    }else if i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Results)!=1{return nil,false}
                    seen[k]++
                }
            }}
        }
        for k:=range uses{if seen[k]!=1{return nil,false}}
        for k,row:=range fr.spawns{
            w:=p.Function(row.instruction.Symbol);if !fr.root(w,id){continue}
            if !typedIRFrozenArrayNoLaterStore(entry,k,stores,nil){return nil,false}
            row.roots=append(row.roots,id);fr.spawns[k]=row
        }
    }
    // The same generic source path also represents a parent-only numeric
    // variable when no executing worker reads it.
    for k,row:=range fr.spawns{
        sort.Slice(row.roots,func(a,b int)bool{return row.roots[a]<row.roots[b]})
        left:=int64(16384)
        for _,id:=range row.roots{left-=sizes[id];if left<0{return nil,false}}
        fr.spawns[k]=row
    }
    return g,true
}
