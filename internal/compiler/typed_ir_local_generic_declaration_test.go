package compiler

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

const typedIRLocalGenericDeclarationNeutral=`package main
func F[A any](v A) { type Local[B any] struct{ V B }; _ = v }
func main(){
 type Unused[B any] struct{ V B }
 type U[_ any] int
 type Alias = U[int]
 var a U[int]
 var b U[string]
 var aliased Alias
 type Concrete int
 var c Concrete
 a=U[int](1)
 b=U[string](2)
 aliased=a
 c=Concrete(3)
 { type U[_ any] int; var shadow U[int]; shadow=U[int](4); _=shadow }
 _=a
 _=b
 _=aliased
 _=c
 F[int](5)
}
`
const typedIRLocalGenericDeclarationOriginalSource=`// run

// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This test case stress tests a number of subtle cases involving
// nested type-parameterized declarations. At a high-level, it
// declares a generic function that contains a generic type
// declaration:
//
//	func F[A intish]() {
//		type T[B intish] struct{}
//
//		// store reflect.Type tuple (A, B, F[A].T[B]) in tests
//	}
//
// It then instantiates this function with a variety of type arguments
// for A and B. Particularly tricky things like shadowed types.
//
// From this data it tests two things:
//
// 1. Given tuples (A, B, F[A].T[B]) and (A', B', F[A'].T[B']),
//    F[A].T[B] should be identical to F[A'].T[B'] iff (A, B) is
//    identical to (A', B').
//
// 2. A few of the instantiations are constructed to be identical, and
//    it tests that exactly these pairs are duplicated (by golden
//    output comparison to nested.out).
//
// In both cases, we're effectively using the compiler's existing
// runtime.Type handling (which is well tested) of type identity of A
// and B as a way to help bootstrap testing and validate its new
// runtime.Type handling of F[A].T[B].
//
// This isn't perfect, but it smoked out a handful of issues in
// gotypes2 and unified IR.

package main

import (
	"fmt"
	"reflect"
)

type test struct {
	TArgs    [2]reflect.Type
	Instance reflect.Type
}

var tests []test

type intish interface{ ~int }

type Int int
type GlobalInt = Int // allow access to global Int, even when shadowed

func F[A intish]() {
	add := func(B, T interface{}) {
		tests = append(tests, test{
			TArgs: [2]reflect.Type{
				reflect.TypeOf(A(0)),
				reflect.TypeOf(B),
			},
			Instance: reflect.TypeOf(T),
		})
	}

	type Int int

	type T[B intish] struct{}

	add(int(0), T[int]{})
	add(Int(0), T[Int]{})
	add(GlobalInt(0), T[GlobalInt]{})
	add(A(0), T[A]{}) // NOTE: intentionally dups with int and GlobalInt

	type U[_ any] int
	type V U[int]
	type W V

	add(U[int](0), T[U[int]]{})
	add(U[Int](0), T[U[Int]]{})
	add(U[GlobalInt](0), T[U[GlobalInt]]{})
	add(U[A](0), T[U[A]]{}) // NOTE: intentionally dups with U[int] and U[GlobalInt]
	add(V(0), T[V]{})
	add(W(0), T[W]{})
}

func main() {
	type Int int

	F[int]()
	F[Int]()
	F[GlobalInt]()

	type U[_ any] int
	type V U[int]
	type W V

	F[U[int]]()
	F[U[Int]]()
	F[U[GlobalInt]]()
	F[V]()
	F[W]()

	type X[A any] U[X[A]]

	F[X[int]]()
	F[X[Int]]()
	F[X[GlobalInt]]()

	for j, tj := range tests {
		for i, ti := range tests[:j+1] {
			if (ti.TArgs == tj.TArgs) != (ti.Instance == tj.Instance) {
				fmt.Printf("FAIL: %d,%d: %s, but %s\n", i, j, eq(ti.TArgs, tj.TArgs), eq(ti.Instance, tj.Instance))
			}

			// The test is constructed so we should see a few identical types.
			// See "NOTE" comments above.
			if i != j && ti.Instance == tj.Instance {
				fmt.Printf("%d,%d: %v\n", i, j, ti.Instance)
			}
		}
	}
}

func eq(a, b interface{}) string {
	op := "=="
	if a != b {
		op = "!="
	}
	return fmt.Sprintf("%v %s %v", a, op, b)
}
`
const typedIRLocalGenericDeclarationModule=`module example.test/local_generic_nominal_observation

go 1.26.0
`

