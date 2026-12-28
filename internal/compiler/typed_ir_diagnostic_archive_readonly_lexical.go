package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "sort"
 "strings"
)

// An explicit report-only lexical value profile. Stock objects here are
// observed as unexpanded typed cuts, never as provider implementations.
// A checked string index/view is an operation, not a proof it cannot panic.
type typedIRArchiveReadOnlyLexicalSource struct{
 signature *types.Signature
 locals map[*types.Var]*ast.AssignStmt
 assigns []*ast.AssignStmt
 guards []*ast.IfStmt
 returns []*ast.ReturnStmt
 lists [][]ast.Stmt
 calls map[*ast.CallExpr]typedIRArchiveRootObservationCall
 stock map[string]string
}
type typedIRArchiveLexicalSite struct{
 Block IRBlockID `json:"block"`
 Instruction int `json:"instruction"`
 Value IRValueID `json:"value"`
 Source typedIRArchiveLocalIRSpan `json:"source_span"`
}
type typedIRArchiveLexicalConditional struct{
 Block,True,False,Join IRBlockID
 Source typedIRArchiveLocalIRSpan
}
type typedIRArchiveReadOnlyLexicalReceipt struct{
 LocalSymbols []IRSymbolID `json:"local_symbols"`
 LogicalTemps []IRSymbolID `json:"logical_temps"`
 GuardBlocks []typedIRArchiveLexicalConditional `json:"guards"`
 ShortCircuit []typedIRArchiveLexicalConditional `json:"short_circuit"`
 StringIndexes []typedIRArchiveLexicalSite `json:"string_indexes"`
 StringViews []typedIRArchiveLexicalSite `json:"string_views"`
 ReturnBlocks []IRBlockID `json:"return_blocks"`
 LocalWrites int `json:"local_writes"`
 CheckedExpressionValues int `json:"checked_expression_values"`
 StockSourceSHA256 map[string]string `json:"stock_source_sha256"`
}
func typedIRArchiveLexicalType(t types.Type,untyped bool)bool{
 if t==nil{return false}
 for _,k:=range []types.BasicKind{types.Bool,types.Int,types.Uint8,types.Uint32,types.String}{
  if types.Identical(t,types.Typ[k]){return true}
 }
 if untyped{for _,k:=range []types.BasicKind{types.UntypedBool,types.UntypedInt,types.UntypedRune,types.UntypedString}{
  if types.Identical(t,types.Typ[k]){return true}
 }}
 return false
}
func typedIRArchiveLexicalCallableSignature(s *types.Signature)bool{
 if s==nil||s.Recv()!=nil||s.Variadic()||typedIRParamLen(s.TypeParams())!=0||typedIRParamLen(s.RecvTypeParams())!=0||
  s.Params().Len()==0||s.Params().Len()>4||s.Results().Len()!=1||!typedIRArchiveLexicalType(s.Results().At(0).Type(),false){return false}
 for j:=0;j<s.Params().Len();j++{if !typedIRArchiveLexicalType(s.Params().At(j).Type(),false){return false}}
 return true
}
func typedIRArchiveReadOnlyLexicalSignature(s *types.Signature)bool{
 if !typedIRArchiveLexicalCallableSignature(s)||s.Results().At(0).Name()!=""||!types.Identical(s.Results().At(0).Type(),types.Typ[types.Bool]){return false}
 stringFormal:=false
 for j:=0;j<s.Params().Len();j++{v:=s.Params().At(j);if v.Name()==""||v.Name()=="_"{return false};stringFormal=stringFormal||types.Identical(v.Type(),types.Typ[types.String])}
 return stringFormal
}

// Pinned actual selected stock source identity, shared by repeated
// observations of the same canonical owner. No provider registration.
func typedIRArchiveLexicalSDKSource(owner,file,hash string,rows map[string]typedIRSelectedListPackage,budget *typedIRArchiveFocusBudget,cache map[string][]byte)[]byte{
 row,ok:=rows[owner];if !ok||row.ImportPath!=owner||!row.Standard||!row.Goroot||budget==nil||cache==nil||!filepath.IsAbs(row.Dir)||
  !strings.HasSuffix(filepath.ToSlash(row.Dir),"/src/"+owner){return nil}
 count:=0;for _,name:=range row.GoFiles{if name==file{count++}}
 if count!=1{return nil}
 key:=owner+"/"+file;if raw:=cache[key];raw!=nil{return raw}
 path:=filepath.Join(row.Dir,file);real,e:=filepath.EvalSymlinks(path);if e!=nil||real!=path{return nil}
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()<=0||st.Size()>128<<10{return nil}
 raw,e:=os.ReadFile(path);if e!=nil||int64(len(raw))!=st.Size()||budget.spendHash(len(raw))!=nil||externalSHA(raw)!=hash{return nil}
 cache[key]=raw;return raw
}
func typedIRArchiveLexicalSDK(info *types.Info,call *ast.CallExpr,fn *types.Func,sel *types.Selection,rows map[string]typedIRSelectedListPackage,budget *typedIRArchiveFocusBudget,cache map[string][]byte)bool{
 if info==nil||call==nil||fn==nil||fn.Pkg()==nil||fn.Origin()!=fn||sel!=nil||call.Ellipsis.IsValid()||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return false}
 s,ok:=fn.Type().(*types.Signature);if !ok||!typedIRArchiveLexicalCallableSignature(s)||len(call.Args)!=s.Params().Len(){return false}
 expr,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||info.Selections[expr]!=nil||info.Uses[expr.Sel]!=fn{return false}
 id,ok:=ast.Unparen(expr.X).(*ast.Ident);if !ok{return false};imp,ok:=info.Uses[id].(*types.PkgName);if !ok||imp.Imported()!=fn.Pkg(){return false}
 var in []types.BasicKind;var out types.BasicKind;var file,hash,header string
 switch fn.Pkg().Path(){
 case "strings":
  file,hash="strings.go","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"
  switch fn.Name(){
  case "LastIndexByte":in=[]types.BasicKind{types.String,types.Uint8};out=types.Int;header="func LastIndexByte(s string, c byte) int {"
  case "HasSuffix":in=[]types.BasicKind{types.String,types.String};out=types.Bool;header="func HasSuffix(s, suffix string) bool {"
  default:return false
  }
 case "path/filepath":
  file,hash="path.go","eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a"
  switch fn.Name(){case "Base","Dir","VolumeName":default:return false}
  in=[]types.BasicKind{types.String};out=types.String;header="func "+fn.Name()+"(path string) string {"
 default:return false
 }
 if len(in)!=s.Params().Len()||!types.Identical(s.Results().At(0).Type(),types.Typ[out]){return false}
 for j,k:=range in{if !types.Identical(s.Params().At(j).Type(),types.Typ[k])||!types.AssignableTo(info.TypeOf(call.Args[j]),types.Typ[k]){return false}}
 raw:=typedIRArchiveLexicalSDKSource(fn.Pkg().Path(),file,hash,rows,budget,cache)
 return raw!=nil&&strings.Count(string(raw),header)==1
}
func typedIRArchiveLexicalImportedConstant(info *types.Info,sel *ast.SelectorExpr,obj *types.Const,rows map[string]typedIRSelectedListPackage,budget *typedIRArchiveFocusBudget,cache map[string][]byte)(typedIRArchiveRootObservationGlobal,error){
 fail:=func()(typedIRArchiveRootObservationGlobal,error){return typedIRArchiveRootObservationGlobal{},fmt.Errorf("unproved checked lexical imported constant")}
 if info==nil||sel==nil||obj==nil||obj.Pkg()==nil||obj.Pkg().Path()!="os"||obj.Name()!="PathSeparator"||obj.Pkg().Scope().Lookup(obj.Name())!=obj||
  obj.Parent()!=obj.Pkg().Scope()||info.Uses[sel.Sel]!=obj||info.Selections[sel]!=nil||obj.Val()==nil||obj.Val().Kind()!=constant.Int||obj.Val().ExactString()!="47"{return fail()}
 id,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return fail()};imp,ok:=info.Uses[id].(*types.PkgName);if !ok||imp.Imported()!=obj.Pkg(){return fail()}
 raw:=typedIRArchiveLexicalSDKSource("os","path_unix.go","8a5d4913c2ffd085b54df516e983916ac56c660de9123c0877d57788267861c1",rows,budget,cache)
 if len(raw)!=1183||string(raw[224:247])!="PathSeparator     = '/'"||budget.spendHash(23)!=nil{return fail()}
 return typedIRArchiveRootObservationGlobal{object:obj,span:[2]int{224,247},hash:externalSHA(raw[224:247]),logical:"os/path_unix.go",kind:"checked_constant"},nil
}

