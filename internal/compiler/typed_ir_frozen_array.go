package compiler

import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "slices"
 "sort"
)

type typedIRFrozenArraySpawnKey struct{owner *IRFunction;block IRBlockID;at int}
type typedIRFrozenArraySpawn struct{instruction IRInstr;roots []IRSymbolID}
type typedIRFrozenArrayPlan struct{
 program *IRProgram
 workers map[*IRFunction]map[IRSymbolID]bool
 spawns map[typedIRFrozenArraySpawnKey]typedIRFrozenArraySpawn
}
type typedIRFrozenArraySourceUse struct{index,operand IRSpan;write bool;constantIndex int64}
type typedIRFrozenArrayStore struct{block IRBlockID;at int}

// A focused source test can retain the first closed-proof refusal
// without giving the ordinary worker emitter a wider fallback authority.
type typedIRFrozenArrayAudit struct{reason string}
func(a *typedIRFrozenArrayAudit) failed(reason string)bool{
 if a!=nil&&a.reason==""{a.reason=reason}
 return false
}
func(a *typedIRFrozenArrayAudit) reject(reason string)*typedIRFrozenArrayPlan{
 a.failed(reason);return nil
}

func(p *typedIRFrozenArrayPlan) worker(f *IRFunction)bool{return p!=nil&&p.workers[f]!=nil}
func(p *typedIRFrozenArrayPlan) root(f *IRFunction,id IRSymbolID)bool{return p!=nil&&p.workers[f][id]}
func(p *typedIRFrozenArrayPlan) snapshot(e irRustEmitter,i IRInstr)([]IRSymbolID,error){
 if p==nil{return nil,nil}
 if p.program!=e.p{return nil,fmt.Errorf("different frozen array snapshot program")}
 key:=typedIRFrozenArraySpawnKey{e.fn,e.block,e.instructionIndex}
 row,ok:=p.spawns[key]
 if !ok||!reflect.DeepEqual(row.instruction,i){return nil,fmt.Errorf("different checked frozen array spawn")}
 return row.roots,nil
}

func typedIRFrozenArrayType(p *IRProgram,t types.Type)(*types.Array,bool){
 if p.GoSizes==nil||t==nil{return nil,false}
 a,ok:=types.Unalias(t).(*types.Array)
 if !ok||a.Len()<=0{return nil,false}
 b,ok:=types.Unalias(a.Elem()).Underlying().(*types.Basic)
 if !ok||b.Kind()==types.Uintptr||b.Kind()==types.UnsafePointer||b.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex)==0{return nil,false}
 if n,ok:=types.Unalias(a.Elem()).(*types.Named);ok&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return nil,false}
 size:=p.GoSizes.Sizeof(a)
 return a,size>0&&size<=16384
}

func typedIRFrozenArraySourceOwner(parents map[ast.Node]ast.Node,n ast.Node)*ast.FuncDecl{
 for n!=nil{
   switch v:=n.(type){case *ast.FuncLit:return nil;case *ast.FuncDecl:return v}
   n=parents[n]
 }
 return nil
}

func typedIRFrozenArraySourceParents(p *IRProgram,owner IRPackageID,audit *typedIRFrozenArrayAudit)(map[ast.Node]ast.Node,bool){
 if owner==0||int(owner)>=len(p.Packages){return nil,audit.failed("source package identity")}
 pkg:=p.Packages[owner];source:=pkg.Source
 if source==nil||source.Type==nil||source.Info==nil||len(pkg.Files)!=len(source.Files){return nil,audit.failed(fmt.Sprintf("source package file roster: selected=%d source=%d",len(pkg.Files),func()int{if source==nil{return -1};return len(source.Files)}()))}
 parents:=map[ast.Node]ast.Node{}
 for _,fid:=range pkg.Files{
   if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST==nil||p.Files[fid].Package!=owner{return nil,audit.failed("physical source file identity")}
   file:=p.Files[fid].AST
   found:=0;for _,actual:=range source.Files{if file==actual{found++}}
   if found!=1{return nil,audit.failed("source AST exactly once")}
   for child,parent:=range parentNodes(file){if _,dup:=parents[child];dup{return nil,audit.failed("duplicate source AST parent")};parents[child]=parent}
 }
 return parents,true
}

