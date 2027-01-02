package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "strings"
)

type typedIRTrimSpaceUnicodeRange struct{ lo,hi,stride uint64 }
func typedIRTrimSpaceUnicodePins()map[string]string{return map[string]string{
 "casetables.go":"b70c5009086ffaef3d8191924481b9b2a39108afb42d9f2b979ecf670c77670c",
 "digit.go":"dfb14dbbcb918a6c7ee9be15293327d022f9d64a4c1a90f9c8049b682e799761",
 "graphic.go":"46a43107a87c88cf17a05a557e00dbf6b0f4bb53ebcd7d3035e02f1e67c428be",
 "letter.go":"b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe",
 "tables.go":"6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1",
}}
func typedIRTrimSpaceUnicodeConst(info *types.Info,e ast.Expr)(uint64,bool){
 v:=info.Types[ast.Unparen(e)].Value
 if v==nil{return 0,false};return constant.Uint64Val(v)
}
func typedIRTrimSpaceUnicodeStatic(info *types.Info,ready map[*types.Var]bool,e ast.Expr)bool{
 e=ast.Unparen(e)
 if info.Types[e].Value!=nil{return true}
 switch x:=e.(type){
 case *ast.Ident:
  v,_:=info.Uses[x].(*types.Var);return ready[v]||info.Uses[x]==types.Universe.Lookup("nil")
 case *ast.UnaryExpr:
  _,literal:=ast.Unparen(x.X).(*ast.CompositeLit)
  return x.Op==token.AND&&literal&&typedIRTrimSpaceUnicodeStatic(info,ready,x.X)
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
     }else if !typedIRTrimSpaceUnicodeStatic(info,ready,kv.Key){return false}
     elt=kv.Value
    }
    if !typedIRTrimSpaceUnicodeStatic(info,ready,elt){return false}
   }
   return true
  }
 }
 return false
}
func typedIRTrimSpaceUnicodeInit(pkg *types.Package,info *types.Info,files []*ast.File)(map[*types.Var]ast.Expr,bool){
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
  if r==nil||len(r.Lhs)!=1||!typedIRTrimSpaceUnicodeStatic(info,ready,r.Rhs){return nil,false}
  v:=r.Lhs[0];if !want[v]||ready[v]{return nil,false};ready[v]=true;rows[v]=r.Rhs
 }
 for v:=range want{if !ready[v]{return nil,false}}
 return rows,true
}
func typedIRTrimSpaceUnicodeMember(r uint64,rows []typedIRTrimSpaceUnicodeRange)bool{
 for _,x:=range rows{if r>=x.lo&&r<=x.hi&&(r-x.lo)%x.stride==0{return true}}
 return false
}
func typedIRTrimSpaceUnicodeTable(pkg *types.Package,info *types.Info,init map[*types.Var]ast.Expr,alias,backing string)([]typedIRTrimSpaceUnicodeRange,bool){
 a,_:=pkg.Scope().Lookup(alias).(*types.Var);v,_:=pkg.Scope().Lookup(backing).(*types.Var)
 if a==nil||v==nil||!types.Identical(a.Type(),v.Type()){return nil,false}
 id,ok:=ast.Unparen(init[a]).(*ast.Ident);if !ok||info.Uses[id]!=v{return nil,false}
 rt,_:=pkg.Scope().Lookup("RangeTable").(*types.TypeName);if rt==nil||!types.Identical(v.Type(),types.NewPointer(rt.Type())){return nil,false}
 unary,ok:=init[v].(*ast.UnaryExpr);if !ok||unary.Op!=token.AND{return nil,false}
 lit,ok:=unary.X.(*ast.CompositeLit);if !ok||!types.Identical(info.TypeOf(lit),rt.Type()){return nil,false}
 st,ok:=rt.Type().Underlying().(*types.Struct);if !ok||st.NumFields()!=3{return nil,false}
 var halves [2][]typedIRTrimSpaceUnicodeRange;offset:=uint64(0);seen:=map[string]bool{}
 for _,raw:=range lit.Elts{
  kv,ok:=raw.(*ast.KeyValueExpr);if !ok{return nil,false}
  key,ok:=kv.Key.(*ast.Ident);if !ok||seen[key.Name]{return nil,false};seen[key.Name]=true
  switch key.Name{
  case "LatinOffset":
   if info.Uses[key]!=st.Field(2)||!types.Identical(st.Field(2).Type(),types.Typ[types.Int]){return nil,false}
   offset,ok=typedIRTrimSpaceUnicodeConst(info,kv.Value);if !ok{return nil,false}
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
    for k,x:=range row.Elts{n[k],ok=typedIRTrimSpaceUnicodeConst(info,x);if !ok{return nil,false}}
    if n[0]<lo||n[1]>hi||n[0]>n[1]||n[2]==0||(n[1]-n[0])%n[2]!=0{return nil,false}
    a:=halves[j];if len(a)>0&&a[len(a)-1].hi>=n[0]{return nil,false}
    halves[j]=append(a,typedIRTrimSpaceUnicodeRange{n[0],n[1],n[2]})
   }
  default:return nil,false
  }
 }
 count:=uint64(0);for _,x:=range halves[0]{if x.hi<=255{count++}}
 if offset!=count||len(halves[0])+len(halves[1])==0{return nil,false}
 return append(halves[0],halves[1]...),true
}

