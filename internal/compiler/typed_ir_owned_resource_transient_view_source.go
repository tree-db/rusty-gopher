package compiler

// Checked source candidate fence for a copied transient readonly view
// returned from a derived resource. This cannot admit an opaque receiver,
// generated interface, hand operation or copied view: the final binder
// must independently rejoin actual IR producers, consumers and dispatch.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedTransientViewUse struct {
 Span IRSpan `json:"span"`
 SHA256 string `json:"sha256"`
 Consumer IRSpan `json:"consumer"`
 ConsumerSHA256 string `json:"consumer_sha256"`
 Kind string `json:"kind"`
}
type typedIROwnedTransientViewSite struct {
 File string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Call IRSpan `json:"call"`
 CallSHA256 string `json:"call_sha256"`
 ConcreteDeclaration string `json:"concrete_declaration"`
 Assignment IRSpan `json:"assignment"`
 Uses []typedIROwnedTransientViewUse `json:"uses"`
 object *types.Var
 errorObject *types.Var
 call *ast.CallExpr
}
type typedIROwnedTransientCopyAlias struct {
 Span IRSpan `json:"slice_span"`
 SHA256 string `json:"slice_sha256"`
 BoundMask uint8 `json:"bound_mask"`
 Bounds []int64 `json:"constant_bounds"`
 object *types.Var
}
type typedIROwnedTransientCopySite struct {
 File string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Call IRSpan `json:"call"`
 CallSHA256 string `json:"call_sha256"`
 Allocation IRSpan `json:"allocation"`
 AllocationSHA256 string `json:"allocation_sha256"`
 DestinationCapacity int64 `json:"destination_capacity"`
 object *types.Var
 Aliases []typedIROwnedTransientCopyAlias `json:"local_alias_windows"`
 allocation *ast.CallExpr
 call *ast.CallExpr
}
type typedIROwnedTransientSourceViews struct {
 ViewDeclaration string `json:"view_declaration"`
 CopyDeclaration string `json:"generated_copy_declaration"`
 Views []typedIROwnedTransientViewSite `json:"views"`
 Copies []typedIROwnedTransientCopySite `json:"copies"`
}

func typedIROwnedTransientBytes(t types.Type)bool{
 return t!=nil&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8]))
}
func typedIROwnedTransientConstant(info *types.Info,e ast.Expr)(int64,bool){
 if e==nil{return 0,true}
 v,ok:=info.Types[e]
 if !ok||v.Value==nil||v.Value.Kind()!=constant.Int{return 0,false}
 return constant.Int64Val(v.Value)
}
func typedIROwnedTransientBuiltin(info *types.Info,call *ast.CallExpr,name string)bool{
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{return false}
 return info.Uses[id]==types.Universe.Lookup(name)
}
func typedIROwnedTransientIdent(info *types.Info,e ast.Expr)*types.Var{
 id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return nil}
 v,_:=info.ObjectOf(id).(*types.Var);return v
}
func typedIROwnedTransientNil(info *types.Info,e ast.Expr)bool{
 id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==types.Universe.Lookup("nil")
}
func typedIROwnedTransientLocal(info *types.Info,e ast.Expr,pkg *types.Package)*types.Var{
 v:=typedIROwnedTransientIdent(info,e)
 if v==nil||v.Name()=="_"||v.Pkg()!=pkg||v.Parent()==nil||v.Parent()==pkg.Scope()||!typedIROwnedTransientBytes(v.Type()){return nil}
 return v
}

