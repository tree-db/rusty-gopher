package compiler

import (
 "go/ast"
 "go/types"
 "os"
 "strings"
 "testing"
)

// Independently authored complete ordinary source: two outer concrete
// specializations, two local generic origins and two inner arguments
// each. Shape deliberately has identical layout for every argument.
func TestTypedIRConcreteLocalGenericFamilyGraph(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const source=`package main

type Meter int
type IntAlias = int

func Keep[B any](v B) B { return v }

func F[A any](outer A) {
	type Cell[B any] struct {
		Outer A
		Value B
	}
	type Shape[B any] struct{ Marker int }
	type IntCell = Cell[int]
	var a Cell[int]
	var b Cell[Meter]
	var c IntCell
	a.Outer, a.Value = outer, 11
	b.Outer, b.Value = outer, 23
	c = a
	c.Value = 37
	var x Shape[int]
	var y Shape[Meter]
	x.Marker, y.Marker = 41, 43
	a = Keep(a)
	c = Keep(c)
	x = Keep(x)
	y = Keep(y)
	println(a.Value, int(b.Value), c.Value, x.Marker, y.Marker)
}

func main() {
	F[int](7)
	F[Meter](8)
	F[IntAlias](9)
}
`
 p,err:=typedIRLocalGenericDeclarationSource(t,source,"ffba080c10abaaabcd6d043a57fd4515af705fa759c2594add436d118db08d0a")
 if err!=nil{t.Fatal("source",err)}
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary concrete family graph",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual ordinary concrete family lower",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("actual concrete family graph verify",err)}
 pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("actual checked package")}
 outer,ok:=pkg.Type.Scope().Lookup("F").(*types.Func)
 meter,meterOK:=pkg.Type.Scope().Lookup("Meter").(*types.TypeName)
 keep,keepOK:=pkg.Type.Scope().Lookup("Keep").(*types.Func)
 if !ok||outer==nil||!meterOK||meter==nil||!keepOK||keep==nil{t.Fatal("actual source nominal owners")}
 var instances,callInstances []*typedIRInstance
 for _,inst:=range b.Graph.Instances(){
  if inst.Origin==outer{instances=append(instances,inst)}
  if inst.Origin==keep{callInstances=append(callInstances,inst)}
 }
 if len(callInstances)!=6{t.Fatal("actual concrete call transfer instance count",len(callInstances))}
 if len(instances)!=2{t.Fatal("actual distinct outer specialization count",len(instances))}
 var decl *ast.FuncDecl
 familyOrigins:=map[string]*types.Named{}
 variables:=map[string]*types.Var{}
 var aliasUse *ast.Ident
 var callUse []*ast.Ident
 callNodes:=map[*ast.Ident]*ast.CallExpr{}
 for _,inst:=range instances{
  if inst.Package!=pkg||inst.Decl==nil||inst.Decl.Body==nil||pkg.Info.Defs[inst.Decl.Name]!=outer{t.Fatal("actual concrete owner")}
  if decl==nil{decl=inst.Decl}else if decl!=inst.Decl{t.Fatal("different actual outer declaration")}
 }
 for n:=range ast.Preorder(decl.Body){
  switch x:=n.(type){
  case *ast.CallExpr:
   if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&pkg.Info.Uses[id]==keep{
    if callNodes[id]!=nil{t.Fatal("duplicate actual checked generic call source")}
    callNodes[id]=x
   }
  case *ast.TypeSpec:
   if x.TypeParams==nil{continue}
   obj,ok:=pkg.Info.Defs[x.Name].(*types.TypeName)
   if !ok||obj==nil{t.Fatal("actual local family origin")}
   named,ok:=obj.Type().(*types.Named)
   if !ok||named.Origin()!=named||typedIRParamLen(named.TypeParams())!=1{t.Fatal("different local family template")}
   if familyOrigins[x.Name.Name]!=nil{t.Fatal("duplicate source generic origin")}
   familyOrigins[x.Name.Name]=named
  case *ast.Ident:
   if v,ok:=pkg.Info.Defs[x].(*types.Var);ok&&v!=nil{variables[x.Name]=v}
   if x.Name=="IntCell"&&pkg.Info.Uses[x]!=nil{if aliasUse!=nil{t.Fatal("duplicate original alias use")};aliasUse=x}
   if pkg.Info.Uses[x]==keep{
    in,exists:=pkg.Info.Instances[x]
    if !exists||typedIRArgLen(in.TypeArgs)!=1{t.Fatal("actual checked generic call demand")}
    callUse=append(callUse,x)
   }
  }
 }
 if len(familyOrigins)!=2||familyOrigins["Cell"]==nil||familyOrigins["Shape"]==nil||aliasUse==nil||len(callUse)!=4||len(callNodes)!=4{t.Fatal("actual independent local family source roster")}
 transferTypes:=map[types.Type]bool{}
 unique:=[]types.Type{};ids:=map[IRTypeID]bool{}
 var identityChecked,copied int
 for _,inst:=range instances{
  if len(inst.Args)!=1||(!types.Identical(inst.Args[0],types.Typ[types.Int])&&!types.Identical(inst.Args[0],meter.Type()))||
     inst.sub==nil||len(inst.sub.localGenericFamilies)!=4||inst.sub.localGenericBody==nil||
     !inst.sub.localGenericBody.current(pkg,decl){t.Fatal("actual enclosing concrete family table",inst.ID)}
  checkVar:=func(name,origin string,arg types.Type)types.Type{
   t.Helper()
   v:=variables[name]
   if v==nil{t.Fatal("missing actual original source variable",name)}
   slot:=b.locals[inst.ID][v]
   if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=v{t.Fatal("actual physical original local variable",name)}
   typID:=p.Symbols[slot].Type
   if typID==0||int(typID)>=len(p.Types)||p.Types[typID].Go==nil{t.Fatal("actual physical source type ID",name)}
   physical:=p.Types[typID].Go
   var matches int
   for _,f:=range inst.sub.localGenericFamilies{if f.origin==familyOrigins[origin]&&len(f.args)==1&&types.Identical(f.args[0],arg)&&f.concrete==physical{matches++}}
   if matches!=1{t.Fatal("actual local generic nominal family identity",name,matches)}
   actual,e:=b.Graph.ActualType(inst.ID,v.Type());if e!=nil||actual!=physical{t.Fatal("actual source type and physical nominal identity",name,e)}
   return physical
  }
  a:=checkVar("a","Cell",types.Typ[types.Int])
  c:=checkVar("c","Cell",types.Typ[types.Int])
  v:=checkVar("b","Cell",meter.Type())
  x:=checkVar("x","Shape",types.Typ[types.Int])
  y:=checkVar("y","Shape",meter.Type())
  if a!=c{t.Fatal("ordinary local alias did not reuse concrete family")}
  for _,candidate:=range []types.Type{a,v,x,y}{
   for _,prior:=range unique{if types.Identical(candidate,prior){t.Fatal("distinct actual local nominal family collapsed")}}
   unique=append(unique,candidate)
   var got IRTypeID
   for j:=1;j<len(p.Types);j++{if p.Types[j].Go==candidate{if got!=0{t.Fatal("duplicate physical type ID for exact family")};got=IRTypeID(j)}}
   if got==0||ids[got]{t.Fatal("missing distinct actual physical nominal type ID")}
   ids[got]=true
  }
  for _,row:=range []struct{ty types.Type;arg types.Type}{{a,types.Typ[types.Int]},{v,meter.Type()}}{
   st,ok:=row.ty.Underlying().(*types.Struct)
   if !ok||st.NumFields()!=2||st.Field(0).Name()!="Outer"||st.Field(1).Name()!="Value"||
      !types.Identical(st.Field(0).Type(),inst.Args[0])||!types.Identical(st.Field(1).Type(),row.arg){t.Fatal("actual outer/inner materialized field identity")}
  }
  if !types.Identical(x.Underlying(),y.Underlying())||types.Identical(x,y){t.Fatal("same storage Shape types not distinct nominal families")}
  identityChecked+=4
  // Actual checked call demands must rejoin exact per-outer name; a/c
  // aliases reuse one specialization, but identical-layout Shape x/y do not.
  wanted:=map[types.Type]int{a:2,x:1,y:1}
  for _,id:=range callUse{
   in:=pkg.Info.Instances[id]
   actual,e:=b.Graph.ActualType(inst.ID,in.TypeArgs.At(0))
   if e!=nil||wanted[actual]<=0{t.Fatal("different actual generic call family",id.Pos(),e)}
   wanted[actual]--
  }
  for ty,n:=range wanted{
   if n!=0||transferTypes[ty]{t.Fatal("different actual per-outer generic call roster")}
   transferTypes[ty]=true
  }

  // Copy/restore actual live owner source and checked expression data
  // after memoization. Raw equality cannot renew a source grant.
  av:=variables["a"];bv:=variables["b"]
  if av==nil||bv==nil{t.Fatal("actual checked source variable")}
  expect:=func(){t.Helper();got,e:=b.Graph.ActualType(inst.ID,av.Type());if e!=nil||got!=a{t.Fatal("actual restored family memo",e)}}
  reject:=func(restore func()){t.Helper();if got,e:=b.Graph.ActualType(inst.ID,av.Type());e==nil||got!=nil{t.Fatal("copied actual source occurrence acquired family",got,e)};restore();expect();copied++}
  tv,exists:=pkg.Info.Types[aliasUse]
  if !exists||!tv.IsType()||!types.Identical(tv.Type,av.Type()){t.Fatal("actual ordinary alias checked type")}
  stale:=tv;stale.Type=bv.Type();pkg.Info.Types[aliasUse]=stale
  reject(func(){pkg.Info.Types[aliasUse]=tv})
  priorName:=aliasUse.Name;aliasUse.Name="BadCell"
  reject(func(){aliasUse.Name=priorName})
  // A neighboring valid inferred Keep instance cannot replace this
  // actual source argument receipt, including its checked signature.
  var xDemand,yDemand *ast.Ident
  for _,id:=range callUse{
   arg:=pkg.Info.Instances[id].TypeArgs.At(0)
   if types.Identical(arg,variables["x"].Type()){if xDemand!=nil{t.Fatal("duplicate Shape X demand")};xDemand=id}
   if types.Identical(arg,variables["y"].Type()){if yDemand!=nil{t.Fatal("duplicate Shape Y demand")};yDemand=id}
  }
  if xDemand==nil||yDemand==nil||xDemand==yDemand{t.Fatal("actual distinct same-layout generic call demands")}
  oldInstance:=pkg.Info.Instances[xDemand]
  pkg.Info.Instances[xDemand]=pkg.Info.Instances[yDemand]
  reject(func(){pkg.Info.Instances[xDemand]=oldInstance})
  raw,ok:=types.Unalias(av.Type()).(*types.Named)
  if !ok||raw==nil{t.Fatal("actual raw checker family occurrence")}
  // A fresh equal checker type from another context is not the actual
  // original raw source pointer, even if it has the same nominal args.
  fresh,e:=types.Instantiate(types.NewContext(),raw.Origin(),[]types.Type{types.Typ[types.Int]},true)
  if e!=nil||fresh==raw||!types.Identical(fresh,raw){t.Fatal("independent equal but different raw checker family pointer",e)}
  if got,e:=b.Graph.ActualType(inst.ID,fresh);e==nil||got!=nil{t.Fatal("unproven raw checker family pointer acquired memo")}
  copied++
  if got,e:=b.Graph.ActualType(inst.ID,raw.Origin());e==nil||got!=nil{t.Fatal("unbound local template acquired physical family")}
  copied++
  expect()
 }
 if len(unique)!=8||len(ids)!=8||identityChecked!=8||copied!=10||len(transferTypes)!=6{t.Fatal("actual concrete local family identity/control totals",len(unique),len(ids),identityChecked,copied,len(transferTypes))}
 // Each actual ordinary generic callee is keyed by the exact family
 // and carries that same nominal IR identity in its physical parameters/results.
 seenCalls:=map[types.Type]bool{}
 callSymbols:=map[types.Type]IRSymbolID{}
 for _,callee:=range callInstances{
  if len(callee.Args)!=1||callee.Signature==nil||callee.Package!=pkg||callee.Decl==nil||pkg.Info.Defs[callee.Decl.Name]!=keep{t.Fatal("actual generic callee source owner")}
  actual:=callee.Args[0]
  if !transferTypes[actual]||seenCalls[actual]||callee.Signature.Params().Len()!=1||callee.Signature.Results().Len()!=1||
     callee.Signature.Params().At(0).Type()!=actual||callee.Signature.Results().At(0).Type()!=actual{t.Fatal("actual exact generic callee nominal signature")}
  seenCalls[actual]=true
  shells:=0
  for _,f:=range p.Functions{
   if f==nil||f.Instance!=callee.ID||f.Closure!=0{continue}
   if f.Decl!=callee.Decl||len(f.Params)!=1||len(f.Results)!=1{t.Fatal("different physical generic callee source shell")}
   var formalType IRTypeID
   for _,slot:=range []IRSymbolID{f.Params[0],f.Results[0]}{
    if slot==0||int(slot)>=len(p.Symbols){t.Fatal("missing generic callee physical formal")}
    ty:=p.Symbols[slot].Type
    if ty==0||int(ty)>=len(p.Types)||p.Types[ty].Go!=actual||!ids[ty]||formalType!=0&&formalType!=ty{t.Fatal("different generic callee physical nominal identity")}
    formalType=ty
   }
   callSymbols[actual]=f.Symbol
   shells++
  }
  if shells!=1||callSymbols[actual]==0{t.Fatal("actual generic callee physical shell count",shells)}
 }
 if len(seenCalls)!=len(transferTypes){t.Fatal("missing actual generic call family")}
 // Join every actual original inferred direct call occurrence to its
 // physical IRCall span, callee symbol, input and result nominal type.
 physicalCalls:=0
 for _,inst:=range instances{
  shells:=0
  for _,f:=range p.Functions{
   if f==nil||f.Instance!=inst.ID||f.Closure!=0{continue}
   shells++
   if f.Decl!=decl{t.Fatal("different actual original outer physical shell")}
   for _,id:=range callUse{
    in:=pkg.Info.Instances[id]
    actual,e:=b.Graph.ActualType(inst.ID,in.TypeArgs.At(0))
    if e!=nil||callSymbols[actual]==0||callNodes[id]==nil{t.Fatal("actual generic call checked demand",e)}
    span:=p.SpanNode(callNodes[id])
    matched:=0
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
     if op.Op!=IRCall||op.Span!=span{continue}
     if op.Symbol!=callSymbols[actual]||len(op.Inputs)!=1||len(op.Results)!=1{t.Fatal("different actual physical generic call")}
     var callType IRTypeID
     for _,v:=range []IRValueID{op.Inputs[0],op.Results[0]}{
      if v==0||int(v)>=len(f.Values){t.Fatal("missing physical generic argument/result")}
      ty:=f.Values[v].Type
      if ty==0||int(ty)>=len(p.Types)||p.Types[ty].Go!=actual||!ids[ty]||callType!=0&&callType!=ty{t.Fatal("different actual physical call nominal identity")}
      callType=ty
     }
     matched++
    }}
    if matched!=1{t.Fatal("actual physical generic call occurrence",matched)}
    physicalCalls++
   }
  }
  if shells!=1{t.Fatal("actual outer physical shell count")}
 }
 if physicalCalls!=8{t.Fatal("actual generic physical call roster",physicalCalls)}
 t.Log("CONCRETE_LOCAL_GENERIC_FAMILY_ACTUAL outer=2 origins=2 inner=2 physical=8 copies=10 transfer=6 calls=8")
}

