package compiler

// Source-only closure of the actual checked derived interface method
// set for the proposed archived hand cut. This never infers execution
// demand, the concrete factory return, or a q.Box/dynamic IR grant.
import(
 "fmt"
 "go/types"
 "sort"
)

type typedIROwnedV11InterfaceMember struct{
 InterfacePackage string `json:"interface_method_package"`
 Name string `json:"name"`
 ConcreteID string `json:"concrete_declaration"`
 ABISHA256 string `json:"checked_source_abi_sha256"`
 Mode string `json:"mode"`
 Source typedIRDiagnosticDeclaration `json:"source"`
}
type typedIROwnedV11InterfaceRoster struct{
 Target typedIROwnedProjectionNominalSource `json:"target"`
 Child typedIROwnedProjectionNominalSource `json:"child"`
 Derives []string `json:"derive_declarations"`
 Members []typedIROwnedV11InterfaceMember `json:"members"`
 DirectOnly []string `json:"selected_noninterface_direct_methods"`
 target *types.Named
 child *types.Named
 byMethod map[*types.Func]*types.Func
}

func typedIROwnedV11CheckedInterfaceRoster(p *IRProgram,m typedIROwnedV11Manifest)(*typedIROwnedV11InterfaceRoster,error){
 fail:=func(reason string)(*typedIROwnedV11InterfaceRoster,error){return nil,fmt.Errorf("unproved V11 actual selected derived interface roster: %s",reason)}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 childSource,_,err:=typedIROwnedProjectionNominal(p,child);if err!=nil{return nil,err}
 out:=&typedIROwnedV11InterfaceRoster{Child:childSource,Derives:[]string{},Members:[]typedIROwnedV11InterfaceMember{},DirectOnly:[]string{},child:child,byMethod:map[*types.Func]*types.Func{}}
 rows:=map[*types.Func]typedIROwnedV11AdapterSpec{}
 sourceRows:=map[*types.Func]typedIRDiagnosticDeclaration{}
 for _,spec:=range m.Adapters{
  now,source,err:=typedIROwnedV11CheckedOperation(p,owner,child,spec)
  if err!=nil{return nil,err}
  if source==nil||source.origin==nil||source.ID!=now.ID{return fail("actual selected declaration identity")}
  if spec.Owner=="child"{
   if _,exists:=rows[source.origin];exists{return fail("duplicate actual child method")}
   rows[source.origin]=now;sourceRows[source.origin]=*source
  }
  if spec.Mode!="derive_interface"{continue}
  sig,_:=source.origin.Type().(*types.Signature)
  if sig==nil||sig.Results().Len()!=2{return fail("actual derived signature")}
  target,ok:=types.Unalias(sig.Results().At(0).Type()).(*types.Named)
  if !ok||target.Obj().Pkg()==nil{return fail("actual named derived interface")}
  iface,ok:=target.Underlying().(*types.Interface)
  if !ok||!iface.IsMethodSet()||iface.NumMethods()==0||!types.Implements(types.NewPointer(child),iface){return fail("actual concrete membership")}
  if out.target!=nil&&out.target!=target{return fail("one actual derived interface identity")}
  out.target=target;out.Derives=append(out.Derives,source.ID)
 }
 if out.target==nil||len(out.Derives)==0{return fail("missing actual derived constructor")}
 targetSource,_,err:=typedIROwnedProjectionNominal(p,out.target);if err!=nil{return nil,err}
 out.Target=targetSource
 iface:=out.target.Underlying().(*types.Interface)
 methods:=types.NewMethodSet(types.NewPointer(child))
 seen:=map[*types.Func]bool{}
 for j:=0;j<iface.NumMethods();j++{
  im:=iface.Method(j)
  if im==nil||im.Pkg()==nil||!im.Exported(){return fail("actual named exported interface member")}
  sel:=methods.Lookup(im.Pkg(),im.Name())
  if sel==nil||len(sel.Index())!=1||!types.Identical(sel.Recv(),types.NewPointer(child)){return fail("exact direct child method, not a promotion")}
  fn,ok:=sel.Obj().(*types.Func);if !ok||fn.Origin()!=fn||seen[fn]{return fail("actual unique concrete child method")}
  row,ok:=rows[fn];if !ok{return fail("explicit complete interface method roster")}
  sig,_:=fn.Type().(*types.Signature);if sig==nil||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),types.NewPointer(child)){return fail("actual pointer method receiver")}
  if im.Type()==nil||!types.Identical(im.Type(),sig){return fail("actual checked method signature identity")}
  out.Members=append(out.Members,typedIROwnedV11InterfaceMember{im.Pkg().Path(),im.Name(),row.ID,row.ABISHA256,row.Mode,sourceRows[fn]})
  out.byMethod[im]=fn;seen[fn]=true
 }
 for fn,row:=range rows{if !seen[fn]{out.DirectOnly=append(out.DirectOnly,row.ID)}}
 sort.Strings(out.Derives);sort.Strings(out.DirectOnly)
 return out,nil
}
