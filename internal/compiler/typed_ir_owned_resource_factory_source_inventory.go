package compiler

// Selected checked source inventory for a factory chain that can return
// different concrete nominal handles. This is NOT an ownership, dynamic
// interface, pool, effect, or runtime root-selection proof. In particular,
// absence of a successful alternate at one checked source gate may not
// eliminate its actual returned nominal identity from this inventory.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedFactoryReturn struct {
 Declaration string `json:"declaration"`
 Span IRSpan `json:"span"`
 SHA256 string `json:"sha256"`
 Kind string `json:"kind"`
 Concrete string `json:"concrete,omitempty"`
 Target string `json:"target,omitempty"`
}
type typedIROwnedFactoryCall struct {
 Declaration string `json:"declaration"`
 Target string `json:"target"`
 Span IRSpan `json:"span"`
 SHA256 string `json:"sha256"`
 ReceiverField string `json:"receiver_field,omitempty"`
}
type typedIROwnedFactoryInventory struct {
 Declarations []typedIRDiagnosticDeclaration `json:"declarations"`
 Returns []typedIROwnedFactoryReturn `json:"returns"`
 Calls []typedIROwnedFactoryCall `json:"selected_calls"`
 ConcreteAlternatives []string `json:"concrete_alternatives"`
 NestedClosures int `json:"nested_closures_unresolved"`
 RequiresRuntimeAlternativeExclusion bool `json:"requires_runtime_alternative_exclusion"`
 OwnershipAuthority bool `json:"ownership_authority"`
}
type typedIROwnedFactoryNode struct{
 pkg *Package
 file IRFileID
 decl *ast.FuncDecl
 row typedIRDiagnosticDeclaration
 origin *types.Func
}
func typedIROwnedFactoryNodeFor(p *IRProgram,f *types.Func)(typedIROwnedFactoryNode,error){
 pkg,file,d,e:=typedIROwnedLifecycleSource(p,f);if e!=nil{return typedIROwnedFactoryNode{},e}
 r,e:=typedIRDiagnosticDeclarationFor(p,file,d);if e!=nil{return typedIROwnedFactoryNode{},e}
 if r.origin!=f||r.Generic||r.BodySHA256==""{return typedIROwnedFactoryNode{},fmt.Errorf("missing exact checked factory source")}
 return typedIROwnedFactoryNode{pkg,file,d,r,f},nil
}
func typedIROwnedFactoryTarget(info *types.Info, c *ast.CallExpr)(*types.Func,*ast.SelectorExpr){
 if c==nil{return nil,nil}
 switch x:=ast.Unparen(c.Fun).(type){
 case *ast.Ident:
  f,_:=info.Uses[x].(*types.Func);return f,nil
 case *ast.SelectorExpr:
  if s:=info.Selections[x];s!=nil{
   if s.Kind()!=types.MethodVal||len(s.Index())!=1{return nil,nil}
   f,_:=s.Obj().(*types.Func);return f,x
  }
  f,_:=info.Uses[x.Sel].(*types.Func);if f==nil{return nil,nil}
  id,ok:=ast.Unparen(x.X).(*ast.Ident);if !ok{return nil,nil}
  pkg,ok:=info.Uses[id].(*types.PkgName);if !ok||pkg.Imported()!=f.Pkg()||f.Parent()!=f.Pkg().Scope()||f.Pkg().Scope().Lookup(f.Name())!=f{return nil,nil}
  return f,x
 }
 return nil,nil
}
func typedIROwnedFactoryConcrete(t types.Type)(*types.Named,string,bool){
 if t==nil{return nil,"",false}
 ptr,ok:=types.Unalias(t).(*types.Pointer);if !ok{return nil,"",false}
 n,ok:=ptr.Elem().(*types.Named);if !ok{return nil,"",false}
 id,ok:=typedIROwnedLifecycleNominal(n)
 return n,id,ok
}
func typedIROwnedFactoryField(info *types.Info,recv ast.Expr,origin *types.Func)(string,bool){
 sel,ok:=ast.Unparen(recv).(*ast.SelectorExpr);if !ok{return "",false}
 sig,ok:=origin.Type().(*types.Signature);if !ok||sig.Recv()==nil||!typedIROwnedLifecycleLocal(info,sel.X,sig.Recv()){return "",false}
 s:=info.Selections[sel];if s==nil||s.Kind()!=types.FieldVal||len(s.Index())!=1||!types.Identical(s.Recv(),sig.Recv().Type()){return "",false}
 v,ok:=s.Obj().(*types.Var);if !ok||v.Embedded(){return "",false}
 _,n,ok:=typedIROwnedFactoryConcrete(sig.Recv().Type());if !ok{return "",false}
 return n+"."+v.Name(),true
}

