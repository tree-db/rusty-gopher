package compiler

// Narrow checked visible-byte input theorem for an explicitly selected
// direct resource read method. A copied visible window is only offered
// after actual caller expressions are fresh/nil and original selected
// source has no observable input write, address, escape, cap or forwarding.
// This is not retained byte input, arbitrary borrowed aliasing or a proof
// that the hand body reproduces original Go behavior.
import (
 "encoding/json"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedVisibleByteMode struct {
 Parameter int `json:"parameter"`
 Maximum int `json:"maximum"`
}
type typedIROwnedVisibleByteSite struct {
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 CallSHA256 string `json:"call_sha256"`
 ArgumentSHA256 string `json:"argument_sha256"`
 Start int `json:"start"`
 End int `json:"end"`
 Kind string `json:"kind"`
}
type typedIROwnedVisibleByteProof struct {
 program *IRProgram
 contract *typedIROwnedLifecycleContract
 mode typedIROwnedVisibleByteMode
 sites []typedIROwnedVisibleByteSite
 forward *typedIROwnedForwarderSourcePlan
}

func typedIROwnedVisibleNil(info *types.Info,e ast.Expr)bool{
 x,ok:=ast.Unparen(e).(*ast.Ident)
 return ok&&info!=nil&&info.Uses[x]==types.Universe.Lookup("nil")
}
func typedIROwnedVisibleByteArgument(info *types.Info,e ast.Expr)(string,bool){
 if info==nil||e==nil{return "",false}
 if typedIROwnedVisibleNil(info,e){return "nil",true}
 want:=types.NewSlice(types.Typ[types.Uint8])
 x:=ast.Unparen(e);tv,ok:=info.Types[x]
 if !ok||tv.Type==nil||tv.IsType()||!types.Identical(tv.Type,want){return "",false}
 switch n:=x.(type){
 case *ast.CompositeLit:
  // A checked slice literal produces fresh backing; individual byte
  // expressions have already been evaluated by the ordinary caller.
  if n.Type==nil{return "",false}
  return "fresh_literal",true
 case *ast.CallExpr:
  ft,ok:=info.Types[n.Fun]
  if !ok||!ft.IsType()||!types.Identical(ft.Type,want)||len(n.Args)!=1||n.Ellipsis.IsValid(){return "",false}
  if typedIROwnedVisibleNil(info,n.Args[0]){return "nil_conversion",true}
  at,ok:=info.Types[n.Args[0]]
  if !ok||at.Type==nil{return "",false}
  b,ok:=at.Type.Underlying().(*types.Basic)
  if ok&&b.Info()&types.IsString!=0{return "fresh_string_conversion",true}
 }
 return "",false
}

func typedIROwnedVisibleByteOriginalUses(info *types.Info,file *ast.File,decl *ast.FuncDecl,param *types.Var)error{
 fail:=func()error{return fmt.Errorf("unproved selected source visible-byte parameter use")}
 if info==nil||file==nil||decl==nil||decl.Body==nil||param==nil{return fail()}
 parents:=typedIRDiagnosticParents(file)
 climb:=func(node ast.Node)ast.Node{
  for {p,ok:=parents.parent[node].(*ast.ParenExpr);if !ok||p.X!=node{return node};node=p}
 }
 var problem ast.Node
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if n==nil||problem!=nil{return false}
  id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=param{return true}
  node:=climb(id)
  // A source function literal could otherwise retain the checked
  // parameter for a later invocation even with scalar element reads.
  for a:=parents.parent[node];a!=nil;a=parents.parent[a]{switch a.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:problem=n;return false}}
  switch x:=parents.parent[node].(type){
  case *ast.BinaryExpr:
   if x.Op==token.EQL||x.Op==token.NEQ{
    if x.X==node&&typedIROwnedVisibleNil(info,x.Y)||x.Y==node&&typedIROwnedVisibleNil(info,x.X){return true}
   }
  case *ast.CallExpr:
   if len(x.Args)==1&&x.Args[0]==node&&!x.Ellipsis.IsValid(){
    if f,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&info.Uses[f]==types.Universe.Lookup("len"){return true}
   }
  case *ast.IndexExpr:
   if x.X==node{
    value:=climb(x)
    switch u:=parents.parent[value].(type){
    case *ast.UnaryExpr:
     if u.Op==token.AND{problem=n;return false}
    case *ast.AssignStmt:
     for _,lhs:=range u.Lhs{if lhs==value{problem=n;return false}}
    case *ast.IncDecStmt:
     problem=n;return false
    case *ast.RangeStmt:
     // A selected element is a scalar byte, but a range over
     // it has no first-profile use theorem.
     problem=n;return false
    }
    return true
   }
  }
  problem=n;return false
 })
 if problem!=nil{return fail()}
 return nil
}

