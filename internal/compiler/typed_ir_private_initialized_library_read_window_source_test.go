package compiler

// Unhooked one read-only byte-window proof, paired with the private
// rgLibraryByteCheckedProof. No emitter/runtime hook or public authority.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

type rgRWTerm struct{ typ, key string; literal bool; number int64 }
func rgRWType(t types.Type)string{
 switch{
 case rgLibraryByteSlice(t):return "view"
 case types.Identical(t,types.Typ[types.Int]):return "int"
 case types.Identical(t,types.Typ[types.Byte]):return "byte"
 case types.Identical(t,types.Typ[types.UntypedInt]):return "untyped"
 case types.Identical(t,types.Typ[types.Bool]),types.Identical(t,types.Typ[types.UntypedBool]):return "bool"
 }
 panic("outside exact read-window scalar types")
}
func rgRWAtom(t,k string)rgRWTerm{return rgRWTerm{typ:t,key:k}}
func rgRWConst(t string,n int64)rgRWTerm{
 rgLibraryByteProofNeed(t=="int"||t=="untyped"||t=="byte"&&n>=0&&n<=255,"out-of-domain read-window constant")
 return rgRWTerm{t,fmt.Sprintf("#%d",n),true,n}
}
func (v rgRWTerm) str()string{rgLibraryByteProofNeed(v.typ!=""&&v.key!="","unbound symbolic value");return v.typ+":"+v.key}
func rgRWCast(v rgRWTerm,t string)rgRWTerm{
 if v.typ==t{return v}
 if v.literal&&v.typ=="untyped"&&(t=="int"||t=="byte"){return rgRWConst(t,v.number)}
 rgLibraryByteProofNeed(v.typ=="byte"&&t=="int","outside exact byte->int conversion")
 return rgRWAtom(t,"int("+v.str()+")")
}
func rgRWBin(op token.Token,a,b rgRWTerm,t string)rgRWTerm{
 if a.typ=="untyped"&&b.typ!="untyped"{a=rgRWCast(a,b.typ)}
 if b.typ=="untyped"&&a.typ!="untyped"{b=rgRWCast(b,a.typ)}
 rgLibraryByteProofNeed(a.typ==b.typ&&(a.typ=="int"||a.typ=="byte"||a.typ=="untyped"),"different binary operand types")
 switch op{
 case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:
  rgLibraryByteProofNeed(t=="bool","different comparison result")
 case token.ADD:
  rgLibraryByteProofNeed(t=="int"&&a.typ=="int"&&b.literal&&b.number==1,"not exact checked unit increment")
 default:panic("outside exact read-window binary operator")
 }
 return rgRWAtom(t,"("+a.str()+" "+op.String()+" "+b.str()+")")
}
type rgRWDecision struct{ term string; yes bool }
type rgRWPath struct{ decisions []rgRWDecision; yes bool }
type rgRWShape struct{
 p *IRProgram; f *IRFunction; src *Package; binding *typedIRInstanceBindings
 slice,start,index,sample,counter IRSymbolID
 zero,init,read *ast.AssignStmt
 loop *ast.ForStmt; cond *ast.BinaryExpr; length *ast.CallExpr; post *ast.IncDecStmt
 readExpr *ast.IndexExpr; test *ast.IfStmt
 early,final *ast.ReturnStmt; increment *ast.IncDecStmt
 symbols map[*types.Var]IRSymbolID
 params map[IRSymbolID]rgRWTerm
 nodes map[IRSpan][]ast.Node
 atoms map[IRSpan]rgRWTerm; shorts map[IRSpan]bool
 boolSlots map[IRSymbolID]bool
 paths []rgRWPath
}
func(x *rgRWShape) span(n ast.Node)IRSpan{return x.p.Span(x.f.File,n)}
func(x *rgRWShape) id(n ast.Expr,def bool)IRSymbolID{
 id,ok:=ast.Unparen(n).(*ast.Ident);rgLibraryByteProofNeed(ok,"expected actual checked identifier")
 var o types.Object
 if def{o=x.src.Info.Defs[id]}else{o=x.src.Info.Uses[id]}
 v,ok:=o.(*types.Var);rgLibraryByteProofNeed(ok&&x.symbols[v]!=0,"different actual checked local")
 return x.symbols[v]
}
func(x *rgRWShape) assign(n ast.Stmt)*ast.AssignStmt{
 a,ok:=n.(*ast.AssignStmt);rgLibraryByteProofNeed(ok&&a.Tok==token.DEFINE&&len(a.Lhs)==1&&len(a.Rhs)==1,"not one exact local declaration")
 return a
}
func(x *rgRWShape) lenExpr(n ast.Expr)*ast.CallExpr{
 c,ok:=ast.Unparen(n).(*ast.CallExpr);rgLibraryByteProofNeed(ok&&len(c.Args)==1&&!c.Ellipsis.IsValid(),"different len expression")
 id,ok:=ast.Unparen(c.Fun).(*ast.Ident);rgLibraryByteProofNeed(ok&&x.src.Info.Uses[id]==types.Universe.Lookup("len")&&x.id(c.Args[0],false)==x.slice,"different checked len object/operand")
 return c
}
func(x *rgRWShape) number(n ast.Expr)rgRWTerm{
 tv,ok:=x.src.Info.Types[n];rgLibraryByteProofNeed(ok&&tv.Value!=nil&&tv.Value.Kind()==constant.Int,"different exact source integer literal")
 v,ok:=constant.Int64Val(tv.Value);rgLibraryByteProofNeed(ok,"integer literal outside exact theorem")
 return rgRWConst(rgRWType(tv.Type),v)
}
func(x *rgRWShape) operand(n ast.Expr)rgRWTerm{
 n=ast.Unparen(n)
 switch a:=n.(type){
 case *ast.BasicLit:return x.number(a)
 case *ast.Ident:
  id:=x.id(a,false)
  if id==x.sample{return rgRWAtom("byte","sample")}
  t,ok:=x.params[id];rgLibraryByteProofNeed(ok&&t.typ=="int","different immutable scalar predicate formal")
  return t
 case *ast.CallExpr:
  rgLibraryByteProofNeed(len(a.Args)==1&&!a.Ellipsis.IsValid()&&x.src.Info.Types[a.Fun].IsType()&&types.Identical(x.src.Info.Types[a].Type,types.Typ[types.Int])&&x.id(a.Args[0],false)==x.sample,"different checked byte-to-int conversion")
  return rgRWCast(rgRWAtom("byte","sample"),"int")
 }
 panic("outside exact predicate operand")
}
func(x *rgRWShape) predicate(n ast.Expr)[]rgRWPath{
 a,ok:=ast.Unparen(n).(*ast.BinaryExpr);rgLibraryByteProofNeed(ok,"not actual binary predicate")
 sp:=x.span(a)
 if a.Op==token.LAND||a.Op==token.LOR{
  rgLibraryByteProofNeed(!x.shorts[sp],"duplicate actual short-circuit span");x.shorts[sp]=true
  left,right:=x.predicate(a.X),x.predicate(a.Y);var out []rgRWPath
  for _,l:=range left{
   if a.Op==token.LAND&&!l.yes||a.Op==token.LOR&&l.yes{out=append(out,l);continue}
   for _,r:=range right{out=append(out,rgRWPath{append(append([]rgRWDecision(nil),l.decisions...),r.decisions...),r.yes})}
  }
  rgLibraryByteProofNeed(len(out)>0&&len(out)<=16,"too many exact predicate paths")
  return out
 }
 switch a.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:panic("different comparison predicate")}
 t:=rgRWBin(a.Op,x.operand(a.X),x.operand(a.Y),rgRWType(x.src.Info.Types[a].Type))
 for _,old:=range x.atoms{rgLibraryByteProofNeed(old.str()!=t.str(),"source-distinct duplicate atomic term")}
 rgLibraryByteProofNeed(x.atoms[sp].typ=="","duplicate atomic source span");x.atoms[sp]=t
 return []rgRWPath{{[]rgRWDecision{{t.str(),false}},false},{[]rgRWDecision{{t.str(),true}},true}}
}
func rgRWSource(p *IRProgram,l *typedIRInitializedLibraryPlan,f *IRFunction,byteFormal int)*rgRWShape{
 x:=&rgRWShape{p:p,f:f,src:l.owner,binding:l.bindings,symbols:map[*types.Var]IRSymbolID{},params:map[IRSymbolID]rgRWTerm{},nodes:map[IRSpan][]ast.Node{},atoms:map[IRSpan]rgRWTerm{},shorts:map[IRSpan]bool{},boolSlots:map[IRSymbolID]bool{}}
 rgLibraryByteProofNeed(byteFormal>=0&&byteFormal<len(f.Params)&&len(f.Results)==1&&types.Identical(rgLibraryByteType(p,rgLibraryByteSymbol(p,f.Results[0]).Type),types.Typ[types.Int]),"different actual int-result window frame")
 x.slice=f.Params[byteFormal]
 for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{
  for _,id:=range group{
   s:=rgLibraryByteSymbol(p,id);if s.Object==nil{continue}
   v,ok:=s.Object.(*types.Var);rgLibraryByteProofNeed(ok&&x.symbols[v]==0&&x.binding.locals[f.Instance][v]==id,"different actual local/source binding");x.symbols[v]=id
  }
 }
 bp:=prepareTypedIRSharedBoolTemps(p,l.planner)
 for id:=range bp.slots[f]{x.boolSlots[id]=true}
 ast.Inspect(f.Decl.Body,func(n ast.Node)bool{if n!=nil{sp:=x.span(n);x.nodes[sp]=append(x.nodes[sp],n)};return true})
 body:=f.Body.List;rgLibraryByteProofNeed(len(body)==2||len(body)==3,"different exact source loop body")
 if len(body)==3{
  x.zero=x.assign(body[0]);x.counter=x.id(x.zero.Lhs[0],true);n:=x.number(x.zero.Rhs[0])
  rgLibraryByteProofNeed(n.literal&&n.number==0&&rgRWType(rgLibraryByteType(p,rgLibraryByteSymbol(p,x.counter).Type))=="int","different actual zero counter")
  body=body[1:]
 }
 var ok bool
 x.loop,ok=body[0].(*ast.ForStmt);rgLibraryByteProofNeed(ok&&x.loop.Init!=nil&&x.loop.Cond!=nil&&x.loop.Post!=nil&&len(x.loop.Body.List)==2,"different exact source loop")
 x.init=x.assign(x.loop.Init);x.index=x.id(x.init.Lhs[0],true);x.start=x.id(x.init.Rhs[0],false)
 rgLibraryByteProofNeed(rgRWType(rgLibraryByteType(p,rgLibraryByteSymbol(p,x.index).Type))=="int"&&x.index!=x.start,"different source induction")
 for j,id:=range f.Params{
  ty:=rgRWType(rgLibraryByteType(p,rgLibraryByteSymbol(p,id).Type))
  if id==x.slice{rgLibraryByteProofNeed(ty=="view","different byte formal");x.params[id]=rgRWAtom(ty,"view");continue}
  rgLibraryByteProofNeed(ty=="int","outside scalar parameter scope")
  if id==x.start{x.params[id]=rgRWAtom(ty,"start")}else{x.params[id]=rgRWAtom(ty,fmt.Sprintf("arg%d",j))}
 }
 rgLibraryByteProofNeed(x.params[x.start]==rgRWAtom("int","start"),"different actual start formal")
 x.cond,ok=ast.Unparen(x.loop.Cond).(*ast.BinaryExpr);rgLibraryByteProofNeed(ok&&x.cond.Op==token.LSS&&x.id(x.cond.X,false)==x.index,"different induction condition")
 x.length=x.lenExpr(x.cond.Y)
 x.post,ok=x.loop.Post.(*ast.IncDecStmt);rgLibraryByteProofNeed(ok&&x.post.Tok==token.INC&&x.id(x.post.X,false)==x.index,"different source unit latch")
 x.read=x.assign(x.loop.Body.List[0]);x.sample=x.id(x.read.Lhs[0],true)
 x.readExpr,ok=ast.Unparen(x.read.Rhs[0]).(*ast.IndexExpr)
 rgLibraryByteProofNeed(ok&&x.id(x.readExpr.X,false)==x.slice&&x.id(x.readExpr.Index,false)==x.index&&rgRWType(rgLibraryByteType(p,rgLibraryByteSymbol(p,x.sample).Type))=="byte","different actual sole sampled byte")
 x.test,ok=x.loop.Body.List[1].(*ast.IfStmt);rgLibraryByteProofNeed(ok&&x.test.Init==nil&&x.test.Else==nil&&len(x.test.Body.List)==1,"different exact predicate branch")
 x.paths=x.predicate(x.test.Cond)
 x.final,ok=body[1].(*ast.ReturnStmt);rgLibraryByteProofNeed(ok&&len(x.final.Results)==1,"different final result")
 if x.counter==0{
  x.early,ok=x.test.Body.List[0].(*ast.ReturnStmt)
  rgLibraryByteProofNeed(ok&&len(x.early.Results)==1&&x.id(x.early.Results[0],false)==x.index,"different early return")
  x.lenExpr(x.final.Results[0])
 }else{
  x.increment,ok=x.test.Body.List[0].(*ast.IncDecStmt)
  rgLibraryByteProofNeed(ok&&x.increment.Tok==token.INC&&x.id(x.increment.X,false)==x.counter&&x.id(x.final.Results[0],false)==x.counter,"different count update/return")
 }
 rgLibraryByteProofNeed(x.sample!=x.index&&x.sample!=x.counter&&x.index!=x.counter,"different local symbol roles")
 return x
}