func typedIRFrozenArrayZeroDeclaration(p *IRProgram,s IRSymbol,obj *types.Var,audit *typedIRFrozenArrayAudit)bool{
 pkg:=p.Packages[s.Package];source:=pkg.Source
 if obj.Pkg()!=source.Type||obj.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(obj.Name())!=obj{return audit.failed("array package scope identity")}
 globals:=0;for _,id:=range pkg.Globals{if id==s.ID{globals++}}
 if globals!=1||len(pkg.InitOrder)!=len(source.Info.InitOrder){return audit.failed("array global or initializer roster")}
 for j,row:=range pkg.InitOrder{
   if row==nil||row!=source.Info.InitOrder[j]{return audit.failed("array checked initializer identity")}
   for _,lhs:=range row.Lhs{if lhs==obj{return audit.failed("array is not zero declared")}}
 }
 seen:=0
 for _,fid:=range pkg.Files{
   file:=p.Files[fid].AST
   for _,decl:=range file.Decls{
     g,ok:=decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
     for _,spec:=range g.Specs{
       v,ok:=spec.(*ast.ValueSpec);if !ok{continue}
       for _,name:=range v.Names{
         if source.Info.Defs[name]!=obj{continue}
         seen++
         if len(v.Names)!=1||len(v.Values)!=0||v.Type==nil{return audit.failed("array source declaration shape")}
         tv,ok:=source.Info.Types[v.Type];if !ok||!tv.IsType()||!types.Identical(tv.Type,obj.Type()){return audit.failed("array source declaration checked type")}
       }
     }
   }
 }
 if seen!=1{return audit.failed("array declaration not exactly once")};return true
}

