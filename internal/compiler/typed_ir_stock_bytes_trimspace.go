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

// The distinct ordinary unary owner returns an existing descriptor subview,
// never an owned byte copy. This source receipt only checks the selected
// TrimSpace closure and its private ASCII/Unicode whitespace inputs.
func typedIRBytesTrimSpaceSignature(fn *types.Func)bool{
 if fn==nil||fn.Origin()!=fn||fn.Name()!="TrimSpace"||fn.Pkg()==nil||fn.Pkg().Path()!="bytes"||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return false}
 byts:=types.NewSlice(types.Typ[types.Byte])
 sig,ok:=fn.Type().(*types.Signature)
 return ok&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&irStdSignature(sig,false,[]types.Type{byts},[]types.Type{byts})
}
func authenticateTypedIRBytesTrimSpaceSource(p *IRProgram,actual *types.Package,source *typedIRBytesSourceProfile)(typedIRTrimSpaceReceipt,error){
 var out typedIRTrimSpaceReceipt
 bad:=func(s string)(typedIRTrimSpaceReceipt,error){return out,fmt.Errorf("stock bytes.TrimSpace source: %s",s)}
 if p==nil||p.StockProfile==nil||p.Compiler==nil||p.Compiler.ext==nil||p.GoSizes==nil||actual==nil||actual.Path()!="bytes"||!actual.Complete()||p.packageIDs[actual]!=0||source==nil||!typedIRMathPureOrdinaryCommand(p,p.StockProfile){return bad("different checked ordinary canonical owner")}
 root:=source.root
 // Neither the exported Unicode table nor the selected decoder can be
 // directly contacted by local source in this distinct projection.
 // Other separately verified stock owners receive no grant here.
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Type==nil{return bad("missing actual local source")}
  for _,dep:=range pkg.Source.Type.Imports(){if dep.Path()=="unicode"||dep.Path()=="unicode/utf8"||dep.Path()=="unsafe"{return bad("outside Unicode or unsafe package contact")}}
  for _,file:=range pkg.Source.Files{for _,g:=range file.Comments{for _,c:=range g.List{
   words:=strings.Fields(c.Text);if len(words)>0&&words[0]=="//go:linkname"{return bad("linker alias outside bytes TrimSpace projection")}
  }}}
 }
 fs0:=token.NewFileSet()
 pins:=map[string]string{
 "bytes.go":"2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c",
 "buffer.go":"4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119",
 "reader.go":"5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab",
 "iter.go":"628f8dc51af2c70325050c0125340ec01c6a7da84c53f2f5ae3ec040c7e5fc6f",
 }
 files,selectedBytes,err:=typedIRMathPureSelected(p.StockProfile,"bytes",pins,fs0);if err!=nil{return out,err}
 if selectedBytes.root!=root{return bad("different selected bytes SDK root")}
 wantImports:=[]string{"errors","internal/bytealg","io","iter","math/bits","unicode","unicode/utf8","unsafe"}
 meta:=p.StockProfile.packages["bytes"]
 if !typedIRStockInventorySameSet(meta.Imports,wantImports){return bad("different selected bytes direct import census")}
 for from,to:=range meta.ImportMap{if from!=to{return bad("remapped selected bytes dependency")}}
 exports:=map[string]*types.Package{"unsafe":types.Unsafe}
 imported:=func(path string)(*types.Package,error){
  if pkg:=exports[path];pkg!=nil{return pkg,nil}
  m,ok:=p.StockProfile.packages[path]
  if !ok||!m.Standard||!m.Goroot||m.ImportPath!=path||m.ForTest!=""||m.Export==""{return nil,fmt.Errorf("missing selected bytes dependency export: %s",path)}
  pkg,err:=p.Compiler.ext.Import(path)
  if err!=nil{return nil,err}
  if pkg==nil||pkg.Path()!=path||!pkg.Complete()||p.packageIDs[pkg]!=0{return nil,fmt.Errorf("different actual bytes dependency export: %s",path)}
  exports[path]=pkg;return pkg,nil
 }
 si:=typedIRMathPureInfo()
 conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(imported)}
 checked,err:=conf.Check("bytes",fs0,files,si);if err!=nil{return out,err}
 var deps []string;for _,dep:=range checked.Imports(){deps=append(deps,dep.Path())}
 if !typedIRStockInventorySameSet(deps,wantImports){return bad("different checked selected bytes dependencies")}
 unicodePkg,utf8Pkg:=exports["unicode"],exports["unicode/utf8"]
 if unicodePkg==nil||utf8Pkg==nil||unicodePkg.Path()!="unicode"||utf8Pkg.Path()!="unicode/utf8"||!unicodePkg.Complete()||len(unicodePkg.Imports())!=0{return bad("different selected canonical Unicode or UTF8 owner")}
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
 byts,runeT,num:=types.NewSlice(types.Typ[types.Byte]),types.Typ[types.Int32],types.Typ[types.Int]
 space,_:=unicodePkg.Scope().Lookup("IsSpace").(*types.Func);uspace,_:=u.Scope().Lookup("IsSpace").(*types.Func)
 if space==nil||uspace==nil||space.Pkg()!=unicodePkg||space.Origin()!=space||!types.Identical(space.Type(),uspace.Type())||!irStdSignature(typedIRStockCallableSignature(space.Type()),false,[]types.Type{runeT},[]types.Type{types.Typ[types.Bool]}){return bad("different selected canonical IsSpace")}
 utf8,inv,err:=typedIRReadUTF8Profile(p.StockProfile);if err!=nil||inv==nil||inv.root!=root{return bad("different exact UTF8 decoder custody")}
 decode,_:=utf8Pkg.Scope().Lookup("DecodeRune").(*types.Func);lastDecode,_:=utf8Pkg.Scope().Lookup("DecodeLastRune").(*types.Func)
 runeSelf,_:=utf8Pkg.Scope().Lookup("RuneSelf").(*types.Const)
 if decode==nil||lastDecode==nil||runeSelf==nil||!constant.Compare(runeSelf.Val(),token.EQL,constant.MakeInt64(128))||!irStdSignature(typedIRStockCallableSignature(decode.Type()),false,[]types.Type{byts},[]types.Type{runeT,num})||!types.Identical(decode.Type(),lastDecode.Type()){return bad("different selected UTF8 operation signatures")}
 // The selected byte package's other initializers receive no new
 // authority. Authenticate the one private ASCII bitmap read here.
 bitmap,_:=checked.Scope().Lookup("asciiSpace").(*types.Var)
 var bitmapInit ast.Expr; count:=0
 if bitmap==nil||bitmap.Exported()||bitmap.Parent()!=checked.Scope(){return bad("different checked ASCII space variable")}
 for _,r:=range si.InitOrder{if r!=nil&&len(r.Lhs)==1&&r.Lhs[0]==bitmap{bitmapInit=r.Rhs;count++}}
 if count!=1{return bad("different checked ASCII space initializer")}
 lit,ok:=bitmapInit.(*ast.CompositeLit);if !ok||!types.Identical(bitmap.Type(),types.NewArray(types.Typ[types.Uint8],256)){return bad("different checked ASCII bitmap type")}
 ascii:=[256]bool{}
 for _,el:=range lit.Elts{kv,ok:=el.(*ast.KeyValueExpr);if !ok{return bad("different ASCII bitmap row")};k,ok:=typedIRTrimSpaceUnicodeConst(si,kv.Key);if !ok||k>=256||ascii[k]{return bad("different ASCII bitmap key")};v,ok:=typedIRTrimSpaceUnicodeConst(si,kv.Value);if !ok||v!=1{return bad("different ASCII bitmap value")};ascii[k]=true}
 for k,v:=range ascii{if v!=(k>=9&&k<=13||k==32){return bad("different exact ASCII membership")}}
 funcs:=map[string]*types.Func{}
 for _,name:=range []string{"TrimSpace","TrimFunc","TrimLeftFunc","TrimRightFunc","indexFunc","lastIndexFunc"}{fn,_:=checked.Scope().Lookup(name).(*types.Func);if fn==nil||fn.Pkg()!=checked||fn.Origin()!=fn{return bad("missing checked TrimSpace helper")};funcs[name]=fn}
 actualFn,_:=actual.Scope().Lookup("TrimSpace").(*types.Func)
 if !typedIRBytesTrimSpaceSignature(actualFn)||!typedIRBytesTrimSpaceSignature(funcs["TrimSpace"])||!types.Identical(actualFn.Type(),funcs["TrimSpace"].Type()){return bad("different canonical TrimSpace signature")}
 // Exact checked reference census in the pinned body closure. No
 // additional stock/global use (including retained user callbacks) is admitted.
 byName:=map[string]map[types.Object]int{
  "TrimSpace":{funcs["TrimFunc"]:2,space:2,runeSelf:2,bitmap:2,types.Universe.Lookup("len"):1},
  "TrimFunc":{funcs["TrimLeftFunc"]:1,funcs["TrimRightFunc"]:1},
  "TrimLeftFunc":{funcs["indexFunc"]:1},
  "TrimRightFunc":{funcs["lastIndexFunc"]:1,decode:1,runeSelf:1},
  "indexFunc":{decode:1,types.Universe.Lookup("len"):1},
  "lastIndexFunc":{lastDecode:1,runeSelf:1,types.Universe.Lookup("len"):1},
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

// Rejoin a small, independently checked ordinary source expression tree to
// the existing typed-IR loads, field/index places and integer bounds.
// Neither new storage lowering nor arbitrary alias/operand authority.
type typedIRBytesTrimSpaceViewProof struct{
 p *IRProgram
 b *typedIRInstanceBindings
 f *IRFunction
 src *Package
 frame *typedIRFormatFloatFrame
 block IRBlockID
 last,budget int
}
func(c *typedIRBytesTrimSpaceViewProof) typeIs(id IRTypeID,want types.Type)bool{
 return want!=nil&&id!=0&&int(id)<len(c.p.Types)&&c.p.Types[id].ID==id&&c.p.Types[id].Go!=nil&&types.Identical(c.p.Types[id].Go,want)
}
func(c *typedIRBytesTrimSpaceViewProof) slot(v *types.Var)IRSymbolID{
 if v==nil||v.Pkg()!=c.src.Type||v.Parent()==c.src.Type.Scope(){return 0}
 id:=c.b.locals[c.f.Instance][v];if id==0||int(id)>=len(c.p.Symbols){return 0}
 s:=c.p.Symbols[id]
 if s.ID!=id||s.Object!=v||s.Kind!=IRSymbolVar||s.Package!=c.f.Package||s.External||s.Global||!c.typeIs(s.Type,v.Type()){return 0}
 n:=0;if c.f.Receiver==id{n++}
 for _,group:=range [][]IRSymbolID{c.f.Params,c.f.Locals}{for _,slot:=range group{if slot==id{n++}}}
 // Some ordinary receiver layouts also retain the receiver in Params.
 if c.f.Receiver==id&&n==2{n=1}
 for _,group:=range [][]IRSymbolID{c.f.Captures,c.f.CapturedCells,c.f.Results}{for _,slot:=range group{if slot==id{return 0}}}
 if n!=1{return 0};return id
}
func(c *typedIRBytesTrimSpaceViewProof) value(v IRValueID,expr ast.Expr,want types.Type,at typedIRFormatFloatPoint,depth int)bool{
 if depth>16||c.budget<=0||expr==nil||want==nil||v==0||int(v)>=len(c.f.Values)||!c.typeIs(c.f.Values[v].Type,want){return false};c.budget--
 expr=ast.Unparen(expr);srcType:=c.src.Info.TypeOf(expr);if srcType==nil||(!types.Identical(srcType,want)&&!types.Identical(types.Default(srcType),want)){return false}
 op,point,ok:=c.frame.producer(c.f,v,at);if !ok||point.block!=c.block||point.row<=c.last||point.row>=at.row||op.Span!=c.p.SpanNode(expr)||op.Type!=c.f.Values[v].Type||len(op.Results)!=1||op.Results[0]!=v||typedIRTrimSpaceUseCount(c.f,v)!=1{return false}
 clean:=IRInstr{Op:op.Op,Type:op.Type,Span:op.Span,Results:[]IRValueID{v}}
 if cv:=c.src.Info.Types[expr].Value;cv!=nil{
  if op.Op!=IRConst||op.Constant==nil||cv.Kind()!=constant.Int||op.Constant.Kind()!=constant.Int||!constant.Compare(cv,token.EQL,op.Constant){return false}
  clean.Constant=op.Constant
 }else{
  switch x:=expr.(type){
  case *ast.Ident,*ast.SelectorExpr,*ast.IndexExpr:
   if op.Op!=IRLoad||len(op.Places)!=1||!c.place(op.Places[0],expr,point,depth+1){return false}
   clean.Places=op.Places
  case *ast.BinaryExpr:
   if op.Op!=IRBinary||x.Op!=token.ADD||op.Token!=x.Op||len(op.Inputs)!=2||!types.Identical(want,types.Typ[types.Int])||!c.value(op.Inputs[0],x.X,want,point,depth+1)||!c.value(op.Inputs[1],x.Y,want,point,depth+1){return false}
   clean.Inputs=op.Inputs;clean.Token=op.Token
  case *ast.CallExpr:
   id,ok:=ast.Unparen(x.Fun).(*ast.Ident)
   if !ok||c.src.Info.Uses[id]!=types.Universe.Lookup("len")||x.Ellipsis.IsValid()||len(x.Args)!=1||op.Op!=IRLen||!typedIRNoGrowthIRBuiltin(c.p,op,"len")||len(op.Inputs)!=1||!types.Identical(want,types.Typ[types.Int]){return false}
   byts:=types.NewSlice(types.Typ[types.Byte]);aid,ok:=ast.Unparen(x.Args[0]).(*ast.Ident);if !ok||!c.value(op.Inputs[0],aid,byts,point,depth+1){return false}
   clean.Inputs=op.Inputs;clean.Symbol=op.Symbol
  default:return false
  }
 }
 if point.row<=c.last||!reflect.DeepEqual(clean,op){return false}
 c.last=point.row;return true
}
func(c *typedIRBytesTrimSpaceViewProof) place(id IRPlaceID,expr ast.Expr,at typedIRFormatFloatPoint,depth int)bool{
 if depth>16||c.budget<=0||expr==nil||id==0||int(id)>=len(c.f.Places){return false};c.budget--
 expr=ast.Unparen(expr);p:=c.f.Places[id];want:=c.src.Info.TypeOf(expr)
 if p.ID!=id||p.Span!=c.p.SpanNode(expr)||!c.typeIs(p.Type,want){return false}
 switch x:=expr.(type){
 case *ast.Ident:
  v,ok:=c.src.Info.Uses[x].(*types.Var);if !ok{return false}
  slot:=c.slot(v);if slot==0{return false}
  return p.Kind==IRPlaceSymbol&&p.Symbol==slot&&p.Parent==0&&p.Base==0&&p.Index==0&&len(p.Field)==0
 case *ast.SelectorExpr:
  selection:=c.src.Info.Selections[x]
  if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||!types.Identical(selection.Type(),want)||c.src.Info.Uses[x.Sel]!=selection.Obj()||p.Kind!=IRPlaceField||p.Symbol!=0||p.Base!=0||p.Index!=0||p.Parent==0||int(p.Parent)>=len(c.f.Places)||len(p.Field)!=1||p.Field[0]!=selection.Index()[0]{return false}
  baseType:=c.src.Info.TypeOf(x.X);if baseType==nil||!types.Identical(baseType,selection.Recv()){return false}
  recordType:=types.Unalias(baseType)
  if selection.Indirect(){
   ptr,ok:=recordType.(*types.Pointer);if !ok{return false};recordType=ptr.Elem()
   d:=c.f.Places[p.Parent]
   if d.ID!=p.Parent||d.Kind!=IRPlaceDeref||d.Parent!=0||d.Symbol!=0||d.Index!=0||len(d.Field)!=0||d.Span!=c.p.SpanNode(x)||!c.typeIs(d.Type,ptr.Elem())||!c.value(d.Base,x.X,baseType,at,depth+1){return false}
  }else if !c.place(p.Parent,x.X,at,depth+1){return false}
  record,ok:=types.Unalias(recordType).Underlying().(*types.Struct);if !ok||p.Field[0]<0||p.Field[0]>=record.NumFields(){return false}
  field:=record.Field(p.Field[0]);obj,ok:=selection.Obj().(*types.Var)
  return ok&&obj.IsField()&&!field.Embedded()&&field.Name()!="_"&&(field==obj||field.Origin()==obj.Origin())&&types.Identical(field.Type(),want)
 case *ast.IndexExpr:
  bt:=c.src.Info.TypeOf(x.X);if bt==nil{return false}
  slice,ok:=types.Unalias(bt).Underlying().(*types.Slice);if !ok||!types.Identical(slice.Elem(),want)||p.Kind!=IRPlaceIndex||p.Symbol!=0||p.Parent!=0||len(p.Field)!=0||p.Base==0||p.Index==0||p.Base==p.Index{return false}
  return c.value(p.Base,x.X,bt,at,depth+1)&&c.value(p.Index,x.Index,types.Typ[types.Int],at,depth+1)
 }
 return false
}

type typedIRBytesTrimSpaceProvider struct{
 p *IRProgram
 b *typedIRInstanceBindings
 stock *types.Package
 origin *types.Func
 source *typedIRBytesSourceProfile
 receipt typedIRTrimSpaceReceipt
 sites map[*IRFunction]map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite
}
func(q *typedIRBytesTrimSpaceProvider) checked(f *IRFunction,block IRBlockID,row int)(*typedIRCheckedExternalFunctionSite,error){
 site,err:=typedIRCheckedDirectDependencyFunctionCall(q.b,f,block,row,q.origin)
 if err!=nil{return nil,err}
 p:=q.p;src:=site.source;i:=site.instruction;fail:=func()(*typedIRCheckedExternalFunctionSite,error){return nil,irUnsupported(i.Span,"unproved exact checked bytes.TrimSpace subview and result receipt")}
 if !typedIRBytesTrimSpaceSignature(site.origin)||site.origin.Pkg()!=q.stock||f.Decl==nil||f.Body==nil||f.Closure!=0||f.InitOwner||src==nil||src.Info==nil||len(i.Inputs)!=1||len(i.Results)!=1||site.expression==nil||len(site.expression.Args)!=1||row<1||verifyTypedIRFunction(p,f)!=nil{return fail()}
 byts:=types.NewSlice(types.Typ[types.Byte]);viewExpr,ok:=ast.Unparen(site.expression.Args[0]).(*ast.SliceExpr)
 if !ok||viewExpr.Slice3||viewExpr.Max!=nil||!types.Identical(src.Info.TypeOf(viewExpr),byts)||!types.Identical(src.Info.TypeOf(viewExpr.X),byts){return fail()}
 frame:=typedIRStockScalarProducerFrame(p,f,nil);if frame==nil{return fail()}
 at:=typedIRFormatFloatPoint{block:block,row:row};view,point,ok:=frame.producer(f,i.Inputs[0],at)
 if !ok||view.Op!=IRSliceView||point.block!=block||point.row!=row-1||view.Span!=p.SpanNode(viewExpr)||len(view.Results)!=1||view.Results[0]!=i.Inputs[0]||len(view.Inputs)<1||!types.Identical(typedIRNoGrowthValueType(p,f,i.Inputs[0]),byts)||typedIRTrimSpaceUseCount(f,i.Inputs[0])!=1{return fail()}
 mask:=uint8(0);exprs:=[]ast.Expr{viewExpr.X};if viewExpr.Low!=nil{mask|=1;exprs=append(exprs,viewExpr.Low)};if viewExpr.High!=nil{mask|=2;exprs=append(exprs,viewExpr.High)}
 if len(view.Inputs)!=len(exprs)||!reflect.DeepEqual(view,IRInstr{Op:IRSliceView,Type:view.Type,Span:view.Span,Inputs:view.Inputs,Results:view.Results,BoundMask:mask}){return fail()}
 c:=typedIRBytesTrimSpaceViewProof{p:p,b:q.b,f:f,src:src,frame:frame,block:block,last:-1,budget:128}
 for j,x:=range exprs{want:=types.Type(byts);if j!=0{want=types.Typ[types.Int]};if !c.value(view.Inputs[j],x,want,point,0){return fail()}}
 // The only admitted result is a direct ordinary assignment to one
 // checked local/formal slice slot. Mutating the referenced backing
 // later uses the preexisting typed slice storage semantics.
 var assign *ast.AssignStmt;matches:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  if a,ok:=n.(*ast.AssignStmt);ok&&(a.Tok==token.ASSIGN||a.Tok==token.DEFINE)&&len(a.Lhs)==1&&len(a.Rhs)==1&&a.Rhs[0]==site.expression{assign=a;matches++}
  return true
 })
 if matches!=1||assign==nil{return fail()}
 lhs,ok:=assign.Lhs[0].(*ast.Ident);if !ok{return fail()}
 res,_:=src.Info.ObjectOf(lhs).(*types.Var);if res==nil||!types.Identical(res.Type(),byts){return fail()}
 slot:=c.slot(res);if slot==0||f.Receiver==slot{return fail()}
 v:=i.Results[0];if v==0||int(v)>=len(f.Values)||!types.Identical(typedIRNoGrowthValueType(p,f,v),byts)||f.Values[v].Span!=i.Span||typedIRTrimSpaceUseCount(f,v)!=1{return fail()}
 bb:=f.Blocks[block];idx:=row+1;if idx>=len(bb.Instrs){return fail()}
 if assign.Tok==token.DEFINE{
  local:=false;for _,id:=range f.Locals{if id==slot{local=true}}
  if !local||idx+1>=len(bb.Instrs)||!reflect.DeepEqual(bb.Instrs[idx],IRInstr{Op:IRDeclare,Symbol:slot,Type:p.Symbols[slot].Type,Span:p.SpanNode(assign)}){return fail()};idx++
 }
 store:=bb.Instrs[idx];if len(store.Places)!=1{return fail()}
 pid:=store.Places[0]
 if !typedIRDefaultGlobalAppendPlace(p,f,pid,res,p.SpanNode(lhs),false)||f.Places[pid].Symbol!=slot||!reflect.DeepEqual(store,IRInstr{Op:IRStore,Span:p.SpanNode(assign),Places:[]IRPlaceID{pid},Inputs:[]IRValueID{v}}){return fail()}
 return site,nil
}

