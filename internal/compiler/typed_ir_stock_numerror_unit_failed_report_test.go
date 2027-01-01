package compiler

import (
 "strings"
 "testing"
)

// Deliberately failing authored original Test, never a claimed pass.
// Source distinct from the upstream converter. All three native
// returned values are actually formatted, not hidden in an unentered
// failure branch. The next selected Test must still execute/pass.
const typedIRNumErrorUnitFailureProd = `package labels
import("fmt";"strconv")
func Decode(s string)(uint64,error){return strconv.ParseUint(s,7,64)}
func Hex(n uint64)string{return fmt.Sprintf("hex=%X",n)}
`
const typedIRNumErrorUnitFailureTests = `package labels
import "testing"
func TestReport(t *testing.T){
 cases:=[]struct{raw string;want uint64}{
  {"10",7},{"8",0},{"666666666666666666666666666666666666666666",0},
 }
 for _,row:=range cases {
  number,err:=Decode(row.raw)
  if err==nil && number!=row.want {t.Errorf("wrong %s: %d want %d",row.raw,number,row.want)}
  t.Errorf("observed %s -> %v",row.raw,err)
 }
}
func TestAfter(t *testing.T){
 got:=Hex(26)
 want:="hex=1A"
 if got!=want {t.Errorf("wrong render %s want %s",got,want)}
}
`
func TestTypedIRNumErrorOrdinaryUnitActualFailedReport(t *testing.T){
 typedIRMathPureOriginalUnitParity(t,func(t *testing.T)typedIRMathUnitFixture{
  const module="example.invalid/ordinary-unit-failure-report"
  const contact=`t.Errorf("observed %s -> %v",row.raw,err)`
  const over="666666666666666666666666666666666666666666"
  offset:=strings.Index(typedIRNumErrorUnitFailureTests,contact)
  if offset<0||strings.Count(typedIRNumErrorUnitFailureTests,contact)!=1{t.Fatal("different exact authored failing site")}
  return typedIRMathUnitFixture{
   source:map[string]string{
    "go.mod":"module "+module+"\n\ngo 1.21.3\n",
    "labels.go":typedIRNumErrorUnitFailureProd,
    "labels_test.go":typedIRNumErrorUnitFailureTests,
   },
   roots:map[string]typedIRMathUnitTestRoot{
    "TestReport":{Name:"TestReport",Package:module,Go:"labels_test.go"},
    "TestAfter":{Name:"TestAfter",Package:module,Go:"labels_test.go"},
   },
   nativePackage:module,stockIter:true,
   failureLogs:map[string]typedIRMathUnitFailureLog{
    "TestReport":{
      line:strings.Count(typedIRNumErrorUnitFailureTests[:offset],"\n")+1,offset:offset,
      logs:[]string{
       "observed 10 -> <nil>\n",
       "observed 8 -> strconv.ParseUint: parsing \"8\": invalid syntax\n",
       "observed "+over+" -> strconv.ParseUint: parsing \""+over+"\": value out of range\n",
      },
    },
   },
  }
 })
}
