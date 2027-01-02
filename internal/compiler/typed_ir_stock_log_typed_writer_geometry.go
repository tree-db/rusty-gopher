package compiler

// Private uncompiled selected-source geometry helper. This does not register
// a provider, emit a format, or authorize any user logger/source operation.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

type typedIRLogSelectedOutputGeometry struct {
 constructor, setOutput, output, write *types.Func
 logger, writer *types.TypeName
 outField *types.Var
}

func observeTypedIRLogSelectedOutputGeometry(checked *types.Package, info *types.Info, file *ast.File, deps map[string]*types.Package) (typedIRLogSelectedOutputGeometry,error) {
 bad:=func(reason string)(typedIRLogSelectedOutputGeometry,error){return typedIRLogSelectedOutputGeometry{},fmt.Errorf("unproved selected ordinary logger output geometry: %s",reason)}
 var result typedIRLogSelectedOutputGeometry
 if checked==nil||checked.Path()!="log"||!checked.Complete()||info==nil||file==nil||deps["io"]==nil||deps["os"]==nil{return bad("missing selected checker owners")}
 logger,ok:=checked.Scope().Lookup("Logger").(*types.TypeName)
 writer,wok:=deps["io"].Scope().Lookup("Writer").(*types.TypeName)
 if !ok||!wok||logger.Pkg()!=checked||writer.Pkg()!=deps["io"]{return bad("canonical selected logger and io.Writer declarations")}
 ptr:=types.NewPointer(logger.Type())
 member:=func(name string)types.Object{x,_,_:=types.LookupFieldOrMethod(ptr,true,checked,name);return x}
 constructor,ok:=checked.Scope().Lookup("New").(*types.Func)
 setOutput,sok:=member("SetOutput").(*types.Func)
 output,ook:=member("output").(*types.Func)
 outField,fok:=member("out").(*types.Var)
 wm,_,_:=types.LookupFieldOrMethod(writer.Type(),false,checked,"Write")
 write,wok:=wm.(*types.Func)
 if !ok||!sok||!ook||!fok||!wok||constructor.Pkg()!=checked||setOutput.Pkg()!=checked||output.Pkg()!=checked||outField.Pkg()!=checked||write.Pkg()!=deps["io"]||
   !types.Identical(outField.Type(),writer.Type())||!irStdSignature(typedIRStockCallableSignature(write.Type()),false,[]types.Type{types.NewSlice(types.Typ[types.Byte])},[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}){return bad("actual checked typed Writer field and Write method")}
 decl:=func(fn *types.Func)*ast.FuncDecl{
  var found *ast.FuncDecl
  for _,d:=range file.Decls{if x,ok:=d.(*ast.FuncDecl);ok&&x.Name!=nil&&info.Defs[x.Name]==fn&&x.Body!=nil{if found!=nil{return nil};found=x}}
  return found
 }
 uses:=func(e ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
 def:=func(e ast.Expr)*types.Var{id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return nil};v,_:=info.Defs[id].(*types.Var);return v}
 selector:=func(e ast.Expr,recv types.Object,want types.Object,kind types.SelectionKind)bool{
  x,ok:=ast.Unparen(e).(*ast.SelectorExpr);if !ok||!uses(x.X,recv){return false};s:=info.Selections[x];return s!=nil&&s.Kind()==kind&&s.Obj()==want
 }
 call:=func(e ast.Expr)*ast.CallExpr{c,_:=ast.Unparen(e).(*ast.CallExpr);return c}
 exprCall:=func(s ast.Stmt)*ast.CallExpr{x,ok:=s.(*ast.ExprStmt);if !ok{return nil};return call(x.X)}
 retUses:=func(s ast.Stmt,obj types.Object)bool{x,ok:=s.(*ast.ReturnStmt);return ok&&len(x.Results)==1&&uses(x.Results[0],obj)}
 lhsOne:=func(s ast.Stmt)(*types.Var,ast.Expr){x,ok:=s.(*ast.AssignStmt);if !ok||x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(x.Rhs)!=1{return nil,nil};return def(x.Lhs[0]),x.Rhs[0]}

 // Exact actual constructor: allocate one typed Logger, forward the three
 // original formals to its own setters in order, return that same object.
 nc:=decl(constructor);sig,ok:=constructor.Type().(*types.Signature)
 if nc==nil||!ok||sig.Params().Len()!=3||len(nc.Body.List)!=5{return bad("selected constructor body")}
 local,rhs:=lhsOne(nc.Body.List[0]);if local==nil||rhs==nil||!types.Identical(local.Type(),ptr){return bad("constructor local receiver")}
 alloc:=call(rhs)
 if alloc==nil||len(alloc.Args)!=1||!uses(alloc.Fun,types.Universe.Lookup("new"))||!uses(alloc.Args[0],logger){return bad("actual Logger allocation")}
 for i,fn:=range []types.Object{setOutput,member("SetPrefix"),member("SetFlags")}{
  c:=exprCall(nc.Body.List[i+1]);if c==nil||len(c.Args)!=1||!selector(c.Fun,local,fn,types.MethodVal)||!uses(c.Args[0],sig.Params().At(i)){return bad("constructor setter forwarding")}
 }
 if !retUses(nc.Body.List[4],local){return bad("constructor returns actual selected receiver")}

 // Exact source assignment to the field; this selected private state has
 // no user observable handle in the proposed ordinary source scope.
 sd:=decl(setOutput);ssig,ok:=setOutput.Type().(*types.Signature)
 if sd==nil||!ok||ssig.Recv()==nil||ssig.Params().Len()!=1||len(sd.Body.List)!=4{return bad("selected SetOutput body")}
 assign,ok:=sd.Body.List[2].(*ast.AssignStmt)
 if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||!selector(assign.Lhs[0],ssig.Recv(),outField,types.FieldVal)||!uses(assign.Rhs[0],ssig.Params().At(0)){return bad("actual writer field assignment")}
 discard,ok:=deps["io"].Scope().Lookup("Discard").(*types.Var)
 tail:=exprCall(sd.Body.List[3])
 if !ok||tail==nil||len(tail.Args)!=1{return bad("actual discard observation")}
 cmp,ok:=ast.Unparen(tail.Args[0]).(*ast.BinaryExpr)
 if !ok||cmp.Op!=token.EQL||!uses(cmp.X,ssig.Params().At(0)){return bad("actual discard comparison")}
 ds,ok:=ast.Unparen(cmp.Y).(*ast.SelectorExpr)
 if !ok||info.Uses[ds.Sel]!=discard||info.Selections[ds]!=nil{return bad("actual canonical io.Discard")}
 // A later full effect owner must also rejoin the lock/atomic field paths,
 // actual std initializer Stderr and no SetOutput observer; this helper alone
 // is not a policy gate or a proof of startup/runtime equivalence.

 od:=decl(output);osig,ok:=output.Type().(*types.Signature)
 if od==nil||!ok||osig.Recv()==nil||osig.Params().Len()!=3||len(od.Body.List)<6{return bad("selected private output body")}
 body:=od.Body.List
 // Obtain unique actual buffer local from selected getBuffer(), not from a
 // spelling or presumed statement index.
 getBuffer,_:=checked.Scope().Lookup("getBuffer").(*types.Func)
 var buf *types.Var
 for _,stmt:=range body{v,e:=lhsOne(stmt);if v==nil||e==nil{continue};c:=call(e);if c!=nil&&len(c.Args)==0&&uses(c.Fun,getBuffer){if buf!=nil{return bad("duplicate private buffer local")};buf=v}}
 if buf==nil||!types.Identical(buf.Type(),types.NewPointer(types.NewSlice(types.Typ[types.Byte]))){return bad("actual private output buffer")}
 deref:=func(e ast.Expr)bool{x,ok:=ast.Unparen(e).(*ast.StarExpr);return ok&&uses(x.X,buf)}
 // Actual final Writer.Write and returned error must be the same selected
 // io.Writer method and actual buffer, count discarded exactly.
 wa,ok:=body[len(body)-2].(*ast.AssignStmt)
 if !ok||wa.Tok!=token.DEFINE||len(wa.Lhs)!=2||len(wa.Rhs)!=1{return bad("actual final write assignment")}
 blank,ok:=wa.Lhs[0].(*ast.Ident);errvar:=def(wa.Lhs[1]);wc:=call(wa.Rhs[0])
 if !ok||blank.Name!="_"||errvar==nil||!types.Identical(errvar.Type(),types.Universe.Lookup("error").Type())||wc==nil||len(wc.Args)!=1||!deref(wc.Args[0])||!retUses(body[len(body)-1],errvar){return bad("same output bytes, discarded count and returned error")}
 ws,ok:=ast.Unparen(wc.Fun).(*ast.SelectorExpr)
 if !ok||!selector(ws.X,osig.Recv(),outField,types.FieldVal){return bad("actual Writer field receiver")}
 sel:=info.Selections[ws]
 if sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=write{return bad("actual canonical io.Writer.Write object")}
 var writes int
 ast.Inspect(od.Body,func(n ast.Node)bool{c,ok:=n.(*ast.CallExpr);if !ok{return true};s,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok{return true};if x:=info.Selections[s];x!=nil&&x.Obj()==write{writes++};return true})
 if writes!=1{return bad("complete actual typed writer call roster")}
 // The actual append callback must take and replace the same private buffer;
 // the conditional newline append is a distinct canonical builtin effect.
 var appendCalls,newlineCalls int
 for _,stmt:=range body{
  if a,ok:=stmt.(*ast.AssignStmt);ok&&a.Tok==token.ASSIGN&&len(a.Lhs)==1&&len(a.Rhs)==1&&deref(a.Lhs[0]){
   c:=call(a.Rhs[0]);if c!=nil&&len(c.Args)==1&&uses(c.Fun,osig.Params().At(2))&&deref(c.Args[0]){appendCalls++}
  }
  if x,ok:=stmt.(*ast.IfStmt);ok&&x.Body!=nil&&len(x.Body.List)==1{
   a,ok:=x.Body.List[0].(*ast.AssignStmt);if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1||!deref(a.Lhs[0]){continue}
   c:=call(a.Rhs[0]);if c==nil||len(c.Args)!=2||!uses(c.Fun,types.Universe.Lookup("append"))||!deref(c.Args[0]){continue}
   v:=info.Types[ast.Unparen(c.Args[1])].Value
   if v!=nil&&v.Kind()==constant.Int&&constant.Compare(v,token.EQL,constant.MakeInt64(10)){newlineCalls++}
  }
 }
 if appendCalls!=1||newlineCalls!=1{return bad("actual same-buffer formatter callback and newline append")}
 result=typedIRLogSelectedOutputGeometry{constructor:constructor,setOutput:setOutput,output:output,write:write,logger:logger,writer:writer,outField:outField}
 return result,nil
}
