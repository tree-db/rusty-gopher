package compiler

import(
 _ "embed"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "slices"
 "strings"
)

//go:embed runtime/typed_ir_recover.rs
var typedIRRecoverRuntime string

type typedIRRecoverSite struct{
 owner *IRFunction
 block IRBlockID
 index int
}
type typedIRRecoverLiteral struct{
 target *IRFunction
 formation,registration typedIRRecoverSite
 value IRValueID
}
type typedIRRecoverPlan struct{
 program *IRProgram
 combinedInit *typedIRRecoverComposedInit
 sliceIndexes *typedIRRecoverSliceIndexPlan
 literals map[*IRFunction]typedIRRecoverLiteral
 formations,registrations map[typedIRRecoverSite]typedIRRecoverLiteral
 literalValues map[*IRFunction]map[IRValueID]bool
 named map[*IRFunction]bool
 namedRegistrations map[typedIRRecoverSite]*IRFunction
 errorProjections map[*IRFunction]*typedIRRecoverErrorProjection
 errorProjectionSites map[typedIRRecoverSite]*typedIRRecoverErrorProjection
 formals *typedIRRecoverFormalPlan
 transparent *typedIRRecoverTransparentPlan
 constantReceivers map[*IRFunction]*typedIRRecoverConstantReceiver
 interfaceFrames map[*IRFunction]*typedIRRecoverInterfaceFrame
 interfaceTrapSites map[typedIRRecoverSite]*typedIRRecoverInterfaceTrap
 recoverCalls,panicCalls,defers,nilCalls,divisions,shifts map[typedIRRecoverSite]IRInstr
}
type typedIRRecoverFrame struct{
 calls,callbacks,funcTargets []*IRFunction
 literals []*IRFunction
 recoverSites,panicSites,divisionSites,shiftSites,sliceIndexSites,sliceViewSites []typedIRRecoverSite
 interfaceTrapSites []typedIRRecoverSite
 transparentTrap bool
 nilSites,callNilSites []typedIRRecoverSite
 defers int
}

func typedIRRecoverScalar(t types.Type)bool{
 if !typedIRRecoverCapturedCurrentType(t){return false}
 t=types.Unalias(t)
 if n,ok:=t.(*types.Named);ok&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return false}
 b,ok:=t.Underlying().(*types.Basic)
 return ok&&b!=nil&&b.Kind()!=types.Uintptr&&b.Kind()!=types.UnsafePointer&&b.Info()&(types.IsBoolean|types.IsInteger|types.IsString)!=0
}
func typedIRRecoveryObservationType(t types.Type)bool{
 return typedIRRecoverTransparentSame(t,types.Universe.Lookup("any").Type())
}
func typedIRRecoverCallable(t types.Type)bool{
 if !typedIRRecoverCapturedCurrentType(t){return false}
 s,ok:=types.Unalias(t).(*types.Signature)
 return ok&&s!=nil&&s.Recv()==nil&&!s.Variadic()&&s.TypeParams().Len()==0&&s.Params().Len()==0&&s.Results().Len()==0
}
func typedIRRecoverSame(p *IRProgram,a,b IRTypeID)bool{
 return a!=0&&b!=0&&int(a)<len(p.Types)&&int(b)<len(p.Types)&&typedIRRecoverTransparentSame(p.Types[a].Go,p.Types[b].Go)
}
func typedIRRecoverCopiedInstruction(i IRInstr)IRInstr{
 i.Inputs=slices.Clone(i.Inputs)
 i.Results=slices.Clone(i.Results)
 i.Places=slices.Clone(i.Places)
 return i
}
func typedIRRecoverExactInstruction(p *IRProgram,k typedIRRecoverSite,i IRInstr)bool{
 if p==nil||k.owner==nil||p.Function(k.owner.Symbol)!=k.owner||k.block==0||int(k.block)>=len(k.owner.Blocks)||k.index<0||k.index>=len(k.owner.Blocks[k.block].Instrs){return false}
 actual:=k.owner.Blocks[k.block].Instrs[k.index]
 return reflect.DeepEqual(actual,i)
}
func(s *typedIRRecoverPlan) observation(e irRustEmitter,id IRTypeID)bool{
 return s!=nil&&s.program==e.p&&!s.transparent.ordinary(e.fn)&&id!=0&&int(id)<len(e.p.Types)&&typedIRRecoveryObservationType(e.p.Types[id].Go)&&
    (len(s.errorProjections)==0||e.fn!=nil&&s.errorProjections[e.fn]!=nil)
}
func(s *typedIRRecoverPlan) site(e irRustEmitter)typedIRRecoverSite{
 return typedIRRecoverSite{owner:e.fn,block:e.block,index:e.instructionIndex}
}
func(s *typedIRRecoverPlan) directContext(f *IRFunction)bool{
 if s==nil||f==nil{return false}
 _,literal:=s.literals[f]
 return literal||s.named[f]
}
func(s *typedIRRecoverPlan) literalValue(f *IRFunction,id IRValueID)bool{
 return s!=nil&&s.literalValues[f][id]
}

func typedIRRecoverDirect(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr)*IRFunction{
 if q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||i.Op!=IRCall&&i.Op!=IRDefer{return nil}
 if len(i.Results)!=0{return nil}
 copy:=i;copy.Op=IRGo
 if verifyTypedIRGoInstruction(p,f,copy)!=nil{return nil}
 inst:=q.familyBindings.Graph.Instance(i.Instance)
 if inst==nil||inst.External||!typedIRDiagnosticDirectCallSource(q.familyBindings,f,i,inst){return nil}
 return p.Function(i.Symbol)
}

func typedIRRecoverSourceCall(p *IRProgram,f *IRFunction,i IRInstr,deferred bool)*ast.CallExpr{
 if f==nil||f.Body==nil{return nil}
 var selected *ast.CallExpr;count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
    if _,nested:=n.(*ast.FuncLit);nested{return false}
    var call *ast.CallExpr
    if deferred{if d,ok:=n.(*ast.DeferStmt);ok{call=d.Call}}else{call,_=n.(*ast.CallExpr)}
    if call!=nil&&p.SpanNode(call)==i.Span{selected=call;count++}
    return true
 })
 if count!=1{return nil};return selected
}
// An ordinary zero-result indirect call must be its own checked
// expression statement, not a defer/go source or a nested closure.
func typedIRRecoverOrdinaryIndirectSource(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr)bool{
 if f==nil||f.Body==nil||i.Op!=IRCall||i.Symbol!=0||i.Callee==0||int(i.Callee)>=len(f.Values)||
    i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||len(i.Results)!=0||len(i.Inputs)!=0||
    len(i.Places)!=0||q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil{return false}
 valueType:=f.Values[i.Callee].Type
 if f.Values[i.Callee].ID!=i.Callee||valueType==0||int(valueType)>=len(p.Types)||!typedIRRecoverCallable(p.Types[valueType].Go){return false}
 var selected *ast.CallExpr;count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
    if _,nested:=n.(*ast.FuncLit);nested{return false}
    if statement,ok:=n.(*ast.ExprStmt);ok{
       if call,ok:=ast.Unparen(statement.X).(*ast.CallExpr);ok&&p.SpanNode(call)==i.Span{selected=call;count++}
    }
    return true
 })
 if count!=1||selected==nil||len(selected.Args)!=0||selected.Ellipsis.IsValid(){return false}
 ref,ok:=q.familyBindings.Graph.Resolve(f.Instance,selected.Fun)
 return ok&&ref.Kind==typedIRIndirectFunction&&typedIRRecoverCallable(ref.Signature)&&types.Identical(ref.Signature,p.Types[valueType].Go)
}
func typedIRRecoverBuiltinSource(p *IRProgram,f *IRFunction,i IRInstr,obj types.Object)bool{
 call:=typedIRRecoverSourceCall(p,f,i,false);pkg:=p.SourcePackage(f.Package)
 if call==nil||pkg==nil||pkg.Info==nil{return false}
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 return ok&&pkg.Info.Uses[id]==obj
}

// A zero-capture literal may use a specialized formation token only
// when its unique actual source and IR value are consumed by its own
// zero-argument direct defer. No normal callable value escapes.
// A recovery transfer and a deferred observer share the same exact
// zero-argument ordinary literal signature source, independently of
// capture/effect ownership. The cached closure graph is not source.
func typedIRRecoverCurrentZeroCallbackSource(p *IRProgram,pkg *Package,literal *ast.FuncLit,sig types.Type)bool{
 if p==nil||pkg==nil||pkg.Info==nil||literal==nil||literal.Type==nil||literal.Type.Params==nil||
    !typedIRRecoverCallable(sig)||len(literal.Type.Params.List)!=0||
    (literal.Type.Results!=nil&&len(literal.Type.Results.List)!=0)||
    !typedIRRecoverCurrentSourceRole(p,pkg,literal.Type){return false}
 current,known:=pkg.Info.Types[literal]
 return known&&current.IsValue()&&typedIRRecoverTransparentSame(current.Type,sig)
}