type typedIRTrimSpaceReceipt struct {
 unicodeSelection typedIRMathPureSelection
 utf8 typedIRUTF8SDKSnapshot
 utf8Inventory typedIRStockInventoryReceipt
 rows [7]typedIRTrimSpaceUnicodeRange
}

func typedIRTrimSpaceSignature(fn *types.Func)bool{
 if fn==nil||fn.Origin()!=fn||fn.Name()!="TrimSpace"||fn.Pkg()==nil||fn.Pkg().Path()!="strings"||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return false}
 sig,ok:=fn.Type().(*types.Signature)
 return ok&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.String]})
}

// Exact selected stock bodies and private constant bitmap are already
// pinned and checked by the parent strings source transaction. This
// receipt only owns their TrimSpace closure and the static Unicode white
// space table, not arbitrary callbacks or direct Unicode/UTF8 imports.
func authenticateTypedIRTrimSpaceSource(p *IRProgram,actual,checked *types.Package,si *types.Info,files []*ast.File,unicodePkg,utf8Pkg *types.Package,root string)(typedIRTrimSpaceReceipt,error){
 var out typedIRTrimSpaceReceipt
 bad:=func(s string)(typedIRTrimSpaceReceipt,error){return typedIRTrimSpaceReceipt{},fmt.Errorf("stock strings.TrimSpace source: %s",s)}
 if p==nil||p.StockProfile==nil||actual==nil||checked==nil||si==nil||unicodePkg==nil||utf8Pkg==nil||unicodePkg.Path()!="unicode"||utf8Pkg.Path()!="unicode/utf8"||!unicodePkg.Complete()||len(unicodePkg.Imports())!=0{return bad("different selected canonical owner")}
 // The unexported strings bitmap and exported Unicode ranges cannot
 // be observed or mutated by another imported package or linker alias.
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Type==nil{return bad("missing actual local source")}
  for _,dep:=range pkg.Source.Type.Imports(){if dep!=actual{return bad("outside package contact in TrimSpace projection")}}
  for _,file:=range pkg.Source.Files{for _,g:=range file.Comments{for _,c:=range g.List{
   words:=strings.Fields(c.Text);if len(words)>0&&words[0]=="//go:linkname"{return bad("linker alias outside TrimSpace projection")}
  }}}
 }
 fs:=token.NewFileSet()
 selected,receipt,err:=typedIRMathPureSelected(p.StockProfile,"unicode",typedIRTrimSpaceUnicodePins(),fs);if err!=nil{return out,err}
 if receipt.root!=root{return bad("different selected Unicode SDK root")}
 ui:=typedIRMathPureInfo()
 cfg:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(path string)(*types.Package,error){return nil,fmt.Errorf("unexpected Unicode import: %s",path)})}
 u,err:=cfg.Check("unicode",fs,selected,ui);if err!=nil{return out,err}
 init,ok:=typedIRTrimSpaceUnicodeInit(u,ui,selected);if !ok{return bad("nonstatic selected Unicode initializer")}
 rows,ok:=typedIRTrimSpaceUnicodeTable(u,ui,init,"White_Space","_White_Space")
 want:=[7]typedIRTrimSpaceUnicodeRange{{9,13,1},{32,133,101},{160,5760,5600},{8192,8202,1},{8232,8233,1},{8239,8287,48},{12288,12288,1}}
 if !ok||len(rows)!=len(want){return bad("different checked White_Space range geometry")}
 for k,r:=range rows{if r!=want[k]{return bad("different checked White_Space row")}}
 for r:=uint64(0);r<=255;r++{if typedIRTrimSpaceUnicodeMember(r,rows)!=(r>=9&&r<=13||r==32||r==133||r==160){return bad("different checked Latin1 space membership")}}
 // Selected IsSpace and its membership helper closure use only local
 // scalar conversions, lexically checked functions and the exact table.
 uf:=[4]string{"IsSpace","isExcludingLatin","is16","is32"}
 uc:=map[*types.Func]bool{};ufound:=map[*types.Func]bool{}
 for _,name:=range uf{f,_:=u.Scope().Lookup(name).(*types.Func);if f==nil||f.Pkg()!=u||f.Origin()!=f{return bad("missing checked Unicode helper")};uc[f]=true}
 for _,file:=range selected{for _,decl:=range file.Decls{
  d,ok:=decl.(*ast.FuncDecl);if !ok{continue};fn,_:=ui.Defs[d.Name].(*types.Func);if !uc[fn]{continue}
  if ufound[fn]||d.Recv!=nil||d.Body==nil{return bad("different selected Unicode body")};ufound[fn]=true
  valid:=true
  ast.Inspect(d.Body,func(n ast.Node)bool{
   if !valid{return false}
   switch x:=n.(type){
   case *ast.CallExpr:
    if ui.Types[x.Fun].IsType(){return true}
    id,ok:=ast.Unparen(x.Fun).(*ast.Ident);if !ok{valid=false;return false}
    obj:=ui.Uses[id];f,_:=obj.(*types.Func);if obj!=types.Universe.Lookup("len")&&!uc[f]{valid=false}
   case *ast.Ident:
    if v,ok:=ui.Uses[x].(*types.Var);ok&&v.Parent()==u.Scope()&&v.Name()!="White_Space"{valid=false}
   case *ast.AssignStmt:
    for _,lhs:=range x.Lhs{id,ok:=lhs.(*ast.Ident);if !ok{valid=false;break};if v,ok:=ui.Uses[id].(*types.Var);ok&&v.Parent()==u.Scope(){valid=false;break}}
   case *ast.IncDecStmt:
    id,ok:=x.X.(*ast.Ident);if !ok{valid=false;break};if v,ok:=ui.Uses[id].(*types.Var);!ok||v.Parent()==u.Scope(){valid=false}
   case *ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.FuncLit:valid=false
   };return valid
  });if !valid{return bad("nonlocal selected Unicode body contact")}
 }}
 if len(ufound)!=len(uc){return bad("different selected Unicode closure")}
 str,runeT,num:=types.Typ[types.String],types.Typ[types.Int32],types.Typ[types.Int]
 space,_:=unicodePkg.Scope().Lookup("IsSpace").(*types.Func);uspace,_:=u.Scope().Lookup("IsSpace").(*types.Func)
 if space==nil||uspace==nil||space.Pkg()!=unicodePkg||space.Origin()!=space||!types.Identical(space.Type(),uspace.Type())||!irStdSignature(typedIRStockCallableSignature(space.Type()),false,[]types.Type{runeT},[]types.Type{types.Typ[types.Bool]}){return bad("different selected canonical IsSpace")}
 utf8,inv,err:=typedIRReadUTF8Profile(p.StockProfile);if err!=nil||inv==nil||inv.root!=root{return bad("different exact UTF8 decoder custody")}
 decode,_:=utf8Pkg.Scope().Lookup("DecodeRuneInString").(*types.Func);lastDecode,_:=utf8Pkg.Scope().Lookup("DecodeLastRuneInString").(*types.Func)
 runeSelf,_:=utf8Pkg.Scope().Lookup("RuneSelf").(*types.Const)
 if decode==nil||lastDecode==nil||runeSelf==nil||!constant.Compare(runeSelf.Val(),token.EQL,constant.MakeInt64(128))||!irStdSignature(typedIRStockCallableSignature(decode.Type()),false,[]types.Type{str},[]types.Type{runeT,num})||!types.Identical(decode.Type(),lastDecode.Type()){return bad("different selected UTF8 operation signatures")}
 // Independently check every ASCII bitmap row against exact whitespace.
 bitmap,_:=checked.Scope().Lookup("asciiSpace").(*types.Var)
 if bitmap==nil||len(si.InitOrder)!=1||len(si.InitOrder[0].Lhs)!=1||si.InitOrder[0].Lhs[0]!=bitmap{return bad("different checked ASCII space initializer")}
 lit,ok:=si.InitOrder[0].Rhs.(*ast.CompositeLit);if !ok||!types.Identical(bitmap.Type(),types.NewArray(types.Typ[types.Uint8],256)){return bad("different checked ASCII bitmap type")}
 ascii:=[256]bool{}
 for _,el:=range lit.Elts{kv,ok:=el.(*ast.KeyValueExpr);if !ok{return bad("different ASCII bitmap row")};k,ok:=typedIRTrimSpaceUnicodeConst(si,kv.Key);if !ok||k>=256||ascii[k]{return bad("different ASCII bitmap key")};v,ok:=typedIRTrimSpaceUnicodeConst(si,kv.Value);if !ok||v!=1{return bad("different ASCII bitmap value")};ascii[k]=true}
 for k,v:=range ascii{if v!=(k>=9&&k<=13||k==32){return bad("different exact ASCII membership")}}
 funcs:=map[string]*types.Func{}
 for _,name:=range []string{"TrimSpace","TrimFunc","TrimLeftFunc","TrimRightFunc","indexFunc","lastIndexFunc"}{fn,_:=checked.Scope().Lookup(name).(*types.Func);if fn==nil||fn.Pkg()!=checked||fn.Origin()!=fn{return bad("missing checked TrimSpace helper")};funcs[name]=fn}
 actualFn,_:=actual.Scope().Lookup("TrimSpace").(*types.Func)
 if !typedIRTrimSpaceSignature(actualFn)||!typedIRTrimSpaceSignature(funcs["TrimSpace"])||!types.Identical(actualFn.Type(),funcs["TrimSpace"].Type()){return bad("different canonical TrimSpace signature")}
 // Exact checked reference census in the pinned body closure. No
 // additional stock/global use (including retained user callbacks) is admitted.
 byName:=map[string]map[types.Object]int{
  "TrimSpace":{funcs["TrimFunc"]:1,funcs["TrimRightFunc"]:1,space:2,runeSelf:2,bitmap:2,types.Universe.Lookup("len"):1},
  "TrimFunc":{funcs["TrimLeftFunc"]:1,funcs["TrimRightFunc"]:1},
  "TrimLeftFunc":{funcs["indexFunc"]:1},
  "TrimRightFunc":{funcs["lastIndexFunc"]:1,decode:1},
  "indexFunc":{},
  "lastIndexFunc":{lastDecode:1,types.Universe.Lookup("len"):1},
 }
 found:=map[string]bool{}
 for _,file:=range files{for _,decl:=range file.Decls{
  d,ok:=decl.(*ast.FuncDecl);if !ok||funcs[d.Name.Name]==nil||si.Defs[d.Name]!=funcs[d.Name.Name]{continue}
  name:=d.Name.Name;if found[name]||d.Body==nil||d.Recv!=nil{return bad("different exact TrimSpace closure body")};found[name]=true
  want:=byName[name];seen:=map[types.Object]int{};valid:=true
  ast.Inspect(d.Body,func(n ast.Node)bool{
   if !valid{return false}
   switch x:=n.(type){
   case *ast.GoStmt,*ast.DeferStmt,*ast.FuncLit,*ast.SendStmt:valid=false
   case *ast.Ident:
    o:=si.Uses[x];if o==nil{return true};if _,ok:=o.(*types.PkgName);ok{return true}
    if want[o]>0{seen[o]++;return true}
    if o.Pkg()!=nil&&(o.Pkg()!=checked||o.Parent()==checked.Scope()){valid=false}
   };return valid
  })
  if !valid||!reflect.DeepEqual(want,seen){return bad("different checked TrimSpace closure contact "+name)}
 }}
 if len(found)!=len(funcs){return bad("different checked TrimSpace closure roster")}
 out=typedIRTrimSpaceReceipt{unicodeSelection:receipt,utf8:utf8,utf8Inventory:*inv,rows:want}
 return out,nil
}
func typedIRTrimSpaceSlot(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,src *Package,v *types.Var)IRSymbolID{
 if v==nil||v.Pkg()!=src.Type||v.Parent()==src.Type.Scope(){return 0}
 slot:=b.locals[f.Instance][v];if slot==0||int(slot)>=len(p.Symbols){return 0}
 sym:=p.Symbols[slot]
 if sym.ID!=slot||sym.Object!=v||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=f.Package||sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,v.Type()){return 0}
 for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{for _,id:=range group{if id==slot{return 0}}}
 n:=0;for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{for _,id:=range group{if id==slot{n++}}}
 if n!=1{return 0};return slot
}
func typedIRTrimSpaceUseCount(f *IRFunction,id IRValueID)int{
 n:=0
 for _,pl:=range f.Places[1:]{if pl.Base==id{n++};if pl.Index==id{n++}}
 for _,block:=range f.Blocks[1:]{
  for _,op:=range block.Instrs{
   for _,in:=range op.Inputs{if in==id{n++}}
   if op.Callee==id{n++}
   for _,sc:=range op.SelectCases{if sc.Channel==id{n++};if sc.Send==id{n++}}
  }
  for _,in:=range block.Term.Inputs{if in==id{n++}}
 }
 return n
}


