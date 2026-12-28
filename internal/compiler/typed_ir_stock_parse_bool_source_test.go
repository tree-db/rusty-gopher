package compiler

import (
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRStockParseBoolActualDirectSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "strconv"
func direct(a,b string)(bool,error){println(b);return strconv.ParseBool(a)}
func pick(a,b string)string{return a}
func nested(a,b string)(bool,error){return strconv.ParseBool(pick(a,b))}
func literal()(bool,error){return strconv.ParseBool("True")}
func main(){
    a,e:=direct("true","other")
    println(a,e==nil)
    a,e=nested("false","true")
    println(a,e==nil)
    a,e=literal()
    println(a,e==nil)
    strconv.ParseBool("discarded")
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil{
        t.Fatal("actual canonical ParseBool graph",err)
    }
    o:=q.nativeNumError
    if o.parseBool==nil||o.parseBool.Pkg()!=o.stock||o.stock.Scope().Lookup("ParseBool")!=o.parseBool||
        o.box==nil||o.box.Dynamic==nil||o.box.Dynamic.ID!=o.pointerID||!types.Identical(o.box.Dynamic.Go,o.ptr){
        t.Fatal("different actual canonical ParseBool and dynamic error owner")
    }
    checked,discarded,sourceControls,placeControls,nestedControls:=0,0,0,0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        fn,_:=o.symbol(op.Symbol).(*types.Func)
        if fn!=o.parseBool{continue}
        if o.signedParseKind(fn)!=typedIRStockScalarParseBool||o.checkSignedParse(f,op)!=nil{t.Fatal("different checked canonical ParseBool call",op.Span)}
        checked++
        if len(op.Results)==0{discarded++;continue}
        if len(op.Results)!=2||!o.value(f,op.Results[0],types.Typ[types.Bool])||
            !o.value(f,op.Results[1],types.Universe.Lookup("error").Type()){t.Fatal("different exact ParseBool result types")}
        if f.Decl==nil{t.Fatal("missing actual ParseBool source declaration")}
        frame:=o.signedParseFrame(f)
        at:=frame.calls[op.Span]
        producer,where,ok:=frame.arguments.producer(f,op.Inputs[0],at)
        if !ok{t.Fatal("missing actual ParseBool input producer")}
        switch f.Decl.Name.Name{
        case "direct":
            pkg:=p.SourcePackage(f.Package)
            var selector *ast.Ident
            ast.Inspect(f.Body,func(n ast.Node)bool {
                if id,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[id]==fn{
                    if selector!=nil{t.Fatal("duplicate actual ParseBool selector")}
                    selector=id
                }
                return true
            })
            if selector==nil{t.Fatal("missing exact ParseBool source selector")}
            pkg.Info.Uses[selector]=o.atoi
            ordinary:=verifyTypedIR(p)
            rejected:=o.checkSignedParse(f,op)
            pkg.Info.Uses[selector]=fn
            if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,op)!=nil{t.Fatal("different actual ParseBool source callable custody",ordinary,rejected)}
            sourceControls++
            if producer.Op!=IRLoad||len(producer.Places)!=1||len(f.Params)!=2{t.Fatal("different actual ParseBool direct parameter custody")}
            placeID:=producer.Places[0]
            oldPlace:=f.Places[placeID]
            changed:=oldPlace
            if changed.Symbol!=f.Params[0]||f.Params[1]==f.Params[0]{t.Fatal("different actual direct sampled symbol slots")}
            changed.Symbol=f.Params[1]
            f.Places[placeID]=changed
            ordinary=verifyTypedIR(p)
            rejected=o.checkSignedParse(f,op)
            f.Places[placeID]=oldPlace
            if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,op)!=nil{t.Fatal("different actual ParseBool sampled identifier custody",ordinary,rejected)}
            placeControls++
        case "nested":
            if producer.Op!=IRCall||len(producer.Inputs)!=2||producer.Inputs[0]==producer.Inputs[1]{t.Fatal("different actual ParseBool nested producer")}
            changed:=producer
            changed.Inputs=append([]IRValueID(nil),producer.Inputs...)
            changed.Inputs[0],changed.Inputs[1]=changed.Inputs[1],changed.Inputs[0]
            f.Blocks[where.block].Instrs[where.row]=changed
            ordinary:=verifyTypedIR(p)
            rejected:=o.checkSignedParse(f,op)
            f.Blocks[where.block].Instrs[where.row]=producer
            if ordinary!=nil||rejected==nil||verifyTypedIR(p)!=nil||o.checkSignedParse(f,op)!=nil{t.Fatal("different actual ParseBool nested input custody",ordinary,rejected)}
            nestedControls++
        }
    }}}
    if checked!=4||discarded!=1||sourceControls!=1||placeControls!=1||nestedControls!=1{
        t.Fatal("different actual ParseBool call/control roster",checked,discarded,sourceControls,placeControls,nestedControls)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual canonical ParseBool source emission",err)}
    direct:=readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,"direct"))
    if strings.Count(direct,"crate::go_parse_uint_core::parse_bool(&input)")!=1||
        !strings.Contains(direct,`b"ParseBool".to_vec()`)||len(p.Compiler.files["src/go_parse_uint_core.rs"])==0{
        t.Fatal("different exact ParseBool renderer and carrier")
    }
    for _,row:=range []struct{name,body string}{
        {"retained-parse-bool",`var f func(string)(bool,error)=strconv.ParseBool;a,e:=f("true");println(a,e==nil)`},
        {"unowned-format-bool",`println(strconv.FormatBool(true))`},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,"package main\nimport \"strconv\"\nfunc main(){"+row.body+"}\n")
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil&&q!=nil{err=emitTypedIR(p,q)}
            if err==nil{t.Fatal("adjacent retained callable or unowned stock operation acquired authority")}
        })
    }
}