func typedIRRecoverLiteralBinding(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,form,reg typedIRRecoverSite,i,d IRInstr)(typedIRRecoverLiteral,bool){
 bad:=typedIRRecoverLiteral{}
 if q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
    i.Op!=IRMakeClosure||i.Symbol==0||i.Closure==0||len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1||
    d.Op!=IRDefer||d.Symbol!=0||d.Callee!=i.Results[0]||len(d.Inputs)!=0||len(d.Results)!=0||len(d.Places)!=0||
    form.owner!=f||reg.owner!=f||form.block!=reg.block||form.index>=reg.index{return bad,false}
 target:=p.Function(i.Symbol)
 c:=q.familyBindings.Graph.Closure(i.Closure)
 if target==nil||c==nil||c.Literal==nil||c.Range!=nil||c.Package!=p.SourcePackage(f.Package)||
    c.Instance!=f.Instance||i.Instance!=f.Instance||target.Instance!=f.Instance||target.Closure!=c.ID||
    target.Decl!=nil||target.Body!=c.Literal.Body||len(c.Captures)!=0||len(target.Captures)!=0||
    len(target.Params)!=0||len(target.Results)!=0||target.Receiver!=0||target.RangeDeferOwner!=0||
    !typedIRRecoverCurrentZeroCallbackSource(p,c.Package,c.Literal,c.Signature){return bad,false}
 actual,err:=q.familyBindings.ClosureSymbol(c.ID);if err!=nil||actual!=target.Symbol{return bad,false}
 count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
    if x,ok:=n.(*ast.DeferStmt);ok{
       if p.SpanNode(x.Call)==d.Span&&p.SpanNode(x.Call.Fun)==i.Span&&ast.Unparen(x.Call.Fun)==c.Literal&&len(x.Call.Args)==0&&!x.Call.Ellipsis.IsValid(){count++}
       return false
    }
    if _,nested:=n.(*ast.FuncLit);nested{return false}
    return true
 })
 if count!=1{return bad,false}
 return typedIRRecoverLiteral{target:target,formation:form,registration:reg,value:i.Results[0]},true
}

func typedIRRecoverBlockReentered(f *IRFunction,id IRBlockID)bool{
 if id==0||int(id)>=len(f.Blocks){return true}
 seen:=map[IRBlockID]bool{}
 var walk func(IRBlockID)bool
 walk=func(x IRBlockID)bool{
    if x==id{return true}
    if x==0||int(x)>=len(f.Blocks){return true}
    if seen[x]{return false};seen[x]=true
    for _,next:=range f.Blocks[x].Term.Targets{if walk(next){return true}}
    return false
 }
 for _,next:=range f.Blocks[id].Term.Targets{if walk(next){return true}}
 return false
}
// Actual block reachability with one excluded site block. A recovery
// instruction must precede a panic in the same block, or every entry
// path to the panic block must first enter the recovery block.
func typedIRRecoverDominates(f *IRFunction,a,b typedIRRecoverSite)bool{
 if a.owner!=f||b.owner!=f||a.block==0||b.block==0||int(a.block)>=len(f.Blocks)||int(b.block)>=len(f.Blocks){return false}
 if a.block==b.block{return a.index<b.index}
 seen:=map[IRBlockID]bool{}
 var reaches func(IRBlockID)bool
 reaches=func(x IRBlockID)bool{
    if x==a.block{return false}
    if x==0||int(x)>=len(f.Blocks)||x==b.block{return true}
    if seen[x]{return false};seen[x]=true
    for _,next:=range f.Blocks[x].Term.Targets{if reaches(next){return true}}
    return false
 }
 return !reaches(f.Entry)
}

// Optional proof only. Unsupported recovery source retains its existing
// compiler refusal; ordinary programs without recover are unchanged.
// A checked named recovery frame receives an explicit recovery slot
// only when its complete original/physical reference roster consists of
// direct defer registrations. These are ordinary sampled scalar
// arguments, never a first-class callable or an ambient permission.
// Initial direct named registrations sample only actual checked scalar
// constants or identifier loads. The original operand occurrence,
// producer, type, storage object and contiguous source-order corridor
// are joined before the hidden slot can be granted.
func typedIRRecoverNamedArguments(p *IRProgram,caller *IRFunction,key typedIRRecoverSite,i IRInstr,call *ast.CallExpr,sig *types.Signature)bool{
 if call==nil||sig==nil||call.Ellipsis.IsValid()||len(call.Args)!=sig.Params().Len(){return false}
 expected:=make([]types.Type,len(call.Args))
 for j:=range expected{expected[j]=sig.Params().At(j).Type()}
 return typedIRRecoverSampledScalars(p,caller,key,i,call.Args,expected)
}

func typedIRRecoverSampledScalars(p *IRProgram,caller *IRFunction,key typedIRRecoverSite,i IRInstr,args []ast.Expr,expected []types.Type)bool{
 return typedIRRecoverSampledScalarValues(p,caller,key,i.Inputs,args,expected)
}
func typedIRRecoverSampledScalarValues(p *IRProgram,caller *IRFunction,key typedIRRecoverSite,inputs []IRValueID,args []ast.Expr,expected []types.Type)bool{
 if p==nil||caller==nil||caller!=key.owner||len(args)!=len(expected)||
    len(inputs)!=len(args)||key.block==0||int(key.block)>=len(caller.Blocks)||key.index<len(inputs){return false}
 pkg:=p.SourcePackage(caller.Package)
 if pkg==nil||pkg.Info==nil{return false}
 block:=caller.Blocks[key.block]
 if key.index>=len(block.Instrs){return false}
 for j,v:=range inputs{
  actual:=expected[j]
  if !typedIRRecoverScalar(actual)||v==0||int(v)>=len(caller.Values){return false}
  value:=caller.Values[v]
  arg:=args[j];tv,ok:=pkg.Info.Types[arg]
  span:=p.SpanNode(ast.Unparen(arg))
  if !ok||!typedIRRecoverCapturedCurrentType(tv.Type)||!types.AssignableTo(tv.Type,actual)||span.File==0||span.End<=span.Start||
     value.ID!=v||value.Type==0||int(value.Type)>=len(p.Types)||!typedIRRecoverTransparentSame(p.Types[value.Type].Go,actual)||value.Span!=span{return false}
  producer:=block.Instrs[key.index-len(inputs)+j]
  if producer.Span!=span||producer.Type!=value.Type||len(producer.Results)!=1||producer.Results[0]!=v||
     len(producer.Inputs)!=0||producer.Symbol!=0||producer.Callee!=0{return false}
  count:=0
  for _,candidate:=range caller.Blocks[1:]{for _,op:=range candidate.Instrs{for _,result:=range op.Results{if result==v{count++}}}}
  if count!=1{return false}
  if tv.Value!=nil{
   if producer.Op!=IRConst||len(producer.Places)!=0||producer.Constant==nil||
      producer.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(producer.Constant,token.EQL,tv.Value){return false}
   continue
  }
  ident,ok:=ast.Unparen(arg).(*ast.Ident)
  if !ok||producer.Op!=IRLoad||len(producer.Places)!=1{return false}
  object,ok:=pkg.Info.Uses[ident].(*types.Var)
  id:=producer.Places[0]
  if !ok||object==nil||id==0||int(id)>=len(caller.Places){return false}
  place:=caller.Places[id]
  if place.ID!=id||place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
     place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Type!=value.Type||place.Span!=span||
     p.Symbols[place.Symbol].Object!=object{return false}
 }
 return true
}

// Only exact checked concrete integer division operations (quotient or
// remainder), using two source scalar operands directly sampled in source
// order. Both have Go's divide-by-zero language panic; the actual checked
// token remains independently bound to its ordinary arithmetic semantics.
func typedIRRecoverIntegerDivision(p *IRProgram,key typedIRRecoverSite,i IRInstr)bool{
 if i.Token!=token.QUO&&i.Token!=token.REM{return false}
 source,actual,_,ok:=typedIRRecoverCheckedIntegerBinary(p,key,i)
 return ok&&typedIRRecoverSampledScalars(p,key.owner,key,i,[]ast.Expr{source.X,source.Y},[]types.Type{actual,actual})
}

// Common exact source owner, physical instruction and checked concrete
// result type for guarded integer operations. Each actual operator still
// independently proves its source operands and its particular trap.
func typedIRRecoverCheckedIntegerBinary(p *IRProgram,key typedIRRecoverSite,i IRInstr)(*ast.BinaryExpr,types.Type,*Package,bool){
 fail:=func()(*ast.BinaryExpr,types.Type,*Package,bool){return nil,nil,nil,false}
 f:=key.owner
 if p==nil||f==nil||f.InitOwner||f.Closure!=0||f.Body==nil||f.Decl==nil||f.Decl.Name==nil||f.Decl.Name.Name=="init"||
    f.Package==0||int(f.Package)>=len(p.Packages)||i.Op!=IRBinary||
    len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||
    !typedIRRecoverExactInstruction(p,key,i)||i.Inputs[0]==i.Inputs[1]{return fail()}
 // Explicit init declarations have ordinary IRFunction shells; the
 // synthetic package initializer alone carries InitOwner. Both source
 // and the package's actual startup roster must exclude this site.
 for _,startup:=range p.Packages[f.Package].InitFuncs{if startup==f.Symbol||p.Function(startup)==f{return fail()}}
 result:=i.Results[0]
 if result==0||int(result)>=len(f.Values)||f.Values[result].ID!=result||
    i.Type==0||int(i.Type)>=len(p.Types)||f.Values[result].Type!=i.Type||f.Values[result].Span!=i.Span{return fail()}
 actual:=p.Types[i.Type].Go
 if !typedIRRecoverScalar(actual){return fail()}
 basic,ok:=actual.Underlying().(*types.Basic)
 if !ok||basic.Info()&types.IsInteger==0||basic.Info()&types.IsUntyped!=0{return fail()}
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{return fail()}
 var source *ast.BinaryExpr;count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
    if _,nested:=n.(*ast.FuncLit);nested{return false}
    if b,ok:=n.(*ast.BinaryExpr);ok&&p.SpanNode(b)==i.Span{source=b;count++}
    return true
 })
 if count!=1||source.Op!=i.Token||!types.Identical(pkg.Info.TypeOf(source),actual){return fail()}
 return source,actual,pkg,true
}