func typedIRArchiveCheckReadOnlyLexicalSource(plan *typedIRArchiveFocusRootObservationPlan,sig *types.Signature,stock map[string][]byte)(*typedIRArchiveReadOnlyLexicalSource,error){
 fail:=func(reason string)(*typedIRArchiveReadOnlyLexicalSource,error){return nil,fmt.Errorf("unproved private receiverless lexical source: %s",reason)}
 if plan==nil||plan.root==nil||plan.root.owner==nil||plan.root.owner.Info==nil||!typedIRArchiveReadOnlyLexicalSignature(sig)||plan.formal!=nil||
  len(plan.targets)==0||len(plan.targets)>16||len(plan.calls)==0||len(plan.calls)>64||len(plan.scalarReads)!=0{return fail("bounded checked lexical root")}
 info:=plan.root.owner.Info
 out:=&typedIRArchiveReadOnlyLexicalSource{signature:sig,locals:map[*types.Var]*ast.AssignStmt{},calls:plan.calls,stock:map[string]string{}}
 for k,b:=range stock{out.stock[k]=externalSHA(b)}
 env:=map[*types.Var]bool{};for j:=0;j<sig.Params().Len();j++{env[sig.Params().At(j)]=true}
 seen:=map[*ast.CallExpr]bool{}
 var value func(ast.Expr,int)bool
 value=func(x ast.Expr,depth int)bool{
  if x==nil||depth>32{return false};x=ast.Unparen(x);tv,ok:=info.Types[x]
  if !ok||!typedIRArchiveLexicalType(tv.Type,true){return false}
  // The root's checked constant identities were independently
  // authenticated above; only actual checked constant values can fold.
  if tv.Value!=nil{return true}
  switch n:=x.(type){
  case *ast.Ident:v,ok:=info.Uses[n].(*types.Var);return ok&&env[v]
  case *ast.UnaryExpr:return n.Op==token.NOT&&value(n.X,depth+1)
  case *ast.BinaryExpr:
   switch n.Op{case token.LAND,token.LOR,token.ADD,token.SUB,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return false}
   return value(n.X,depth+1)&&value(n.Y,depth+1)
  case *ast.CallExpr:
   row,ok:=plan.calls[n];if !ok||seen[n]||n.Ellipsis.IsValid(){return false};seen[n]=true
   if row.origin==nil{
    id,ok:=ast.Unparen(n.Fun).(*ast.Ident)
    if !ok||info.Uses[id]!=types.Universe.Lookup("len")||len(n.Args)!=1||!types.Identical(info.TypeOf(n.Args[0]),types.Typ[types.String]){return false}
   }else{
    s,ok:=row.origin.Type().(*types.Signature);if !ok||!typedIRArchiveLexicalCallableSignature(s)||s.Params().Len()!=len(n.Args){return false}
   }
   for _,x:=range n.Args{if !value(x,depth+1){return false}};return true
  case *ast.IndexExpr:
   return types.Identical(info.TypeOf(n.X),types.Typ[types.String])&&types.Identical(tv.Type,types.Typ[types.Uint8])&&value(n.X,depth+1)&&value(n.Index,depth+1)
  case *ast.SliceExpr:
   if n.Slice3||n.Max!=nil||!types.Identical(info.TypeOf(n.X),types.Typ[types.String])||!types.Identical(tv.Type,types.Typ[types.String])||!value(n.X,depth+1){return false}
   for _,x:=range []ast.Expr{n.Low,n.High}{if x!=nil&&!value(x,depth+1){return false}};return true
  }
  return false
 }
 var stmt func(ast.Stmt,int)bool
 stmt=func(s ast.Stmt,depth int)bool{
  if s==nil||depth>24{return false}
  switch n:=s.(type){
  case *ast.BlockStmt:
   if len(n.List)==0||len(n.List)>32{return false};out.lists=append(out.lists,n.List);for _,x:=range n.List{if !stmt(x,depth+1){return false}};return true
  case *ast.AssignStmt:
   if (n.Tok!=token.DEFINE&&n.Tok!=token.ASSIGN)||len(n.Lhs)!=1||len(n.Rhs)!=1||len(out.assigns)>=32||!value(n.Rhs[0],0){return false}
   id,ok:=ast.Unparen(n.Lhs[0]).(*ast.Ident);if !ok||id.Name=="_"{return false}
   obj,ok:=info.ObjectOf(id).(*types.Var);if !ok||obj.Pkg()!=plan.root.owner.Type||obj.Parent()==obj.Pkg().Scope()||
    !typedIRArchiveLexicalType(obj.Type(),false)||!types.AssignableTo(info.TypeOf(n.Rhs[0]),obj.Type()){return false}
   if n.Tok==token.DEFINE{if env[obj]||info.Defs[id]!=obj{return false};env[obj]=true;out.locals[obj]=n}else if !env[obj]||info.Uses[id]!=obj{return false}
   out.assigns=append(out.assigns,n);return true
  case *ast.IfStmt:
   if len(out.guards)>=32||n.Body==nil||!types.AssignableTo(info.TypeOf(n.Cond),types.Typ[types.Bool]){return false}
   if n.Init!=nil{if _,ok:=n.Init.(*ast.AssignStmt);!ok||!stmt(n.Init,depth+1){return false}}
   if !value(n.Cond,0){return false};out.guards=append(out.guards,n)
   return stmt(n.Body,depth+1)&&(n.Else==nil||stmt(n.Else,depth+1))
  case *ast.ReturnStmt:
   if len(n.Results)!=1||len(out.returns)>=16||!types.AssignableTo(info.TypeOf(n.Results[0]),types.Typ[types.Bool])||!value(n.Results[0],0){return false}
   out.returns=append(out.returns,n);return true
  }
  return false
 }
 body:=plan.root.decl.Body
 if !stmt(body,0)||len(out.returns)==0{return fail("closed checked lexical local statement/expression grammar")}
 // The only unvisited calls may be len of an actual checked constant:
 // ordinary lowering folds that source expression without an IR call.
 for x,row:=range plan.calls{if !seen[x]{
  id,ok:=ast.Unparen(x.Fun).(*ast.Ident)
  if row.origin!=nil||!ok||info.Uses[id]!=types.Universe.Lookup("len")||info.Types[x].Value==nil{return fail("complete exact checked lexical callable census")}
 }}
 return out,nil
}