// Preserve an already supported old owner only when every extra canonical
// TrimSpace spelling belongs to a private, non-method, nongeneric declaration
// in the complete unrooted direct-call closure. No member can have an actual
// graph/physical body or reference, and every incoming lexical reference must
// be an exact direct call from another such member, outside closures. External,
// retained, exported, method, generic or ambiguous references cannot enter
// this set. The old owner still proves every actual operation in its existing
// transaction; no active or pending unary ownership is granted here.
func typedIRBytesTrimSpaceInactiveUnrooted(q *typedIRBytesProvider,b *typedIRInstanceBindings,fn *types.Func,expected map[*ast.Ident]bool)bool{
 if q==nil||q.program==nil||q.stock==nil||fn==nil||fn.Pkg()!=q.stock||len(expected)==0||b==nil||b.Program!=q.program||b.Graph==nil{return false}
 p,g:=q.program,b.Graph
 if !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||g.expanded!=len(g.instances){return false}
 physical:=map[*types.Func]bool{}
 oldOwners:=map[*types.Package]bool{}
 // Search authentication normally occurs lazily in the existing full
 // provider loop. A private value copy can establish that old owner
 // for nomination only, without publishing a receipt or modifying q.
 searchProbe:=*q
 // The actual complete physical inventory includes references as well
 // as entered bodies. The graph inventory is joined separately below.
 markPhysical:=func(obj types.Object)bool{
  if f,ok:=obj.(*types.Func);ok&&f!=nil{physical[f.Origin()]=true;if f==fn{return false}}
  return true
 }
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Info==nil||pkg.Source.Type==nil{return false}
 }
 for _,f:=range p.Functions{
  if f==nil{return false}
  if !markPhysical(q.symbol(f.Symbol)){return false}
  for _,place:=range f.Places[1:]{if !markPhysical(q.symbol(place.Symbol)){return false}}
  source:=p.SourcePackage(f.Package);if source==nil||source.Type==nil{return false}
  for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
   obj:=q.symbol(i.Symbol);if !markPhysical(obj){return false}
   if obj==nil||obj.Pkg()!=q.stock{continue}
   // The exact old Buffer plan was already prepared before unary
   // nomination. Recognize only the existing checked physical method
   // receipt, including its sampled receiver and complete revalidation.
   if q.buffer.method(obj){
    if _,e:=q.buffer.checkedMethod(f,i);e==nil{oldOwners[source.Type]=true}
    continue
   }
   if i.Op!=IRCall{continue}
   // This is only an existing old-operation census, not a new owner.
   // The normal provider below still authenticates every actual use.
   if typedIRBytesSearchName(obj.Name()){
    if searchProbe.searchSource==nil{
     receipt,e:=authenticateTypedIRBytesSearchSource(p.StockProfile,q.profile)
     if e!=nil{return false};searchProbe.searchSource=receipt
    }
    if op,e:=searchProbe.checkCall(f,i);e==nil&&typedIRBytesSearchName(op.name){oldOwners[source.Type]=true}
   }else if op,e:=q.checkCall(f,i);e==nil&&!typedIRBytesSearchName(op.name){oldOwners[source.Type]=true}
  }}
 }
 if len(oldOwners)==0{return false}
 for _,instance:=range g.instances{
  if instance==nil{return false};if instance.Origin==nil{if instance.InitOwner{continue};return false}
  if instance.Origin==fn{return false};physical[instance.Origin.Origin()]=true
 }
 // Initially nominate only exact private source declarations in a
 // package with an authenticated old operation and no actual graph or
 // physical contact. Other declarations are never traversed for demand.
 candidates:=map[*types.Func]bool{}
 for owner,decl:=range g.decls{
  if owner==nil||owner.Origin()!=owner||owner.Exported()||owner.Name()=="init"||owner.Name()=="main"||physical[owner]||len(g.byOrigin[owner])!=0||decl.p==nil||decl.p.Type!=owner.Pkg()||!oldOwners[decl.p.Type]||g.packages[owner.Pkg()]!=decl.p||decl.p.Info==nil||decl.decl==nil||decl.decl.Recv!=nil||decl.decl.Body==nil||decl.p.Info.Defs[decl.decl.Name]!=owner{continue}
  sig,ok:=owner.Type().(*types.Signature);if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{continue}
  candidates[owner]=true
 }
 // Every incoming checked lexical reference must rejoin an exact direct
 // call in another candidate's declaration body. Exact direct lexical
 // calls in go/defer statements are also edges only in this wholly
 // unentered set; no executed go/defer operation is admitted. Closures,
 // indirect or retained function values have no direct-edge receipt.
 type directEdge struct{from,to *types.Func}
 direct:=map[*ast.Ident]directEdge{}
 successors:=map[*types.Func][]*types.Func{}
 ambiguous:=false
 for owner:=range candidates{
  decl:=g.decls[owner]
  ast.Inspect(decl.decl.Body,func(n ast.Node)bool{
   if _,ok:=n.(*ast.FuncLit);ok{return false}
   call,ok:=n.(*ast.CallExpr);if !ok{return true}
   id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{return true}
   f,ok:=decl.p.Info.Uses[id].(*types.Func)
   if !ok||f==nil||f.Origin()!=f||!candidates[f]||f.Pkg()!=decl.p.Type||decl.p.Info.TypeOf(call.Fun)==nil||!types.Identical(decl.p.Info.TypeOf(call.Fun),f.Type()){return true}
   if _,exists:=direct[id];exists{ambiguous=true;return false}
   direct[id]=directEdge{owner,f};successors[owner]=append(successors[owner],f)
   return true
  })
 }
 if ambiguous{return false}
 // Remove every candidate with an incoming reference outside this
 // complete direct-edge inventory, then propagate invalidity along its
 // possible outgoing calls. Worklist visits each removed node once;
 // no recursive reachability guess or whole-body demand is performed.
 excluded:=map[*types.Func]bool{};var work []*types.Func
 exclude:=func(f *types.Func){if candidates[f]&&!excluded[f]{excluded[f]=true;work=append(work,f)}}
 joined:=map[*ast.Ident]bool{}
 for _,pkg:=range p.Packages[1:]{
  for id,obj:=range pkg.Source.Info.Uses{
   f,ok:=obj.(*types.Func);if !ok||f==nil||!candidates[f.Origin()]{continue}
   edge,ok:=direct[id]
   if !ok||edge.to!=f||!candidates[edge.from]||edge.from.Pkg()!=pkg.Source.Type||joined[id]{exclude(f.Origin());continue}
   joined[id]=true
  }
 }
 if len(joined)!=len(direct){return false}
 for head:=0;head<len(work);head++{for _,f:=range successors[work[head]]{exclude(f)}}
 covered:=map[*ast.Ident]bool{}
 for owner:=range candidates{
  if excluded[owner]{continue}
  decl:=g.decls[owner]
  ast.Inspect(decl.decl.Body,func(n ast.Node)bool{
   if _,ok:=n.(*ast.FuncLit);ok{return false}
   call,ok:=n.(*ast.CallExpr);if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return true}
   sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||decl.p.Info.Uses[sel.Sel]!=fn{return true}
   id,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return true};imp,ok:=decl.p.Info.Uses[id].(*types.PkgName)
   if !ok||imp.Imported()!=q.stock||decl.p.Info.Selections[sel]!=nil{return true}
   if _,exists:=expected[sel.Sel];exists{covered[sel.Sel]=true};return true
  })
 }
 if len(covered)!=len(expected){return false}
 for id:=range expected{if !covered[id]{return false}}
 return true
}