// The first signed shift recovery profile only grants an exact checked
// binary source expression with two direct signed integer samples.
// In Go the count need not have the same integer type as the result.
// Unsigned, untyped or compound/computed source counts remain refused.
func typedIRRecoverSignedShift(p *IRProgram,key typedIRRecoverSite,i IRInstr)bool{
 if i.Token!=token.SHL&&i.Token!=token.SHR{return false}
 source,left,pkg,ok:=typedIRRecoverCheckedIntegerBinary(p,key,i)
 if !ok||!typedIRNegativeShiftSigned(left){return false}
 f:=key.owner;rightID:=i.Inputs[1]
 if rightID==0||int(rightID)>=len(f.Values){return false}
 rightType:=f.Values[rightID].Type
 if rightType==0||int(rightType)>=len(p.Types){return false}
 right:=p.Types[rightType].Go
 if !typedIRRecoverScalar(right)||!typedIRNegativeShiftSigned(right){return false}
 basic,ok:=right.Underlying().(*types.Basic)
 if !ok||basic.Info()&types.IsUntyped!=0||!types.Identical(pkg.Info.TypeOf(ast.Unparen(source.Y)),right)||
    !types.Identical(pkg.Info.TypeOf(ast.Unparen(source.X)),left){return false}
 return typedIRRecoverSampledScalars(p,f,key,i,[]ast.Expr{source.X,source.Y},[]types.Type{left,right})
}

func typedIRRecoverNamedContexts(p *IRProgram,q *typedIRInterfacePlanner,s *typedIRRecoverPlan,frames map[*IRFunction]*typedIRRecoverFrame,pending map[*IRFunction]*typedIRRecoverErrorProjection)bool{
 candidates:=map[*IRFunction]bool{}
 for _,frame:=range frames{
  for _,f:=range frame.callbacks{
   target:=frames[f]
   if target==nil{return false}
   if len(target.recoverSites)!=0{candidates[f]=true}
  }
 }
 if len(candidates)>64{return false}
 for target:=range candidates{
  frame:=frames[target]
  if target==nil||target.Decl==nil||target.Body==nil||target.Decl.Body!=target.Body||target.InitOwner||target.Closure!=0||target.Receiver!=0||
     len(target.Results)!=0||len(frame.panicSites)!=0&&pending[target]==nil||frame.defers!=0||len(frame.nilSites)!=0||len(frame.callNilSites)!=0||len(frame.literals)!=0||
     target.Symbol==0||target.Symbol==p.Entry||int(target.Symbol)>=len(p.Symbols){return false}
  obj,ok:=p.Symbols[target.Symbol].Object.(*types.Func)
  pkg:=p.SourcePackage(target.Package)
  if !ok||obj==nil||obj.Origin()!=obj||obj.Exported()||pkg==nil||pkg.Type==nil||pkg.Info==nil||
     obj.Pkg()!=pkg.Type||pkg.Type.Scope().Lookup(obj.Name())!=obj||pkg.Info.Defs[target.Decl.Name]!=obj{return false}
  sig,ok:=obj.Type().(*types.Signature)
  if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Results().Len()!=0||sig.Params().Len()!=len(target.Params){return false}
  for j,id:=range target.Params{
   if id==0||int(id)>=len(p.Symbols){return false}
   row:=p.Symbols[id];if row.Object!=sig.Params().At(j)||row.Type==0||int(row.Type)>=len(p.Types)||
      !types.Identical(p.Types[row.Type].Go,sig.Params().At(j).Type())||!typedIRRecoverScalar(sig.Params().At(j).Type()){return false}
  }
  // Source references, including unentered declarations, must all join
  // one actual physical direct registration (never a call/ref/alias).
  sourceUses:=map[*ast.Ident]bool{}
  for _,owner:=range p.Packages[1:]{
   if owner.Source==nil||owner.Source.Info==nil{return false}
   for ident,actual:=range owner.Source.Info.Uses{
    if actual!=obj{continue}
    if owner.Source!=pkg||sourceUses[ident]||len(sourceUses)>=128{return false};sourceUses[ident]=true
   }
  }
  registrations:=0
  for _,caller:=range p.Functions{
   if caller==nil{return false}
   for _,block:=range caller.Blocks[1:]{for at,i:=range block.Instrs{
    if i.Symbol!=target.Symbol{continue}
    key:=typedIRRecoverSite{caller,block.ID,at}
    if i.Op!=IRDefer||i.Callee!=0||caller.Package!=target.Package||!reflect.DeepEqual(s.defers[key],i)||
       typedIRRecoverDirect(p,q,caller,i)!=target||typedIRRecoverBlockReentered(caller,block.ID){return false}
    call:=typedIRRecoverSourceCall(p,caller,i,true)
    if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=len(target.Params)||len(i.Inputs)!=len(target.Params){return false}
    name,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok||!sourceUses[name]||pkg.Info.Uses[name]!=obj{return false}
    if !typedIRRecoverNamedArguments(p,caller,key,i,call,sig){return false}
    delete(sourceUses,name)
    if s.namedRegistrations[key]!=nil{return false}
    s.namedRegistrations[key]=target
    registrations++
   }}
  }
  if registrations==0||len(sourceUses)!=0{return false}
  s.named[target]=true
 }
 // A named context's exact scalar explicit-string-panic route is
 // independent of the existing nil-signal proof. Keep combinations
 // with nil-capable calls/defer outside this first scope.
 if len(s.named)!=0{
  for _,frame:=range frames{if len(frame.nilSites)!=0||len(frame.callNilSites)!=0{return false}}
 }
 return true
}

// The scalar recovery transaction may borrow only the ordinary sealed
// canonical raw-byte strings.Index provider. Its source and physical
// site roster stay the existing provider's authority; this is not a
// stock initialization-order proof. Keep the same single-local-package
// restriction even before the ordinary provider's startup guard lands,
// and initially refuse explicit local initialization under this route.
func typedIRRecoverIndexSites(p *IRProgram,q *typedIRInterfacePlanner)(map[typedIRRecoverSite]*typedIRCheckedExternalFunctionSite,bool){
 return typedIRRecoverIndexSitesWithInit(p,q,nil)
}
func typedIRRecoverIndexSitesWithInit(p *IRProgram,q *typedIRInterfacePlanner,combined *typedIRRecoverComposedInit)(map[typedIRRecoverSite]*typedIRCheckedExternalFunctionSite,bool){
 if p==nil||q==nil||q.stock==nil{return nil,false}
 provider:=q.stock.stringIndex
 imported:=false
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil||!pkg.Source.Type.Complete(){return nil,false}
  for _,dep:=range pkg.Source.Type.Imports(){
   if len(p.Packages)!=2||provider==nil||!provider.sealed||provider.program!=p||provider.bindings!=q.familyBindings||
      provider.origin==nil||provider.origin.Pkg()!=dep||!provider.owns(pkg.Source.Type,dep)||
      !q.ownsStandardImport(pkg.Source.Type,dep)||len(pkg.InitFuncs)!=0{return nil,false}
   if len(pkg.Source.Info.InitOrder)!=0&&(combined==nil||combined.source!=pkg.Source||combined.dependency!=dep||!combined.matches(p,q)){return nil,false}
   imported=true
  }
 }
 if !imported{return nil,provider==nil}
 // Retained Index callables use the separate ordinary callable
 // descriptor. The existing Index-only recovery roster owns only
 // actual direct invocations, not stock references or indirect effects.
 if provider==nil||len(provider.sites)==0||len(provider.references)!=0{return nil,false}
 roster:=map[typedIRRecoverSite]*typedIRCheckedExternalFunctionSite{}
 for _,site:=range provider.sites{
  // This recovery transaction owns the canonical Index contract only.
  // A selected Cut site (even with all results ignored) is not Index.
  if site==nil||site.origin!=provider.origin||site.caller==nil||site.caller.InitOwner||site.source==nil||
     !provider.owns(site.source.Type,provider.origin.Pkg()){return nil,false}
  key:=typedIRRecoverSite{site.caller,site.block,site.index}
  if roster[key]!=nil{return nil,false}
  current,err:=provider.checkedSite(site.caller,site.block,site.index)
  if err!=nil||!site.same(current){return nil,false}
  roster[key]=site
 }
 return roster,true
}

func prepareTypedIRRecover(p *IRProgram,q *typedIRInterfacePlanner)*typedIRRecoverPlan{
 return prepareTypedIRRecoverObserved(p,q,nil)
}

