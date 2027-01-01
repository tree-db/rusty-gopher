package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Independent nominal membership and same-nominal direct transfer.
// This witness alone grants no ordinary/recovery admission, method dispatch, or renderer.
type typedIRRecoverNonemptyIdentityReceipt struct {
 carrier *types.Named
 interfaceID IRTypeID
 owner,target,leaf *IRFunction
 cell,formal IRSymbolID
 dynamic,result IRTypeID
 box,transfer,assertion typedIRRecoverSite
}

func typedIRRecoverNonemptyRequired(p *IRProgram,q *typedIRInterfacePlanner,pkg *Package,n *types.Named)(IRTypeID,map[typedIRMethodID]bool,bool){
 fail:=func()(IRTypeID,map[typedIRMethodID]bool,bool){return 0,nil,false}
 if p==nil||q==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||n==nil||n.Obj()==nil||
    n.Obj().Pkg()!=pkg.Type||n.Obj().Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(n.Obj().Name())!=n.Obj()||
    n.Obj().IsAlias()||n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0{return fail()}
 iface,ok:=n.Underlying().(*types.Interface)
 if !ok||!iface.IsMethodSet()||iface.NumEmbeddeds()!=0||iface.NumMethods()==0||iface.NumMethods()>16||
    iface.NumExplicitMethods()!=iface.NumMethods(){return fail()}
 equal:=typedIRRecoverTransparentSame
 var row IRType
 matches:=0
 for _,r:=range p.Types[1:]{if equal(r.Go,n){row=r;matches++}}
 if matches!=1||row.ID==0||int(row.ID)>=len(p.Types)||p.Types[row.ID].ID!=row.ID||
    row.Kind!=IRTypeNamed||row.Underlying==0||int(row.Underlying)>=len(p.Types){return fail()}
 u:=p.Types[row.Underlying]
 if u.ID!=row.Underlying||u.Kind!=IRTypeInterface||!equal(u.Go,iface){return fail()}
 var decl *ast.InterfaceType
 declarations:=0
 for _,f:=range pkg.Files{for _,x:=range f.Decls{
  gd,ok:=x.(*ast.GenDecl);if !ok{continue}
  for _,sp:=range gd.Specs{
   ts,ok:=sp.(*ast.TypeSpec);if !ok||pkg.Info.Defs[ts.Name]!=n.Obj(){continue}
   if ts.Name.Name!=n.Obj().Name()||ts.Name.Pos()!=n.Obj().Pos()||ts.Assign.IsValid()||ts.TypeParams!=nil{return fail()}
   raw,ok:=ast.Unparen(ts.Type).(*ast.InterfaceType);tv,has:=pkg.Info.Types[ast.Unparen(ts.Type)]
   if !ok||!has||!tv.IsType()||!equal(tv.Type,iface){return fail()}
   declarations++;decl=raw
  }
 }}
 if declarations!=1||decl==nil||decl.Methods==nil||len(decl.Methods.List)!=iface.NumMethods(){return fail()}
 required:=map[typedIRMethodID]bool{}
 seen:=map[*types.Func]bool{}
 for _,field:=range decl.Methods.List{
  if len(field.Names)!=1{return fail()}
  id:=field.Names[0];fn,ok:=pkg.Info.Defs[id].(*types.Func)
  if !ok||fn==nil||seen[fn]||fn.Name()!=id.Name||fn.Pos()!=id.Pos()||fn.Pkg()!=pkg.Type{return fail()}
  tv,has:=pkg.Info.Types[ast.Unparen(field.Type)]
  sig,ok:=fn.Type().(*types.Signature)
  sourceSig:=typedIRSignatureWithoutReceiver(tv.Type)
  checkedSig:=typedIRSignatureWithoutReceiver(sig)
  if sourceSig==nil||checkedSig==nil{return fail()}
  if !ok||sig==nil||sig.Recv()==nil||!equal(sig.Recv().Type(),n)||sig.Variadic()||
     !has||!tv.IsType()||!equal(sourceSig,checkedSig){return fail()}
  count:=0;for k:=0;k<iface.NumMethods();k++{if iface.Method(k)==fn{count++}}
  if count!=1{return fail()};seen[fn]=true
  key:=types.Id(fn.Pkg(),fn.Name());want:=typedIRSignatureWithoutReceiver(sig)
  count=0
  for _,m:=range q.methods{
   if m.IDName!=key||m.Signature==nil||!equal(m.Signature,want){continue}
   if m.ID==0||required[m.ID]||m.SignatureID==0||int(m.SignatureID)>=len(p.Types){return fail()}
   phys:=p.Types[m.SignatureID]
   if phys.ID!=m.SignatureID||phys.Kind!=IRTypeSignature||phys.Receiver!=0||!equal(phys.Go,want){return fail()}
   required[m.ID]=true;count++
  }
  if count!=1{return fail()}
 }
 return row.ID,required,len(required)==iface.NumMethods()
}