// Direct ordinary checked string slot sampled once, and exact ordinary
// assignment/store to checked local/formal (or typed new local).
func(s *typedIRStringIndexProvider) checkedTrimSpaceArguments(site *typedIRCheckedExternalFunctionSite)error{
 if s==nil||site==nil{return fmt.Errorf("missing exact actual TrimSpace site")}
 p,b,f,i,src:=s.program,s.bindings,site.caller,site.instruction,site.source
 fail:=func()error{return irUnsupported(i.Span,"unproved checked direct strings.TrimSpace sampled scalar and result receipt")}
 if p==nil||b==nil||b.Graph==nil||f==nil||f.Decl==nil||f.Body==nil||f.Closure!=0||src==nil||src.Info==nil||
  site.origin!=s.trimSpace||!typedIRTrimSpaceSignature(site.origin)||verifyTypedIRFunction(p,f)!=nil||
  i.Op!=IRCall||len(i.Inputs)!=1||len(i.Results)!=1||site.expression==nil||len(site.expression.Args)!=1||site.expression.Ellipsis.IsValid()||
  site.block==0||int(site.block)>=len(f.Blocks)||site.index<1||site.index+1>=len(f.Blocks[site.block].Instrs){return fail()}
 str:=types.Typ[types.String]
 arg:=site.expression.Args[0];id,ok:=ast.Unparen(arg).(*ast.Ident);if !ok{return fail()}
 v,ok:=src.Info.Uses[id].(*types.Var);if !ok||!types.Identical(v.Type(),str){return fail()}
 inputSlot:=typedIRTrimSpaceSlot(p,b,f,src,v);if inputSlot==0{return fail()}
 sample,ok:=typedIRNoGrowthDirectLoad(p,f,i.Inputs[0],arg,v,inputSlot)
 if !ok||sample.block!=site.block||sample.index!=site.index-1||typedIRTrimSpaceUseCount(f,i.Inputs[0])!=1{return fail()}
 var assign *ast.AssignStmt;matches:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  if a,ok:=n.(*ast.AssignStmt);ok&&(a.Tok==token.ASSIGN||a.Tok==token.DEFINE)&&len(a.Lhs)==1&&len(a.Rhs)==1&&a.Rhs[0]==site.expression{assign=a;matches++}
  return true
 })
 if matches!=1||assign==nil{return fail()}
 lhs,ok:=assign.Lhs[0].(*ast.Ident);if !ok{return fail()}
 res,_:=src.Info.Uses[lhs].(*types.Var);if assign.Tok==token.DEFINE{res,_=src.Info.Defs[lhs].(*types.Var)}
 if res==nil||!types.Identical(res.Type(),str){return fail()}
 slot:=typedIRTrimSpaceSlot(p,b,f,src,res);if slot==0{return fail()}
 value:=i.Results[0]
 if value==0||int(value)>=len(f.Values)||!types.Identical(typedIRNoGrowthValueType(p,f,value),str)||f.Values[value].Span!=i.Span||typedIRTrimSpaceUseCount(f,value)!=1{return fail()}
 block:=f.Blocks[site.block];storeIndex:=site.index+1
 if assign.Tok==token.DEFINE{
  local:=false;for _,id:=range f.Locals{if id==slot{local=true}};if !local||storeIndex+1>=len(block.Instrs){return fail()}
  if !reflect.DeepEqual(block.Instrs[storeIndex],IRInstr{Op:IRDeclare,Symbol:slot,Type:p.Symbols[slot].Type,Span:p.SpanNode(assign)}){return fail()}
  storeIndex++
 }
 store:=block.Instrs[storeIndex];if len(store.Places)!=1{return fail()}
 pid:=store.Places[0]
 if !typedIRDefaultGlobalAppendPlace(p,f,pid,res,p.SpanNode(lhs),false)||f.Places[pid].Symbol!=slot||
  !reflect.DeepEqual(store,IRInstr{Op:IRStore,Span:p.SpanNode(assign),Places:[]IRPlaceID{pid},Inputs:[]IRValueID{value}}){return fail()}
 return nil
}

