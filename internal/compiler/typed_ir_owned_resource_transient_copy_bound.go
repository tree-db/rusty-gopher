package compiler

// Exact selected source row bound for the first derived Copy(dst) operation.
// The bounded owner constructor makes independent fixed-length byte rows,
// and the current selected source never rebinds or escapes the outer row
// slice header. This is NOT a general heap-growth contract or a proof of
// arbitrary handwritten View output: the emitted append must fail before
// growth outside the checked capacity. Original nil-dst Copy is separate.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedTransientCopyBound struct{
 Constructor string `json:"constructor"`
 RowField string `json:"row_field"`
 ParentField string `json:"parent_field"`
 ConstructorLiteral IRSpan `json:"constructor_literal"`
 ConstructorLiteralSHA256 string `json:"constructor_literal_sha256"`
 MaxViewBytes int64 `json:"max_view_bytes"`
 MinDestinationCapacity int64 `json:"min_destination_capacity"`
 RowReadSites []IRSpan `json:"row_read_sites"`
 RequiresRuntimeNoGrowth bool `json:"requires_runtime_no_growth"`
}
func typedIROwnedTransientCopyBoundFor(p *IRProgram,open,derive,view *typedIROwnedLifecycleContract,source *typedIROwnedTransientSourceViews)(*typedIROwnedTransientCopyBound,error){
 fail:=func(reason string)(*typedIROwnedTransientCopyBound,error){return nil,fmt.Errorf("unproved checked derived Copy row bound: %s",reason)}
 if p==nil||open==nil||derive==nil||view==nil||source==nil||open.Mode!="construct_owned"||open.Owner!=derive.Owner||
 view.Owner!=derive.Derived||source.ViewDeclaration!=view.Declaration.ID||len(source.Copies)==0{return fail("different selected constructor/view/copy shape")}
 if e:=typedIROwnedLifecycleDirectFreshReturns(p,open);e!=nil{return nil,e}
 parent,e:=typedIROwnedLifecycleDirectParentCapture(p,derive);if e!=nil{return nil,e}
 owner:=open.Owner
 st,ok:=owner.Underlying().(*types.Struct);if !ok{return fail("missing exact owner structure")}
 rowType:=types.NewSlice(types.NewSlice(types.Typ[types.Uint8]))
 var rows *types.Var
 for j:=0;j<st.NumFields();j++{
  v:=st.Field(j);if !types.Identical(v.Type(),rowType){continue}
  if rows!=nil||v.Exported()||v.Embedded(){return fail("ambiguous/private checked row field")}
  rows=v
 }
 if rows==nil{return fail("missing checked nested byte rows")}
 opkg,ofile,odecl,e:=typedIROwnedLifecycleSource(p,open.Origin);if e!=nil{return nil,e}
 vpkg,_,vdecl,e:=typedIROwnedLifecycleSource(p,view.Origin);if e!=nil{return nil,e}
 vsig:=view.Origin.Type().(*types.Signature)
 actualRow:=func(info *types.Info,expr ast.Expr)bool{
  sel,ok:=ast.Unparen(expr).(*ast.SelectorExpr);if !ok{return false}
  pick:=info.Selections[sel]
  if pick==nil||pick.Kind()!=types.FieldVal||pick.Obj()!=rows||len(pick.Index())!=1{return false}
  ps,ok:=ast.Unparen(sel.X).(*ast.SelectorExpr);if !ok{return false}
  selParent:=info.Selections[ps]
  return selParent!=nil&&selParent.Kind()==types.FieldVal&&selParent.Obj()==parent&&len(selParent.Index())==1&&
      typedIROwnedLifecycleLocal(info,ps.X,vsig.Recv())
 }
 good:=true;viewRows:=0
 ast.Inspect(vdecl.Body,func(n ast.Node)bool{
  if !good{return false};if _,ok:=n.(*ast.FuncLit);ok{good=false;return false}
  r,ok:=n.(*ast.ReturnStmt);if !ok{return true}
  if len(r.Results)!=2{good=false;return false}
  if typedIROwnedTransientNil(vpkg.Info,r.Results[0]){return false}
  x,ok:=ast.Unparen(r.Results[0]).(*ast.IndexExpr)
  if !ok||!actualRow(vpkg.Info,x.X){good=false;return false}
  viewRows++;return false
 })
 if !good||viewRows==0{return fail("view returns unrelated/unbounded bytes")}
 result:=&typedIROwnedTransientCopyBound{Constructor:open.Declaration.ID,RowField:rows.Name(),ParentField:parent.Name(),RequiresRuntimeNoGrowth:true}
 var foundLiteral *ast.CompositeLit
 var ownerLiteral *ast.CompositeLit
 var foundKey *ast.Ident
 ast.Inspect(odecl.Body,func(n ast.Node)bool{
  if !good{return false};if _,ok:=n.(*ast.FuncLit);ok{good=false;return false}
  lit,ok:=n.(*ast.CompositeLit);if !ok||opkg.Info.TypeOf(lit)==nil||!types.Identical(opkg.Info.TypeOf(lit),owner){return true}
  if ownerLiteral!=nil{good=false;return false}
  ownerLiteral=lit
  for _,elt:=range lit.Elts{
   kv,ok:=elt.(*ast.KeyValueExpr);if !ok{good=false;return false}
   key,ok:=kv.Key.(*ast.Ident);if !ok{good=false;return false}
   if opkg.Info.Uses[key]!=rows{continue}
   if foundKey!=nil{good=false;return false};foundKey=key
   nested,ok:=ast.Unparen(kv.Value).(*ast.CompositeLit)
   if !ok||!types.Identical(opkg.Info.TypeOf(nested),rowType){good=false;return false}
   foundLiteral=nested
   for _,item:=range nested.Elts{
    row,ok:=ast.Unparen(item).(*ast.CompositeLit)
    if !ok||!typedIROwnedTransientBytes(opkg.Info.TypeOf(row)){good=false;return false}
    for _,v:=range row.Elts{if _,ok:=v.(*ast.KeyValueExpr);ok{good=false;return false}}
    if int64(len(row.Elts))>result.MaxViewBytes{result.MaxViewBytes=int64(len(row.Elts))}
   }
  }
  return true
 })
 if !good||foundLiteral==nil||foundKey==nil{return fail("missing exact direct owner nested byte-row allocation")}
 result.ConstructorLiteral=p.Span(ofile,foundLiteral)
 result.ConstructorLiteralSHA256,e=typedIRManualMaintenanceRegionSHA(p,ofile,foundLiteral);if e!=nil{return nil,e}
 result.MinDestinationCapacity=source.Copies[0].DestinationCapacity
 for _,c:=range source.Copies{if c.DestinationCapacity<result.MinDestinationCapacity{result.MinDestinationCapacity=c.DestinationCapacity}}
 if result.MaxViewBytes>result.MinDestinationCapacity||result.MinDestinationCapacity<0{return fail("source row bound exceeds actual independent Copy destination cap")}
 // Every actual source reference to this private outer row field must be
 // either the single constructor key, builtin len, or a direct row index
 // whose descriptor is returned or sampled into a fresh local. No pointer,
 // outer header assignment, clear/append, address, or aggregate escape.
 for _,pr:=range p.Packages[1:]{
  pkg:=p.SourcePackage(pr.ID)
  if pkg==nil {if p.StockPaths[pr.Path]{continue};return fail("missing exact selected source package for row census")}
  if pkg.Info==nil{return fail("missing exact selected checker information for row census")}
  for _,file:=range pkg.Files{
   parents:=map[ast.Node]ast.Node{};stack:=[]ast.Node{}
   ast.Inspect(file,func(n ast.Node)bool{if n==nil{stack=stack[:len(stack)-1];return true};if len(stack)>0{parents[n]=stack[len(stack)-1]};stack=append(stack,n);return true})
   fileID:=p.fileIDs[file]
   var otherAllocation bool
   ast.Inspect(file,func(n ast.Node)bool{
    if otherAllocation{return false}
    switch x:=n.(type){
    case *ast.CompositeLit:if pkg.Info.TypeOf(x)!=nil&&types.Identical(pkg.Info.TypeOf(x),owner)&&x!=ownerLiteral{otherAllocation=true}
    case *ast.AssignStmt:for _,lhs:=range x.Lhs{if pkg.Info.TypeOf(lhs)!=nil&&types.Identical(pkg.Info.TypeOf(lhs),owner){otherAllocation=true}}
    case *ast.RangeStmt:for _,lhs:=range []ast.Expr{x.Key,x.Value}{if lhs!=nil&&pkg.Info.TypeOf(lhs)!=nil&&types.Identical(pkg.Info.TypeOf(lhs),owner){otherAllocation=true}}
    }
    return !otherAllocation
   })
   if otherAllocation{return fail("alternate original owner allocation or whole-state assignment")}
   for id,obj:=range pkg.Info.Uses{
    if obj!=rows{continue}
    if _,ok:=parents[id];!ok{continue}
    if id==foundKey{continue}
    sel,ok:=parents[id].(*ast.SelectorExpr);if !ok||sel.Sel!=id{return fail("unproved row field reference")}
    s:=pkg.Info.Selections[sel]
    if s==nil||s.Kind()!=types.FieldVal||s.Obj()!=rows||len(s.Index())!=1{return fail("unproved exact selected row field")}
    switch use:=parents[sel].(type){
    case *ast.CallExpr:
     if !typedIROwnedTransientBuiltin(pkg.Info,use,"len")||len(use.Args)!=1||use.Args[0]!=sel{return fail("outer row header escapes or mutates")}
    case *ast.IndexExpr:
     if use.X!=sel{return fail("outer row header escapes as index")}
     switch u:=parents[use].(type){
     case *ast.ReturnStmt:
      if len(u.Results)!=2||u.Results[0]!=use||pkg!=vpkg||!actualRow(pkg.Info,sel){return fail("row descriptor returned from unrelated view")}
     case *ast.AssignStmt:
      if u.Tok!=token.DEFINE||len(u.Rhs)!=1||u.Rhs[0]!=use||len(u.Lhs)!=1{return fail("row descriptor rebinding or escape")}
      if key,ok:=u.Lhs[0].(*ast.Ident);!ok||pkg.Info.Defs[key]==nil{return fail("row descriptor not sampled to fresh local")}
     default:return fail("row index write, address or escape")
     }
    default:return fail("outer row header escapes or mutates")
    }
    result.RowReadSites=append(result.RowReadSites,p.Span(fileID,sel))
   }
  }
 }
 if len(result.RowReadSites)==0{return fail("missing actual row source reference census")}
 sort.Slice(result.RowReadSites,func(i,j int)bool{a,b:=result.RowReadSites[i],result.RowReadSites[j];if a.File!=b.File{return a.File<b.File};return a.Start<b.Start})
 return result,nil
}
