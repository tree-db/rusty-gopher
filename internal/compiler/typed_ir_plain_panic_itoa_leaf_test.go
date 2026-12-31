package compiler

import(
 "bytes"
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

// Same measured independent baseline source, now qualified for exactly
// the owned retained decimal leaf; native modes remain separate.
const typedIRPlainPanicItoaLeafNeutral=`package main
import("fmt";"strconv")
func apply(x int, f func(int)string)string{return f(x)}
func main(){
 s:=apply(-27,strconv.Itoa)
 mode:=MODE
 if mode==0{println(s);return}
 if mode==1{panic(fmt.Sprintf("decimal=%q",s))}
 panic(fmt.Sprintf("empty"))
}
`

func typedIRPlainPanicItoaLeafSource(mode string)string{
 return strings.Replace(typedIRPlainPanicItoaLeafNeutral,"MODE",mode,1)
}

func TestTypedIRPlainPanicItoaLeafSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,mode:=range []string{"0","1"}{
  for _,layout:=range []string{"default","readable"}{
   t.Run(mode+"/"+layout,func(t *testing.T){
    raw:=typedIRPlainPanicItoaLeafSource(mode)
    p:=readableStraightActualSource(t,raw)
    p.Compiler.typedIRReadableModules=layout=="readable"
    p.Compiler.typedIRReadableLocals=layout=="readable"
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil||q.nativeNumError==nil{t.Fatal("actual ordinary retained source",err)}
    f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package)
    strconvPkg,e:=q.actualStockPackage("strconv")
    fmtPkg,e2:=q.actualStockPackage("fmt")
    if src==nil||e!=nil||e2!=nil||strconvPkg==nil||fmtPkg==nil||
      len(q.nativeNumError.itoaReferences)!=1||q.nativeNumError.revalidate()!=nil||
      !typedIRPlainPanicCallbackFreeComposition(p,q)||
      typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,fmtPkg,false)||
      !typedIRPlainPanicTotalFmtLeafMode(p,q,src.Type,fmtPkg,true)||
      !typedIRPlainPanicItoaLeaf(p,q,src.Type,strconvPkg){t.Fatal("different actual independent import receipt",e,e2)}
    if err=typedIRPlainStringPanicScope(p,q,f);err!=nil{t.Fatal("actual closed ordinary scope",err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual mixed retained decimal source emission",err)}
    if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(raw)){t.Fatal("changed fixture source")}
    generated:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
    if bytes.Count(generated,[]byte("crate::go_fmt_scalar::render("))!=2||
     bytes.Count(generated,[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)"))!=2||
     !bytes.Contains(generated,[]byte("crate::go_callable::Func::direct"))||
     !bytes.Contains(generated,[]byte(`format!("{}",`)){t.Fatal("different actual mixed decimal/formatter source roster")}
   })
  }
 }
}

func TestTypedIRPlainPanicItoaLeafAdjacent(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,raw string;mustPrepare bool}{
  {"direct-itoa",strings.Replace(typedIRPlainPanicItoaLeafSource("1"),"mode:=1","println(strconv.Itoa(5));mode:=1",1),true},
  {"dormant-itoa",typedIRPlainPanicItoaLeafSource("1")+"\nfunc unused(){println(strconv.Itoa(7))}\n",true},
  {"dormant-other-api",typedIRPlainPanicItoaLeafSource("1")+"\nfunc unused(){_,_=strconv.Atoi(\"7\")}\n",true},
  {"actual-other-api",strings.Replace(typedIRPlainPanicItoaLeafSource("1"),"mode:=1",`n,e:=strconv.Atoi("7");println(n,e==nil);mode:=1`,1),true},
  {"actual-defer",strings.Replace(typedIRPlainPanicItoaLeafSource("1"),"mode:=1",`defer println("deferred");mode:=1`,1),false},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.raw)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil{
    if row.mustPrepare{t.Fatal("expected existing ordinary preparation",err)}
    t.Logf("ordinary preparation refused independently: %v",err)
    return
   }
   if q==nil||verifyTypedIR(p)!=nil{t.Fatal("missing actual independent ordinary source")}
   f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package)
   imp,e:=q.actualStockPackage("strconv")
   if src==nil||imp==nil||e!=nil{t.Fatal("missing actual imported owner",e)}
   if row.name=="actual-other-api"{
    o:=q.nativeNumError
    if o==nil||o.atoi==nil||o.box==nil{t.Fatal("missing genuine actual native error operation")}
    calls:=0
    for _,fn:=range p.Functions{for _,b:=range fn.Blocks{for _,i:=range b.Instrs{
     if i.Op==IRCall&&o.symbol(i.Symbol)==o.atoi{calls++}
    }}}
    if calls!=1{t.Fatal("different actual native Atoi operation roster",calls)}
   }
   if typedIRPlainPanicItoaLeaf(p,q,src.Type,imp){t.Fatal("different actual out-of-scope retained decimal import accepted")}
   if typedIRPlainStringPanicScope(p,q,f)==nil{t.Fatal("out-of-scope import escaped whole ordinary no-unwind census")}
  })
 }
}

