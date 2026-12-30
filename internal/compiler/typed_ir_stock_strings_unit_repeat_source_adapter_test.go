package compiler

import (
    "go/constant"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Genuine independent same-package library unit source with raw
// values, aliases, distinct direct operations and nonpanic Repeat.
// No wildcard matching logic or copied upstream test.
const typedIRStringUnitRepeatLibrary=`package parts
import s "strings"
type Raw = string
type Count = int
func blocks(text,sep Raw) []Raw { return s.Split(text,sep) }
func affix(text,front,back Raw) bool { return s.HasPrefix(text,front)&&s.HasSuffix(text,back) }
func pos(text,part Raw) int { return s.Index(text,part) }
func limit(text,sep Raw,n Count)[]Raw{return s.SplitN(text,sep,n)}
func repeated()Raw{return s.Repeat("\xff\x00雪",Count(2))}
func one(text Raw)Raw{return s.Repeat(text,1)}
func zero(text Raw)Raw{return s.Repeat(text,0)}
func hugeEmpty()Raw{return s.Repeat("",1<<62)}
func small()Raw{return s.Repeat("ab",3)}
`
const typedIRStringUnitRepeatTests=`package parts
import "testing"
func TestRepeatedBoundaries(t *testing.T){
    raw:=repeated()
    if raw!="\xff\x00雪\xff\x00雪" || len(raw)!=10 { t.Error("raw repetition") }
    got:=blocks(raw,"雪")
    if len(got)!=3 || got[0]!="\xff\x00" || got[1]!="\xff\x00" || got[2]!="" { t.Error("split") }
    if !affix(raw,"\xff","雪") || pos(raw,"\x00")!=1 { t.Error("raw edges") }
    v:=limit(raw,"雪",2)
    if len(v)!=2 || v[1]!="\xff\x00雪" { t.Error("limited") }
}
func TestSafeCounts(t *testing.T){
    raw:=Raw("\x00\xff")
    if one(raw)!=raw || zero(raw)!="" || hugeEmpty()!="" || small()!="ababab"{t.Error("safe counts")}
}
`

func TestTypedIRStockStringsUnitMixedRepeatActualSource(t *testing.T){
    dir,p,b:=typedIRStringDirectUnitLoad(t,typedIRStringUnitRepeatLibrary,typedIRStringUnitRepeatTests)
    if p.Entry!=0||len(p.TestRoots)!=2||!typedIRMathPureOrdinaryUnit(p,p.StockProfile){t.Fatal("different actual original library unit profile")}
    s,err:=typedIRStringDirectUnitOwner(t,p,b)
    if err!=nil||s==nil||s.unit==nil||s.unitRepeat==nil||s.repeat==nil||s.source==nil||!s.source.unit||
        !s.sealed||len(s.unitRepeat.sites)!=5||len(s.sites)!=10||len(s.references)!=0||len(s.unrooted)!=0||s.revalidate()!=nil{
        t.Fatal("different actual direct mixed unit strings owner",err)
    }
    counts:=map[int64]int{}
    for _,site:=range s.sites{
        if site.origin!=s.repeat{continue}
        key:=typedIRStringUnitRepeatPoint{site.caller,site.block,site.index}
        r,ok:=s.unitRepeat.sites[key]
        if !ok||r.physical==nil||!site.same(r.physical)||!s.unit.ownsSite(site.caller,s.repeat.Pkg())||
            !s.owns(site.source.Type,s.repeat.Pkg()){t.Fatal("missing actual independently checked Repeat site")}
        counts[r.bound.count]++
    }
    if len(counts)!=5||counts[0]!=1||counts[1]!=1||counts[2]!=1||counts[3]!=1||counts[1<<62]!=1{
        t.Fatal("different complete actual checked Repeat counts",counts)
    }
    t.Run("copied-count-and-raw-string",func(t *testing.T){
        copied:=0
        for _,site:=range s.sites{
            if site.origin!=s.repeat{continue}
            key:=typedIRStringUnitRepeatPoint{site.caller,site.block,site.index}
            r:=s.unitRepeat.sites[key]
            if r.bound.count!=2{continue}
            f:=site.caller
            for j,newValue:=range []constant.Value{constant.MakeString("changed"),constant.MakeInt64(3)}{
                point:=r.sample[j]
                op:=&f.Blocks[point.block].Instrs[point.row]
                if op.Op!=IRConst||op.Constant==nil{t.Fatal("missing actual physical checked constant sample")}
                old:=op.Constant;op.Constant=newValue
                ordinary:=verifyTypedIR(p)
                _,e:=s.checkedSite(f,site.block,site.index)
                stale:=s.revalidate()
                op.Constant=old
                if ordinary!=nil||e==nil||stale==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
                    t.Fatal("copied ordinary Repeat source sample",ordinary,e,stale)
                }
                copied++
            }
        }
        if copied!=2{t.Fatal("different actual raw string/count copied census",copied)}
    })
    t.Run("copied-bound",func(t *testing.T){
        for key,v:=range s.unitRepeat.sites{
            old:=v;v.bound.outputBytes++;s.unitRepeat.sites[key]=v
            e:=s.revalidate()
            s.unitRepeat.sites[key]=old
            if e==nil||s.revalidate()!=nil{t.Fatal("copied checked unit Repeat bound")}
            return
        }
        t.Fatal("missing actual unit Repeat bound receipt")
    })
    out:=filepath.Join(t.TempDir(),"emitted")
    if status:=runTypedIR(dir,".",out,"none","","unit");status!=0{t.Fatal("actual ordinary mixed unit translation",status)}
    code:=[]byte{}
    if err:=filepath.WalkDir(filepath.Join(out,"src"),func(path string,d os.DirEntry,e error)error{
        if e!=nil{return e}
        if !d.IsDir()&&strings.HasSuffix(path,".rs"){raw,e:=os.ReadFile(path);if e!=nil{return e};code=append(code,raw...)}
        return nil
    });err!=nil{t.Fatal(err)}
    text:=string(code)
    if strings.Count(text,"__rg_repeat_s.repeat(__rg_repeat_count)")!=5||
        !strings.Contains(text,"TestRepeatedBoundaries")||!strings.Contains(text,"TestSafeCounts")||
        !strings.Contains(text,"let __rg_n = -1i64;")||!strings.Contains(text,".starts_with(")||!strings.Contains(text,".ends_with("){
        t.Fatal("different actual mixed unit native source markers")
    }
}