// Separate current checked-source refusal controls. Do not use a failed
// precondition or missing graph as an oracle. Each actual top-level
// generic body is selected, then the exact raw checked demand is tried
// under a concrete enclosing specialization, without physical emission.
func TestTypedIRConcreteLocalGenericFamilyBoundedRefusals(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 for _,row:=range []struct{name,source,pin,origin,variable,reason string}{
  {"recursive",`package main
func F[A any](){
 type Node[B any] struct { Next *Node[B] }
 var n Node[int]
 _ = n
}
func main(){ F[int]() }
`,"4bde1df6a9fd9d5f6056630e597cf4fe8e3103e0ded0c4a9972e7b1d9c3d7107","Node","n","recursive or nested owned local generic family"},
  {"nested-rollback",`package main
func F[A any](){
 type Good[B any] int
 type Fail[B any] struct{ Next *Fail[B] }
 var n Fail[Good[int]]
 _ = n
}
func main(){ F[int]() }
`,"691a063ac8e24394fdbde86b7cf66c7cd7f346b560058383557b925592b5dacb","Fail","n","recursive or nested owned local generic family"},
  {"dependent",`package main
type Impl struct{}
func (Impl) M(int){}
func F[A any, B interface{M(A)}](b B){
 type Local[T interface{M(A)}] struct { V T }
 var n Local[B]
 n.V=b
}
func main(){ F[int](Impl{}) }
`,"1c1b403ff5b6d412772996156a802afaa39978cadf6d31d8728a03ab6b8958ec","Local","n","dependent local generic constraint"},
  {"foreign",`package main
func F[A any](){
 type Cell[B any] struct{ V B }
 var n Cell[int]
 _ = n
}
func G[A any](){
 type Cell[B any] struct{ V B }
 var n Cell[int]
 _ = n
}
func main(){ F[int]();G[int]() }
`,"03a7e5ca6499dcc730d91c77f61b041ee6fb474ca8b0c0689f22dcb05c1d1237","Cell","n","missing actual ordinary enclosing owner"},
 }{
  t.Run(row.name,func(t *testing.T){
   p,err:=typedIRLocalGenericDeclarationSource(t,row.source,row.pin)
   if err!=nil{t.Fatal("actual original checked bounded family source",err)}
   b,err:=prepareTypedIRReachableFunctions(p)
   if err!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary bounded family graph",err)}
   pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
   if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("actual checked package")}
   f,ok:=pkg.Type.Scope().Lookup("F").(*types.Func)
   if !ok||f==nil{t.Fatal("actual concrete owner")}
   owner:=f
   if row.name=="foreign"{
    owner,ok=pkg.Type.Scope().Lookup("G").(*types.Func)
    if !ok||owner==nil||owner==f{t.Fatal("actual distinct foreign owner")}
   }
   var target,actualOwner *typedIRInstance
   for _,x:=range b.Graph.Instances(){
    if x.Origin==f{if target!=nil{t.Fatal("duplicate concrete target")};target=x}
    if x.Origin==owner{if actualOwner!=nil{t.Fatal("duplicate actual demand owner")};actualOwner=x}
   }
   if target==nil||actualOwner==nil||target.sub==nil||actualOwner.Decl==nil||target.sub.localGenericProgram!=p{t.Fatal("actual concrete ordinary source owner")}
   var declared *types.TypeName
   var checked *types.Var
   for n:=range ast.Preorder(actualOwner.Decl.Body){
    switch x:=n.(type){
    case *ast.TypeSpec:
     if x.Name!=nil&&x.Name.Name==row.origin{declared,_=pkg.Info.Defs[x.Name].(*types.TypeName)}
    case *ast.Ident:
     if x.Name==row.variable{if v,ok:=pkg.Info.Defs[x].(*types.Var);ok&&v!=nil{checked=v}}
    }
   }
   if declared==nil||checked==nil{t.Fatal("actual checked local type demand")}
   raw,ok:=types.Unalias(checked.Type()).(*types.Named)
   if !ok||raw==nil||raw.Origin().Obj()!=declared||typedIRArgLen(raw.TypeArgs())!=1{t.Fatal("actual checked local concrete instance")}
   before:=map[types.Type]types.Type{}
   for k,v:=range target.sub.memo{before[k]=v}
   families:=len(target.sub.localGenericFamilies)
   originalBody:=target.sub.localGenericBody
   got,err:=b.Graph.ActualType(target.ID,raw)
   if err==nil||got!=nil||!strings.Contains(err.Error(),row.reason){t.Fatal("different actual bounded local generic family refusal",row.name,err)}
   if len(target.sub.localGenericFamilies)!=families||len(target.sub.memo)!=len(before)||len(target.sub.localGenericActive)!=0||target.sub.localGenericUnderlying||target.sub.localGenericBody!=originalBody{t.Fatal("partial family/memo escaped refusal")}
   for k,v:=range before{if target.sub.memo[k]!=v{t.Fatal("different inverse original memo")}}
   t.Log("CONCRETE_LOCAL_GENERIC_FAMILY_BOUND_REFUSAL",row.name)
  })
 }
}