func typedIRLocalGenericDeclarationSource(t *testing.T, source, pin string)(*IRProgram,error){
 t.Helper()
 if fmt.Sprintf("%x",sha256.Sum256([]byte(source)))!=pin{t.Fatal("different exact source pin")}
 dir,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
 rows:=map[string]string{"main.go":source,"go.mod":typedIRLocalGenericDeclarationModule}
 if fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRLocalGenericDeclarationModule)))!="d7b5f45849fe32141bd8317e4dad8dbbe46a5a35a1b1b625212747fe1ca130b2"{t.Fatal("different exact module pin")}
 for name,raw:=range rows{
  if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}
 }
 check:=func(){
  t.Helper()
  es,err:=os.ReadDir(dir);if err!=nil||len(es)!=len(rows){t.Fatal("different exact source roster",err)}
  for _,e:=range es{
   want,ok:=rows[e.Name()]
   fi,err:=os.Lstat(filepath.Join(dir,e.Name()))
   if !ok||err!=nil||!fi.Mode().IsRegular()||fi.Mode().Perm()!=0600{t.Fatal("different actual physical source file",e.Name(),err)}
   got,err:=os.ReadFile(filepath.Join(dir,e.Name()))
   if err!=nil||!bytes.Equal(got,[]byte(want)){t.Fatal("different exact source bytes",e.Name(),err)}
  }
 }
 check()
 t.Logf("LOCAL_GENERIC_INPUT bytes=%d sha=%s module_bytes=%d",len(source),pin,len(typedIRLocalGenericDeclarationModule))
 t.Cleanup(func(){check();t.Log("LOCAL_GENERIC_SOURCE_INVERSE",pin)})
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil{return nil,err}
 if p==nil||p.Compiler==nil||p.Entry==0||p.archiveSource!=nil{return nil,fmt.Errorf("different ordinary source program")}
 actual:=0
 for _,f:=range p.Files[1:]{
  if f.Path=="main.go"&&f.AST!=nil&&bytes.Equal(f.Source,[]byte(source)){
   tf:=p.Compiler.fs.File(f.AST.Pos())
   if f.ID==0||p.fileIDs[f.AST]!=f.ID||f.Physical!=filepath.Join(dir,"main.go")||tf==nil||tf.Size()!=len(source){return nil,fmt.Errorf("different actual checked source occurrence")}
   actual++
  }
 }
 if actual!=1{return nil,fmt.Errorf("different actual selected source copy")}
 return p,nil
}