func TestTypedIRPlainPanicItoaLeafCopiedOwner(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 // Add one actual available same-signature generated callable as a
 // source-valid control; the stock source reference remains unique.
 raw:=strings.Replace(typedIRPlainPanicItoaLeafSource("1"),"mode:=1","g:=local;println(g(5));mode:=1",1)+"\nfunc local(x int)string{return \"local\"}\n"
 p:=readableStraightActualSource(t,raw)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||q.nativeNumError==nil||verifyTypedIR(p)!=nil{t.Fatal("actual copied owner source",err)}
 o:=q.nativeNumError
 f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package);imp,e:=q.actualStockPackage("strconv")
 if src==nil||imp==nil||e!=nil||len(o.itoaReferences)!=1||!typedIRPlainPanicItoaLeaf(p,q,src.Type,imp){t.Fatal("missing exact initial receipt",e)}
 receipt:=o.itoaReferences[0];site:=receipt.ref
 op:=f.Blocks[site.block].Instrs[site.index]
 var alternate IRInstr
 for _,b:=range f.Blocks{for _,i:=range b.Instrs{
  if i.Op==IRFuncRef&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==src.Type.Scope().Lookup("local"){alternate=i}
 }}
 if alternate.Symbol==0||alternate.Type!=op.Type{t.Fatal("missing same-signature different generated reference")}
 edited:=typedIRMethodSiteCloneInstruction(op)
 edited.Symbol,edited.Instance=alternate.Symbol,alternate.Instance
 f.Blocks[site.block].Instrs[site.index]=edited
 ordinary:=verifyTypedIR(p)
 fresh:=typedIRPlainPanicItoaLeaf(p,q,src.Type,imp)
 stale:=o.revalidateItoaReferences()
 scope:=typedIRPlainStringPanicScope(p,q,f)
 f.Blocks[site.block].Instrs[site.index]=op
 if ordinary!=nil||fresh||stale==nil||scope==nil||verifyTypedIR(p)!=nil||o.revalidateItoaReferences()!=nil||
   !typedIRPlainPanicItoaLeaf(p,q,src.Type,imp)||typedIRPlainStringPanicScope(p,q,f)!=nil{t.Fatal("different copied physical reference accepted",ordinary,fresh,stale,scope)}
 // Copied terminal source object invalidates the immutable formal
 // receipt while the physical ordinary verifier still succeeds.
 id,ok:=ast.Unparen(receipt.terminals[0].source.Fun).(*ast.Ident)
 if !ok{t.Fatal("missing exact terminal source identifier")}
 old:=src.Info.Uses[id]
 src.Info.Uses[id]=src.Type.Scope().Lookup("local")
 ordinary=verifyTypedIR(p)
 fresh=typedIRPlainPanicItoaLeaf(p,q,src.Type,imp)
 stale=o.revalidateItoaReferences()
 src.Info.Uses[id]=old
 if ordinary!=nil||fresh||stale==nil||verifyTypedIR(p)!=nil||o.revalidateItoaReferences()!=nil||
   !typedIRPlainPanicItoaLeaf(p,q,src.Type,imp){t.Fatal("copied terminal source accepted",ordinary,fresh,stale)}
 // Add a second lexical stock occurrence using the actual distinct
 // source name; leave the old physical retained receipt unchanged.
 var alternateID *ast.Ident
 for id,obj:=range src.Info.Uses{
  if obj==src.Type.Scope().Lookup("local"){if alternateID!=nil{t.Fatal("different actual local use roster")};alternateID=id}
 }
 if alternateID==nil{t.Fatal("missing independent lexical use")}
 old=src.Info.Uses[alternateID]
 src.Info.Uses[alternateID]=o.itoa
 ordinary=verifyTypedIR(p)
 fresh=typedIRPlainPanicItoaLeaf(p,q,src.Type,imp)
 src.Info.Uses[alternateID]=old
 if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||o.revalidateItoaReferences()!=nil||
   !typedIRPlainPanicItoaLeaf(p,q,src.Type,imp){t.Fatal("extra copied lexical import use accepted",ordinary,fresh)}
 // A copied external symbol in the generated package's global
 // roster is structurally malformed (its native symbol has no local
 // package ID). Independently reject it in this import census, then
 // restore the exact original roster. Do not describe it as an
 // ordinary-verifier-valid copy like the same-signature ref above.
 if site.symbol==0||int(site.symbol)>=len(p.Symbols)||p.Symbols[site.symbol].Package!=0||
    f.Package==0||int(f.Package)>=len(p.Packages){t.Fatal("different native global copy setup")}
 pkg:=&p.Packages[f.Package]
 oldGlobals:=pkg.Globals
 pkg.Globals=append(append([]IRSymbolID{},oldGlobals...),site.symbol)
 ordinary=verifyTypedIR(p)
 fresh=typedIRPlainPanicItoaLeaf(p,q,src.Type,imp)
 pkg.Globals=oldGlobals
 if ordinary==nil||fresh||verifyTypedIR(p)!=nil||o.revalidateItoaReferences()!=nil||
    !typedIRPlainPanicItoaLeaf(p,q,src.Type,imp){t.Fatal("copied malformed global roster accepted",ordinary,fresh)}
 // A shared demanded Error signature is not an actual native
 // receiver; copied concrete activation or binding metadata is.
 if !q.demanded[o.errorKey]||q.boxed[o.pointerID]||q.boxed[o.recordID]||
    q.fmtNestedMethods[o.pointerID]!=0||q.fmtNestedMethods[o.recordID]!=0||
    len(q.nativeNumErrorMethods)!=0{t.Fatal("different actual shared demand/receiver baseline")}
 checkActivation:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRPlainPanicItoaLeaf(p,q,src.Type,imp)
  restore()
  if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||o.revalidateItoaReferences()!=nil||
    !typedIRPlainPanicItoaLeaf(p,q,src.Type,imp){t.Fatal(label,ordinary,fresh)}
 }
 oldBoxed:=q.boxed
 q.boxed=map[IRTypeID]bool{}
 for id,value:=range oldBoxed{q.boxed[id]=value}
 q.boxed[o.pointerID]=true
 checkActivation("copied concrete native pointer box",func(){q.boxed=oldBoxed})
 q.boxed=map[IRTypeID]bool{}
 for id,value:=range oldBoxed{q.boxed[id]=value}
 q.boxed[o.recordID]=true
 checkActivation("copied concrete native record box",func(){q.boxed=oldBoxed})
 oldNested:=q.fmtNestedMethods
 q.fmtNestedMethods=map[IRTypeID]typedIRMethodID{}
 for id,value:=range oldNested{q.fmtNestedMethods[id]=value}
 q.fmtNestedMethods[o.pointerID]=o.errorKey
 checkActivation("copied concrete native nested selection",func(){q.fmtNestedMethods=oldNested})
 q.fmtNestedMethods=map[IRTypeID]typedIRMethodID{}
 for id,value:=range oldNested{q.fmtNestedMethods[id]=value}
 q.fmtNestedMethods[o.recordID]=o.errorKey
 checkActivation("copied concrete native record nested selection",func(){q.fmtNestedMethods=oldNested})
 selection:=types.NewMethodSet(o.ptr).Lookup(imp,"Error")
 if selection==nil||selection.Obj()!=o.errorMethod{t.Fatal("missing actual canonical native method selection")}
 oldNative:=q.nativeNumErrorMethods
 q.nativeNumErrorMethods=map[*types.Selection]typedIRNumErrorMethod{selection:typedIRNumErrorText}
 checkActivation("copied concrete native Error binding",func(){q.nativeNumErrorMethods=oldNative})
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual restored source emission",err)}
 // The substitute source object really is a distinct checked local
 // function of the same canonical signature, not a syntax-only name.
 if fn,ok:=old.(*types.Func);!ok||fn.Pkg()!=src.Type||fn==o.itoa{t.Fatal("different actual alternate function")}
}
