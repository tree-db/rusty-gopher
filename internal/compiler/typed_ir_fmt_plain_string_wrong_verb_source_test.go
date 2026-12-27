package compiler

import (
    "fmt"
    "strings"
    "testing"
)

// Ordinary checked dynamic predeclared string arguments: all newly
// admitted plain parsed wrong verbs still produce scalar format pieces.
// This test does not run a Go or Rust program.
func TestTypedIRFmtPlainStringWrongVerbActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const verbs="tbdoOcUfFeEgG"
    var directives,args []string
    for _,verb:=range verbs{
        directives=append(directives,"%"+string(verb))
        args=append(args,"s")
    }
    source:="package main\nimport \"fmt\"\nfunc render(s string) string {return fmt.Sprintf("+fmt.Sprintf("%q",strings.Join(directives,"|"))+","+strings.Join(args,",")+")}\nfunc main(){println(render(\"sample\"))}\n"
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual ordinary checked fmt graph",err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual plain string format pieces",err)}
    render:=readableStraightActualFunction(t,p,"render")
    body:=readableStraightFunctionText(t,p,render)
    for _,verb:=range verbs{
        marker:=fmt.Sprintf("verb: %du8, flags: 0u8, width: None, precision: None",verb)
        if strings.Count(body,marker)!=1{t.Fatalf("actual plain wrong-verb piece %c missing or duplicated: %s",verb,body)}
    }
    if len(p.Compiler.files["src/go_fmt_scalar.rs"])==0{t.Fatal("actual shared scalar format runtime missing")}
    for _,row:=range []struct{directive,typ string}{
        {"%+g","string"},{"%4g","string"},{"%.2g","string"},{"%g","Named"},
    }{
        t.Run(row.directive+"/"+row.typ,func(t *testing.T){
            source:="package main\nimport \"fmt\"\ntype Named string\nfunc render(s "+row.typ+")string{return fmt.Sprintf("+fmt.Sprintf("%q",row.directive)+",s)}\nfunc main(){println(render(\"sample\"))}\n"
            p:=readableStraightActualSource(t,source)
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil{err=emitTypedIR(p,q)}
            if err==nil||!strings.Contains(err.Error(),"typed-ir native fmt directive for dynamic"){
                t.Fatal("adjacent wrong-verb formatting acquired authority",err)
            }
        })
    }
}