// The caller supplies the exact selected candidate functions, not a package
// or a name allowlist. Every original return is recorded, including nil,
// direct forwarded calls, concrete local values, and an opaque expression.
// Concrete static types (even returned from a pool) are not fresh identity
// proofs. Reached runtime alternatives, cleanup, and callers remain separate.
func typedIROwnedFactoryInventoryFor(p *IRProgram, entry *types.Func, functions []*types.Func, alternatives []*types.Named)(*typedIROwnedFactoryInventory,error){
 if p==nil||entry==nil||len(functions)==0||len(alternatives)<2{return nil,fmt.Errorf("missing selected factory chain and alternate roster")}
 nodes:=map[*types.Func]typedIROwnedFactoryNode{}
 expected:=map[string]*types.Named{}
 for _,n:=range alternatives{
  id,ok:=typedIROwnedLifecycleNominal(n);if !ok||expected[id]!=nil{return nil,fmt.Errorf("invalid exact alternate nominal roster")}
  if p.packageIDs[n.Obj().Pkg()]==0{return nil,fmt.Errorf("alternate nominal without checked source package")}
  expected[id]=n
 }
 for _,f:=range functions{
  if _,ok:=nodes[f];ok{return nil,fmt.Errorf("duplicate selected factory declaration")}
  n,e:=typedIROwnedFactoryNodeFor(p,f);if e!=nil{return nil,e};nodes[f]=n
 }
 if _,ok:=nodes[entry];!ok{return nil,fmt.Errorf("missing actual factory entry")}
 result:=&typedIROwnedFactoryInventory{RequiresRuntimeAlternativeExclusion:true}
 found:=map[string]bool{}
 edges:=map[*types.Func]map[*types.Func]bool{}
 for _,f:=range functions{
  n:=nodes[f];result.Declarations=append(result.Declarations,n.row)
  edges[f]=map[*types.Func]bool{}
  var walkErr error
  ast.Inspect(n.decl.Body,func(x ast.Node)bool{
   if walkErr!=nil{return false}
   if _,ok:=x.(*ast.FuncLit);ok{result.NestedClosures++;return false}
   switch z:=x.(type){
   case *ast.ReturnStmt:
    rr:=typedIROwnedFactoryReturn{Declaration:n.row.ID,Span:p.Span(n.file,z),Kind:"opaque"}
    rr.SHA256,walkErr=typedIRManualMaintenanceRegionSHA(p,n.file,z);if walkErr!=nil{return false}
    if len(z.Results)>0{
     e:=ast.Unparen(z.Results[0])
     if id,ok:=e.(*ast.Ident);ok&&n.pkg.Info.Uses[id]==types.Universe.Lookup("nil"){rr.Kind="nil"}
     if t:=n.pkg.Info.TypeOf(e);t!=nil{
      if concrete,id,ok:=typedIROwnedFactoryConcrete(t);ok{
       if expected[id]!=concrete{walkErr=fmt.Errorf("unexpected actual concrete factory return %s",id);return false}
       found[id]=true;rr.Kind="concrete";rr.Concrete=id
      }else if tuple,ok:=t.(*types.Tuple);ok&&tuple.Len()>0{
       if concrete,id,ok:=typedIROwnedFactoryConcrete(tuple.At(0).Type());ok{
        if expected[id]!=concrete{walkErr=fmt.Errorf("unexpected actual tuple concrete factory return %s",id);return false}
        found[id]=true;rr.Kind="concrete_tuple";rr.Concrete=id
       }
      }
     }
     if c,ok:=e.(*ast.CallExpr);ok{
      target,_:=typedIROwnedFactoryTarget(n.pkg.Info,c)
      if dst,ok:=nodes[target];ok{
       rr.Target=dst.row.ID
       if rr.Concrete==""{rr.Kind="selected_forward"}
      }
     }
    }
    result.Returns=append(result.Returns,rr)
   case *ast.CallExpr:
    target,sel:=typedIROwnedFactoryTarget(n.pkg.Info,z)
    dst,ok:=nodes[target];if !ok{return true}
    edge:=typedIROwnedFactoryCall{Declaration:n.row.ID,Target:dst.row.ID,Span:p.Span(n.file,z)}
    edge.SHA256,walkErr=typedIRManualMaintenanceRegionSHA(p,n.file,z);if walkErr!=nil{return false}
    if sel!=nil{edge.ReceiverField,_=typedIROwnedFactoryField(n.pkg.Info,sel.X,n.origin)}
    result.Calls=append(result.Calls,edge);edges[f][target]=true
   }
   return true
  })
  if walkErr!=nil{return nil,walkErr}
 }
 seen:=map[*types.Func]bool{}
 var visit func(*types.Func)
 visit=func(f *types.Func){if seen[f]{return};seen[f]=true;for target:=range edges[f]{visit(target)}}
 visit(entry)
 if len(seen)!=len(nodes){return nil,fmt.Errorf("selected factory chain contains unreachable source declaration")}
 if len(found)!=len(expected){return nil,fmt.Errorf("selected factory chain omitted actual alternate return")}
 for id:=range found{result.ConcreteAlternatives=append(result.ConcreteAlternatives,id)}
 sort.Strings(result.ConcreteAlternatives)
 sort.Slice(result.Declarations,func(i,j int)bool{return result.Declarations[i].ID<result.Declarations[j].ID})
 sort.Slice(result.Returns,func(i,j int)bool{a,b:=result.Returns[i],result.Returns[j];if a.Declaration!=b.Declaration{return a.Declaration<b.Declaration};return a.Span.Start<b.Span.Start})
 sort.Slice(result.Calls,func(i,j int)bool{a,b:=result.Calls[i],result.Calls[j];if a.Declaration!=b.Declaration{return a.Declaration<b.Declaration};return a.Span.Start<b.Span.Start})
 return result,nil
}