type rgRWState struct{
 slots map[IRSymbolID]rgRWTerm; values map[IRValueID]rgRWTerm
 known map[string]bool; path []rgRWDecision; seen map[IRBlockID]bool
 stores,decls map[IRSymbolID]int
 loads map[struct{id IRSymbolID; span IRSpan}]bool
 induction []string
 reads int
}
func rgRWCopy[K comparable,V any](m map[K]V)map[K]V{z:=map[K]V{};for k,v:=range m{z[k]=v};return z}
func(s rgRWState)copy()rgRWState{return rgRWState{rgRWCopy(s.slots),rgRWCopy(s.values),rgRWCopy(s.known),append([]rgRWDecision(nil),s.path...),rgRWCopy(s.seen),rgRWCopy(s.stores),rgRWCopy(s.decls),rgRWCopy(s.loads),append([]string(nil),s.induction...),s.reads}}
func(x *rgRWShape) initial()rgRWState{return rgRWState{slots:rgRWCopy(x.params),values:map[IRValueID]rgRWTerm{},known:map[string]bool{},seen:map[IRBlockID]bool{},stores:map[IRSymbolID]int{},decls:map[IRSymbolID]int{},loads:map[struct{id IRSymbolID; span IRSpan}]bool{}}}
func(x *rgRWShape) assignSpan(id IRSymbolID,sp IRSpan,decl bool)bool{
 switch{
 case id==x.index:
  if decl{return sp==x.span(x.init)||sp==x.span(x.loop)}
  return sp==x.span(x.init)||sp==x.span(x.loop)||sp==x.span(x.post)
 case id==x.sample:return sp==x.span(x.read)
 case id!=0&&id==x.counter:
  if decl{return sp==x.span(x.zero)}
  return sp==x.span(x.zero)||sp==x.span(x.increment)
 }
 return x.boolSlots[id]&&x.shorts[sp]
}
func(x *rgRWShape) loadSpan(id IRSymbolID,sp IRSpan)bool{
 if x.boolSlots[id]{return x.shorts[sp]}
 for _,n:=range x.nodes[sp]{
  if i,ok:=n.(*ast.Ident);ok{if v,ok:=x.src.Info.Uses[i].(*types.Var);ok&&x.symbols[v]==id{return true}}
 }
 return id==x.index&&(sp==x.span(x.loop)||sp==x.span(x.post))||id!=0&&id==x.counter&&sp==x.span(x.increment)
}
func(x *rgRWShape) value(s *rgRWState,id IRValueID)rgRWTerm{
 a,ok:=s.values[id];rgLibraryByteProofNeed(ok&&a.typ==rgRWType(rgLibraryByteType(x.p,rgLibraryByteValue(x.f,id).Type)),"different actual SSA value")
 return a
}
func(x *rgRWShape) inductionEvent(s *rgRWState,op string,sp IRSpan){
 role:=""
 switch{
 case sp==x.span(x.init):role="init"
 case sp==x.span(x.loop):role="fresh"
 case sp==x.span(x.cond.X):role="cond"
 case sp==x.span(x.readExpr.Index):role="index"
 case sp==x.span(x.post):role="post"
 case x.early!=nil&&sp==x.span(x.early.Results[0]):role="early"
 }
 rgLibraryByteProofNeed(role!="","different actual induction source event")
 s.induction=append(s.induction,op+":"+role)
}
func(x *rgRWShape) header()rgRWTerm{return rgRWBin(token.LSS,rgRWAtom("int","i"),rgRWAtom("int","len"),"bool")}
func(x *rgRWShape) nextIndex()rgRWTerm{return rgRWBin(token.ADD,rgRWAtom("int","i"),rgRWConst("int",1),"int")}
func(x *rgRWShape) nextCounter()rgRWTerm{return rgRWBin(token.ADD,rgRWAtom("int","counter"),rgRWConst("int",1),"int")}
func(x *rgRWShape) row(s *rgRWState,r IRInstr){
 get:=func(i int)rgRWTerm{rgLibraryByteProofNeed(i>=0&&i<len(r.Inputs),"missing actual scalar operand");return x.value(s,r.Inputs[i])}
 put:=func(v rgRWTerm){rgLibraryByteProofNeed(len(r.Results)==1&&v.typ==rgRWType(rgLibraryByteType(x.p,rgLibraryByteValue(x.f,r.Results[0]).Type)),"different actual SSA result");s.values[r.Results[0]]=v}
 switch r.Op{
 case IRDeclare:
  rgLibraryByteProofNeed(x.assignSpan(r.Symbol,r.Span,true),"different actual declaration source")
  s.decls[r.Symbol]++;if r.Symbol==x.index{x.inductionEvent(s,"declare",r.Span)};delete(s.slots,r.Symbol)
 case IRStore:
  p:=rgLibraryBytePlace(x.f,r.Places[0]);v:=get(0)
  rgLibraryByteProofNeed(p.Kind==IRPlaceSymbol&&x.assignSpan(p.Symbol,r.Span,false)&&v.typ==rgRWType(rgLibraryByteType(x.p,p.Type)),"different actual local store")
  if x.boolSlots[p.Symbol]{
   // Actual shared short-circuit owner: one declaration, stock zero
   // initialization, then exactly one selected left/right term Store.
   rgLibraryByteProofNeed(s.decls[p.Symbol]==1&&((s.stores[p.Symbol]==0&&v==rgRWAtom("bool","zero"))||(s.stores[p.Symbol]==1&&v.typ=="bool"&&v!=rgRWAtom("bool","zero"))),"different actual short-circuit store chronology")
  }
  s.stores[p.Symbol]++;if p.Symbol==x.index{x.inductionEvent(s,"store",r.Span)};s.slots[p.Symbol]=v
 case IRLoad:
  p:=rgLibraryBytePlace(x.f,r.Places[0])
  if p.Kind==IRPlaceIndex{
   rgLibraryByteProofNeed(p.Span==x.span(x.readExpr)&&r.Span==p.Span&&x.value(s,p.Base)==rgRWAtom("view","view")&&x.value(s,p.Index)==rgRWAtom("int","i"),"different actual ordered source byte sample")
   s.reads++;rgLibraryByteProofNeed(s.reads==1,"extra actual backing read");put(rgRWAtom("byte","sample"))
  }else{
   v,ok:=s.slots[p.Symbol];k:=struct{id IRSymbolID;span IRSpan}{p.Symbol,r.Span}
   rgLibraryByteProofNeed(p.Kind==IRPlaceSymbol&&ok&&x.loadSpan(p.Symbol,r.Span)&&!s.loads[k],"unbound or duplicate actual local source sample")
   if x.boolSlots[p.Symbol]{rgLibraryByteProofNeed(s.stores[p.Symbol]==2&&v!=rgRWAtom("bool","zero"),"joined bool load before selected value")}
   s.loads[k]=true;if p.Symbol==x.index{x.inductionEvent(s,"load",r.Span)};put(v)
  }
 case IRLen:
  rgLibraryByteProofNeed(get(0)==rgRWAtom("view","view")&&(r.Span==x.span(x.length)||x.counter==0&&r.Span==x.span(ast.Unparen(x.final.Results[0]))),"different exact visible length sample")
  put(rgRWAtom("int","len"))
 case IRZero:
  rgLibraryByteProofNeed(x.shorts[r.Span]&&len(r.Results)==1&&types.Identical(rgLibraryByteType(x.p,rgLibraryByteValue(x.f,r.Results[0]).Type),types.Typ[types.UntypedBool]),"different actual checked short-circuit initial zero")
  put(rgRWAtom("bool","zero"))
 case IRConst:
  rgLibraryByteProofNeed(r.Constant!=nil&&r.Constant.Kind()==constant.Int,"outside integer literal")
  n,ok:=constant.Int64Val(r.Constant);rgLibraryByteProofNeed(ok,"different integer value")
  ty:=rgRWType(rgLibraryByteType(x.p,rgLibraryByteValue(x.f,r.Results[0]).Type));valid:=false
  for _,z:=range x.nodes[r.Span]{if a,ok:=z.(*ast.BasicLit);ok&&x.number(a).number==n{valid=true}}
  if n==1&&(r.Span==x.span(x.post)||x.increment!=nil&&r.Span==x.span(x.increment)){valid=true}
  rgLibraryByteProofNeed(valid,"different exact constant source");put(rgRWConst(ty,n))
 case IRConvert:
  v:=get(0);ty:=rgRWType(rgLibraryByteType(x.p,rgLibraryByteValue(x.f,r.Results[0]).Type));valid:=false
  for _,z:=range x.nodes[r.Span]{
   if a,ok:=z.(*ast.BasicLit);ok&&v.literal&&x.number(a).number==v.number{valid=true}
   if a,ok:=z.(*ast.CallExpr);ok&&x.src.Info.Types[a.Fun].IsType()&&v==rgRWAtom("byte","sample")&&ty=="int"{valid=true}
  }
  rgLibraryByteProofNeed(valid&&v.typ!=ty,"different actual conversion source");put(rgRWCast(v,ty))
 case IRBinary:
  a,b:=get(0),get(1);ty:=rgRWType(rgLibraryByteType(x.p,rgLibraryByteValue(x.f,r.Results[0]).Type))
  result:=rgRWBin(r.Token,a,b,ty)
  switch{
  case r.Span==x.span(x.cond):
   rgLibraryByteProofNeed(result==x.header()&&types.Identical(rgLibraryByteType(x.p,rgLibraryByteValue(x.f,r.Results[0]).Type),x.src.Info.Types[x.cond].Type),"different physical induction bound/type")
  case x.atoms[r.Span].typ!="":
   checked:=false
   for _,n:=range x.nodes[r.Span]{if q,ok:=n.(*ast.BinaryExpr);ok&&q.Op==r.Token&&types.Identical(rgLibraryByteType(x.p,rgLibraryByteValue(x.f,r.Results[0]).Type),x.src.Info.Types[q].Type){checked=true}}
   rgLibraryByteProofNeed(checked&&result==x.atoms[r.Span],"different actual typed predicate operands/type")
  case r.Span==x.span(x.post):rgLibraryByteProofNeed(result==x.nextIndex(),"different actual induction latch")
  case x.increment!=nil&&r.Span==x.span(x.increment):rgLibraryByteProofNeed(result==x.nextCounter(),"different actual count transition")
  default:panic("different physical binary source")
  }
  put(result)
 default:panic("outside exact actual read-window row")
 }
}
type rgRWExit struct{ s rgRWState; back bool; span IRSpan; result rgRWTerm }
type rgRWProof struct{
 frame *IRFunction
 program *IRProgram
 library *typedIRInitializedLibraryPlan
 binding *typedIRInstanceBindings
 source *ast.FuncDecl
 sourceBytes []byte
 symbol IRSymbolID
 instance IRInstanceID
 slice,start,index,sample,counter IRSymbolID
 signature IRTypeID
 params,results,locals []IRSymbolID
 values []IRValue
 places []IRPlace
 physical []IRBlock
 predicatePaths []rgRWPath
 physicalBinaryRows map[IRSpan]int
 reads,paths,blocks int
 emissionAuthority bool
}
func rgRWSeal(x *rgRWShape,rows map[IRSpan]int,reads,paths,blocks int)*rgRWProof{
 f:=x.f
 witness:=&rgRWProof{frame:f,program:x.p,library:nil,binding:x.binding,source:f.Decl,
  sourceBytes:append([]byte(nil),x.p.Files[f.File].Source...),symbol:f.Symbol,instance:f.Instance,
  slice:x.slice,start:x.start,index:x.index,sample:x.sample,counter:x.counter,signature:f.Signature,
  params:append([]IRSymbolID(nil),f.Params...),results:append([]IRSymbolID(nil),f.Results...),locals:append([]IRSymbolID(nil),f.Locals...),
  values:append([]IRValue(nil),f.Values...),places:append([]IRPlace(nil),f.Places...),
  physical:append([]IRBlock(nil),f.Blocks...),physicalBinaryRows:rgRWCopy(rows),reads:reads,paths:paths,blocks:blocks}
 for i:=range witness.places{witness.places[i].Field=append([]int(nil),f.Places[i].Field...)}
 for i,b:=range f.Blocks{
  c:=&witness.physical[i]
  c.Term.Inputs=append([]IRValueID(nil),b.Term.Inputs...);c.Term.Targets=append([]IRBlockID(nil),b.Term.Targets...)
  c.Instrs=append([]IRInstr(nil),b.Instrs...)
  for j,r:=range b.Instrs{
   z:=&c.Instrs[j];z.Results=append([]IRValueID(nil),r.Results...);z.Inputs=append([]IRValueID(nil),r.Inputs...);z.Places=append([]IRPlaceID(nil),r.Places...)
   // The already checked scope forbids every other slice-shaped operand.
   rgLibraryByteProofNeed(len(r.FieldPath)+len(r.CompositeKeys)+len(r.SelectCases)==0,"different hidden physical witness")
  }
 }
 for _,p:=range x.paths{witness.predicatePaths=append(witness.predicatePaths,rgRWPath{append([]rgRWDecision(nil),p.decisions...),p.yes})}
 return witness
}
func rgRWPhysical(x *rgRWShape)*rgRWProof{
 f:=x.f;rgLibraryByteProofNeed(f.Entry!=0&&len(f.Blocks)<=64&&len(f.Values)<=512,"different bounded CFG")
 var header IRBlockID;readRows:=0;defs,uses:=map[IRValueID]int{},map[IRValueID]int{};binaryRows:=map[IRSpan]int{}
 for _,p:=range f.Places[1:]{if p.Base!=0{uses[p.Base]++};if p.Index!=0{uses[p.Index]++}}
 for _,b:=range f.Blocks[1:]{
  for _,r:=range b.Instrs{
   for _,v:=range r.Results{defs[v]++};for _,v:=range r.Inputs{uses[v]++}
   if r.Op==IRBinary{binaryRows[r.Span]++;if r.Span==x.span(x.cond){rgLibraryByteProofNeed(header==0,"duplicate actual header");header=b.ID}}
   if r.Op==IRLoad&&rgLibraryBytePlace(f,r.Places[0]).Kind==IRPlaceIndex{readRows++}
  }
  for _,v:=range b.Term.Inputs{uses[v]++}
 }
 rgLibraryByteProofNeed(header!=0&&header!=f.Entry&&readRows==1,"missing actual unique header/read site")
 expectedBinary:=map[IRSpan]bool{x.span(x.cond):true,x.span(x.post):true}
 for sp:=range x.atoms{rgLibraryByteProofNeed(!expectedBinary[sp],"actual predicate overlaps induction source");expectedBinary[sp]=true}
 if x.increment!=nil{sp:=x.span(x.increment);rgLibraryByteProofNeed(!expectedBinary[sp],"actual counter overlaps another source row");expectedBinary[sp]=true}
 rgLibraryByteProofNeed(len(binaryRows)==len(expectedBinary),"different complete physical binary source census")
 for sp:=range expectedBinary{rgLibraryByteProofNeed(binaryRows[sp]==1,"missing or duplicate exact physical binary source row")}
 for _,v:=range f.Values[1:]{rgLibraryByteProofNeed(defs[v.ID]==1&&uses[v.ID]>0,"unjoined actual physical value use")}
 block:=func(id IRBlockID)*IRBlock{rgLibraryByteProofNeed(id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id,"invalid actual CFG edge");return &f.Blocks[id]}
 visited:=map[IRBlockID]bool{}
 pre:=x.initial();id:=f.Entry
 for id!=header{
  rgLibraryByteProofNeed(!pre.seen[id]&&len(pre.seen)<64,"cycle before header")
  pre.seen[id]=true;visited[id]=true;b:=block(id)
  for _,r:=range b.Instrs{x.row(&pre,r)}
  rgLibraryByteProofNeed(pre.reads==0&&b.Term.Kind==IRJump&&len(b.Term.Targets)==1&&len(b.Term.Inputs)==0,"unexpected actual preheader control")
  id=b.Term.Targets[0]
 }
 rgLibraryByteProofNeed(pre.slots[x.index]==rgRWAtom("int","start")&&pre.stores[x.index]==1&&pre.decls[x.index]==1&&reflect.DeepEqual(pre.induction,[]string{"declare:init","store:init"}),"different exact induction seed")
 if x.counter!=0{rgLibraryByteProofNeed(pre.slots[x.counter]==rgRWConst("int",0)&&pre.stores[x.counter]==1&&pre.decls[x.counter]==1,"different actual zero counter")}
 rgLibraryByteProofNeed(len(pre.stores)==1+rgRWBoolInt(x.counter!=0)&&len(pre.decls)==len(pre.stores),"extra actual preheader mutation")
 start:=x.initial();start.slots[x.index]=rgRWAtom("int","i")
 if x.counter!=0{start.slots[x.counter]=rgRWAtom("int","counter")}
 var exits []rgRWExit
 var walk func(IRBlockID,rgRWState)
 walk=func(id IRBlockID,s rgRWState){
  rgLibraryByteProofNeed(len(exits)<32&&len(s.seen)<64,"outside bounded actual iteration")
  if id==header&&len(s.seen)>0{exits=append(exits,rgRWExit{s,true,IRSpan{},rgRWTerm{}});return}
  rgLibraryByteProofNeed(!s.seen[id],"unproved internal cycle")
  s.seen[id]=true;visited[id]=true;b:=block(id)
  for _,r:=range b.Instrs{x.row(&s,r)}
  t:=b.Term
  switch t.Kind{
  case IRJump:
   rgLibraryByteProofNeed(len(t.Targets)==1&&len(t.Inputs)==0,"different actual jump");walk(t.Targets[0],s)
  case IRBranch:
   rgLibraryByteProofNeed(len(t.Targets)==2&&len(t.Inputs)==1,"different actual branch")
   v:=x.value(&s,t.Inputs[0]);rgLibraryByteProofNeed(v.typ=="bool","different actual branch condition")
   if id==header{rgLibraryByteProofNeed(t.Span==x.span(x.loop)&&v==x.header(),"different actual header decision")}else{rgLibraryByteProofNeed(t.Span==x.span(x.test)||x.shorts[t.Span],"different actual branch source")}
   key:=v.str()
   if yes,ok:=s.known[key];ok{j:=1;if yes{j=0};walk(t.Targets[j],s);return}
   for j,yes:=range []bool{true,false}{a:=s.copy();a.known[key]=yes;a.path=append(a.path,rgRWDecision{key,yes});walk(t.Targets[j],a)}
  case IRReturn:
   rgLibraryByteProofNeed(len(t.Inputs)==1&&len(t.Targets)==0&&!t.UseResultSlots,"different actual int return")
   exits=append(exits,rgRWExit{s,false,t.Span,x.value(&s,t.Inputs[0])})
  default:panic("outside actual iteration terminal")
  }
 }
 walk(header,start)
 final:=rgRWAtom("int","len");if x.counter!=0{final=rgRWAtom("int","counter")}
 seen:=map[int]bool{}
 for _,e:=range exits{
  s:=e.s;rgLibraryByteProofNeed(len(s.path)>0&&s.path[0].term==x.header().str(),"different actual header path")
  if !s.path[0].yes{
   rgLibraryByteProofNeed(!seen[-1]&&len(s.path)==1&&!e.back&&e.span==x.span(x.final)&&e.result==final&&s.reads==0&&len(s.stores)+len(s.decls)==0&&reflect.DeepEqual(s.induction,[]string{"load:cond"}),"different exact header-false no-read exit");seen[-1]=true;continue
  }
  rgLibraryByteProofNeed(s.reads==1&&s.stores[x.sample]==1&&s.decls[x.sample]==1,"different actual ordered byte sample storage")
  matched:=-1
  for i,p:=range x.paths{if reflect.DeepEqual(s.path[1:],p.decisions){rgLibraryByteProofNeed(matched<0,"ambiguous actual predicate path");matched=i}}
  rgLibraryByteProofNeed(matched>=0&&!seen[matched],"different actual short-circuit decision path");seen[matched]=true;yes:=x.paths[matched].yes
  for id,n:=range s.stores{if x.boolSlots[id]{rgLibraryByteProofNeed(n==2&&s.decls[id]==1,"different actual short-circuit cell chronology")}}
  for id,n:=range s.decls{if x.boolSlots[id]{rgLibraryByteProofNeed(n==1&&s.stores[id]==2,"unjoined actual short-circuit cell")}}
  if x.counter==0&&yes{
   rgLibraryByteProofNeed(!e.back&&e.span==x.span(x.early)&&e.result==rgRWAtom("int","i")&&s.stores[x.index]==0&&s.decls[x.index]==0&&reflect.DeepEqual(s.induction,[]string{"load:cond","load:index","load:early"}),"different ordered early result")
  }else{
   // Actual source Go1.22 declaration loop copy-through then unit post.
   rgLibraryByteProofNeed(e.back&&s.slots[x.index]==x.nextIndex()&&s.stores[x.index]==2&&s.decls[x.index]==1&&reflect.DeepEqual(s.induction,[]string{"load:cond","load:index","load:fresh","declare:fresh","store:fresh","load:post","store:post"}),"different actual induction copy-through/backedge")
   if x.counter!=0{want:=rgRWAtom("int","counter");if yes{want=x.nextCounter()};rgLibraryByteProofNeed(s.slots[x.counter]==want&&s.stores[x.counter]==rgRWBoolInt(yes)&&s.decls[x.counter]==0,"different conditional count transition")}
  }
 }
 rgLibraryByteProofNeed(len(seen)==len(x.paths)+1,"incomplete actual source branch path census")
 for _,b:=range f.Blocks[1:]{if !visited[b.ID]{rgLibraryByteProofNeed(b.Term.Kind==IRUnreachable&&len(b.Instrs)==0&&len(b.Term.Inputs)+len(b.Term.Targets)==0,"unjoined actual effect block")}}
 return rgRWSeal(x,binaryRows,readRows,len(exits),len(visited))
}
func rgRWBoolInt(x bool)int{if x{return 1};return 0}
func rgPrivateInitializedReadWindow(p *IRProgram,l *typedIRInitializedLibraryPlan)(proof *rgRWProof,err error){
 defer func(){if r:=recover();r!=nil{proof=nil;err=fmt.Errorf("unhooked read-only window: %v",r)}}()
 base,e:=rgLibraryByteCheckedProof(p,l);rgLibraryByteProofNeed(base!=nil&&e==nil,"actual base byte-input library check")
 var owner *IRFunction;count:=0
 for f:=range base.frames{ast.Inspect(f.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.ForStmt);ok{owner=f;count++};return true})}
 rgLibraryByteProofNeed(count==1&&owner!=nil,"not one actual checked source loop")
 x:=rgRWSource(p,l,owner,base.frames[owner].byteFormal)
 proof=rgRWPhysical(x);proof.library=l
 rgLibraryByteProofNeed(proof!=nil&&!proof.emissionAuthority&&p.checkSourceSnapshot()==nil&&verifyTypedIR(p)==nil&&l.recheck(p,l.planner)==nil&&len(p.Compiler.files)==0,"changed actual unhooked source/graph")
 return proof,nil
}

