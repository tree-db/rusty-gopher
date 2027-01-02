package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "strings"
)

// Exact selected source proof, separate from the ambient unicode package
// and the legacy membership runtime. Only the three direct predicate roots
// consume this static projection; the mutable exported tables do not.
type typedIRUnicodeRange struct{ lo,hi,stride uint64 }
type typedIRUnicodeReceipt struct {
 selection typedIRMathPureSelection
 tables [3][]typedIRUnicodeRange
}
var typedIRUnicodeNames=[3]string{"IsLetter","IsDigit","IsSpace"}
func typedIRUnicodePins()map[string]string{return map[string]string{
 "casetables.go":"b70c5009086ffaef3d8191924481b9b2a39108afb42d9f2b979ecf670c77670c",
 "digit.go":"dfb14dbbcb918a6c7ee9be15293327d022f9d64a4c1a90f9c8049b682e799761",
 "graphic.go":"46a43107a87c88cf17a05a557e00dbf6b0f4bb53ebcd7d3035e02f1e67c428be",
 "letter.go":"b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe",
 "tables.go":"6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1",
}}
func typedIRUnicodeConst(info *types.Info,e ast.Expr)(uint64,bool){
 v:=info.Types[ast.Unparen(e)].Value
 if v==nil{return 0,false};return constant.Uint64Val(v)
}
func typedIRUnicodeStatic(info *types.Info,ready map[*types.Var]bool,e ast.Expr)bool{
 e=ast.Unparen(e)
 if info.Types[e].Value!=nil{return true}
 switch x:=e.(type){
 case *ast.Ident:
  v,_:=info.Uses[x].(*types.Var);return ready[v]||info.Uses[x]==types.Universe.Lookup("nil")
 case *ast.UnaryExpr:
  _,literal:=ast.Unparen(x.X).(*ast.CompositeLit)
  return x.Op==token.AND&&literal&&typedIRUnicodeStatic(info,ready,x.X)
 case *ast.CompositeLit:
  t:=info.TypeOf(x);if t==nil{return false}
  switch u:=t.Underlying().(type){
  case *types.Array,*types.Slice,*types.Map,*types.Struct:
   for _,elt:=range x.Elts{
    if kv,ok:=elt.(*ast.KeyValueExpr);ok {
     if st,ok:=u.(*types.Struct);ok {
      id,ok:=kv.Key.(*ast.Ident);if !ok{return false};field:=false
      for k:=0;k<st.NumFields();k++{if info.Uses[id]==st.Field(k){field=true}}
      if !field{return false}
     }else if !typedIRUnicodeStatic(info,ready,kv.Key){return false}
     elt=kv.Value
    }
    if !typedIRUnicodeStatic(info,ready,elt){return false}
   }
   return true
  }
 }
 return false
}
func typedIRUnicodeInit(pkg *types.Package,info *types.Info,files []*ast.File)(map[*types.Var]ast.Expr,bool){
 ready:=map[*types.Var]bool{};want:=map[*types.Var]bool{};rows:=map[*types.Var]ast.Expr{}
 for _,f:=range files{for _,d:=range f.Decls{
  g,ok:=d.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
  for _,raw:=range g.Specs{
   spec,ok:=raw.(*ast.ValueSpec);if !ok{return nil,false}
   for _,id:=range spec.Names{
    v,ok:=info.Defs[id].(*types.Var)
    if !ok||v.Pkg()!=pkg||v.Parent()!=pkg.Scope()||pkg.Scope().Lookup(id.Name)!=v||want[v]||ready[v]{return nil,false}
    if len(spec.Values)==0{ready[v]=true}else{want[v]=true}
   }
  }
 }}
 for _,r:=range info.InitOrder{
  if r==nil||len(r.Lhs)!=1||!typedIRUnicodeStatic(info,ready,r.Rhs){return nil,false}
  v:=r.Lhs[0];if !want[v]||ready[v]{return nil,false};ready[v]=true;rows[v]=r.Rhs
 }
 for v:=range want{if !ready[v]{return nil,false}}
 return rows,true
}
func typedIRUnicodeMember(r uint64,rows []typedIRUnicodeRange)bool{
 for _,x:=range rows{if r>=x.lo&&r<=x.hi&&(r-x.lo)%x.stride==0{return true}}
 return false
}
func typedIRUnicodeTable(pkg *types.Package,info *types.Info,init map[*types.Var]ast.Expr,alias,backing string)([]typedIRUnicodeRange,bool){
 a,_:=pkg.Scope().Lookup(alias).(*types.Var);v,_:=pkg.Scope().Lookup(backing).(*types.Var)
 if a==nil||v==nil||!types.Identical(a.Type(),v.Type()){return nil,false}
 id,ok:=ast.Unparen(init[a]).(*ast.Ident);if !ok||info.Uses[id]!=v{return nil,false}
 rt,_:=pkg.Scope().Lookup("RangeTable").(*types.TypeName);if rt==nil||!types.Identical(v.Type(),types.NewPointer(rt.Type())){return nil,false}
 unary,ok:=init[v].(*ast.UnaryExpr);if !ok||unary.Op!=token.AND{return nil,false}
 lit,ok:=unary.X.(*ast.CompositeLit);if !ok||!types.Identical(info.TypeOf(lit),rt.Type()){return nil,false}
 st,ok:=rt.Type().Underlying().(*types.Struct);if !ok||st.NumFields()!=3{return nil,false}
 var halves [2][]typedIRUnicodeRange;offset:=uint64(0);seen:=map[string]bool{}
 for _,raw:=range lit.Elts{
  kv,ok:=raw.(*ast.KeyValueExpr);if !ok{return nil,false}
  key,ok:=kv.Key.(*ast.Ident);if !ok||seen[key.Name]{return nil,false};seen[key.Name]=true
  switch key.Name{
  case "LatinOffset":
   if info.Uses[key]!=st.Field(2)||!types.Identical(st.Field(2).Type(),types.Typ[types.Int]){return nil,false}
   offset,ok=typedIRUnicodeConst(info,kv.Value);if !ok{return nil,false}
  case "R16","R32":
   j:=0;lo,hi:=uint64(0),uint64(0xffff);kind:=types.Uint16;name:="Range16"
   if key.Name=="R32"{j=1;lo,hi=0x10000,0x10ffff;kind=types.Uint32;name="Range32"}
   if info.Uses[key]!=st.Field(j){return nil,false}
   elem,_:=pkg.Scope().Lookup(name).(*types.TypeName);if elem==nil{return nil,false}
   rs,ok:=elem.Type().Underlying().(*types.Struct);if !ok||rs.NumFields()!=3{return nil,false}
   for k,n:=range []string{"Lo","Hi","Stride"}{if rs.Field(k).Name()!=n||!types.Identical(rs.Field(k).Type(),types.Typ[kind]){return nil,false}}
   sl,ok:=kv.Value.(*ast.CompositeLit);if !ok||!types.Identical(info.TypeOf(sl),types.NewSlice(elem.Type()))||!types.Identical(st.Field(j).Type(),types.NewSlice(elem.Type())){return nil,false}
   for _,el:=range sl.Elts{
    row,ok:=el.(*ast.CompositeLit);if !ok||len(row.Elts)!=3||!types.Identical(info.TypeOf(row),elem.Type()){return nil,false}
    var n [3]uint64
    for k,x:=range row.Elts{n[k],ok=typedIRUnicodeConst(info,x);if !ok{return nil,false}}
    if n[0]<lo||n[1]>hi||n[0]>n[1]||n[2]==0||(n[1]-n[0])%n[2]!=0{return nil,false}
    a:=halves[j];if len(a)>0&&a[len(a)-1].hi>=n[0]{return nil,false}
    halves[j]=append(a,typedIRUnicodeRange{n[0],n[1],n[2]})
   }
  default:return nil,false
  }
 }
 count:=uint64(0);for _,x:=range halves[0]{if x.hi<=255{count++}}
 if offset!=count||len(halves[0])+len(halves[1])==0{return nil,false}
 return append(halves[0],halves[1]...),true
}
func authenticateTypedIRUnicodeSource(p *IRProgram,dep *types.Package)(*typedIRUnicodeReceipt,error){
 bad:=func(s string)(*typedIRUnicodeReceipt,error){return nil,fmt.Errorf("stock unicode selected scalar proof: %s",s)}
 if p==nil||dep==nil||dep.Path()!="unicode"||dep.Name()!="unicode"||p.packageIDs[dep]!=0||!p.StockPaths["unicode"]||p.GoSizes==nil||p.IntBits!=64{return bad("different actual canonical owner")}
 profile:=p.StockProfile
 if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||os.Getenv("GOCOMPILEDEBUG")!=""||os.Getenv("GOEXPERIMENT")!=""||!dep.Complete()||len(dep.Imports())!=0||len(profile.packages["unicode"].Imports)!=0{return bad("different selected profile")}
 fs:=token.NewFileSet()
 files,selected,err:=typedIRMathPureSelected(profile,"unicode",typedIRUnicodePins(),fs);if err!=nil{return nil,err}
 info:=typedIRMathPureInfo()
 cfg:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(path string)(*types.Package,error){return nil,fmt.Errorf("unexpected unicode source import: %s",path)})}
 pkg,err:=cfg.Check("unicode",fs,files,info);if err!=nil{return nil,err}
 init,ok:=typedIRUnicodeInit(pkg,info,files);if !ok{return bad("nonstatic package initializer")}
 // Independently bind the exact pinned scalar body closure to the
 // fresh checked package. Every entered call is to one of the three
 // membership helpers, a checked scalar conversion, or builtin len.
 // No mutable selected table is written or exposed by these six bodies.
 closure:=map[*types.Func]bool{}
 roots:=map[*types.Func]string{}
 for _,name:=range []string{"IsLetter","IsDigit","IsSpace","isExcludingLatin","is16","is32"}{
  fn,_:=pkg.Scope().Lookup(name).(*types.Func)
  if fn==nil||fn.Pkg()!=pkg||fn.Origin()!=fn{return bad("missing checked classifier closure")}
  closure[fn]=true;roots[fn]=name
 }
 found:=map[*types.Func]bool{}
 for _,file:=range files{for _,raw:=range file.Decls{
  d,ok:=raw.(*ast.FuncDecl);if !ok{continue}
  fn,_:=info.Defs[d.Name].(*types.Func);if !closure[fn]{continue}
  if found[fn]||d.Body==nil||d.Recv!=nil{return bad("different checked classifier body")};found[fn]=true
  valid:=true
  ast.Inspect(d.Body,func(n ast.Node)bool{
   if !valid{return false}
   switch x:=n.(type){
   case *ast.CallExpr:
    if info.Types[x.Fun].IsType(){return true}
    id,ok:=ast.Unparen(x.Fun).(*ast.Ident);if !ok{valid=false;return false}
    obj:=info.Uses[id]
    if obj==types.Universe.Lookup("len"){return true}
    called,_:=obj.(*types.Func)
    if !closure[called]||roots[called]!="isExcludingLatin"&&roots[called]!="is16"&&roots[called]!="is32"{valid=false}
   case *ast.Ident:
    if v,ok:=info.Uses[x].(*types.Var);ok&&v.Parent()==pkg.Scope(){
     switch v.Name(){case "Letter","Digit","White_Space","properties":default:valid=false}
    }
   case *ast.AssignStmt:
    for _,lhs:=range x.Lhs{
     id,ok:=lhs.(*ast.Ident);if !ok{valid=false;break}
     if v,ok:=info.Uses[id].(*types.Var);ok&&v.Parent()==pkg.Scope(){valid=false;break}
    }
   case *ast.IncDecStmt:
    id,ok:=x.X.(*ast.Ident);if !ok{valid=false;break}
    if v,ok:=info.Uses[id].(*types.Var);!ok||v.Parent()==pkg.Scope(){valid=false}
   case *ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.FuncLit:
    valid=false
   }
   return valid
  })
  if !valid{return bad("nonlocal classifier body contact")}
 }}
 if len(found)!=len(closure){return bad("different classifier source closure")}
 out:=&typedIRUnicodeReceipt{selection:selected}
 for j,alias:=range []string{"Letter","Digit","White_Space"}{
  fn,_:=pkg.Scope().Lookup(typedIRUnicodeNames[j]).(*types.Func);actual,_:=dep.Scope().Lookup(typedIRUnicodeNames[j]).(*types.Func)
  if fn==nil||actual==nil||!types.Identical(fn.Type(),actual.Type()){return bad("different actual canonical signature")}
  out.tables[j],ok=typedIRUnicodeTable(pkg,info,init,alias,[]string{"_L","_Nd","_White_Space"}[j]);if !ok{return bad("different checked range table geometry")}
 }
 // Exact pinned roots use a Latin1 fast path, then the same selected
 // isExcludingLatin/is16/is32 membership semantics. Independently
 // check every fast-path input against the typed actual range tables.
 prop,_:=pkg.Scope().Lookup("properties").(*types.Var)
 if prop==nil{return bad("missing Latin1 properties")}
 lit,ok:=init[prop].(*ast.CompositeLit);if !ok||len(lit.Elts)!=256{return bad("different Latin1 properties")}
 mask,_:=pkg.Scope().Lookup("pLmask").(*types.Const)
 if mask==nil{return bad("missing Latin1 letter mask")};m,ok:=constant.Uint64Val(mask.Val());if !ok{return bad("invalid Latin1 letter mask")}
 seen:=map[uint64]bool{}
 for _,el:=range lit.Elts{
  kv,ok:=el.(*ast.KeyValueExpr);if !ok{return bad("different Latin1 property row")}
  k,ok:=typedIRUnicodeConst(info,kv.Key);if !ok||k>255||seen[k]{return bad("different Latin1 property key")};seen[k]=true
  v,ok:=typedIRUnicodeConst(info,kv.Value);if !ok||v>255||typedIRUnicodeMember(k,out.tables[0])!=(v&m!=0){return bad("Latin1 letter mismatch")}
 }
 for r:=uint64(0);r<=255;r++{
  if typedIRUnicodeMember(r,out.tables[1])!=(r>='0'&&r<='9'){return bad("Latin1 digit mismatch")}
  white:=r>=9&&r<=13||r==32||r==133||r==160
  if typedIRUnicodeMember(r,out.tables[2])!=white{return bad("Latin1 space mismatch")}
 }
 return out,nil
}
func(r *typedIRUnicodeReceipt) asset()[]byte{
 var w strings.Builder
 w.WriteString("// Derived from the exact selected checked Go Unicode range tables.\n")
 for j,name:=range []string{"LETTER","DIGIT","SPACE"}{
  fmt.Fprintf(&w,"const %s: &[(i32,i32,i32)] = &[\n",name)
  for _,x:=range r.tables[j]{fmt.Fprintf(&w,"    (%d,%d,%d),\n",x.lo,x.hi,x.stride)}
  w.WriteString("];\n")
 }
 w.WriteString("fn member(r:i32, ranges:&[(i32,i32,i32)]) -> bool { let i=ranges.partition_point(|&(_,hi,_)| hi<r); ranges.get(i).is_some_and(|&(lo,_,stride)| r>=lo && (r-lo)%stride==0) }\n")
 for j,name:=range []string{"letter","digit","space"}{fmt.Fprintf(&w,"pub fn is_%s(r:i32)->bool { member(r,%s) }\n",name,[]string{"LETTER","DIGIT","SPACE"}[j])}
 return []byte(w.String())
}