// Failure-only diagnostic for the same bounded planner. Normal callers
// supply no observer. It records the current proof stage and physical
// row, without publishing a partial plan or modifying any admission.
func prepareTypedIRRecoverObserved(p *IRProgram,q *typedIRInterfacePlanner,note func(string)) (result *typedIRRecoverPlan){
 stage,detail:="program",""
 observedFrame:=IRSymbolID(0);observedBlock:=IRBlockID(0);observedIndex:=-1
 if note!=nil{defer func(){
  if result==nil{note(fmt.Sprintf("%s: frame=%d block=%d row=%d %s",stage,observedFrame,observedBlock,observedIndex,detail))}
 }()}
 if p==nil{return nil}
 trigger:=false
 for _,f:=range p.Functions{if f!=nil{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
    if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("recover"){trigger=true}
 }}}}
 if !trigger{return nil}
 stage="ordinary ownership/profile"
 if !typedIRChannelOrdinaryOwnership(p)||p.Entry==0||p.Function(p.Entry)==nil||p.IntBits!=64||
    p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
    p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||p.StockProfile.GoAMD64!="v1"||
    len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||p.ownedV7!=nil||
    q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.familyBindings==nil||q.familyBindings.Program!=p||
    q.inventoryPending||len(p.Packages)<2{return nil}
 stage="exact stock index provider roster"
 indexSites,indexOK:=typedIRRecoverIndexSites(p,q)
 stage="exact slice index/view roster"
 sliceIndexes,sliceOK:=typedIRRecoverSliceIndexes(p)
 stage="exact composed stock/global descriptor initialization"
 var combined *typedIRRecoverComposedInit
 var dataMakes *typedIRRecoverInterfaceMakeRoster
 if !indexOK||!sliceOK||sliceIndexes!=nil&&len(indexSites)!=0{
   combined=typedIRPrepareRecoverComposedInit(p,q);if combined==nil{return nil}
   indexSites,indexOK=typedIRRecoverIndexSitesWithInit(p,q,combined)
   stage="exact finite ordinary interface map make roster under composed descriptor"
   var makesOK bool
   dataMakes,makesOK=typedIRPrepareRecoverInterfaceMakeRoster(p,q);if !makesOK{return nil}
   stage="exact composed slice descriptor and unrelated finite map roster"
   sliceIndexes,sliceOK=typedIRRecoverSliceIndexesWithData(p,combined,dataMakes)
   if !indexOK||!sliceOK||len(indexSites)==0||sliceIndexes==nil||sliceIndexes.global!=combined.global{return nil}
 }
 stage="exact finite nonnil callable formal source/transfer roster"
 formals,formalOK:=prepareTypedIRRecoverFormal(p,q)
 if !formalOK{
    // Keep the old exact named source transaction first. The distinct
    // nonnil captured ordinary literal is admitted only by its own
    // checked complete private cell/formal receipt.
    formals,formalOK=prepareTypedIRRecoverFormalWithCaptured(p,q,true)
    if !formalOK||formals==nil||len(formals.captured)+len(formals.ordinaryLiterals)==0{
       // A distinct complete mixed partition is selected only after the old
       // named and captured routes fail. Its two roles remain independent.
       partition,yes:=typedIRRecoverMixedPartition(p,q,nil)
       if !yes||partition==nil||partition.formal==nil{return nil}
       formals=partition.formal
    }
 }
 if formals!=nil&&(combined!=nil||sliceIndexes!=nil||dataMakes!=nil||len(indexSites)!=0){return nil}
 s:=&typedIRRecoverPlan{program:p,formals:formals,constantReceivers:map[*IRFunction]*typedIRRecoverConstantReceiver{},combinedInit:combined,sliceIndexes:sliceIndexes,literals:map[*IRFunction]typedIRRecoverLiteral{},formations:map[typedIRRecoverSite]typedIRRecoverLiteral{},registrations:map[typedIRRecoverSite]typedIRRecoverLiteral{},literalValues:map[*IRFunction]map[IRValueID]bool{},recoverCalls:map[typedIRRecoverSite]IRInstr{},panicCalls:map[typedIRRecoverSite]IRInstr{},defers:map[typedIRRecoverSite]IRInstr{},nilCalls:map[typedIRRecoverSite]IRInstr{},divisions:map[typedIRRecoverSite]IRInstr{},shifts:map[typedIRRecoverSite]IRInstr{},named:map[*IRFunction]bool{},namedRegistrations:map[typedIRRecoverSite]*IRFunction{},errorProjections:map[*IRFunction]*typedIRRecoverErrorProjection{},errorProjectionSites:map[typedIRRecoverSite]*typedIRRecoverErrorProjection{},interfaceFrames:map[*IRFunction]*typedIRRecoverInterfaceFrame{},interfaceTrapSites:map[typedIRRecoverSite]*typedIRRecoverInterfaceTrap{}}
 // This independent exact scalar interface route never borrows
 // callable-formal, slice, or stock initialization authority.
 if formals==nil&&combined==nil&&sliceIndexes==nil&&dataMakes==nil&&len(indexSites)==0{
    s.transparent=prepareTypedIRRecoverTransparent(p,q)
 }else if formals!=nil{
    s.transparent=typedIRRecoverCapturedInterfaceTransparent(p,q,formals)
    for _,proof:=range formals.captured{if proof!=nil&&proof.carrier!=nil&&s.transparent==nil{return nil}}
 }
 frames:=map[*IRFunction]*typedIRRecoverFrame{}
 pendingErrorProjections:=map[*IRFunction]*typedIRRecoverErrorProjection{}
 typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
 stage="global scalar or exact slice ownership"
 for _,row:=range p.Symbols[1:]{
    if row.Kind==IRSymbolVar&&(row.Global||row.External){
       if row.External||!typedIRRecoverScalar(typ(row.Type))&&(sliceIndexes==nil||row.ID!=sliceIndexes.global||row.Type!=sliceIndexes.typ){return nil}
       v,ok:=row.Object.(*types.Var);pkg:=p.SourcePackage(row.Package)
       if !ok||pkg==nil||pkg.Type==nil||v.Pkg()!=pkg.Type||v.Parent()!=pkg.Type.Scope()||!types.Identical(v.Type(),typ(row.Type)){return nil}
    }
 }
 for _,f:=range p.Functions{
    stage,detail="actual frame shell",""
    observedFrame,observedBlock,observedIndex=0,0,-1
    if f!=nil{observedFrame=f.Symbol}
    if f!=nil&&f.Receiver!=0{
       // A bounded exact ordinary constant-return receiver method has
       // no recover/void-frame authority. It participates only as a
       // separately checked trap-free leaf of this finite graph.
       if s.formals==nil{return nil}
       leaf,ok:=typedIRRecoverConstantReceiverProof(p,q,f)
       if !ok||leaf==nil||s.constantReceivers[f]!=nil{return nil}
       s.constantReceivers[f]=leaf;frames[f]=&typedIRRecoverFrame{}
       continue
    }
    if s.transparent!=nil&&s.transparent.leaves[f]!=nil{
       // Every source/ABI/physical return and incoming call has been
       // independently joined. This leaf owns no queue or recover slot.
       frames[f]=&typedIRRecoverFrame{transparentTrap:true}
       continue
    }
    captured:=s.formals.capturedFrame(f)
    if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||f.Receiver!=0||len(f.Results)!=0||
       captured==nil&&(len(f.Captures)!=0||len(f.CapturedCells)!=0)||
       f.RangeDeferOwner!=0||f.ManualAdapter!=0||f.localResource!=nil||f.Entry==0||int(f.Entry)>=len(f.Blocks)||
       (!f.InitOwner&&f.Body==nil)||(!f.InitOwner&&f.Closure==0&&(f.Decl==nil||f.Decl.Recv!=nil||f.Decl.Type==nil||f.Decl.Type.TypeParams!=nil&&f.Decl.Type.TypeParams.NumFields()!=0)){return nil}
    frame:=&typedIRRecoverFrame{};frames[f]=frame
    stage,detail="exact finite ordinary interface trap/data source receipt",""
    var data *typedIRRecoverInterfaceFrame
    var ok bool
    transferCaller:=s.transparent!=nil&&s.transparent.callers[f]!=nil
    if transferCaller{data,ok=s.transparent.callers[f],true
    }else if dataMakes!=nil&&dataMakes.frames[f]!=nil{data,ok=dataMakes.frames[f],true}else{data,ok=typedIRRecoverInterfaceDataFrame(p,q,f)}
    if !ok{return nil}
    var projection *typedIRRecoverErrorProjection
    if data==nil{
       // An independently sealed finite ordinary data frame cannot
       // contain a direct recover or dynamic method. Other frames
       // continue through the original private callback gate unchanged.
       stage="exact checked private error projection"
       if note==nil{projection,ok=typedIRRecoverErrorProjectionCandidate(p,q,f)}else{
          projection,ok=typedIRRecoverErrorProjectionCandidateObserved(p,q,f,func(s string){detail=s})
       }
       if !ok{return nil}
       if projection!=nil{pendingErrorProjections[f]=projection}
    }
    if data!=nil&&!transferCaller{
       if data.owner!=f||s.interfaceFrames[f]!=nil{return nil};s.interfaceFrames[f]=data
       for site,trap:=range data.traps{
          if trap==nil||trap.site!=site||site.owner!=f||s.interfaceTrapSites[site]!=nil||
             !typedIRRecoverExactInstruction(p,site,trap.instruction){return nil}
          s.interfaceTrapSites[site]=trap;frame.interfaceTrapSites=append(frame.interfaceTrapSites,site)
       }
    }
    stage,detail="typed formal/local roster",""
    locals:=map[IRSymbolID]bool{}
    if captured!=nil&&captured.target==f{
       // This is the proved original shared ordinary scalar cell, not
       // an ordinary hidden argument or a recovery observation value.
       id:=captured.slot
       if len(f.Captures)!=1||f.Captures[0]!=id||id==0||int(id)>=len(p.Symbols)||
          !typedIRRecoverScalar(typ(p.Symbols[id].Type))&&(captured.carrier==nil||!transferCaller||!typedIRRecoverInterfaceFrameLocal(data,id)){return nil}
       locals[id]=true
    }
    for _,id:=range f.Params{if id==0||int(id)>=len(p.Symbols)||!typedIRRecoverScalar(typ(p.Symbols[id].Type))&&!s.formals.owns(f,id){return nil};locals[id]=true}
    for _,id:=range f.Locals{
       if id==0||int(id)>=len(p.Symbols){return nil};row:=p.Symbols[id];t:=typ(row.Type)
       if row.Global||row.External||row.Kind!=IRSymbolVar||(!typedIRRecoverScalar(t)&&!typedIRRecoveryObservationType(t)&&!typedIRRecoverCallable(t)&&!typedIRRecoverInterfaceFrameLocal(data,id)){return nil}
       locals[id]=true
    }
    valueType:=func(id IRValueID)types.Type{
       if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return typ(f.Values[id].Type)
    }
    stage="typed physical value roster"
    for j,v:=range f.Values{
       if j==0{continue}
       t:=valueType(v.ID)
       if v.ID!=IRValueID(j)||(!typedIRRecoverScalar(t)&&!typedIRRecoveryObservationType(t)&&!typedIRRecoverCallable(t)&&!sliceIndexes.value(f,v.ID)&&!typedIRRecoverInterfaceFrameType(data,v.ID)&&
          (projection==nil||projection.errorValue!=v.ID||t==nil||!types.Identical(t,types.Universe.Lookup("error").Type()))){return nil}
    }
    place:=func(id IRPlaceID)(IRPlace,bool){
       if id==0||int(id)>=len(f.Places){return IRPlace{},false}
       x:=f.Places[id]
       if sliceIndexes.place(f,id){return x,x.ID==id&&x.Kind==IRPlaceIndex}
       if typedIRRecoverInterfaceFramePlace(data,x){return x,x.ID==id&&x.Kind==IRPlaceIndex}
       if x.ID!=id||x.Parent!=0||x.Base!=0||x.Index!=0||len(x.Field)!=0{return IRPlace{},false}
       if x.Kind==IRPlaceBlank{return x,x.Symbol==0}
       if x.Kind!=IRPlaceSymbol||x.Symbol==0||int(x.Symbol)>=len(p.Symbols){return IRPlace{},false}
       row:=p.Symbols[x.Symbol]
       return x,row.Kind==IRSymbolVar&&!row.External&&typedIRRecoverSame(p,row.Type,x.Type)&&(locals[x.Symbol]||row.Global&&(typedIRRecoverScalar(typ(row.Type))||sliceIndexes!=nil&&x.Symbol==sliceIndexes.global&&x.Type==sliceIndexes.typ))
    }
    stage="physical local/global place roster"
    for j,x:=range f.Places{if j!=0{if _,ok:=place(x.ID);!ok||x.ID!=IRPlaceID(j){return nil}}}
    defs:=map[IRValueID]typedIRRecoverSite{}
    uses:=map[IRValueID][]typedIRRecoverSite{}
    for _,block:=range f.Blocks[1:]{
       stage="physical block/terminator"
       observedBlock,observedIndex=block.ID,-1
       if block.ID==0||int(block.ID)>=len(f.Blocks){return nil}
       switch block.Term.Kind{
       case IRJump,IRUnreachable:
          if len(block.Term.Inputs)!=0{return nil}
       case IRReturn:
          if len(block.Term.Inputs)!=0||block.Term.UseResultSlots||len(block.Term.Targets)!=0{return nil}
       case IRBranch:
          if len(block.Term.Inputs)!=1||!typedIRRecoverScalar(valueType(block.Term.Inputs[0])){return nil}
          uses[block.Term.Inputs[0]]=append(uses[block.Term.Inputs[0]],typedIRRecoverSite{f,block.ID,-1})
       default:return nil
       }
       for j,i:=range block.Instrs{
          stage="physical instruction metadata/definitions/uses"
          observedIndex=j
          k:=typedIRRecoverSite{f,block.ID,j}
          // Only the independently checked exact direct two-index view
          // may carry source bound metadata in this recovery plan.
          viewBits:=false
          if sliceIndexes!=nil&&i.Op==IRSliceView{_,viewBits=sliceIndexes.views[k]}
          projectionCall:=projection!=nil&&k==projection.errorCall&&reflect.DeepEqual(i,projection.errorCallOp)
          missingConsumer:=false
          if data!=nil&&len(data.traps)==1&&i.Op==IRCallInterface&&i.Receiver==IRReceiverInterface&&typedIRRecoverInterfaceFrameOperation(p,data,k,i){
             for _,trap:=range data.traps{missingConsumer=trap!=nil&&trap.kind==typedIRRecoverInterfaceMissingMethod}
          }
          if len(i.SelectCases)!=0||i.SelectDefault||i.Receiver!=IRReceiverNone&&!projectionCall&&!missingConsumer||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.Spread||i.Ellipsis||len(i.CompositeKeys)!=0||i.BoundMask!=0&&!viewBits{return nil}
          for _,v:=range i.Results{if valueType(v)==nil{return nil};if _,exists:=defs[v];exists{return nil};defs[v]=k}
          for _,v:=range i.Inputs{if valueType(v)==nil{return nil};uses[v]=append(uses[v],k)}
          if i.Callee!=0{if valueType(i.Callee)==nil{return nil};uses[i.Callee]=append(uses[i.Callee],k)}
          for _,id:=range i.Places{if _,ok:=place(id);!ok{return nil}}
          if i.Symbol!=0&&int(i.Symbol)>=len(p.Symbols){return nil}
          scalar:=func(vs []IRValueID)bool{for _,v:=range vs{if !typedIRRecoverScalar(valueType(v)){return false}};return true}
          stage="physical instruction opcode/source receipt"
          if data!=nil{
             if _,owned:=data.operations[k];owned{
                if !typedIRRecoverInterfaceFrameOperation(p,data,k,i){return nil}
                // All exact special source/physical uses and any
                // ordinary finite data operations were checked in
                // the independent data receipt. Its marked ordinary
                // operations retain the existing renderer.
                continue
             }
          }
          switch i.Op{
          case IRConst:
             if len(i.Results)!=1||!scalar(i.Results)||i.Constant==nil||len(i.Inputs)!=0{return nil}
          case IRDeclare,IRZero:
             if len(i.Inputs)!=0||i.Callee!=0{return nil}
          case IRLoad:
             if len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0{return nil}
             pl,_:=place(i.Places[0])
             if sliceIndexes!=nil{
                if _,ok:=sliceIndexes.sites[k];ok{frame.sliceIndexSites=append(frame.sliceIndexSites,k);continue}
                if sliceIndexes.headerSites[k]{continue}
             }
             if pl.Kind!=IRPlaceSymbol||!typedIRRecoverSame(p,pl.Type,f.Values[i.Results[0]].Type){return nil}
          case IRSliceView:
             if sliceIndexes==nil{return nil}
             if _,ok:=sliceIndexes.views[k];!ok{return nil}
             frame.sliceViewSites=append(frame.sliceViewSites,k)
          case IRLen,IRCap:
             if sliceIndexes==nil{return nil}
             if _,ok:=sliceIndexes.observations[k];!ok{return nil}
          case IRMake:
             if sliceIndexes==nil||sliceIndexes.makeSite!=k{return nil}
          case IRStore:
             if len(i.Places)!=len(i.Inputs)||len(i.Results)!=0{return nil}
             if sliceIndexes!=nil&&sliceIndexes.storeSite==k{continue}
             for n,id:=range i.Places{
                pl,_:=place(id);t:=valueType(i.Inputs[n])
                if pl.Kind==IRPlaceIndex||sliceIndexes!=nil&&pl.Symbol==sliceIndexes.global{return nil}
                if pl.Kind==IRPlaceBlank{if !typedIRRecoverScalar(t){return nil};continue}
                if !typedIRRecoverSame(p,pl.Type,f.Values[i.Inputs[n]].Type){return nil}
             }
          case IRUnary:
             if len(i.Inputs)!=1||len(i.Results)!=1||!scalar(i.Inputs)||!scalar(i.Results){return nil}
             switch i.Token{case token.ADD,token.SUB,token.NOT,token.XOR:default:return nil}
          case IRBinary:
             if len(i.Inputs)!=2||len(i.Results)!=1||!scalar(i.Inputs)||!scalar(i.Results){return nil}
             switch i.Token{case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT,token.LAND,token.LOR,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:
             case token.QUO,token.REM:
                if !typedIRRecoverIntegerDivision(p,k,i){return nil}
                frame.divisionSites=append(frame.divisionSites,k);s.divisions[k]=typedIRRecoverCopiedInstruction(i)
             case token.SHL,token.SHR:
                if !typedIRRecoverSignedShift(p,k,i){return nil}
                frame.shiftSites=append(frame.shiftSites,k);s.shifts[k]=typedIRRecoverCopiedInstruction(i)
             default:return nil}
          case IRConvert:
             if len(i.Inputs)!=1||len(i.Results)!=1||!scalar(i.Inputs)||!scalar(i.Results)||!types.ConvertibleTo(valueType(i.Inputs[0]),valueType(i.Results[0])){return nil}
          case IRIsNil:
             if len(i.Inputs)!=1||len(i.Results)!=1||!scalar(i.Results)||(i.Token!=token.EQL&&i.Token!=token.NEQ)||
                (!typedIRRecoveryObservationType(valueType(i.Inputs[0]))&&!typedIRRecoverCallable(valueType(i.Inputs[0]))){return nil}
          case IRTypeAssert:
             if projection==nil||k!=projection.assertion||!reflect.DeepEqual(i,projection.assertionOp){return nil}
          case IRCallInterface:
             if !projectionCall{return nil}
          case IRFuncRef:
             if f.InitOwner||len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1||!typedIRRecoverCallable(valueType(i.Results[0]))||i.Callee!=0||i.Closure!=0{return nil}
             target,sig,err:=typedIRWorkerLocalFuncRef(q.familyBindings,f,i)
             if err!=nil||target==nil||!typedIRRecoverCallable(sig)||target.Instance!=i.Instance||target.Closure!=0||target.Decl==nil||len(target.Params)!=0||len(target.Results)!=0{return nil}
             if s.formals!=nil{if _,owned:=s.formals.formations[k];owned{continue}}
             frame.funcTargets=append(frame.funcTargets,target)
          case IRMakeClosure:
             if f.InitOwner||len(i.Results)!=1||!typedIRRecoverCallable(valueType(i.Results[0])){return nil}
             if s.formals.ordinaryCapturedFormation(p,k,i)||s.formals.ordinaryLiteralFormation(p,k,i){
                // The actual terminal invocation edge is recorded by
                // the existing formal call census. An ordinary
                // transferred Func is not a deferred RecoveryLiteral.
                continue
             }
          case IRCall:
             if i.Callee!=0{
                if f.InitOwner||i.Symbol!=0||len(i.Places)!=0||len(i.Inputs)!=0||len(i.Results)!=0||
                   !typedIRRecoverCallable(valueType(i.Callee))||!typedIRRecoverOrdinaryIndirectSource(p,q,f,i){return nil}
                if s.formals!=nil{if _,owned:=s.formals.calls[k];owned{
                   frame.calls=append(frame.calls,s.formals.targets[f]...)
                   continue // exact nonnil formal transfer, not a nil signal
                }}
                frame.callNilSites=append(frame.callNilSites,k);s.nilCalls[k]=typedIRRecoverCopiedInstruction(i)
                // Exact source and actual producer are joined again after
                // the full frame def/use census below.
                continue
             }
             if i.Symbol==0||len(i.Places)!=0{return nil}
             sym:=p.Symbols[i.Symbol]
             if sym.Kind==IRSymbolBuiltin{
                if sym.Object!=types.Universe.Lookup(sym.Name)||!typedIRRecoverBuiltinSource(p,f,i,sym.Object){return nil}
                switch sym.Name{
                case "print","println":
                   if sliceIndexes!=nil{
                      if print,ok:=sliceIndexes.trapPrints[k];ok{
                         if sym.Name!="println"||len(i.Inputs)!=1||len(i.Results)!=0||!reflect.DeepEqual(print,i){return nil}
                         continue // exact sole consumer of an independently definitely-faulting view
                      }
                   }
                   if !scalar(i.Inputs)||len(i.Results)!=0{return nil}
                case "recover":
                   if len(i.Inputs)!=0||len(i.Results)>1||len(i.Results)==1&&!typedIRRecoveryObservationType(valueType(i.Results[0]))||f.InitOwner{return nil}
                   frame.recoverSites=append(frame.recoverSites,k);s.recoverCalls[k]=typedIRRecoverCopiedInstruction(i)
                case "panic":
                   if f.InitOwner||len(i.Inputs)!=1||len(i.Results)!=0||
                      (!types.Identical(valueType(i.Inputs[0]),types.Typ[types.String])&&!types.Identical(valueType(i.Inputs[0]),types.Typ[types.UntypedString])){return nil}
                   frame.panicSites=append(frame.panicSites,k);s.panicCalls[k]=typedIRRecoverCopiedInstruction(i)
                default:return nil
                }
             }else{
                if site:=indexSites[k];site!=nil{
                   if f.InitOwner||len(i.Inputs)!=2||len(i.Results)>1||!scalar(i.Inputs)||!scalar(i.Results)||
                      !reflect.DeepEqual(site.instruction,i){return nil}
                   // The already authenticated provider's immutable raw
                   // byte scan has no source panic or local call edge.
                   delete(indexSites,k)
                   continue
                }
                if s.transparent!=nil&&s.transparent.transfers[k]!=nil{
                   edge:=s.transparent.transfers[k]
                   if !transferCaller||edge.target==nil||!reflect.DeepEqual(edge.call,i)||!typedIRRecoverExactInstruction(p,k,i){return nil}
                   frame.calls=append(frame.calls,edge.target)
                   continue
                }
                target:=typedIRRecoverDirect(p,q,f,i);if target==nil||f.InitOwner{return nil}
                frame.calls=append(frame.calls,target)
             }
          case IRDefer:
             if f.InitOwner||len(i.Results)!=0||len(i.Places)!=0{return nil}
             frame.defers++;s.defers[k]=typedIRRecoverCopiedInstruction(i)
             if i.Callee==0{
                target:=typedIRRecoverDirect(p,q,f,i);if target==nil{return nil}
                frame.callbacks=append(frame.callbacks,target)
             }else{
                if i.Symbol!=0||len(i.Inputs)!=0||!typedIRRecoverCallable(valueType(i.Callee)){return nil}
                // Resolve the exact producer after the complete frame census.
             }
          default:return nil
          }
       }
    }
    stage="complete physical definition roster"
    observedBlock,observedIndex=0,-1
    for j,v:=range f.Values{if j!=0{if _,ok:=defs[v.ID];!ok{return nil}}}
    stage="indirect deferred literal or nil-call formation"
    for _,block:=range f.Blocks[1:]{for j,d:=range block.Instrs{
       if d.Op!=IRDefer||d.Callee==0{continue}
       observedBlock,observedIndex=block.ID,j
       reg:=typedIRRecoverSite{f,block.ID,j};form,ok:=defs[d.Callee];if !ok{return nil}
       i:=f.Blocks[form.block].Instrs[form.index]
       if i.Op==IRMakeClosure{
          if len(uses[d.Callee])!=1||uses[d.Callee][0]!=reg{return nil}
          l,ok:=typedIRRecoverLiteralBinding(p,q,f,form,reg,i,d);if !ok{return nil}
          if _,exists:=s.literals[l.target];exists{return nil}
          s.literals[l.target]=l;s.formations[form]=l;s.registrations[reg]=l
          if s.literalValues[f]==nil{s.literalValues[f]=map[IRValueID]bool{}}
          s.literalValues[f][l.value]=true;frame.literals=append(frame.literals,l.target)
       }else{
          if i.Op!=IRLoad&&i.Op!=IRZero&&i.Op!=IRFuncRef{return nil}
          source:=typedIRRecoverSourceCall(p,f,d,true)
          if source==nil||len(source.Args)!=0||source.Ellipsis.IsValid(){return nil}
          ref,ok:=q.familyBindings.Graph.Resolve(f.Instance,source.Fun)
          if !ok||ref.Kind!=typedIRIndirectFunction||!typedIRRecoverCallable(ref.Signature){return nil}
          frame.nilSites=append(frame.nilSites,reg)
       }
    }}
    stage="ordinary indirect nil-call source"
    for _,call:=range frame.callNilSites{
       observedBlock,observedIndex=call.block,call.index
       d:=f.Blocks[call.block].Instrs[call.index]
       form,ok:=defs[d.Callee];if !ok||form.owner!=f{return nil}
       i:=f.Blocks[form.block].Instrs[form.index]
       if i.Op!=IRLoad&&i.Op!=IRZero&&i.Op!=IRFuncRef{return nil}
       if form.block==call.block&&form.index>=call.index{return nil}
       if !typedIRRecoverOrdinaryIndirectSource(p,q,f,d){return nil}
    }
    // No literal formation can be used in an ordinary callable slot.
    stage="complete literal formation census"
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{if i.Op==IRMakeClosure{
       site:=typedIRRecoverSite{f,block.ID,j}
       if _,ok:=s.formations[site];!ok&&!s.formals.ordinaryCapturedFormation(p,site,i)&&!s.formals.ordinaryLiteralFormation(p,site,i){return nil}
    }}}
 }
 observedFrame,observedBlock,observedIndex=0,0,-1
 stage="complete stock provider use census"
 if len(indexSites)!=0{return nil}
 stage="whole named callback source/registration contexts"
 if !typedIRRecoverNamedContexts(p,q,s,frames,pendingErrorProjections){return nil}
 stage="closed named runtime-error owner/projection grants"
 // The existing named error-projection grant must not be weakened.
 // The distinct known missing-method marker has no projection at all:
 // it is observed only through an independently proved direct literal
 // recovery on the finite nonnil callable owner. Every old interface
 // trap kind still travels through its original named projection gate.
 missingLiteralOnly:=func()bool{
    if s.formals==nil||len(pendingErrorProjections)!=0||len(s.named)!=0||len(s.namedRegistrations)!=0||
       len(s.errorProjections)!=0||len(s.interfaceFrames)==0||len(s.interfaceTrapSites)!=len(s.interfaceFrames){return false}
    for target,data:=range s.interfaceFrames{
       if data==nil||data.owner!=target||frames[target]==nil||len(data.traps)!=1{return false}
       for site,trap:=range data.traps{
          if site.owner!=target||trap==nil||trap.kind!=typedIRRecoverInterfaceMissingMethod||trap.missing==nil||s.interfaceTrapSites[site]!=trap{return false}
       }
       selected:=false
       for owner,targets:=range s.formals.targets{for _,actual:=range targets{
          if actual!=target{continue}
          selected=true
          frame:=frames[owner]
          if frame==nil||frame.defers!=1||len(frame.callbacks)!=0||len(frame.literals)!=1{return false}
          literal:=frame.literals[0]
          bound,ok:=s.literals[literal]
          if !ok||bound.target!=literal||bound.registration.owner!=owner||
             s.registrations[bound.registration]!=bound||frames[literal]==nil||len(frames[literal].recoverSites)!=1{return false}
       }}
       if !selected{return false}
    }
    return true
 }()
 if !missingLiteralOnly&&!typedIRRecoverGrantErrorProjections(p,s,frames,pendingErrorProjections){return nil}
 stage="closed recovery-transparent ordinary interface transfer/leaf scope"
 if s.transparent!=nil&&!s.transparent.closed(s,frames,pendingErrorProjections){return nil}
 // All closure shells belong to one exact nonescaping literal formation;
 // all ordinary directly deferred/formed nil-capable targets are verified
 // trap-free and have no recover access or their own defer queue.
 stage="complete ordinary deferred target and literal ownership"
 for f,a:=range frames{
    observedFrame=f.Symbol
    if f.Closure!=0{
       if _,ok:=s.literals[f];!ok{
          captured:=s.formals.capturedFrame(f)
          if (captured==nil||captured.target!=f)&&!s.formals.ordinaryLiteralTarget(f){return nil}
       }
    }
    for _,target:=range append(append([]*IRFunction(nil),a.callbacks...),a.funcTargets...){
       b:=frames[target];if b==nil||len(b.recoverSites)!=0&&!s.named[target]||b.defers!=0{return nil}
    }
    if _,literal:=s.literals[f];literal&&(a.defers!=0||len(a.callNilSites)!=0){return nil}
 }
 // Conservative acyclic complete invocation graph, propagating explicit
 // source panic and nil-deferred callback possibilities. Unknown dynamic
 // calls and other source traps have already been excluded.
 active,done,may:=map[*IRFunction]bool{},map[*IRFunction]bool{},map[*IRFunction]bool{}
 var walk func(*IRFunction)bool
 walk=func(f *IRFunction)bool{
    if active[f]||frames[f]==nil{return false}
    if done[f]{return true};active[f]=true;a:=frames[f]
    v:=a.transparentTrap||len(a.panicSites)!=0||len(a.divisionSites)!=0||len(a.shiftSites)!=0||len(a.sliceIndexSites)!=0||len(a.sliceViewSites)!=0||len(a.interfaceTrapSites)!=0||len(a.nilSites)!=0||len(a.callNilSites)!=0
    edges:=append(append(append(append([]*IRFunction(nil),a.calls...),a.callbacks...),a.literals...),a.funcTargets...)
    for _,x:=range edges{if !walk(x){return false};v=v||may[x]}
    delete(active,f);done[f]=true;may[f]=v;return true
 }
 stage="complete acyclic invocation/trap graph"
 for f:=range frames{observedFrame=f.Symbol;if !walk(f){return nil}}
 observedFrame=0
 // A recovered panic replaced by a fresh literal can retain the older
 // panic in the fatal runtime transcript. Go separately detects re-panic
 // by actual interface representation identity, not by string bytes.
 // This profile cannot reconstruct that identity; prove distinct checked
 // constant strings for all potential chained markers and no reentered
 // replacement registration. Nil-call markers are a different Go type.
 stage="literal replacement registration/once-only proof"
 replacement:=false
 for f,literal:=range s.literals{
    if len(frames[f].panicSites)==0{continue}
    replacement=true
    if typedIRRecoverBlockReentered(literal.registration.owner,literal.registration.block){return nil}
 }
 // The bounded arithmetic scope never combines with nil-call simulation
 // or replacement from a directly deferred literal. Ordinary named
 // deferred callbacks and their callees are trap-free; the separately
 // source/queue-proved error observer may begin its own fresh string
 // guard only after direct recovery consumed a runtime error (or none).
 stage="bounded arithmetic profile/startup exclusions"
 if len(s.divisions)!=0||len(s.shifts)!=0{
    // An explicit init could also reach a guarded trap transitively before
    // the ordinary recovery context is established. No such startup
    // graph is granted by this first bounded arithmetic profile.
    for _,pkg:=range p.Packages[1:]{if len(pkg.InitFuncs)!=0{return nil}}
    if replacement||len(s.literals)!=0||len(s.nilCalls)!=0{return nil}
    for _,a:=range frames{if len(a.nilSites)!=0{return nil}}
 }
 stage="bounded negative shift SDK/profile"
 if len(s.shifts)!=0{
    // This separate signed shift profile adds only its own typed Go
    // panic class. Reuse the actual pinned runtime panicshift source
    // identity; do not mix other language panic kinds here.
    if len(s.divisions)!=0||len(s.panicCalls)!=0&&!s.errorGuardPanicsOnly()||len(p.Packages)!=2||!typedIRNegativeShiftSDK(p){return nil}
    pkg:=p.SourcePackage(1)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Type.Imports())!=0||len(pkg.Info.InitOrder)!=0||len(p.Packages[1].InitOrder)!=0{return nil}
 }
 stage="bounded slice index/view profile"
 if sliceIndexes!=nil{
    if replacement||len(s.shifts)!=0||len(s.literals)!=0||len(s.nilCalls)!=0{return nil}
    for _,a:=range frames{if len(a.nilSites)!=0{return nil}}
    if len(s.divisions)!=0||sliceIndexes.interfaceMakes!=nil||len(sliceIndexes.trapPrints)!=0{
       stage="bounded mixed direct named language trap owners"
       if !typedIRRecoverMixedNamedTrapOwners(p,s,frames){return nil}
    }
 }
 stage="distinct literal replacement markers"
 if replacement{
    values:=map[string]bool{}
    for site,i:=range s.panicCalls{
       call:=typedIRRecoverSourceCall(p,site.owner,i,false)
       pkg:=p.SourcePackage(site.owner.Package)
       if call==nil||pkg==nil||pkg.Info==nil||len(call.Args)!=1{return nil}
       tv,ok:=pkg.Info.Types[call.Args[0]]
       if !ok||tv.Value==nil||tv.Value.Kind()!=constant.String{return nil}
       str:=constant.StringVal(tv.Value)
       if values[str]{return nil};values[str]=true
    }
 }
 stage="callback/callee trap and registration restrictions"
 for f,a:=range frames{
    observedFrame=f.Symbol
    for _,target:=range a.callbacks{if may[target]&&!s.errorGuardCallback(f,target){return nil}}
    for _,target:=range a.funcTargets{if may[target]{return nil}}
    if s.errorProjections[f]!=nil{
       for _,target:=range a.calls{if may[target]{return nil}}
    }
    if _,literal:=s.literals[f];literal{
       for _,target:=range a.calls{if may[target]{return nil}}
       for _,panicSite:=range a.panicSites{
          dominated:=false
          for _,recoverSite:=range a.recoverSites{if typedIRRecoverDominates(f,recoverSite,panicSite){dominated=true}}
          if !dominated{return nil}
       }
    }
    if len(a.nilSites)!=0{
       if len(a.nilSites)!=1||typedIRRecoverBlockReentered(f,a.nilSites[0].block)||len(a.panicSites)!=0{return nil}
       for _,target:=range append(append([]*IRFunction(nil),a.calls...),a.literals...){if may[target]{return nil}}
    }
    if len(a.callNilSites)!=0{
       if len(a.callNilSites)!=1||typedIRRecoverBlockReentered(f,a.callNilSites[0].block)||
          len(a.nilSites)!=0||len(a.panicSites)!=0{return nil}
       for _,target:=range a.calls{if may[target]{return nil}}
       // The directly deferred literal may contain a conditional
       // assertion panic after recover. Only the bounded actual
       // signal interpreter may prove that branch unreachable or
       // that no signal escapes the completed recovery.
    }
 }
 stage="closed ordinary captured formal/real defer observer transaction"
 if !s.formals.capturedClosed(s,frames,pendingErrorProjections)||!s.formals.ordinaryLiteralClosed(s,frames,pendingErrorProjections){return nil}
 stage="closed nonnil callable formal profile"
 if s.formals==nil{for _,trap:=range s.interfaceTrapSites{if trap.kind==typedIRRecoverInterfaceMissingMethod{return nil}}}
 if s.formals!=nil{
    if len(s.nilCalls)!=0||len(s.divisions)!=0||len(s.shifts)!=0||len(s.errorProjections)!=0{return nil}
    // Only the distinct known missing-method marker in an actual
    // selected nonnil formal target composes with this callable profile.
    // All earlier interface assertion/equality/map trap classes stay out.
    for owner,data:=range s.interfaceFrames{
       if data==nil||len(data.traps)!=1{return nil}
       selected:=false
       for _,targets:=range s.formals.targets{for _,target:=range targets{if target==owner{selected=true}}}
       if !selected{return nil}
       for site,trap:=range data.traps{
          if trap==nil||trap.kind!=typedIRRecoverInterfaceMissingMethod||trap.missing==nil||s.interfaceTrapSites[site]!=trap{return nil}
          method:=false
          for _,leaf:=range s.constantReceivers{if leaf.origin==trap.missing.concreteMethod{method=true}}
          // The wrong-signature concrete method does not need a body
          // when its method key is not actually demanded. A materialized
          // ordinary method remains separately sealed; no new demand.
          if q.demanded[trap.missing.sourceKey]&&!method{return nil}
       }
    }
    if len(s.interfaceTrapSites)!=len(s.interfaceFrames)||len(s.constantReceivers)!=0&&len(s.interfaceFrames)==0{return nil}
    for _,a:=range frames{if len(a.nilSites)!=0||len(a.callNilSites)!=0{return nil}}
    if !s.formals.current(p,q){return nil}
 }
 stage="whole nil-signal safety"
 observedFrame,observedBlock,observedIndex=0,0,-1
 if !typedIRRecoverNilSignalSafe(p,q,s,frames){return nil}
 return s
}


