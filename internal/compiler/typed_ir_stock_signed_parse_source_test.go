package compiler

import(
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRStockSignedParseActualDirectSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "strconv"
func decimal(s string)(int,error){return strconv.Atoi(s)}
func signed(s string,b,w int)(int64,error){return strconv.ParseInt(s,b,w)}
func first()string{return "7"}
func second()string{return "8"}
func sampled()(int,error){return strconv.Atoi(first())}
func pick(a,b string)string{return a}
func nested(a,b string)(int,error){return strconv.Atoi(pick(a,b))}
func main(){
    a,e:=decimal("-17")
    println(a,e==nil)
    b,e:=signed("-0b101",0,8)
    println(b,e==nil)
    a,e=sampled()
    println(a,e==nil,second())
    a,e=nested("7","8")
    println(a,e==nil)
    strconv.Atoi("discarded")
    strconv.ParseInt("discarded",10,64)
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil{
        t.Fatal("actual canonical signed parse graph",err)
    }
    o:=q.nativeNumError
    if o.atoi==nil||o.parseInt==nil||o.atoi.Pkg()!=o.stock||o.parseInt.Pkg()!=o.stock||
        o.stock.Scope().Lookup("Atoi")!=o.atoi||o.stock.Scope().Lookup("ParseInt")!=o.parseInt||
        o.box==nil||o.box.Dynamic==nil||o.box.Dynamic.ID!=o.pointerID||!types.Identical(o.box.Dynamic.Go,o.ptr){
        t.Fatal("different canonical signed parse and dynamic error owner")
    }
    counts:=map[typedIRSignedParseKind]int{}
    discarded,swappedControls,retargetedLoads,retargetedCalls,swappedNested:=0,0,0,0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for row,op:=range block.Instrs{
        fn,_:=o.symbol(op.Symbol).(*types.Func)
        kind:=o.signedParseKind(fn)
        if kind==0{continue}
        if err=o.checkSignedParse(f,op);err!=nil{t.Fatal("actual checked direct signed parse site",err)}
        counts[kind]++
        if len(op.Results)==0{discarded++;continue}
        pkg:=p.SourcePackage(f.Package)
        if pkg==nil||pkg.Info==nil{t.Fatal("missing actual signed parse source owner")}
        var selector *ast.Ident
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if id,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[id]==fn{
                if selector!=nil{t.Fatal("duplicate actual signed source identity")}
                selector=id
            }
            return true
        })
        if selector==nil{t.Fatal("missing actual signed parse source identity")}
        other:=o.atoi
        if fn==other{other=o.parseInt}
        pkg.Info.Uses[selector]=other
        ordinary:=verifyTypedIR(p)
        rejected:=o.checkSignedParse(f,op)
        pkg.Info.Uses[selector]=fn
        if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,op)!=nil{
            t.Fatal("different independent actual signed parse source custody",ordinary,rejected)
        }
        if kind==typedIRSignedParseInt{
            // A same-type base/width swap remains ordinary-verifier-valid,
            // but is not the original checked sampled argument order.
            switched:=op
            switched.Inputs=append([]IRValueID(nil),op.Inputs...)
            switched.Inputs[1],switched.Inputs[2]=switched.Inputs[2],switched.Inputs[1]
            f.Blocks[block.ID].Instrs[row]=switched
            ordinary=verifyTypedIR(p)
            rejected=o.checkSignedParse(f,switched)
            f.Blocks[block.ID].Instrs[row]=op
            if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,op)!=nil{
                t.Fatal("different actual signed parse argument order custody",ordinary,rejected)
            }
            swappedControls++
            frame:=o.signedParseFrame(f)
            at:=frame.calls[op.Span]
            baseLoad,_,baseOK:=frame.arguments.producer(f,op.Inputs[1],at)
            widthLoad,_,widthOK:=frame.arguments.producer(f,op.Inputs[2],at)
            if !baseOK||!widthOK||baseLoad.Op!=IRLoad||widthLoad.Op!=IRLoad||
                len(baseLoad.Places)!=1||len(widthLoad.Places)!=1{t.Fatal("different actual sampled base/width loads")}
            placeID:=baseLoad.Places[0]
            oldPlace:=f.Places[placeID]
            changed:=oldPlace
            changed.Symbol=f.Places[widthLoad.Places[0]].Symbol
            if changed.Symbol==oldPlace.Symbol{t.Fatal("identical actual base/width slots")}
            f.Places[placeID]=changed
            ordinary=verifyTypedIR(p)
            rejected=o.checkSignedParse(f,op)
            f.Places[placeID]=oldPlace
            if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,op)!=nil{
                t.Fatal("different actual signed parse identifier custody",ordinary,rejected)
            }
            retargetedLoads++
        }
        if f.Decl!=nil&&f.Decl.Name.Name=="sampled"{
            frame:=o.signedParseFrame(f)
            at:=frame.calls[op.Span]
            producer,where,ok:=frame.arguments.producer(f,op.Inputs[0],at)
            target:=readableStraightActualFunction(t,p,"second")
            if !ok||producer.Op!=IRCall||target==nil||producer.Symbol==target.Symbol{
                t.Fatal("different actual nested sampled direct call")
            }
            switched:=producer
            switched.Symbol=target.Symbol
            switched.Instance=target.Instance
            f.Blocks[where.block].Instrs[where.row]=switched
            ordinary=verifyTypedIR(p)
            rejected=o.checkSignedParse(f,op)
            f.Blocks[where.block].Instrs[where.row]=producer
            if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,op)!=nil{
                t.Fatal("different actual signed parse dynamic direct call custody",ordinary,rejected)
            }
            retargetedCalls++
        }
        if f.Decl!=nil&&f.Decl.Name.Name=="nested"{
            frame:=o.signedParseFrame(f)
            at:=frame.calls[op.Span]
            producer,where,ok:=frame.arguments.producer(f,op.Inputs[0],at)
            if !ok||producer.Op!=IRCall||len(producer.Inputs)!=2||producer.Inputs[0]==producer.Inputs[1]{
                t.Fatal("different actual nested two-input generated call")
            }
            switched:=producer
            switched.Inputs=append([]IRValueID(nil),producer.Inputs...)
            switched.Inputs[0],switched.Inputs[1]=switched.Inputs[1],switched.Inputs[0]
            f.Blocks[where.block].Instrs[where.row]=switched
            ordinary=verifyTypedIR(p)
            rejected=o.checkSignedParse(f,op)
            f.Blocks[where.block].Instrs[where.row]=producer
            if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,op)!=nil{
                t.Fatal("different exact signed parse nested input source/order custody",ordinary,rejected)
            }
            swappedNested++
        }
    }}}
    if counts[typedIRSignedParseAtoi]!=4||counts[typedIRSignedParseInt]!=2||discarded!=2||swappedControls!=1||retargetedLoads!=1||retargetedCalls!=1||swappedNested!=1{
        t.Fatal("different actual direct signed parse call roster",counts,discarded,swappedControls,retargetedLoads,retargetedCalls,swappedNested)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual canonical signed parse source emission",err)}
    decimal:=readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,"decimal"))
    signed:=readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,"signed"))
    if strings.Count(decimal,"crate::go_parse_uint_core::parse_int(&input,10,0)")!=1||
        strings.Count(signed,"crate::go_parse_uint_core::parse_int(&input,")!=1||
        !strings.Contains(decimal,`b"Atoi".to_vec()`)||!strings.Contains(signed,`b"ParseInt".to_vec()`)||
        len(p.Compiler.files["src/go_parse_uint_core.rs"])==0{
        t.Fatal("different actual direct signed parse renderer and label custody")
    }
    for _,row:=range []struct{name,body string}{
        {"retained-atoi",`var f func(string)(int,error)=strconv.Atoi; a,e:=f("1");println(a,e==nil)`},
        {"retained-parse-int",`var f func(string,int,int)(int64,error)=strconv.ParseInt;a,e:=f("1",10,64);println(a,e==nil)`},
        {"unowned-other-operation",`println(strconv.FormatInt(4,10))`},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,"package main\nimport \"strconv\"\nfunc main(){"+row.body+"}\n")
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil&&q!=nil{err=emitTypedIR(p,q)}
            if err==nil{t.Fatal("adjacent retained callable or unowned strconv operation acquired authority")}
        })
    }
}