func typedIROwnedTransientViewSourceFence(p *IRProgram,derive,view,copyMethod *typedIROwnedLifecycleContract)(*typedIROwnedTransientSourceViews,error){
 fail:=func(reason string)(*typedIROwnedTransientSourceViews,error){return nil,fmt.Errorf("unproved checked transient derived resource view: %s",reason)}
 if p==nil||derive==nil||view==nil||copyMethod==nil||derive.Mode!="derive_owned_interface"||derive.Derived==nil||derive.Interface==nil||
 view.Mode!="read_view"||copyMethod.Mode!="generated_method"||view.Owner!=derive.Derived||copyMethod.Owner!=derive.Derived||view.Origin==copyMethod.Origin{return fail("explicit checked derived contracts")}
 // Rejoin exact current Go checker objects/ABIs, never the source
 // report from another program or a string-named method.
 for _,c:=range []*typedIROwnedLifecycleContract{derive,view,copyMethod}{
  now,err:=typedIROwnedLifecycleContractFor(p,c.Owner,c.Origin,c.Mode,c.Derived)
  if err!=nil||now.ABI!=c.ABI||now.Declaration.decl!=c.Declaration.decl{return fail("actual source contract rejoin")}
 }
 ptr:=types.NewPointer(derive.Derived)
 ifType:=derive.Origin.Type().(*types.Signature).Results().At(0).Type()
 methodSet:=types.NewMethodSet(ptr)
 var viewInterface,copyInterface *types.Func
 for j:=0;j<derive.Interface.NumMethods();j++{
  member:=derive.Interface.Method(j);sel:=methodSet.Lookup(member.Pkg(),member.Name())
  if sel==nil||len(sel.Index())!=1{return fail("actual direct concrete interface member")}
  if sel.Obj()==view.Origin{viewInterface=member}
  if sel.Obj()==copyMethod.Origin{copyInterface=member}
 }
 if viewInterface==nil||copyInterface==nil{return fail("view and generated copy actual interface membership")}
 vs:=view.Origin.Type().(*types.Signature);cs:=copyMethod.Origin.Type().(*types.Signature)
 errType:=types.Universe.Lookup("error").Type()
 if vs.Params().Len()!=0||vs.Results().Len()!=2||!typedIROwnedTransientBytes(vs.Results().At(0).Type())||!types.Identical(vs.Results().At(1).Type(),errType)||
 cs.Params().Len()!=1||!typedIROwnedTransientBytes(cs.Params().At(0).Type())||cs.Results().Len()!=2||!typedIROwnedTransientBytes(cs.Results().At(0).Type())||
 !types.Identical(cs.Results().At(1).Type(),errType){return fail("actual exact byte-view/copy call shape")}
 out:=&typedIROwnedTransientSourceViews{ViewDeclaration:view.Declaration.ID,CopyDeclaration:copyMethod.Declaration.ID,Views:[]typedIROwnedTransientViewSite{},Copies:[]typedIROwnedTransientCopySite{}}
 for _,file:=range p.Files[1:]{
  pkg:=p.SourcePackage(file.Package)
  if pkg==nil||pkg.Info==nil||file.AST==nil{return fail("actual selected source file")}
  info:=pkg.Info;parents:=typedIRDiagnosticParents(file.AST)
  climb:=func(n ast.Node)ast.Node{
   for {par,ok:=parents.parent[n].(*ast.ParenExpr);if !ok||par.X!=n{return n};n=par}
  }
  // No source-position-only claim: all accepted references must be
  // immediate, typed method calls, in an ordinary source declaration.
  directCall:=func(sel *ast.SelectorExpr,member,concrete *types.Func)(*ast.CallExpr,*ast.FuncDecl,bool){
   selection:=info.Selections[sel]
   if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1{return nil,nil,false}
   if selection.Obj()==member{if !types.Identical(selection.Recv(),ifType){return nil,nil,false}}else if selection.Obj()==concrete{
    if !types.Identical(selection.Recv(),ptr){return nil,nil,false}
   }else{return nil,nil,false}
   receiver:=typedIROwnedTransientIdent(info,sel.X)
   if receiver==nil||receiver.Pkg()!=pkg.Type||receiver.Parent()==nil||receiver.Parent()==pkg.Type.Scope()||
    !(types.Identical(receiver.Type(),ptr)||types.Identical(receiver.Type(),ifType)){return nil,nil,false}
   n:=climb(sel);call,ok:=parents.parent[n].(*ast.CallExpr);if !ok||call.Fun!=n{return nil,nil,false}
   for anc:=parents.parent[call];anc!=nil;anc=parents.parent[anc]{
    switch x:=anc.(type){
    case *ast.FuncDecl:return call,x,true
    case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return nil,nil,false
    }
   }
   return nil,nil,false
  }
  statement:=func(n ast.Node,block *ast.BlockStmt)(int,bool){
   for n!=nil&&parents.parent[n]!=block{n=parents.parent[n]}
   if n==nil{return 0,false}
   for j,s:=range block.List{if s==n{return j,true}}
   return 0,false
  }
  region:=func(n ast.Node)(IRSpan,string,error){
   span:=p.Span(file.ID,n);digest,err:=typedIRManualMaintenanceRegionSHA(p,file.ID,n)
   return span,digest,err
  }
  var failure error
  ast.Inspect(file.AST,func(n ast.Node)bool{
   if failure!=nil{return false}
   sel,ok:=n.(*ast.SelectorExpr);if !ok{return true}
   obj,_:=info.Uses[sel.Sel].(*types.Func)
   if obj==nil{return true}
   isView:=obj==viewInterface||obj==view.Origin
   isCopy:=obj==copyInterface||obj==copyMethod.Origin
   if !isView&&!isCopy{return true}
   reject:=func(reason string)bool{failure=fmt.Errorf("unproved checked transient derived resource view: %s (%s)",reason,file.Path);return false}
   member,concrete:=viewInterface,view.Origin
   if isCopy{member,concrete=copyInterface,copyMethod.Origin}
   call,decl,ok:=directCall(sel,member,concrete);if !ok{return reject("not an immediate checked selected method call")}
   if call.Ellipsis.IsValid(){return reject("unexpected variadic call")}
   node:=climb(call)
   assign,ok:=parents.parent[node].(*ast.AssignStmt)
   if !ok||assign.Tok!=token.DEFINE||len(assign.Rhs)!=1||assign.Rhs[0]!=node||len(assign.Lhs)!=2{return reject("result does not enter exact fresh local tuple")}
   block,ok:=parents.parent[assign].(*ast.BlockStmt);if !ok{return reject("result not in ordinary lexical block")}
   seed,ok:=statement(assign,block);if !ok{return reject("actual lexical statement")}
   if isView{
    if len(call.Args)!=0{return reject("unexpected view argument")}
    value:=typedIROwnedTransientLocal(info,assign.Lhs[0],pkg.Type)
    id,_:=ast.Unparen(assign.Lhs[0]).(*ast.Ident)
    if value==nil||id==nil||info.Defs[id]!=value{return reject("view not a fresh checked local byte slot")}
    errID,_:=ast.Unparen(assign.Lhs[1]).(*ast.Ident)
    errorObject,_:=info.Defs[errID].(*types.Var)
    if errID==nil||errorObject==nil||errorObject.Name()=="_"||!types.Identical(errorObject.Type(),errType)||errorObject.Parent()==pkg.Type.Scope(){return reject("view not paired with fresh checked local error slot")}
    span,digest,err:=region(call);if err!=nil{failure=err;return false}
    item:=typedIROwnedTransientViewSite{File:file.Path,GoSHA256:typedIRManualDigest(file.Source),Call:span,CallSHA256:digest,
      ConcreteDeclaration:view.Declaration.ID,Assignment:p.Span(file.ID,assign),Uses:[]typedIROwnedTransientViewUse{},object:value,errorObject:errorObject,call:call}
    latest:=seed
    appendCalls:=map[*ast.CallExpr]bool{}
    ast.Inspect(decl.Body,func(used ast.Node)bool{
     if failure!=nil{return false}
     ref,ok:=used.(*ast.Ident);if !ok||info.Uses[ref]!=value{return true}
     pos,ok:=statement(ref,block);if !ok||pos<=seed{return reject("view observed outside its seed's lexical extent")}
     if pos>latest{latest=pos}
     arg:=climb(ref);kind:="";consumer:=parents.parent[arg]
     switch use:=parents.parent[arg].(type){
     case *ast.BinaryExpr:
      if use.Op!=token.EQL&&use.Op!=token.NEQ{return reject("unsupported view comparison")}
      other:=use.X;if other==arg{other=use.Y}else if use.Y!=arg{return reject("different comparison operand")}
      if !typedIROwnedTransientNil(info,other){return reject("view identity or nonnil comparison")}
      kind="nil_test"
     case *ast.IndexExpr:
      if use.X!=arg||!types.Identical(info.TypeOf(use),types.Typ[types.Uint8]){return reject("unsupported view index")}
      // Statement scan below excludes assignments/incdec. Explicitly
      // exclude address-based observations and mutation/identity.
      if u,ok:=parents.parent[climb(use)].(*ast.UnaryExpr);ok&&u.Op==token.AND{return reject("view backing address observation")}
      kind="byte_read"
     case *ast.CallExpr:
      if typedIROwnedTransientBuiltin(info,use,"len")&&len(use.Args)==1&&use.Args[0]==arg&&!use.Ellipsis.IsValid(){kind="length";break}
      if decl!=copyMethod.Declaration.decl||!typedIROwnedTransientBuiltin(info,use,"append")||
       len(use.Args)!=2||use.Args[1]!=arg||!use.Ellipsis.IsValid(){return reject("view passed to unsupported callable")}
      dst,ok:=ast.Unparen(use.Args[0]).(*ast.SliceExpr)
      if !ok||dst.Slice3||dst.Low!=nil||dst.High==nil||dst.Max!=nil||typedIROwnedTransientIdent(info,dst.X)!=cs.Params().At(0){return reject("copy append must use exact destination parameter")}
      high,ok:=typedIROwnedTransientConstant(info,dst.High);if !ok||high!=0{return reject("copy destination must be dst[:0]")}
      // The original generated Copy must never rebind or let its
      // caller-owned destination parameter escape before the append.
      // This first direct source profile admits its exact sole use.
      destinationUses:=0
      ast.Inspect(decl.Body,func(n ast.Node)bool{
       id,ok:=n.(*ast.Ident);if ok&&info.Uses[id]==cs.Params().At(0){destinationUses++;if id!=ast.Unparen(dst.X){failure=fmt.Errorf("generated copy destination parameter has additional use")}}
       return true
      })
      if failure!=nil||destinationUses!=1{return reject("generated copy destination parameter not independently preserved")}
      ret,ok:=parents.parent[climb(use)].(*ast.ReturnStmt)
      if !ok||len(ret.Results)!=2||ret.Results[0]!=climb(use)||!typedIROwnedTransientNil(info,ret.Results[1]){return reject("copy append must return independent destination")}
      appendCalls[use]=true;kind="independent_copy_out"
     default:return reject("view alias, address, return, mutation or nonlocal escape")
     }
     span,digest,err:=region(ref);if err!=nil{failure=err;return false}
     cspan,cdigest,err:=region(consumer);if err!=nil{failure=err;return false}
     item.Uses=append(item.Uses,typedIROwnedTransientViewUse{span,digest,cspan,cdigest,kind})
     return true
    })
    if failure!=nil{return false}
    if len(item.Uses)==0{return reject("no actual observation of selected view")}
    // First source profile intentionally permits only local scalar
    // observations and nil/error branches between seed and final use.
    // Any unknown call or cursor/parent transition is a barrier,
    // including calls in a nested conditional that may execute.
    for j:=seed+1;j<=latest;j++{
     ast.Inspect(block.List[j],func(n ast.Node)bool{
      if failure!=nil{return false}
      switch x:=n.(type){
      case *ast.ForStmt,*ast.RangeStmt,*ast.SwitchStmt,*ast.TypeSwitchStmt,*ast.SelectStmt,*ast.BranchStmt,*ast.LabeledStmt,
       *ast.GoStmt,*ast.DeferStmt,*ast.FuncLit,*ast.AssignStmt,*ast.IncDecStmt,*ast.SendStmt:return reject("intervening control, mutation or asynchronous observation")
      case *ast.UnaryExpr:
       if x.Op==token.ARROW||x.Op==token.AND{return reject("intervening receive or address escape")}
      case *ast.CallExpr:
       tv,ok:=info.Types[x.Fun]
       if ok&&tv.IsType(){return true}
       if appendCalls[x]||typedIROwnedTransientBuiltin(info,x,"len")||typedIROwnedTransientBuiltin(info,x,"println")||typedIROwnedTransientBuiltin(info,x,"print"){return true}
       return reject("intervening unproved call or owner/cursor transition")
      }
      return true
     })
     if failure!=nil{return false}
    }
    sort.Slice(item.Uses,func(i,j int)bool{return item.Uses[i].Span.Start<item.Uses[j].Span.Start})
    out.Views=append(out.Views,item)
   }else{
    if len(call.Args)!=1{return reject("unexpected copy argument")}
    dest:=typedIROwnedTransientLocal(info,call.Args[0],pkg.Type)
    if dest==nil{return reject("copy destination is not exact local byte slice")}
    allocation:=-1;var allocCall *ast.CallExpr;var capacity int64
    for j:=0;j<seed;j++{
     stmt,ok:=block.List[j].(*ast.AssignStmt)
     if !ok||stmt.Tok!=token.DEFINE||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1||typedIROwnedTransientIdent(info,stmt.Lhs[0])!=dest{continue}
     id,ok:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident);if !ok||info.Defs[id]!=dest{return reject("different copy destination declaration")}
     mk,ok:=ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
     if !ok||!typedIROwnedTransientBuiltin(info,mk,"make")||len(mk.Args)!=3||mk.Ellipsis.IsValid()||!typedIROwnedTransientBytes(info.TypeOf(mk)){return reject("copy destination not independent make")}
     length,ok:=typedIROwnedTransientConstant(info,mk.Args[1]);if !ok||length!=0{return reject("copy destination make length")}
     cap,ok:=typedIROwnedTransientConstant(info,mk.Args[2]);if !ok||cap<0||cap>1<<20{return reject("copy destination explicit bounded capacity")}
     if allocation>=0{return reject("duplicate copy destination definition")}
     allocation=j;allocCall=mk;capacity=cap
    }
    if allocation<0{return reject("missing independently allocated copy destination")}
    // A separately captured local slice window is allowed for ordinary
    // Go backing identity observations. No call, address escape, write,
    // rebind or nonlocal alias can occur between allocation and Copy.
    aliases:=[]typedIROwnedTransientCopyAlias{}
    for j:=allocation+1;j<seed;j++{
     stmt,ok:=block.List[j].(*ast.AssignStmt)
     if !ok||stmt.Tok!=token.DEFINE||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1{return reject("intervening copy destination effect")}
     alias:=typedIROwnedTransientLocal(info,stmt.Lhs[0],pkg.Type)
     id,_:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident)
     slice,ok:=ast.Unparen(stmt.Rhs[0]).(*ast.SliceExpr)
     if !ok||alias==nil||alias==dest||id==nil||info.Defs[id]!=alias||typedIROwnedTransientIdent(info,slice.X)!=dest{return reject("unproved copy destination alias")}
     span,digest,err:=region(slice);if err!=nil{failure=err;return false}
     window:=typedIROwnedTransientCopyAlias{Span:span,SHA256:digest,Bounds:[]int64{},object:alias}
     for j,bound:=range []ast.Expr{slice.Low,slice.High,slice.Max}{
      if bound==nil{continue}
      v,ok:=typedIROwnedTransientConstant(info,bound);if !ok{return reject("effectful copy destination slice bound")}
      window.BoundMask|=1<<uint(j);window.Bounds=append(window.Bounds,v)
     }
     aliases=append(aliases,window)
    }
    span,digest,err:=region(call);if err!=nil{failure=err;return false}
    aspan,adigest,err:=region(allocCall);if err!=nil{failure=err;return false}
    out.Copies=append(out.Copies,typedIROwnedTransientCopySite{File:file.Path,GoSHA256:typedIRManualDigest(file.Source),Call:span,CallSHA256:digest,
     Allocation:aspan,AllocationSHA256:adigest,DestinationCapacity:capacity,object:dest,Aliases:aliases,allocation:allocCall,call:call})
   }
   return true
  })
  if failure!=nil{return nil,failure}
 }
 if len(out.Views)==0||len(out.Copies)==0{return fail("missing checked actual View/Copy consumer sites")}
 copyAppend:=0
 for _,site:=range out.Views{for _,use:=range site.Uses{if use.Kind=="independent_copy_out"{copyAppend++}}}
 if copyAppend!=1{return fail("missing exact original generated Copy spread append")}
 sort.Slice(out.Views,func(i,j int)bool{if out.Views[i].File!=out.Views[j].File{return out.Views[i].File<out.Views[j].File};return out.Views[i].Call.Start<out.Views[j].Call.Start})
 sort.Slice(out.Copies,func(i,j int)bool{if out.Copies[i].File!=out.Copies[j].File{return out.Copies[i].File<out.Copies[j].File};return out.Copies[i].Call.Start<out.Copies[j].Call.Start})
 if err:=p.checkSourceSnapshot();err!=nil{return nil,err}
 return out,nil
}
