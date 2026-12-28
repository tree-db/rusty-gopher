package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// An impossible nonempty interface assertion is a distinct Go
// language failure only when the actual finite dynamic type lacks
// exactly one original checked required method. All other methods
// must already match. No runtime method order assumption, wrong
// signature ambiguity, arbitrary interface value, or dispatch grant.
func typedIRRecoverUniqueMissingMethod(dynamic,asserted types.Type)(*types.Func,bool){
 if dynamic==nil||asserted==nil{return nil,false}
 if _,iface:=typedIRRuntimeInterface(dynamic);iface{return nil,false}
 named,ok:=types.Unalias(asserted).(*types.Named)
 if !ok||named.Obj()==nil||named.Obj().Pkg()==nil||named.Obj().Pkg().Scope().Lookup(named.Obj().Name())!=named.Obj()||
    named.Origin()!=named||named.TypeArgs().Len()!=0||named.TypeParams().Len()!=0{return nil,false}
 target,ok:=typedIRRuntimeInterface(named)
 if !ok||target.NumMethods()==0||types.Implements(dynamic,target){return nil,false}
 missing,wrong:=types.MissingMethod(dynamic,target,true)
 if missing==nil||wrong{return nil,false}
 methods:=types.NewMethodSet(dynamic)
 count:=0
 for j:=0;j<target.NumMethods();j++{
  expected:=target.Method(j)
  actual:=methods.Lookup(expected.Pkg(),expected.Name())
  if actual==nil{
   if expected!=missing{return nil,false}
   count++;continue
  }
  fn,ok:=actual.Obj().(*types.Func)
  if !ok||fn==nil||!types.Identical(fn.Type(),expected.Type()){return nil,false}
 }
 if count!=1||missing.Name()==""{return nil,false}
 for _,ch:=range missing.Name(){if ch<32||ch>126{return nil,false}}
 return missing,true
}

// Exact original direct named-interface declaration and explicit
// checked method signature syntax. The selected first source profile
// uses ordinary package-scope interface literals, not aliases or
// embedded/type-set method inheritance.
func typedIRRecoverMissingMethodSignatureList(info *types.Info,fields *ast.FieldList,tuple *types.Tuple,variadic bool)bool{
 // go/types represents a valid empty parameter/result tuple by
 // nil *Tuple; Len is defined as zero. The exact original field
 // list and checked tuple arity still have to match below.
 if info==nil{return false}
 if fields==nil{return tuple.Len()==0&&!variadic}
 at:=0;seenVariadic:=false
 for j,field:=range fields.List{
  if field==nil||field.Type==nil{return false}
  sourceType:=info.TypeOf(field.Type)
  ellipsis,spread:=ast.Unparen(field.Type).(*ast.Ellipsis)
  if spread{
   if !variadic||j!=len(fields.List)-1||len(field.Names)>1{return false}
   sourceType=info.TypeOf(ellipsis.Elt);seenVariadic=true
  }
  if sourceType==nil{return false}
  count:=len(field.Names);if count==0{count=1}
  for k:=0;k<count;k++{
   if at>=tuple.Len(){return false}
   actual:=tuple.At(at);t:=actual.Type()
   if spread{
    slice,ok:=t.(*types.Slice);if !ok{return false};t=slice.Elem()
   }
   if !types.Identical(t,sourceType){return false}
   if len(field.Names)==0{if actual.Name()!=""{return false}}else{
    id:=field.Names[k];if id==nil||id.Name!=actual.Name(){return false}
    if obj:=info.Defs[id];obj!=nil&&obj!=actual{return false}
   }
   at++
  }
 }
 return at==tuple.Len()&&seenVariadic==variadic
}

