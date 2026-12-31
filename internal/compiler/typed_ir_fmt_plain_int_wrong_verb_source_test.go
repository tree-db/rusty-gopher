package compiler

import (
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Independent reached machine-int diagnostics; emitted source proof only.
const typedIRPlainIntWrongVerbNeutral = `package main

import "fmt"

func format(n int) string {
	return fmt.Sprintf("%f|%F|%e|%E|%g|%G|%d", n, n, n, n, n, n, n)
}

func main() {
	println(format(0))
	println(format(-17))
	println(format(9223372036854775807))
	println(format(-9223372036854775808))
}
`
const typedIRPlainIntWrongVerbNative = `%!f(int=0)|%!F(int=0)|%!e(int=0)|%!E(int=0)|%!g(int=0)|%!G(int=0)|0
%!f(int=-17)|%!F(int=-17)|%!e(int=-17)|%!E(int=-17)|%!g(int=-17)|%!G(int=-17)|-17
%!f(int=9223372036854775807)|%!F(int=9223372036854775807)|%!e(int=9223372036854775807)|%!E(int=9223372036854775807)|%!g(int=9223372036854775807)|%!G(int=9223372036854775807)|9223372036854775807
%!f(int=-9223372036854775808)|%!F(int=-9223372036854775808)|%!e(int=-9223372036854775808)|%!E(int=-9223372036854775808)|%!g(int=-9223372036854775808)|%!G(int=-9223372036854775808)|-9223372036854775808
`

func TestTypedIRFmtPlainIntWrongVerbActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 if len(typedIRPlainIntWrongVerbNeutral)!=259||typedIRManualDigest([]byte(typedIRPlainIntWrongVerbNeutral))!="4009497127bb3dde00bb54358474f09a567f41c42766f1b077eea338405d03fd"||
  len(typedIRPlainIntWrongVerbNative)!=545||typedIRManualDigest([]byte(typedIRPlainIntWrongVerbNative))!="8c4d08c60ba77942dca2a62cbc5165e1fa3b92145ac23bbf2237e83e91e6caba"{t.Fatal("different exact measured neutral/native")}
 p:=readableStraightActualSource(t,typedIRPlainIntWrongVerbNeutral)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary checked fmt graph",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual plain int wrong-verb pieces",err)}
 body:=readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,"format"))
 for _,verb:=range "fFeEgGd"{
  marker:=fmt.Sprintf("verb: %du8, flags: 0u8, width: None, precision: None",verb)
  if strings.Count(body,marker)!=1{t.Fatalf("different actual parsed scalar piece %c",verb)}
 }
 if len(p.Compiler.files["src/go_fmt_scalar.rs"])==0{t.Fatal("missing actual shared scalar runtime")}
 for _,row:=range []struct{name,directive,typ string}{
  {"flag","%+f","int"},
  {"width","%4F","int"},
  {"precision","%.2g","int"},
  {"named","%f","Named"},
  {"other-signed","%e","int64"},
  {"unsigned","%G","uint"},
  {"other-verb","%s","int"},
 }{t.Run(row.name,func(t *testing.T){
  source:="package main\nimport \"fmt\"\ntype Named int\nfunc render(n "+row.typ+")string{return fmt.Sprintf("+fmt.Sprintf("%q",row.directive)+",n)}\nfunc main(){println(render("+row.typ+"(17)))}\n"
  p:=readableStraightActualSource(t,source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil{err=emitTypedIR(p,q)}
  if err==nil||!strings.Contains(err.Error(),"typed-ir native fmt directive for dynamic"){t.Fatal("adjacent scalar acquired wrong-verb authority",err)}
 })}
}

func TestTypedIRFmtPlainIntWrongVerbTypedControls(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,extra,typ,arg string}{
  {"interface-named","","any","Named(17)"},
  {"named-stringer","func (Named) String() string{return \"text\"}\n","Named","Named(17)"},
  {"named-error","func (Named) Error() string{return \"text\"}\n","Named","Named(17)"},
 }{t.Run(row.name,func(t *testing.T){
  source:="package main\nimport \"fmt\"\ntype Named int\n"+row.extra+"func render(n "+row.typ+")string{return fmt.Sprintf(\"%f\",n)}\nfunc main(){println(render("+row.arg+"))}\n"
  p:=readableStraightActualSource(t,source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil{err=emitTypedIR(p,q)}
  if err!=nil&&row.name=="interface-named"&&err.Error()=="native fmt dynamic value from escaped/nonlocal storage is not yet proved"{t.Logf("actual earlier named interface storage refusal: %v",err);return}
  if err==nil||!strings.Contains(err.Error(),"typed-ir native fmt directive for dynamic"){t.Fatal("nominal or interface scalar acquired wrong-verb authority",err)}
 })}
 t.Run("custom-formatter",func(t *testing.T){
  const source=`package main
import "fmt"
type Named int
func (Named) Format(state fmt.State, verb rune){}
func render(n Named) string {return fmt.Sprintf("%f",n)}
func main(){println(render(Named(17)))}
`
  dir:=t.TempDir()
  for name,raw:=range map[string]string{"go.mod":"module example.test/int-wrong-verb-custom-formatter\n\ngo 1.26.3\n","main.go":source}{
   if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(dir,".","omit")
  if err!=nil{
   if !strings.Contains(err.Error(),"fmt.State"){t.Fatal("different actual custom formatter early refusal",err)}
   t.Logf("actual custom formatter earlier fmt.State refusal: %v",err)
   return
  }
  if p==nil{t.Fatal("missing actual custom formatter source")}
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil{err=emitTypedIR(p,q)}
  if err==nil||!(strings.Contains(err.Error(),"custom Formatter")||strings.Contains(err.Error(),"fmt.State")){t.Fatal("different actual custom formatter refusal",err)}
  t.Logf("actual custom formatter existing refusal: %v",err)
 })
}

// Fresh hosted production parity on the exact independent reached neutral.
// The untouched issue48016 program, with its later unrelated gates, is not claimed.
func TestTypedIRFmtPlainIntWrongVerbProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 if len(typedIRPlainIntWrongVerbNeutral)!=259||typedIRManualDigest([]byte(typedIRPlainIntWrongVerbNeutral))!="4009497127bb3dde00bb54358474f09a567f41c42766f1b077eea338405d03fd"||
  len(typedIRPlainIntWrongVerbNative)!=545||typedIRManualDigest([]byte(typedIRPlainIntWrongVerbNative))!="8c4d08c60ba77942dca2a62cbc5165e1fa3b92145ac23bbf2237e83e91e6caba"{t.Fatal("different exact independent reached native fixture")}
 for _,tc:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(tc.name,func(t *testing.T){
   stderr:=typedIRPlainIntWrongVerbNative
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"example.test/plain-int-fmt-wrong-verb",typedIRPlainIntWrongVerbNeutral,nil,4,"",&stderr,true,nil,"",tc.readable)
  })
 }
}