// Same validated White_Space membership and selected raw UTF8 decoder.
// Keep the exact byte endpoints of the first and last nonspace rune.
// Invalid UTF8 (RuneError) remains a nonspace byte span, not normalization.
const typedIRTrimSpaceBody = `let mut __rg_start: Option<usize> = None;
let mut __rg_end: usize = 0;
let mut __rg_last_nonspace = false;
for (__rg_offset, __rg_rune) in crate::go_string_range::StringRange::new(__rg_input.to_vec()) {
    let __rg_offset = __rg_offset as usize;
    if __rg_last_nonspace { __rg_end = __rg_offset; }
    let __rg_space = matches!(__rg_rune, 9..=13 | 32 | 133 | 160 | 5760 | 8192..=8202 | 8232..=8233 | 8239 | 8287 | 12288);
    __rg_last_nonspace = !__rg_space;
    if __rg_last_nonspace && __rg_start.is_none() { __rg_start = Some(__rg_offset); }
}
if __rg_last_nonspace { __rg_end = __rg_input.len(); }
if let Some(__rg_begin) = __rg_start { __rg_input[__rg_begin..__rg_end].to_vec() } else { Vec::<u8>::new() }`
func typedIRTrimSpaceInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if len(i.Inputs)!=1||len(i.Results)!=1{return "",true,irUnsupported(i.Span,"different checked TrimSpace argument or result count")}
 for _,v:=range []IRValueID{i.Inputs[0],i.Results[0]}{
  id,err:=e.valueType(v);if err!=nil{return "",true,err}
  carrier,err:=e.rustType(id);if err!=nil{return "",true,err}
  if carrier!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different checked TrimSpace byte carrier")}
 }
 expr:=fmt.Sprintf("{ let __rg_input = &(%s); %s }",e.value(i.Inputs[0]),typedIRTrimSpaceBody)
 return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