func typedIRRecoverMissingMethodSource(p *IRProgram,source *Package,named *types.Named,missing *types.Func)(*ast.TypeSpec,[]typedIRLoweredReceiverRootSnapshot,bool){
 if p==nil||source==nil||source.Type==nil||source.Info==nil||named==nil||named.Obj()==nil||named.Obj().Pkg()!=source.Type||missing==nil{return nil,nil,false}
 iface,ok:=typedIRRuntimeInterface(named)
 if !ok||iface.NumEmbeddeds()!=0||iface.NumExplicitMethods()!=iface.NumMethods(){return nil,nil,false}
 var spec *ast.TypeSpec
 for _,file:=range source.Files{
  if file==nil{return nil,nil,false}
  for _,decl:=range file.Decls{
   g,ok:=decl.(*ast.GenDecl);if !ok||g.Tok!=token.TYPE{continue}
   for _,entry:=range g.Specs{
    ts,ok:=entry.(*ast.TypeSpec);if !ok||ts.Name==nil{continue}
    if source.Info.Defs[ts.Name]==named.Obj(){
     if spec!=nil||ts.Name.Name!=named.Obj().Name()||ts.Assign.IsValid()||ts.TypeParams!=nil&&ts.TypeParams.NumFields()!=0{return nil,nil,false}
     spec=ts
    }
   }
  }
 }
 if spec==nil{return nil,nil,false}
 literal,ok:=ast.Unparen(spec.Type).(*ast.InterfaceType)
 if !ok||literal.Methods==nil||len(literal.Methods.List)!=iface.NumExplicitMethods(){return nil,nil,false}
 allowed:=map[*types.Func]bool{}
 for j:=0;j<iface.NumExplicitMethods();j++{allowed[iface.ExplicitMethod(j)]=true}
 for _,field:=range literal.Methods.List{
  if field==nil||len(field.Names)!=1||field.Names[0]==nil{return nil,nil,false}
  id:=field.Names[0];fn,ok:=source.Info.Defs[id].(*types.Func)
  ft,yes:=ast.Unparen(field.Type).(*ast.FuncType)
  if !ok||!yes||fn==nil||!allowed[fn]||fn.Name()!=id.Name||fn.Pkg()!=source.Type||
      ft.TypeParams!=nil&&ft.TypeParams.NumFields()!=0{return nil,nil,false}
  sig,ok:=fn.Type().(*types.Signature)
  if !ok||!typedIRRecoverMissingMethodSignatureList(source.Info,ft.Params,sig.Params(),sig.Variadic())||
     !typedIRRecoverMissingMethodSignatureList(source.Info,ft.Results,sig.Results(),false){return nil,nil,false}
  if checked:=source.Info.TypeOf(ft);checked!=nil&&!types.Identical(checked,sig){return nil,nil,false}
  delete(allowed,fn)
 }
 if len(allowed)!=0{return nil,nil,false}
 actual:=false
 for j:=0;j<iface.NumMethods();j++{if iface.Method(j)==missing{actual=true}}
 if !actual{return nil,nil,false}
 roots,ok:=typedIRLoweredReceiverRootSnapshots(p,[]ast.Node{spec})
 return spec,roots,ok
}

// The impossible assertion marker never returns. The source's one
// immediately following canonical print consumer must be independently
// proved, not rendered through a successful general interface print.
type typedIRRecoverInterfaceUnreachable struct{
 site,assertion typedIRRecoverSite
 instruction IRInstr
 result IRValueID
}

func typedIRRecoverInterfaceUnreachableMatches(p *IRProgram,frame *typedIRRecoverInterfaceFrame,old *typedIRRecoverInterfaceUnreachable,k typedIRRecoverSite,i IRInstr)bool{
 if p==nil||frame==nil||old==nil||frame.owner!=k.owner||old.site!=k||old.assertion.owner!=k.owner||
    old.assertion.block!=k.block||old.assertion.index+1!=k.index||old.result==0||len(i.Inputs)!=1||i.Inputs[0]!=old.result||
    !reflect.DeepEqual(old.instruction,i)||!typedIRRecoverExactInstruction(p,k,i){return false}
 trap:=frame.traps[old.assertion]
 return trap!=nil&&trap.site==old.assertion&&trap.kind==typedIRRecoverInterfaceMissingMethod&&
    trap.missingMethod!=nil&&len(trap.instruction.Results)==1&&trap.instruction.Results[0]==old.result&&
    typedIRRecoverExactInstruction(p,old.assertion,trap.instruction)
}

// Isolated instruction rendering lacks the ordinary frame snapshot;
// rejoin the complete actual finite checked proof before marking its
// exact unreachable consumer. The normal builder instead uses the
// same private frame-emission transaction and consumes the marker
// followed by the consumer in actual physical order.
func typedIRRecoverInterfaceUnreachableCurrentObserved(p *IRProgram,q *typedIRInterfacePlanner,s *typedIRRecoverPlan,k typedIRRecoverSite,i IRInstr,rebuilds *int)bool{
 if p==nil||s==nil||s.program!=p||k.owner==nil{return false}
 frame:=s.interfaceFrames[k.owner]
 if frame==nil{return false}
 old:=frame.unreachable[k]
 if !typedIRRecoverInterfaceUnreachableMatches(p,frame,old,k,i)||
    s.interfaceTrapSites[old.assertion]!=frame.traps[old.assertion]{return false}
 current,ok:=typedIRRecoverInterfaceDataFrameForEmission(p,q,k.owner,rebuilds)
 if !ok||current==nil||!reflect.DeepEqual(current,frame){return false}
 return typedIRRecoverInterfaceUnreachableMatches(p,current,current.unreachable[k],k,i)
}
