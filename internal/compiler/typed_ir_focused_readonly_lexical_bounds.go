package compiler

import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "sort"
)

// These contracts are explicit assumptions on caller-owned cuts, not
// provider installation. The selected SDK source chain is authenticated.
type typedIRLexicalCallerContract struct{
 Key string `json:"cut_key"`
 Guarantee string `json:"guarantee"`
 SourceSHA256 map[string]string `json:"source_sha256"`
 NeedsIndependentImplementation bool `json:"needs_independent_implementation"`
}
type typedIRLexicalSafeAccess struct{
 Site typedIRArchiveLexicalSite `json:"site"`
 BaseSymbol,BoundSymbol IRSymbolID
 Basis string
 Branch,Selected IRBlockID
 Condition typedIRArchiveLocalIRSpan
 Contract string
}
func typedIRLexicalContracts(rows map[string]typedIRSelectedListPackage,budget *typedIRArchiveFocusBudget,source *typedIRArchiveReadOnlyLexicalSource)([]typedIRLexicalCallerContract,error){
 type pin struct{owner,file,sha string;lo,hi int;body string}
 last:=[]pin{
 {"strings","strings.go","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",6452,6538,"fd48fd62af8597065188bdfb756720c091bc932a51ca91b95e3476767679d555"},
 {"internal/bytealg","lastindexbyte_generic.go","632273eb2537352d9c14c6f37bf531bf95ff98431e212a24ce3777f436331c2d",306,439,"f265422860643eb64334ef50d305c22175e81e27f1ee9ebbfe942b9d04fd5a4a"},
 }
 volume:=[]pin{
 {"path/filepath","path.go","eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a",15788,15865,"2f5dd3860ebb9464ec3e84f6343d4a715292727cc669e8071407c970b8263e7c"},
 {"internal/filepathlite","path.go","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223",5663,5748,"7614c64aa6728fe343cef72faa2912e84696ab482836b8cf4a3ebd8c3de80871"},
 {"internal/filepathlite","path.go","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223",4097,4223,"e7d633d38b1c685ee476d058b5d4e8978b77cd3cb8d78480effea217ed634c44"},
 {"internal/filepathlite","path_unix.go","91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af",885,934,"e6a42b2b17177c08e71a974c420696156db425f8d3989dbf0998d5ff6b2895fb"},
 {"internal/filepathlite","path_unix.go","91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af",289,339,"f92fe461710f498c3651d5e10e011968b13d622fd42904c82053adafb175edd7"},
 }
 used:=map[string]bool{}
 for _,row:=range source.calls{if row.origin!=nil&&row.origin.Pkg()!=nil{used[row.origin.Pkg().Path()+"#"+row.origin.Name()]=true}}
 out:=[]typedIRLexicalCallerContract{}
 cache:=map[string][]byte{}
 for _,item:=range []struct{key,guarantee string;pins []pin}{
 {"strings#LastIndexByte","-1 <= result < len(input), or -1 when empty",last},
 {"path/filepath#VolumeName","Linux: result is empty; in particular len(result) <= len(input)",volume},
 }{
  if !used[item.key]{continue}
  c:=typedIRLexicalCallerContract{Key:"go.func/v1:"+item.key,Guarantee:item.guarantee,SourceSHA256:map[string]string{},NeedsIndependentImplementation:true}
  for _,pin:=range item.pins{
   raw:=typedIRArchiveLexicalSDKSource(pin.owner,pin.file,pin.sha,rows,budget,cache)
   if len(raw)<pin.hi||budget.spendHash(pin.hi-pin.lo)!=nil||externalSHA(raw[pin.lo:pin.hi])!=pin.body{return nil,fmt.Errorf("different selected lexical caller contract %s",item.key)}
   c.SourceSHA256[fmt.Sprintf("%s/%s:%d:%d",pin.owner,pin.file,pin.lo,pin.hi)]=pin.body
  }
  out=append(out,c)
 }
 return out,nil
}
type typedIRLexicalBoundSample struct{
 slot IRSymbolID
 object *types.Var
 at typedIRArchiveRootCutProducer
}
type typedIRLexicalBoundsProof struct{
 q *typedIRArchiveLexicalPhysical
 receipt *typedIRArchiveReadOnlyLexicalReceipt
 nodes map[[2]int]ast.Node
 contracts map[string]bool
}
func (b *typedIRLexicalBoundsProof)node(s typedIRArchiveLocalIRSpan)ast.Node{return b.nodes[[2]int{s.Start,s.End}]}
func (b *typedIRLexicalBoundsProof)sample(x ast.Expr,id IRValueID)(typedIRLexicalBoundSample,bool){
 q:=b.q
 ident,ok:=ast.Unparen(x).(*ast.Ident);if !ok{return typedIRLexicalBoundSample{},false}
 obj,ok:=q.info.Uses[ident].(*types.Var);if !ok{return typedIRLexicalBoundSample{},false}
 a,ok:=q.point(id);if !ok||a.op.Op!=IRLoad||a.op.Span!=q.span(ident)||len(a.op.Places)!=1{return typedIRLexicalBoundSample{},false}
 pi:=a.op.Places[0];if pi==0||int(pi)>=len(q.f.Places){return typedIRLexicalBoundSample{},false}
 pl:=q.f.Places[pi];slot:=pl.Symbol
 if slot==0||int(slot)>=len(q.p.Symbols)||pl.Kind!=IRPlaceSymbol||q.p.Symbols[slot].Object!=obj||q.p.Symbols[slot].Global||q.p.Symbols[slot].External{return typedIRLexicalBoundSample{},false}
 return typedIRLexicalBoundSample{slot,obj,a},true
}
func (b *typedIRLexicalBoundsProof)along(a,z typedIRArchiveRootCutProducer)bool{
 if a.block==0||z.block==0{return false}
 if a.block==z.block{return a.index<z.index}
 return b.q.reach(a.block,z.block)
}
func (b *typedIRLexicalBoundsProof)stable(slot IRSymbolID,a,z typedIRArchiveRootCutProducer,dom bool)bool{
 q:=b.q
 if !b.along(a,z)||dom&&a.block!=z.block&&q.reachAvoid(q.f.Entry,z.block,a.block){return false}
 for _,block:=range q.f.Blocks[1:]{for j,op:=range block.Instrs{
  if !q.storeSlot(op,slot)&&!(op.Op==IRDeclare&&op.Symbol==slot){continue}
  w:=typedIRArchiveRootCutProducer{block:block.ID,index:j,op:op}
  if b.along(a,w)&&b.along(w,z){return false}
 }}
 return true
}
func (b *typedIRLexicalBoundsProof)edge(branch,selected,at IRBlockID)bool{
 q:=b.q
 if branch==0||selected==0||at==0||!q.reach(q.f.Entry,selected)||!q.reach(selected,at)||q.reachAvoid(q.f.Entry,at,selected){return false}
 count:=0
 for _,block:=range q.f.Blocks[1:]{for _,target:=range block.Term.Targets{if target==selected{if block.ID!=branch{return false};count++}}}
 return count==1
}
func typedIRLexicalInt(info *types.Info,x ast.Expr)(int64,bool){
 if x==nil{return 0,false};v:=info.Types[ast.Unparen(x)].Value
 if v==nil||v.Kind()!=constant.Int{return 0,false};return constant.Int64Val(v)
}
func (b *typedIRLexicalBoundsProof)fact(x ast.Expr,truth bool,s typedIRLexicalBoundSample,nonempty bool,branch IRBlockID)(bool){
 q:=b.q
 x=ast.Unparen(x)
 if u,ok:=x.(*ast.UnaryExpr);ok&&u.Op==token.NOT{return b.fact(u.X,!truth,s,nonempty,branch)}
 n,ok:=x.(*ast.BinaryExpr);if !ok{return false}
 if n.Op==token.LAND&&truth||n.Op==token.LOR&&!truth{return b.fact(n.X,truth,s,nonempty,branch)||b.fact(n.Y,truth,s,nonempty,branch)}
 // Only direct comparisons; the fresh complete source/IR proof already
 // verifies each actual operator, operand, branch and short-circuit.
 for side,v:=range []ast.Expr{n.X,n.Y}{
  id,ok:=ast.Unparen(v).(*ast.Ident);if !ok||q.info.Uses[id]!=s.object{continue}
  c:=n.Y;if side==1{c=n.X}
  op:=n.Op
  if side==1{switch op{case token.GTR:op=token.LSS;case token.GEQ:op=token.LEQ;case token.LSS:op=token.GTR;case token.LEQ:op=token.GEQ}}
  if !truth{switch op{case token.EQL:op=token.NEQ;case token.NEQ:op=token.EQL;case token.GTR:op=token.LEQ;case token.GEQ:op=token.LSS;case token.LSS:op=token.GEQ;case token.LEQ:op=token.GTR;default:continue}}
  if nonempty{tv:=q.info.Types[ast.Unparen(c)].Value;if op!=token.NEQ||tv==nil||tv.Kind()!=constant.String||constant.StringVal(tv)!=""{continue}
  }else{value,ok:=typedIRLexicalInt(q.info,c);if !ok||!(op==token.GEQ&&value>=0||op==token.GTR&&value>=-1){continue}}
  count:=0
  for _,p:=range q.points{
   if p.op.Op!=IRBinary||p.op.Span!=q.span(n)||len(p.op.Inputs)!=2{continue}
   actual,ok:=b.sample(v,p.op.Inputs[side])
   if ok&&actual.slot==s.slot&&b.stable(s.slot,actual.at,s.at,false)&&b.along(actual.at,typedIRArchiveRootCutProducer{block:branch,index:len(q.f.Blocks[branch].Instrs)}){count++}
  }
  if count==1{return true}
 }
 return false
}
func(b *typedIRLexicalBoundsProof)guard(s typedIRLexicalBoundSample,access typedIRArchiveRootCutProducer,nonempty bool)(typedIRArchiveLexicalConditional,IRBlockID,bool){
 for _,list:=range [][]typedIRArchiveLexicalConditional{b.receipt.GuardBlocks,b.receipt.ShortCircuit}{for _,c:=range list{
  var expr ast.Expr
  switch n:=b.node(c.Source).(type){case *ast.IfStmt:expr=n.Cond;case *ast.BinaryExpr:expr=n.X}
  if expr==nil{continue}
  for j,target:=range []IRBlockID{c.True,c.False}{
   if b.edge(c.Block,target,access.block)&&b.edge(c.Block,target,s.at.block)&&b.fact(expr,j==0,s,nonempty,c.Block){return c,target,true}
  }
 }}
 return typedIRArchiveLexicalConditional{},0,false
}
func(b *typedIRLexicalBoundsProof)origin(s,base typedIRLexicalBoundSample,key string)bool{
 q:=b.q
 a:=q.source.locals[s.object]
 if a==nil||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1||!b.contracts[key]{return false}
 call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok||len(call.Args)==0{return false}
 row,ok:=q.source.calls[call];if !ok||row.origin==nil||row.origin.Pkg()==nil||"go.func/v1:"+row.origin.Pkg().Path()+"#"+row.origin.Name()!=key{return false}
 count:=0
 for _,store:=range q.stores(s.slot){
  if store.op.Span!=q.span(a)||len(store.op.Inputs)!=1||!b.stable(s.slot,store,s.at,true){continue}
  p,ok:=q.point(store.op.Inputs[0]);if !ok||p.op.Op!=IRCall||p.op.Span!=q.span(call)||len(p.op.Inputs)!=len(call.Args){continue}
  first,ok:=b.sample(call.Args[0],p.op.Inputs[0])
  if ok&&first.slot==base.slot&&b.stable(base.slot,first.at,base.at,true){count++}
 }
 return count==1
}
func typedIRLexicalSafeAccesses(p *IRProgram,f *IRFunction,source *typedIRArchiveReadOnlyLexicalSource,info *types.Info,proof *typedIRArchiveReadOnlyLexicalReceipt,contracts []typedIRLexicalCallerContract)([]typedIRLexicalSafeAccess,error){
 q:=&typedIRArchiveLexicalPhysical{p:p,f:f,source:source,info:info,points:map[IRValueID]typedIRArchiveRootCutProducer{}}
 b:=&typedIRLexicalBoundsProof{q:q,receipt:proof,nodes:map[[2]int]ast.Node{},contracts:map[string]bool{}}
 for _,c:=range contracts{b.contracts[c.Key]=true}
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,id:=range op.Results{q.points[id]=typedIRArchiveRootCutProducer{block:block.ID,index:j,op:op}}}}
 ast.Inspect(f.Body,func(n ast.Node)bool{if n!=nil{sp:=p.SpanNode(n);key:=[2]int{sp.Start,sp.End}
  switch n.(type){case *ast.IfStmt,*ast.BinaryExpr,*ast.IndexExpr,*ast.SliceExpr:b.nodes[key]=n}
 };return true})
 out:=[]typedIRLexicalSafeAccess{}
 for _,group:=range [][]typedIRArchiveLexicalSite{proof.StringIndexes,proof.StringViews}{for _,site:=range group{
  fail:=func()([]typedIRLexicalSafeAccess,error){return nil,fmt.Errorf("unproved private lexical string access bound at %d:%d block %d instruction %d",site.Source.Start,site.Source.End,site.Block,site.Instruction)}
  at,ok:=q.point(site.Value);if !ok||at.block!=site.Block||at.index!=site.Instruction{return fail()}
  var baseExpr,boundExpr ast.Expr;var baseID,boundID IRValueID
  index:=false
  switch n:=b.node(site.Source).(type){
  case *ast.IndexExpr:
   if at.op.Op!=IRLoad||len(at.op.Places)!=1{return fail()};pl:=f.Places[at.op.Places[0]]
   baseExpr,boundExpr,baseID,boundID=n.X,n.Index,pl.Base,pl.Index;index=true
  case *ast.SliceExpr:
   if at.op.Op!=IRSliceView||len(at.op.Inputs)!=2||at.op.BoundMask!=1&&at.op.BoundMask!=2{return fail()}
   baseExpr=n.X;boundExpr=n.Low;if boundExpr==nil{boundExpr=n.High};baseID,boundID=at.op.Inputs[0],at.op.Inputs[1]
  default:return fail()
  }
  base,ok:=b.sample(baseExpr,baseID);if !ok{return fail()}
  res:=typedIRLexicalSafeAccess{Site:site,BaseSymbol:base.slot}
  if n,ok:=typedIRLexicalInt(info,boundExpr);ok&&n==0{
   res.Basis="constant_zero_slice_bound"
   if index{c,target,ok:=b.guard(base,at,true);if !ok{return fail()};res.Basis="nonempty_string_index_zero";res.Branch,res.Selected,res.Condition=c.Block,target,c.Source}
  }else{
   if index{return fail()}
   if call,ok:=ast.Unparen(boundExpr).(*ast.CallExpr);ok{
    id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||info.Uses[id]!=types.Universe.Lookup("len")||len(call.Args)!=1{return fail()}
    point,ok:=q.point(boundID);if !ok||point.op.Op!=IRLen||len(point.op.Inputs)!=1{return fail()}
    s,ok:=b.sample(call.Args[0],point.op.Inputs[0]);key:="go.func/v1:path/filepath#VolumeName"
    if !ok||!b.origin(s,base,key){return fail()};res.Basis="volume_prefix_length";res.BoundSymbol,res.Contract=s.slot,key
   }else{
    x,id:=boundExpr,boundID
    if add,ok:=ast.Unparen(x).(*ast.BinaryExpr);ok{
     n,ok:=typedIRLexicalInt(info,add.Y);point,found:=q.point(id)
     if add.Op!=token.ADD||!ok||n!=1||!found||point.op.Op!=IRBinary||len(point.op.Inputs)!=2{return fail()}
     x,id=add.X,point.op.Inputs[0]
    }
    s,ok:=b.sample(x,id);key:="go.func/v1:strings#LastIndexByte"
    if !ok||!b.origin(s,base,key){return fail()}
    c,target,ok:=b.guard(s,at,false);if !ok{return fail()}
    res.Basis="nonnegative_last_byte_position_or_successor";res.BoundSymbol,res.Contract=s.slot,key;res.Branch,res.Selected,res.Condition=c.Block,target,c.Source
   }
  }
  out=append(out,res)
 }}
 sort.Slice(out,func(i,j int)bool{a,z:=out[i].Site,out[j].Site;return a.Block<z.Block||a.Block==z.Block&&a.Instruction<z.Instruction})
 return out,nil
}
