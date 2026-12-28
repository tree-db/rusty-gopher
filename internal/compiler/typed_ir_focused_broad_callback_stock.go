package compiler

import(
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "sort"
)

// Only the independently observed direct stock call sites borrow the
// ordinary pure scalar/endian operation implementations. Selected SDK
// source inventory is authenticated without installing an ordinary
// package provider or executing its initializer.
type typedIRPrivateCallbackStock struct{
 profile *typedIRStockProfile
 specs []typedIRStockInventorySpec
 initial []*typedIRStockInventoryReceipt
 paths map[string]bool
 sources map[string]string
}
func typedIRPrivateCallbackStockFor(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,base *typedIRStockProfile,
 source *typedIRArchiveFocusRootCallbackBroadPlan,budget *typedIRArchiveFocusBudget)(*typedIRPrivateCallbackStock,error){
 fail:=func(msg string)(*typedIRPrivateCallbackStock,error){return nil,fmt.Errorf("private callback stock: %s",msg)}
 if l==nil||base==nil||source==nil||budget==nil||base.GoVersion!="go1.26.3"||base.GoOS!="linux"||base.GoArch!="amd64"||base.GoAMD64!="v1"||base.GoFlags!=""||base.GoExperiment!=""||!filepath.IsAbs(base.GoRoot){return fail("missing checked selected stock profile")}
 next:=&typedIRStockProfile{GoRoot:base.GoRoot,GoVersion:base.GoVersion,GoOS:base.GoOS,GoArch:base.GoArch,
  GoFlags:base.GoFlags,GoAMD64:base.GoAMD64,GoExperiment:base.GoExperiment,packages:map[string]GoPackage{},compiledGoFiles:map[string][]string{}}
 s:=&typedIRPrivateCallbackStock{profile:next,paths:map[string]bool{},sources:map[string]string{}}
 for _,row:=range source.calls{if row.stock{s.paths[row.origin.Pkg().Path()]=true}}
 if s.paths["encoding/binary"]{
  sources:=map[string]string{};for _,row:=range typedIREndianSourceFiles(){sources[row.file]=row.sum}
  s.specs=append(s.specs,typedIRStockInventorySpec{path:"encoding/binary",name:"binary",sources:sources,selected:[]string{"binary.go","native_endian_little.go","varint.go"}})
 }
 if s.paths["slices"]{
  spec,ok:=typedIRPushIterSpec("slices");if !ok{return fail("missing pinned slices source")}
  s.specs=append(s.specs,spec,typedIRStockCmpSourceSpec())
 }
 for _,spec:=range s.specs{
  row,ok:=rows[spec.path];if !ok||!row.Standard||!row.Goroot||row.ImportPath!=spec.path{return fail("missing actual selected "+spec.path)}
  next.packages[spec.path]=row.GoPackage;next.compiledGoFiles[spec.path]=append([]string(nil),row.CompiledGoFiles...)
  actual,e:=l.check(spec.path);if e!=nil||actual==nil||!actual.Complete(){return fail("different actual checked "+spec.path)}
  for _,call:=range source.calls{if call.stock&&call.origin.Pkg().Path()==spec.path&&call.origin.Pkg()!=actual{return fail("different actual direct owner "+spec.path)}}
  for name,hash:=range spec.sources{s.sources[spec.path+"/"+name]=hash}
 }
 if len(s.paths)>2{return fail("different exact finite canonical stock target")}
 if s.paths["slices"]{
  cmp,e:=l.check("cmp");if e!=nil||cmp==nil||!cmp.Complete(){return fail("different actual checked constraint owner")}
  for _,row:=range source.calls{
   if !row.stock||row.origin.Pkg().Path()!="slices"||row.origin.Name()=="Compact"{continue}
   declared,ok:=row.origin.Type().(*types.Signature)
   if !ok||typedIRParamLen(declared.TypeParams())!=2{return fail("different checked generic declaration")}
   ordered,ok:=types.Unalias(declared.TypeParams().At(1).Constraint()).(*types.Named)
   if !ok||ordered.Obj().Pkg()!=cmp||cmp.Scope().Lookup("Ordered")!=ordered.Obj(){return fail("different canonical cmp constraint owner")}
  }
 }
 initial,e:=s.authenticate(budget);if e!=nil{return nil,e};s.initial=initial
 return s,nil
}
func(s *typedIRPrivateCallbackStock) authenticate(budget *typedIRArchiveFocusBudget)([]*typedIRStockInventoryReceipt,error){
 if s==nil||s.profile==nil||budget==nil{return nil,fmt.Errorf("missing actual private stock source receipt")}
 root,e:=filepath.EvalSymlinks(s.profile.GoRoot);if e!=nil{return nil,e}
 out:=[]*typedIRStockInventoryReceipt{}
 for _,spec:=range s.specs{
  names:=[]string{};for name:=range spec.sources{names=append(names,name)};sort.Strings(names)
  for _,name:=range names{
   file:=filepath.Join(root,"src",spec.path,name)
   stat,e:=os.Lstat(file);if e!=nil||!stat.Mode().IsRegular()||stat.Size()<=0||stat.Size()>1<<20{return nil,fmt.Errorf("different bounded selected stock source")}
   if e=budget.spendHash(int(stat.Size()));e!=nil{return nil,e}
  }
  receipt,e:=authenticateTypedIRStockInventory(s.profile,spec);if e!=nil{return nil,e};out=append(out,receipt)
 }
 return out,nil
}
func(s *typedIRPrivateCallbackStock) recheck(budget *typedIRArchiveFocusBudget)error{
 actual,e:=s.authenticate(budget);if e!=nil{return e};if len(actual)!=len(s.initial){return fmt.Errorf("different complete selected stock receipt")}
 for j,row:=range actual{if !s.initial[j].same(row){return fmt.Errorf("different final selected stock source receipt")}}
 return nil
}
func typedIRPrivateCallbackSlicesPlan(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,i IRInstr,fn *types.Func)(typedIRSlicesSortCall,error){
 fail:=func(msg string)(typedIRSlicesSortCall,error){return typedIRSlicesSortCall{},fmt.Errorf("private callback slices: %s",msg)}
 if p==nil||b==nil||f==nil||p.Function(f.Symbol)!=f||fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="slices"||
  !p.StockPaths["slices"]||p.packageIDs[fn.Pkg()]!=0||i.Op!=IRCall||i.Symbol==0||i.Instance==0||i.Callee!=0||i.Closure!=0||
  i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||i.Ellipsis{return fail("different actual direct stock site")}
 pkg:=p.SourcePackage(f.Package)
 if pkg==nil||pkg.Type==nil{return fail("different checked source owner")}
 imported:=false;for _,dep:=range pkg.Type.Imports(){if dep==fn.Pkg(){imported=true}}
 if !imported{return fail("missing actual direct stock import")}
 var c typedIRSlicesSortCall;var e error
 switch fn.Name(){
 case "Sort":c,e=typedIRSlicesScalarSortCheckedInstance(p,b,i,fn)
 case "Compact":c,e=typedIRSlicesScalarCompactCheckedInstance(p,b,i,fn)
 case "BinarySearch":c,e=typedIRSlicesBinarySearchCheckedInstance(p,b,i,fn)
 default:return fail("unsupported exact scalar stock operation")
 }
 if e!=nil{return c,e}
 if i.Symbol!=c.symbol||i.Instance!=c.instance||!typedIRSlicesSameType(p,i.Type,c.signature){return fail("different actual checked physical callable")}
 switch fn.Name(){
 case "Sort":e=typedIRSlicesScalarSortSite(p,f,i,c)
 case "Compact":e=typedIRSlicesScalarCompactSite(p,f,i,c)
 case "BinarySearch":e=typedIRSlicesBinarySearchSite(p,f,i,c)
 }
 return c,e
}
func typedIRPrivateCallbackSlicesRender(e irRustEmitter,b *typedIRInstanceBindings,i IRInstr,fn *types.Func,expected typedIRSlicesSortCall)(string,error){
 c,err:=typedIRPrivateCallbackSlicesPlan(e.p,b,e.fn,i,fn);if err!=nil{return "",err}
 if !reflect.DeepEqual(c,expected){return "",fmt.Errorf("different exact prepared scalar slices site")}
 args:=[]string{};for _,id:=range i.Inputs{args=append(args,"("+e.value(id)+").clone()")}
 var expr string
 switch fn.Name(){
 case "Sort":expr,err=typedIRSlicesScalarSortExpr(args)
 case "Compact":expr,err=typedIRSlicesScalarCompactExpr(c,args)
 case "BinarySearch":expr,err=typedIRSlicesBinarySearchExpr(c,args)
 default:return "",fmt.Errorf("different actual scalar slices operation")
 }
 if err!=nil{return "",err};return e.callableAssign(i,expr)
}
