package compiler

import(
 "go/constant"
 "go/token"
 "go/types"
)

// Nil indirect dispatch may arise from a real Go signal. The ordinary
// fatal renderer cannot reconstruct its platform signal record/PC. Only
// nil-capable recovery profiles need this bounded nonescaping proof.
// Unproved values are not assigned a convenient scalar or nil identity.
type typedIRRecoverProofKind uint8
const(
 typedIRRecoverProofUnknown typedIRRecoverProofKind=iota
 typedIRRecoverProofScalar
 typedIRRecoverProofNilCallable
 typedIRRecoverProofCallable
 typedIRRecoverProofLiteral
 typedIRRecoverProofNilObservation
 typedIRRecoverProofObservation
)
type typedIRRecoverProofValue struct{
 kind typedIRRecoverProofKind
 scalar constant.Value
 target *IRFunction
}
type typedIRRecoverProofPanic struct{active,signal bool}
type typedIRRecoverProofDeferred struct{
 value typedIRRecoverProofValue
 args []typedIRRecoverProofValue
}
type typedIRRecoverNilProof struct{
 p *IRProgram
 plan *typedIRRecoverPlan
 globals map[IRSymbolID]typedIRRecoverProofValue
 budget int
}

func typedIRRecoverProofConstant(p *IRProgram,t types.Type,v constant.Value)typedIRRecoverProofValue{
 unknown:=typedIRRecoverProofValue{}
 if t==nil||v==nil{return unknown}
 b,ok:=types.Unalias(t).Underlying().(*types.Basic);if !ok{return unknown}
 info:=b.Info()
 switch{
 case info&types.IsBoolean!=0:
  if v.Kind()!=constant.Bool{return unknown}
 case info&types.IsString!=0:
  if v.Kind()!=constant.String{return unknown}
 case info&types.IsInteger!=0:
  if v.Kind()!=constant.Int{return unknown}
  bits,unsigned:=0,false
  switch b.Kind(){
  case types.Int,types.UntypedInt:bits=p.IntBits
  case types.UntypedRune:bits=32
  case types.Int8:bits=8
  case types.Int16:bits=16
  case types.Int32:bits=32
  case types.Int64:bits=64
  case types.Uint:bits=p.IntBits;unsigned=true
  case types.Uint8:bits=8;unsigned=true
  case types.Uint16:bits=16;unsigned=true
  case types.Uint32:bits=32;unsigned=true
  case types.Uint64:bits=64;unsigned=true
  default:return unknown
  }
  if bits<=0||bits>64{return unknown}
  if unsigned{
   n,exact:=constant.Uint64Val(v);if !exact||bits<64&&n>=uint64(1)<<bits{return unknown}
  }else{
   n,exact:=constant.Int64Val(v)
   if !exact||bits<64&&(n < -(int64(1)<<(bits-1))||n>=(int64(1)<<(bits-1))){return unknown}
  }
 default:return unknown
 }
 return typedIRRecoverProofValue{kind:typedIRRecoverProofScalar,scalar:v}
}
func typedIRRecoverProofZero(p *IRProgram,t types.Type)typedIRRecoverProofValue{
 if typedIRRecoveryObservationType(t){return typedIRRecoverProofValue{kind:typedIRRecoverProofNilObservation}}
 if typedIRRecoverCallable(t){return typedIRRecoverProofValue{kind:typedIRRecoverProofNilCallable}}
 if t==nil{return typedIRRecoverProofValue{}}
 b,ok:=types.Unalias(t).Underlying().(*types.Basic);if !ok{return typedIRRecoverProofValue{}}
 switch{
 case b.Info()&types.IsBoolean!=0:return typedIRRecoverProofConstant(p,t,constant.MakeBool(false))
 case b.Info()&types.IsString!=0:return typedIRRecoverProofConstant(p,t,constant.MakeString(""))
 case b.Info()&types.IsInteger!=0:return typedIRRecoverProofConstant(p,t,constant.MakeInt64(0))
 }
 return typedIRRecoverProofValue{}
}
func typedIRRecoverProofBool(v bool)typedIRRecoverProofValue{
 return typedIRRecoverProofValue{kind:typedIRRecoverProofScalar,scalar:constant.MakeBool(v)}
}
func typedIRRecoverProofCompare(a,b typedIRRecoverProofValue,op token.Token)typedIRRecoverProofValue{
 if a.kind!=typedIRRecoverProofScalar||b.kind!=typedIRRecoverProofScalar||a.scalar==nil||b.scalar==nil||a.scalar.Kind()!=b.scalar.Kind(){return typedIRRecoverProofValue{}}
 switch op{
 case token.EQL,token.NEQ:return typedIRRecoverProofBool(constant.Compare(a.scalar,op,b.scalar))
 case token.LSS,token.LEQ,token.GTR,token.GEQ:
  if a.scalar.Kind()==constant.Int||a.scalar.Kind()==constant.String{return typedIRRecoverProofBool(constant.Compare(a.scalar,op,b.scalar))}
 case token.LAND,token.LOR:
  if a.scalar.Kind()==constant.Bool{
   x,y:=constant.BoolVal(a.scalar),constant.BoolVal(b.scalar)
   if op==token.LAND{return typedIRRecoverProofBool(x&&y)}
   return typedIRRecoverProofBool(x||y)
  }
 }
 // Do not guess overflow, target arithmetic, or unknown branch values.
 return typedIRRecoverProofValue{}
}
func(m *typedIRRecoverNilProof) spend()bool{m.budget--;return m.budget>=0}
func(m *typedIRRecoverNilProof) typ(id IRTypeID)types.Type{
 if id==0||int(id)>=len(m.p.Types){return nil};return m.p.Types[id].Go
}
func(m *typedIRRecoverNilProof) run(f *IRFunction,args []typedIRRecoverProofValue,permit *typedIRRecoverProofPanic)(typedIRRecoverProofPanic,bool){
 bad:=typedIRRecoverProofPanic{}
 if !m.spend()||f==nil||m.p.Function(f.Symbol)!=f||len(args)!=len(f.Params)||f.Entry==0||int(f.Entry)>=len(f.Blocks){return bad,false}
 if _,literal:=m.plan.literals[f];literal!=(permit!=nil){return bad,false}
 local:=map[IRSymbolID]typedIRRecoverProofValue{}
 for _,id:=range f.Locals{
  if id==0||int(id)>=len(m.p.Symbols){return bad,false}
  local[id]=typedIRRecoverProofZero(m.p,m.typ(m.p.Symbols[id].Type))
 }
 for j,id:=range f.Params{local[id]=args[j]}
 values:=map[IRValueID]typedIRRecoverProofValue{}
 place:=func(id IRPlaceID)(IRPlace,bool){
  if id==0||int(id)>=len(f.Places){return IRPlace{},false}
  pl:=f.Places[id]
  if pl.ID!=id||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return IRPlace{},false}
  if pl.Kind==IRPlaceBlank{return pl,pl.Symbol==0}
  if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(m.p.Symbols){return IRPlace{},false}
  return pl,true
 }
 slots:=func(id IRSymbolID)map[IRSymbolID]typedIRRecoverProofValue{
  if m.p.Symbols[id].Global{return m.globals};return local
 }
 var deferred []typedIRRecoverProofDeferred
 active:=typedIRRecoverProofPanic{}
 blockID:=f.Entry
 body:
 for{
  if !m.spend()||blockID==0||int(blockID)>=len(f.Blocks){return bad,false}
  block:=f.Blocks[blockID];if block.ID!=blockID{return bad,false}
  for at,i:=range block.Instrs{
   if !m.spend(){return bad,false}
   key:=typedIRRecoverSite{f,blockID,at}
   inputs:=make([]typedIRRecoverProofValue,len(i.Inputs))
   for j,id:=range i.Inputs{v,ok:=values[id];if !ok{return bad,false};inputs[j]=v}
   var result typedIRRecoverProofValue
   switch i.Op{
   case IRConst:
    if len(i.Results)!=1{return bad,false}
    result=typedIRRecoverProofConstant(m.p,m.typ(f.Values[i.Results[0]].Type),i.Constant)
   case IRZero:
    if len(i.Results)!=1{return bad,false}
    result=typedIRRecoverProofZero(m.p,m.typ(f.Values[i.Results[0]].Type))
   case IRDeclare:
    if i.Symbol==0||int(i.Symbol)>=len(m.p.Symbols)||m.p.Symbols[i.Symbol].Global{return bad,false}
    local[i.Symbol]=typedIRRecoverProofZero(m.p,m.typ(m.p.Symbols[i.Symbol].Type))
   case IRLoad:
    if len(i.Places)!=1{return bad,false}
    pl,ok:=place(i.Places[0]);if !ok||pl.Kind!=IRPlaceSymbol{return bad,false}
    result,ok=slots(pl.Symbol)[pl.Symbol];if !ok{return bad,false}
   case IRStore:
    if len(i.Places)!=len(inputs){return bad,false}
    for j,id:=range i.Places{
     pl,ok:=place(id);if !ok{return bad,false};if pl.Kind==IRPlaceBlank{continue}
     storage:=slots(pl.Symbol);if _,exists:=storage[pl.Symbol];!exists{return bad,false}
     storage[pl.Symbol]=inputs[j]
    }
   case IRConvert:
    if len(inputs)!=1||len(i.Results)!=1{return bad,false}
    if inputs[0].kind==typedIRRecoverProofScalar{result=typedIRRecoverProofConstant(m.p,m.typ(f.Values[i.Results[0]].Type),inputs[0].scalar)}
   case IRUnary:
    if len(inputs)!=1{return bad,false}
    if i.Token==token.NOT&&inputs[0].kind==typedIRRecoverProofScalar&&inputs[0].scalar.Kind()==constant.Bool{result=typedIRRecoverProofBool(!constant.BoolVal(inputs[0].scalar))}
   case IRBinary:
    if len(inputs)!=2{return bad,false}
    result=typedIRRecoverProofCompare(inputs[0],inputs[1],i.Token)
   case IRIsNil:
    if len(inputs)!=1{return bad,false}
    known,nilValue:=true,false
    switch inputs[0].kind{
    case typedIRRecoverProofNilObservation,typedIRRecoverProofNilCallable:nilValue=true
    case typedIRRecoverProofObservation,typedIRRecoverProofCallable:
    default:known=false
    }
    if known{if i.Token==token.NEQ{nilValue=!nilValue}else if i.Token!=token.EQL{return bad,false};result=typedIRRecoverProofBool(nilValue)}
   case IRFuncRef:
    target:=m.p.Function(i.Symbol)
    if target==nil||target.Instance!=i.Instance{return bad,false}
    result=typedIRRecoverProofValue{kind:typedIRRecoverProofCallable,target:target}
   case IRMakeClosure:
    literal,ok:=m.plan.formations[key];if !ok{return bad,false}
    result=typedIRRecoverProofValue{kind:typedIRRecoverProofLiteral,target:literal.target}
   case IRCall:
    if i.Callee!=0{
     old,ok:=m.plan.nilCalls[key]
     if !ok||!typedIRRecoverExactInstruction(m.p,key,old)||len(inputs)!=0||len(i.Results)!=0{return bad,false}
     value,ok:=values[i.Callee];if !ok{return bad,false}
     switch value.kind{
     case typedIRRecoverProofNilCallable:
      // Actual ordinary nil dispatch aborts the current body. Its
      // signal remains sticky until a directly deferred recovery
      // has completed normally, just as for nil deferred dispatch.
      active=typedIRRecoverProofPanic{active:true,signal:true};break body
     case typedIRRecoverProofCallable:
      if value.target==nil{return bad,false}
      next,ok:=m.run(value.target,nil,nil)
      // Only the already checked, trap-free finite callable family
      // may execute on this ordinary nonnil path.
      if !ok||next.active||next.signal{return bad,false}
     default:return bad,false
     }
     break
    }
    if i.Symbol==0||int(i.Symbol)>=len(m.p.Symbols){return bad,false}
    sym:=m.p.Symbols[i.Symbol]
    if sym.Kind==IRSymbolBuiltin{
     if sym.Object!=types.Universe.Lookup(sym.Name){return bad,false}
     switch sym.Name{
     case "print","println":
     case "recover":
      if _,ok:=m.plan.recoverCalls[key];!ok{return bad,false}
      result=typedIRRecoverProofValue{kind:typedIRRecoverProofNilObservation}
      if permit!=nil&&permit.active{
       result.kind=typedIRRecoverProofObservation
       // A signal is not cleared yet: replacement panic in this same
       // callback could escape before Go completes recovery().
       permit.active=false
      }
     case "panic":
      if _,ok:=m.plan.panicCalls[key];!ok{return bad,false}
      active=typedIRRecoverProofPanic{active:true};break body
     default:return bad,false
     }
    }else{
     target:=m.p.Function(i.Symbol)
     if target==nil||target.Instance!=i.Instance{return bad,false}
     next,ok:=m.run(target,inputs,nil);if !ok{return bad,false}
     if next.active{active=next;break body}
     if next.signal{return bad,false}
    }
   case IRDefer:
    if _,ok:=m.plan.defers[key];!ok{return bad,false}
    var value typedIRRecoverProofValue
    if i.Callee==0{
     target:=m.p.Function(i.Symbol);if target==nil||target.Instance!=i.Instance{return bad,false}
     value=typedIRRecoverProofValue{kind:typedIRRecoverProofCallable,target:target}
    }else{
     var ok bool;value,ok=values[i.Callee];if !ok{return bad,false}
     if literal,found:=m.plan.registrations[key];found{
      if value.kind!=typedIRRecoverProofLiteral||value.target!=literal.target{return bad,false}
     }else if value.kind!=typedIRRecoverProofCallable&&value.kind!=typedIRRecoverProofNilCallable{return bad,false}
    }
    deferred=append(deferred,typedIRRecoverProofDeferred{value,inputs})
   default:return bad,false
   }
   if len(i.Results)==1{values[i.Results[0]]=result}else if len(i.Results)!=0{return bad,false}
  }
  switch block.Term.Kind{
  case IRReturn:break body
  case IRJump:
   if len(block.Term.Targets)!=1{return bad,false};blockID=block.Term.Targets[0]
  case IRBranch:
   if len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2{return bad,false}
   v,ok:=values[block.Term.Inputs[0]]
   if !ok||v.kind!=typedIRRecoverProofScalar||v.scalar==nil||v.scalar.Kind()!=constant.Bool{return bad,false}
   if constant.BoolVal(v.scalar){blockID=block.Term.Targets[0]}else{blockID=block.Term.Targets[1]}
  default:return bad,false
  }
 }
 for len(deferred)!=0{
  if !m.spend(){return bad,false}
  call:=deferred[len(deferred)-1];deferred=deferred[:len(deferred)-1]
  if call.value.kind==typedIRRecoverProofNilCallable{
   if active.active{return bad,false}
   active=typedIRRecoverProofPanic{active:true,signal:true};continue
  }
  var directPermit *typedIRRecoverProofPanic
  if call.value.kind==typedIRRecoverProofLiteral{directPermit=&active}else if call.value.kind!=typedIRRecoverProofCallable{return bad,false}
  next,ok:=m.run(call.value.target,call.args,directPermit);if !ok{return bad,false}
  if next.active{
   if active.active{return bad,false}
   active=typedIRRecoverProofPanic{active:true,signal:active.signal||next.signal}
  }else if next.signal{return bad,false}
  if !active.active{
   // The directly deferred recovery completed normally; no signal
   // record survives into a later independent deferred callback.
   active.signal=false
  }
 }
 return active,true
}

