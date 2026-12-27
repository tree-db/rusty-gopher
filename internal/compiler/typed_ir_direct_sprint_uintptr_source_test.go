package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only direct numeric uintptr Sprint and independent composed
// ParseUint native-return closed effects, using the same actual pack
// receipt. Pointer/unsafe conversions and named dynamic types are not
// authorized by this scalar width branch.
type typedIRDirectSprintUintptrSizes struct{types.Sizes}
func(s typedIRDirectSprintUintptrSizes) Sizeof(t types.Type)int64{
    if b,ok:=types.Unalias(t).Underlying().(*types.Basic);ok&&b.Kind()==types.Uintptr{return 4}
    return s.Sizes.Sizeof(t)
}

func TestTypedIRDirectSprintUintptrSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    load:=func(t *testing.T,source string)*IRProgram{
        t.Helper()
        dir:=t.TempDir()
        for name,data:=range map[string]string{"go.mod":"module example.test/ordinary-sprint-uintptr\n\ngo 1.23\n","main.go":source}{
            if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
        }
        p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual checked numeric uintptr source",e)}
        return p
    }
    for _,row:=range []struct{name,source string;composed bool}{
        {"direct",`package main
import "fmt"
func show(v uintptr){println(fmt.Sprint(v,uintptr(18446744073709551615)));fmt.Sprint(v)}
func main(){show(uintptr(9223372036854775808))}
`,false},
        {"native-return",`package main
import ("fmt";"strconv")
func show(v uintptr){println(fmt.Sprint(v,uintptr(18446744073709551615)));fmt.Sprint(v)}
func main(){_,err:=strconv.ParseUint("bad",10,64);fmt.Println(err);show(uintptr(9223372036854775808))}
`,true},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=load(t,row.source)
            q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
            if e!=nil||q==nil||q.stock==nil||!q.stock.matches(p,q)||p.IntBits!=64||
                p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8{t.Fatal("actual ordinary numeric uintptr proof",e)}
            if row.composed{
                if q.nativeReturned==nil||q.nativeNumError==nil||len(q.nativeReturned.receipts)!=1{t.Fatal("actual native returned error receipt missing")}
                if err:=typedIRNativeReturnedClosedEffects(q);err!=nil{t.Fatal("actual composed closed effects",err)}
            }
            phase:=newTypedIRDirectSprintPhase(q)
            calls,live,discard,boxes:=0,0,0,0
            for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
                if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
                fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
                if !ok||fn.Pkg()==nil||fn.Pkg().Path()!="fmt"||fn.Name()!="Sprint"{continue}
                plan,e:=q.standardInterfaceCall(i.Symbol)
                if e!=nil||plan==nil||plan.kind!=typedIRStdSprint||!q.directSprintSiteWithPhase(f,i,phase){t.Fatal("actual checked numeric Sprint direct site",e)}
                proof,e:=phase.domain(q,f,plan)
                if e!=nil||proof.directSprintPack(i)!=nil{t.Fatal("actual private numeric uintptr pack",e)}
                values,e:=proof.packedValues(i.Inputs[0]);if e!=nil{t.Fatal(e)}
                for _,id:=range values{
                    box:=proof.defs[id]
                    if box.Op!=IRBox||len(box.Inputs)!=1||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,box.Inputs[0]),types.Typ[types.Uintptr]){
                        t.Fatal("actual canonical predeclared uintptr box")
                    };boxes++
                }
                if len(i.Results)==1{live++}else if len(i.Results)==0{discard++}else{t.Fatal("different numeric Sprint result shape")}
                sizes:=p.GoSizes;p.GoSizes=typedIRDirectSprintUintptrSizes{sizes}
                wrong:=proof.directSprintPack(i)
                p.GoSizes=sizes
                if wrong==nil||!strings.Contains(wrong.Error(),"requires checked 64-bit numeric uintptr"){t.Fatal("synthetic wrong uintptr width admitted",wrong)}
                if err:=proof.directSprintPack(i);err!=nil{t.Fatal("restored actual width",err)}
                calls++
            }}}
            if calls!=2||live!=1||discard!=1||boxes!=3{t.Fatal("actual live/discard numeric Sprint call and box roster",calls,live,discard,boxes)}
            if e:=emitTypedIR(p,q);e!=nil{t.Fatal("actual direct numeric uintptr source emission",e)}
            text:=string(p.Compiler.files["src/go/main.rs"])
            if strings.Count(text,"crate::go_interface_std::print_bytes(")!=2||!strings.Contains(text,"u64")||
                (row.composed&&!strings.Contains(text,"crate::go_parse_uint_core::parse_uint(")){
                t.Fatal("actual numeric Sprint and native returned source emission custody")
            }
        })
    }
    t.Run("named-uintptr-refusal",func(t *testing.T){
        p:=load(t,`package main
import "fmt"
type Numeric uintptr
func main(){println(fmt.Sprint(Numeric(7)))}
`)
        q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
        if e==nil{e=emitTypedIR(p,q)}
        if e==nil||len(p.Compiler.files)!=0{t.Fatal("named uintptr dynamic operand admitted")}
    })
}