func(e irRustEmitter) recoverInstruction(i IRInstr)(string,bool,error){
 s:=e.recoverPlan
 if s==nil{return "",false,nil}
 bad:=func()(string,bool,error){return "",true,fmt.Errorf("different prepared bounded recover instruction")}
 if s.program!=e.p||e.fn==nil||e.p.Function(e.fn.Symbol)!=e.fn{return bad()}
 k:=s.site(e)
 if s.transparent!=nil&&s.transparent.ordinary(e.fn){
    // Rejoin actual whole source/physical transfer and leaf receipts,
    // including any copied local slot, def/use, call or result change.
    if !s.transparent.current(e.p,e.interfaces){return bad()}
    if leaf:=s.transparent.leaves[e.fn];leaf!=nil&&leaf.site==k{
       code,err:=e.recoverTransparentAssertion(s.transparent,k,i)
       return code,true,err
    }
 }
 if leaf:=s.constantReceivers[e.fn];leaf!=nil&&!leaf.current(e.p,e.interfaces){return bad()}
 if s.combinedInit!=nil&&!s.combinedInit.matches(e.p,e.interfaces){return bad()}
 if s.formals.site(k)&&!s.formals.current(e.p,e.interfaces){return bad()}
 // Exact nonnil formal formations/transfers/calls retain ordinary
 // callable emission; the target's existing Go panic marker unwinds
 // through the same generated callable ABI.
 if s.errorProjectionSites[k]!=nil{
    code,err:=e.recoverErrorObservationInstruction(k,i)
    return code,true,err
 }
 if s.interfaceTrapSites[k]!=nil{
    if receipt:=e.recoverInterfaceEmission;receipt!=nil{
       if !receipt.consume(e.p,e.interfaces,s,k,i){return bad()}
    }else if !typedIRRecoverInterfaceTrapCurrentObserved(e.p,e.interfaces,s,k,i,e.recoverInterfaceBuilds){return bad()}
    code,err:=e.recoverInterfaceTrapInstruction(k,i)
    return code,true,err
 }
 if s.sliceIndexes!=nil{
   if _,ok:=s.sliceIndexes.trapPrints[k];ok{
      if !s.sliceIndexes.matchesTrapPrint(e.p,k,i){return bad()}
      return "unreachable!(\"verified Go slice view did not trap\");\n",true,nil
   }
   if _,ok:=s.sliceIndexes.observations[k];ok{
      if !s.sliceIndexes.matchesView(e.p,k,i,true){return bad()}
      return "",false,nil // ordinary len/cap on the exact checked view
   }
   if _,ok:=s.sliceIndexes.views[k];ok{
      if !s.sliceIndexes.matchesView(e.p,k,i,false){return bad()}
      base:="("+e.value(i.Inputs[0])+")"
      lo,hi:="0i64",base+".len()";offset:=1
      if i.BoundMask&1!=0{v,err:=e.memoryIndex(i.Inputs[offset]);if err!=nil{return "",true,err};lo=v;offset++}
      if i.BoundMask&2!=0{v,err:=e.memoryIndex(i.Inputs[offset]);if err!=nil{return "",true,err};hi=v}
      view,handled,err:=e.memorySliceView(i);if err!=nil{return "",true,err};if !handled{return bad()}
      // Go's actual two-index slice checks high against capacity first,
      // then low against high. Omitted high samples the live length.
      return "{ let go_recover_low = "+lo+"; let go_recover_high = "+hi+"; let go_recover_cap = "+base+".cap(); "+e.value(i.Results[0])+" = if go_recover_high < 0 || go_recover_high > go_recover_cap { crate::go_recover::recover_slice_high_out_of_range(go_recover_high, go_recover_cap) } else if go_recover_low < 0 || go_recover_low > go_recover_high { crate::go_recover::recover_slice_low_out_of_range(go_recover_low, go_recover_high) } else { "+view+" }; }\n",true,nil
   }
   if old,ok:=s.sliceIndexes.sites[k];ok{
      if !s.sliceIndexes.matches(e.p,k,i){return bad()}
      idx,err:=e.memoryIndex(old.place.Index);if err!=nil{return "",true,err}
      value,handled,err:=e.memoryPlaceLoad(old.place.ID);if err!=nil{return "",true,err};if !handled{return bad()}
      length:="("+e.value(old.place.Base)+").len()"
      return "{ let go_recover_index = "+idx+"; let go_recover_len = "+length+"; "+e.value(i.Results[0])+" = if go_recover_index < 0 || go_recover_index >= go_recover_len { crate::go_recover::recover_slice_index_out_of_range(go_recover_index, go_recover_len) } else { "+value+" }; }\n",true,nil
   }
 }
 if old,ok:=s.divisions[k];ok{
    if !reflect.DeepEqual(old,i)||!typedIRRecoverIntegerDivision(e.p,k,i){return bad()}
    expr,err:=e.binary(i.Token,i.Inputs[0],i.Inputs[1]);if err!=nil{return "",true,err}
    return e.value(i.Results[0])+" = if "+e.value(i.Inputs[1])+" == 0 { crate::go_recover::recover_integer_divide_by_zero() } else { "+expr+" };\n",true,nil
 }
 if old,ok:=s.shifts[k];ok{
    if !reflect.DeepEqual(old,i)||!typedIRRecoverSignedShift(e.p,k,i){return bad()}
    leftType,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",true,err}
    expr,err:=e.integerShiftNonnegative(i.Token,leftType,e.value(i.Inputs[0]),e.value(i.Inputs[1]));if err!=nil{return "",true,err}
    return e.value(i.Results[0])+" = if "+e.value(i.Inputs[1])+" < 0 { crate::go_recover::recover_negative_shift() } else { "+expr+" };\n",true,nil
 }
 if literal,ok:=s.formations[k];ok&&i.Op==IRMakeClosure{
    if !typedIRRecoverExactInstruction(e.p,k,i)||len(i.Results)!=1||i.Results[0]!=literal.value{return bad()}
    return e.value(literal.value)+" = crate::go_recover::RecoveryLiteral::formed();\n",true,nil
 }
 if old,ok:=s.nilCalls[k];ok&&i.Op==IRCall{
    if !reflect.DeepEqual(old,i)||!typedIRRecoverExactInstruction(e.p,k,i)||
       !typedIRRecoverOrdinaryIndirectSource(e.p,e.interfaces,e.fn,i){return bad()}
    id,err:=e.valueType(i.Callee);if err!=nil||!typedIRRecoverCallable(e.p.Types[id].Go){return bad()}
    return "let _ = "+e.value(i.Callee)+".call_or((), crate::go_recover::recover_nil_call);\n",true,nil
 }
 if old,ok:=s.recoverCalls[k];ok&&i.Op==IRCall{
    if !reflect.DeepEqual(old,i)||!typedIRRecoverExactInstruction(e.p,k,i){return bad()}
    expr:="crate::go_recover::observe_no_recovery()"
    if s.directContext(e.fn){expr="crate::go_recover::observe_recovery(go_recovery)"}
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
 }
 if old,ok:=s.panicCalls[k];ok&&i.Op==IRCall{
    if !reflect.DeepEqual(old,i)||!typedIRRecoverExactInstruction(e.p,k,i){return bad()}
    return "crate::go_recover::recover_string_panic("+e.value(i.Inputs[0])+".clone());\n",true,nil
 }
 if i.Op==IRIsNil&&len(i.Inputs)==1{
    id,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",true,err}
    if s.observation(e,id){
       if !typedIRRecoverExactInstruction(e.p,k,i)||len(i.Results)!=1||(i.Token!=token.EQL&&i.Token!=token.NEQ){return bad()}
       expr:=e.value(i.Inputs[0])+".is_nil()";if i.Token==token.NEQ{expr="!"+expr}
       return e.value(i.Results[0])+" = "+expr+";\n",true,nil
    }
 }
 return "",false,nil
}

