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

func typedIRFrozenArraySourceParents(p *IRProgram,owner IRPackageID)(map[ast.Node]ast.Node,bool){
 if owner==0||int(owner)>=len(p.Packages){return nil,false}
 pkg:=p.Packages[owner];source:=pkg.Source
 if source==nil||source.Type==nil||source.Info==nil||len(pkg.Files)!=len(source.Files){return nil,false}
 parents:=map[ast.Node]ast.Node{}
 for _,fid:=range pkg.Files{
   if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST==nil||p.Files[fid].Package!=owner{return nil,false}
   file:=p.Files[fid].AST
   found:=0;for _,actual:=range source.Files{if file==actual{found++}}
   if found!=1{return nil,false}
   for child,parent:=range parentNodes(file){if _,dup:=parents[child];dup{return nil,false};parents[child]=parent}
 }
 return parents,true
}

func typedIRFrozenArrayZeroDeclaration(p *IRProgram,s IRSymbol,obj *types.Var)bool{
 pkg:=p.Packages[s.Package];source:=pkg.Source
 if obj.Pkg()!=source.Type||obj.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(obj.Name())!=obj{return false}
 globals:=0;for _,id:=range pkg.Globals{if id==s.ID{globals++}}
 if globals!=1||len(pkg.InitOrder)!=len(source.Info.InitOrder){return false}
 for j,row:=range pkg.InitOrder{
   if row==nil||row!=source.Info.InitOrder[j]{return false}
   for _,lhs:=range row.Lhs{if lhs==obj{return false}}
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
         if len(v.Names)!=1||len(v.Values)!=0||v.Type==nil{return false}
         tv,ok:=source.Info.Types[v.Type];if !ok||!tv.IsType()||!types.Identical(tv.Type,obj.Type()){return false}
       }
     }
   }
 }
 return seen==1
}

// Complete checked source use census for one fixed scalar array. No
// address/slice/root copy/escape is allowed. Worker accesses are exact
// constant in-bounds index reads; only the entry may store an element.
func typedIRFrozenArraySourceUses(p *IRProgram,plan *typedIRFrozenArrayPlan,entry *IRFunction,s IRSymbol,a *types.Array,parents map[ast.Node]ast.Node)(map[*IRFunction]map[IRSpan]typedIRFrozenArraySourceUse,bool){
 obj,ok:=s.Object.(*types.Var);if !ok||!typedIRFrozenArrayZeroDeclaration(p,s,obj){return nil,false}
 source:=p.SourcePackage(s.Package)
 result:=map[*IRFunction]map[IRSpan]typedIRFrozenArraySourceUse{}
 byDecl:=map[*ast.FuncDecl]*IRFunction{entry.Decl:entry}
 for f:=range plan.workers{if byDecl[f.Decl]!=nil{return nil,false};byDecl[f.Decl]=f}
 for _,pkg:=range p.Packages[1:]{
   if pkg.Source==nil||pkg.Source.Info==nil{return nil,false}
   for use,actual:=range pkg.Source.Info.Uses{
     if actual!=obj{continue}
     if pkg.Source!=source{return nil,false}
     owner:=byDecl[typedIRFrozenArraySourceOwner(parents,use)]
     if owner==nil{return nil,false}
     parent:=parents[use]
     if call,ok:=parent.(*ast.CallExpr);ok&&len(call.Args)==1&&call.Args[0]==use&&owner==entry{
       id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
       tv,known:=source.Info.Types[call]
       if !ok||(source.Info.Uses[id]!=types.Universe.Lookup("len")&&source.Info.Uses[id]!=types.Universe.Lookup("cap"))||!known||tv.Value==nil||tv.Value.Kind()!=constant.Int{return nil,false}
       continue
     }
     index,ok:=parent.(*ast.IndexExpr)
     if !ok||index.X!=use{return nil,false}
     var constantIndex int64
     if owner!=entry{
       if !plan.root(owner,s.ID){return nil,false}
       tv,known:=source.Info.Types[index.Index]
       if !known||tv.Value==nil||tv.Value.Kind()!=constant.Int{return nil,false}
       n,exact:=constant.Int64Val(tv.Value);if !exact||n<0||n>=a.Len(){return nil,false};constantIndex=n
     }
     var node ast.Node=index
     for {par,ok:=parents[node].(*ast.ParenExpr);if !ok||par.X!=node{break};node=par}
     write:=false
     switch parent:=parents[node].(type){
     case *ast.UnaryExpr:if parent.Op==token.AND{return nil,false}
     case *ast.AssignStmt:
       for _,lhs:=range parent.Lhs{
         if lhs!=node{continue}
         if owner!=entry||parent.Tok!=token.ASSIGN||len(parent.Lhs)!=1||len(parent.Rhs)!=1{return nil,false}
         write=true
       }
     case *ast.IncDecStmt:if parent.X==node{return nil,false}
     case *ast.RangeStmt:
       if parent.Key==node||parent.Value==node{return nil,false}
     }
     if result[owner]==nil{result[owner]=map[IRSpan]typedIRFrozenArraySourceUse{}}
     span,idx:=p.SpanNode(use),p.SpanNode(index)
     if span.File==0||idx.File!=span.File{return nil,false}
     if _,dup:=result[owner][span];dup{return nil,false}
     result[owner][span]=typedIRFrozenArraySourceUse{idx,p.SpanNode(index.Index),write,constantIndex}
   }
 }
 return result,true
}

