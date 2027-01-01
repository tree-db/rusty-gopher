package compiler

import(
 "bytes"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

func typedIRNonemptyCapturedInterfaceFixtures()[]struct{name,source string;want bool}{
 return[]struct{name,source string;want bool}{
  {"old-empty-scalar",`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = 17
    invoke(func(){ read[bool](v) })
    println("after")
}
`,false},
  {"two-required-match",`package main
type I interface{Tag(int) int; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=N(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,true},
  {"two-required-mismatch",`package main
type I interface{Tag(int) int; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,true},
  {"required-subset",`package main
type I interface{Tag(int) int}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,true},
  {"distinct-interface-same-shape",`package main
type I interface{Tag(int) int; Mark() bool}
type J interface{Tag(int) int; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T J](v J)T{return v.(T)}
func main(){var a I=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,false},
  {"demanded-interface-method",`package main
type I interface{Tag(int) int; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=M(17);invoke(func(){println("before");println(a.Tag(1)); read[N](a);println("after leaf")});println("after caller")}
`,false},
  {"direct-static-method",`package main
type I interface{Tag(int) int; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){println(M(17).Tag(1));var a I=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,false},
  {"retained-result",`package main
type I interface{Tag(int) int; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=N(17);invoke(func(){println("before");println(read[N](a));println("after leaf")});println("after caller")}
`,false},
  {"pointer-only",`package main
type I interface{Tag(int) int; Mark() bool}
type N int
type M int
func(*N)Tag(x int)int{return x+1}
func(*M)Tag(x int)int{return x-1}
func(*N)Mark()bool{return true}
func(*M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){n:=N(17);var a I=&n;invoke(func(){read[*N](a)})}
`,false},
  {"nil-interface",`package main
type I interface{Tag(int) int; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I;invoke(func(){read[N](a)})}
`,false},
  {"embedded-interface",`package main
type J interface{Tag(int) int}
type I interface{J; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,false},
  {"generic-interface",`package main
type I[A any] interface{Tag(A) A; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I[int]](v I[int])T{return v.(T)}
func main(){var a I[int]=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,false},
  {"ordinary-comma-ok",`package main
type I interface{Tag(int) int; Mark() bool}
type N int
type M int
func(N)Tag(x int)int{return x+1}
func(M)Tag(x int)int{return x-1}
func(N)Mark()bool{return true}
func(M)Mark()bool{return false}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=M(17);v,ok:=a.(N);println(v,ok)}
`,false},
 }
}

func TestCUninstalledNonemptyIdentity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 cases:=typedIRNonemptyCapturedInterfaceFixtures()
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){
  dir:=t.TempDir();source:=[]byte(c.source);mod:=[]byte("module example.test/nonemptycarrierdgamma\n\ngo 1.23\n")
  for name,data:=range map[string][]byte{"main.go":source,"go.mod":mod}{if err:=os.WriteFile(filepath.Join(dir,name),data,0600);err!=nil{t.Fatal(err)}}
  t.Cleanup(func(){
   files,err:=os.ReadDir(dir);if err!=nil||len(files)!=2{t.Error("input roster inverse",err);return}
   for name,want:=range map[string][]byte{"main.go":source,"go.mod":mod}{p:=filepath.Join(dir,name);st,e:=os.Lstat(p);raw,e2:=os.ReadFile(p);if e!=nil||e2!=nil||!st.Mode().IsRegular()||!bytes.Equal(raw,want){t.Error("input inverse",name,e,e2)}}
   t.Log("EXACT_INPUT_INVERSE")
  })
  p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("previous actual lower",err)}
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil{t.Fatal("previous actual prepare",err)}
  r,yes:=typedIRRecoverNonemptyIdentity(p,q)
  if yes!=c.want||(r!=nil)!=yes{t.Fatalf("independent receipt=%t want=%t",yes,c.want)}
  if c.name=="old-empty-scalar"&&prepareTypedIRRecover(p,q)==nil{t.Fatal("old scalar plan")}
  if !yes{return}
  if len(p.Compiler.files)!=0{t.Fatal("uninstalled proof emitted files")}
  t.Logf("EXACT_NONEMPTY_IDENTITY id=%d dynamic=%d result=%d cell=%d formal=%d",r.interfaceID,r.dynamic,r.result,r.cell,r.formal)
  if c.name!="two-required-mismatch"{return}
  reject:=func(name string,restore func()){
   t.Helper()
   next,ok:=typedIRRecoverNonemptyIdentity(p,q);restore()
   if ok||next!=nil{t.Fatal("copied current metadata admitted",name)}
   next,ok=typedIRRecoverNonemptyIdentity(p,q)
   if !ok||next==nil||*next!=*r{t.Fatal("receipt restore",name)}
   t.Log("EXACT_COPY_REFUSED_RESTORED",name)
  }
  pkg:=p.SourcePackage(r.owner.Package)
  var ts *ast.TypeSpec
  for _,f:=range pkg.Files{ast.Inspect(f,func(n ast.Node)bool{x,ok:=n.(*ast.TypeSpec);if ok&&pkg.Info.Defs[x.Name]==r.carrier.Obj(){ts=x};return true})}
  if ts==nil{t.Fatal("actual carrier declaration")}
  var methodDecl *ast.FuncDecl
  for _,file:=range pkg.Files{for _,raw:=range file.Decls{if fd,ok:=raw.(*ast.FuncDecl);ok&&fd.Recv!=nil&&fd.Name.Name=="Tag"{
   if recv,ok:=ast.Unparen(fd.Recv.List[0].Type).(*ast.Ident);ok&&recv.Name=="M"{methodDecl=fd}
  }}}
  if methodDecl==nil||methodDecl.Type==nil||len(methodDecl.Type.Params.List)!=1{t.Fatal("actual concrete dormant method signature")}
  methodArg,ok:=ast.Unparen(methodDecl.Type.Params.List[0].Type).(*ast.Ident)
  if !ok||methodArg.Name!="int"{t.Fatal("actual concrete dormant method parameter")}
  methodArg.Name="any";reject("current-dormant-method-signature",func(){methodArg.Name="int"})
  closure:=q.familyBindings.Graph.Closure(r.target.Closure)
  if closure==nil||closure.Literal==nil||closure.Literal.Type==nil{t.Fatal("actual nonempty transferred callback signature")}
  callbackType:=closure.Literal.Type;borrowedCallbackType:=*callbackType;closure.Literal.Type=&borrowedCallbackType
  reject("current-transferred-callback-signature",func(){closure.Literal.Type=callbackType})
  rhs:=ast.Unparen(ts.Type)
  oldTV:=pkg.Info.Types[rhs];delete(pkg.Info.Types,rhs);reject("checked-interface-type",func(){pkg.Info.Types[rhs]=oldTV})
  decl:=rhs.(*ast.InterfaceType);a,b:=decl.Methods.List[0].Names[0],decl.Methods.List[1].Names[0]
  aDef,bDef:=pkg.Info.Defs[a],pkg.Info.Defs[b];pkg.Info.Defs[a],pkg.Info.Defs[b]=bDef,aDef;reject("checked-interface-field-defs",func(){pkg.Info.Defs[a],pkg.Info.Defs[b]=aDef,bDef})
  oldKey:=q.methods[0];q.methods[0].Signature=nil;reject("required-registry-signature",func(){q.methods[0]=oldKey})
  q.demanded[oldKey.ID]=true;reject("method-demand",func(){delete(q.demanded,oldKey.ID)})
  oldRow:=p.Types[r.interfaceID];p.Types[r.interfaceID].Underlying=r.interfaceID;reject("physical-underlying-row",func(){p.Types[r.interfaceID]=oldRow})
  oldSymbol:=p.Symbols[r.formal];p.Symbols[r.formal].Type=r.dynamic;reject("physical-formal-identity",func(){p.Symbols[r.formal]=oldSymbol})
  block:=r.target.Blocks[r.transfer.block];oldCall:=block.Instrs[r.transfer.index];block.Instrs[r.transfer.index].Type=r.interfaceID;reject("physical-call-type",func(){block.Instrs[r.transfer.index]=oldCall})
  block=r.leaf.Blocks[r.assertion.block];oldAssert:=block.Instrs[r.assertion.index];block.Instrs[r.assertion.index].Type=r.dynamic;reject("physical-assertion-target",func(){block.Instrs[r.assertion.index]=oldAssert})
  src:=typedIRRecoverSourceCall(p,r.target,oldCall,false);arg:=ast.Unparen(src.Args[0]).(*ast.Ident);oldUse:=pkg.Info.Uses[arg];pkg.Info.Uses[arg]=p.Symbols[r.formal].Object;reject("copied-source-argument",func(){pkg.Info.Uses[arg]=oldUse})
  var dyn,res *typedIRDynamicType
  for _,d:=range q.dynamic{if d.ID==r.dynamic{dyn=d};if d.ID==r.result{res=d}}
  if dyn==nil||res==nil{t.Fatal("actual descriptors")}
  oldMethod:=dyn.Methods[0];dyn.Methods[0].Index=[]int{999};reject("copied-dynamic-selection-index",func(){dyn.Methods[0]=oldMethod})
  var conversion *ast.CallExpr
  cell:=p.Symbols[r.cell].Object
  ast.Inspect(r.owner.Body,func(node ast.Node)bool{if _,ok:=node.(*ast.FuncLit);ok{return false};v,ok:=node.(*ast.ValueSpec);if ok&&len(v.Names)==1&&pkg.Info.Defs[v.Names[0]]==cell{conversion,_=ast.Unparen(v.Values[0]).(*ast.CallExpr)};return true})
  if conversion==nil{t.Fatal("actual named dynamic conversion")}
  convID:=ast.Unparen(conversion.Fun).(*ast.Ident);lit:=ast.Unparen(conversion.Args[0]).(*ast.BasicLit)
  convUse:=pkg.Info.Uses[convID];convTV:=pkg.Info.Types[convID];wholeTV:=pkg.Info.Types[conversion]
  targetNamed:=types.Unalias(res.Go).(*types.Named)
  changedType:=convTV;changedType.Type=targetNamed;changedWhole:=wholeTV;changedWhole.Type=targetNamed
  pkg.Info.Uses[convID]=targetNamed.Obj();pkg.Info.Types[convID]=changedType;pkg.Info.Types[conversion]=changedWhole
  ownerBlock:=r.owner.Blocks[r.box.block];oldSample:=ownerBlock.Instrs[r.box.index-1];sampleValue:=oldSample.Results[0];oldValue:=r.owner.Values[sampleValue]
  ownerBlock.Instrs[r.box.index-1].Type=r.result;r.owner.Values[sampleValue].Type=r.result
  reject("paired-dynamic-conversion-source-physical-retarget",func(){pkg.Info.Uses[convID]=convUse;pkg.Info.Types[convID]=convTV;pkg.Info.Types[conversion]=wholeTV;ownerBlock.Instrs[r.box.index-1]=oldSample;r.owner.Values[sampleValue]=oldValue})
  literalValue:=lit.Value;lit.Value="18";reject("current-source-literal-retarget",func(){lit.Value=literalValue})
  literalTV,known:=pkg.Info.Types[lit]
  if !known||!literalTV.IsValue()||!types.Identical(literalTV.Type,wholeTV.Type){t.Fatal("actual checked literal conversion type")}
  copiedLiteralTV:=literalTV;copiedLiteralTV.Type=targetNamed
  pkg.Info.Types[lit]=copiedLiteralTV;reject("copied-literal-type-only",func(){pkg.Info.Types[lit]=literalTV})
  var nilLiteralNamed *types.Named
  copiedLiteralTV.Type=nilLiteralNamed
  pkg.Info.Types[lit]=copiedLiteralTV;reject("copied-literal-typed-nil",func(){pkg.Info.Types[lit]=literalTV})
  var nilConversionAlias *types.Alias
  for _,row:=range []struct{expr ast.Expr;bad types.Type}{
   {conversion,nilLiteralNamed},{conversion,nilConversionAlias},{convID,nilLiteralNamed},{rhs,(*types.Interface)(nil)},
  }{
   tv,ok:=pkg.Info.Types[row.expr];if !ok||tv.Type==nil{t.Fatal("actual checked nonempty source")}
   copied:=tv;copied.Type=row.bad;pkg.Info.Types[row.expr]=copied
   reject("copied-nonempty-checked-typed-nil",func(){pkg.Info.Types[row.expr]=tv})
  }
  indexed:=ast.Unparen(src.Fun).(*ast.IndexExpr);fnID:=ast.Unparen(indexed.X).(*ast.Ident);typeID:=ast.Unparen(indexed.Index).(*ast.Ident)
  instMeta:=pkg.Info.Instances[fnID];delete(pkg.Info.Instances,fnID);reject("explicit-current-instance-delete",func(){pkg.Info.Instances[fnID]=instMeta})
  typeUse:=pkg.Info.Uses[typeID];typeTV:=pkg.Info.Types[typeID];copiedTV:=typeTV;copiedTV.Type=dyn.Go
  pkg.Info.Uses[typeID]=types.Unalias(dyn.Go).(*types.Named).Obj();pkg.Info.Types[typeID]=copiedTV
  reject("explicit-current-type-argument-retarget",func(){pkg.Info.Uses[typeID]=typeUse;pkg.Info.Types[typeID]=typeTV})
  funTV:=pkg.Info.Types[indexed];delete(pkg.Info.Types,indexed);reject("explicit-current-call-signature-delete",func(){pkg.Info.Types[indexed]=funTV})
  ret,ok:=r.leaf.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{t.Fatal("actual leaf return")}
  assertion,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr);if !ok||assertion.Type==nil{t.Fatal("actual leaf assertion")}
  targetID,ok:=ast.Unparen(assertion.Type).(*ast.Ident);if !ok||pkg.Info.Uses[targetID]==nil{t.Fatal("actual assertion type-name binding")}
  use:=pkg.Info.Uses[targetID];delete(pkg.Info.Uses,targetID);reject("current-assertion-type-use-delete",func(){pkg.Info.Uses[targetID]=use})
  pkg.Info.Uses[targetID]=targetNamed.Obj();reject("current-assertion-type-use-retarget",func(){pkg.Info.Uses[targetID]=use})
  constraint,ck:=ast.Unparen(r.leaf.Decl.Type.TypeParams.List[0].Type).(*ast.Ident)
  if !ck||constraint.Name!="I"{t.Fatal("actual named interface constraint")}
  constraint.Name="N";reject("current-named-interface-constraint",func(){constraint.Name="I"})
  operand,ck:=ast.Unparen(assertion.X).(*ast.Ident)
  if !ck||operand.Name!="v"{t.Fatal("actual named interface operand")}
  operand.Name="x";reject("current-named-interface-operand",func(){operand.Name="v"})
  restoreOperand:=typedIRRecoverMixedCloneIdent(t,pkg,&assertion.X)
  reject("current-original-assertion-operand",restoreOperand)
  formalType,fo:=ast.Unparen(r.leaf.Decl.Type.Params.List[0].Type).(*ast.Ident)
  resultType,ro:=ast.Unparen(r.leaf.Decl.Type.Results.List[0].Type).(*ast.Ident)
  if !fo||!ro||formalType.Name!="I"||resultType.Name!="T"{t.Fatal("actual nonempty raw signature")}
  formalType.Name="N";reject("current-named-interface-formal-type",func(){formalType.Name="I"})
  resultType.Name="N";reject("current-named-interface-result-type",func(){resultType.Name="T"})
  resultTV,known:=pkg.Info.Types[assertion]
  if !known||!resultTV.IsValue()||!types.Identical(resultTV.Type,pkg.Info.Types[targetID].Type)||types.Identical(resultTV.Type,res.Go){t.Fatal("actual distinct pre-specialization assertion result")}
  copiedResult:=resultTV;copiedResult.Type=res.Go;pkg.Info.Types[assertion]=copiedResult
  reject("copied-prespecialized-assertion-result",func(){pkg.Info.Types[assertion]=resultTV})
  priorPlaces:=r.owner.Places
  copiedPlace:=priorPlaces[ownerBlock.Instrs[r.box.index+2].Places[0]];copiedPlace.ID=IRPlaceID(len(priorPlaces))
  r.owner.Places=append(append([]IRPlace(nil),priorPlaces...),copiedPlace)
  reject("extra-current-captured-cell-place",func(){r.owner.Places=priorPlaces})
  oldInstrs:=ownerBlock.Instrs
  extraStore:=oldInstrs[r.box.index+2];r.owner.Blocks[r.box.block].Instrs=append(append([]IRInstr(nil),oldInstrs...),extraStore)
  reject("extra-current-captured-cell-store",func(){r.owner.Blocks[r.box.block].Instrs=oldInstrs})
  if verifyTypedIR(p)!=nil||len(p.Compiler.files)!=0{t.Fatal("actual inverse")}
 })}
}

func TestCNonemptyCapturedInterfaceComposition(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 cases:=typedIRNonemptyCapturedInterfaceFixtures()
 for _,row:=range cases{
  layouts:=[]string{"default"}
  if row.want{layouts=append(layouts,"readable")}
  for _,layout:=range layouts{t.Run(row.name+"-"+layout,func(t *testing.T){
   dir:=t.TempDir();data:=map[string][]byte{"main.go":[]byte(row.source),"go.mod":[]byte("module example.test/nonemptycarrierdgamma\n\ngo 1.23\n")}
   for name,raw:=range data{if err:=os.WriteFile(filepath.Join(dir,name),raw,0600);err!=nil{t.Fatal(err)}}
   t.Cleanup(func(){entries,err:=os.ReadDir(dir);if err!=nil||len(entries)!=2{t.Error("source inverse roster",err);return};for name,want:=range data{p:=filepath.Join(dir,name);st,e:=os.Lstat(p);got,e2:=os.ReadFile(p);if e!=nil||e2!=nil||!st.Mode().IsRegular()||!bytes.Equal(got,want){t.Error("source inverse",name,e,e2)}}})
   p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("actual prior source lower",err)}
   p.Compiler.typedIRReadableModules=layout=="readable";p.Compiler.typedIRReadableLocals=layout=="readable"
   q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual prior source prepare",err)}
   var stage string
   plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
   var c *typedIRRecoverCapturedInterfaceReceipt
   if plan!=nil&&plan.transparent!=nil{c=plan.transparent.carrier}
   if !row.want{
    if c!=nil&&c.nonempty!=nil{t.Fatal("unproved nonempty carrier admitted",row.name)}
    if row.name=="old-empty-scalar"&&(plan==nil||c==nil||c.nonempty!=nil){t.Fatal("old scalar route changed",stage)}
    return
   }
   if plan==nil||plan.formals==nil||plan.transparent==nil||c==nil||c.nonempty==nil||
      !plan.formals.current(p,q)||!plan.transparent.current(p,q)||len(plan.formals.captured)!=1||
      len(plan.transparent.callers)!=2||len(plan.transparent.leaves)!=1||len(plan.transparent.transfers)!=1||len(plan.literals)!=1{t.Fatal("actual composed same-I carrier refused",stage)}
   fresh,ok:=typedIRRecoverNonemptyIdentity(p,q);if !ok||fresh==nil||*fresh!=*c.nonempty||c.transfer==nil||c.leaf==nil||
      fresh.leaf!=c.leaf.owner||fresh.transfer!=c.transfer.site||fresh.result!=c.leaf.resultKey||
      !typedIRRecoverCapturedScalar(p,q,c.ownerData.owner,c.dynamic,true)||!typedIRRecoverCapturedScalar(p,q,c.leaf.owner,c.leaf.result,false){t.Fatal("different composed carrier witness")}
   if types.Identical(c.dynamic,c.leaf.result)!=(row.name=="two-required-match"){t.Fatal("different exact dynamic/result identity")}
   if leaf,ok:=typedIRRecoverTransparentLeafProof(p,q,c.leaf.owner);ok||leaf!=nil{t.Fatal("nonempty escaped captured-only route")}
   if row.name=="two-required-mismatch"&&layout=="default"{
    old:=*c.nonempty;c.nonempty.interfaceID=c.nonempty.dynamic
    if plan.transparent.current(p,q){t.Fatal("copied witness admitted")}
    *c.nonempty=old
    if !plan.transparent.current(p,q)||!plan.formals.current(p,q){t.Fatal("witness restore")}
    physical:=p.Types[fresh.interfaceID];p.Types[fresh.interfaceID].Underlying=fresh.interfaceID
    if plan.formals.current(p,q)||plan.transparent.current(p,q){t.Fatal("copied current carrier identity admitted")}
    p.Types[fresh.interfaceID]=physical
    if !plan.formals.current(p,q)||!plan.transparent.current(p,q){t.Fatal("current carrier identity restore")}
    pkg:=p.SourcePackage(fresh.owner.Package)
    originalRejected:=func(){t.Helper();r,ok:=typedIRRecoverNonemptyIdentity(p,q);if ok||r!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("stale original nonempty method/callback source admitted")}}
    originalRestored:=func(){t.Helper();if !plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil||verifyTypedIR(p)!=nil{t.Fatal("original nonempty source role did not restore")}}
    var methodDecl *ast.FuncDecl
    for _,file:=range pkg.Files{for _,raw:=range file.Decls{if fd,ok:=raw.(*ast.FuncDecl);ok&&fd.Recv!=nil&&fd.Name.Name=="Tag"{
     if recv,ok:=ast.Unparen(fd.Recv.List[0].Type).(*ast.Ident);ok&&recv.Name=="M"{methodDecl=fd}
    }}}
    if methodDecl==nil||methodDecl.Type==nil||len(methodDecl.Type.Params.List)!=1{t.Fatal("actual composed dormant method signature")}
    methodArg,ok:=ast.Unparen(methodDecl.Type.Params.List[0].Type).(*ast.Ident)
    if !ok||methodArg.Name!="int"{t.Fatal("actual composed dormant method parameter")}
    methodArg.Name="any";originalRejected();methodArg.Name="int";originalRestored()
    closure:=q.familyBindings.Graph.Closure(fresh.target.Closure)
    if closure==nil||closure.Literal==nil||closure.Literal.Type==nil{t.Fatal("actual composed transferred callback signature")}
    callbackType:=closure.Literal.Type;borrowedCallbackType:=*callbackType;closure.Literal.Type=&borrowedCallbackType
    originalRejected();closure.Literal.Type=callbackType;originalRestored()
    t.Log("EXACT_COMPOSED_DORMANT_METHOD_AND_TRANSFERRED_CALLBACK_SOURCE_RESTORED")
    cellObj:=p.Symbols[fresh.cell].Object
    var lit *ast.BasicLit
    var concreteCall *ast.CallExpr
    ast.Inspect(fresh.owner.Body,func(node ast.Node)bool{
     if _,ok:=node.(*ast.FuncLit);ok{return false}
     v,ok:=node.(*ast.ValueSpec);if !ok||len(v.Names)!=1||pkg.Info.Defs[v.Names[0]]!=cellObj{return true}
     if len(v.Values)!=1{t.Fatal("actual carrier value")}
     conversion,ok:=ast.Unparen(v.Values[0]).(*ast.CallExpr);if !ok||len(conversion.Args)!=1{t.Fatal("actual carrier conversion")}
     if lit!=nil{t.Fatal("duplicate actual carrier literal")}
     concreteCall=conversion
     lit,ok=ast.Unparen(conversion.Args[0]).(*ast.BasicLit);if !ok{t.Fatal("actual carrier literal")}
     return true
    })
    if lit==nil{t.Fatal("missing actual current carrier literal")}
    literalTV,known:=pkg.Info.Types[lit]
    if !known||!literalTV.IsValue()||!types.Identical(literalTV.Type,c.dynamic){t.Fatal("actual composed literal conversion type")}
    var nilLiteralNamed *types.Named
    for _,copiedType:=range []types.Type{c.leaf.result,nilLiteralNamed}{
     copied:=literalTV;copied.Type=copiedType;pkg.Info.Types[lit]=copied
     refusedReceipt,receiptOK:=typedIRRecoverNonemptyIdentity(p,q)
     formalOK,transparentOK:=plan.formals.current(p,q),plan.transparent.current(p,q)
     pkg.Info.Types[lit]=literalTV
     if receiptOK||refusedReceipt!=nil||formalOK||transparentOK{t.Fatal("copied composed literal type admitted")}
     if !plan.formals.current(p,q)||!plan.transparent.current(p,q)||verifyTypedIR(p)!=nil{t.Fatal("copied composed literal type restore")}
    }
    var nilConversionAlias *types.Alias
    if concreteCall==nil{t.Fatal("actual composed conversion")}
    for _,row:=range []struct{expr ast.Expr;bad types.Type}{
     {concreteCall,nilLiteralNamed},{concreteCall,nilConversionAlias},{ast.Unparen(concreteCall.Fun),nilLiteralNamed},
    }{
     tv,ok:=pkg.Info.Types[row.expr];if !ok||tv.Type==nil{t.Fatal("actual composed checked conversion")}
     copied:=tv;copied.Type=row.bad;pkg.Info.Types[row.expr]=copied
     next,receiptOK:=typedIRRecoverNonemptyIdentity(p,q)
     formalOK,transparentOK:=plan.formals.current(p,q),plan.transparent.current(p,q)
     pkg.Info.Types[row.expr]=tv
     if receiptOK||next!=nil||formalOK||transparentOK{t.Fatal("copied composed conversion type admitted")}
     if !plan.formals.current(p,q)||!plan.transparent.current(p,q)||verifyTypedIR(p)!=nil{t.Fatal("copied composed conversion type restore")}
    }
    leafReturn,ok:=fresh.leaf.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(leafReturn.Results)!=1{t.Fatal("actual composed assertion return")}
    assertion,ok:=ast.Unparen(leafReturn.Results[0]).(*ast.TypeAssertExpr)
    if !ok||assertion.Type==nil{t.Fatal("actual composed assertion")}
    constraint,ck:=ast.Unparen(fresh.leaf.Decl.Type.TypeParams.List[0].Type).(*ast.Ident)
    operand,opOK:=ast.Unparen(assertion.X).(*ast.Ident)
    if !ck||!opOK||constraint.Name!="I"||operand.Name!="v"{t.Fatal("actual composed lexical constraint/operand")}
    formalType,fo:=ast.Unparen(fresh.leaf.Decl.Type.Params.List[0].Type).(*ast.Ident)
    resultType,ro:=ast.Unparen(fresh.leaf.Decl.Type.Results.List[0].Type).(*ast.Ident)
    if !fo||!ro||formalType.Name!="I"||resultType.Name!="T"{t.Fatal("actual composed raw signature declaration")}
    for _,row:=range []struct{id *ast.Ident;copy string}{{constraint,"N"},{operand,"x"},{formalType,"N"},{resultType,"N"}}{
     original:=row.id.Name;row.id.Name=row.copy
     next,receiptOK:=typedIRRecoverNonemptyIdentity(p,q)
     if receiptOK||next!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("same-span stale composed assertion source admitted")}
     row.id.Name=original
     if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual composed lexical constraint restored")}
    }
    restoreOperand:=typedIRRecoverMixedCloneIdent(t,pkg,&assertion.X)
    originalRejected();restoreOperand();originalRestored()
    t.Log("EXACT_COMPOSED_ORIGINAL_ASSERTION_OPERAND_RESTORED")
    t.Log("EXACT_COMPOSED_CURRENT_CONSTRAINT_AND_OPERAND_RESTORED")
    t.Log("EXACT_COMPOSED_CURRENT_SIGNATURE_SOURCE_RESTORED")
    resultTV,known:=pkg.Info.Types[assertion]
    targetTV,targetKnown:=pkg.Info.Types[ast.Unparen(assertion.Type)]
    if !known||!targetKnown||!resultTV.IsValue()||!targetTV.IsType()||!types.Identical(resultTV.Type,targetTV.Type)||types.Identical(resultTV.Type,c.leaf.result){t.Fatal("actual distinct composed pre-specialization result")}
    copiedResult:=resultTV;copiedResult.Type=c.leaf.result;pkg.Info.Types[assertion]=copiedResult
    next,receiptOK:=typedIRRecoverNonemptyIdentity(p,q)
    formalOK,transparentOK:=plan.formals.current(p,q),plan.transparent.current(p,q)
    pkg.Info.Types[assertion]=resultTV
    if receiptOK||next!=nil||formalOK||transparentOK{t.Fatal("copied composed pre-specialized result admitted")}
    if !plan.formals.current(p,q)||!plan.transparent.current(p,q)||verifyTypedIR(p)!=nil{t.Fatal("copied composed pre-specialized result restore")}
    t.Log("EXACT_COMPOSED_CURRENT_COPIES_RESTORED")
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual composed same-I source refused",err)}
   if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,data["main.go"]){t.Fatal("different exact source")}
   mapped:=p.Compiler.files["src/go/main.rs"];if len(mapped)==0{t.Fatal("missing actual mapped source")}
   typedIRCapturedInterfaceCheckMapped(t,mapped)
   t.Logf("EXACT_COMPOSED_NONEMPTY_SOURCE layout=%s dynamic=%d result=%d",layout,fresh.dynamic,fresh.result)
  })}
 }
}

func TestTypedIRCapturedNonemptyInterfaceProductionParity(t *testing.T){
 count:=0
 for _,row:=range typedIRNonemptyCapturedInterfaceFixtures(){
  if !row.want{continue}
  var stderr string
  switch row.name{
  case "two-required-match":stderr="before\nafter leaf\ncaught false\nafter caller\n"
  case "two-required-mismatch","required-subset":stderr="before\ncaught true\nafter caller\n"
  default:t.Fatal("unexpected admitted nonempty carrier fixture",row.name)
  }
  count++
  t.Run(row.name,func(t *testing.T){
   const module="example.test/nonemptycarrierdgamma"
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalRecover:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":row.source},
    aliases:map[string]string{module:"nonemptycarrierdgamma"},packages:map[string]string{"main.go":module},expectedExit:0,expectedStderr:stderr,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     for _,dir:=range []string{plain,readable}{typedIRCapturedInterfaceCheckMapped(t,readFile(dir,"src/go/main.rs"))}
    },
   })
  })
 }
 if count!=3{t.Fatal("different exact matched nonempty carrier production fixture roster",count)}
}
