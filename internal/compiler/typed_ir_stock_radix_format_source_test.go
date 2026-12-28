package compiler

import(
    "bytes"
    "go/ast"
    "go/constant"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRStockRadixFormatActualDirectSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "strconv"
func signed(n int64)string{return strconv.FormatInt(n,36)}
func unsigned(n uint64)string{return strconv.FormatUint(n,2)}
func main(){
    println(signed(-9223372036854775808),unsigned(18446744073709551615))
    strconv.FormatInt(-1,10)
    strconv.FormatUint(1,16)
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil{
        t.Fatal("actual canonical radix formatting graph",err)
    }
    o:=q.nativeNumError
    if o.formatInt==nil||o.formatUint==nil||o.formatInt.Pkg()!=o.stock||o.formatUint.Pkg()!=o.stock||
        o.stock.Scope().Lookup("FormatInt")!=o.formatInt||o.stock.Scope().Lookup("FormatUint")!=o.formatUint||
        !o.radixUsed||o.box!=nil{
        t.Fatal("different actual pure radix formatting owner")
    }
    counts:=map[typedIRRadixFormatKind]int{}
    discarded,constantControls,sourceControls:=0,0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        fn,_:=o.symbol(op.Symbol).(*types.Func)
        kind:=o.radixFormatKind(fn)
        if kind==0{continue}
        base,err:=o.checkRadixFormat(f,op)
        if err!=nil{t.Fatal("actual checked direct radix site",err)}
        counts[kind]++
        if len(op.Results)==0{discarded++;continue}
        pkg:=p.SourcePackage(f.Package)
        if pkg==nil||pkg.Info==nil{t.Fatal("missing actual radix formatting source owner")}
        var selector *ast.Ident
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if id,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[id]==fn{
                if selector!=nil{t.Fatal("duplicate actual radix source identity")}
                selector=id
            }
            return true
        })
        if selector==nil{t.Fatal("missing actual radix source identity")}
        other:=o.formatInt
        if fn==other{other=o.formatUint}
        pkg.Info.Uses[selector]=other
        ordinary:=verifyTypedIR(p)
        _,rejected:=o.checkRadixFormat(f,op)
        pkg.Info.Uses[selector]=fn
        if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil{
            t.Fatal("different actual radix selector custody",ordinary,rejected)
        }
        if got,err:=o.checkRadixFormat(f,op);err!=nil||got!=base{t.Fatal("different restored radix source",got,err)}
        sourceControls++
        frame:=o.radixFormatFrame(f)
        at:=frame.calls[op.Span]
        producer,point,ok:=frame.arguments.producer(f,op.Inputs[1],at)
        if ok&&producer.Op==IRConvert&&len(producer.Inputs)==1{
            producer,point,ok=frame.arguments.producer(f,producer.Inputs[0],point)
        }
        if !ok||producer.Op!=IRConst||producer.Constant==nil||producer.Constant.Kind()!=constant.Int{
            t.Fatal("different actual checked radix constant producer")
        }
        changed:=producer
        changed.Constant=constant.MakeInt64(10)
        if base==10{changed.Constant=constant.MakeInt64(16)}
        f.Blocks[point.block].Instrs[point.row]=changed
        ordinary=verifyTypedIR(p)
        _,rejected=o.checkRadixFormat(f,op)
        f.Blocks[point.block].Instrs[point.row]=producer
        if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil{
            t.Fatal("different actual radix checked constant custody",ordinary,rejected)
        }
        if got,err:=o.checkRadixFormat(f,op);err!=nil||got!=base{t.Fatal("different restored radix constant",got,err)}
        constantControls++
    }}}
    if counts[typedIRRadixFormatInt]!=2||counts[typedIRRadixFormatUint]!=2||
        discarded!=2||constantControls!=2||sourceControls!=2{
        t.Fatal("different exact direct radix call roster",counts,discarded,constantControls,sourceControls)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary radix source emission",err)}
    signed:=readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,"signed"))
    unsigned:=readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,"unsigned"))
    if strings.Count(signed,"crate::go_format_radix_core::format_int(")!=1||!strings.Contains(signed,",36u8)")||
        strings.Count(unsigned,"crate::go_format_radix_core::format_uint(")!=1||!strings.Contains(unsigned,",2u8)")||
        !bytes.Equal(p.Compiler.files["src/go_format_radix_core.rs"],typedIRFormatRadixCoreRust){
        t.Fatal("different actual radix render/standalone asset")
    }
    for _,row:=range []struct{name,body,reason string}{
        {"invalid-low",`println(strconv.FormatInt(5,1))`,"requires checked constant base 2..36"},
        {"invalid-high",`println(strconv.FormatUint(5,37))`,"requires checked constant base 2..36"},
        {"dynamic",`b:=16;println(strconv.FormatInt(5,b))`,"unproved constant base"},
        {"retained",`var f func(int64,int)string=strconv.FormatInt;println(f(5,10))`,""},
        {"unowned-append",`a:=strconv.AppendInt(nil,5,10);println(len(a))`,""},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,"package main\nimport \"strconv\"\nfunc main(){"+row.body+"}\n")
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil&&q!=nil{err=emitTypedIR(p,q)}
            if err==nil||row.reason!=""&&!strings.Contains(err.Error(),row.reason){
                t.Fatal("adjacent radix source unexpectedly admitted or different refusal",row.reason,err)
            }
        })
    }
}