// Local generic nominal storage can flow through the existing ordinary
// empty-interface box and checked closure parameter. This deliberately
// does not call reflect, compare dynamic types, or authorize emission.
func TestTypedIRConcreteLocalGenericFamilyOrdinaryClosureBox(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const source=`package main

type Meter int
type IntAlias = int

func F[A any]() {
	type Shape[B any] struct{ Marker int }
	type Alias = Shape[int]
	var a Shape[int]
	var c Alias
	var b Shape[Meter]
	a.Marker = 11
	c.Marker = 13
	b.Marker = 17
	observe := func(v any) { _ = v }
	observe(a)
	observe(c)
	observe(b)
}

func main() {
	F[int]()
	F[Meter]()
	F[IntAlias]()
}
`
 p,err:=typedIRLocalGenericDeclarationSource(t,source,"b83d1b480469cd76829c133ecd3d1a9ed55c1f10d8f084ef6983dc8f2551f705")
 if err!=nil{t.Fatal("actual ordinary closure-box source",err)}
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary closure-box graph",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual ordinary closure-box lower",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("actual ordinary closure-box verified graph",err)}
 pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
 if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("actual checked closure-box package")}
 origin,ok:=pkg.Type.Scope().Lookup("F").(*types.Func)
 if !ok||origin==nil{t.Fatal("actual generic outer source owner")}
 var instances []*typedIRInstance
 for _,inst:=range b.Graph.Instances(){if inst.Origin==origin{instances=append(instances,inst)}}
 if len(instances)!=2{t.Fatal("actual two enclosing type identities")}
 var decl *ast.FuncDecl
 for _,inst:=range instances{
  if inst.Package!=pkg||inst.Decl==nil||inst.Decl.Body==nil||pkg.Info.Defs[inst.Decl.Name]!=origin{t.Fatal("actual enclosing declaration")}
  if decl==nil{decl=inst.Decl}else if decl!=inst.Decl{t.Fatal("different actual outer source declaration")}
 }
 variables:=map[string]*types.Var{}
 var literal *ast.FuncLit
 for n:=range ast.Preorder(decl.Body){
  switch x:=n.(type){
  case *ast.Ident:
   if v,ok:=pkg.Info.Defs[x].(*types.Var);ok&&v!=nil{variables[x.Name]=v}
  case *ast.FuncLit:
   if literal!=nil{t.Fatal("duplicate actual closure literal")}
   literal=x
  }
 }
 observe:=variables["observe"]
 if observe==nil||literal==nil||variables["a"]==nil||variables["b"]==nil||variables["c"]==nil{t.Fatal("actual original closure and source variables")}
 var calls []*ast.CallExpr
 for n:=range ast.Preorder(decl.Body){
  call,ok:=n.(*ast.CallExpr)
  if !ok{continue}
  id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
  if ok&&pkg.Info.Uses[id]==observe{calls=append(calls,call)}
 }
 if len(calls)!=3{t.Fatal("actual three original observer occurrences")}
 anyType:=types.Universe.Lookup("any").Type()
 distinct:=map[types.Type]bool{}
 physical:=map[IRTypeID]bool{}
 closures:=map[IRClosureID]bool{}
 boxes:=0
 for _,inst:=range instances{
  if inst.sub==nil||len(inst.sub.localGenericFamilies)!=2{t.Fatal("actual two materialized per-outer families")}
  var f *IRFunction
  for _,candidate:=range p.Functions{
   if candidate!=nil&&candidate.Instance==inst.ID&&candidate.Closure==0{
    if f!=nil||candidate.Decl!=decl{t.Fatal("actual unique physical enclosing shell")}
    f=candidate
   }
  }
  if f==nil{t.Fatal("missing actual physical enclosing shell")}
  slot:=func(v *types.Var)IRSymbolID{
   t.Helper()
   id:=b.locals[inst.ID][v]
   if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object!=v{t.Fatal("different actual lexical physical slot")}
   return id
  }
  typ:=func(v *types.Var)IRTypeID{
   t.Helper()
   id:=p.Symbols[slot(v)].Type
   if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{t.Fatal("actual local family physical type")}
   want,e:=b.Graph.ActualType(inst.ID,v.Type())
   if e!=nil||want!=p.Types[id].Go{t.Fatal("different actual checked local family",e)}
   return id
  }
  a,c,x:=typ(variables["a"]),typ(variables["c"]),typ(variables["b"])
  if a!=c||a==x||!types.Identical(p.Types[a].Go.Underlying(),p.Types[x].Go.Underlying()){t.Fatal("actual alias and same-layout distinct nominal family")}
  for _,id:=range []IRTypeID{a,x}{
   if physical[id]||distinct[p.Types[id].Go]{t.Fatal("different enclosing nominal identity collapsed")}
   physical[id]=true;distinct[p.Types[id].Go]=true
  }
  ownerSlot:=slot(observe)
  producer:=func(id IRValueID)IRInstr{
   t.Helper()
   if id==0||int(id)>=len(f.Values){t.Fatal("actual physical value missing")}
   var op IRInstr;count:=0
   for _,block:=range f.Blocks[1:]{for _,candidate:=range block.Instrs{for _,v:=range candidate.Results{if v==id{op=candidate;count++}}}}
   if count!=1{t.Fatal("different actual physical value producer")}
   return op
  }
  symbolPlace:=func(id IRPlaceID,owner IRSymbolID)bool{
   if id==0||int(id)>=len(f.Places){return false}
   pl:=f.Places[id]
   return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==owner&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
  }
  var ctor IRInstr
  formations:=0
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   if op.Op==IRMakeClosure&&op.Span==p.SpanNode(literal){ctor=op;formations++}
  }}
  if formations!=1||ctor.Closure==0||len(ctor.Results)!=1||closures[ctor.Closure]{t.Fatal("actual independent closure formation")}
  closures[ctor.Closure]=true
  closure:=b.Graph.Closure(ctor.Closure)
  if closure==nil||closure.Literal!=literal||closure.Instance!=inst.ID||closure.Signature==nil||
     closure.Signature.Params().Len()!=1||!types.Identical(closure.Signature.Params().At(0).Type(),anyType){t.Fatal("actual checked closure argument owner")}
  var cb *IRFunction
  for _,candidate:=range p.Functions{
   if candidate!=nil&&candidate.Closure==ctor.Closure{
    if cb!=nil||candidate.Instance!=inst.ID||candidate.Body!=literal.Body{t.Fatal("different actual closure shell")}
    cb=candidate
   }
  }
  if cb==nil||len(cb.Params)!=1||cb.Params[0]==0||int(cb.Params[0])>=len(p.Symbols){t.Fatal("actual closure parameter physical slot")}
  targetType:=p.Symbols[cb.Params[0]].Type
  if targetType==0||int(targetType)>=len(p.Types)||!types.Identical(p.Types[targetType].Go,anyType){t.Fatal("actual closure empty-interface parameter")}
  stores:=0
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   if op.Op==IRStore&&len(op.Places)==1&&symbolPlace(op.Places[0],ownerSlot){
    if len(op.Inputs)!=1||op.Inputs[0]!=ctor.Results[0]{t.Fatal("different physical closure cell owner")}
    stores++
   }
  }}
  if stores!=1{t.Fatal("actual single ordinary closure storage")}
  for _,call:=range calls{
   if len(call.Args)!=1||call.Ellipsis.IsValid(){t.Fatal("actual original checked observer arity")}
   arg,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
   if !ok{t.Fatal("actual original local boxed operand")}
   obj,ok:=pkg.Info.Uses[arg].(*types.Var)
   if !ok||obj==nil||obj!=variables["a"]&&obj!=variables["b"]&&obj!=variables["c"]{t.Fatal("actual original local boxed variable")}
   var op IRInstr;matches:=0
   for _,block:=range f.Blocks[1:]{for _,candidate:=range block.Instrs{
    if candidate.Op==IRCall&&candidate.Span==p.SpanNode(call){op=candidate;matches++}
   }}
   if matches!=1||op.Symbol!=0||op.Callee==0||len(op.Inputs)!=1||len(op.Results)!=0{t.Fatal("actual ordinary indirectly loaded closure call")}
   callee:=producer(op.Callee)
   if callee.Op!=IRLoad||callee.Span!=p.SpanNode(call.Fun)||len(callee.Places)!=1||!symbolPlace(callee.Places[0],ownerSlot){t.Fatal("actual physical closure call sampled original slot")}
   box:=producer(op.Inputs[0])
   if box.Op!=IRBox||box.Span!=p.SpanNode(call)||len(box.Inputs)!=1||len(box.Results)!=1||
      box.Results[0]!=op.Inputs[0]||f.Values[box.Results[0]].Type!=targetType{t.Fatal("actual ordinary empty-interface box transfer")}
   input:=box.Inputs[0];load:=producer(input)
   if f.Values[input].Type!=typ(obj)||load.Op!=IRLoad||load.Span!=p.SpanNode(arg)||len(load.Places)!=1||!symbolPlace(load.Places[0],slot(obj)){t.Fatal("different actual local nominal source sample")}
   boxes++
  }
 }
 if len(physical)!=4||len(distinct)!=4||len(closures)!=2||boxes!=6{t.Fatal("actual closure-box nominal identity totals",len(physical),len(closures),boxes)}
 t.Log("CONCRETE_LOCAL_GENERIC_FAMILY_CLOSURE_BOX_ACTUAL outer=2 physical=4 closures=2 boxes=6")
}

