package compiler

import "fmt"

// Prospective adapter from V's distinct checker-time canonical Usage
// variable receipt. The eventual loader must store the original receipt
// and the provider must pass that identical owner; this helper alone
// cannot allocate, admit or publish a source operation.
func flagUsageOriginalFrom(r *typedIRStockOriginalUsageReceipt, source *Package, defaults []flagCommandSourceSite)(flagUsageCheckedOriginal,bool,error){
 bad:=func(detail string)(flagUsageCheckedOriginal,bool,error){return flagUsageCheckedOriginal{},false,fmt.Errorf("unproved original ordinary flag Usage role: "+detail)}
 if source==nil||source.Type==nil||source.Info==nil{return bad("actual checked source owner")}
 if r==nil{
  if len(defaults)!=0{return bad("PrintDefaults outside admitted Usage callback")}
  return flagUsageCheckedOriginal{},false,nil
 }
 if !r.matches(source,source.Type)||r.canonical==nil||r.variable==nil{return bad("actual original canonical variable receipt")}
 if len(r.occurrences)==0{
  if len(defaults)!=0{return bad("PrintDefaults outside admitted Usage callback")}
  return flagUsageCheckedOriginal{},false,nil
 }
 out:=flagUsageCheckedOriginal{source:source,canonical:r.canonical,variable:r.variable,defaults:append([]flagCommandSourceSite(nil),defaults...)}
 for _,row:=range r.occurrences{
  if row.identifier==nil||source.Info.Uses[row.identifier]!=r.variable{return bad("different actual original Usage occurrence")}
  out.allowed=append(out.allowed,row.identifier)
  if row.assignment!=nil{
   if out.assignment!=nil||row.call!=nil||row.selector==nil||row.rhs==nil||row.target==nil||
    row.named.origin!=row.target||row.named.argument!=row.rhs||row.named.declaration==nil||row.named.declaration.Body==nil{return bad("unique actual direct named Usage assignment")}
   out.assignment=row.assignment;out.lhs=row.selector;out.rhs=row.rhs;out.target=row.target
  }else if row.call!=nil&&row.selector!=nil&&row.rhs==nil&&row.target==nil{
   out.calls=append(out.calls,row.call)
  }else{return bad("additional selected Usage variable observation")}
 }
 if out.assignment==nil{return bad("missing actual direct named Usage assignment")}
 return out,true,nil
}
