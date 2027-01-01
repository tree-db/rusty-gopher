package compiler

// Private pointer-handle slot observation. Only readonly original pointer
// formals/receivers with exact field-base or nil-test samples. No carrier,
// emitter hook, optimizer, runtime change or product admission is installed.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

type rgPrivatePointerHandleUse struct {
 lexical *ast.Ident
 field *ast.SelectorExpr
 niltest *ast.BinaryExpr
 place IRPlaceID
 block IRBlockID
 row int
 value IRValueID
 deref,projection IRPlaceID
}
type rgPrivatePointerHandleProof struct {
 program *IRProgram
 binding *typedIRInstanceBindings
 frame *IRFunction
 source *Package
 slot IRSymbolID
 object *types.Var
 declaration *ast.Ident
 uses []rgPrivatePointerHandleUse
}

func rgPrivatePointerHandleScope(q *typedIRInterfacePlanner,s *preparedTypedIRStock,f *IRFunction)bool{
 if q==nil||q.program==nil||q.familyBindings==nil||q.inventoryPending||s==nil||q.stock!=s||
  s.program!=q.program||s.bindings!=q.familyBindings||!s.matches(q.program,q)||len(s.initializationActions())!=0{return false}
 p,b:=q.program,q.familyBindings
 e:=irRustEmitter{p:p,fn:f,interfaces:q}
 if !typedIRLocalErrorOrdinaryProfile(p,b)||!typedIRPlainScalarCommand(e)||
  p.exampleSourceProofMode||p.exampleSourceRoot!=nil||p.exampleCapture!=nil||
  p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||
  p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoFlags!=""||
  p.StockProfile.GoExperiment!=""||p.IntBits!=64||p.Compiler.heapProfileName!=""||p.Compiler.heapClasses!=""||
  b.Graph.constantEarlyReturnProgram!=p||!b.Graph.constantEarlyReturnOrdinaryGraph()||
  b.Graph.expanded!=len(b.Graph.instances){return false}
 for j,i:=range b.Graph.instances{if i==nil||i.ID!=IRInstanceID(j+1)||i.constantEarlyReturn!=nil{return false}}
 return f!=nil&&f.Symbol!=0&&int(f.Symbol)<len(p.Symbols)&&p.Function(f.Symbol)==f&&f.Instance!=0&&
  b.functions[f.Instance]==f.Symbol&&f.Closure==0&&!f.InitOwner&&f.ManualAdapter==0&&f.localResource==nil&&
  f.RangeDeferOwner==0&&b.RangeReturnOwner(f)==nil&&b.RangeBranchOwner(f)==nil&&
  len(f.Captures)==0&&len(f.CapturedCells)==0&&f.Decl!=nil&&f.Decl.Type!=nil&&f.Decl.Name!=nil&&
  f.Body!=nil&&f.Body==f.Decl.Body&&!e.functionHasDefer()&&e.memoryUsesPlaces()&&
  f.Entry!=0&&int(f.Entry)<len(f.Blocks)&&len(f.Blocks)<=128&&len(f.Places)<=8192&&len(f.Values)<=8192
}