func typedIRRecoverNilSignalSafe(p *IRProgram,q *typedIRInterfacePlanner,plan *typedIRRecoverPlan,frames map[*IRFunction]*typedIRRecoverFrame)bool{
 needed:=false
 for _,frame:=range frames{if len(frame.nilSites)!=0||len(frame.callNilSites)!=0{needed=true;break}}
 if !needed{return true}
 if q==nil||q.stock==nil||len(q.stock.initializationActions())!=0{return false}
 m:=&typedIRRecoverNilProof{p:p,plan:plan,globals:map[IRSymbolID]typedIRRecoverProofValue{},budget:4096}
 for _,row:=range p.Symbols[1:]{
  if row.Kind==IRSymbolVar&&row.Global{
   if row.External{return false}
   v:=typedIRRecoverProofZero(p,m.typ(row.Type));if v.kind!=typedIRRecoverProofScalar{return false}
   m.globals[row.ID]=v
  }
 }
 seen:=map[IRPackageID]bool{}
 for _,id:=range p.InitPackages{
  if id==0||int(id)>=len(p.Packages)||p.Packages[id].ID!=id||seen[id]{return false};seen[id]=true
  pkg:=p.Packages[id]
  var calls []IRSymbolID
  if pkg.InitFunction!=0{calls=append(calls,pkg.InitFunction)}else if len(pkg.InitOrder)!=0{return false}
  calls=append(calls,pkg.InitFuncs...)
  for _,fn:=range calls{
   active,ok:=m.run(p.Function(fn),nil,nil);if !ok||active.active||active.signal{return false}
  }
 }
 for _,pkg:=range p.Packages[1:]{if (pkg.InitFunction!=0||len(pkg.InitFuncs)!=0)&&!seen[pkg.ID]{return false}}
 entry:=p.Function(p.Entry)
 active,ok:=m.run(entry,nil,nil)
 // String-only fatal behavior was qualified separately. A nil signal
 // (including a recovered-nil replacement chain) must never escape.
 return ok&&!active.signal
}
