package compiler

import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIRRootCutImportedScalarDecl struct{
 object *types.Var
 owner *Package
 file *ast.File
 source *ast.ValueSpec
 logical,fileSHA,declSHA string
 start,end int
}
type typedIRRootCutImportedScalarRead struct{
 decl typedIRRootCutImportedScalarDecl
 expr *ast.SelectorExpr
 compare *ast.BinaryExpr
 ordinal int
}
type typedIRRootCutImportedScalarReceipt struct{
 GoOwner string `json:"go_owner"`
 Variable string `json:"variable"`
 Type string `json:"go_type"`
 DeclarationFile string `json:"declaration_file"`
 DeclarationFileSHA string `json:"declaration_file_sha256"`
 DeclarationSHA string `json:"declaration_sha256"`
 DeclarationStart int `json:"declaration_start"`
 DeclarationEnd int `json:"declaration_end"`
 Source typedIRArchiveLocalIRSpan `json:"source_span"`
 Symbol IRSymbolID `json:"symbol"`
 Place IRPlaceID `json:"place"`
 Value IRValueID `json:"value"`
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 CompareInstruction int `json:"compare_instruction"`
 CompareOperand int `json:"compare_operand"`
 CallerOwnedRead bool `json:"caller_owned_read"`
}

func typedIRRootCutImportedScalar(t types.Type) bool{
 if t==nil{return false};b,ok:=types.Unalias(t).(*types.Basic);if !ok{return false}
 switch b.Kind(){
 case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
  types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64:return true
 }
 return false
}