func rgPrivatePointerHandleSource(q *typedIRInterfacePlanner,s *preparedTypedIRStock,f *IRFunction,slot IRSymbolID)(*rgPrivatePointerHandleProof,error){
 fail:=func(x string)(*rgPrivatePointerHandleProof,error){return nil,fmt.Errorf("private readonly pointer handle: %s",x)}
 if !rgPrivatePointerHandleScope(q,s,f){return fail("actual ordinary final checked frame")}
 p,b:=q.program,q.familyBindings
 if slot==0||int(slot)>=len(p.Symbols){return fail("actual slot")}
 i:=b.Graph.Instance(f.Instance)
 src:=p.SourcePackage(f.Package)
 if i==nil||i.ID!=f.Instance||i.External||i.InitOwner||len(i.Args)!=0||i.Origin==nil||i.Signature==nil||
  i.Decl!=f.Decl||src==nil||src.Info==nil||src.Type==nil||i.Package!=src||
  src.Info.Defs[f.Decl.Name]!=i.Origin||p.Symbols[f.Symbol].Object!=i.Origin||
  f.Signature==0||int(f.Signature)>=len(p.Types)||!types.Identical(p.Types[f.Signature].Go,i.Signature){return fail("actual original callable declaration")}
 sig,ok:=i.Origin.Type().(*types.Signature)
 if !ok||!types.Identical(sig,i.Signature)||sig.Params().Len()!=len(f.Params)||
  sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0||sig.RecvTypeParams()!=nil&&sig.RecvTypeParams().Len()!=0{return fail("actual nongeneric signature")}
 var object *types.Var
 var fields *ast.FieldList
 if slot==f.Receiver&&sig.Recv()!=nil&&i.Signature.Recv()==sig.Recv(){object=sig.Recv();fields=f.Decl.Recv}
 for ordinal,id:=range f.Params{if id==slot{
  if object!=nil||i.Signature.Params().At(ordinal)!=sig.Params().At(ordinal){return fail("distinct actual formal ordinal")}
  object=sig.Params().At(ordinal);fields=f.Decl.Type.Params
 }}
 row:=p.Symbols[slot]
 if object==nil||fields==nil||row.ID!=slot||row.Object!=object||row.Name!=object.Name()||
  row.Kind!=IRSymbolVar||row.Global||row.External||row.Package!=f.Package||b.locals[f.Instance][object]!=slot||
  row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].ID!=row.Type||
  p.Types[row.Type].Kind!=IRTypePointer||!types.Identical(p.Types[row.Type].Go,object.Type()){return fail("checked pointer-handle formal, not pointee")}
 ptr,ok:=object.Type().(*types.Pointer)
 if !ok{return fail("ordinary pointer type")}
 named,ok:=ptr.Elem().(*types.Named)
 if !ok||named.Obj()==nil||named.Obj().Pkg()==nil||p.packageIDs[named.Obj().Pkg()]==0{return fail("local nominal record pointee")}
 record,ok:=named.Underlying().(*types.Struct)
 if !ok||record.NumFields()==0{return fail("ordinary local record layout")}
 e:=irRustEmitter{p:p,fn:f,interfaces:q}
 carrier,err:=e.rustType(row.Type)
 if err!=nil||!strings.HasPrefix(carrier,"crate::go_memory::Ptr<"){return fail("actual ordinary Ptr carrier")}
 var decl *ast.Ident
 matches:=0
 for _,field:=range fields.List{for _,id:=range field.Names{if src.Info.Defs[id]==object{
  if !types.Identical(src.Info.TypeOf(field.Type),object.Type()){return fail("actual formal source type")}
  matches++;decl=id
 }}}
 if matches!=1||decl==nil{return fail("unique actual formal source declaration")}
 result:=&rgPrivatePointerHandleProof{program:p,binding:b,frame:f,source:src,slot:slot,object:object,declaration:decl}
 // The source sample census excludes any use of the variable itself as
 // an escaping address, assignment target, method value, general call
 // argument, or capture. Only pointee field bases and nil tests qualify.
 sourceUses:=map[IRSpan]rgPrivatePointerHandleUse{}
 allowed:=map[*ast.Ident]bool{}
 sourceBad:=false
 add:=func(id *ast.Ident,field *ast.SelectorExpr,niltest *ast.BinaryExpr){
  sp:=p.SpanNode(id)
  if allowed[id]||sp.File!=f.File||sp.Start>=sp.End||sourceUses[sp].lexical!=nil{sourceBad=true;return}
  allowed[id]=true;sourceUses[sp]=rgPrivatePointerHandleUse{lexical:id,field:field,niltest:niltest}
 }
 ast.Inspect(f.Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.FuncLit,*ast.DeferStmt:sourceBad=true;return false
  case *ast.RangeStmt:if b.Graph.RangeClosure(f.Instance,x)!=nil{sourceBad=true;return false}
  case *ast.SelectorExpr:
   id,ok:=x.X.(*ast.Ident)
   if !ok||src.Info.Uses[id]!=object{return true}
   sel:=src.Info.Selections[x]
   if sel==nil||sel.Kind()!=types.FieldVal||!sel.Indirect()||!types.Identical(sel.Recv(),ptr)||
    len(sel.Index())!=1||sel.Index()[0]<0||sel.Index()[0]>=record.NumFields()||
    sel.Obj()!=record.Field(sel.Index()[0])||record.Field(sel.Index()[0]).Embedded()||
    src.Info.Uses[x.Sel]!=sel.Obj(){sourceBad=true;return true}
   add(id,x,nil)
  case *ast.BinaryExpr:
   if x.Op!=token.EQL&&x.Op!=token.NEQ{return true}
   a,aok:=x.X.(*ast.Ident);z,zok:=x.Y.(*ast.Ident)
   if !aok||!zok{return true}
   if src.Info.Uses[a]==object&&src.Info.Uses[z]==types.Universe.Lookup("nil"){add(a,nil,x)}
   if src.Info.Uses[z]==object&&src.Info.Uses[a]==types.Universe.Lookup("nil"){add(z,nil,x)}
  }
  return true
 })
 count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&src.Info.Uses[id]==object{count++;if !allowed[id]{sourceBad=true}}
  return true
 })
 if sourceBad||count==0||count!=len(sourceUses){return fail("complete readonly lexical field/nil use census")}
 // Prove no other function or live group owns this actual storage.
 for _,other:=range p.Functions{
  if other==nil{return fail("actual whole function graph")}
  occurrences:=0
  if other.Receiver==slot{occurrences++}
  for _,id:=range other.Params{if id==slot{occurrences++}}
  if other==f&&occurrences!=1||other!=f&&occurrences!=0{return fail("unique frame formal")}
  for _,group:=range [][]IRSymbolID{other.Results,other.Locals,other.Captures,other.CapturedCells}{
   for _,id:=range group{if id==slot{return fail("pointer slot is live/captured in another role")}}
  }
  for j,place:=range other.Places[1:]{
   if place.ID!=IRPlaceID(j+1)||other!=f&&place.Symbol==slot{return fail("actual complete place roster")}
  }
  for j,block:=range other.Blocks[1:]{
   if block.ID!=IRBlockID(j+1){return fail("actual complete block roster")}
   for _,op:=range block.Instrs{if op.Symbol==slot{return fail("direct symbol mutation/use")}}
  }
 }
 slots:=map[IRPlaceID]IRSpan{}
 for _,pl:=range f.Places[1:]{if pl.Symbol==slot{
  if pl.Kind!=IRPlaceSymbol||pl.Type!=row.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
   sourceUses[pl.Span].lexical==nil{return fail("unique readonly source symbol place")}
  slots[pl.ID]=pl.Span
 }}
 if len(slots)!=count{return fail("complete source place census")}
 for _,pl:=range f.Places[1:]{if _,ok:=slots[pl.Parent];ok{return fail("slot projected or addressable rather than sampled")}}
 usedPlaces:=map[IRPlaceID]bool{}
 usedSource:=map[IRSpan]bool{}
 sampled:=map[IRValueID]bool{}
 for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{for _,pid:=range op.Places{
  sp,yes:=slots[pid];if !yes{continue}
  if usedPlaces[pid]||usedSource[sp]||op.Op!=IRLoad||len(op.Places)!=1||len(op.Inputs)!=0||len(op.Results)!=1||
   op.Type!=row.Type||op.Span!=sp||op.Symbol!=0||op.Callee!=0||op.Closure!=0||op.Instance!=0{return fail("slot access not one ordered sampled load")}
  value:=op.Results[0]
  if value==0||int(value)>=len(f.Values)||sampled[value]||f.Values[value].ID!=value||f.Values[value].Type!=row.Type||
   f.Values[value].Span!=sp{return fail("actual pointer sample SSA")}
  usedPlaces[pid]=true;usedSource[sp]=true;sampled[value]=true
  u:=sourceUses[sp];u.place=pid;u.block=block.ID;u.row=at;u.value=value
  // Count ALL uses of the sampled pointer, not just call operands.
  uses,defs:=0,0
  for _,pl:=range f.Places[1:]{
   if pl.Index==value{uses++;return fail("pointer sample used as index")}
   if pl.Base!=value{continue}
   uses++
   if u.field==nil||pl.Kind!=IRPlaceDeref||pl.Parent!=0||pl.Symbol!=0||pl.Index!=0||len(pl.Field)!=0||
    pl.Span!=p.SpanNode(u.field)||pl.Type==0||int(pl.Type)>=len(p.Types)||
    !types.Identical(p.Types[pl.Type].Go,ptr.Elem()){return fail("actual pointer sample dereference")}
   u.deref=pl.ID
   children:=0
   sel:=src.Info.Selections[u.field]
   for _,child:=range f.Places[1:]{if child.Parent==pl.ID{
    children++
    if child.Kind!=IRPlaceField||child.Base!=0||child.Index!=0||child.Symbol!=0||len(child.Field)!=1||
     child.Field[0]!=sel.Index()[0]||child.Span!=pl.Span||child.Type==0||int(child.Type)>=len(p.Types)||
     !types.Identical(p.Types[child.Type].Go,sel.Obj().Type()){return fail("actual source field projection of sampled pointer")}
    u.projection=child.ID
   }}
   if children!=1{return fail("one direct source field child")}
  }
  for _,bb:=range f.Blocks[1:]{
   for _,id:=range bb.Term.Inputs{if id==value{uses++;return fail("pointer sample escaped through terminator")}}
   for j,x:=range bb.Instrs{
    for _,id:=range x.Results{if id==value{defs++}}
    if x.Callee==value{return fail("pointer sample used as function")}
    for _,case_:=range x.SelectCases{if case_.Channel==value||case_.Send==value{return fail("pointer sample used in select")}}
    for _,id:=range x.Inputs{if id==value{
     uses++
     if u.niltest==nil||x.Op!=IRIsNil||len(x.Inputs)!=1||len(x.Results)!=1||x.Token!=u.niltest.Op||
      x.Span!=p.SpanNode(u.niltest)||bb.ID!=block.ID||j<=at{return fail("pointer sample escapes or different nil comparison")}
    }}
   }
  }
  if defs!=1||uses!=1||u.field!=nil&&(u.deref==0||u.projection==0){return fail("exact independently sampled pointer use")}
  result.uses=append(result.uses,u)
 }}}
 if len(usedPlaces)!=count||len(usedSource)!=count||len(result.uses)!=count||verifyTypedIR(p)!=nil{return fail("complete physical/source readonly use seal")}
 return result,nil
}