func typedIROwnedLifecycleVisibleByteProofFor(p *IRProgram,op *typedIROwnedLifecycleContract,
 all []*typedIROwnedLifecycleContract,mode typedIROwnedVisibleByteMode)(*typedIROwnedVisibleByteProof,error){
 return typedIROwnedLifecycleVisibleByteProofWithForward(p,op,all,mode,nil)
}
func typedIROwnedLifecycleVisibleByteProofWithForward(p *IRProgram,op *typedIROwnedLifecycleContract,
 all []*typedIROwnedLifecycleContract,mode typedIROwnedVisibleByteMode,forward *typedIROwnedForwarderSourcePlan)(*typedIROwnedVisibleByteProof,error){
 fail:=func(reason string)(*typedIROwnedVisibleByteProof,error){return nil,fmt.Errorf("unproved checked visible-byte resource input: %s",reason)}
 if p==nil||p.Compiler==nil||op==nil||op.Origin==nil||op.Owner==nil||op.Derived!=nil||
  op.Mode!="read_owned"||mode.Maximum<=0||mode.Maximum>64*1024*1024{return fail("actual read operation and explicit bounded input budget")}
 sig,ok:=op.Origin.Type().(*types.Signature)
 if !ok||sig.Recv()==nil||sig.Variadic()||mode.Parameter<0||mode.Parameter>=sig.Params().Len()||
  !types.Identical(sig.Params().At(mode.Parameter).Type(),types.NewSlice(types.Typ[types.Uint8])){
  return fail("actual canonical []byte parameter")
 }
 // Every selected hand body is omitted only under its separately
 // checked exact original manual-body identity. No arbitrary dormant
 // source is skipped in the caller census.
 selected:=map[*ast.FuncDecl]bool{};found:=false
 for _,c:=range all{
  if c==nil||c.Origin==nil||c.Owner!=op.Owner||c.Declaration.decl==nil||selected[c.Declaration.decl]{return fail("actual selected hand roster")}
  if c==op{found=true};selected[c.Declaration.decl]=true
 }
 if !found{return fail("selected original read declaration")}
 if forward!=nil{
  if forward.program!=p||forward.owner!=op.Owner{return fail("actual checked ordinary forwarding source owner")}
  if err:=forward.revalidate(p,all);err!=nil{return nil,err}
 }else if err:=typedIROwnedLifecycleDirectHandleFence(p,op.Owner,all);err!=nil{return nil,err}
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,op.Origin)
 if err!=nil{return nil,err}
 if pkg==nil||pkg.Info==nil||file==0||int(file)>=len(p.Files)||p.Files[file].AST==nil||decl!=op.Declaration.decl{return fail("actual original read body owner")}
 if err:=typedIROwnedVisibleByteOriginalUses(pkg.Info,p.Files[file].AST,decl,sig.Params().At(mode.Parameter));err!=nil{return nil,err}
 proof:=&typedIROwnedVisibleByteProof{program:p,contract:op,mode:mode,forward:forward}
 for _,f:=range p.Files[1:]{
  pkg:=p.SourcePackage(f.Package)
  if pkg==nil||pkg.Info==nil||f.AST==nil||p.fileIDs[f.AST]!=f.ID{return fail("actual checked caller file")}
  var problem error
  ast.Inspect(f.AST,func(node ast.Node)bool{
   if node==nil||problem!=nil{return false}
   if d,ok:=node.(*ast.FuncDecl);ok&&selected[d]{return false}
   call,ok:=node.(*ast.CallExpr);if !ok{return true}
   sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return true}
   method:=pkg.Info.Selections[sel]
   if method==nil{return true}
   fn,ok:=method.Obj().(*types.Func)
   if !ok||fn.Origin()!=op.Origin{return true}
   if method.Kind()!=types.MethodVal||len(method.Index())!=1||fn!=op.Origin||
    !types.Identical(method.Recv(),types.NewPointer(op.Owner))||len(call.Args)!=sig.Params().Len()||call.Ellipsis.IsValid(){
    problem=fmt.Errorf("unproved actual checked direct resource byte call");return false
   }
   arg:=call.Args[mode.Parameter];kind,ok:=typedIROwnedVisibleByteArgument(pkg.Info,arg)
   if !ok{problem=fmt.Errorf("visible-byte input requires actual fresh literal/string conversion or nil");return false}
   callSHA,e:=typedIRManualMaintenanceRegionSHA(p,f.ID,call);if e!=nil{problem=e;return false}
   argSHA,e:=typedIRManualMaintenanceRegionSHA(p,f.ID,arg);if e!=nil{problem=e;return false}
   pos,end:=p.Compiler.fs.PositionFor(arg.Pos(),false),p.Compiler.fs.PositionFor(arg.End(),false)
   if pos.Offset<0||end.Offset<=pos.Offset||end.Offset>len(f.Source){problem=fmt.Errorf("different actual caller byte input extent");return false}
   proof.sites=append(proof.sites,typedIROwnedVisibleByteSite{f.Path,typedIRManualDigest(f.Source),callSHA,argSHA,pos.Offset,end.Offset,kind})
   return true
  })
  if problem!=nil{return nil,problem}
 }
 if len(proof.sites)==0{return fail("actual observed generated caller site")}
 sort.Slice(proof.sites,func(i,j int)bool{a,b:=proof.sites[i],proof.sites[j];if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile};return a.Start<b.Start})
 for j:=1;j<len(proof.sites);j++{a,b:=proof.sites[j-1],proof.sites[j];if a.GoFile==b.GoFile&&a.Start>=b.Start{return fail("distinct exact physical byte argument sites")}}
 return proof,nil
}