// Only directly sampled imported integer/bool comparisons are in this
// initial private read-only scope. The ordinary other operand may be a
// pure checked primitive expression, including contextual conversion,
// but no hidden effectful call, address, dereference or descriptor access.
func typedIRRootCutPureScalarComparisonOperand(info *types.Info,x ast.Expr,depth int)bool{
 if info==nil||x==nil||depth>32{return false}
 x=ast.Unparen(x)
 switch n:=x.(type){
 case *ast.Ident:
  switch info.Uses[n].(type){case *types.Var,*types.Const:return true};return false
 case *ast.BasicLit:return info.Types[n].Value!=nil
 case *ast.SelectorExpr:
  v,ok:=info.Uses[n.Sel].(*types.Var);return ok&&info.Selections[n]==nil&&typedIRRootCutImportedScalar(v.Type())
 case *ast.UnaryExpr:
  if n.Op!=token.ADD&&n.Op!=token.SUB&&n.Op!=token.XOR{return false}
  return typedIRRootCutPureScalarComparisonOperand(info,n.X,depth+1)
 case *ast.BinaryExpr:
  switch n.Op{case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR:default:return false}
  return typedIRRootCutPureScalarComparisonOperand(info,n.X,depth+1)&&typedIRRootCutPureScalarComparisonOperand(info,n.Y,depth+1)
 case *ast.CallExpr:
  return len(n.Args)==1&&!n.Ellipsis.IsValid()&&info.Types[n.Fun].IsType()&&typedIRRootCutPureScalarComparisonOperand(info,n.Args[0],depth+1)
 }
 return false
}
func typedIRArchiveRootCutScalarReadSource(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,root *typedIRArchiveFocusDecl,selector *ast.SelectorExpr,
 parents map[ast.Node]ast.Node,cache map[*types.Var]typedIRRootCutImportedScalarDecl,budget *typedIRArchiveFocusBudget)(typedIRRootCutImportedScalarRead,error){
 fail:=func(reason string)(typedIRRootCutImportedScalarRead,error){return typedIRRootCutImportedScalarRead{},fmt.Errorf("unproved checked root imported scalar read: %s",reason)}
 if l==nil||l.c==nil||l.c.fs==nil||root==nil||root.owner==nil||root.owner.Info==nil||selector==nil||budget==nil{return fail("different actual source scope")}
 info:=root.owner.Info
 name,ok:=ast.Unparen(selector.X).(*ast.Ident);if !ok{return fail("different checked package selector")}
 imp,ok:=info.Uses[name].(*types.PkgName);obj,ok2:=info.Uses[selector.Sel].(*types.Var)
 if !ok||!ok2||obj==nil||obj.Pkg()==nil||imp.Imported()!=obj.Pkg()||obj.Pkg()==root.owner.Type||info.Selections[selector]!=nil||
  obj.Parent()!=obj.Pkg().Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj||!typedIRRootCutImportedScalar(obj.Type())||
  !types.Identical(info.TypeOf(selector),obj.Type()){return fail("different exact original imported mutable scalar object")}
 imported:=false
 for _,p:=range root.owner.Type.Imports(){if p==obj.Pkg(){imported=true}}
 owner:=l.c.pkgs[obj.Pkg().Path()];entry:=entries[obj.Pkg().Path()]
 if !imported||owner==nil||owner.Type!=obj.Pkg()||owner.Info==nil||owner.State!=2||
  entry==nil||entry.Package!=obj.Pkg().Path()||entry.Status!="source_typechecked"{return fail("different selected actual checked imported owner")}
 // Require a direct read side of the original checked comparison.
 // This is not general nonlocal variable authority.
 var node ast.Node=selector
 for {par,ok:=parents[node].(*ast.ParenExpr);if !ok{break};node=par}
 compare,ok:=parents[node].(*ast.BinaryExpr);if !ok{return fail("different direct comparison operand source")}
 switch compare.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return fail("unproved imported scalar comparison")}
 ordinal:=-1
 var other ast.Expr
 if ast.Unparen(compare.X)==selector{ordinal=0;other=compare.Y}else if ast.Unparen(compare.Y)==selector{ordinal=1;other=compare.X}
 if ordinal<0||!typedIRRootCutPureScalarComparisonOperand(info,other,0){return fail("unproved other checked scalar comparison operand")}
 if old,exists:=cache[obj];exists{return typedIRRootCutImportedScalarRead{decl:old,expr:selector,compare:compare,ordinal:ordinal},nil}
 found:=typedIRRootCutImportedScalarDecl{}
 if len(owner.Files)>256{return fail("bounded selected imported scalar owner files")}
 visited:=0
 for _,file:=range owner.Files{
  for _,d:=range file.Decls{
   visited++;if visited>16384{return fail("bounded selected scalar declaration search")}
   group,ok:=d.(*ast.GenDecl);if !ok||group.Tok!=token.VAR{continue}
   for _,sp:=range group.Specs{
    visited++;if visited>16384{return fail("bounded selected scalar declaration search")}
    spec,ok:=sp.(*ast.ValueSpec);if !ok{continue}
    for _,id:=range spec.Names{
     visited++;if visited>16384{return fail("bounded selected scalar declaration search")}
     if owner.Info.Defs[id]!=obj{continue}
     if found.object!=nil||len(spec.Names)!=1||len(spec.Values)>1{return fail("different unique checked mutable declaration")}
     if len(spec.Values)==1{v:=owner.Info.Types[spec.Values[0]];if v.Type==nil||!types.AssignableTo(v.Type,obj.Type()){return fail("different checked initializer source type")}}
     raw,ok:=physical[owner.ImportPath][file];tf:=l.c.fs.File(file.Pos())
     if !ok||tf==nil||tf.Size()!=len(raw.raw)||len(raw.raw)>2<<20||l.c.fs.File(spec.Pos())!=tf||l.c.fs.File(spec.End())!=tf{return fail("different selected physical imported variable source file")}
     lo,hi:=tf.Offset(spec.Pos()),tf.Offset(spec.End())
     if lo<0||hi<=lo||hi>len(raw.raw){return fail("different checked original variable declaration extent")}
     if e:=budget.spendHash(len(raw.raw)+hi-lo);e!=nil{return typedIRRootCutImportedScalarRead{},e}
     fileSHA:=externalSHA(raw.raw);selected:=0
     for _,r:=range entry.Sources{if r.GoFile==raw.logical&&r.Bytes==len(raw.raw)&&r.SHA256==fileSHA{selected++}}
     if selected!=1{return fail("different uniquely selected original declaration file receipt")}
     found=typedIRRootCutImportedScalarDecl{object:obj,owner:owner,file:file,source:spec,logical:raw.logical,fileSHA:fileSHA,declSHA:externalSHA(raw.raw[lo:hi]),start:lo,end:hi}
    }
   }
  }
 }
 if found.object!=obj{return fail("missing exact checked imported scalar declaration")}
 cache[obj]=found
 return typedIRRootCutImportedScalarRead{decl:found,expr:selector,compare:compare,ordinal:ordinal},nil
}