const rgRWCountSource=`package lib
func CountAboveFrom(data []byte,start int,floor int) int {
 total:=0
 for i:=start;i<len(data);i++ {
  c:=data[i]
  if int(c)>=floor && c!=255 {total++}
 }
 return total
}
`
const rgRWExitSource=`//go:build purego

package lib
func FirstHigh(min int,payload []byte) int {
 if min<0 {min=0}
 return seek(payload,min)
}
func seek(data []byte,start int) int {
 for i:=start;i<len(data);i++ {
  c:=data[i]
  if c==0 || c>=240 {return i}
 }
 return len(data)
}
`
const rgRWBadEager=`package lib
func F(b []byte,start int) int {
 for i:=start;i<len(b);i++ {
  if b[i]==0{return i}
  if b[i+1]==0{return i+1}
 }
 return len(b)
}
`
const rgRWBadInduction=`package lib
func F(b []byte,start int) int {
 for i:=start;i<len(b);i++ {
  c:=b[i]
  if c==0 || c>=240 {return i}
  i++
 }
 return len(b)
}
`
func TestTypedIRPrivateInitializedLibraryReadWindowProof(t *testing.T){
 for _,c:=range []struct{name,flags,source,export string}{{"count","",rgRWCountSource,"CountAboveFrom"},{"early-exit-forwarded","-tags=purego",rgRWExitSource,"FirstHigh"}}{
  t.Run(c.name,func(t *testing.T){
   t.Setenv("GOFLAGS",c.flags);p,l:=rgLibraryByteFixture(t,c.source,[]string{c.export})
   proof,e:=rgPrivateInitializedReadWindow(p,l)
   if e!=nil||proof==nil||proof.emissionAuthority||proof.reads!=1||proof.paths!=4||proof.blocks<5||len(p.Compiler.files)!=0{t.Fatal("actual unhooked read-only window proof",e)}
   if e=emitTypedIRInitializedLibrary(p,l.planner,l);e!=nil{t.Fatal("unchanged existing ordinary library emission",e)}
   if string(p.Compiler.files["src/go_memory.rs"])!=genericMemoryRuntime||!strings.Contains(string(p.Compiler.files["src/lib.rs"]),"pub fn copy_in_"+c.export+"("){t.Fatal("changed existing public/runtime owner")}
   index:=false;for path,raw:=range p.Compiler.files{if strings.HasPrefix(path,"src/go/")&&strings.HasSuffix(path,".rs"){index=index||strings.Contains(string(raw),".index_place(")}}
   if !index{t.Fatal("unhooked proof removed existing indexed fallback")}
  })
 }
}
func TestTypedIRPrivateInitializedLibraryReadWindowAdverse(t *testing.T){
 t.Setenv("GOFLAGS","")
 for _,src:=range []string{rgRWBadEager,rgRWBadInduction}{
  p,l:=rgLibraryByteFixture(t,src,[]string{"F"})
  if x,e:=rgPrivateInitializedReadWindow(p,l);x!=nil||e==nil{t.Fatal("different original source gained read-window proof")}
  if e:=emitTypedIRInitializedLibrary(p,l.planner,l);e!=nil{t.Fatal("changed ordinary fallback",e)}
 }
 p,l:=rgLibraryByteFixture(t,rgRWCountSource,[]string{"CountAboveFrom"})
 old,e:=rgPrivateInitializedReadWindow(p,l);if old==nil||e!=nil{t.Fatal("actual copied-control baseline",e)}
 base,be:=rgLibraryByteCheckedProof(p,l);if base==nil||be!=nil{t.Fatal("actual copied-control source receipt",be)}
 shape:=rgRWSource(p,l,old.frame,base.frames[old.frame].byteFormal)
 refuse:=func(){if x,e:=rgPrivateInitializedReadWindow(p,l);x!=nil||e==nil{t.Fatal("changed actual physical loop admitted")}}
 bound,latch,branch,operands:=false,false,false,false
 for j:=range old.frame.Blocks{b:=&old.frame.Blocks[j]
  for k:=range b.Instrs{r:=&b.Instrs[k]
   if !bound&&r.Op==IRBinary&&r.Token==token.LSS&&r.Span==shape.span(shape.cond){r.Token=token.LEQ;refuse();r.Token=token.LSS;bound=true}
   if !latch&&r.Op==IRBinary&&r.Token==token.ADD&&r.Span==shape.span(shape.post){r.Token=token.SUB;refuse();r.Token=token.ADD;latch=true}
   if !operands&&r.Op==IRBinary&&r.Token==token.GEQ&&len(r.Inputs)==2&&old.frame.Values[r.Inputs[0]].Type==old.frame.Values[r.Inputs[1]].Type{r.Inputs[0],r.Inputs[1]=r.Inputs[1],r.Inputs[0];refuse();r.Inputs[0],r.Inputs[1]=r.Inputs[1],r.Inputs[0];operands=true}
  }
  if !branch&&b.Term.Kind==IRBranch&&len(b.Term.Targets)==2&&b.Term.Span==shape.span(shape.loop){b.Term.Targets[0],b.Term.Targets[1]=b.Term.Targets[1],b.Term.Targets[0];refuse();b.Term.Targets[0],b.Term.Targets[1]=b.Term.Targets[1],b.Term.Targets[0];branch=true}
 }
 if !bound||!latch||!branch||!operands{t.Fatal("missing actual copied physical controls")}
 if x,e:=rgPrivateInitializedReadWindow(p,l);x==nil||e!=nil||!reflect.DeepEqual(x,old)||len(p.Compiler.files)!=0{t.Fatal("restored actual checked proof",e)}
}