// Both full concrete rosters remain independently authenticated; the required
// interface set can be a strict subset. No method body becomes executable.
func typedIRRecoverNonemptyConcrete(p *IRProgram,q *typedIRInterfacePlanner,pkg *Package,carrier *types.Named,required map[typedIRMethodID]bool,t types.Type,boxed bool)(IRTypeID,bool){
 fail:=func()(IRTypeID,bool){return 0,false}
 if !typedIRRecoverCapturedCurrentType(t){return fail()}
 n,ok:=types.Unalias(t).(*types.Named)
 if !ok||n==nil||n.Obj()==nil||n.Obj().Pkg()!=pkg.Type||n.Obj().Parent()!=pkg.Type.Scope()||
    n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0||n.Obj().IsAlias()||pkg.Type.Scope().Lookup(n.Obj().Name())!=n.Obj()||!typedIRRecoverTransparentScalar(n.Underlying()){return fail()}
 typeDecls:=0
 for _,f:=range pkg.Files{for _,raw:=range f.Decls{gd,ok:=raw.(*ast.GenDecl);if !ok{continue};for _,sp:=range gd.Specs{ts,ok:=sp.(*ast.TypeSpec);if !ok||pkg.Info.Defs[ts.Name]!=n.Obj(){continue};if ts.Name.Name!=n.Obj().Name()||ts.Name.Pos()!=n.Obj().Pos()||ts.Assign.IsValid()||ts.TypeParams!=nil{return fail()};id,ok:=ast.Unparen(ts.Type).(*ast.Ident);if !ok{return fail()};pre,ok:=types.Universe.Lookup(id.Name).(*types.TypeName);if !ok||pkg.Info.Uses[id]!=pre{return fail()};tv,has:=pkg.Info.Types[id];if !has||!tv.IsType()||!typedIRRecoverTransparentSame(tv.Type,pre.Type())||!typedIRRecoverTransparentSame(pre.Type(),n.Underlying()){return fail()};typeDecls++}}}
 if typeDecls!=1{return fail()}
 if !types.Implements(n,carrier.Underlying().(*types.Interface))||!types.AssertableTo(carrier.Underlying().(*types.Interface),n){return fail()}
 var d *typedIRDynamicType
 for _,x:=range q.dynamic{if x!=nil&&typedIRRecoverTransparentSame(x.Go,n){if d!=nil{return fail()};d=x}}
 if d==nil||d.ID==0||int(d.ID)>=len(p.Types)||p.Types[d.ID].ID!=d.ID||
    !typedIRRecoverTransparentSame(p.Types[d.ID].Go,n)||!d.Comparable||boxed&&!q.boxed[d.ID]{return fail()}
 set,ptr:=types.NewMethodSet(n),types.NewMethodSet(types.NewPointer(n))
 if set.Len()==0||set.Len()!=n.NumMethods()||set.Len()!=ptr.Len()||set.Len()!=len(d.Methods)||set.Len()>16{return fail()}
 seen:=map[typedIRMethodID]bool{}
 for _,m:=range d.Methods{
  if m.Method==nil||m.Selection==nil||m.ID==0||seen[m.ID]||m.Signature==nil{return fail()}
  seen[m.ID]=true
  var fresh *types.Selection;count:=0
  for k:=0;k<set.Len();k++{s:=set.At(k);if s.Obj()==m.Method{fresh=s;count++}}
  if count!=1||fresh==nil||fresh.Kind()!=types.MethodVal||fresh.Indirect()||len(fresh.Index())!=1||
     m.Indirect||m.Selection.Indirect()||m.Selection.Obj()!=fresh.Obj()||m.Selection.Kind()!=fresh.Kind()||
     !reflect.DeepEqual(m.Index,fresh.Index())||!reflect.DeepEqual(m.Selection.Index(),fresh.Index())||
     !typedIRRecoverTransparentSame(m.Selection.Recv(),n)||!typedIRRecoverTransparentSame(m.Selection.Type(),fresh.Type()){return fail()}
  sig,ok:=m.Method.Type().(*types.Signature)
  if !ok||sig==nil||sig.Recv()==nil||!typedIRRecoverTransparentSame(sig.Recv().Type(),n)||
     !typedIRRecoverTransparentSame(m.Receiver,n)||typedIRSignatureWithoutReceiver(fresh.Type())==nil||!typedIRRecoverTransparentSame(m.Signature,typedIRSignatureWithoutReceiver(fresh.Type())){return fail()}
  count=0
  for _,key:=range q.methods{if key.ID==m.ID&&key.IDName==types.Id(m.Method.Pkg(),m.Method.Name())&&key.SignatureID==m.SignatureID&&key.Signature!=nil&&
    typedIRRecoverTransparentSame(key.Signature,m.Signature){count++}}
  if count!=1||m.SignatureID==0||int(m.SignatureID)>=len(p.Types)||p.Types[m.SignatureID].ID!=m.SignatureID||
     p.Types[m.SignatureID].Kind!=IRTypeSignature||!typedIRRecoverTransparentSame(p.Types[m.SignatureID].Go,m.Signature){return fail()}
  count=0
  for _,f:=range pkg.Files{for _,raw:=range f.Decls{
   fd,ok:=raw.(*ast.FuncDecl);if !ok||pkg.Info.Defs[fd.Name]!=m.Method{continue}
   if fd.Name.Name!=m.Method.Name()||fd.Name.Pos()!=m.Method.Pos()||fd.Recv==nil||len(fd.Recv.List)!=1||
      !typedIRRecoverCurrentMethodSource(p,pkg,fd,m.Method,sig){return fail()}
   id,ok:=ast.Unparen(fd.Recv.List[0].Type).(*ast.Ident);if !ok||id.Name!=n.Obj().Name()||pkg.Info.Uses[id]!=n.Obj(){return fail()}
   tv,has:=pkg.Info.Types[id];if !has||!tv.IsType()||!typedIRRecoverTransparentSame(tv.Type,n){return fail()}
   count++
  }}
  if count!=1{return fail()}
 }
 for id:=range required{if !seen[id]{return fail()}}
 return d.ID,true
}