// Complete checked source use census for one fixed scalar array. No
// address/slice/root copy/escape is allowed. Worker accesses are exact
// constant in-bounds index reads; only the entry may store an element.
func typedIRFrozenArraySourceUses(p *IRProgram,plan *typedIRFrozenArrayPlan,entry *IRFunction,s IRSymbol,a *types.Array,parents map[ast.Node]ast.Node,audit *typedIRFrozenArrayAudit)(map[*IRFunction]map[IRSpan]typedIRFrozenArraySourceUse,bool){
 obj,ok:=s.Object.(*types.Var);if !ok||!typedIRFrozenArrayZeroDeclaration(p,s,obj,audit){return nil,audit.failed("array zero declaration")}
 source:=p.SourcePackage(s.Package)
 result:=map[*IRFunction]map[IRSpan]typedIRFrozenArraySourceUse{}
 byDecl:=map[*ast.FuncDecl]*IRFunction{entry.Decl:entry}
 for f:=range plan.workers{if byDecl[f.Decl]!=nil{return nil,audit.failed("duplicate source frame identity")};byDecl[f.Decl]=f}
 for _,pkg:=range p.Packages[1:]{
   if pkg.Source==nil||pkg.Source.Info==nil{return nil,audit.failed("incomplete source use owner")}
   for use,actual:=range pkg.Source.Info.Uses{
     if actual!=obj{continue}
     if pkg.Source!=source{return nil,audit.failed("array use in different package")}
     owner:=byDecl[typedIRFrozenArraySourceOwner(parents,use)]
     if owner==nil{return nil,audit.failed("array use outside entry/direct worker")}
     parent:=parents[use]
     if call,ok:=parent.(*ast.CallExpr);ok&&len(call.Args)==1&&call.Args[0]==use&&owner==entry{
       id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
       tv,known:=source.Info.Types[call]
       if !ok||(source.Info.Uses[id]!=types.Universe.Lookup("len")&&source.Info.Uses[id]!=types.Universe.Lookup("cap"))||!known||tv.Value==nil||tv.Value.Kind()!=constant.Int{return nil,audit.failed("nonconstant or unchecked len/cap")}
       continue
     }
     index,ok:=parent.(*ast.IndexExpr)
     if !ok||index.X!=use{return nil,audit.failed("array use is not direct index")}
     var constantIndex int64
     if owner!=entry{
       if !plan.root(owner,s.ID){return nil,audit.failed("worker array root not proved")}
       tv,known:=source.Info.Types[index.Index]
       if !known||tv.Value==nil||tv.Value.Kind()!=constant.Int{return nil,audit.failed("worker source index not constant")}
       n,exact:=constant.Int64Val(tv.Value);if !exact||n<0||n>=a.Len(){return nil,audit.failed("worker source index out of bounds")};constantIndex=n
     }
     var node ast.Node=index
     for {par,ok:=parents[node].(*ast.ParenExpr);if !ok||par.X!=node{break};node=par}
     write:=false
     switch parent:=parents[node].(type){
     case *ast.UnaryExpr:if parent.Op==token.AND{return nil,audit.failed("array index address escaped")}
     case *ast.AssignStmt:
       for _,lhs:=range parent.Lhs{
         if lhs!=node{continue}
         if owner!=entry||parent.Tok!=token.ASSIGN||len(parent.Lhs)!=1||len(parent.Rhs)!=1{return nil,audit.failed("array store outside simple entry assignment")}
         write=true
       }
     case *ast.IncDecStmt:if parent.X==node{return nil,audit.failed("array index increment/decrement")}
     case *ast.RangeStmt:
       if parent.Key==node||parent.Value==node{return nil,audit.failed("array index used as range assignment")}
     }
     if result[owner]==nil{result[owner]=map[IRSpan]typedIRFrozenArraySourceUse{}}
     span,idx:=p.SpanNode(use),p.SpanNode(index)
     if span.File==0||idx.File!=span.File{return nil,audit.failed("array source span invalid")}
     if _,dup:=result[owner][span];dup{return nil,audit.failed("duplicate source array index span")}
     result[owner][span]=typedIRFrozenArraySourceUse{idx,p.SpanNode(index.Index),write,constantIndex}
   }
 }
 return result,true
}