func TestTypedIRStockStringsUnitMixedRepeatAdjacentSource(t *testing.T){
    for _,row:=range []struct{name,body string}{
        {"negative-empty",`return s.Repeat("",-1)`},
        {"overflow",`return s.Repeat("abcd",1<<62)`},
        {"outside-bound",`return s.Repeat("x",(16<<20)+1)`},
        {"unknown-input-length",`return s.Repeat(text,2)`},
        {"unknown-count",`return s.Repeat("ab",count)`},
    }{
        t.Run(row.name,func(t *testing.T){
            library:=`package parts
import s "strings"
func unsafeRepeat(text string,count int)string{`+row.body+`}
`
            tests:=`package parts
import "testing"
func TestSource(t *testing.T){println(unsafeRepeat("x",2))}
`
            _,p,b:=typedIRStringDirectUnitLoad(t,library,tests)
            got,err:=typedIRStringDirectUnitOwner(t,p,b)
            if err==nil||got!=nil||!strings.Contains(err.Error(),"checked strings unit Repeat nonpanic subset"){
                t.Fatal("unproved broader unit Repeat operation",row.name,err)
            }
        })
    }
    for _,row:=range []struct{name,library,tests string}{
        {"startup",typedIRStringUnitRepeatLibrary+`var early=s.Repeat("x",2)
`,typedIRStringUnitRepeatTests},
        {"startup-spawn",typedIRStringUnitRepeatLibrary+`func early(){println(s.Repeat("x",2))}
func init(){go early()}
`,strings.Replace(typedIRStringUnitRepeatTests,"func TestSafeCounts(t *testing.T){","func TestSafeCounts(t *testing.T){early();",1)},
        {"retained",typedIRStringUnitRepeatLibrary+`func retained()string{f:=s.Repeat;return f("x",2)}
`,strings.Replace(typedIRStringUnitRepeatTests,"func TestSafeCounts(t *testing.T){","func TestSafeCounts(t *testing.T){println(retained());",1)},
        {"dormant",typedIRStringUnitRepeatLibrary+`func dormant()string{return s.Repeat("x",2)}
`,typedIRStringUnitRepeatTests},
    }{
        t.Run(row.name,func(t *testing.T){
            _,p,b:=typedIRStringDirectUnitLoad(t,row.library,row.tests)
            got,err:=typedIRStringDirectUnitOwner(t,p,b)
            if err==nil||got!=nil{t.Fatal("unproved broader mixed unit Repeat source",row.name,err)}
        })
    }
}

// Unlike the source/copy receipt above, execute these exact existing
// original neutral Test roots in native Go and Go-free Rust debug/release.
// The fixture source is unchanged; no synthesized Rust assertions.
func TestTypedIRStockStringsUnitMixedRepeatProductionParity(t *testing.T){
    typedIRMathPureOriginalUnitParity(t,func(t *testing.T)typedIRMathUnitFixture{
        const pkg="example.invalid/parts-unit-proof"
        return typedIRMathUnitFixture{
            source:map[string]string{
                "go.mod":"module example.invalid/parts-unit-proof\n\ngo 1.23\n",
                "parts.go":typedIRStringUnitRepeatLibrary,
                "parts_test.go":typedIRStringUnitRepeatTests,
            },
            roots:map[string]typedIRMathUnitTestRoot{
                "TestRepeatedBoundaries":{Name:"TestRepeatedBoundaries",Package:pkg,Go:"parts_test.go"},
                "TestSafeCounts":{Name:"TestSafeCounts",Package:pkg,Go:"parts_test.go"},
            },
            nativePackage:pkg,stockIter:true,
        }
    })
}
