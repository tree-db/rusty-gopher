package compiler

import (
    "bytes"
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "strings"
    "testing"
)

const typedIRTransparentRecoveryA=`package main

func get[T ~int](v any) T { return v.(T) }

func good() {
    var v any = int(17)
    result := get[int](v)
    println(result)
}

func bad() {
    var v any = "x"
    get[int](v)
    println("unexpected")
}

func guarded() {
    defer func() {
        println("caught", recover() != nil)
    }()
    bad()
}

func main() {
    good()
    guarded()
    println("after")
}
`
const typedIRTransparentRecoveryB=`package main

func read(v any) int { return v.(int) }

func fail() {
    var v any = false
    read(v)
}

func caught() {
    defer func() {
        println("caught", recover() != nil)
    }()
    fail()
}

func main() {
    caught()
    fail()
}
`
const typedIRTransparentRecoveryOrdinaryCommaOK=`package main

func find[T any](v any) (T, bool) {
    x, ok := v.(T)
    return x, ok
}

func main() {
    var v any = int(17)
    a, aok := find[int](v)
    b, bok := find[bool](v)
    println(a, aok)
    println(b, bok)
}
`
const typedIRTransparentRecoveryNil=`package main

func read(v any) int { return v.(int) }

func fail() {
    var v any
    read(v)
}

func caught() {
    defer func() {
        println("caught", recover() != nil)
    }()
    fail()
}

func main() {
    caught()
    fail()
}
`
const typedIRTransparentRecoveryNamed=`package main

type I interface{ mark() }
type A int
type B int
func (A) mark() {}
func (B) mark() {}

func read[T I](v I) T { return v.(T) }

func fail() {
    var v I = B(5)
    read[A](v)
}

func caught() {
    defer func() {
        println("caught", recover() != nil)
    }()
    fail()
}

func main() {
    caught()
    fail()
}
`