func typedIRFrozenArrayIRUses(p *IRProgram,plan *typedIRFrozenArrayPlan,entry *IRFunction,s IRSymbol,a *types.Array,source map[*IRFunction]map[IRSpan]typedIRFrozenArraySourceUse)([]typedIRFrozenArrayStore,bool){
 var stores []typedIRFrozenArrayStore
 for _,f:=range p.Functions{
   if f==nil||len(f.Blocks)<2||len(f.Places)==0||len(f.Values)==0{return nil,false}
   roots,projections:=map[IRPlaceID]typedIRFrozenArraySourceUse{},map[IRPlaceID]typedIRFrozenArraySourceUse{}
   found:=map[IRSpan]int{}
   childCount,uses:=map[IRPlaceID]int{},map[IRPlaceID]int{}
   for j,place:=range f.Places[1:]{
     if place.ID!=IRPlaceID(j+1){return nil,false}
     if place.Symbol==s.ID{
       row,known:=source[f][place.Span]
       if !known||place.Kind!=IRPlaceSymbol||place.Type!=s.Type||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return nil,false}
       roots[place.ID]=row;found[place.Span]++
     }
     if row,ok:=roots[place.Parent];ok{
       if place.Kind!=IRPlaceIndex||place.Symbol!=0||place.Base!=0||place.Index==0||int(place.Index)>=len(f.Values)||place.Span!=row.index||
         place.Type==0||int(place.Type)>=len(p.Types)||!types.Identical(p.Types[place.Type].Go,a.Elem())||len(place.Field)!=0{return nil,false}
       projections[place.ID]=row;childCount[place.Parent]++
     }else if _,ok:=projections[place.Parent];ok{return nil,false}
   }
   for span:=range source[f]{if found[span]!=1{return nil,false}}
   for id:=range roots{if childCount[id]!=1{return nil,false}}
   for k,block:=range f.Blocks[1:]{
     if block.ID!=IRBlockID(k+1){return nil,false}
     for at,i:=range block.Instrs{
       if i.Symbol==s.ID{return nil,false}
       for _,id:=range i.Places{
         if _,ok:=roots[id];ok{return nil,false}
         row,known:=projections[id];if !known{continue}
         uses[id]++
         if len(i.Places)!=1{return nil,false}
         switch i.Op{
         case IRLoad:
           if row.write||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||f.Values[i.Results[0]].Type!=f.Places[id].Type{return nil,false}
           if f!=entry{
             // Join the actual sampled index to one exact constant producer.
             v:=f.Places[id].Index;defs:=0
             for _,before:=range f.Blocks{for _,op:=range before.Instrs{for _,r:=range op.Results{
               if r!=v{continue};defs++
               if op.Op!=IRConst||op.Constant==nil||op.Constant.Kind()!=constant.Int||op.Span!=row.operand{return nil,false}
               n,exact:=constant.Int64Val(op.Constant);if !exact||n!=row.constantIndex||n<0||n>=a.Len(){return nil,false}
             }}}
             if defs!=1{return nil,false}
           }
         case IRStore:
           if !row.write||f!=entry||len(i.Inputs)!=1||len(i.Results)!=0||i.Inputs[0]==0||int(i.Inputs[0])>=len(f.Values)||f.Values[i.Inputs[0]].Type!=f.Places[id].Type{return nil,false}
           stores=append(stores,typedIRFrozenArrayStore{block.ID,at})
         default:return nil,false
         }
       }
     }
   }
   for id:=range projections{if uses[id]!=1{return nil,false}}
 }
 return stores,true
}