func TestTypedIRLocalGenericDeclarationOrdinary(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 t.Run("neutral",func(t *testing.T){
  p,err:=typedIRLocalGenericDeclarationSource(t,typedIRLocalGenericDeclarationNeutral,"1110f528f89b2cd22bf3bf428dcd880c9d7ebeb585d939e19cb9ec6a51fdb81f")
  if err!=nil{t.Fatal(err)}
  b,err:=prepareTypedIRReachableFunctions(p)
  if err!=nil||b==nil{t.Fatal("actual ordinary graph",err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual ordinary local generic declaration lower",err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal("actual physical verifier",err)}
  pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
  if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("actual checked source")}
  main,ok:=pkg.Type.Scope().Lookup("main").(*types.Func)
  if !ok||main==nil{t.Fatal("actual entry declaration")}
  var inst *typedIRInstance
  frames,templates:=0,0
  for _,x:=range b.Graph.Instances(){
   if x.Package!=pkg||x.Decl==nil||x.Decl.Body==nil{continue}
   for node:=range ast.Preorder(x.Decl.Body){
    spec,ok:=node.(*ast.TypeSpec)
    if !ok||spec.TypeParams==nil{continue}
    if err:=typedIRCheckedLocalGenericDeclaration(b,x,spec);err!=nil{t.Fatal("actual current TypeSpec after ordinary lower",err)}
    templates++
   }
   if x.Origin==main{inst=x;frames++}
  }
  if frames!=1||inst==nil||len(inst.Args)!=0||templates!=4{t.Fatal("complete ordinary and generic-owner template roster",frames,templates)}
  vars:=map[string]*types.Var{}
  var selected *ast.TypeSpec
  for node:=range ast.Preorder(inst.Decl.Body){
   if spec,ok:=node.(*ast.TypeSpec);ok&&spec.Name.Name=="U"&&selected==nil{selected=spec}
   spec,ok:=node.(*ast.ValueSpec);if !ok{continue}
   for _,id:=range spec.Names{
    v,ok:=pkg.Info.Defs[id].(*types.Var)
    if !ok||v==nil||vars[id.Name]!=nil{t.Fatal("different actual local declaration")}
    vars[id.Name]=v
   }
  }
  if len(vars)!=5||selected==nil{t.Fatal("actual ordinary local roster")}
  actualLocal:=func(name string)IRTypeID{
   t.Helper()
   v:=vars[name];sym:=b.locals[inst.ID][v]
   if sym==0||int(sym)>=len(p.Symbols)||p.Symbols[sym].Object!=v{t.Fatal("actual local symbol",name)}
   id:=p.Symbols[sym].Type
   if id==0||int(id)>=len(p.Types){t.Fatal("actual local type",name)}
   actual,e:=inst.sub.Type(v.Type())
   if e!=nil||!typedIRLocalGenericDeclarationTypePresent(actual)||!typedIRLocalGenericDeclarationTypePresent(p.Types[id].Go)||
      !types.Identical(actual,p.Types[id].Go){t.Fatal("physical local type identity",name,e)}
   return id
  }
  a,bID,alias,c,shadow:=actualLocal("a"),actualLocal("b"),actualLocal("aliased"),actualLocal("c"),actualLocal("shadow")
  if a!=alias||a==bID||a==shadow||a==c||bID==shadow||bID==c||shadow==c{t.Fatal("same-layout nominal, alias or shadow identity collapse")}
  raw,ok:=types.Unalias(vars["a"].Type()).(*types.Named)
  if !ok||raw==nil||raw.Origin().Obj()!=pkg.Info.Defs[selected.Name]{t.Fatal("actual source generic type occurrence")}
  copies:=0
  reject:=func(restore func()){
   t.Helper()
   if typedIRCheckedLocalGenericDeclaration(b,inst,selected)==nil{t.Fatal("copied local generic declaration admitted")}
   restore()
   if typedIRCheckedLocalGenericDeclaration(b,inst,selected)!=nil||verifyTypedIR(p)!=nil||actualLocal("a")!=a{t.Fatal("actual physical/source restore")}
   copies++
  }
  def:=pkg.Info.Defs[selected.Name];delete(pkg.Info.Defs,selected.Name);reject(func(){pkg.Info.Defs[selected.Name]=def})
  param:=selected.TypeParams.List[0].Names[0];pd:=pkg.Info.Defs[param]
  delete(pkg.Info.Defs,param);reject(func(){pkg.Info.Defs[param]=pd})
  param.Name="NotBlank";reject(func(){param.Name="_"})
  tv:=pkg.Info.Types[selected.Type];copied:=tv;copied.Type=types.Typ[types.String]
  pkg.Info.Types[selected.Type]=copied;reject(func(){pkg.Info.Types[selected.Type]=tv})
  var typednil *types.Named
  copied=tv;copied.Type=typednil;pkg.Info.Types[selected.Type]=copied;reject(func(){pkg.Info.Types[selected.Type]=tv})
  constraint:=selected.TypeParams.List[0].Type.(*ast.Ident)
  use:=pkg.Info.Uses[constraint];delete(pkg.Info.Uses,constraint);reject(func(){pkg.Info.Uses[constraint]=use})
  priorExplicit:=p.constantEarlyReturnExplicitAppend
  if priorExplicit{t.Fatal("not ordinary source profile")}
  p.constantEarlyReturnExplicitAppend=true;reject(func(){p.constantEarlyReturnExplicitAppend=priorExplicit})
  priorSDK:=p.pureSDKDiagnostic
  if priorSDK!=nil{t.Fatal("not ordinary source profile")}
  p.pureSDKDiagnostic=&typedIRPureSDKDiagnosticSource{};reject(func(){p.pureSDKDiagnostic=priorSDK})
  t.Logf("LOCAL_GENERIC_DECLARATION_ACTUAL templates=%d physical=5 aliases=1 distinct=4 copies=%d",templates,copies)
 })
 t.Run("untouched-original",func(t *testing.T){
  p,err:=typedIRLocalGenericDeclarationSource(t,typedIRLocalGenericDeclarationOriginalSource,"d5877d1c406147c4e9a7b549acc5e17daea98b4858322998e5f176d1cf584113")
  if err!=nil{t.Log("LOCAL_GENERIC_DECLARATION_ORIGINAL_SOURCE_STOP",err);return}
  b,err:=prepareTypedIRReachableFunctions(p)
  if err!=nil{t.Log("LOCAL_GENERIC_DECLARATION_ORIGINAL_GRAPH_STOP",err);return}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Log("LOCAL_GENERIC_DECLARATION_ORIGINAL_LOWER_STOP",err);return}
  if err=verifyTypedIR(p);err!=nil{t.Log("LOCAL_GENERIC_DECLARATION_ORIGINAL_VERIFY_STOP",err);return}
  t.Log("LOCAL_GENERIC_DECLARATION_ORIGINAL_GRAPH_ONLY")
 })
}

