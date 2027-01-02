package compiler

import (
 "bytes"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// All runtime source inputs are ordinary valid byte offsets on immutable
// string carriers, including a checked untyped named string constant.
const typedIRLiteralSliceProductionProgram=`package main
const word="Aé猫🙂Z"
func literal(low,high int)string{return "Aé猫🙂Z"[low:high]}
func named(low,high int)string{return word[low:high]}
func typed(s string,low,high int)string{return s[low:high]}
func empty()string{return ""[:]}
func main(){println(literal(1,3),named(3,6),typed(word,6,10),empty())}
`

func TestTypedIRImmutableLiteralStringSliceActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 dir:=t.TempDir()
 for n,s:=range map[string]string{"go.mod":"module example.invalid/ordinary-literal-string-slice\n\ngo 1.26.3\n","main.go":typedIRLiteralSliceProductionProgram}{if e:=os.WriteFile(filepath.Join(dir,n),[]byte(s),0600);e!=nil{t.Fatal(e)}}
 for _,layout:=range []string{"default","readable"}{
  t.Run(layout,func(t *testing.T){
   out:=filepath.Join(t.TempDir(),"generated");readable:=layout=="readable"
   if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("actual ordinary immutable literal string slice source emission",status)}
   body,e:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if e!=nil{t.Fatal(e)}
   if bytes.Count(body,[]byte(".get(lo..hi).expect(\"string bounds out of range\").to_vec()"))!=4{t.Fatal("different exact immutable string slice source count")}
   t.Logf("ACTUAL_LITERAL_STRING_SLICE_SOURCE layout=%s byte_views=4",layout)
  })
 }
}
func TestTypedIRImmutableLiteralStringSliceCopiedControls(t *testing.T){
 p,e:=lowerOrdinaryIRSource(t,"example.test/literal-string-view",typedIRLiteralSliceProductionProgram)
 if e!=nil{t.Fatal(e)}
 for _,row:=range []struct{name string;kind types.BasicKind}{{"literal",types.UntypedString},{"named",types.UntypedString},{"typed",types.String},{"empty",types.UntypedString}}{
  f:=ordinaryIRFunction(t,p,row.name);em:=irRustEmitter{p:p,fn:f};found:=0
  for bi:=1;bi<len(f.Blocks);bi++{for ix:=range f.Blocks[bi].Instrs{
   i:=f.Blocks[bi].Instrs[ix];if i.Op!=IRSliceView{continue};found++
   id,ok:=em.memoryValueType(i.Inputs[0]);shape,ok2:=em.memoryShape(id)
   if !ok||!ok2||shape.Kind!=IRTypeBasic||shape.Basic!=row.kind{t.Fatal("different actual source carrier",row.name)}
   code,handled,e:=em.memoryStringView(i);if e!=nil||!handled||!strings.Contains(code,".get(lo..hi).expect(\"string bounds out of range\").to_vec()"){t.Fatal("different exact checked immutable string view",row.name,e)}
   if row.kind!=types.UntypedString{continue}
   if !em.memoryUntypedStringConstantView(i,id){t.Fatal("missing exact actual untyped constant proof",row.name)}
   copied:=i;copied.BoundMask^=1
   if em.memoryUntypedStringConstantView(copied,id){t.Fatal("copied bound mask retarget accepted")}
   copied=i;copied.Type=id
   if em.memoryUntypedStringConstantView(copied,id){t.Fatal("copied untyped result accepted")}
   _,pos,ok:=typedIRStockSearchProducer(f,i.Inputs[0]);if !ok{t.Fatal("missing unique actual base")}
   block:=&f.Blocks[pos.block];producer:=&block.Instrs[pos.index];saved:=*producer
   producer.Op=IRLoad;refused:=!em.memoryUntypedStringConstantView(i,id);*producer=saved
   if !refused||!em.memoryUntypedStringConstantView(i,id){t.Fatal("copied nonconstant producer accepted")}
   producer.Constant=constant.MakeInt64(7);refused=!em.memoryUntypedStringConstantView(i,id);*producer=saved
   if !refused||!em.memoryUntypedStringConstantView(i,id){t.Fatal("copied nonstring constant accepted")}
   old:=block.Instrs;block.Instrs=append(append([]IRInstr(nil),old...),saved)
   refused=!em.memoryUntypedStringConstantView(i,id);block.Instrs=old
   if !refused||!em.memoryUntypedStringConstantView(i,id){t.Fatal("duplicated physical producer accepted")}
  }}
  if found!=1{t.Fatal("different exact actual view roster",row.name,found)}
 }
 t.Log("ACTUAL_LITERAL_STRING_SLICE_COPIED_CONTROLS untyped=3 typed=1 refused=15")
}
