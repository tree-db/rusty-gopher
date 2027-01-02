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

func TestTypedIRStockUTF8FullRuneActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,true)
    rows:=[]struct{name,source string;admit,full bool}{
        {"visible-prefix",`package main
import "unicode/utf8"
func complete(b []byte)bool{return utf8.FullRune(b)}
func main(){
 a:=[]byte("é世𐐀")
 println(complete(nil),complete([]byte{}),complete([]byte("A")),complete(a[:1]),complete(a[:2]))
 println(complete(a[2:3]),complete(a[2:4]),complete(a[2:5]))
 println(complete(a[5:6]),complete(a[5:7]),complete(a[5:8]),complete(a[5:9]))
}`,true,true},
        {"prior-valid-only",`package main
import "unicode/utf8"
func valid(b []byte)bool{return utf8.Valid(b)}
func main(){println(valid([]byte("é世")))}`,true,false},
        {"retained",`package main
import "unicode/utf8"
func main(){f:=utf8.FullRune;println(f([]byte("é")))}`,false,false},
        {"adjacent-string",`package main
import "unicode/utf8"
func main(){println(utf8.FullRuneInString("é"))}`,false,false},
    }
    for _,row:=range rows{for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
        t.Run(row.name+"/"+layout.name,func(t *testing.T){
            dir:=t.TempDir()
            for name,body:=range map[string]string{"go.mod":"module example.org/full-rune\n\ngo 1.26.3\n","main.go":row.source}{
                if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
            }
            p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("actual ordinary FullRune input",err)}
            p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
            q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if !row.admit{
                if err==nil||!strings.Contains(err.Error(),"unicode/utf8 provider only supports direct canonical"){t.Fatal("different strict adjacent FullRune refusal",err)}
                t.Logf("EXACT_UTF8_FULL_RUNE_REFUSAL case=%s layout=%s no_runtime",row.name,layout.name)
                return
            }
            if err!=nil||q==nil||s==nil||s.utf8==nil||s.utf8.fullRune!=row.full{t.Fatal("actual selected FullRune provider",err)}
            u:=s.utf8
            if row.full{
                count:=0
                for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
                    if !u.matchesSymbol(i.Symbol){continue}
                    op,err:=u.operation(f,i);if err!=nil||op!="full_rune"{t.Fatal("different actual FullRune scope",err)}
                    count++
                    wrong:=typedIRMethodSiteCloneInstruction(i);wrong.Span.Start++
                    if _,err:=u.operation(f,wrong);err==nil{t.Fatal("copied changed FullRune source site accepted")}
                    wrong=typedIRMethodSiteCloneInstruction(i);wrong.Instance++
                    if _,err:=u.operation(f,wrong);err==nil{t.Fatal("copied changed FullRune instance accepted")}
                }}}
                if count!=1{t.Fatal("different checked direct FullRune site count",count)}
                u.fullRune=false
                _,wrong:=u.asset();u.fullRune=true
                if wrong==nil{t.Fatal("copied inactive FullRune demand accepted")}
            }
            exactAsset,err:=u.asset();if err!=nil{t.Fatal("actual final FullRune asset",err)}
            if row.full{
                if !bytes.Equal(exactAsset,[]byte(typedIRUTF8Runtime+typedIRUTF8FullRuneRuntime)){t.Fatal("different exact FullRune conditional suffix")}
            }else if !bytes.Equal(exactAsset,[]byte(typedIRUTF8Runtime+typedIRUTF8ValidBytesRuntime)){
                t.Fatal("preexisting valid byte-only UTF8 runtime changed")
            }
            if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary FullRune source emission",err)}
            var code strings.Builder
            for name,raw:=range p.Compiler.files{if strings.HasPrefix(name,"src/go/")&&strings.HasSuffix(name,".rs"){code.Write(raw)}}
            if !bytes.Equal(exactAsset,p.Compiler.files["src/go_native_utf8_string.rs"]){t.Fatal("different final emitted conditional UTF8 asset")}
            if row.full{
                if strings.Count(code.String(),"crate::go_native_utf8_string::full_rune(")!=1{t.Fatal("missing direct FullRune counterpart")}
                t.Logf("EXACT_UTF8_FULL_RUNE_SOURCE case=%s layout=%s direct=1 copied=3 no_runtime",row.name,layout.name)
            }else{
                if strings.Contains(code.String(),"crate::go_native_utf8_string::full_rune("){t.Fatal("prior-only program gained FullRune emission")}
                t.Logf("EXACT_UTF8_FULL_RUNE_PRIOR_ASSET case=%s layout=%s unchanged no_runtime",row.name,layout.name)
            }
        })
    }}
}

