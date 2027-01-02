package compiler

import (
 "fmt"
 "go/types"
 "reflect"
)

// The ordinary stock WriteString operation introduces no IO capability
// of its own. Rejoin the actual checked direct call and canonical
// Writer/StringWriter method sets, allowing only the existing generated
// dynamic method machinery for local concrete writer receivers.
func (q *typedIRInterfacePlanner) proveOrdinaryIOWriteString(f *IRFunction,op IRInstr) error {
 fail:=func(detail string)error{return irUnsupported(op.Span,"unproved ordinary canonical io.WriteString: "+detail)}
 if q==nil||q.program==nil||q.familyBindings==nil||q.familyBindings.Program!=q.program||f==nil||
   op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(q.program.Symbols){
  return fail("actual checked source/physical owner")
 }
 p:=q.program
 origin,_:=p.Symbols[op.Symbol].Object.(*types.Func)
 if origin==nil||origin.Pkg()==nil||origin.Pkg().Path()!="io"||origin.Name()!="WriteString"||origin.Origin()!=origin{
  return fail("actual canonical selected declaration")
 }
 canonical,e:=q.actualStockPackage("io")
 if e!=nil||canonical==nil||origin.Pkg()!=canonical||canonical.Scope().Lookup("WriteString")!=origin||!canonical.Complete(){
  return fail("actual canonical selected package")
 }
 var block IRBlockID
 index:=-1
 for bi:=1;bi<len(f.Blocks);bi++{for i,in:=range f.Blocks[bi].Instrs{
  if reflect.DeepEqual(in,op){if index>=0{return fail("unique actual physical call")};block=IRBlockID(bi);index=i}
 }}
 if index<0{return fail("actual physical call position")}
 site,e:=typedIRCheckedDirectDependencyFunctionCall(q.familyBindings,f,block,index,origin)
 if e!=nil||site==nil||site.source==nil||site.expression==nil{return fail("actual checked direct source/physical argument and result identity")}
 original:=site.source.typedIRStockOriginalCalls
 if original==nil||!original.matches(site.source,site.source.Type,typedIRStockOriginalSelectors()){
  return fail("actual eager original checked source")
 }
 occurrence,ok:=original.calls[site.expression]
 if !ok||occurrence.origin!=origin||occurrence.call!=site.expression{return fail("actual original direct call occurrence")}
 writer,_:=canonical.Scope().Lookup("Writer").(*types.TypeName)
 stringWriter,_:=canonical.Scope().Lookup("StringWriter").(*types.TypeName)
 if writer==nil||stringWriter==nil{return fail("actual canonical Writer/StringWriter owner")}
 wi,ok:=writer.Type().Underlying().(*types.Interface)
 si,ok2:=stringWriter.Type().Underlying().(*types.Interface)
 if !ok||!ok2||wi.NumMethods()!=1||si.NumMethods()!=1{return fail("actual canonical Writer/StringWriter method sets")}
 // Both keys are demanded by the existing typed method table. Restrict
 // the entire possible boxed Writer roster to actual generated local
 // methods; no external concrete writer adapter is granted by this
 // wrapper (including methods of a promoted external receiver).
 receivers:=0
 for _,d:=range q.dynamic{
  if d==nil||d.Go==nil||!q.boxed[d.ID]||!types.Implements(d.Go,wi){continue}
  receivers++
  methods:=types.NewMethodSet(d.Go)
  names:=[]string{wi.Method(0).Name()}
  if types.Implements(d.Go,si){names=append(names,si.Method(0).Name())}
  for _,name:=range names{
   sel:=methods.Lookup(nil,name)
   if sel==nil{return fail("actual local writer method selection")}
   root,_,_,dynamic,e:=typedIRRootForSelection(sel)
   if e!=nil||dynamic||root.Func==nil||root.Func.Pkg()==nil||p.packageIDs[root.Func.Pkg()]==0{
    return fail(fmt.Sprintf("generated local writer method %s",name))
   }
  }
 }
 if receivers==0{return fail("actual boxed local Writer receiver roster")}
 return nil
}