// The new unary source-selected owner remains separate from binary
// comparison/search and local Buffer. Do not nominate on import alone.
func prepareTypedIRBytesTrimSpace(q *typedIRBytesProvider,b *typedIRInstanceBindings)(*typedIRBytesTrimSpaceProvider,error){
 if q==nil||q.program==nil||q.stock==nil{return nil,nil}
 p:=q.program
 fn,_:=q.stock.Scope().Lookup("TrimSpace").(*types.Func)
 if fn==nil{return nil,nil}
 expected:=map[*ast.Ident]bool{}
 for _,file:=range p.Files{
  src:=p.SourcePackage(file.Package)
  if src==nil||src.Info==nil||file.AST==nil{continue}
  ast.Inspect(file.AST,func(n ast.Node)bool{
   id,ok:=n.(*ast.Ident);if ok&&src.Info.Uses[id]==fn{expected[id]=false};return true
  })
 }
 if len(expected)==0{return nil,nil}
 if !typedIRBytesTrimSpaceSignature(fn){return nil,fmt.Errorf("different canonical bytes.TrimSpace declaration")}
 if typedIRBytesTrimSpaceInactiveUnrooted(q,b,fn,expected){return nil,nil}
 if b==nil||b.Program!=p||b.Graph==nil{return nil,fmt.Errorf("missing checked ordinary bytes.TrimSpace bindings")}
 receipt,err:=authenticateTypedIRBytesTrimSpaceSource(p,q.stock,q.profile);if err!=nil{return nil,err}
 r:=&typedIRBytesTrimSpaceProvider{p:p,b:b,stock:q.stock,origin:fn,source:q.profile,receipt:receipt,sites:map[*IRFunction]map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite{}}
 for _,f:=range p.Functions{if f==nil{continue};for _,bb:=range f.Blocks[1:]{for row,i:=range bb.Instrs{
  obj:=q.symbol(i.Symbol)
  if obj==nil||obj.Pkg()!=q.stock{continue}
  if obj!=fn{return nil,irUnsupported(i.Span,"unproved mixed bytes.TrimSpace and existing binary or Buffer operations")}
  site,err:=r.checked(f,bb.ID,row);if err!=nil{return nil,err}
  sel,ok:=ast.Unparen(site.expression.Fun).(*ast.SelectorExpr);if !ok{return nil,irUnsupported(i.Span,"unproved unqualified bytes.TrimSpace")}
  pkg,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return nil,irUnsupported(i.Span,"unproved bytes.TrimSpace package qualifier")}
  imp,ok:=site.source.Info.Uses[pkg].(*types.PkgName)
  seen,exists:=expected[sel.Sel]
  if !ok||imp.Imported()!=q.stock||site.source.Info.Uses[sel.Sel]!=fn||!exists||seen{return nil,irUnsupported(i.Span,"different actual checked bytes.TrimSpace source contact")}
  expected[sel.Sel]=true
  if r.sites[f]==nil{r.sites[f]=map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite{}}
  r.sites[f][typedIRFormatFloatPoint{block:bb.ID,row:row}]=site
 }}}
 for _,seen:=range expected{if !seen{return nil,fmt.Errorf("unemitted or retained bytes.TrimSpace contact outside unary ownership")}}
 if len(r.sites)==0{return nil,fmt.Errorf("missing actual direct bytes.TrimSpace sites")}
 return r,nil
}
func(r *typedIRBytesTrimSpaceProvider) revalidate(q *typedIRBytesProvider)error{
 if r==nil||q==nil{return fmt.Errorf("missing prepared bytes.TrimSpace proof")}
 fresh,err:=prepareTypedIRBytesTrimSpace(q,r.b);if err!=nil{return err}
 if fresh==nil||fresh.p!=r.p||fresh.b!=r.b||fresh.stock!=r.stock||fresh.origin!=r.origin||fresh.source!=r.source||!reflect.DeepEqual(fresh.receipt,r.receipt)||len(fresh.sites)!=len(r.sites){return fmt.Errorf("different final bytes.TrimSpace source proof")}
 for f,sites:=range r.sites{now:=fresh.sites[f];if len(now)!=len(sites){return fmt.Errorf("different final bytes.TrimSpace physical census")};for k,site:=range sites{if n:=now[k];n==nil||!site.same(n){return fmt.Errorf("different final bytes.TrimSpace call site")}}}
 return nil
}
func(r *typedIRBytesTrimSpaceProvider) checkCall(f *IRFunction,i IRInstr)error{
 var prior *typedIRCheckedExternalFunctionSite
 for _,site:=range r.sites[f]{if reflect.DeepEqual(site.instruction,i){if prior!=nil{return irUnsupported(i.Span,"duplicate prepared bytes.TrimSpace site")};prior=site}}
 if prior==nil{return irUnsupported(i.Span,"missing prepared bytes.TrimSpace site")}
 now,err:=r.checked(f,prior.block,prior.index);if err!=nil{return err}
 if !prior.same(now){return irUnsupported(i.Span,"different final bytes.TrimSpace site")}
 return nil
}
func(r *typedIRBytesTrimSpaceProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if r==nil||r.p!=e.p||e.fn==nil{return "",true,irUnsupported(i.Span,"missing exact prepared bytes.TrimSpace proof")}
 if err:=r.checkCall(e.fn,i);err!=nil{return "",true,err}
 for _,v:=range []IRValueID{i.Inputs[0],i.Results[0]}{
  ty,err:=e.valueType(v);if err!=nil{return "",true,err};rust,err:=e.rustType(ty);if err!=nil{return "",true,err}
  if rust!="crate::go_memory::Slice<u8>"{return "",true,irUnsupported(i.Span,"different exact bytes.TrimSpace descriptor carrier")}
 }
 // Reuse the exact selected raw UTF8/White_Space classification body.
 // Its temporary scan snapshot is never returned. The sampled descriptor
 // keeps its actual backing identity and suffix capacity. For all-space
 // or empty input, the selected Go bytes operation returns nil.
 end:="if __rg_last_nonspace { __rg_end = __rg_input.len(); }"
 final:="if let Some(__rg_begin) = __rg_start { __rg_input[__rg_begin..__rg_end].to_vec() } else { Vec::<u8>::new() }"
 if strings.Count(typedIRTrimSpaceBody,end)!=1||strings.Count(typedIRTrimSpaceBody,final)!=1{return "",true,fmt.Errorf("different selected shared raw whitespace classifier")}
 body:=strings.Replace(typedIRTrimSpaceBody,end,"if __rg_last_nonspace { __rg_end = __rg_input.len() as usize; }",1)
 body=strings.Replace(body,final,"if let Some(__rg_begin) = __rg_start { __rg_input.view(Some(__rg_begin as i64), Some(__rg_end as i64), None) } else { crate::go_memory::Slice::<u8>::default() }",1)
 expr:=fmt.Sprintf("{ let __rg_input = &(%s); %s }",e.value(i.Inputs[0]),body)
 return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
