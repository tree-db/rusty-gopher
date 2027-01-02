package compiler

import(
    "strings"
    "testing"
)

// Fresh direct value-struct projection for the ordinary shared sampled
// scalar proof, with independently live same-typed fields and parent
// slots. One value receiver goes through Cut; one formal parameter
// goes through ParseInt. No pointers or source-specific adaptation.
const typedIRStockSampledPlainFieldFreshSource=`package main
import("strings";"strconv")
type record struct{first,second string;base,width int}
func(r record)split(other record)(string,string,bool){
    println("other",other.first)
    return strings.Cut(r.first,r.second)
}
func parse(r record)(int64,error){return strconv.ParseInt(r.first,r.base,r.width)}
func main(){
    r:=record{first:"left:right",second:":",base:10,width:8}
    other:=record{first:"alternate",second:"/",base:2,width:16}
    a,b,ok:=r.split(other);println("cut",a,b,ok)
    r=record{first:"-128",second:"99",base:10,width:8}
    n,e:=parse(r);println("parse",n,e==nil)
}
`
func TestTypedIRStockSampledPlainFieldFreshNativeParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-sampled-plain-field-fresh",func(*testing.T)string{return typedIRStockSampledPlainFieldFreshSource},
        "","other alternate\ncut left right true\nparse -128 true\n")
}
func TestTypedIRStockSampledPlainFieldActualSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,typedIRStockSampledPlainFieldFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||q.nativeNumError==nil||verifyTypedIR(p)!=nil{
        t.Fatal("actual shared sampled value struct fields",err)
    }
    s:=stock.stringIndex
    if s.cut==nil||s.indexActive||s.splitN!=nil||len(s.sites)!=1||s.revalidate()!=nil{
        t.Fatal("different actual direct projected sample roster")
    }
    site:=s.sites[0];f:=site.caller;op:=site.instruction
    if f.Decl==nil||f.Decl.Name.Name!="split"||f.Receiver==0||len(f.Params)!=1||len(op.Inputs)!=2{
        t.Fatal("different actual selected value receiver")
    }
    frame:=typedIRStockScalarProducerFrame(p,f,nil)
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    first,_,okFirst:=frame.producer(f,op.Inputs[0],at)
    second,_,okSecond:=frame.producer(f,op.Inputs[1],at)
    if !okFirst||!okSecond||first.Op!=IRLoad||second.Op!=IRLoad||len(first.Places)!=1||len(second.Places)!=1{
        t.Fatal("missing exact physical direct field samples")
    }
    fieldID:=first.Places[0]
    field,otherField:=f.Places[fieldID],f.Places[second.Places[0]]
    if field.Kind!=IRPlaceField||otherField.Kind!=IRPlaceField||field.Parent==0||otherField.Parent==0||
        len(field.Field)!=1||len(otherField.Field)!=1||field.Field[0]!=0||otherField.Field[0]!=1||field.Type!=otherField.Type{
        t.Fatal("different actual adjacent same-type field selection")
    }
    parentID:=field.Parent
    parent:=f.Places[parentID]
    if parent.Kind!=IRPlaceSymbol||parent.Symbol!=f.Receiver||f.Receiver==f.Params[0]{
        t.Fatal("missing exact receiver parent or independent formal")
    }
    var alternate IRPlaceID
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op!=IRLoad||len(i.Places)!=1{continue}
        pl:=f.Places[i.Places[0]]
        if pl.Kind==IRPlaceField&&pl.Parent!=0&&f.Places[pl.Parent].Symbol==f.Params[0]{
            if alternate!=0{t.Fatal("multiple actual alternate parent samples")}
            alternate=pl.Parent
        }
    }}
    if alternate==0||alternate==parentID||f.Places[alternate].Type!=parent.Type{
        t.Fatal("missing exact same-type alternate value parent")
    }
    refuse:=func(label string,restore func()){
        t.Helper()
        ordinary:=verifyTypedIR(p)
        _,freshErr:=s.checkedSite(f,site.block,site.index)
        retainedErr:=s.revalidate()
        restore()
        if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
            t.Fatal(label,ordinary,freshErr,retainedErr)
        }
    }
    wrong:=field
    wrong.Field=append([]int(nil),field.Field...)
    wrong.Field[0]=otherField.Field[0]
    f.Places[fieldID]=wrong
    refuse("ordinary-valid alternate same-type field ordinal",func(){f.Places[fieldID]=field})
    wrong=field;wrong.Parent=alternate
    f.Places[fieldID]=wrong
    refuse("ordinary-valid alternate same-type whole parent",func(){f.Places[fieldID]=field})
    wrongParent:=parent
    wrongParent.Symbol=f.Params[0]
    f.Places[parentID]=wrongParent
    refuse("ordinary-valid original parent span with alternate same-type source slot",func(){f.Places[parentID]=parent})
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked direct field scalar emission",err)}
    for _,row:=range []struct{name,source string}{
        {"promoted",`package main
import "strings"
type embedded struct{first,second string}
type record struct{embedded}
func split(r record)(string,string,bool){return strings.Cut(r.first,r.second)}
func main(){a,b,ok:=split(record{embedded{"a:b",":"}});println(a,b,ok)}
`},
        {"global",`package main
import "strings"
type record struct{first,second string}
var global record
func main(){global=record{"a:b",":"};a,b,ok:=strings.Cut(global.first,global.second);println(a,b,ok)}
`},
    }{
        t.Run(row.name,func(t *testing.T){
            pp:=typedIRStringIndexTestProgram(t,row.source)
            _,_,err:=typedIRErrorsJoinPrepareOrdinary(pp)
            if err==nil||!strings.Contains(err.Error(),"different checked strings.Cut sampled argument source/order"){
                t.Fatal("unproved adjacent projected scalar domain acquired authority",err)
            }
        })
    }
}