type typedIRTransparentRecoveryFixture struct{
    name,source,stderr string
    exit,transfers int
}
func typedIRTransparentRecoveryFixtures()[]typedIRTransparentRecoveryFixture{
    return []typedIRTransparentRecoveryFixture{
        {"generic",typedIRTransparentRecoveryA,"17\ncaught true\nafter\n",0,2},
        {"ordinary",typedIRTransparentRecoveryB,"caught true\npanic: interface conversion: interface {} is bool, not int\n",2,1},
    }
}
func typedIRTransparentRecoveryCheckMapped(t *testing.T,mapped []byte){
    t.Helper()
    for _,want:=range []string{
        ".assert_concrete::<","dynamic_type().expect(\"verified nonnil ordinary interface sample\").name",
        "recover_interface_assertion(","crate::go_interface::InterfaceValue",
        "crate::go_recover::RecoveryObservation",
    }{if !bytes.Contains(mapped,[]byte(want)){t.Fatalf("missing exact ordinary/observed interface source marker %q",want)}}
    if bytes.Count(mapped,[]byte("recover_interface_assertion("))!=1||
        bytes.Contains(mapped,[]byte("Go interface type assertion failed")){
        t.Fatal("different actual assertion success/mismatch source")
    }
}
func TestTypedIRRecoveryTransparentScalarAssertionSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range typedIRTransparentRecoveryFixtures(){
        for _,layout:=range []string{"default","readable"}{
            t.Run(row.name+"-"+layout,func(t *testing.T){
                p:=readableStraightActualSource(t,row.source)
                p.Compiler.typedIRReadableLocals=layout=="readable"
                p.Compiler.typedIRReadableModules=layout=="readable"
                q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
                if err!=nil||q==nil||s==nil||!s.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary source custody",err)}
                var stage string
                plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
                if plan==nil||plan.transparent==nil{t.Fatal("actual recovery-transparent proof refused",stage)}
                r:=plan.transparent
                if len(r.leaves)!=1||len(r.transfers)!=row.transfers||len(r.callers)!=row.transfers||len(plan.interfaceFrames)!=0||
                    len(plan.interfaceTrapSites)!=0||!r.current(p,q){t.Fatal("different complete ordinary transfer/leaf roster")}
                names:=map[string]bool{}
                for _,edge:=range r.transfers{
                    name,ok:=typedIRRecoverInterfaceTypeName(edge.dynamic);if !ok||names[name]{t.Fatal("different actual incoming dynamic type roster")}
                    names[name]=true
                }
                if row.transfers==2&&(!names["int"]||!names["string"])||row.transfers==1&&!names["bool"]{t.Fatal("different actual incoming scalar type identities",names)}
                if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary transparent assertion source emission",err)}
                if len(p.Files)!=2||p.Files[1].ID!=1||!bytes.Equal(p.Files[1].Source,[]byte(row.source))||!strings.HasSuffix(p.Files[1].Path,".go"){t.Fatal("different exact checked command source")}
                main:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
                if len(main)==0{t.Fatal("missing actual mapped command source")}
                typedIRTransparentRecoveryCheckMapped(t,main)
            })
        }
    }
}
func TestTypedIRRecoveryTransparentScalarAssertionCopied(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRTransparentRecoveryA)
    q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary copied-control source",err)}
    plan:=prepareTypedIRRecover(p,q)
    if plan==nil||plan.transparent==nil||len(plan.transparent.leaves)!=1{t.Fatal("actual complete original plan")}
    var leaf *typedIRRecoverTransparentLeaf
    for _,l:=range plan.transparent.leaves{leaf=l}
    var sample *IRInstr
    for f:=range plan.transparent.callers{for j,i:=range f.Blocks[1].Instrs{
        if i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==constant.Int&&i.Constant.ExactString()=="17"{
            if sample!=nil{t.Fatal("multiple actual original scalar samples")}
            sample=&f.Blocks[1].Instrs[j]
        }
    }}
    if sample==nil||leaf==nil{t.Fatal("missing actual caller scalar/leaf")}
    e:=irRustEmitter{p:p,fn:leaf.owner,interfaces:q,recoverPlan:plan,block:leaf.site.block,instructionIndex:leaf.site.index}
    check:=func(){
        t.Helper()
        if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-typed source custody mutation must remain ordinary verifier-valid",err)}
        if prepareTypedIRRecover(p,q)!=nil||plan.transparent.current(p,q){t.Fatal("different physical sample retained checked transfer authority")}
        if _,handled,err:=e.recoverInstruction(leaf.owner.Blocks[1].Instrs[1]);!handled||err==nil{t.Fatal("stale leaf borrowed old incoming proof")}
    }
    original:=sample.Constant
    sample.Constant=constant.MakeInt64(18);check();sample.Constant=original
    assertion:=&leaf.owner.Blocks[1].Instrs[1]
    oldSpan:=assertion.Span
    assertion.Span=leaf.load.Span;check();assertion.Span=oldSpan
    restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual original recovery proof did not restore")}}
    ret,ok:=leaf.owner.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{t.Fatal("actual generic return")}
    exp,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr)
    if !ok{t.Fatal("actual generic assertion")}
    operand,ok:=ast.Unparen(exp.X).(*ast.Ident)
    term,termOK:=ast.Unparen(leaf.owner.Decl.Type.TypeParams.List[0].Type).(*ast.UnaryExpr)
    if !ok||!termOK||operand.Name!="v"{t.Fatal("actual ~int source constraint/operand")}
    constraint,ck:=ast.Unparen(term.X).(*ast.Ident)
    if !ck||constraint.Name!="int"{t.Fatal("actual ~int type term")}
    formalType,fo:=ast.Unparen(leaf.owner.Decl.Type.Params.List[0].Type).(*ast.Ident)
    resultType,ro:=ast.Unparen(leaf.owner.Decl.Type.Results.List[0].Type).(*ast.Ident)
    if !fo||!ro||formalType.Name!="any"||resultType.Name!="T"{t.Fatal("actual raw generic signature declaration")}
    for _,row:=range []struct{id *ast.Ident;copy string}{{operand,"x"},{constraint,"any"},{formalType,"int"},{resultType,"v"}}{
     original:=row.id.Name;row.id.Name=row.copy;check()
     if copied,yes:=typedIRRecoverTransparentLeafProof(p,q,leaf.owner);yes||copied!=nil{t.Fatal("same-span stale shared leaf admitted")}
     row.id.Name=original;restore()
     if actual,yes:=typedIRRecoverTransparentLeafProof(p,q,leaf.owner);!yes||actual==nil{t.Fatal("actual shared leaf did not restore")}
    }
    t.Log("EXACT_SHARED_TRANSPARENT_OPERAND_AND_TILDE_CONSTRAINT_RESTORED")
    t.Log("EXACT_SHARED_TRANSPARENT_SIGNATURE_SOURCE_RESTORED")
}
// A named constraint's underlying term and an ordinary formal's
// alias are intentionally separate original declarations. Fresh
// CheckExpr at the same use alone cannot detect stale declaration
// syntax when the existing checked object graph remains unchanged.
func TestTypedIRRecoverOriginalTypeDependencySource(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 source:=strings.Replace(typedIRTransparentRecoveryA,"func get[T ~int](v any) T", "type Term = int\ntype Bound interface{~Term}\ntype Value = any\nfunc get[T Bound](v Value) T",1)
 if source==typedIRTransparentRecoveryA{t.Fatal("actual independent named dependency fixture")}
 for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  p:=readableStraightActualSource(t,source)
  p.Compiler.typedIRReadableModules=layout=="readable";p.Compiler.typedIRReadableLocals=layout=="readable"
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual named dependency prepare",err)}
  plan:=prepareTypedIRRecover(p,q)
  if plan==nil||plan.transparent==nil||len(plan.transparent.leaves)!=1{t.Fatal("actual independent equivalent named dependency refused")}
  var leaf *typedIRRecoverTransparentLeaf
  for _,l:=range plan.transparent.leaves{leaf=l}
  if leaf==nil||leaf.owner==nil||leaf.owner.Decl==nil{t.Fatal("actual named dependency leaf")}
  pkg:=p.SourcePackage(leaf.owner.Package)
  origin,ok:=pkg.Info.Defs[leaf.owner.Decl.Name].(*types.Func)
  if !ok||origin==nil{t.Fatal("actual generic declaration")}
  sig,ok:=origin.Type().(*types.Signature)
  if !ok||sig==nil||sig.Params().Len()!=1{t.Fatal("actual generic signature")}
  formal:=leaf.owner.Decl.Type.Params.List[0].Type
  constraintOK:=func()bool{return typedIRRecoverCurrentTypeParamConstraints(p,pkg,leaf.owner.Decl,sig)}
  aliasOK:=func()bool{return typedIRRecoverCurrentTypeExpression(p,pkg,formal,sig.Params().At(0).Type())}
  if !constraintOK()||!aliasOK()||!plan.transparent.current(p,q){t.Fatal("actual original named type dependencies")}
  if layout=="default"{
   specs:=map[string]*ast.TypeSpec{}
   for _,f:=range pkg.Files{ast.Inspect(f,func(n ast.Node)bool{if d,ok:=n.(*ast.TypeSpec);ok{specs[d.Name.Name]=d};return true})}
   for _,name:=range []string{"Term","Bound","Value"}{if specs[name]==nil{t.Fatal("actual type dependency declaration",name)}}
   term,ok:=ast.Unparen(specs["Term"].Type).(*ast.Ident);value,vok:=ast.Unparen(specs["Value"].Type).(*ast.Ident)
   bound,bok:=ast.Unparen(specs["Bound"].Type).(*ast.InterfaceType)
   if !ok||!vok||!bok||len(bound.Methods.List)!=1||term.Name!="int"||value.Name!="any"{t.Fatal("actual independent declaration source")}
   tilde,tok:=ast.Unparen(bound.Methods.List[0].Type).(*ast.UnaryExpr)
   if !tok{t.Fatal("actual embedded shorthand term")}
   named,nok:=ast.Unparen(tilde.X).(*ast.Ident)
   if !nok||named.Name!="Term"{t.Fatal("actual embedded alias dependency")}
   for _,row:=range []struct{id *ast.Ident;replacement string;check func()bool}{
    {term,"any",constraintOK},{named,"byte",constraintOK},{value,"int",aliasOK},
   }{
    original:=row.id.Name;row.id.Name=row.replacement
    if row.check()||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("same-span stale named declaration dependency admitted",original)}
    row.id.Name=original
    if verifyTypedIR(p)!=nil||!constraintOK()||!aliasOK()||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual named declaration dependency inverse",original)}
   }
   t.Log("EXACT_NAMED_TYPE_AND_ALIAS_DECLARATION_DEPENDENCIES_RESTORED")
  }
  if err=emitTypedIR(p,q);err!=nil||len(p.Compiler.files)==0{t.Fatal("actual ordinary named dependency source",err)}
  t.Log("EXACT_NAMED_TYPE_DEPENDENCY_SOURCE",layout)
 })}
}