type typedIRArchiveLexicalJumpOrigin struct{target IRBlockID;span IRSpan}
type typedIRArchiveLexicalPhysical struct{
 p *IRProgram; f *IRFunction; source *typedIRArchiveReadOnlyLexicalSource; info *types.Info
 points map[IRValueID]typedIRArchiveRootCutProducer
 owned map[IRSymbolID]bool; slots map[*types.Var]IRSymbolID; temps map[IRSymbolID]bool; usedTemps map[IRSymbolID]bool
 used map[[2]int]bool; values map[IRValueID]ast.Expr; places map[IRPlaceID]bool
 assignmentStores map[*ast.AssignStmt]typedIRArchiveRootCutProducer
 branches,returns map[IRBlockID]bool; joins map[IRSpan]IRBlockID
 guardSites map[*ast.IfStmt]typedIRArchiveLexicalConditional; jumpOrigins map[IRBlockID]typedIRArchiveLexicalJumpOrigin
 reachable,entryAvoid map[IRBlockID]map[IRBlockID]bool
 receipt *typedIRArchiveReadOnlyLexicalReceipt
}
func(q *typedIRArchiveLexicalPhysical)goType(id IRTypeID)types.Type{if id==0||int(id)>=len(q.p.Types){return nil};return q.p.Types[id].Go}
func(q *typedIRArchiveLexicalPhysical)point(id IRValueID)(typedIRArchiveRootCutProducer,bool){
 a,ok:=q.points[id];if !ok||id==0||int(id)>=len(q.f.Values)||q.f.Values[id].ID!=id||len(a.op.Results)!=1||a.op.Results[0]!=id{return a,false}
 return a,true
}
func(q *typedIRArchiveLexicalPhysical)mark(block IRBlockID,index int)bool{
 key:=[2]int{int(block),index};if q.used[key]{return false};q.used[key]=true;return true
}
func(q *typedIRArchiveLexicalPhysical)span(n ast.Node)IRSpan{return q.p.SpanNode(n)}
func(q *typedIRArchiveLexicalPhysical)site(a typedIRArchiveRootCutProducer,id IRValueID)typedIRArchiveLexicalSite{
 return typedIRArchiveLexicalSite{Block:a.block,Instruction:a.index,Value:id,Source:typedIRArchiveLocalIRSpan{Known:true,Start:a.op.Span.Start,End:a.op.Span.End}}
}
func(q *typedIRArchiveLexicalPhysical)conditional(b,yes,no,join IRBlockID,sp IRSpan)typedIRArchiveLexicalConditional{
 return typedIRArchiveLexicalConditional{Block:b,True:yes,False:no,Join:join,Source:typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End}}
}
func(q *typedIRArchiveLexicalPhysical)whole(id IRPlaceID,slot IRSymbolID,sp IRSpan)bool{
 if id==0||int(id)>=len(q.f.Places)||slot==0||!q.owned[slot]{return false}
 pl:=q.f.Places[id]
 if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Type!=q.p.Symbols[slot].Type||pl.Span!=sp||
  pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return false}
 q.places[id]=true;return true
}
func(q *typedIRArchiveLexicalPhysical)before(id IRValueID,block IRBlockID,index int)bool{
 a,ok:=q.point(id)
 if !ok||block==0||int(block)>=len(q.f.Blocks)||a.block==0||int(a.block)>=len(q.f.Blocks)||a.index<0||a.index>=len(q.f.Blocks[a.block].Instrs){return false}
 b:=q.f.Blocks[block]
 if index!=len(b.Instrs){return typedIRRootObservationProducerDominates(q.f,a,block,index)}
 // The common producer helper accepts an instruction consumer only.
 // This separate exact end-of-block consumer must be the actual
 // one-input branch/return terminator, never an invented operation.
 t:=b.Term
 if b.ID!=block||q.f.Blocks[a.block].ID!=a.block||(t.Kind!=IRBranch&&t.Kind!=IRReturn)||len(t.Inputs)!=1||t.Inputs[0]!=id||t.UseResultSlots{return false}
 if a.block==block{return a.index<index&&q.reach(q.f.Entry,block)}
 return q.reach(q.f.Entry,a.block)&&q.reach(a.block,block)&&!q.reachAvoid(q.f.Entry,block,a.block)
}
func(q *typedIRArchiveLexicalPhysical)ordered(inputs []IRValueID,b IRBlockID,index int)bool{
 var prev typedIRArchiveRootCutProducer
 for i,id:=range inputs{
  now,ok:=q.point(id);if !ok||!q.before(id,b,index){return false}
  if i>0&&!typedIRRootObservationProducerDominates(q.f,prev,now.block,now.index){return false};prev=now
 }
 return true
}
// Reachability sets are computed once for each actual start or avoided
// entry block; the frame cap bounds both matrices.
func(q *typedIRArchiveLexicalPhysical)reachSet(from,avoid IRBlockID)map[IRBlockID]bool{
 seen:=map[IRBlockID]bool{};todo:=[]IRBlockID{from}
 for len(todo)>0{
  b:=todo[len(todo)-1];todo=todo[:len(todo)-1];if b==avoid||b==0||int(b)>=len(q.f.Blocks)||seen[b]{continue};seen[b]=true
  todo=append(todo,q.f.Blocks[b].Term.Targets...)
 }
 return seen
}
func(q *typedIRArchiveLexicalPhysical)reach(from,to IRBlockID)bool{
 if q.reachable==nil{q.reachable=map[IRBlockID]map[IRBlockID]bool{}}
 if q.reachable[from]==nil{q.reachable[from]=q.reachSet(from,0)}
 return q.reachable[from][to]
}
func(q *typedIRArchiveLexicalPhysical)reachAvoid(from,to,avoid IRBlockID)bool{
 if from!=q.f.Entry{return q.reachSet(from,avoid)[to]}
 if q.entryAvoid==nil{q.entryAvoid=map[IRBlockID]map[IRBlockID]bool{}}
 if q.entryAvoid[avoid]==nil{q.entryAvoid[avoid]=q.reachSet(from,avoid)}
 return q.entryAvoid[avoid][to]
}
func(q *typedIRArchiveLexicalPhysical)region(n ast.Node,yes,no IRBlockID)bool{
 sp:=q.span(n);if sp.File==0{return false};found:=false
 inside:=func(other IRSpan)bool{return other.File==sp.File&&other.Start>=sp.Start&&other.End<=sp.End&&other.End>other.Start}
 for _,b:=range q.f.Blocks[1:]{
  for _,op:=range b.Instrs{if inside(op.Span){found=true;if !q.reach(yes,b.ID)||q.reach(no,b.ID)||q.reachAvoid(q.f.Entry,b.ID,yes){return false}}}
  if (b.Term.Kind==IRReturn||b.Term.Kind==IRBranch)&&inside(b.Term.Span){found=true;if !q.reach(yes,b.ID)||q.reach(no,b.ID)||q.reachAvoid(q.f.Entry,b.ID,yes){return false}}
 }
 return found
}
func(q *typedIRArchiveLexicalPhysical)branch(n ast.Node)(IRBlockID,IRTerminator,bool){
 sp:=q.span(n);var id IRBlockID;var t IRTerminator
 for _,b:=range q.f.Blocks[1:]{if b.Term.Kind==IRBranch&&b.Term.Span==sp{
  if id!=0{return 0,t,false};id=b.ID;t=b.Term
 }}
 if id==0||q.branches[id]||len(t.Inputs)!=1||len(t.Targets)!=2||t.UseResultSlots||t.Targets[0]==t.Targets[1]||
  t.Targets[0]==0||int(t.Targets[0])>=len(q.f.Blocks)||t.Targets[1]==0||int(t.Targets[1])>=len(q.f.Blocks){return 0,t,false}
 q.branches[id]=true;return id,t,true
}
func(q *typedIRArchiveLexicalPhysical)jump(b,to IRBlockID,sp IRSpan)bool{
 if b==0||int(b)>=len(q.f.Blocks){return false};t:=q.f.Blocks[b].Term
 return t.Kind==IRJump&&t.Span==sp&&len(t.Inputs)==0&&len(t.Targets)==1&&t.Targets[0]==to&&!t.UseResultSlots
}
func(q *typedIRArchiveLexicalPhysical)setJoin(sp IRSpan,b IRBlockID)bool{
 if sp.File==0||b==0||int(b)>=len(q.f.Blocks)||q.joins[sp]!=0{return false};q.joins[sp]=b;return true
}
func(q *typedIRArchiveLexicalPhysical)expectJump(origin,target IRBlockID,sp IRSpan)bool{
 if origin==0||q.jumpOrigins[origin].target!=0||q.joins[sp]!=target||!q.jump(origin,target,sp){return false}
 q.jumpOrigins[origin]=typedIRArchiveLexicalJumpOrigin{target:target,span:sp};return true
}
func(q *typedIRArchiveLexicalPhysical)typedValue(expr ast.Expr,id IRValueID,context IRSpan,depth int)bool{
 if expr==nil||depth>64||id==0{return false};x:=ast.Unparen(expr)
 if old,ok:=q.values[id];ok{return old==x}
 point,ok:=q.point(id);if !ok{return false};op:=point.op;row:=q.f.Values[id]
 tv,ok:=q.info.Types[x];actual,want:=q.goType(row.Type),tv.Type;sp:=q.span(x)
 if !ok||!typedIRArchiveLexicalType(actual,true)||!typedIRArchiveLexicalType(want,true)||row.Span!=op.Span||sp.File==0||
  (!types.Identical(actual,want)&&(!irIsUntyped(want)||!types.AssignableTo(want,actual))){return false}
 if op.Op==IRConvert&&irIsUntyped(want)&&len(op.Inputs)==1&&len(op.Places)==0&&
  op.Type==row.Type&&(op.Span==sp||op.Span==context)&&q.before(op.Inputs[0],point.block,point.index){
  if !q.typedValue(x,op.Inputs[0],sp,depth+1)||!q.mark(point.block,point.index){return false};q.values[id]=x;return true
 }
 if op.Span!=sp||!q.mark(point.block,point.index){return false};q.values[id]=x
 if op.Op!=IRCall&&op.Type!=row.Type{return false}
 if tv.Value!=nil{
  return op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==tv.Value.Kind()&&op.Constant.ExactString()==tv.Value.ExactString()&&
   len(op.Inputs)==0&&len(op.Places)==0&&op.Symbol==0&&op.Callee==0
 }
 checkArgs:=func(args []ast.Expr,values []IRValueID)bool{
  if len(args)!=len(values)||!q.ordered(values,point.block,point.index){return false}
  for j,a:=range args{if !q.typedValue(a,values[j],sp,depth+1){return false}}
  return true
 }
 switch n:=x.(type){
 case *ast.Ident:
  v,ok:=q.info.Uses[n].(*types.Var)
  return ok&&op.Op==IRLoad&&len(op.Inputs)==0&&len(op.Places)==1&&q.whole(op.Places[0],q.slots[v],sp)
 case *ast.UnaryExpr:
  return op.Op==IRUnary&&op.Token==n.Op&&len(op.Places)==0&&checkArgs([]ast.Expr{n.X},op.Inputs)
 case *ast.BinaryExpr:
  if n.Op==token.LAND||n.Op==token.LOR{return q.logical(n,point,id,depth+1)}
  return op.Op==IRBinary&&op.Token==n.Op&&len(op.Places)==0&&checkArgs([]ast.Expr{n.X,n.Y},op.Inputs)
 case *ast.CallExpr:
  call,ok:=q.source.calls[n];if !ok||len(op.Places)!=0||op.Ellipsis||op.Spread{return false}
  if call.origin==nil{if op.Op!=IRLen{return false}}else if op.Op!=IRCall||op.Callee!=0||op.Symbol==0||int(op.Symbol)>=len(q.p.Symbols)||q.p.Symbols[op.Symbol].Object!=call.origin{return false}
  return checkArgs(n.Args,op.Inputs)
 case *ast.IndexExpr:
  if op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1{return false}
  pi:=op.Places[0];if pi==0||int(pi)>=len(q.f.Places){return false};pl:=q.f.Places[pi]
  if pl.ID!=pi||pl.Kind!=IRPlaceIndex||pl.Span!=sp||pl.Type!=row.Type||pl.Symbol!=0||pl.Parent!=0||pl.Base==0||pl.Index==0||len(pl.Field)!=0||
   !checkArgs([]ast.Expr{n.X,n.Index},[]IRValueID{pl.Base,pl.Index}){return false}
  q.places[pi]=true;q.receipt.StringIndexes=append(q.receipt.StringIndexes,q.site(point,id));return true
 case *ast.SliceExpr:
  if op.Op!=IRSliceView||len(op.Places)!=0||n.Slice3||n.Max!=nil{return false}
  args:=[]ast.Expr{n.X};mask:=uint8(0)
  for j,x:=range []ast.Expr{n.Low,n.High}{if x!=nil{mask|=1<<uint(j);args=append(args,x)}}
  if op.BoundMask!=mask||!checkArgs(args,op.Inputs){return false}
  q.receipt.StringViews=append(q.receipt.StringViews,q.site(point,id));return true
 }
 return false
}
func(q *typedIRArchiveLexicalPhysical)storeSlot(op IRInstr,slot IRSymbolID)bool{
 if op.Op!=IRStore||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(q.f.Places){return false}
 pl:=q.f.Places[op.Places[0]];return pl.Kind==IRPlaceSymbol&&pl.Symbol==slot
}
func(q *typedIRArchiveLexicalPhysical)stores(slot IRSymbolID)[]typedIRArchiveRootCutProducer{
 var stores []typedIRArchiveRootCutProducer
 for _,b:=range q.f.Blocks[1:]{for j,op:=range b.Instrs{if q.storeSlot(op,slot){stores=append(stores,typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j})}}}
 return stores
}
func(q *typedIRArchiveLexicalPhysical)declare(slot IRSymbolID,sp IRSpan)(typedIRArchiveRootCutProducer,bool){
 var a typedIRArchiveRootCutProducer
 for _,b:=range q.f.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRDeclare&&op.Symbol==slot{
  if a.block!=0||op.Span!=sp||op.Type!=q.p.Symbols[slot].Type||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0{return a,false}
  a=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
 }}}
 return a,a.block!=0&&q.mark(a.block,a.index)
}
func(q *typedIRArchiveLexicalPhysical)store(a typedIRArchiveRootCutProducer,slot IRSymbolID,sp,placeSpan IRSpan)bool{
 return a.block!=0&&a.op.Span==sp&&a.op.Op==IRStore&&a.op.Symbol==0&&a.op.Type==0&&len(a.op.Inputs)==1&&len(a.op.Results)==0&&
  len(a.op.Places)==1&&q.whole(a.op.Places[0],slot,placeSpan)&&q.before(a.op.Inputs[0],a.block,a.index)&&q.mark(a.block,a.index)
}
func(q *typedIRArchiveLexicalPhysical)logical(x *ast.BinaryExpr,joined typedIRArchiveRootCutProducer,id IRValueID,depth int)bool{
 sp:=q.span(x);op:=joined.op
 if op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1{return false}
 plID:=op.Places[0];if plID==0||int(plID)>=len(q.f.Places){return false}
 slot:=q.f.Places[plID].Symbol
 if !q.temps[slot]||q.usedTemps[slot]||q.p.Symbols[slot].Span!=sp||!q.whole(plID,slot,sp){return false};q.usedTemps[slot]=true
 branch,t,ok:=q.branch(x);if !ok{return false}
 rhs,skip:=t.Targets[0],t.Targets[1];if x.Op==token.LOR{rhs,skip=skip,rhs}
 done:=joined.block
 if skip!=rhs+1||done!=skip+1||!q.setJoin(sp,done)||!q.before(t.Inputs[0],branch,len(q.f.Blocks[branch].Instrs))||
  !q.typedValue(x.X,t.Inputs[0],sp,depth+1)||!q.jump(skip,done,sp){return false}
 var init,left,right typedIRArchiveRootCutProducer
 for _,a:=range q.stores(slot){
  if !q.store(a,slot,sp,sp){return false}
  switch{
  case a.block==branch:if init.block!=0{return false};init=a
  case a.block==skip:if left.block!=0{return false};left=a
  case q.reach(rhs,a.block)&&!q.reach(skip,a.block)&&q.jump(a.block,done,sp):if right.block!=0{return false};right=a
  default:return false
  }
 }
 if init.block==0||left.block==0||right.block==0{return false}
 d,ok:=q.declare(slot,sp);if !ok||d.block!=branch||d.index+2!=init.index{return false}
 zeroID:=init.op.Inputs[0];zero,ok:=q.point(zeroID)
 if !ok||zero.block!=branch||zero.index!=d.index+1||zero.op.Op!=IRZero||zero.op.Span!=sp||len(zero.op.Inputs)!=0||len(zero.op.Places)!=0||
  q.f.Values[zeroID].Type!=q.p.Symbols[slot].Type||zero.op.Type!=q.f.Values[zeroID].Type||q.f.Values[zeroID].Span!=zero.op.Span||!q.mark(zero.block,zero.index){return false}
 if _,exists:=q.values[zeroID];exists{return false};q.values[zeroID]=nil
 leftID:=left.op.Inputs[0]
 if leftID!=t.Inputs[0]{
  sample,ok:=q.point(leftID);if !ok||sample.block!=skip||sample.op.Op!=IRConvert||len(sample.op.Inputs)!=1||sample.op.Inputs[0]!=t.Inputs[0]||
   !q.typedValue(x.X,leftID,sp,depth+1){return false}
 }
 if !q.typedValue(x.Y,right.op.Inputs[0],sp,depth+1)||!q.region(x.Y,rhs,skip){return false}
 if !q.expectJump(skip,done,sp)||!q.expectJump(right.block,done,sp){return false}
 q.receipt.ShortCircuit=append(q.receipt.ShortCircuit,q.conditional(branch,t.Targets[0],t.Targets[1],done,sp))
 q.receipt.LogicalTemps=append(q.receipt.LogicalTemps,slot)
 return true
}
func(q *typedIRArchiveLexicalPhysical)assignment(a *ast.AssignStmt)bool{
 id,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);if !ok{return false}
 obj,ok:=q.info.ObjectOf(id).(*types.Var);if !ok{return false};slot:=q.slots[obj]
 sp:=q.span(a);var found typedIRArchiveRootCutProducer
 for _,p:=range q.stores(slot){if p.op.Span==sp{if found.block!=0{return false};found=p}}
 if !q.store(found,slot,sp,q.span(id))||!q.typedValue(a.Rhs[0],found.op.Inputs[0],sp,0){return false}
 if a.Tok==token.DEFINE{
  d,ok:=q.declare(slot,sp);if !ok||d.block!=found.block||d.index+1!=found.index||!q.before(found.op.Inputs[0],d.block,d.index){return false}
 }
 q.assignmentStores[a]=found;q.receipt.LocalWrites++;return true
}
func(q *typedIRArchiveLexicalPhysical)guardInitializer(a *ast.IfStmt)bool{
 if a.Init==nil{return true}
 init,ok:=a.Init.(*ast.AssignStmt);if !ok{return false};store,ok:=q.assignmentStores[init];if !ok{return false}
 sp:=q.span(a.Cond);if sp.File==0{return false};count:=0
 for _,b:=range q.f.Blocks[1:]{for i,op:=range b.Instrs{
  if op.Span.File==sp.File&&op.Span.Start>=sp.Start&&op.Span.End<=sp.End&&op.Span.End>op.Span.Start{
   count++;if !typedIRRootObservationProducerDominates(q.f,store,b.ID,i){return false}
  }
 }}
 return count>0
}
func(q *typedIRArchiveLexicalPhysical)guard(a *ast.IfStmt)bool{
 b,t,ok:=q.branch(a);if !ok{return false}
 yes,no:=t.Targets[0],t.Targets[1];done:=no+1;sp:=q.span(a)
 if no!=yes+1||!q.setJoin(sp,done)||!q.before(t.Inputs[0],b,len(q.f.Blocks[b].Instrs))||
  !q.typedValue(a.Cond,t.Inputs[0],sp,0)||!q.region(a.Body,yes,no){return false}
 if a.Else==nil{
  if len(q.f.Blocks[no].Instrs)!=0||!q.jump(no,done,sp){return false}
 }else if !q.region(a.Else,no,yes){return false}
 row:=q.conditional(b,yes,no,done,sp);q.guardSites[a]=row
 q.receipt.GuardBlocks=append(q.receipt.GuardBlocks,row);return true
}
func(q *typedIRArchiveLexicalPhysical)ret(a *ast.ReturnStmt)bool{
 sp:=q.span(a);var id IRBlockID;var t IRTerminator
 for _,b:=range q.f.Blocks[1:]{if b.Term.Kind==IRReturn&&b.Term.Span==sp{
  if id!=0{return false};id=b.ID;t=b.Term
 }}
 if id==0||q.returns[id]||t.UseResultSlots||len(t.Inputs)!=1||len(t.Targets)!=0||!q.before(t.Inputs[0],id,len(q.f.Blocks[id].Instrs))||
  !q.typedValue(a.Results[0],t.Inputs[0],sp,0){return false}
 q.returns[id]=true;q.receipt.ReturnBlocks=append(q.receipt.ReturnBlocks,id);return true
}
// Exact source sibling order, independent of the individual source
// operand and store samples. A statement may have branches that return,
// but a later sibling cannot run before any earlier operation that is
// actually reached on the same path. Its first common physical block is
// a checked unavoidable entry for the later sibling.
func(q *typedIRArchiveLexicalPhysical)statementLists()bool{
 type site struct{block IRBlockID;index int}
 inside:=func(outer,inner IRSpan)bool{return outer.File!=0&&outer.File==inner.File&&inner.Start>=outer.Start&&inner.End<=outer.End&&inner.End>inner.Start}
 for _,list:=range q.source.lists{
  groups:=make([][]site,len(list))
  for j,stmt:=range list{
   sp:=q.span(stmt)
   for _,b:=range q.f.Blocks[1:]{
    for i,op:=range b.Instrs{if inside(sp,op.Span){groups[j]=append(groups[j],site{b.ID,i})}}
    if (b.Term.Kind==IRBranch||b.Term.Kind==IRReturn||b.Term.Kind==IRJump)&&inside(sp,b.Term.Span){groups[j]=append(groups[j],site{b.ID,len(b.Instrs)})}
   }
   if len(groups[j])==0{return false}
  }
  for j:=0;j<len(groups);j++{
   earlier:=groups[j]
   // The ordinary lowerer emits one physical statement entry before
   // any nested arm blocks. Find it by actual dominance/reach, not ID.
   var entry site;found:=false
   for _,candidate:=range earlier{
    all:=true
    for _,other:=range earlier{
     if candidate.block==other.block{if candidate.index>other.index{all=false;break}}else if !q.reach(candidate.block,other.block)||q.reachAvoid(q.f.Entry,other.block,candidate.block){all=false;break}
    }
    if all{if found{return false};entry=candidate;found=true}
   }
   if !found{return false}
   for k:=j+1;k<len(groups);k++{for _,later:=range groups[k]{
    if entry.block==later.block{if entry.index>=later.index{return false}}else if !q.reach(entry.block,later.block)||q.reachAvoid(q.f.Entry,later.block,entry.block){return false}
    for _,old:=range earlier{
     if old.block==later.block{if old.index>=later.index{return false}}else if q.reach(later.block,old.block){return false}
    }
   }}
  }
 }
 return true
}
// Operand result dominance alone does not order effects nested in
// sibling operand trees. Direct calls, faultable string index/view,
// and the exact start/completion of a binary logical evaluation form
// the bounded effect roster. Branch/arm proofs already established
// which short-circuit effects may be skipped; no new operation is
// admitted and no panic implementation or provider is inferred here.
func(q *typedIRArchiveLexicalPhysical)nestedEffectOrder()bool{
 type effect struct{block IRBlockID;index int;span IRSpan}
 effects:=[]effect{};coordinates:=map[[2]int]bool{}
 add:=func(block IRBlockID,index int,sp IRSpan)bool{
  if block==0||int(block)>=len(q.f.Blocks)||index<0||index>len(q.f.Blocks[block].Instrs)||
   sp.File!=q.f.File||sp.End<=sp.Start||!q.reach(q.f.Entry,block){return false}
  key:=[2]int{int(block),index};if coordinates[key]{return false};coordinates[key]=true
  effects=append(effects,effect{block,index,sp});return true
 }
 spans:=map[IRSpan]*ast.CallExpr{}
 for call,row:=range q.source.calls{if row.origin!=nil{
  sp:=q.span(call);if sp.File==0||sp.End<=sp.Start||spans[sp]!=nil{return false};spans[sp]=call
 }}
 sites:=map[*ast.CallExpr]bool{}
 for _,b:=range q.f.Blocks[1:]{for i,op:=range b.Instrs{if op.Op==IRCall{
  call:=spans[op.Span];if call==nil||sites[call]||!add(b.ID,i,op.Span){return false};sites[call]=true
 }}}
 if len(sites)!=len(spans){return false}
 access:=func(rows []typedIRArchiveLexicalSite,kind IROp)bool{
  for _,row:=range rows{
   p,ok:=q.point(row.Value)
   if !ok||p.block!=row.Block||p.index!=row.Instruction||p.op.Op!=kind||!row.Source.Known||
    p.op.Span.Start!=row.Source.Start||p.op.Span.End!=row.Source.End||!add(p.block,p.index,p.op.Span){return false}
  }
  return true
 }
 if !access(q.receipt.StringIndexes,IRLoad)||!access(q.receipt.StringViews,IRSliceView){return false}
 for _,row:=range q.receipt.ShortCircuit{
  if row.Block==0||int(row.Block)>=len(q.f.Blocks)||row.Join==0||int(row.Join)>=len(q.f.Blocks){return false}
  b,join:=q.f.Blocks[row.Block],q.f.Blocks[row.Join];sp:=b.Term.Span
  if b.Term.Kind!=IRBranch||!q.branches[b.ID]||!row.Source.Known||sp.Start!=row.Source.Start||sp.End!=row.Source.End||
   !add(b.ID,len(b.Instrs),sp){return false}
  found:=false
  for j,op:=range join.Instrs{
   if op.Op!=IRLoad||op.Span!=sp||len(op.Results)!=1||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(q.f.Places){continue}
   pl:=q.f.Places[op.Places[0]]
   if !q.usedTemps[pl.Symbol]{continue}
   if found||!add(join.ID,j,sp){return false};found=true
  }
  if !found{return false}
 }
 inside:=func(outer,inner IRSpan)bool{return outer.File!=0&&outer.File==inner.File&&inner.Start>=outer.Start&&inner.End<=outer.End&&inner.End>inner.Start}
 check:=func(args []ast.Expr)bool{
  groups:=make([][]effect,len(args))
  for i,arg:=range args{if arg==nil{return false};sp:=q.span(arg)
   for _,site:=range effects{if inside(sp,site.span){groups[i]=append(groups[i],site)}}
  }
  for i,earlier:=range groups{for j:=i+1;j<len(groups);j++{for _,a:=range earlier{for _,b:=range groups[j]{
   if a.block==b.block{if a.index>=b.index{return false}}else if q.reach(b.block,a.block){return false}
  }}}}
  return true
 }
 good:=true;nodes:=0
 ast.Inspect(q.f.Body,func(n ast.Node)bool{
  if !good{return false};if n==nil{return true};nodes++;if nodes>4096{good=false;return false}
  var args []ast.Expr
  switch x:=n.(type){
  case *ast.BinaryExpr:args=[]ast.Expr{x.X,x.Y}
  case *ast.CallExpr:args=x.Args
  case *ast.IndexExpr:args=[]ast.Expr{x.X,x.Index}
  case *ast.SliceExpr:args=[]ast.Expr{x.X};if x.Low!=nil{args=append(args,x.Low)};if x.High!=nil{args=append(args,x.High)}
  }
  if len(args)>1&&!check(args){good=false}
  return good
 })
 return good
}
// The ordinary lowerer leaves its current block at an assignment's
// actual store, a nested if's exact join, or the last nested block
// statement; a return closes that block. Rejoin those independently
// validated source operations, not any jump merely bearing an arm span.
func(q *typedIRArchiveLexicalPhysical)armExit(stmt ast.Stmt)(IRBlockID,bool){
 switch a:=stmt.(type){
 case *ast.AssignStmt:
  site,ok:=q.assignmentStores[a];return site.block,ok&&site.block!=0
 case *ast.IfStmt:
  site,ok:=q.guardSites[a];return site.Join,ok&&site.Join!=0
 case *ast.BlockStmt:
  if len(a.List)==0{return 0,false};return q.armExit(a.List[len(a.List)-1])
 case *ast.ReturnStmt:
  sp:=q.span(a);var found IRBlockID
  for _,b:=range q.f.Blocks[1:]{if b.Term.Kind==IRReturn&&b.Term.Span==sp{
   if found!=0||!q.returns[b.ID]{return 0,false};found=b.ID
  }}
  return 0,found!=0
 }
 return 0,false
}
func(q *typedIRArchiveLexicalPhysical)guardArmJumps()bool{
 if len(q.guardSites)!=len(q.source.guards){return false}
 for _,a:=range q.source.guards{
  site,ok:=q.guardSites[a];if !ok{return false};sp:=q.span(a)
  yes,ok:=q.armExit(a.Body);if !ok||yes!=0&&!q.expectJump(yes,site.Join,sp){return false}
  no:=site.False
  if a.Else!=nil{no,ok=q.armExit(a.Else);if !ok{return false}}
  if no!=0&&!q.expectJump(no,site.Join,sp){return false}
 }
 return true
}
func typedIRArchiveVerifiedReadOnlyLexicalIR(p *IRProgram,f *IRFunction,source *typedIRArchiveReadOnlyLexicalSource,info *types.Info,points map[IRValueID]typedIRArchiveRootCutProducer)(*typedIRArchiveReadOnlyLexicalReceipt,error){
 fail:=func(reason string)(*typedIRArchiveReadOnlyLexicalReceipt,error){return nil,fmt.Errorf("unproved private receiverless lexical physical IR: %s",reason)}
 if p==nil||f==nil||source==nil||info==nil||!typedIRArchiveReadOnlyLexicalSignature(source.signature)||f.Receiver!=0||f.Closure!=0||f.InitOwner||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Params)!=source.signature.Params().Len()||len(f.Results)!=1||
  f.Signature==0||int(f.Signature)>=len(p.Types)||!types.Identical(p.Types[f.Signature].Go,source.signature)||len(f.Blocks)>129||len(f.Values)>1025||len(f.Places)>1025{return fail("bounded exact private lexical typed frame")}
 out:=&typedIRArchiveReadOnlyLexicalReceipt{LocalSymbols:[]IRSymbolID{},LogicalTemps:[]IRSymbolID{},GuardBlocks:[]typedIRArchiveLexicalConditional{},ShortCircuit:[]typedIRArchiveLexicalConditional{},
  StringIndexes:[]typedIRArchiveLexicalSite{},StringViews:[]typedIRArchiveLexicalSite{},ReturnBlocks:[]IRBlockID{},StockSourceSHA256:source.stock}
 q:=&typedIRArchiveLexicalPhysical{p:p,f:f,source:source,info:info,points:points,owned:map[IRSymbolID]bool{},slots:map[*types.Var]IRSymbolID{},temps:map[IRSymbolID]bool{},usedTemps:map[IRSymbolID]bool{},
  used:map[[2]int]bool{},values:map[IRValueID]ast.Expr{},places:map[IRPlaceID]bool{},assignmentStores:map[*ast.AssignStmt]typedIRArchiveRootCutProducer{},branches:map[IRBlockID]bool{},returns:map[IRBlockID]bool{},joins:map[IRSpan]IRBlockID{},guardSites:map[*ast.IfStmt]typedIRArchiveLexicalConditional{},jumpOrigins:map[IRBlockID]typedIRArchiveLexicalJumpOrigin{},receipt:out}
 claim:=func(id IRSymbolID,obj *types.Var,temporary bool)bool{
  if id==0||int(id)>=len(p.Symbols)||q.owned[id]{return false}
  s:=p.Symbols[id]
  if s.ID!=id||s.Package!=f.Package||s.Kind!=IRSymbolVar||s.Global||s.External||!typedIRArchiveLexicalType(q.goType(s.Type),true){return false}
  if temporary{if s.Object!=nil{return false};q.temps[id]=true}else{
   if obj==nil||s.Object!=obj||q.slots[obj]!=0||!types.Identical(q.goType(s.Type),obj.Type()){return false};q.slots[obj]=id
  }
  q.owned[id]=true;return true
 }
 for j,id:=range f.Params{if !claim(id,source.signature.Params().At(j),false){return fail("exact canonical lexical formal storage")}}
 for _,id:=range f.Locals{
  if id==0||int(id)>=len(p.Symbols){return fail("missing actual lexical local")}
  s:=p.Symbols[id]
  if s.Object==nil{if !claim(id,nil,true){return fail("different actual lexical temporary")};continue}
  obj,ok:=s.Object.(*types.Var);if !ok||source.locals[obj]==nil||!claim(id,obj,false){return fail("exact canonical checked lexical local storage")}
  out.LocalSymbols=append(out.LocalSymbols,id)
 }
 if len(out.LocalSymbols)!=len(source.locals){return fail("complete lexical local storage roster")}
 rid:=f.Results[0]
 if rid==0||int(rid)>=len(p.Symbols)||q.owned[rid]||p.Symbols[rid].ID!=rid||p.Symbols[rid].Package!=f.Package||p.Symbols[rid].Kind!=IRSymbolVar||p.Symbols[rid].Global||p.Symbols[rid].External||p.Symbols[rid].Object!=source.signature.Results().At(0)||!types.Identical(q.goType(p.Symbols[rid].Type),types.Typ[types.Bool]){return fail("different unnamed lexical boolean result")}
 for _,a:=range source.assigns{if !q.assignment(a){return fail("exact source lexical assignment/storage producer")}}
 for _,a:=range source.guards{if !q.guardInitializer(a){return fail("exact lexical initializer-before-condition chronology")};if !q.guard(a){return fail("exact source lexical guard condition/true-false edges")}}
 for _,a:=range source.returns{if !q.ret(a){return fail("exact source lexical return producer")}}
 if !q.guardArmJumps(){return fail("exact lexical source continuation jump origins")}
 if len(q.usedTemps)!=len(q.temps)||len(q.values)!=len(f.Values)-1||len(q.places)!=len(f.Places)-1{return fail("complete exact lexical expression/temporary/place custody")}
 instructions,jumps:=0,0
 for _,block:=range f.Blocks[1:]{
  instructions+=len(block.Instrs);t:=block.Term
  switch t.Kind{
  case IRBranch:if !q.branches[block.ID]{return fail("unproved lexical branch")}
  case IRReturn:if !q.returns[block.ID]{return fail("unproved lexical return")}
  case IRJump:
   origin,ok:=q.jumpOrigins[block.ID];if !ok||origin.target==0||q.joins[origin.span]!=origin.target||!q.jump(block.ID,origin.target,origin.span){return fail("exact lexical source continuation jump origins")};jumps++
  case IRUnreachable:if q.reach(f.Entry,block.ID)||len(t.Inputs)!=0||len(t.Targets)!=0||t.UseResultSlots{return fail("unproved lexical unreachable terminator")}
  default:return fail("unproved lexical terminator")
  }
 }
 if jumps!=len(q.jumpOrigins){return fail("exact lexical source continuation jump origins")}
 if len(q.used)!=instructions{return fail("complete exact lexical operation custody")}
 if !q.statementLists(){return fail("exact lexical sibling statement execution chronology")}
 if !q.nestedEffectOrder(){return fail("exact lexical sibling nested effect execution chronology")}
 out.CheckedExpressionValues=len(q.values)
 sort.Slice(out.LogicalTemps,func(i,j int)bool{return out.LogicalTemps[i]<out.LogicalTemps[j]})
 sort.Slice(out.ShortCircuit,func(i,j int)bool{return out.ShortCircuit[i].Block<out.ShortCircuit[j].Block})
 sort.Slice(out.StringIndexes,func(i,j int)bool{a,b:=out.StringIndexes[i],out.StringIndexes[j];return a.Block<b.Block||a.Block==b.Block&&a.Instruction<b.Instruction})
 sort.Slice(out.StringViews,func(i,j int)bool{a,b:=out.StringViews[i],out.StringViews[j];return a.Block<b.Block||a.Block==b.Block&&a.Instruction<b.Instruction})
 return out,nil
}