// The exact former adjacent pointer fixture now takes the ordinary
// checked direct pointer-field sampled scalar path. Promoted and global
// fields remain strict refusals in the original value-field test.
const typedIRStockSampledPointerFieldCutSource=`package main
import "strings"
type record struct{first,second string}
func split(r *record)(string,string,bool){return strings.Cut(r.first,r.second)}
func main(){a,b,ok:=split(&record{"a:b",":"});println(a,b,ok)}
`
func TestTypedIRStockSampledPointerFieldCutActualSource(t *testing.T){
    for _,readable:=range []bool{false,true}{
        name:="default";if readable{name="readable"}
        t.Run(name,func(t *testing.T){
            p:=typedIRStringIndexTestProgram(t,typedIRStockSampledPointerFieldCutSource)
            p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||verifyTypedIR(p)!=nil{t.Fatal("actual exact direct pointer Cut source",err)}
            s:=stock.stringIndex
            if s.cut==nil||s.indexActive||s.splitN!=nil||len(s.sites)!=1||s.revalidate()!=nil{t.Fatal("different exact pointer Cut provider")}
            site:=s.sites[0];f:=site.caller;op:=site.instruction
            if f.Decl==nil||f.Decl.Name.Name!="split"||len(f.Params)!=1||len(op.Inputs)!=2{t.Fatal("different exact original pointer formal")}
            frame:=typedIRStockScalarProducerFrame(p,f,nil);at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
            ids:=[]IRPlaceID{}
            for j,v:=range op.Inputs{
                load,point,ok:=frame.producer(f,v,at)
                if !ok||load.Op!=IRLoad||len(load.Places)!=1{t.Fatal("missing exact actual Cut field load")}
                field:=f.Places[load.Places[0]]
                if field.Kind!=IRPlaceField||field.Parent==0||len(field.Field)!=1||field.Field[0]!=j{t.Fatal("different actual direct pointer field",j)}
                deref:=f.Places[field.Parent]
                if deref.Kind!=IRPlaceDeref||deref.Base==0{t.Fatal("missing actual pointer dereference")}
                sample,_,ok:=frame.producer(f,deref.Base,point)
                if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||f.Places[sample.Places[0]].Kind!=IRPlaceSymbol||
                    f.Places[sample.Places[0]].Symbol!=f.Params[0]{t.Fatal("different actual checked pointer sample")}
                ids=append(ids,load.Places[0])
            }
            field:=f.Places[ids[0]];wrong:=field;wrong.Field=append([]int(nil),field.Field...);wrong.Field[0]=1
            f.Places[ids[0]]=wrong
            _,freshErr:=s.checkedSite(f,site.block,site.index);finalErr:=s.revalidate()
            f.Places[ids[0]]=field
            if freshErr==nil||finalErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("different copied/restored pointer field ordinal",freshErr,finalErr)}
            if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual exact pointer Cut source emission",err)}
        })
    }
}
func TestTypedIRStockSampledPointerFieldCutNativeParity(t *testing.T){
    expected:="a b true\n"
    for _,readable:=range []bool{false,true}{
        name:="default";if readable{name="readable"}
        t.Run(name,func(t *testing.T){
            typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"example.test/ordinary-sampled-pointer-field-cut",typedIRStockSampledPointerFieldCutSource,nil,1,"",&expected,true,nil,"",readable)
        })
    }
}