// Ordered actual local family arguments may include the enclosing
// checked TypeParam. Two distinct source instantiations collapse only
// when their ordered arguments become identical in that same outer
// specialization; swapping the two arguments is distinct otherwise.
func TestTypedIRConcreteLocalGenericFamilyOuterArgumentOrder(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const source=`package main

type Meter int
type IntAlias = int

func Keep[B any](v B) B { return v }

func F[A any](outer A) {
	type Pair[B any, C any] struct{ First B; Second C }
	type Alias = Pair[A, int]
	var x Pair[A, int]
	var y Pair[int, A]
	var z Alias
	x.First, x.Second = outer, 17
	y.First, y.Second = 19, outer
	z = x
	x = Keep(x)
	y = Keep(y)
	z = Keep(z)
	println(x.Second, y.First, z.Second)
}
func main() {
	F[int](7)
	F[Meter](8)
	F[IntAlias](9)
}
`
 p,e:=typedIRLocalGenericDeclarationSource(t,source,"afbeab4e188e84902f73cbcaf7c74ae23b467bca54cd36a2ae3c7f87d43f55f3")
 if e!=nil{t.Fatal("actual ordinary outer-argument source",e)}
 b,e:=prepareTypedIRReachableFunctions(p)
 if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual outer-argument graph",e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual outer-argument lower",e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal("actual outer-argument physical graph",e)}
 pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("actual checked outer-argument package")}
 F,fOK:=pkg.Type.Scope().Lookup("F").(*types.Func)
 Keep,kOK:=pkg.Type.Scope().Lookup("Keep").(*types.Func)
 Meter,mOK:=pkg.Type.Scope().Lookup("Meter").(*types.TypeName)
 if !fOK||!kOK||!mOK||F==nil||Keep==nil||Meter==nil{t.Fatal("actual independent source names")}
 fsig,ok:=F.Type().(*types.Signature)
 if !ok||fsig==nil||typedIRParamLen(fsig.TypeParams())!=1{t.Fatal("actual source outer formal")}
 formal:=fsig.TypeParams().At(0)
 var decl *ast.FuncDecl
 var outer,keeps []*typedIRInstance
 for _,inst:=range b.Graph.Instances(){
  if inst.Origin==F{
   if inst.Decl==nil||inst.Decl.Body==nil||inst.Package!=pkg||pkg.Info.Defs[inst.Decl.Name]!=F{t.Fatal("actual original outer declaration")}
   if decl==nil{decl=inst.Decl}else if decl!=inst.Decl{t.Fatal("different actual original outer body")}
   outer=append(outer,inst)
  }
  if inst.Origin==Keep{keeps=append(keeps,inst)}
 }
 if decl==nil||len(outer)!=2||len(keeps)!=3{t.Fatal("actual outer and inferred callee roster",len(outer),len(keeps))}
 vars:=map[string]*types.Var{}
 var origin *types.Named
 var calls []*ast.CallExpr
 for n:=range ast.Preorder(decl.Body){
  switch x:=n.(type){
  case *ast.TypeSpec:
   if x.Name.Name!="Pair"{continue}
   owner,ok:=pkg.Info.Defs[x.Name].(*types.TypeName)
   if !ok||owner==nil||origin!=nil{t.Fatal("actual local generic origin")}
   origin,ok=owner.Type().(*types.Named)
   if !ok||origin==nil||origin.Origin()!=origin||typedIRParamLen(origin.TypeParams())!=2{t.Fatal("actual local generic Pair template")}
  case *ast.Ident:
   if v,ok:=pkg.Info.Defs[x].(*types.Var);ok&&v!=nil{vars[x.Name]=v}
  case *ast.CallExpr:
   if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&pkg.Info.Uses[id]==Keep{calls=append(calls,x)}
  }
 }
 if origin==nil||vars["x"]==nil||vars["y"]==nil||vars["z"]==nil||len(calls)!=3{t.Fatal("actual independent local source roster")}
 rawFor:=func(v *types.Var,want []types.Type)*types.Named{
  t.Helper()
  raw,ok:=types.Unalias(v.Type()).(*types.Named)
  if !ok||raw==nil||raw.Origin()!=origin||!typedIRSameArgs(typedIRCopyTypeArgs(raw.TypeArgs()),want){t.Fatal("actual checked original ordered local arguments",v.Name())}
  return raw
 }
 xRaw:=rawFor(vars["x"],[]types.Type{formal,types.Typ[types.Int]})
 yRaw:=rawFor(vars["y"],[]types.Type{types.Typ[types.Int],formal})
 zRaw:=rawFor(vars["z"],[]types.Type{formal,types.Typ[types.Int]})
 if types.Identical(xRaw,yRaw)||!types.Identical(xRaw,zRaw){t.Fatal("actual distinct source demand and alias before outer substitution")}
 calleeSymbols:=map[types.Type]IRSymbolID{}
 ids:=map[IRTypeID]bool{}
 instances:=map[types.Type]bool{}
 callsSeen:=0
 seenOuter:=map[bool]bool{}
 for _,callee:=range keeps{
  if len(callee.Args)!=1||callee.Signature==nil||callee.Package!=pkg||callee.Decl==nil||pkg.Info.Defs[callee.Decl.Name]!=Keep{t.Fatal("actual inferred generic callee")}
  ty:=callee.Args[0]
  if calleeSymbols[ty]!=0||callee.Signature.Params().Len()!=1||callee.Signature.Results().Len()!=1||
    callee.Signature.Params().At(0).Type()!=ty||callee.Signature.Results().At(0).Type()!=ty{t.Fatal("actual exact inferred signature")}
  shells:=0
  for _,f:=range p.Functions{
   if f==nil||f.Instance!=callee.ID||f.Closure!=0{continue}
   if f.Decl!=callee.Decl||len(f.Params)!=1||len(f.Results)!=1{t.Fatal("actual inferred physical shell")}
   for _,slot:=range []IRSymbolID{f.Params[0],f.Results[0]}{
    if slot==0||int(slot)>=len(p.Symbols){t.Fatal("actual inferred physical formal")}
    id:=p.Symbols[slot].Type
    if id==0||int(id)>=len(p.Types)||p.Types[id].Go!=ty{t.Fatal("different inferred physical nominal type")}
   }
   calleeSymbols[ty]=f.Symbol
   shells++
  }
  if shells!=1||calleeSymbols[ty]==0{t.Fatal("actual inferred physical shell count")}
 }
 for _,inst:=range outer{
  if len(inst.Args)!=1||inst.sub==nil{t.Fatal("actual enclosing substitution")}
  actualOuter:=inst.Args[0]
  isInt:=types.Identical(actualOuter,types.Typ[types.Int])
  if (!isInt&&!types.Identical(actualOuter,Meter.Type()))||seenOuter[isInt]{t.Fatal("different actual concrete outer roster")}
  seenOuter[isInt]=true
  wantCount:=2
  if isInt{wantCount=1}
  if len(inst.sub.localGenericFamilies)!=wantCount||inst.sub.localGenericBody==nil||!inst.sub.localGenericBody.current(pkg,decl){t.Fatal("actual resolved per-outer tuple count",wantCount)}
  physical:=func(v *types.Var,args []types.Type)IRTypeID{
   t.Helper()
   slot:=b.locals[inst.ID][v]
   if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=v{t.Fatal("actual lexical slot",v.Name())}
   id:=p.Symbols[slot].Type
   if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{t.Fatal("actual physical type",v.Name())}
   ty:=p.Types[id].Go
   want,e:=b.Graph.ActualType(inst.ID,v.Type())
   if e!=nil||want!=ty{t.Fatal("actual checked variable physical owner",v.Name(),e)}
   count:=0
   for _,family:=range inst.sub.localGenericFamilies{if family.origin==origin&&typedIRSameArgs(family.args,args)&&family.concrete==ty{count++}}
   st,ok:=ty.Underlying().(*types.Struct)
   if count!=1||!ok||st.NumFields()!=2||!types.Identical(st.Field(0).Type(),args[0])||!types.Identical(st.Field(1).Type(),args[1]){t.Fatal("actual ordered materialized fields",v.Name())}
   if calleeSymbols[ty]==0{t.Fatal("missing exact inferred generic callee")}
   return id
  }
  xid:=physical(vars["x"],[]types.Type{actualOuter,types.Typ[types.Int]})
  yid:=physical(vars["y"],[]types.Type{types.Typ[types.Int],actualOuter})
  zid:=physical(vars["z"],[]types.Type{actualOuter,types.Typ[types.Int]})
  if xid!=zid||(xid==yid)!=isInt{t.Fatal("actual outer-dependent tuple reuse")}
  local:=map[IRTypeID]bool{xid:true,yid:true}
  for id:=range local{ty:=p.Types[id].Go;if ids[id]||instances[ty]{t.Fatal("cross-outer local nominal identity collapsed")};ids[id]=true;instances[ty]=true}
  var f *IRFunction
  for _,candidate:=range p.Functions{if candidate!=nil&&candidate.Instance==inst.ID&&candidate.Closure==0{
   if f!=nil||candidate.Decl!=decl{t.Fatal("different actual physical enclosing shell")}
   f=candidate
  }}
  if f==nil{t.Fatal("actual physical enclosing function")}
  for _,call:=range calls{
   id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
   if !ok||pkg.Info.Uses[id]!=Keep||len(call.Args)!=1{t.Fatal("actual checked original call")}
   in,ok:=pkg.Info.Instances[id]
   if !ok||typedIRArgLen(in.TypeArgs)!=1{t.Fatal("actual checked inferred argument")}
   ty,e:=b.Graph.ActualType(inst.ID,in.TypeArgs.At(0))
   if e!=nil||calleeSymbols[ty]==0{t.Fatal("actual inferred outer-argument normalization",e)}
   count:=0
   for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
    if op.Op!=IRCall||op.Span!=p.SpanNode(call){continue}
    if op.Symbol!=calleeSymbols[ty]||len(op.Inputs)!=1||len(op.Results)!=1{t.Fatal("actual direct inferred physical call")}
    for _,v:=range []IRValueID{op.Inputs[0],op.Results[0]}{
     if v==0||int(v)>=len(f.Values){t.Fatal("actual inferred physical value")}
     typ:=f.Values[v].Type
     if typ==0||int(typ)>=len(p.Types)||p.Types[typ].Go!=ty||!local[typ]{t.Fatal("different inferred physical call tuple")}
    }
    count++
   }}
   if count!=1{t.Fatal("actual single inferred physical call")}
   callsSeen++
  }
 }
 if len(seenOuter)!=2||len(ids)!=3||len(instances)!=3||len(calleeSymbols)!=3||callsSeen!=6{t.Fatal("actual distinct normalized ordered family totals")}
 t.Log("CONCRETE_LOCAL_GENERIC_FAMILY_OUTER_ARGUMENT_ORDER_ACTUAL outer=2 physical=3 transfer=3 calls=6")
}

