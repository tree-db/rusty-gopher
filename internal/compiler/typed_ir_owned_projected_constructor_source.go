package compiler

// Checked source-only candidate for a projected constructor record.
// This does NOT erase an ordinary Go record, lower a call, authorize
// a hand operation or admit a provider. A later explicit binder must
// authenticate the actual source and IR field sampling/zero evidence.
import (
 "encoding/json"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedProjectionFieldSpec struct {
 Name string `json:"name"`
 Mode string `json:"mode"`
}
type typedIROwnedProjectionNominalSource struct {
 ID string `json:"id"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 TypeSHA256 string `json:"type_sha256"`
}
type typedIROwnedProjectionField struct {
 Name string `json:"name"`
 Index int `json:"index"`
 Mode string `json:"mode"`
 TypeShape any `json:"checked_type_shape"`
 original *types.Var
}
type typedIROwnedProjectionValue struct {
 Field int `json:"field"`
 Kind string `json:"kind"`
 Span *IRSpan `json:"span,omitempty"`
 SHA256 string `json:"sha256,omitempty"`
 expression ast.Expr
}
type typedIROwnedProjectionCall struct {
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Call IRSpan `json:"call"`
 CallSHA256 string `json:"call_sha256"`
 Literal IRSpan `json:"literal"`
 LiteralSHA256 string `json:"literal_sha256"`
 Fields []typedIROwnedProjectionValue `json:"fields"`
 EvalOrder []int `json:"explicit_source_field_eval_order"`
 call *ast.CallExpr
 literal *ast.CompositeLit
}
type typedIROwnedProjectionSource struct {
 Declaration typedIRDiagnosticDeclaration `json:"declaration"`
 Owner string `json:"owner"`
 Record typedIROwnedProjectionNominalSource `json:"record"`
 Fields []typedIROwnedProjectionField `json:"fields"`
 Calls []typedIROwnedProjectionCall `json:"calls"`
 ABISHA256 string `json:"abi_sha256"`
 program *IRProgram
 origin *types.Func
 recordType *types.Named
}

// Canonical physical TypeSpec of an actual selected source nominal.
// A stock export nominal is not a source or runtime grant; the shape
// helper below distinguishes those identities explicitly.
func typedIROwnedProjectionNominal(p *IRProgram,n *types.Named)(typedIROwnedProjectionNominalSource,*ast.TypeSpec,error){
 fail:=func()(typedIROwnedProjectionNominalSource,*ast.TypeSpec,error){return typedIROwnedProjectionNominalSource{},nil,fmt.Errorf("unproved canonical projected source nominal")}
 id,ok:=typedIROwnedLifecycleNominal(n)
 if !ok||p==nil||p.Compiler==nil{return fail()}
 obj:=n.Obj();pid:=p.packageIDs[obj.Pkg()]
 if pid==0||int(pid)>=len(p.Packages){return fail()}
 pkg:=p.SourcePackage(pid)
 if pkg==nil||pkg.Type!=obj.Pkg()||pkg.Info==nil{return fail()}
 var found *ast.TypeSpec;var file IRFileID
 for _,f:=range pkg.Files{
  fid:=p.fileIDs[f];if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST!=f||p.Files[fid].Package!=pid{return fail()}
  for _,node:=range f.Decls{
   gen,ok:=node.(*ast.GenDecl);if !ok||gen.Tok!=token.TYPE{continue}
   for _,spec:=range gen.Specs{
    sp,ok:=spec.(*ast.TypeSpec);if !ok||pkg.Info.Defs[sp.Name]!=obj{continue}
    if found!=nil||sp.Assign.IsValid(){return fail()}
    found=sp;file=fid
   }
  }
 }
 if found==nil{return fail()}
 sha,err:=typedIRManualMaintenanceRegionSHA(p,file,found);if err!=nil{return typedIROwnedProjectionNominalSource{},nil,err}
 f:=p.Files[file]
 return typedIROwnedProjectionNominalSource{id,f.Path,typedIRManualDigest(f.Source),sha},found,nil
}

// Rejoin the actual exported package object reachable from the current
// checked source imports. A path string alone is not a package identity.
func typedIROwnedProjectionStockPackage(p *IRProgram,target *types.Package)bool{
 if p==nil||len(p.Packages)<1||target==nil||!p.StockPaths[target.Path()]{return false}
 todo:=[]*types.Package{}
 for _,row:=range p.Packages[1:]{
  q:=p.SourcePackage(row.ID);if q!=nil&&q.Type!=nil{todo=append(todo,q.Type)}
 }
 seen:=map[*types.Package]bool{};found:=false
 for len(todo)>0{
  q:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if q==nil||seen[q]{continue};seen[q]=true
  if q.Path()==target.Path(){if q!=target{return false};found=true}
  todo=append(todo,q.Imports()...)
 }
 return found
}

// Full checker type shape for a projected field, including a zero-only
// slice's unsupported element layout. Recording shape is not permission
// to represent that layout in Rust. Named source definitions have exact
// physical source pins; stock export descriptors retain their checked
// nominal identity and structural shape without provider authority.
func typedIROwnedProjectionTypeShape(p *IRProgram,root types.Type)(any,error){
 active:=map[types.Type]bool{};nodes:=0
 var shape func(types.Type,int)(any,error)
 fail:=func()(any,error){return nil,fmt.Errorf("unsupported checked projected field type shape")}
 shape=func(t types.Type,depth int)(any,error){
  nodes++
  if t==nil||depth>64||nodes>8192{return fail()}
  t=types.Unalias(t)
  if active[t]{
   if n,ok:=t.(*types.Named);ok{if id,ok:=typedIROwnedLifecycleNominal(n);ok{return []any{"nominal_backref",id},nil}}
   return fail()
  }
  active[t]=true;defer delete(active,t)
  child:=func(t types.Type)(any,error){return shape(t,depth+1)}
  tuple:=func(t *types.Tuple)([]any,error){
   parts:=[]any{}
   if t!=nil{for i:=0;i<t.Len();i++{row,err:=child(t.At(i).Type());if err!=nil{return nil,err};parts=append(parts,row)}}
   return parts,nil
  }
  switch x:=t.(type){
  case *types.Basic:return []any{"basic",int(x.Kind()),x.Name()},nil
  case *types.Named:
   if x.Obj()==types.Universe.Lookup("error"){
    row,err:=child(x.Underlying());return []any{"predeclared_error",row},err
   }
   id,ok:=typedIROwnedLifecycleNominal(x);if !ok{return fail()}
   var custody any
   if p.StockPaths[x.Obj().Pkg().Path()]{
    if !typedIROwnedProjectionStockPackage(p,x.Obj().Pkg())||x.Obj().Pkg().Scope().Lookup(x.Obj().Name())!=x.Obj(){return fail()}
    custody=[]any{"checked_stock_export",x.Obj().Pkg().Path()}
   }else{
    spec,_,err:=typedIROwnedProjectionNominal(p,x);if err!=nil{return nil,err}
    custody=spec
   }
   row,err:=child(x.Underlying());if err!=nil{return nil,err}
   return []any{"named",id,custody,row},nil
  case *types.Pointer:
   row,err:=child(x.Elem());return []any{"pointer",row},err
  case *types.Slice:
   row,err:=child(x.Elem());return []any{"slice",row},err
  case *types.Array:
   row,err:=child(x.Elem());return []any{"array",x.Len(),row},err
  case *types.Map:
   key,err:=child(x.Key());if err!=nil{return nil,err};value,err:=child(x.Elem());return []any{"map",key,value},err
  case *types.Chan:
   row,err:=child(x.Elem());return []any{"chan",int(x.Dir()),row},err
  case *types.Struct:
   fields:=[]any{}
   for j:=0;j<x.NumFields();j++{
    f:=x.Field(j);pkg:="";if f.Pkg()!=nil{pkg=f.Pkg().Path()}
    row,err:=child(f.Type());if err!=nil{return nil,err}
    fields=append(fields,[]any{f.Name(),pkg,f.Embedded(),[]byte(x.Tag(j)),row})
   }
   return []any{"struct",fields},nil
  case *types.Signature:
   if typedIRParamLen(x.TypeParams())!=0||typedIRParamLen(x.RecvTypeParams())!=0{return fail()}
   params,err:=tuple(x.Params());if err!=nil{return nil,err};results,err:=tuple(x.Results());if err!=nil{return nil,err}
   return []any{"signature",x.Variadic(),params,results},nil
  case *types.Interface:
   x.Complete();if !x.IsMethodSet(){return fail()}
   methods:=[]any{}
   for j:=0;j<x.NumMethods();j++{
    m:=x.Method(j);pkg:="";if m.Pkg()!=nil{pkg=m.Pkg().Path()}
    row,err:=child(m.Type());if err!=nil{return nil,err}
    methods=append(methods,[]any{m.Name(),pkg,row})
   }
   embedded:=[]any{}
   for j:=0;j<x.NumEmbeddeds();j++{row,err:=child(x.EmbeddedType(j));if err!=nil{return nil,err};embedded=append(embedded,row)}
   return []any{"interface",methods,embedded},nil
  default:return fail()
  }
 }
 return shape(root,0)
}

func typedIROwnedProjectionContains(record *types.Named,root types.Type)bool{
 active:=map[types.Type]bool{}
 var check func(types.Type)bool
 check=func(t types.Type)bool{
  if t==nil{return false}
  switch x:=t.(type){case *types.Tuple:if x==nil{return false};case *types.Signature:if x==nil{return false}}
  t=types.Unalias(t)
  if types.Identical(t,record){return true}
  if active[t]{return false};active[t]=true
  switch x:=t.(type){
  case *types.Named:
   for j:=0;j<x.TypeArgs().Len();j++{if check(x.TypeArgs().At(j)){return true}}
   return check(x.Underlying())
  case *types.Pointer:return check(x.Elem())
  case *types.Slice:return check(x.Elem())
  case *types.Array:return check(x.Elem())
  case *types.Map:return check(x.Key())||check(x.Elem())
  case *types.Chan:return check(x.Elem())
  case *types.Tuple:for j:=0;j<x.Len();j++{if check(x.At(j).Type()){return true}}
  case *types.Struct:for j:=0;j<x.NumFields();j++{if check(x.Field(j).Type()){return true}}
  case *types.Signature:
   if x.Recv()!=nil&&check(x.Recv().Type()){return true};return check(x.Params())||check(x.Results())
  case *types.Interface:
   x.Complete();for j:=0;j<x.NumMethods();j++{if check(x.Method(j).Type()){return true}}
   for j:=0;j<x.NumEmbeddeds();j++{if check(x.EmbeddedType(j)){return true}}
  case *types.TypeParam:return check(x.Constraint())
  case *types.Union:for j:=0;j<x.Len();j++{if check(x.Term(j).Type()){return true}}
  }
  return false
 }
 return check(root)
}

func typedIROwnedProjectionSourceFence(p *IRProgram,owner *types.Named,origin *types.Func,specs []typedIROwnedProjectionFieldSpec)(*typedIROwnedProjectionSource,error){
 return typedIROwnedProjectionSourceFenceWithArchiveObservation(p,owner,origin,specs,false)
}

// The explicit V11 source-only original archive observation performs
// the same exact projected constructor source checks. Its final source
// custody is the authenticated archive and module snapshot, not a
// fabricated already-bound v7 terminal or provider.
func typedIROwnedProjectionSourceFenceWithArchiveObservation(p *IRProgram,owner *types.Named,origin *types.Func,specs []typedIROwnedProjectionFieldSpec,archiveObservation bool)(*typedIROwnedProjectionSource,error){
 if archiveObservation&&(p==nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil){
  return nil,fmt.Errorf("different explicit source-only archived owned projection observation")
 }
 fail:=func(reason string)(*typedIROwnedProjectionSource,error){return nil,fmt.Errorf("unproved checked constructor field projection: %s",reason)}
 ownerID,ok:=typedIROwnedLifecycleNominal(owner)
 if !ok||p==nil||origin==nil||origin.Origin()!=origin||origin.Pkg()!=owner.Obj().Pkg()||
 origin.Parent()!=origin.Pkg().Scope()||origin.Pkg().Scope().Lookup(origin.Name())!=origin{return fail("actual canonical constructor owner")}
 if _,ok:=owner.Underlying().(*types.Struct);!ok{return fail("actual owned resource nominal")}
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,origin);if err!=nil{return nil,err}
 d,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return nil,err}
 if d.origin!=origin||d.Role!="function"||d.BodySHA256==""||d.Generic{return fail("actual checked constructor declaration")}
 // The hand-owned constructor body is intentionally outside the
 // normal projected-record-use scan. Do not let that exclusion hide
 // a checked self-call or self callable-value reference.
 if pkg.Info==nil||decl.Body==nil{return fail("actual checked constructor source body")}
 selfReference:=false
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[id]==origin{selfReference=true;return false}
  return !selfReference
 })
 if selfReference{return fail("checked constructor self-reference outside fresh direct record projection")}
 sig,ok:=origin.Type().(*types.Signature)
 errorType:=types.Universe.Lookup("error").Type()
 if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
 sig.Params().Len()!=1||sig.Results().Len()!=2||!types.Identical(sig.Results().At(0).Type(),types.NewPointer(owner))||
 !types.Identical(sig.Results().At(1).Type(),errorType){return fail("exact one record constructor parameter and owner/error result")}
 record,ok:=types.Unalias(sig.Params().At(0).Type()).(*types.Named)
 if !ok||record.Obj().Pkg()!=pkg.Type||record==owner{return fail("actual separate checked named record")}
 recordSource,recordDecl,err:=typedIROwnedProjectionNominal(p,record);if err!=nil{return nil,err}
 st,ok:=record.Underlying().(*types.Struct)
 if !ok||st.NumFields()!=len(specs)||len(specs)==0{return fail("exact complete ordered field roster")}
 r:=&typedIROwnedProjectionSource{Declaration:d,Owner:ownerID,Record:recordSource,Fields:[]typedIROwnedProjectionField{},Calls:[]typedIROwnedProjectionCall{},program:p,origin:origin,recordType:record}
 fieldIDs:=map[*types.Var]int{}
 for j,spec:=range specs{
  f:=st.Field(j)
  if !f.Exported()||f.Embedded()||f.Name()!=spec.Name||f.Pkg()!=record.Obj().Pkg(){return fail("actual ordered original record field")}
  switch spec.Mode{
  case "value_scalar":if _,ok:=typedIROwnedLifecycleRustScalar(f.Type());!ok{return fail("actual scalar field")}
  case "raw_string_bytes":if !types.Identical(f.Type(),types.Typ[types.String]){return fail("actual raw Go string field")}
  case "zero_nil_slice":if _,ok:=types.Unalias(f.Type()).(*types.Slice);!ok{return fail("actual zero-only slice field")}
  case "zero_false":if !types.Identical(f.Type(),types.Typ[types.Bool]){return fail("actual zero-only bool field")}
  default:return fail("unknown explicit field projection mode")
  }
  shape,err:=typedIROwnedProjectionTypeShape(p,f.Type());if err!=nil{return nil,err}
  fieldIDs[f]=j;r.Fields=append(r.Fields,typedIROwnedProjectionField{f.Name(),j,spec.Mode,shape,f})
 }
 abi,err:=json.Marshal([]any{"go2rust-owned-constructor-field-projection/v1",r.Owner,d.ID,recordSource,r.Fields})
 if err!=nil{return nil,err};r.ABISHA256=typedIRManualDigest(abi)

 for _,f:=range p.Files[1:]{
  sourcePkg:=p.SourcePackage(f.Package)
  if sourcePkg==nil||sourcePkg.Info==nil||f.AST==nil{return fail("actual selected original file")}
  info:=sourcePkg.Info;parents:=typedIRDiagnosticParents(f.AST)
  allowed:=map[ast.Node]bool{}
  climb:=func(n ast.Node)ast.Node{
   for {par,ok:=parents.parent[n].(*ast.ParenExpr);if !ok||par.X!=n{return n};n=par}
  }
  region:=func(n ast.Node)(IRSpan,string,error){
   s:=p.Span(f.ID,n);sha,err:=typedIRManualMaintenanceRegionSHA(p,f.ID,n);return s,sha,err
  }
  literalZero:=func(e ast.Expr,name string)bool{
   id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==types.Universe.Lookup(name)
  }
  activeValue:=func(e ast.Expr,t types.Type)bool{
   tv,ok:=info.Types[e]
   if !ok||tv.IsType()||tv.Type==nil||!types.AssignableTo(tv.Type,t){return false}
   if tv.Value!=nil{return true} // actual checked Go constant, no effects
   id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return false}
   v,_:=info.ObjectOf(id).(*types.Var)
   return v!=nil&&v.Pkg()==sourcePkg.Type&&v.Parent()!=nil&&v.Parent()!=sourcePkg.Type.Scope()&&types.Identical(v.Type(),t)
  }
  var problem error
  reject:=func(reason string)bool{problem=fmt.Errorf("unproved checked constructor field projection: %s (%s)",reason,f.Path);return false}
  // First pass: exact direct constructor calls and literal field order.
  ast.Inspect(f.AST,func(n ast.Node)bool{
   if problem!=nil{return false}
   if n==decl||n==recordDecl{return false}
   id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=origin{return true}
   var callee ast.Node=id
   if sel,ok:=parents.parent[id].(*ast.SelectorExpr);ok&&sel.Sel==id{
    qual,ok:=ast.Unparen(sel.X).(*ast.Ident)
    if !ok||info.Selections[sel]!=nil{return reject("not an actual package-qualified constructor")}
    imp,ok:=info.Uses[qual].(*types.PkgName)
    if !ok||imp.Imported()!=origin.Pkg(){return reject("constructor package identity")}
    callee=sel
   }else if origin.Pkg()!=sourcePkg.Type{return reject("unproved constructor reference")}
   whole:=climb(callee)
   call,ok:=parents.parent[whole].(*ast.CallExpr)
   if !ok||call.Fun!=whole||len(call.Args)!=1||call.Ellipsis.IsValid(){return reject("constructor value/indirect use or non-direct record argument")}
   for anc:=parents.parent[call];anc!=nil;anc=parents.parent[anc]{
    switch anc.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return reject("asynchronous or closure constructor call")}
   }
   lit,ok:=ast.Unparen(call.Args[0]).(*ast.CompositeLit)
   if !ok||lit.Type==nil||!types.Identical(info.TypeOf(lit),record)||!types.Identical(info.TypeOf(lit.Type),record){return reject("constructor requires actual fresh direct record literal")}
   var typeObject types.Object
   switch syntax:=ast.Unparen(lit.Type).(type){
   case *ast.Ident:
    if sourcePkg.Type!=record.Obj().Pkg(){return reject("literal must name exact original record package")}
    typeObject=info.Uses[syntax]
   case *ast.SelectorExpr:
    qual,ok:=ast.Unparen(syntax.X).(*ast.Ident);if !ok||info.Selections[syntax]!=nil{return reject("literal must name actual package-qualified record")}
    imp,ok:=info.Uses[qual].(*types.PkgName);if !ok||imp.Imported()!=record.Obj().Pkg(){return reject("literal must name exact original record package")}
    typeObject=info.Uses[syntax.Sel]
   default:return reject("literal must directly name exact original record")
   }
   if typeObject!=record.Obj(){return reject("literal must directly name exact original record, not alias")}
   litExpr:=climb(lit)
   if litExpr!=call.Args[0]{return reject("constructor record not exact argument")}
   // Only the constructor reference, direct literal and its type
   // expression may carry the projected record in remaining source.
   ast.Inspect(call.Fun,func(n ast.Node)bool{if n!=nil{allowed[n]=true};return true})
   ast.Inspect(lit.Type,func(n ast.Node)bool{if n!=nil{allowed[n]=true};return true})
   allowed[lit]=true;allowed[litExpr]=true
   for n:=ast.Node(lit);n!=litExpr;{par,ok:=parents.parent[n].(*ast.ParenExpr);if !ok{return reject("different record literal wrapper")};allowed[par]=true;n=par}
   cs,csha,err:=region(call);if err!=nil{problem=err;return false}
   ls,lsha,err:=region(lit);if err!=nil{problem=err;return false}
   row:=typedIROwnedProjectionCall{GoFile:f.Path,GoSHA256:typedIRManualDigest(f.Source),Call:cs,CallSHA256:csha,Literal:ls,LiteralSHA256:lsha,
    Fields:make([]typedIROwnedProjectionValue,len(r.Fields)),EvalOrder:[]int{},call:call,literal:lit}
   for j:=range row.Fields{row.Fields[j].Field=j}
   seen:=map[int]bool{}
   for _,element:=range lit.Elts{
    kv,ok:=element.(*ast.KeyValueExpr);if !ok{return reject("constructor literal must use exact keyed fields")}
    key,ok:=kv.Key.(*ast.Ident);if !ok{return reject("actual keyed field identifier")}
    field,_:=info.Uses[key].(*types.Var);j,ok:=fieldIDs[field]
    if !ok||seen[j]{return reject("different actual keyed field identity or duplicate")}
    mode:=r.Fields[j].Mode;kind:=""
    switch mode{
    case "value_scalar","raw_string_bytes":
     if !activeValue(kv.Value,field.Type()){return reject("active field not checked local scalar/string or constant")}
     kind="sample_checked"
    case "zero_nil_slice":
     if !literalZero(kv.Value,"nil"){return reject("zero-only slice field not literal nil")}
     kind="explicit_nil"
    case "zero_false":
     if !literalZero(kv.Value,"false"){return reject("zero-only bool field not literal false")}
     kind="explicit_false"
    }
    vs,vsha,err:=region(kv.Value);if err!=nil{problem=err;return false}
    row.Fields[j]=typedIROwnedProjectionValue{j,kind,&vs,vsha,kv.Value}
    row.EvalOrder=append(row.EvalOrder,j);seen[j]=true
   }
   for j,field:=range r.Fields{
    if seen[j]{continue}
    switch field.Mode{
    case "zero_nil_slice":row.Fields[j].Kind="omitted_nil"
    case "zero_false":row.Fields[j].Kind="omitted_false"
    default:return reject("active field must be explicitly supplied")
    }
   }
   r.Calls=append(r.Calls,row)
   return true
  })
  if problem!=nil{return nil,problem}
  // Second pass: no existing record values, nested aggregates, type
  // aliases, forwarding functions or unrelated literal materialization.
  ast.Inspect(f.AST,func(n ast.Node)bool{
   if problem!=nil{return false}
   if n==decl||n==recordDecl{return false}
   if allowed[n]{return true}
   if id,ok:=n.(*ast.Ident);ok{
    if obj:=info.ObjectOf(id);obj!=nil{
     switch obj.(type){
     case *types.Var,*types.TypeName,*types.Func:
      if typedIROwnedProjectionContains(record,obj.Type()){return reject("projected record escapes exact direct constructor literal")}
     }
    }
   }
   if e,ok:=n.(ast.Expr);ok{
    if tv,ok:=info.Types[e];ok&&typedIROwnedProjectionContains(record,tv.Type){return reject("projected record materialized outside exact constructor")}
   }
   return true
  })
  if problem!=nil{return nil,problem}
 }
 if len(r.Calls)==0{return fail("missing actual direct checked constructor call")}
 sort.Slice(r.Calls,func(i,j int)bool{if r.Calls[i].GoFile!=r.Calls[j].GoFile{return r.Calls[i].GoFile<r.Calls[j].GoFile};return r.Calls[i].Call.Start<r.Calls[j].Call.Start})
 if archiveObservation{
  if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 }else if err:=p.checkSourceSnapshot();err!=nil{return nil,err}
 return r,nil
}