// Original immutable selected purego donor: exact two checked Go files from
// tree-db/treedb 61a5c818d9ffc582ad7506829b007cb99d73ee4f.
// The isolated module below is a test harness, not the original module or
// full checkout; source bytes remain exact. These names are test roots only.
const rgRWOriginalScannerGeneric=`//go:build (!amd64 && !arm64) || purego || noasm

package jsonsimd

// ScanStringEnd scans b starting at start (inside a JSON string, after the
// opening '"') and returns the index of the first byte equal to '"', '\\', or
// < 0x20, or len(b) if none is found.
func ScanStringEnd(b []byte, start int) int {
	if start < 0 {
		start = 0
	}
	if start >= len(b) {
		return len(b)
	}
	return scanStringEndScalar(b, start)
}
`
const rgRWOriginalScannerScalar=`package jsonsimd

// scanStringEndScalar is the scalar reference implementation of ScanStringEnd.
// It scans b starting at start and returns the index of the first byte that is
// '"', '\\', or < 0x20, or len(b) if none is found.
func scanStringEndScalar(b []byte, start int) int {
	for i := start; i < len(b); i++ {
		c := b[i]
		if c == '"' || c == '\\' || c < 0x20 {
			return i
		}
	}
	return len(b)
}
`

func TestTypedIRPrivateInitializedLibraryOriginalScannerReadWindowProof(t *testing.T){
 t.Setenv("GOFLAGS","-tags=purego")
 root:=t.TempDir()
 if e:=os.Mkdir(filepath.Join(root,"lib"),0700);e!=nil{t.Fatal(e)}
 for path,source:=range map[string]string{
  "go.mod":"module example.invalid/libraryscannerproof\n\ngo 1.26\n",
  "lib/scan_generic.go":rgRWOriginalScannerGeneric,
  "lib/scan_scalar.go":rgRWOriginalScannerScalar,
 }{
  if e:=os.WriteFile(filepath.Join(root,filepath.FromSlash(path)),[]byte(source),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(root,"./lib","omit");if e!=nil||p==nil{t.Fatal("actual checked original selected scanner sources",e)}
 l,e:=prepareTypedIRInitializedLibrary(p,nil,nil,[]string{"ScanStringEnd"});if e!=nil||l==nil{t.Fatal("actual original selected public scanner root",e)}
 selected:=map[string]int{}
 for _,id:=range p.Packages[1].Files{selected[string(p.Files[id].Source)]++}
 if len(selected)!=2||selected[rgRWOriginalScannerGeneric]!=1||selected[rgRWOriginalScannerScalar]!=1{t.Fatal("different selected original source bytes")}
 proof,e:=rgPrivateInitializedReadWindow(p,l)
 if e!=nil||proof==nil||proof.emissionAuthority||proof.reads!=1||proof.paths!=5||proof.blocks<5||
  len(proof.predicatePaths)!=4||len(proof.physicalBinaryRows)!=5||string(proof.sourceBytes)!=rgRWOriginalScannerScalar||len(p.Compiler.files)!=0{
  t.Fatal("actual unhooked original nested rune-OR read-window proof",e)
 }
 // Four ordered OR outcomes: first character, second character, third byte
 // comparison, or no match. Preserve the exact typed source decisions.
 yes,decisions:=0,0
 for _,path:=range proof.predicatePaths{if path.yes{yes++};decisions+=len(path.decisions)}
 if yes!=3||decisions!=9{t.Fatal("different original nested short-circuit source grammar")}
 if e=emitTypedIRInitializedLibrary(p,l.planner,l);e!=nil{t.Fatal("existing original library emitter",e)}
 if string(p.Compiler.files["src/go_memory.rs"])!=genericMemoryRuntime||!strings.Contains(string(p.Compiler.files["src/lib.rs"]),"pub fn copy_in_ScanStringEnd("){t.Fatal("different original ordinary public/runtime owner")}
 index:=false;for path,raw:=range p.Compiler.files{if strings.HasPrefix(path,"src/go/")&&strings.HasSuffix(path,".rs"){index=index||strings.Contains(string(raw),".index_place(")}}
 if !index{t.Fatal("unhooked original proof removed existing indexed fallback")}
}