func typedIRFrozenArrayNoLaterStore(entry *IRFunction,spawn typedIRFrozenArraySpawnKey,stores []typedIRFrozenArrayStore)bool{
 if spawn.owner!=entry||spawn.block==0||int(spawn.block)>=len(entry.Blocks){return false}
 for _,store:=range stores{if store.block==spawn.block&&store.at>=spawn.at{return false}}
 seen:=map[IRBlockID]bool{}
 queue:=slices.Clone(entry.Blocks[spawn.block].Term.Targets)
 for len(queue)!=0{
   id:=queue[0];queue=queue[1:]
   if id==0||int(id)>=len(entry.Blocks){return false}
   if seen[id]{continue};seen[id]=true
   queue=append(queue,entry.Blocks[id].Term.Targets...)
 }
 for _,store:=range stores{if seen[store.block]{return false}}
 return true
}

func prepareTypedIRFrozenArrays(p *IRProgram,q *typedIRInterfacePlanner,shared *typedIRSharedPointerPlan)*typedIRFrozenArrayPlan{
 if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||q.familyBindings.Graph.expanded!=len(q.familyBindings.Graph.instances)||shared!=nil||p.Entry==0{return nil}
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
 if !trigger||p.checkSourceSnapshot()!=nil||!typedIRChannelOrdinaryOwnership(p)||!typedIRConcurrentSelectScope(p)||!typedIRSharedChannelStartupNoWorkers(p)||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil{return nil}
 entry:=p.Function(p.Entry)
 if entry==nil||entry.Decl==nil||entry.Body==nil||entry.Closure!=0||entry.Receiver!=0||entry.InitOwner{return nil}
 plan:=&typedIRFrozenArrayPlan{program:p,workers:map[*IRFunction]map[IRSymbolID]bool{},spawns:map[typedIRFrozenArraySpawnKey]typedIRFrozenArraySpawn{}}
 allRoots:=map[IRSymbolID]bool{}
 for _,f:=range p.Functions{
   if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||f.ManualAdapter!=0||f.localResource!=nil||f.Closure!=0||f.Receiver!=0||
      len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Blocks)<2||f.RangeDeferOwner!=0{return nil}
   for _,block:=range f.Blocks[1:]{
     switch block.Term.Kind{case IRJump,IRBranch,IRReturn,IRUnreachable:default:return nil}
     for at,i:=range block.Instrs{
       switch i.Op{
       case IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer,IRMakeClosure,IRMethodRef,IRFuncRef:return nil
       case IRGo:
         if f!=entry||verifyTypedIRGoInstruction(p,f,i)!=nil{return nil}
         worker:=p.Function(i.Symbol)
         if worker==nil||worker.Decl==nil||worker.Decl.Type==nil||worker.Decl.Type.TypeParams!=nil&&worker.Decl.Type.TypeParams.NumFields()!=0||worker.Body==nil||worker.InitOwner||worker==entry{return nil}
         inst:=q.familyBindings.Graph.Instance(i.Instance)
         if inst==nil||inst.External||inst.Decl!=worker.Decl||inst.Origin!=p.Symbols[i.Symbol].Object||len(inst.Args)!=0||inst.Package!=p.SourcePackage(worker.Package){return nil}
         if _,known:=plan.workers[worker];!known{
           roots:=map[IRSymbolID]bool{}
           for _,pl:=range worker.Places[1:]{
             if pl.Symbol==0{continue}
             if int(pl.Symbol)>=len(p.Symbols){return nil}
             sy:=p.Symbols[pl.Symbol]
             if sy.Kind!=IRSymbolVar||!sy.Global&&!sy.External{continue}
             if sy.External||sy.Type==0||int(sy.Type)>=len(p.Types)||sy.Package!=entry.Package{return nil}
             if _,ok:=typedIRFrozenArrayType(p,p.Types[sy.Type].Go);!ok{return nil}
             roots[sy.ID]=true;allRoots[sy.ID]=true
           }
           plan.workers[worker]=roots
         }
         roots:=make([]IRSymbolID,0,len(plan.workers[worker]))
         for id:=range plan.workers[worker]{roots=append(roots,id)}
         sort.Slice(roots,func(a,b int)bool{return roots[a]<roots[b]})
         key:=typedIRFrozenArraySpawnKey{f,block.ID,at}
         if _,dup:=plan.spawns[key];dup{return nil}
         copied:=i;copied.Inputs=slices.Clone(i.Inputs)
         plan.spawns[key]=typedIRFrozenArraySpawn{copied,roots}
       }
     }
   }
 }
 if len(allRoots)==0{return nil}
 // No worker has an ordinary callable identity, receiver, nested spawn
 // or transitive helper that could observe a different TLS binding.
 for _,f:=range p.Functions{
   for _,block:=range f.Blocks[1:]{
     for _,i:=range block.Instrs{
       if i.Symbol!=0{
         if int(i.Symbol)>=len(p.Symbols){return nil}
         target:=p.Function(i.Symbol)
         if plan.worker(target)&&i.Op!=IRGo{return nil}
         if plan.worker(f)&&i.Op==IRCall&&p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin{return nil}
       }
       if plan.worker(f)&&i.Op==IRCall&&(i.Callee!=0||i.Symbol==0){return nil}
     }
   }
 }
 for _,pkg:=range p.Packages[1:]{
   if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil||!pkg.Source.Type.Complete()||len(pkg.Source.Type.Imports())!=0{return nil}
 }
 parents,ok:=typedIRFrozenArraySourceParents(p,entry.Package);if !ok{return nil}
 pkg:=p.SourcePackage(entry.Package)
 for worker:=range plan.workers{
   if worker.Package!=entry.Package{return nil}
   obj,ok:=p.Symbols[worker.Symbol].Object.(*types.Func)
   if !ok||pkg.Info.Defs[worker.Decl.Name]!=obj{return nil}
   seen:=map[IRSpan]bool{}
   for _,owner:=range p.Packages[1:]{
     for use,actual:=range owner.Source.Info.Uses{
       if actual!=obj{continue}
       if owner.Source!=pkg||typedIRFrozenArraySourceOwner(parents,use)!=entry.Decl{return nil}
       call,ok:=parents[use].(*ast.CallExpr)
       if !ok||call.Fun!=use||call.Ellipsis.IsValid(){return nil}
       goStmt,ok:=parents[call].(*ast.GoStmt)
       if !ok||goStmt.Call!=call{return nil}
       span:=p.SpanNode(goStmt);matches:=0
       for _,row:=range plan.spawns{
         if row.instruction.Symbol==worker.Symbol&&row.instruction.Span==span{matches++}
       }
       if matches!=1||seen[span]{return nil};seen[span]=true
     }
   }
   for _,row:=range plan.spawns{
     if row.instruction.Symbol==worker.Symbol&&!seen[row.instruction.Span]{return nil}
   }
 }
 for id:=range allRoots{
   sy:=p.Symbols[id]
   a,ok:=typedIRFrozenArrayType(p,p.Types[sy.Type].Go)
   obj,objectOK:=sy.Object.(*types.Var)
   if !ok||!objectOK||!types.Identical(obj.Type(),p.Types[sy.Type].Go){return nil}
   source,ok:=typedIRFrozenArraySourceUses(p,plan,entry,sy,a,parents);if !ok{return nil}
   stores,ok:=typedIRFrozenArrayIRUses(p,plan,entry,sy,a,source);if !ok{return nil}
   for worker,roots:=range plan.workers{if roots[id]&&len(source[worker])==0{return nil}}
   for spawn:=range plan.spawns{if !typedIRFrozenArrayNoLaterStore(entry,spawn,stores){return nil}}
 }
 return plan
}