func TestTypedIRRecoveryTransparentScalarAssertionAdjacent(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range []struct{name,source string}{
        {"nil",typedIRTransparentRecoveryNil},
        {"named-static-interface",typedIRTransparentRecoveryNamed},
        {"reassigned",strings.Replace(typedIRTransparentRecoveryB,"read(v)","v = int(7)\n    read(v)",1)},
        {"retained",strings.Replace(typedIRTransparentRecoveryB,"read(v)","alias := read\n    alias(v)",1)},
        {"second-use",strings.Replace(typedIRTransparentRecoveryB,"read(v)","read(v)\n    println(v==nil)",1)},
        {"forwarded",strings.Replace(typedIRTransparentRecoveryB,"read(v)","w := v\n    read(w)",1)},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,row.source)
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil{t.Fatal("valid adjacent ordinary source before recovery proof",err)}
            if verifyTypedIR(p)!=nil{t.Fatal("valid adjacent actual physical IR")}
            if plan:=prepareTypedIRRecover(p,q);plan!=nil&&plan.transparent!=nil{t.Fatal("unproved adjacent ordinary transfer acquired transparent assertion authority")}
        })
    }
    p:=readableStraightActualSource(t,typedIRTransparentRecoveryOrdinaryCommaOK)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||prepareTypedIRRecover(p,q)!=nil{t.Fatal("ordinary comma-ok control acquired recovery authority",err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary comma-ok source changed",err)}
}
func TestTypedIRRecoveryTransparentScalarAssertionProductionParity(t *testing.T){
    for _,row:=range typedIRTransparentRecoveryFixtures(){
        t.Run(row.name,func(t *testing.T){
            module:="example.test/ordinary-transparent-assertion-"+row.name
            alias:="ordinary_transparent_assertion_"+row.name
            typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
                layout:"readable",canonicalRecover:true,
                source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":row.source},
                aliases:map[string]string{module:alias},packages:map[string]string{"main.go":module},
                expectedExit:row.exit,expectedStderr:row.stderr,
                verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
                    for _,dir:=range []string{plain,readable}{typedIRTransparentRecoveryCheckMapped(t,readFile(dir,"src/go/main.rs"))}
                },
            })
        })
    }
}