func typedIRRecoverNonemptyIdentity(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRRecoverNonemptyIdentityReceipt,bool){
 fail:=func()(*typedIRRecoverNonemptyIdentityReceipt,bool){return nil,false}
 if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||q.familyBindings==nil||
    q.familyBindings.Program!=p||q.familyBindings.Graph==nil||len(p.Packages)!=2||len(q.demanded)!=0||
    len(q.methodSymbols)!=0||len(q.fmtNestedMethods)!=0||len(q.nativeStringReaderMethods)!=0||len(q.nativeNumErrorMethods)!=0{return fail()}
 b:=q.familyBindings
 owner:=p.Function(p.Entry);if !typedIRRecoverCapturedFormalFrame(owner)||owner.Closure!=0||owner.Decl==nil||len(owner.CapturedCells)!=1{return fail()}
 pkg:=p.SourcePackage(owner.Package);if pkg==nil||pkg.Info==nil||pkg.Type==nil{return fail()}
 for _,f:=range p.Functions{
  if f==nil||f.Receiver!=0{return fail()}
  inst:=b.Graph.Instance(f.Instance);if inst==nil||inst.Signature==nil||inst.Signature.Recv()!=nil{return fail()}
  for _,blk:=range f.Blocks[1:]{for _,i:=range blk.Instrs{if i.Op==IRCallInterface||i.Op==IRMethodRef{return fail()}}}
  active:=false;ast.Inspect(f.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.FuncLit);ok{return false};if x,ok:=n.(*ast.SelectorExpr);ok&&pkg.Info.Selections[x]!=nil{active=true};return true});if active{return fail()}
 }
 cell:=owner.CapturedCells[0];if cell==0||int(cell)>=len(p.Symbols){return fail()}
 r:=p.Symbols[cell];obj,ok:=r.Object.(*types.Var);if !ok||obj==nil||r.ID!=cell||r.Global||r.External||r.Kind!=IRSymbolVar||b.locals[owner.Instance][obj]!=cell{return fail()}
 if !typedIRRecoverCapturedCurrentType(obj.Type()){return fail()}
 n,ok:=types.Unalias(obj.Type()).(*types.Named);if !ok||n==nil{return fail()}
 id,required,ok:=typedIRRecoverNonemptyRequired(p,q,pkg,n);if !ok||id!=r.Type{return fail()}
 var binding *ast.ValueSpec
 for _,st:=range owner.Body.List{ds,ok:=st.(*ast.DeclStmt);if !ok{continue};gd,ok:=ds.Decl.(*ast.GenDecl);if !ok{continue};for _,s:=range gd.Specs{vs,ok:=s.(*ast.ValueSpec);if ok&&len(vs.Names)==1&&pkg.Info.Defs[vs.Names[0]]==obj{if binding!=nil{return fail()};binding=vs}}}
 if binding==nil||binding.Type==nil||len(binding.Values)!=1||!typedIRRecoverCurrentLexicalObjectDef(pkg,binding.Names[0],obj)||!typedIRRecoverCurrentTypeExpression(p,pkg,binding.Type,n){return fail()}
 name,ok:=ast.Unparen(binding.Type).(*ast.Ident);if !ok||name.Name!=n.Obj().Name()||pkg.Info.Uses[name]!=n.Obj(){return fail()}
 tv,has:=pkg.Info.Types[name];if !has||!tv.IsType()||!typedIRRecoverTransparentSame(tv.Type,n){return fail()}
 conversion,ok:=ast.Unparen(binding.Values[0]).(*ast.CallExpr)
 if !ok||len(conversion.Args)!=1||conversion.Ellipsis.IsValid(){return fail()}
 vtv,has:=pkg.Info.Types[conversion];if !has||!typedIRRecoverCapturedCurrentType(vtv.Type)||!vtv.IsValue()||vtv.Value==nil{return fail()}
 concrete,ok:=types.Unalias(vtv.Type).(*types.Named);if !ok||concrete==nil||concrete.Obj()==nil{return fail()}
 conversionID,ok:=ast.Unparen(conversion.Fun).(*ast.Ident);if !ok||conversionID.Name!=concrete.Obj().Name()||pkg.Info.Uses[conversionID]!=concrete.Obj(){return fail()}
 cv,has:=pkg.Info.Types[conversionID];if !has||!cv.IsType()||!typedIRRecoverTransparentSame(cv.Type,concrete){return fail()}
 lit,ok:=ast.Unparen(conversion.Args[0]).(*ast.BasicLit);if !ok||lit.Kind!=token.INT{return fail()}
 parsed:=constant.MakeFromLiteral(lit.Value,token.INT,0)
 ltv,has:=pkg.Info.Types[lit]
 if parsed.Kind()!=constant.Int||!has||!ltv.IsValue()||!typedIRRecoverCapturedCurrentType(ltv.Type)||
    !types.Identical(ltv.Type,vtv.Type)||ltv.Value==nil||ltv.Value.Kind()!=constant.Int||vtv.Value.Kind()!=constant.Int||
    !constant.Compare(parsed,token.EQL,ltv.Value)||!constant.Compare(parsed,token.EQL,vtv.Value){return fail()}
 dynamic,ok:=typedIRRecoverNonemptyConcrete(p,q,pkg,n,required,concrete,true);if !ok{return fail()}
 ops:=owner.Blocks[1].Instrs
 bpos,form:=-1,-1
 for j,i:=range ops{if i.Op==IRBox{if bpos!=-1{return fail()};bpos=j};if i.Op==IRMakeClosure{if form!=-1{return fail()};form=j}}
 if bpos<1||bpos+3!=form||form+1>=len(ops){return fail()}
 box,decl,store,ctor,send:=ops[bpos],ops[bpos+1],ops[bpos+2],ops[form],ops[form+1]
 span:=p.SpanNode(binding)
 if box.Span!=span||decl.Span!=span||store.Span!=span||box.Type!=id||len(box.Inputs)!=1||len(box.Results)!=1||
    !typedIRRecoverTransparentSame(typedIRRecoverFormalValue(p,owner,box.Inputs[0]),vtv.Type)||!typedIRRecoverTransparentSame(typedIRRecoverFormalValue(p,owner,box.Results[0]),n)||
    decl.Op!=IRDeclare||decl.Symbol!=cell||decl.Type!=id||store.Op!=IRStore||len(store.Inputs)!=1||store.Inputs[0]!=box.Results[0]||len(store.Places)!=1||
    !typedIRRecoverCapturedInterfaceWhole(p,owner,store.Places[0],cell,n)||!typedIRRecoverFormalSoleUse(owner,box.Results[0],typedIRRecoverSite{owner,1,bpos+2}){return fail()}
 def,ok:=typedIRRecoverFormalUniqueDef(owner,box.Inputs[0]);if !ok||def.block!=1||def.index!=bpos-1||
    !typedIRRecoverFormalSoleUse(owner,box.Inputs[0],typedIRRecoverSite{owner,1,bpos}){return fail()}
 sample:=ops[bpos-1];if sample.Op!=IRConst||sample.Constant==nil||sample.Constant.Kind()!=constant.Int||!constant.Compare(parsed,token.EQL,sample.Constant)||sample.Type!=dynamic||sample.Span!=p.SpanNode(conversion)||len(sample.Results)!=1||sample.Results[0]!=box.Inputs[0]||len(sample.Inputs)+len(sample.Places)!=0||sample.Symbol!=0||sample.Callee!=0{return fail()}
 target,sig,err:=typedIRWorkerLocalClosure(b,owner,ctor)
 if err!=nil||!typedIRRecoverCapturedFormalFrame(target)||len(target.Captures)!=1||target.Captures[0]!=cell||target.Closure==0||
    len(ctor.Places)!=1||!typedIRRecoverCapturedInterfaceWhole(p,owner,ctor.Places[0],cell,n)||
    len(ctor.Results)!=1||send.Op!=IRCall||len(send.Inputs)!=1||send.Inputs[0]!=ctor.Results[0]||
    !typedIRRecoverFormalSoleUse(owner,ctor.Results[0],typedIRRecoverSite{owner,1,form+1}){return fail()}
 closure:=b.Graph.Closure(target.Closure)
 if closure==nil||closure.Literal==nil||closure.Literal.Body!=target.Body||len(closure.Captures)!=1||closure.Captures[0].Var!=obj||
    !closure.Captures[0].SharedCell||closure.Captures[0].Owner!=owner.Decl||
    !typedIRRecoverCurrentZeroCallbackSource(p,pkg,closure.Literal,sig){return fail()}
 sourceSend:=typedIRRecoverSourceCall(p,owner,send,false);if sourceSend==nil||len(sourceSend.Args)!=1||ast.Unparen(sourceSend.Args[0])!=closure.Literal{return fail()}
 calls:=0;var leaf *IRFunction;var at typedIRRecoverSite;var load IRInstr;var call IRInstr
 for j,i:=range target.Blocks[1].Instrs{
  if i.Op==IRBox||i.Op==IRConvert{return fail()}
  if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Kind==IRSymbolBuiltin{continue}
  f,ok:=typedIRRegionDirectTarget(b,target,i);if !ok||f==nil||j<1{return fail()}
  calls++;leaf=f;at=typedIRRecoverSite{target,1,j};call=i;load=target.Blocks[1].Instrs[j-1]
 }
 if calls!=1||leaf==nil||len(leaf.Params)!=1||len(leaf.Results)!=1||leaf.Receiver!=0||leaf.Decl==nil||leaf.Body==nil||len(leaf.Body.List)!=1||len(leaf.Blocks)!=2||
    len(leaf.Blocks[1].Instrs)!=2||len(call.Inputs)!=1||len(call.Results)!=0||
    load.Op!=IRLoad||load.Type!=id||len(load.Results)!=1||load.Results[0]!=call.Inputs[0]||len(load.Places)!=1||
    !typedIRRecoverCapturedInterfaceWhole(p,target,load.Places[0],cell,n)||!typedIRRecoverFormalSoleUse(target,load.Results[0],at){return fail()}
 src:=typedIRRecoverSourceCall(p,target,call,false);if src==nil||len(src.Args)!=1||!typedIRRecoverFormalStandalone(target,src){return fail()}
 arg,ok:=ast.Unparen(src.Args[0]).(*ast.Ident);if !ok||pkg.Info.Uses[arg]!=obj||arg.Name!=obj.Name()||load.Span!=p.SpanNode(arg){return fail()}
 argTV,has:=pkg.Info.Types[arg];if !has||!argTV.IsValue()||!typedIRRecoverTransparentSame(argTV.Type,n){return fail()}
 uses:=0;for _,v:=range pkg.Info.Uses{if v==obj{uses++}};if uses!=1{return fail()}
 // No other physical slot, projected/addressed place, load/store, capture
 // or operation may share this immutable cell. Match complete current
 // place and instruction roster, not only the successful transfer.
 expectedPlaces:=map[*IRFunction]map[IRPlaceID]typedIRRecoverSite{
  owner:{store.Places[0]:{owner,1,bpos+2},ctor.Places[0]:{owner,1,form}},
  target:{load.Places[0]:{target,1,at.index-1}},
 }
 if len(expectedPlaces[owner])!=2{return fail()}
 seenPlaces:=0;seenUses:=0
 for _,f:=range p.Functions{
  for _,pl:=range f.Places[1:]{if pl.Symbol==cell{
   expected,ok:=expectedPlaces[f][pl.ID];if !ok||expected.owner!=f||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Type!=id{return fail()};seenPlaces++
  }}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Symbol==cell&&(f!=owner||block.ID!=1||j!=bpos+1||i.Op!=IRDeclare){return fail()}
   for _,pid:=range i.Places{
    if pid==0||int(pid)>=len(f.Places){return fail()}
    if f.Places[pid].Symbol!=cell{continue}
    expected,ok:=expectedPlaces[f][pid];if !ok||expected!=(typedIRRecoverSite{f,block.ID,j}){return fail()}
    seenUses++
   }
  }}
  for _,s:=range f.CapturedCells{if s==cell&&f!=owner{return fail()}}
  for _,s:=range f.Captures{if s==cell&&f!=target{return fail()}}
 }
 if seenPlaces!=3||seenUses!=3||!typedIRWorkerLocalCells(b,owner)||!typedIRWorkerLocalCells(b,target){return fail()}
 captures:=0
 for _,other:=range b.Graph.closures{if other==nil{return fail()};for _,v:=range other.Captures{if v.Var==obj{if other!=closure||v.Owner!=owner.Decl||!v.SharedCell{return fail()};captures++}}}
 if captures!=1{return fail()}
 inst:=b.Graph.Instance(leaf.Instance)
 if inst==nil||inst.Signature==nil||inst.Origin==nil||inst.Signature.Params().Len()!=1||inst.Signature.Results().Len()!=1||
    !typedIRRecoverTransparentSame(inst.Signature.Params().At(0).Type(),n)||!typedIRRecoverTransparentSame(typedIRRecoverFormalType(p,call.Type),inst.Signature){return fail()}
 result:=inst.Signature.Results().At(0).Type();res,ok:=typedIRRecoverNonemptyConcrete(p,q,pkg,n,required,result,false);if !ok{return fail()}
 // Fresh explicit one-type-argument source spelling and checker instance,
 // independently rejoined to the actual physical direct call.
 indexed,ok:=ast.Unparen(src.Fun).(*ast.IndexExpr);if !ok{return fail()}
 fnID,ok:=ast.Unparen(indexed.X).(*ast.Ident)
 if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,fnID,inst.Origin)||leaf.Decl.Name.Name!=inst.Origin.Name()||
    leaf.Decl.Name.Pos()!=inst.Origin.Pos()||pkg.Info.Defs[leaf.Decl.Name]!=inst.Origin||inst.Origin.Pkg()!=pkg.Type||inst.Origin.Parent()!=pkg.Type.Scope(){return fail()}
 if !typedIRRecoverCapturedCurrentType(result){return fail()}
 resultNamed,ok:=types.Unalias(result).(*types.Named);if !ok||resultNamed==nil||resultNamed.Obj()==nil{return fail()}
 typeID,ok:=ast.Unparen(indexed.Index).(*ast.Ident)
 if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,typeID,resultNamed.Obj()){return fail()}
 atv,has:=pkg.Info.Types[typeID];if !has||!atv.IsType()||!typedIRRecoverTransparentSame(atv.Type,result){return fail()}
 ci,has:=pkg.Info.Instances[fnID]
 if !has||ci.TypeArgs==nil||ci.TypeArgs.Len()!=1||!typedIRRecoverTransparentSame(ci.TypeArgs.At(0),result)||len(inst.Args)!=1||
    !typedIRRecoverTransparentSame(inst.Args[0],result)||!typedIRRecoverTransparentSame(ci.Type,inst.Signature){return fail()}
 signature,ok:=inst.Origin.Type().(*types.Signature)
 if !ok||signature==nil||signature.TypeParams().Len()!=1||!typedIRRecoverCurrentTypeParamConstraints(p,pkg,leaf.Decl,signature)||!typedIRRecoverCurrentSignatureSource(p,pkg,leaf.Decl,inst.Origin,signature){return fail()}
 rebuilt,e:=types.Instantiate(nil,signature,[]types.Type{result},true)
 fTV,has:=pkg.Info.Types[indexed]
 if e!=nil||!has||!fTV.IsValue()||!typedIRRecoverTransparentSame(fTV.Type,rebuilt)||!typedIRRecoverTransparentSame(rebuilt,inst.Signature){return fail()}
 formal:=leaf.Params[0];if formal==0||int(formal)>=len(p.Symbols)||p.Symbols[formal].Type!=id||leaf.Decl.Type==nil||
    leaf.Decl.Type.Params==nil||len(leaf.Decl.Type.Params.List)!=1||len(leaf.Decl.Type.Params.List[0].Names)!=1{return fail()}
 formalObj,ok:=p.Symbols[formal].Object.(*types.Var);if !ok||formalObj==nil{return fail()}
 field:=leaf.Decl.Type.Params.List[0];formalID:=field.Names[0]
 if formalID.Name!=formalObj.Name()||formalID.Pos()!=formalObj.Pos()||pkg.Info.Defs[formalID]!=formalObj||!typedIRRecoverTransparentSame(formalObj.Type(),n)||b.locals[leaf.Instance][formalObj]!=formal{return fail()}
 formalTypeID,ok:=ast.Unparen(field.Type).(*ast.Ident);if !ok||formalTypeID.Name!=n.Obj().Name()||pkg.Info.Uses[formalTypeID]!=n.Obj(){return fail()}
 ftv,has:=pkg.Info.Types[formalTypeID];if !has||!ftv.IsType()||!typedIRRecoverTransparentSame(ftv.Type,n){return fail()}
 ret,ok:=leaf.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1||!typedIRRecoverCurrentSourceRole(p,pkg,ret){return fail()}
 exp,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr);if !ok||exp.Type==nil{return fail()}
 fid,ok:=ast.Unparen(exp.X).(*ast.Ident);if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,fid,formalObj){return fail()}
 expTV,has:=pkg.Info.Types[ast.Unparen(exp.Type)];if !has||!expTV.IsType()||!typedIRRecoverCapturedAssertionTypeUse(pkg,inst,exp.Type,expTV.Type){return fail()}
 resultTV,resultKnown:=pkg.Info.Types[exp]
 if !resultKnown||!resultTV.IsValue()||!typedIRRecoverTransparentSame(expTV.Type,resultTV.Type){return fail()}
 actual,err:=b.Graph.ActualType(leaf.Instance,expTV.Type);if err!=nil||!typedIRRecoverTransparentSame(actual,result){return fail()}
 ll,aa:=leaf.Blocks[1].Instrs[0],leaf.Blocks[1].Instrs[1];term:=leaf.Blocks[1].Term
 if ll.Op!=IRLoad||ll.Type!=id||ll.Span!=p.SpanNode(fid)||len(ll.Places)!=1||len(ll.Results)!=1||
    !typedIRRecoverCapturedInterfaceWhole(p,leaf,ll.Places[0],formal,n)||aa.Op!=IRTypeAssert||aa.Type!=res||aa.Span!=p.SpanNode(exp)||
    len(aa.Inputs)!=1||aa.Inputs[0]!=ll.Results[0]||len(aa.Results)!=1||term.Kind!=IRReturn||term.UseResultSlots||len(term.Inputs)!=1||term.Inputs[0]!=aa.Results[0]||
    !typedIRRecoverFormalSoleUse(leaf,ll.Results[0],typedIRRecoverSite{leaf,1,1}){return fail()}
 return &typedIRRecoverNonemptyIdentityReceipt{n,id,owner,target,leaf,cell,formal,dynamic,res,typedIRRecoverSite{owner,1,bpos},at,typedIRRecoverSite{leaf,1,1}},true
}