func TestTypedIRImportOnlyUTF8FullRuneMustBeInactive(t *testing.T){
    p:=&IRProgram{};q:=&typedIRInterfacePlanner{program:p};s:=&preparedTypedIRStock{program:p,owner:q};q.stock=s
    rows,e:=typedIRImportOnlyKnownProviders(p,q)
    if e!=nil||len(rows)!=2||rows[0].owner!=q||rows[1].owner!=s{t.Fatal("different inactive UTF8 capsule census",e)}
    s.utf8=&typedIRUTF8Provider{fullRune:true}
    if rows,e=typedIRImportOnlyKnownProviders(p,q);e==nil||rows!=nil||!strings.Contains(e.Error(),"unicode/utf8 provider is outside dependency capsule scope"){t.Fatal("active FullRune acquired capsule scope",e)}
    s.utf8=nil
    if rows,e=typedIRImportOnlyKnownProviders(p,q);e!=nil||len(rows)!=2{t.Fatal("different restored inactive UTF8 capsule census",e)}
    t.Log("EXACT_IMPORT_ONLY_UTF8_FULL_RUNE_REFUSED no_runtime")
}

func TestTypedIRStockUTF8FullRuneOrdinaryParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 expected:=`empty false false false
ascii true true
two false true
three false false true
four false false false true
visible 1 3 false 2 3 true
alias 195 177 false true true
`
 const mainSource=`package main
import "unicode/utf8"
func complete(b []byte) bool { return utf8.FullRune(b) }
func main(){
 b:=[]byte{65,195,169,228,184,150,240,144,144,128,90}
 var nilBytes []byte
 println("empty",complete(nilBytes),complete([]byte{}),complete(b[4:4]))
 println("ascii",complete(b[:1]),complete(b[10:]))
 println("two",complete(b[1:2]),complete(b[1:3]))
 println("three",complete(b[3:4]),complete(b[3:5]),complete(b[3:6]))
 println("four",complete(b[6:7]),complete(b[6:8]),complete(b[6:9]),complete(b[6:10]))
 short:=b[1:2:4]
 whole:=b[1:3:4]
 println("visible",len(short),cap(short),complete(short),len(whole),cap(whole),complete(whole))
 whole[1]=177
 println("alias",b[1],b[2],complete(short),complete(whole),complete(b))
}
`
 const moduleSource="module example.org/full-rune-visible-parity\n\ngo 1.26.3\n"
 if strings.Count(expected,"\n")!=7||!strings.HasSuffix(expected,"\n"){t.Fatal("different exact FullRune native oracle")}
 factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
  t.Helper()
  temp,err:=filepath.EvalSymlinks(t.TempDir())
  if err!=nil||!filepath.IsAbs(temp){t.Fatal("noncanonical FullRune fixture",err)}
  inputs:=map[string][]byte{}
  for name,text:=range map[string]string{"main.go":mainSource,"go.mod":moduleSource}{
   dest:=filepath.Join(temp,name);raw:=[]byte(text)
   if err:=os.WriteFile(dest,raw,0600);err!=nil{t.Fatal(err)}
   inputs[dest]=raw
  }
  const counterpart="src/go/main.rs"
  zero:=0
  return typedIRNumericParityArchiveFixture{root:temp,inputs:inputs,mainRust:counterpart,linkedRust:[]string{counterpart},ordinaryProcessStatus:&zero,
   verifyEmission:func(t *testing.T,generated string){
    t.Helper()
    raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
    var m struct{
     Schema,Backend string
     Files []Entry
     NotSelected []json.RawMessage `json:"not_selected"`
    }
    if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=1||len(m.NotSelected)!=0{t.Fatal("different actual FullRune source manifest",err)}
    row:=m.Files[0]
    if row.Go!="main.go"||row.Rust!=counterpart||row.Package!="example.org/full-rune-visible-parity"||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(mainSource))){t.Fatal("different exact FullRune counterpart",row)}
    raw,err=os.ReadFile(filepath.Join(generated,filepath.FromSlash(counterpart)))
    if err!=nil||bytes.Count(raw,[]byte("crate::go_native_utf8_string::full_rune("))!=1{t.Fatal("different actual ordinary FullRune call",err)}
    asset,err:=os.ReadFile(filepath.Join(generated,"src","go_native_utf8_string.rs"))
    if err!=nil||!bytes.Equal(asset,[]byte(typedIRUTF8Runtime+typedIRUTF8FullRuneRuntime)){t.Fatal("different exact FullRune emitted asset",err)}
   }}
 }
 t.Run("default",func(t *testing.T){typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,7,"",&expected,true,factory)})
 t.Run("readable",func(t *testing.T){typedIRNumericProductionParityCheckedReadableFixtureMode(t,7,"",&expected,factory)})
}