func typedIRFrozenArrayIRUses(p *IRProgram,plan *typedIRFrozenArrayPlan,entry *IRFunction,s IRSymbol,a *types.Array,source map[*IRFunction]map[IRSpan]typedIRFrozenArraySourceUse,audit *typedIRFrozenArrayAudit)([]typedIRFrozenArrayStore,bool){
 var stores []typedIRFrozenArrayStore
 for _,f:=range p.Functions{
   if f==nil||len(f.Blocks)<2||len(f.Places)==0||len(f.Values)==0{return nil,audit.failed("incomplete actual function frame")}
   roots,projections:=map[IRPlaceID]typedIRFrozenArraySourceUse{},map[IRPlaceID]typedIRFrozenArraySourceUse{}
   found:=map[IRSpan]int{}
   childCount,uses:=map[IRPlaceID]int{},map[IRPlaceID]int{}
   for j,place:=range f.Places[1:]{
     if place.ID!=IRPlaceID(j+1){return nil,audit.failed("actual place identity")}
     if place.Symbol==s.ID{
       row,known:=source[f][place.Span]
       if !known||place.Kind!=IRPlaceSymbol||place.Type!=s.Type||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return nil,audit.failed(fmt.Sprintf("actual array root place/source identity: function=%d place=%d span=%v known=%t type=%d expected=%d",f.Symbol,place.ID,place.Span,known,place.Type,s.Type))}
       roots[place.ID]=row;found[place.Span]++
     }
     if row,ok:=roots[place.Parent];ok{
       if place.Kind!=IRPlaceIndex||place.Symbol!=0||place.Base!=0||place.Index==0||int(place.Index)>=len(f.Values)||place.Span!=row.index||
         place.Type==0||int(place.Type)>=len(p.Types)||!types.Identical(p.Types[place.Type].Go,a.Elem())||len(place.Field)!=0{return nil,audit.failed(fmt.Sprintf("actual array index projection identity: function=%d place=%d span=%v expected=%v parent=%d base=%d index=%d type=%d",f.Symbol,place.ID,place.Span,row.index,place.Parent,place.Base,place.Index,place.Type))}
       projections[place.ID]=row;childCount[place.Parent]++
     }else if _,ok:=projections[place.Parent];ok{return nil,audit.failed("nested array projection")}
   }
   for span:=range source[f]{if found[span]!=1{return nil,audit.failed(fmt.Sprintf("source array root not exactly one actual place: function=%d span=%v count=%d",f.Symbol,span,found[span]))}}
   for id:=range roots{if childCount[id]!=1{return nil,audit.failed("array root not exactly one projected child")}}
   for k,block:=range f.Blocks[1:]{
     if block.ID!=IRBlockID(k+1){return nil,audit.failed("actual CFG block identity")}
     for at,i:=range block.Instrs{
       if i.Symbol==s.ID{return nil,audit.failed("direct array symbol operation")}
       for _,id:=range i.Places{
         if _,ok:=roots[id];ok{return nil,audit.failed("direct whole-array operation")}
         row,known:=projections[id];if !known{continue}
         uses[id]++
         if len(i.Places)!=1{return nil,audit.failed("multi-place array operation")}
         switch i.Op{
         case IRLoad:
           if row.write||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||f.Values[i.Results[0]].Type!=f.Places[id].Type{return nil,audit.failed("array projected load shape/type")}
           if f!=entry{
             // Join the actual sampled index to one exact constant producer.
             v:=f.Places[id].Index;defs:=0
             for _,before:=range f.Blocks{for _,op:=range before.Instrs{for _,r:=range op.Results{
               if r!=v{continue};defs++
               if op.Op!=IRConst||op.Constant==nil||op.Constant.Kind()!=constant.Int||op.Span!=row.operand{return nil,audit.failed(fmt.Sprintf("worker actual index constant producer/source span: actual=%v expected=%v op=%d",op.Span,row.operand,op.Op))}
               n,exact:=constant.Int64Val(op.Constant);if !exact||n!=row.constantIndex||n<0||n>=a.Len(){return nil,audit.failed("worker actual index constant value")}
             }}}
             if defs!=1{return nil,audit.failed("worker actual index producer multiplicity")}
           }
         case IRStore:
           if !row.write||f!=entry||len(i.Inputs)!=1||len(i.Results)!=0||i.Inputs[0]==0||int(i.Inputs[0])>=len(f.Values)||f.Values[i.Inputs[0]].Type!=f.Places[id].Type{return nil,audit.failed("array projected store shape/type")}
           stores=append(stores,typedIRFrozenArrayStore{block.ID,at})
         default:return nil,audit.failed("unproved array projected operation")
         }
       }
     }
   }
   for id:=range projections{if uses[id]!=1{return nil,audit.failed("array projected place not exactly one actual use")}}
 }
 return stores,true
}

func typedIRFrozenArrayNoLaterStore(entry *IRFunction,spawn typedIRFrozenArraySpawnKey,stores []typedIRFrozenArrayStore,audit *typedIRFrozenArrayAudit)bool{
 if spawn.owner!=entry||spawn.block==0||int(spawn.block)>=len(entry.Blocks){return audit.failed("spawn CFG owner/block identity")}
 for _,store:=range stores{if store.block==spawn.block&&store.at>=spawn.at{return audit.failed("postspawn same-block array store")}}
 seen:=map[IRBlockID]bool{}
 queue:=slices.Clone(entry.Blocks[spawn.block].Term.Targets)
 for len(queue)!=0{
   id:=queue[0];queue=queue[1:]
   if id==0||int(id)>=len(entry.Blocks){return audit.failed("invalid actual CFG successor")}
   if seen[id]{continue};seen[id]=true
   queue=append(queue,entry.Blocks[id].Term.Targets...)
 }
 for _,store:=range stores{if seen[store.block]{return audit.failed("reachable postspawn array store")}}
 return true
}