type typedIROwnedFactoryRootGate struct{
 Declaration typedIRDiagnosticDeclaration `json:"declaration"`
 RootParameter int `json:"root_parameter"`
 RootMethod string `json:"checked_root_class_method"`
 ExcludedClass string `json:"checked_excluded_class"`
 Guard IRSpan `json:"guard"`
 GuardSHA256 string `json:"guard_sha256"`
 RequiresIndependentRuntimeRootProof bool `json:"requires_independent_runtime_root_proof"`
}
// Recognize the actual first source guard: if root.Class()!=K { return nil,nil }.
// This certifies a source branch only; the runtime's decoded root class and
// immutable linkage to the actual selected owner must be proven separately.
func typedIROwnedFactoryRootGateFor(p *IRProgram,f,rootMethod *types.Func,rootParam int,excluded *types.Const)(*typedIROwnedFactoryRootGate,error){
 fail:=func()(*typedIROwnedFactoryRootGate,error){return nil,fmt.Errorf("unproved selected factory root class guard")}
 n,e:=typedIROwnedFactoryNodeFor(p,f);if e!=nil{return nil,e}
 sig,ok:=f.Type().(*types.Signature);if !ok||rootMethod==nil||excluded==nil||excluded.Pkg()==nil||excluded.Parent()!=excluded.Pkg().Scope()||excluded.Pkg().Scope().Lookup(excluded.Name())!=excluded||
 rootParam<0||rootParam>=sig.Params().Len()||len(n.decl.Body.List)==0||sig.Results().Len()!=2{return fail()}
 g,ok:=n.decl.Body.List[0].(*ast.IfStmt);if !ok||g.Init!=nil||g.Else!=nil||g.Body==nil||len(g.Body.List)!=1{return fail()}
 b,ok:=ast.Unparen(g.Cond).(*ast.BinaryExpr);if !ok||b.Op!=token.NEQ{return fail()}
 call,ok:=ast.Unparen(b.X).(*ast.CallExpr);if !ok||len(call.Args)!=0||call.Ellipsis.IsValid(){return fail()}
 target,sel:=typedIROwnedFactoryTarget(n.pkg.Info,call)
 if target!=rootMethod||sel==nil||!typedIROwnedLifecycleLocal(n.pkg.Info,sel.X,sig.Params().At(rootParam)){return fail()}
 var obj types.Object
 switch x:=ast.Unparen(b.Y).(type){case *ast.Ident:obj=n.pkg.Info.Uses[x];case *ast.SelectorExpr:obj=n.pkg.Info.Uses[x.Sel]}
 if obj!=excluded{return fail()}
 r,ok:=g.Body.List[0].(*ast.ReturnStmt);if !ok||len(r.Results)!=2{return fail()}
 for _,x:=range r.Results{v,ok:=ast.Unparen(x).(*ast.Ident);if !ok||n.pkg.Info.Uses[v]!=types.Universe.Lookup("nil"){return fail()}}
 method,e:=typedIROwnedFactoryNodeFor(p,rootMethod);if e!=nil{return nil,e}
 hash,e:=typedIRManualMaintenanceRegionSHA(p,n.file,g);if e!=nil{return nil,e}
 return &typedIROwnedFactoryRootGate{Declaration:n.row,RootParameter:rootParam,RootMethod:method.row.ID,ExcludedClass:excluded.Pkg().Path()+"#"+excluded.Name(),Guard:p.Span(n.file,g),GuardSHA256:hash,RequiresIndependentRuntimeRootProof:true},nil
}