// Rejoin selected scalar source sites to exact ordinary physical
// primitive loads and their unique comparison consumer. This report
// has no emission, startup, provider or implicit initialization grant.
func typedIRArchiveRootCutScalarReadPhysical(p *IRProgram,f *IRFunction,info *types.Info,reads map[*ast.SelectorExpr]typedIRRootCutImportedScalarRead,
 points map[IRValueID]typedIRArchiveRootCutProducer,budget *typedIRArchiveFocusBudget)(map[IRPlaceID]bool,[]typedIRRootCutImportedScalarReceipt,error){
 fail:=func(reason string)(map[IRPlaceID]bool,[]typedIRRootCutImportedScalarReceipt,error){return nil,nil,fmt.Errorf("different checked imported scalar physical read: %s",reason)}
 if len(reads)==0{return nil,nil,nil}
 if p==nil||f==nil||info==nil||budget==nil||len(reads)>32{return fail("different bounded scope")}
 bySpan:=map[IRSpan]typedIRRootCutImportedScalarRead{}
 objects:=map[*types.Var]bool{}
 for expr,r:=range reads{
  if expr!=r.expr||r.decl.object==nil||r.decl.owner==nil||r.decl.file==nil||r.decl.source==nil||
   !typedIRRootCutImportedScalar(r.decl.object.Type())||info.Uses[expr.Sel]!=r.decl.object||!types.Identical(info.TypeOf(expr),r.decl.object.Type()){return fail("different exact checked scalar registry")}
  span:=p.SpanNode(expr)
  if span.File!=f.File||span.End<=span.Start||bySpan[span].expr!=nil{return fail("different unique source read span")}
  bySpan[span]=r;objects[r.decl.object]=true
 }
 allowed:=map[IRPlaceID]bool{};sitePlaces:=map[IRSpan]IRPlaceID{};symbols:=map[IRSymbolID]bool{}
 for _,pl:=range f.Places[1:]{
  if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){continue}
  row:=p.Symbols[pl.Symbol]
  if !row.Global&&!row.External{continue}
  r,ok:=bySpan[pl.Span]
  if !ok||sitePlaces[pl.Span]!=0||pl.ID==0||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
   row.Kind!=IRSymbolVar||!row.Global||row.Object!=r.decl.object||p.symbolIDs[r.decl.object]!=row.ID||row.ID!=pl.Symbol||
   row.Package!=p.packageIDs[r.decl.object.Pkg()]||row.External!=(row.Package==0)||pl.Type!=row.Type||
   row.Type==0||int(row.Type)>=len(p.Types)||!types.Identical(p.Types[row.Type].Go,r.decl.object.Type()){return fail("different exact canonical scalar storage source")}
  allowed[pl.ID]=true;sitePlaces[pl.Span]=pl.ID;symbols[row.ID]=true
 }
 if len(sitePlaces)!=len(reads)||len(symbols)!=len(objects){return fail("incomplete actual source scalar place roster")}
 // No projected/aliased storage or direct symbol write escapes the
 // exact single whole-symbol load census.
 for _,pl:=range f.Places[1:]{if allowed[pl.Parent]{return fail("unproved projected scalar storage alias")}}
 loads:=map[IRPlaceID]typedIRArchiveRootCutProducer{}
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  if symbols[op.Symbol]{return fail("unproved direct scalar storage operation")}
  for _,id:=range op.Places{if allowed[id]{
   if loads[id].block!=0||op.Op!=IRLoad||len(op.Places)!=1||len(op.Inputs)!=0||len(op.Results)!=1||op.Callee!=0||op.Symbol!=0||
    op.Span!=f.Places[id].Span||op.Type!=f.Places[id].Type||op.Results[0]==0||int(op.Results[0])>=len(f.Values)||
    f.Values[op.Results[0]].ID!=op.Results[0]||f.Values[op.Results[0]].Type!=op.Type||f.Values[op.Results[0]].Span!=op.Span{return fail("different exact source scalar load")}
   producer,ok:=points[op.Results[0]]
   if !ok||producer.block!=b.ID||producer.index!=j||producer.op.Op!=IRLoad||len(producer.op.Results)!=1||producer.op.Results[0]!=op.Results[0]{return fail("different unique actual scalar producer")}
   loads[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
  }}
 }}
 if len(loads)!=len(allowed){return fail("incomplete scalar read roster")}
 out:=[]typedIRRootCutImportedScalarReceipt{}
 for span,r:=range bySpan{
  pl:=sitePlaces[span];load:=loads[pl];id:=load.op.Results[0]
  consumerCount:=0;var cmp typedIRArchiveRootCutProducer
  for _,b:=range f.Blocks[1:]{
   for _,v:=range b.Term.Inputs{if v==id{consumerCount++}}
   for j,op:=range b.Instrs{
    for k,v:=range op.Inputs{if v==id{
     consumerCount++
     if k==r.ordinal&&op.Op==IRBinary&&op.Token==r.compare.Op&&op.Span==p.SpanNode(r.compare){cmp=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}
    }}
    if op.Callee==id{consumerCount++}
    for _,c:=range op.SelectCases{if c.Channel==id{consumerCount++};if c.Send==id{consumerCount++}}
   }
  }
  for _,x:=range f.Places{if x.Base==id{consumerCount++};if x.Index==id{consumerCount++}}
  if consumerCount!=1||cmp.block!=load.block||cmp.index<=load.index||len(cmp.op.Inputs)!=2||len(cmp.op.Results)!=1||
   len(cmp.op.Places)!=0||cmp.op.Symbol!=0||cmp.op.Callee!=0||cmp.op.Type==0||int(cmp.op.Type)>=len(p.Types){return fail("different sole checked comparison consumer")}
  checkedBool:=info.TypeOf(r.compare);actualBool:=p.Types[cmp.op.Type].Go
  ordinaryBool:=func(t types.Type)bool{return types.Identical(t,types.Typ[types.Bool])||types.Identical(t,types.Typ[types.UntypedBool])}
  if !ordinaryBool(checkedBool)||!ordinaryBool(actualBool)||!types.AssignableTo(checkedBool,actualBool){return fail("different actual checked boolean comparison type")}
  other:=r.compare.Y;if r.ordinal==1{other=r.compare.X}
  otherID:=cmp.op.Inputs[1-r.ordinal];otherPoint,ok:=points[otherID]
  if !ok||otherPoint.block!=cmp.block||otherPoint.index>=cmp.index||
   r.ordinal==0&&otherPoint.index<=load.index||r.ordinal==1&&otherPoint.index>=load.index{return fail("different checked scalar comparison evaluation order")}
  // Another directly registered imported scalar operand has its own
  // independently checked exact load receipt; other pure expressions
  // reuse the ordinary source operand proof with the proper time floor.
  if sel,ok:=ast.Unparen(other).(*ast.SelectorExpr);ok&&reads[sel].expr==sel{
   otherLoad:=loads[sitePlaces[p.SpanNode(sel)]]
   if len(otherLoad.op.Results)!=1||otherLoad.op.Results[0]!=otherID{return fail("different other checked imported scalar operand")}
  }else{
   floor,end:=-1,load.index;if r.ordinal==0{floor,end=load.index,cmp.index}
   q:=&typedIRPrivateCallbackOperands{p:p,f:f,info:info,block:cmp.block,points:points}
   if _,ok:=q.value(otherID,other,floor,end,0);!ok{return fail("different original pure scalar comparison operand")}
  }
  display,e:=budget.typeText(r.decl.object.Type());if e!=nil{return nil,nil,e}
  if e=budget.spendReceipt(0,r.decl.owner.ImportPath,r.decl.object.Name(),display,r.decl.logical,r.decl.fileSHA,r.decl.declSHA);e!=nil{return nil,nil,e}
  out=append(out,typedIRRootCutImportedScalarReceipt{GoOwner:r.decl.owner.ImportPath,Variable:r.decl.object.Name(),Type:display,
   DeclarationFile:r.decl.logical,DeclarationFileSHA:r.decl.fileSHA,DeclarationSHA:r.decl.declSHA,
   DeclarationStart:r.decl.start,DeclarationEnd:r.decl.end,Source:typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End},
   Symbol:f.Places[pl].Symbol,Place:pl,Value:id,Block:load.block,Instruction:load.index,CompareInstruction:cmp.index,
   CompareOperand:r.ordinal,CallerOwnedRead:true})
 }
 sort.Slice(out,func(i,j int)bool{return out[i].Source.Start<out[j].Source.Start})
 return allowed,out,nil
}