func prepareTypedIRFrozenArrays(p *IRProgram,q *typedIRInterfacePlanner,shared *typedIRSharedPointerPlan)*typedIRFrozenArrayPlan{
 return prepareTypedIRFrozenArraysAudited(p,q,shared,nil)
}
func prepareTypedIRFrozenArraysAudited(p *IRProgram,q *typedIRInterfacePlanner,shared *typedIRSharedPointerPlan,audit *typedIRFrozenArrayAudit)*typedIRFrozenArrayPlan{
 if p==nil||q==nil||q.program!=p{return audit.reject("missing actual checked planner")}
 if q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending{return audit.reject("unbound actual stock or inventory")}
 if q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||q.familyBindings.Graph.expanded!=len(q.familyBindings.Graph.instances){return audit.reject("unexpanded actual instance graph")}
 if shared!=nil||p.Entry==0{return audit.reject("shared or missing ordinary entry")}
 // Do not inspect the full source graph for ordinary programs with no
 // actual worker reference to a fixed scalar array.
 trigger:=false
 for _,f:=range p.Functions{if f!=nil{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
   if i.Op!=IRGo{continue};worker:=p.Function(i.Symbol);if worker==nil{continue}
   for _,pl:=range worker.Places{
     if pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){continue};sy:=p.Symbols[pl.Symbol]
     if !sy.Global||sy.External||sy.Type==0||int(sy.Type)>=len(p.Types){continue}
     if _,ok:=typedIRFrozenArrayType(p,p.Types[sy.Type].Go);ok{trigger=true}
   }
 }}}}
 if !trigger{return audit.reject("no actual frozen scalar array worker candidate")}
 if err:=p.checkSourceSnapshot();err!=nil{return audit.reject("checked source snapshot: "+err.Error())}
 if !typedIRChannelOrdinaryOwnership(p)||!typedIRConcurrentSelectScope(p){return audit.reject("ordinary complete source ownership")}
 if !typedIRSharedChannelStartupNoWorkers(p){return audit.reject("unproved startup worker exclusion")}
 if len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil{return audit.reject("not ordinary command")}
 entry:=p.Function(p.Entry)
 if entry==nil||entry.Decl==nil||entry.Body==nil||entry.Closure!=0||entry.Receiver!=0||entry.InitOwner{return audit.reject("entry frame identity")}
 plan:=&typedIRFrozenArrayPlan{program:p,workers:map[*IRFunction]map[IRSymbolID]bool{},spawns:map[typedIRFrozenArraySpawnKey]typedIRFrozenArraySpawn{}}
 allRoots:=map[IRSymbolID]bool{}
 for _,f:=range p.Functions{
   if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||f.ManualAdapter!=0||f.localResource!=nil||f.Closure!=0||f.Receiver!=0||
      len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Blocks)<2||f.RangeDeferOwner!=0{return audit.reject("incomplete or nonordinary actual frame")}
   for _,block:=range f.Blocks[1:]{
     switch block.Term.Kind{case IRJump,IRBranch,IRReturn,IRUnreachable:default:return audit.reject("unsupported actual CFG terminator")}
     for at,i:=range block.Instrs{
       switch i.Op{
       case IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer,IRMakeClosure,IRMethodRef,IRFuncRef:return audit.reject("unsupported actual spawn/callable/defer operation")
       case IRGo:
         if f!=entry||verifyTypedIRGoInstruction(p,f,i)!=nil{return audit.reject("direct entry Go descriptor")}
         worker:=p.Function(i.Symbol)
         if worker==nil||worker.Decl==nil||worker.Decl.Type==nil||worker.Decl.Type.TypeParams!=nil&&worker.Decl.Type.TypeParams.NumFields()!=0||worker.Body==nil||worker.InitOwner||worker==entry{return audit.reject("direct worker declaration")}
         inst:=q.familyBindings.Graph.Instance(i.Instance)
         if inst==nil||inst.External||inst.Decl!=worker.Decl||inst.Origin!=p.Symbols[i.Symbol].Object||len(inst.Args)!=0||inst.Package!=p.SourcePackage(worker.Package){return audit.reject("direct worker graph instance")}
         if _,known:=plan.workers[worker];!known{
           roots:=map[IRSymbolID]bool{}
           // Bound all compiler-added inline snapshots captured by one
           // worker together, not just each individual array.
           remaining:=int64(16384)
           for _,pl:=range worker.Places[1:]{
             if pl.Symbol==0{continue}
             if int(pl.Symbol)>=len(p.Symbols){return audit.reject("worker place symbol identity")}
             sy:=p.Symbols[pl.Symbol]
             if sy.Kind!=IRSymbolVar||!sy.Global&&!sy.External{continue}
             if sy.External||sy.Type==0||int(sy.Type)>=len(p.Types)||sy.Package!=entry.Package{return audit.reject("worker nonlocal or external source global")}
             array,ok:=typedIRFrozenArrayType(p,p.Types[sy.Type].Go);if !ok{return audit.reject("worker global not fixed scalar array")}
             if !roots[sy.ID]{
               size:=p.GoSizes.Sizeof(array)
               if size<=0||size>remaining{return audit.reject("worker frozen array capture budget")}
               remaining-=size
             }
             roots[sy.ID]=true;allRoots[sy.ID]=true
           }
           plan.workers[worker]=roots
         }
         roots:=make([]IRSymbolID,0,len(plan.workers[worker]))
         for id:=range plan.workers[worker]{roots=append(roots,id)}
         sort.Slice(roots,func(a,b int)bool{return roots[a]<roots[b]})
         key:=typedIRFrozenArraySpawnKey{f,block.ID,at}
         if _,dup:=plan.spawns[key];dup{return audit.reject("duplicate spawn site")}
         copied:=i;copied.Inputs=slices.Clone(i.Inputs)
         plan.spawns[key]=typedIRFrozenArraySpawn{copied,roots}
       }
     }
   }
 }
 if len(allRoots)==0{return audit.reject("no actual frozen roots")}
 // No worker has an ordinary callable identity, receiver, nested spawn
 // or transitive helper that could observe a different TLS binding.
 for _,f:=range p.Functions{
   for _,block:=range f.Blocks[1:]{
     for _,i:=range block.Instrs{
       if i.Symbol!=0{
         if int(i.Symbol)>=len(p.Symbols){return audit.reject("actual invocation symbol identity")}
         target:=p.Function(i.Symbol)
         if plan.worker(target)&&i.Op!=IRGo{return audit.reject("alternate worker invocation")}
       }
       if i.Op==IRCall{
         // The later-store CFG proof is intraprocedural. Exclude every
         // alternate invocation of the entry (including transitive
         // helper routes) and all unknown callable routes. A recursive
         // entry could otherwise write through an earlier CFG branch
         // while its original worker waits for a synchronization signal.
         if i.Callee!=0||i.Symbol==0||i.Symbol==p.Entry||i.Closure!=0||i.Receiver!=IRReceiverNone{return audit.reject("unknown callable route or alternate entry invocation")}
         sym:=p.Symbols[i.Symbol]
         if sym.Kind==IRSymbolBuiltin{
           if sym.Object!=types.Universe.Lookup(sym.Name){return audit.reject("noncanonical builtin")}
         }else{
           if plan.worker(f)||sym.Kind!=IRSymbolFunc||sym.External{return audit.reject("unproved direct helper or worker call")}
           target:=p.Function(i.Symbol)
           inst:=q.familyBindings.Graph.Instance(i.Instance)
           if target==nil||target.Instance!=i.Instance||inst==nil||inst.External||
             !typedIRDiagnosticDirectCallSource(q.familyBindings,f,i,inst){return audit.reject("direct helper source or graph identity")}
         }
       }
     }
   }
 }
 for _,pkg:=range p.Packages[1:]{
   if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil||!pkg.Source.Type.Complete()||len(pkg.Source.Type.Imports())!=0{return audit.reject("incomplete or imported source package")}
 }
 parents,ok:=typedIRFrozenArraySourceParents(p,entry.Package,audit);if !ok{return audit.reject("source parent index")}
 pkg:=p.SourcePackage(entry.Package)
 entryObject,ok:=p.Symbols[entry.Symbol].Object.(*types.Func)
 if !ok||pkg.Info.Defs[entry.Decl.Name]!=entryObject{return audit.reject("entry checked source identity")}
 // Independent complete checked source-use census: the entry function
 // has no ordinary callable observation, even in a dormant source body.
 // This deliberately also refuses pre-spawn recursion in this profile.
 for _,owner:=range p.Packages[1:]{
   for _,actual:=range owner.Source.Info.Uses{if actual==entryObject{return audit.reject("alternate entry source reference")}}
 }
 for worker:=range plan.workers{
   if worker.Package!=entry.Package{return audit.reject("worker source package")}
   obj,ok:=p.Symbols[worker.Symbol].Object.(*types.Func)
   if !ok||pkg.Info.Defs[worker.Decl.Name]!=obj{return audit.reject("worker checked declaration identity")}
   seen:=map[IRSpan]bool{}
   for _,owner:=range p.Packages[1:]{
     for use,actual:=range owner.Source.Info.Uses{
       if actual!=obj{continue}
       if owner.Source!=pkg||typedIRFrozenArraySourceOwner(parents,use)!=entry.Decl{return audit.reject("worker source reference outside entry")}
       call,ok:=parents[use].(*ast.CallExpr)
       if !ok||call.Fun!=use||call.Ellipsis.IsValid(){return audit.reject("worker checked direct call expression")}
       goStmt,ok:=parents[call].(*ast.GoStmt)
       if !ok||goStmt.Call!=call{return audit.reject("worker call is not actual GoStmt")}
       span:=p.SpanNode(call);matches:=0
       for _,row:=range plan.spawns{
         if row.instruction.Symbol==worker.Symbol&&row.instruction.Span==span{matches++}
       }
       if matches!=1||seen[span]{return audit.reject(fmt.Sprintf("worker exact source/IR spawn span: actual source=%v candidates=%d repeated=%t",span,matches,seen[span]))};seen[span]=true
     }
   }
   for _,row:=range plan.spawns{
     if row.instruction.Symbol==worker.Symbol&&!seen[row.instruction.Span]{return audit.reject("IR spawn missing source reference")}
   }
 }
 for id:=range allRoots{
   sy:=p.Symbols[id]
   a,ok:=typedIRFrozenArrayType(p,p.Types[sy.Type].Go)
   obj,objectOK:=sy.Object.(*types.Var)
   if !ok||!objectOK||!types.Identical(obj.Type(),p.Types[sy.Type].Go){return audit.reject("root checked array object/type")}
   source,ok:=typedIRFrozenArraySourceUses(p,plan,entry,sy,a,parents,audit);if !ok{return audit.reject("array checked source use proof")}
   stores,ok:=typedIRFrozenArrayIRUses(p,plan,entry,sy,a,source,audit);if !ok{return audit.reject("array checked IR place/use proof")}
   for worker,roots:=range plan.workers{if roots[id]&&len(source[worker])==0{return audit.reject("worker root missing indexed read")}}
   for spawn:=range plan.spawns{if !typedIRFrozenArrayNoLaterStore(entry,spawn,stores,audit){return audit.reject("postspawn store proof")}}
 }
 return plan
}