func rgPrivatePointerHandleLoad(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner,*preparedTypedIRStock){
 t.Helper()
 dir:=t.TempDir()
 for path,data:=range map[string]string{"go.mod":"module example.test/immediate-method-bench\n\ngo 1.26.0\n","main.go":source}{
  if err:=os.WriteFile(filepath.Join(dir,path),[]byte(data),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil{t.Fatal("actual ordinary pointer source",err)}
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil||len(p.Compiler.files)!=0{t.Fatal("actual final pointer source graph",err)}
 return p,q,s
}

// Exact authored historical method benchmark, separate from result-slot proof.
const rgPrivatePointerHandleHistoricalSource="package main\n\ntype Counter struct {\n\tvalue int\n\tnext *Counter\n}\n\nfunc (c *Counter) bump() int {\n\tc.value++\n\treturn c.value\n}\n\nfunc (c *Counter) read() int {\n\tif c == nil {\n\t\treturn -1\n\t}\n\treturn c.value\n}\n\nfunc (c Counter) copyRead() int {\n\treturn c.value\n}\n\nfunc step(c *Counter) int {\n\treturn c.next.bump()\n}\n\nfunc relay(f func() int) int {\n\treturn f()\n}\n\nfunc main() {\n\tp := &Counter{value: 4}\n\tq := &Counter{value: 7}\n\tp.next = q\n\ta := p.bump()\n\tb := step(p)\n\tc := p.read()\n\tvar none *Counter\n\td := none.read()\n\told := p\n\tsaved := p.bump\n\tp = q\n\te := relay(saved)\n\tz := q.copyRead()\n\toriginal, current := old.value, p.value\n\tprintln(a, b, c, d, e, z, original, current)\n\tprintln(repeated(3), repeatedNil(3), repeatedRetained(3))\n}\n\nfunc repeated(n int) int {\n\tp := &Counter{value: 4}\n\tq := &Counter{value: 7}\n\tp.next = q\n\ttotal := 0\n\tfor i := 0; i < n; i++ {\n\t\ttotal += step(p)\n\t}\n\treturn total\n}\n\nfunc repeatedNil(n int) int {\n\tvar none *Counter\n\ttotal := 0\n\tfor i := 0; i < n; i++ {\n\t\ttotal += none.read()\n\t}\n\treturn total\n}\n\nfunc repeatedRetained(n int) int {\n\tp := &Counter{value: 4}\n\tq := &Counter{value: 7}\n\told := p\n\tsaved := p.bump\n\tp = q\n\ttotal := 0\n\tfor i := 0; i < n; i++ {\n\t\ttotal += saved()\n\t}\n\treturn total + old.value + p.value\n}\n"

func TestTypedIRPrivateReadonlyPointerHandleHistoricalMethod(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p,q,s:=rgPrivatePointerHandleLoad(t,rgPrivatePointerHandleHistoricalSource)
 want:=map[string]int{"bump":2,"step":1,"read":2}
 seen:=map[string]bool{}
 for _,f:=range p.Functions{
  if f.Decl==nil{continue}
  n,ok:=want[f.Decl.Name.Name];if !ok{continue}
  slot:=f.Receiver;if slot==0&&len(f.Params)==1{slot=f.Params[0]}
  got,err:=rgPrivatePointerHandleSource(q,s,f,slot)
  if err!=nil||got==nil||seen[f.Decl.Name.Name]||len(got.uses)!=n{t.Fatal("actual sampled historical pointer handle",f.Decl.Name.Name,err)}
  seen[f.Decl.Name.Name]=true
  em:=irRustEmitter{p:p,fn:f,interfaces:q}
  init,handled,e:=em.memorySlotInit(slot,em.local(slot))
  if e!=nil||!handled||init!="crate::go_memory::Place::new("+em.local(slot)+")"{t.Fatal("actual existing frame-local pointer cell",init,e)}
 }
 if len(seen)!=len(want)||len(p.Compiler.files)!=0{t.Fatal("whole actual historical hot frame census")}
}

func TestTypedIRPrivateReadonlyPointerHandleAdverse(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p,q,s:=rgPrivatePointerHandleLoad(t,`package main
type R struct{ n int }
func (r *R) get() int { return r.n }
func pair(c,d *R) int { return c.n+d.n }
func addressed(c *R) int { p:=&c; *p=&R{n:7}; return c.n }
func captured(c *R) int { f:=func() int{return c.n};return f() }
func retained(c *R) int { f:=c.get;return f() }
func rebound(c *R) int { c=&R{n:9};return c.n }
func main(){r:=&R{n:3};d:=&R{n:5};println(pair(r,d),addressed(r),captured(r),retained(r),rebound(r))}
`)
 var pair *IRFunction
 stopped:=map[string]bool{}
 negatives:=map[string]bool{"addressed":true,"captured":true,"retained":true,"rebound":true}
 for _,f:=range p.Functions{if f.Decl!=nil{
  name:=f.Decl.Name.Name
  if name=="pair"{pair=f}
  if negatives[name]{
   if len(f.Params)!=1{t.Fatal("actual negative formal")}
   if got,e:=rgPrivatePointerHandleSource(q,s,f,f.Params[0]);got!=nil||e==nil{t.Fatal("adverse source gained pointer-slot proof",name)}
   stopped[name]=true
  }
 }}
 if pair==nil||len(pair.Params)!=2||len(stopped)!=len(negatives){t.Fatal("actual selected adverse source roles")}
 a,e:=rgPrivatePointerHandleSource(q,s,pair,pair.Params[0])
 z,ze:=rgPrivatePointerHandleSource(q,s,pair,pair.Params[1])
 if e!=nil||ze!=nil||a==nil||z==nil||len(a.uses)!=1||len(z.uses)!=1||a.object==z.object{t.Fatal("actual two distinct same-type sampled formals",e,ze)}
 // Copy only the original source symbol location to the other pointer
 // slot, preserving its type, SSA value, span and all physical uses.
 slot:=&pair.Places[a.uses[0].place]
 old:=*slot;slot.Symbol=pair.Params[1]
 ordinary:=verifyTypedIR(p)
 copied,ce:=rgPrivatePointerHandleSource(q,s,pair,pair.Params[0])
 copied2,ce2:=rgPrivatePointerHandleSource(q,s,pair,pair.Params[1])
 *slot=old
 restored,re:=rgPrivatePointerHandleSource(q,s,pair,pair.Params[0])
 restored2,re2:=rgPrivatePointerHandleSource(q,s,pair,pair.Params[1])
 if ordinary!=nil||copied!=nil||ce==nil||copied2!=nil||ce2==nil||re!=nil||re2!=nil||
  !reflect.DeepEqual(a,restored)||!reflect.DeepEqual(z,restored2)||verifyTypedIR(p)!=nil||len(p.Compiler.files)!=0{
   t.Fatal("same-type copied base did not reject and restore",ordinary,ce,ce2,re,re2)
 }
}