// The hand ABI changes even when original Go signature stays the
// same. Persist a distinct canonical ABI digest incorporating the
// explicit parameter, budget, visible carrier and qualified runtime.
func typedIROwnedVisibleByteABISHA(sourceABI string,mode typedIROwnedVisibleByteMode)string{
 if !typedIRManualCanonicalDigest(sourceABI)||mode.Parameter<0||mode.Maximum<=0||mode.Maximum>64*1024*1024||len(typedIROwnedVisibleByteRuntime)==0{return ""}
 row:=struct{
  Schema string `json:"schema"`
  SourceABI string `json:"source_abi_sha256"`
  Input typedIROwnedVisibleByteMode `json:"input"`
  GoCarrier string `json:"go_carrier"`
  RustCarrier string `json:"rust_carrier"`
  RuntimeSHA string `json:"runtime_sha256"`
 }{"go2rust-visible-byte-owned-abi/v1",sourceABI,mode,"[]byte","Option<&[u8]>",typedIRManualDigest(typedIROwnedVisibleByteRuntime)}
 raw,err:=json.Marshal(row);if err!=nil{return ""}
 return typedIRManualDigest(raw)
}
type typedIROwnedVisibleByteReceipt struct{
 Mode typedIROwnedVisibleByteMode `json:"mode"`
 SourceABI string `json:"source_abi_sha256"`
 ABI string `json:"abi_sha256"`
 RuntimeSHA string `json:"runtime_sha256"`
 Sites []typedIROwnedVisibleByteSite `json:"sites"`
}
func(q *typedIROwnedVisibleByteProof) revalidate(p *IRProgram,op *typedIROwnedLifecycleContract,all []*typedIROwnedLifecycleContract)error{
 if q==nil||q.program!=p||q.contract!=op{return fmt.Errorf("different retained visible-byte input source owner")}
 now,err:=typedIROwnedLifecycleVisibleByteProofWithForward(p,op,all,q.mode,q.forward)
 if err!=nil{return err}
 if len(now.sites)!=len(q.sites){return fmt.Errorf("different actual visible-byte source call roster")}
 for j,r:=range now.sites{if r!=q.sites[j]{return fmt.Errorf("different actual visible-byte source call site")}}
 return nil
}