func(e irRustEmitter) recoverDeferredCall(i IRInstr)(string,error){
 s:=e.recoverPlan
 if s==nil||s.program!=e.p||e.fn==nil{return "",irUnsupported(i.Span,"different prepared recovery defer owner")}
 k:=s.site(e);old,ok:=s.defers[k]
 if !ok||!reflect.DeepEqual(old,i)||!typedIRRecoverExactInstruction(e.p,k,i){return "",irUnsupported(i.Span,"different prepared recovery defer registration")}
 if literal,ok:=s.registrations[k];ok{
    if literal.registration!=k||literal.value!=i.Callee||!s.literalValue(e.fn,literal.value)||e.p.Function(literal.target.Symbol)!=literal.target{return "",irUnsupported(i.Span,"different prepared directly deferred recovery literal")}
    return fmt.Sprintf("{ let go_formed_literal = %s; go_formed_literal.require_formed();\ngo_deferred.push(Box::new(move |go_recovery| { %s(go_recovery); }));\n}\n",e.value(i.Callee),e.symbol(literal.target.Symbol)),nil
 }
 code:=""
 permit:="_go_recovery"
 if target:=s.namedRegistrations[k];target!=nil{
    if !s.named[target]||i.Callee!=0||typedIRRecoverDirect(e.p,e.interfaces,e.fn,i)!=target{return "",irUnsupported(i.Span,"different prepared direct named recovery registration")}
    obj,ok:=e.p.Symbols[target.Symbol].Object.(*types.Func)
    if !ok||obj==nil{return "",irUnsupported(i.Span,"different actual named recovery function")}
    sig,ok:=obj.Type().(*types.Signature)
    call:=typedIRRecoverSourceCall(e.p,e.fn,i,true)
    if !ok||!typedIRRecoverNamedArguments(e.p,e.fn,k,i,call,sig){return "",irUnsupported(i.Span,"different checked sampled named recovery arguments")}
    args:=[]string{}
    for _,v:=range i.Inputs{args=append(args,e.value(v)+".clone()")}
    args=append(args,"go_recovery")
    code=e.symbol(target.Symbol)+"("+strings.Join(args,", ")+");\n"
    permit="go_recovery"
 }else if i.Callee!=0{
    id,err:=e.valueType(i.Callee);if err!=nil{return "",err}
    if !typedIRRecoverCallable(e.p.Types[id].Go)||len(i.Inputs)!=0{return "",irUnsupported(i.Span,"different prepared nil-capable deferred callable")}
    code="let _ = "+e.value(i.Callee)+".call_or((), crate::go_recover::recover_nil_call);\n"
 }else{
    if typedIRRecoverDirect(e.p,e.interfaces,e.fn,i)==nil{return "",irUnsupported(i.Span,"different prepared direct deferred callable")}
    call:=i;call.Op=IRCall
    var err error
    code,err=e.instruction(call);if err!=nil{return "",err}
 }
 out:="{\n"
 if i.Callee!=0{out+=fmt.Sprintf("let %s = %s.clone();\n",e.value(i.Callee),e.value(i.Callee))}
 seen:=map[IRValueID]bool{}
 for _,v:=range i.Inputs{if !seen[v]{seen[v]=true;out+=fmt.Sprintf("let %s = %s.clone();\n",e.value(v),e.value(v))}}
 // Ordinary callbacks have no ambient recover permission; the exact
 // bound literal or sealed named registration receives the slot.
 return out+"go_deferred.push(Box::new(move |"+permit+"| {\n"+code+"\n}));\n}\n",nil
}