// Same-layout substitutions in a declaration-only RHS must never acquire
// nominal authority from Underlying equality alone. The current template
// proof must independently recover the lexical name and explicit instance.
func TestTypedIRLocalGenericDeclarationNominalRHS(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const source=`package main
func main(){
 type Left int
 type Right int
 type Generic[T any] int
 type Direct[T any] Left
 type Other[T any] Right
 type Indexed[T any] Generic[int]
 type Alternative[T any] Generic[string]
 var d Direct[int]
 var i Indexed[int]
 _=d
 _=i
}
`
 p,err:=typedIRLocalGenericDeclarationSource(t,source,"6ae72c640d0e065127098a710f83fb751b128aa243d7b37306b3b86ee8808ede")
 if err!=nil{t.Fatal(err)}
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil||b==nil{t.Fatal("actual ordinary graph",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual nominal template lower",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("actual physical verifier",err)}
 pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("actual checked source")}
 origin,ok:=pkg.Type.Scope().Lookup("main").(*types.Func)
 if !ok||origin==nil{t.Fatal("actual entry origin")}
 var inst *typedIRInstance
 for _,x:=range b.Graph.Instances(){if x.Origin==origin{if inst!=nil{t.Fatal("duplicate actual entry")};inst=x}}
 if inst==nil||inst.Decl==nil||inst.Decl.Body==nil{t.Fatal("actual entry frame")}
 specs:=map[string]*ast.TypeSpec{}
 for node:=range ast.Preorder(inst.Decl.Body){
  if spec,ok:=node.(*ast.TypeSpec);ok&&spec.TypeParams!=nil{
   if typedIRCheckedLocalGenericDeclaration(b,inst,spec)!=nil||specs[spec.Name.Name]!=nil{t.Fatal("actual nominal RHS template")}
   specs[spec.Name.Name]=spec
  }
 }
 if len(specs)!=5{t.Fatal("actual nominal RHS roster",len(specs))}
 direct,other:=specs["Direct"],specs["Other"]
 indexed,alternative:=specs["Indexed"],specs["Alternative"]
 if direct==nil||other==nil||indexed==nil||alternative==nil{t.Fatal("actual named RHS cases")}
 d,dok:=ast.Unparen(direct.Type).(*ast.Ident)
 o,ook:=ast.Unparen(other.Type).(*ast.Ident)
 i,iok:=ast.Unparen(indexed.Type).(*ast.IndexExpr)
 a,aok:=ast.Unparen(alternative.Type).(*ast.IndexExpr)
 if !dok||!ook||!iok||!aok{t.Fatal("actual checked RHS source syntax")}
 ib,ibok:=ast.Unparen(i.X).(*ast.Ident)
 ab,abok:=ast.Unparen(a.X).(*ast.Ident)
 if !ibok||!abok{t.Fatal("actual generic RHS origins")}
 dt,ot:=pkg.Info.Types[d],pkg.Info.Types[o]
 it,at:=pkg.Info.Types[i],pkg.Info.Types[a]
 if !typedIRLocalGenericDeclarationTypePresent(dt.Type)||!typedIRLocalGenericDeclarationTypePresent(ot.Type)||
    !typedIRLocalGenericDeclarationTypePresent(it.Type)||!typedIRLocalGenericDeclarationTypePresent(at.Type)||
    types.Identical(dt.Type,ot.Type)||!types.Identical(dt.Type.Underlying(),ot.Type.Underlying())||
    types.Identical(it.Type,at.Type)||!types.Identical(it.Type.Underlying(),at.Type.Underlying()){t.Fatal("different actual same-layout distinct nominal types")}
 copies:=0
 reject:=func(spec *ast.TypeSpec,restore func()){
  t.Helper()
  e:=typedIRCheckedLocalGenericDeclaration(b,inst,spec)
  restore()
  if e==nil||typedIRCheckedLocalGenericDeclaration(b,inst,spec)!=nil||verifyTypedIR(p)!=nil{t.Fatal("copied nominal RHS admitted or actual restore refused",e)}
  copies++
 }
 pkg.Info.Types[d]=ot
 reject(direct,func(){pkg.Info.Types[d]=dt})
 oldUse:=pkg.Info.Uses[d]
 pkg.Info.Uses[d]=pkg.Info.Uses[o];pkg.Info.Types[d]=ot
 reject(direct,func(){pkg.Info.Uses[d]=oldUse;pkg.Info.Types[d]=dt})
 pkg.Info.Types[i]=at
 reject(indexed,func(){pkg.Info.Types[i]=it})
 first,firstOK:=pkg.Info.Instances[ib];second,secondOK:=pkg.Info.Instances[ab]
 if !firstOK||!secondOK{t.Fatal("actual explicit generic RHS instance metadata")}
 pkg.Info.Instances[ib]=second;pkg.Info.Types[i]=at
 reject(indexed,func(){pkg.Info.Instances[ib]=first;pkg.Info.Types[i]=it})
 delete(pkg.Info.Instances,ib)
 reject(indexed,func(){pkg.Info.Instances[ib]=first})
 // Both borrowed nodes have genuine current Types/Uses/Instances, so the
 // old same-layout checks alone cannot prove they belong to these TypeSpecs.
 directRHS,otherRHS:=direct.Type,other.Type
 indexedRHS,alternativeRHS:=indexed.Type,alternative.Type
 direct.Type=otherRHS
 reject(direct,func(){direct.Type=directRHS})
 indexed.Type=alternativeRHS
 reject(indexed,func(){indexed.Type=indexedRHS})
 // A paired swap keeps every checked RHS occurrence unique in the body.
 direct.Type,other.Type=otherRHS,directRHS
 reject(direct,func(){direct.Type,other.Type=directRHS,otherRHS})
 indexed.Type,alternative.Type=alternativeRHS,indexedRHS
 reject(indexed,func(){indexed.Type,alternative.Type=indexedRHS,alternativeRHS})
 // Original node identity is insufficient if its original source extent changes.
 oldPos:=d.NamePos;d.NamePos=o.NamePos
 reject(direct,func(){d.NamePos=oldPos})
 // Constraint nodes with equal checked any identity are still owned by
 // their original parameter fields, not interchangeable checked uses.
 df,of:=direct.TypeParams.List[0],other.TypeParams.List[0]
 ix,ax:=indexed.TypeParams.List[0],alternative.TypeParams.List[0]
 constraint:=func(field *ast.Field)*ast.Ident{
  t.Helper()
  id,ok:=ast.Unparen(field.Type).(*ast.Ident)
  if !ok||id==nil||id.Name!="any"||pkg.Info.Uses[id]!=types.Universe.Lookup("any"){
   t.Fatal("actual equal constraint lexical binding")
  }
  return id
 }
 dc,oc,ic,ac:=constraint(df),constraint(of),constraint(ix),constraint(ax)
 dtv,otv,itv,atv:=pkg.Info.Types[dc],pkg.Info.Types[oc],pkg.Info.Types[ic],pkg.Info.Types[ac]
 if dc==oc||ic==ac||!dtv.IsType()||!otv.IsType()||!itv.IsType()||!atv.IsType()||
    !typedIRLocalGenericDeclarationTypePresent(dtv.Type)||!typedIRLocalGenericDeclarationTypePresent(otv.Type)||
    !typedIRLocalGenericDeclarationTypePresent(itv.Type)||!typedIRLocalGenericDeclarationTypePresent(atv.Type)||
    !types.Identical(dtv.Type,otv.Type)||!types.Identical(itv.Type,atv.Type){t.Fatal("distinct checked equal constraint occurrences")}
 dct,oct,ict,act:=df.Type,of.Type,ix.Type,ax.Type
 df.Type=oct
 reject(direct,func(){df.Type=dct})
 ix.Type=act
 reject(indexed,func(){ix.Type=ict})
 df.Type,of.Type=oct,dct
 reject(direct,func(){df.Type,of.Type=dct,oct})
 ix.Type,ax.Type=act,ict
 reject(indexed,func(){ix.Type,ax.Type=ict,act})
 constraintPos:=dc.NamePos;dc.NamePos=oc.NamePos
 reject(direct,func(){dc.NamePos=constraintPos})
 t.Logf("LOCAL_GENERIC_NOMINAL_RHS_ACTUAL templates=%d copied=%d restored",len(specs),copies)
}


// Structural and indexed-structural occurrences have to rejoin the live
// checker independently, including nested type parameter, named operand,
// array length and generic instance metadata.
func TestTypedIRLocalGenericDeclarationStructuralRHS(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const source=`package main
func main(){
 type Left int
 type Right int
 const Width=2
 type Generic[T any] int
 type Record[T any] struct{ V T; N Left }
 type Array[T any] [Width]Left
 type Indexed[T any] Generic[struct{ V T; N Left }]
 type Nested[T any] struct{ N Generic[Left] }
 type Empty[T any] struct{}
 var a Record[int]
 _=a
}
`
 p,err:=typedIRLocalGenericDeclarationSource(t,source,"4577b450c22ffdda6e229582940c8d4544ad52104991099ac192941665f06fd9")
 if err!=nil{t.Fatal(err)}
 b,err:=prepareTypedIRReachableFunctions(p)
 if err!=nil||b==nil{t.Fatal("actual ordinary graph",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual structural template lower",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("actual physical verifier",err)}
 pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("actual checked source")}
 origin,ok:=pkg.Type.Scope().Lookup("main").(*types.Func)
 if !ok||origin==nil{t.Fatal("actual entry origin")}
 var inst *typedIRInstance
 for _,x:=range b.Graph.Instances(){if x.Origin==origin{if inst!=nil{t.Fatal("duplicate actual entry")};inst=x}}
 if inst==nil||inst.Decl==nil||inst.Decl.Body==nil{t.Fatal("actual entry frame")}
 specs:=map[string]*ast.TypeSpec{}
 var right *types.TypeName
 var materialized *types.Var
 for node:=range ast.Preorder(inst.Decl.Body){
  switch x:=node.(type){
  case *ast.TypeSpec:
   if x.Name.Name=="Right"{right,_=pkg.Info.Defs[x.Name].(*types.TypeName)}
   if x.TypeParams!=nil{
    if typedIRCheckedLocalGenericDeclaration(b,inst,x)!=nil||specs[x.Name.Name]!=nil{t.Fatal("actual structural RHS template",x.Name.Name)}
    specs[x.Name.Name]=x
   }
  case *ast.ValueSpec:
   for _,id:=range x.Names{if id.Name=="a"{materialized,_=pkg.Info.Defs[id].(*types.Var)}}
  }
 }
 if len(specs)!=6||right==nil||materialized==nil{t.Fatal("actual structural RHS roster",len(specs))}
 actualLocal:=func()IRTypeID{
  t.Helper()
  sym:=b.locals[inst.ID][materialized]
  if sym==0||int(sym)>=len(p.Symbols)||p.Symbols[sym].Object!=materialized{t.Fatal("actual concrete structural symbol")}
  id:=p.Symbols[sym].Type
  if id==0||int(id)>=len(p.Types)||!typedIRLocalGenericDeclarationTypePresent(p.Types[id].Go)||
     !types.Identical(p.Types[id].Go,materialized.Type()){t.Fatal("actual concrete structural type")}
  return id
 }
 physical:=actualLocal()
 occurrence:=func(spec,name string)*ast.Ident{
  t.Helper()
  x:=specs[spec]
  if x==nil{t.Fatal("missing actual template",spec)}
  var found *ast.Ident
  for node:=range ast.Preorder(x.Type){
   if id,ok:=node.(*ast.Ident);ok&&id.Name==name{
    if found!=nil{t.Fatal("duplicate actual lexical child",spec,name)}
    found=id
   }
  }
  if found==nil||pkg.Info.Uses[found]==nil{t.Fatal("missing actual lexical child",spec,name)}
  return found
 }
 copies:=0
 reject:=func(spec string,restore func()){
  t.Helper()
  e:=typedIRCheckedLocalGenericDeclaration(b,inst,specs[spec])
  restore()
  if e==nil||typedIRCheckedLocalGenericDeclaration(b,inst,specs[spec])!=nil||verifyTypedIR(p)!=nil||actualLocal()!=physical{
   t.Fatal("copied structural RHS admitted or actual restore refused",spec,e)
  }
  copies++
 }
 left:=occurrence("Record","Left")
 leftUse,ok:=pkg.Info.Uses[left].(*types.TypeName)
 if !ok||leftUse==nil||leftUse==right||types.Identical(leftUse.Type(),right.Type())||
    !types.Identical(leftUse.Type().Underlying(),right.Type().Underlying()){t.Fatal("actual distinct same-layout nominal child")}
 delete(pkg.Info.Uses,left)
 reject("Record",func(){pkg.Info.Uses[left]=leftUse})
 pkg.Info.Uses[left]=right
 reject("Record",func(){pkg.Info.Uses[left]=leftUse})
 oldName:=left.Name;left.Name=right.Name()
 reject("Record",func(){left.Name=oldName})
 param:=occurrence("Record","T")
 paramUse:=pkg.Info.Uses[param]
 delete(pkg.Info.Uses,param)
 reject("Record",func(){pkg.Info.Uses[param]=paramUse})
 width:=occurrence("Array","Width")
 widthUse:=pkg.Info.Uses[width]
 delete(pkg.Info.Uses,width)
 reject("Array",func(){pkg.Info.Uses[width]=widthUse})
 element:=occurrence("Array","Left")
 prior,ok:=pkg.Info.Types[element]
 if !ok||!prior.IsType(){t.Fatal("actual nested checked array element")}
 stale:=prior;stale.Type=right.Type();pkg.Info.Types[element]=stale
 reject("Array",func(){pkg.Info.Types[element]=prior})
 indexed:=occurrence("Indexed","Left")
 indexedUse:=pkg.Info.Uses[indexed]
 delete(pkg.Info.Uses,indexed)
 reject("Indexed",func(){pkg.Info.Uses[indexed]=indexedUse})
 generic:=occurrence("Nested","Generic")
 checked,ok:=pkg.Info.Instances[generic]
 if !ok{t.Fatal("actual nested explicit generic instance")}
 delete(pkg.Info.Instances,generic)
 reject("Nested",func(){pkg.Info.Instances[generic]=checked})
 t.Logf("LOCAL_GENERIC_STRUCTURAL_RHS_ACTUAL templates=%d copied=%d physical=1 restored",len(specs),copies)
}
