package compiler

import (
    "bytes"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const typedIRStockParseFloatNeutralSource=`package main
import ("fmt";conv "strconv")
func main(){
    one,two:="1.125","0x1.4p1"
    w,other:=32,65
    a,ae:=conv.ParseFloat(one,w);fmt.Println(a,ae)
    b,be:=conv.ParseFloat(two,other);fmt.Println(b,be)
    c,ce:=conv.ParseFloat("wat",64);fmt.Println(c,ce)
    d,de:=conv.ParseFloat("0x1p1024",64);fmt.Println(d,de)
    e,ee:=conv.ParseFloat("-0x0p99999",-1);fmt.Println(e,ee)
    f,fe:=conv.ParseFloat("NaN",32);fmt.Println(f,fe)
    g,ge:=conv.ParseFloat("0x1.000001p0",32);fmt.Println(g,ge)
    conv.ParseFloat(two,w)
}
`
const typedIRStockParseFloatNeutralStdout="1.125 <nil>\n2.5 <nil>\n0 strconv.ParseFloat: parsing \"wat\": invalid syntax\n+Inf strconv.ParseFloat: parsing \"0x1p1024\": value out of range\n-0 <nil>\nNaN <nil>\n1 <nil>\n"

func TestTypedIRStockParseFloatSourceAndPhysicalSites(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRStockParseFloatNeutralSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil||q.nativeReturned==nil||q.nativeNumError==nil{
        t.Fatal("actual ordinary ParseFloat source preparation",err)
    }
    o:=q.nativeNumError
    f:=readableStraightActualFunction(t,p,"main")
    if len(o.parseFloatSites)!=1||len(o.parseFloatSites[f])!=8||o.parseFloat==nil||
        o.signedParseKind(o.parseFloat)!=typedIRStockScalarParseFloat||o.revalidateParseFloatSites()!=nil{
        t.Fatal("different actual ParseFloat physical roster")
    }
    first,second:=(*IRInstr)(nil),(*IRInstr)(nil)
    count,discard:=0,0
    for bi:=range f.Blocks[1:]{for row:=range f.Blocks[bi+1].Instrs{
        i:=&f.Blocks[bi+1].Instrs[row]
        if o.symbol(i.Symbol)!=o.parseFloat{continue}
        if o.checkSignedParse(f,*i)!=nil||!o.matchesParseFloatSite(f,*i){t.Fatal("missing actual sampled ParseFloat instruction")}
        if len(i.Results)==0{discard++}
        if count==0{first=i}else if count==1{second=i}
        count++
    }}
    if count!=8||discard!=1||first==nil||second==nil||first.Inputs[0]==second.Inputs[0]||first.Inputs[1]==second.Inputs[1]{
        t.Fatal("missing distinct actual ParseFloat sampled operands",count,discard)
    }
    if len(q.nativeReturned.contracts)!=1||len(q.nativeReturned.receipts)!=7{t.Fatal("different actual returned ParseFloat family roster")}
    for _,r:=range q.nativeReturned.receipts{
        fam,ok:=r.contract.provider.(*typedIRNumErrorReturnFamily)
        if !ok||fam.origin!=o.parseFloat||r.ordinal!=1||len(r.actual.Results)!=2||r.site.result!=r.actual.Results[1]||
            fam.checkedProducer(o,f,r.actual,1)!=nil||fam.checkedProducer(o,f,r.actual,0)==nil{
            t.Fatal("different actual canonical ParseFloat error slot")
        }
    }
    for j,name:=range []string{"earlier raw string","earlier width"}{
        t.Run(name,func(t *testing.T){
            old:=*second;copy:=typedIRRecoverCopiedInstruction(old);copy.Inputs[j]=first.Inputs[j];*second=copy
            ordinary:=verifyTypedIR(p)
            site:=o.checkSignedParse(f,*second)
            rejoin:=o.revalidateParseFloatSites()
            matches:=o.matchesParseFloatSite(f,*second)
            *second=old
            if ordinary!=nil||site==nil||rejoin==nil||matches||verifyTypedIR(p)!=nil||o.revalidateParseFloatSites()!=nil{
                t.Fatal("ordinary-valid copied ParseFloat sample contradiction",ordinary,site,rejoin,matches)
            }
        })
    }
    at:=o.signedParseFrame(f).calls[second.Span]
    old:=o.parseFloatSites[f][at]
    delete(o.parseFloatSites[f],at)
    bad:=o.revalidateParseFloatSites()
    o.parseFloatSites[f][at]=old
    if bad==nil||o.revalidateParseFloatSites()!=nil{t.Fatal("copied missing final ParseFloat site acquired authority")}
    installed:=q.stock
    q.stock=nil
    uninstalled:=o.revalidateParseFloatSites()
    q.stock=installed
    copiedTransaction:=*stock
    copiedOwner:=o.revalidateParseFloatSitesAt(&copiedTransaction)
    if uninstalled==nil||copiedOwner==nil||o.revalidateParseFloatSites()!=nil{
        t.Fatal("uninstalled or copied ParseFloat transaction acquired final authority",uninstalled,copiedOwner)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ParseFloat source emission",err)}
    if !bytes.Equal(p.Compiler.files["src/go_parse_float_core.rs"],typedIRParseFloatCoreRust)||
        !bytes.Equal(p.Compiler.files["src/go_parse_uint_core.rs"],typedIRParseUintCoreRust)||
        !bytes.Equal(p.Compiler.files["LICENSE-Go"],typedIRSlicesEqualLicense)||
        bytes.Count(p.Compiler.files["src/go/main.rs"],[]byte("crate::go_parse_float_core::parse_float("))!=8{
        t.Fatal("different actual optional ParseFloat runtime/linked callers")
    }
}
func TestTypedIRStockParseFloatAdjacentAndOptional(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string}{
        {"retained parser",`package main
import "strconv"
func main(){f:=strconv.ParseFloat;_,_=f("1",64)}
`},
        {"other stock parser",`package main
import "strconv"
func main(){_,_=strconv.ParseComplex("1",64)}
`},
        {"unsupported returned cause",`package main
import("fmt";"strconv")
func main(){_,e:=strconv.ParseBool("wrong");fmt.Println(e)}
`},
    }{
        t.Run(tc.name,func(t *testing.T){
            p:=readableStraightActualSource(t,tc.source)
            _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil{t.Fatal("adjacent operation acquired new ParseFloat grant")}
        })
    }
    p:=readableStraightActualSource(t,`package main
import "strconv"
func main(){x,e:=strconv.ParseUint("7",10,64);println(x,e==nil)}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||q.nativeNumError==nil||len(q.nativeNumError.parseFloatSites)!=0{t.Fatal("prior integer-only stock ownership",err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("prior integer-only source emission",err)}
    if _,ok:=p.Compiler.files["src/go_parse_float_core.rs"];ok{t.Fatal("unentered ParseFloat runtime asset")}
    if !bytes.Equal(p.Compiler.files["src/go_parse_uint_core.rs"],typedIRParseUintCoreRust){t.Fatal("different existing integer runtime asset")}
    if typedIRNumErrorReturnFamilyCandidate(q.nativeNumError.parseFloat,0)||typedIRNumErrorReturnFamilyCandidate(q.nativeNumError.parseBool,1){
        t.Fatal("different exact ParseFloat return family ordinal scope")
    }
}

// The ordinary linked fixture checks the exact generated runtime closure,
// not just the text of the new call. Actual native and Rust debug/release
// are measured by the existing Go-free locked/offline parity harness.
func typedIRStockParseFloatLinkedFixture(t *testing.T,module,source string)typedIRNumericParityArchiveFixture{
    t.Helper()
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("canonical ParseFloat fixture root",root,err)}
    inputs:=map[string][]byte{
        filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.26.0\n"),
        filepath.Join(root,"main.go"):[]byte(source),
    }
    for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
    return typedIRNumericParityArchiveFixture{
        root:root,inputs:inputs,mainRust:"src/go/main.rs",
        linkedRust:[]string{"src/go/main.rs","src/go_parse_float_core.rs","src/go_parse_uint_core.rs"},
        verifyEmission:func(t *testing.T,generated string){
            for path,want:=range map[string][]byte{
                "src/go_parse_float_core.rs":typedIRParseFloatCoreRust,
                "src/go_parse_uint_core.rs":typedIRParseUintCoreRust,
                "LICENSE-Go":typedIRSlicesEqualLicense,
            }{
                got,err:=os.ReadFile(filepath.Join(generated,path))
                if err!=nil||!bytes.Equal(got,want){t.Fatal("different ParseFloat runtime/notice linked asset",path,err)}
            }
            manifest,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
            var m struct{Schema,Backend string;Files []Entry}
            if err!=nil||json.Unmarshal(manifest,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=1{
                t.Fatal("different exact ParseFloat source manifest",err)
            }
            row:=m.Files[0]
            if row.Go!="main.go"||row.Rust!="src/go/main.rs"||row.Package!=module||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source))){
                t.Fatal("different exact ParseFloat source counterpart",row)
            }
            raw,err:=os.ReadFile(filepath.Join(generated,"src/go/main.rs"))
            if err!=nil||!bytes.Contains(raw,[]byte("crate::go_parse_float_core::parse_float(")){t.Fatal("missing ordinary ParseFloat source counterpart",err)}
        },
    }
}
func TestTypedIRStockParseFloatProductionParity(t *testing.T){
    for _,tc:=range []struct{name,module,source,stdout string}{
        {"neutral","example.test/ordinary-parse-float",typedIRStockParseFloatNeutralSource,typedIRStockParseFloatNeutralStdout},
        {"original-number-parsing","example.test/original-gobyexample-number-parsing",typedIRStockOriginalNumberParsingSource(t),"1.234\n123\n456\n789\n135\nstrconv.Atoi: parsing \"wat\": invalid syntax\n"},
    }{
        t.Run(tc.name,func(t *testing.T){
            for _,readable:=range []bool{false,true}{
                t.Run(fmt.Sprintf("readable=%v",readable),func(t *testing.T){
                    fixture:=func(t *testing.T)typedIRNumericParityArchiveFixture{return typedIRStockParseFloatLinkedFixture(t,tc.module,tc.source)}
                    empty:=""
                    typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,strings.Count(empty,"\n"),tc.stdout,&empty,true,fixture,"",readable)
                })
            }
        })
    }
}
func typedIRStockOriginalNumberParsingSource(t *testing.T)string{
    t.Helper()
    p:=filepath.Join("..","..","oracle","go-by-example-numeric-custom","numeric","number-parsing","number-parsing.go.in")
    raw,err:=os.ReadFile(p)
    if err!=nil||len(raw)!=972||fmt.Sprintf("%x",sha256.Sum256(raw))!="75ada008e5d6cb389050ddeadb56a5465becd62da26a40a928fb301e27e3598e"{
        t.Fatal("different exact original GoByExample Number Parsing source",err)
    }
    return string(raw)
}

// Compact independent decimal-bit regression through actual ordinary
// generated code. Expected bits come from dyadic midpoint and adjacent
// representable-value boundaries, not the Rust converter or text formatting.
// The 801-digit integer case independently exercises Go's capped decimal
// fallback (the mathematical input would otherwise be close to one).
func typedIRStockParseFloatDecimalBitsFixture()(string,string){
    long:="1"+strings.Repeat("0",799)+"1e-800"
    rows:=[]struct{label,text string;width int;bits uint64;kind string}{
        {"tie32-below","1.000000059604644775390624",32,0x3ff0000000000000,"nil"},
        {"tie32","1.000000059604644775390625",32,0x3ff0000000000000,"nil"},
        {"tie32-above","1.000000059604644775390626",32,0x3ff0000020000000,"nil"},
        {"tie64-below","1.00000000000000011102230246251565404236316680908203124",64,0x3ff0000000000000,"nil"},
        {"tie64","1.00000000000000011102230246251565404236316680908203125",64,0x3ff0000000000000,"nil"},
        {"tie64-above","1.00000000000000011102230246251565404236316680908203126",64,0x3ff0000000000001,"nil"},
        {"underflow32-below","7.006492321624085e-46",32,0x0000000000000000,"nil"},
        {"underflow32-above","7.006492321624086e-46",32,0x36a0000000000000,"nil"},
        {"underflow32-negative","-7.006492321624085e-46",32,0x8000000000000000,"nil"},
        {"underflow64-below","2.4703282292062327e-324",64,0x0000000000000000,"nil"},
        {"underflow64-above","2.4703282292062328e-324",64,0x0000000000000001,"nil"},
        {"underflow64-negative","-2.4703282292062327e-324",64,0x8000000000000000,"nil"},
        {"normal32-below","1.17549428e-38",32,0x380fffffc0000000,"nil"},
        {"normal32-above","1.17549429e-38",32,0x3810000000000000,"nil"},
        {"normal64-below","2.2250738585072011e-308",64,0x000fffffffffffff,"nil"},
        {"normal64-above","2.2250738585072012e-308",64,0x0010000000000000,"nil"},
        {"overflow32-below","3.4028235677973366e38",32,0x47efffffe0000000,"nil"},
        {"overflow32-above","3.4028235677973367e38",32,0x7ff0000000000000,"range"},
        {"overflow64-below","1.7976931348623158e308",64,0x7fefffffffffffff,"nil"},
        {"overflow64-above","1.7976931348623159e308",64,0x7ff0000000000000,"range"},
        {"syntax32","1e+",32,0x0000000000000000,"syntax"},
        {"syntax64","1e99999x",64,0x0000000000000000,"syntax"},
        {"fallback32",long,32,0x3fb99999a0000000,"nil"},
        {"fallback64",long,64,0x3fb999999999999a,"nil"},
    }
    var source,expected strings.Builder
    source.WriteString(`package main
import("math";"strconv")
func observe(label,s string,w int){
    n,e:=strconv.ParseFloat(s,w)
    bits:=math.Float64bits(n)
    if e==nil {println(label,w,bits,"nil");return}
    record,ok:=e.(*strconv.NumError)
    if !ok||record==nil {println(label,w,bits,"wrong-carrier");return}
    if record.Func!="ParseFloat"||record.Num!=s||record.Unwrap()!=record.Err {
        println(label,w,bits,"wrong-payload");return
    }
    if record.Err==strconv.ErrSyntax {println(label,w,bits,"syntax");return}
    if record.Err==strconv.ErrRange {println(label,w,bits,"range");return}
    println(label,w,bits,"wrong-cause")
}
func main(){
`)
    for _,row:=range rows{
        fmt.Fprintf(&source,"observe(%q,%q,%d)\n",row.label,row.text,row.width)
        fmt.Fprintf(&expected,"%s %d %d %s\n",row.label,row.width,row.bits,row.kind)
    }
    source.WriteString("}\n")
    return source.String(),expected.String()
}

func TestTypedIRStockParseFloatDecimalBitsSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    source,_:=typedIRStockParseFloatDecimalBitsFixture()
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeNumError==nil||verifyTypedIR(p)!=nil{
        t.Fatal("actual decimal bit observation source preparation",err)
    }
    o:=q.nativeNumError
    f:=readableStraightActualFunction(t,p,"observe")
    if len(o.parseFloatSites)!=1||len(o.parseFloatSites[f])!=1||o.revalidateParseFloatSites()!=nil{
        t.Fatal("actual dynamic decimal ParseFloat observer occurrence")
    }
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual linked decimal bit/error observer source",err)}
    body:=p.Compiler.files["src/go/main.rs"]
    if bytes.Count(body,[]byte("crate::go_parse_float_core::parse_float("))!=1||
        !bytes.Contains(body,[]byte(".to_bits()"))||
        !bytes.Equal(p.Compiler.files["src/go_parse_float_core.rs"],typedIRParseFloatCoreRust)||
        !bytes.Equal(p.Compiler.files["src/go_parse_uint_core.rs"],typedIRParseUintCoreRust){
        t.Fatal("different actual direct runtime bit observation and parser asset")
    }
}

func TestTypedIRStockParseFloatDecimalBitsProductionParity(t *testing.T){
    source,expected:=typedIRStockParseFloatDecimalBitsFixture()
    if strings.Count(expected,"\n")!=24{t.Fatal("different compact decimal boundary roster")}
    for _,readable:=range []bool{false,true}{
        t.Run(fmt.Sprintf("readable=%v",readable),func(t *testing.T){
            fixture:=func(t *testing.T)typedIRNumericParityArchiveFixture{
                return typedIRStockParseFloatLinkedFixture(t,"example.test/ordinary-parse-float-decimal-bits",source)
            }
            typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,24,"",&expected,true,fixture,"",readable)
        })
    }
}