func TestTypedIRConcreteLocalGenericFamilyVoidCalls(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const source=`package main

func touch(v int) { _ = v }

func F[A any]() {
 type Box[B any] struct{ V B }
 var x Box[int]
 touch(x.V)
 println(x.V)
}
func main(){ F[int]() }
`
 p,err:=typedIRLocalGenericDeclarationSource(t,source,"a74c4d60ddc2b1f6861015e1ff874adb5fe0a79e707036825e41ccff4d056521")
 if err!=nil{t.Fatal("actual checked source",err)}
 pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("actual checker package")}
 fn,ok:=pkg.Type.Scope().Lookup("F").(*types.Func)
 if !ok||fn==nil{t.Fatal("actual enclosing owner")}
 var decl *ast.FuncDecl
 for _,file:=range pkg.Files{for _,d:=range file.Decls{if f,ok:=d.(*ast.FuncDecl);ok&&pkg.Info.Defs[f.Name]==fn{if decl!=nil{t.Fatal("duplicate owner")};decl=f}}}
 if decl==nil||decl.Body==nil{t.Fatal("actual owner body")}
 var spec *ast.TypeSpec
 var calls []*ast.CallExpr
 for n:=range ast.Preorder(decl.Body){
  switch x:=n.(type){
   case *ast.TypeSpec: if x.TypeParams!=nil{if spec!=nil{t.Fatal("duplicate local owner")};spec=x}
   case *ast.CallExpr: if tv,ok:=pkg.Info.Types[x];ok&&tv.IsVoid(){tuple,ok:=tv.Type.(*types.Tuple);if !ok||tuple!=nil||tv.Value!=nil{t.Fatal("different actual no-value checker metadata")};calls=append(calls,x)}
  }
 }
 if spec==nil||len(calls)!=2{t.Fatal("actual checked local owner and two void calls",len(calls))}
 row,ok:=pkg.typedIRLocalGenericRHS[spec]
 if !ok||row.bodyReceipt==nil||!row.bodyReceipt.current(pkg,decl){t.Fatal("actual original immutable body receipt")}
 for _,call:=range calls{
  saved:=pkg.Info.Types[call]
  delete(pkg.Info.Types,call)
  if row.bodyReceipt.current(pkg,decl){t.Fatal("deleted original void row accepted")}
  pkg.Info.Types[call]=saved
  if !row.bodyReceipt.current(pkg,decl){t.Fatal("exact void row restoration")}
 }
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil||b==nil||b.Graph==nil{t.Fatal("ordinary prepare",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("ordinary lower",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("ordinary verify",err)}
 t.Log("CONCRETE_LOCAL_GENERIC_FAMILY_VOID_CALLS_ACTUAL checked=2 restored=2 verified")
}

func TestTypedIRConcreteLocalGenericFamilyNestedArgument(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const source=`package main

type Meter int

func F[A any]() {
 type Inner[B any] int
 type Outer[B interface{~int}] struct{ Marker int }
 type Alias = Inner[int]
 var i Inner[int]
 var j Inner[Meter]
 var x Outer[Inner[int]]
 var y Outer[Inner[Meter]]
 var z Outer[Alias]
 i,j=11,13
 x.Marker,y.Marker,z.Marker=17,19,23
 z=x
 println(i,int(j),x.Marker,y.Marker,z.Marker)
}
func main(){ F[int]() }
`
 p,err:=typedIRLocalGenericDeclarationSource(t,source,"6d090d5cf14733cc5bb0fee9830bcb5b8cbbc192d1c9a5100ddf17fe48bd81a6")
 if err!=nil{t.Fatal("actual independently checked sibling source",err)}
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil||b==nil||b.Graph==nil{t.Fatal("ordinary prepare",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("ordinary lower",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("ordinary verify",err)}
 pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("actual checked package")}
 owner,ok:=pkg.Type.Scope().Lookup("F").(*types.Func)
 if !ok||owner==nil{t.Fatal("actual enclosing owner")}
 var instance *typedIRInstance
 for _,inst:=range b.Graph.Instances(){if inst.Origin==owner{if instance!=nil{t.Fatal("duplicate owner instance")};instance=inst}}
 if instance==nil||instance.Decl==nil||instance.Decl.Body==nil||instance.sub==nil{t.Fatal("actual enclosing body and substitution")}
 vars:=map[string]*types.Var{}
 origins:=map[string]*types.TypeName{}
 for n:=range ast.Preorder(instance.Decl.Body){
  switch x:=n.(type){
   case *ast.TypeSpec: if x.TypeParams!=nil{obj,ok:=pkg.Info.Defs[x.Name].(*types.TypeName);if !ok||obj==nil||origins[x.Name.Name]!=nil{t.Fatal("actual local sibling owner")};origins[x.Name.Name]=obj}
   case *ast.Ident: if v,ok:=pkg.Info.Defs[x].(*types.Var);ok&&v!=nil{vars[x.Name]=v}
  }
 }
 if len(origins)!=2||origins["Inner"]==nil||origins["Outer"]==nil{t.Fatal("actual independent generic sibling origins")}
 actual:=map[string]types.Type{}
 ids:=map[string]IRTypeID{}
 for _,n:=range []string{"i","j","x","y","z"}{
  v:=vars[n];if v==nil{t.Fatal("missing original physical sample",n)}
  raw,ok:=types.Unalias(v.Type()).(*types.Named)
  if !ok||raw==nil||raw.Origin()==nil||typedIRArgLen(raw.TypeArgs())!=1{t.Fatal("actual checked local raw instance",n)}
  family:="Outer";if n=="i"||n=="j"{family="Inner"}
  if raw.Origin().Obj()!=origins[family]{t.Fatal("different checked sibling origin",n)}
  if family=="Outer"{
   nested,ok:=types.Unalias(raw.TypeArgs().At(0)).(*types.Named)
   if !ok||nested==nil||nested.Origin()==nil||nested.Origin().Obj()!=origins["Inner"]{t.Fatal("actual checked nested sibling argument",n)}
  }
  a,e:=b.Graph.ActualType(instance.ID,v.Type());if e!=nil||a==nil{t.Fatal("actual family normalized argument",n,e)}
  actual[n]=a
  for id:=1;id<len(p.Types);id++{if p.Types[id].Go==a{if ids[n]!=0{t.Fatal("duplicate physical type",n)};ids[n]=IRTypeID(id)}}
  if ids[n]==0{t.Fatal("missing actual physical type",n)}
 }
 if actual["i"]==actual["j"]||ids["i"]==ids["j"]||actual["x"]!=actual["z"]||ids["x"]!=ids["z"]||actual["x"]==actual["y"]||ids["x"]==ids["y"]{t.Fatal("nested sibling alias/nominal identity")}
 if len(instance.sub.localGenericFamilies)!=4||len(instance.sub.localGenericActive)!=0||instance.sub.localGenericUnderlying{t.Fatal("actual committed family roster")}
 for _,f:=range instance.sub.localGenericFamilies{
  if f.origin.Obj()==origins["Outer"]{
   if len(f.args)!=1||f.concrete==nil||f.concrete!=actual["x"]&&f.concrete!=actual["y"]{t.Fatal("actual normalized outer roster")}
   expected:=actual["i"];if f.concrete==actual["y"]{expected=actual["j"]}
   if f.args[0]!=expected{t.Fatal("different exact materialized inner argument")}
  }
 }
 t.Log("CONCRETE_LOCAL_GENERIC_FAMILY_NESTED_ARGUMENT_ACTUAL origins=2 physical=4 alias=1")
}
