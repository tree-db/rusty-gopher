package compiler

import ("os";"path/filepath";"strings";"testing")

// Only the compiler is executed; all fixture branches, including their
// wrapping/mutation controls, remain unexecuted.
func TestTypedIROrdinaryImmutableErrorWrapSource(t *testing.T){
 typedIRMathPureTestProfile(t)
 const prefix=`package main
 import ("errors";"fmt")
 var First=errors.New("first")
 var Second=errors.New("second")
 `
 const suffix=`
 func main(){println(work(true)==nil)}
 `
 cases:=[]struct{name string; files map[string]string; want int; refusal string}{
 {"immutable",map[string]string{"main.go":prefix+`func work(ok bool)error{if ok{return nil};if !ok{return fmt.Errorf("context: %w",First)};return fmt.Errorf("second: %w",Second)}`+suffix},2,""},
 {"qualified",map[string]string{"kind/kind.go":`package kind
 import "errors"
 var E=errors.New("kind")
 `,"main.go":`package main
 import ("fmt";"example.org/ordinary-immutable-error/kind")
 func work(ok bool)error{if ok{return nil};return fmt.Errorf("context: %w",kind.E)}
 `+suffix},1,""},
 {"mutation",map[string]string{"main.go":prefix+`func work(ok bool)error{if ok{return nil};First=errors.New("other");return fmt.Errorf("context: %w",First)}`+suffix},0,"assigned after declaration"},
 {"address",map[string]string{"main.go":prefix+`func work(ok bool)error{if ok{return nil};p:=&First;println(*p!=nil);return fmt.Errorf("context: %w",First)}`+suffix},0,"global address observed"},
 {"startup-read",map[string]string{"main.go":prefix+`var copyOfFirst=First
 func work(ok bool)error{if ok{return nil};println(copyOfFirst!=nil);return fmt.Errorf("context: %w",First)}`+suffix},0,"read in original package initialization closure"},
 {"other-startup",map[string]string{"main.go":`package main
 import ("errors";"fmt";"strings")
 var E=errors.New("kind")
 var index=strings.Index("abc","b")
 func work(ok bool)error{if ok{return nil};return fmt.Errorf("%d: %w",index,E)}
 `+suffix},0,"external startup obligation"},
 {"plain-v",map[string]string{"main.go":prefix+`func work(ok bool)error{if ok{return nil};return fmt.Errorf("context: %v",First)}`+suffix},0,"escaped/nonlocal storage is not yet proved"},
 {"local-copy",map[string]string{"main.go":prefix+`func work(ok bool)error{if ok{return nil};local:=First;return fmt.Errorf("context: %w",local)}`+suffix},0,"requires a proved nonnil dynamic error operand"},
 }
 for _,row:=range cases{t.Run(row.name,func(t *testing.T){
  for _,readable:=range []bool{false,true}{
   layout:="default";if readable{layout="readable"}
   t.Run(layout,func(t *testing.T){
    dir:=t.TempDir()
    if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.org/ordinary-immutable-error\n\ngo 1.26.3\n"),0600);err!=nil{t.Fatal(err)}
    for name,body:=range row.files{p:=filepath.Join(dir,name);if err:=os.MkdirAll(filepath.Dir(p),0700);err!=nil{t.Fatal(err)};if err:=os.WriteFile(p,[]byte(body),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("ordinary actual source",err)}
    p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
    q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if row.want==0{
     if err==nil||!strings.Contains(err.Error(),row.refusal)||len(p.Compiler.files)!=0{t.Fatal("different strict refusal",err)}
     t.Logf("EXACT_ORDINARY_IMMUTABLE_ERROR_WRAP_REFUSAL case=%s layout=%s",row.name,layout);return
    }
    if err!=nil||q==nil||s==nil||s.errorWrapping==nil||s.errorWrapping.ordinaryConstructors==nil{t.Fatal("actual ordinary immutable error wrap source",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    count,copied:=0,0
    for _,site:=range s.errorWrapping.sites{
     if site.ordinaryWrap==nil{continue}
     count++
     receipt:=site.ordinaryWrap;ctors:=s.errorWrapping.ordinaryConstructors
     if err=receipt.rejoin(s,site,ctors);err!=nil{t.Fatal("actual final error root",err)}
     if !s.errorWrapping.owns(s,site.function,site.original){t.Fatal("missing actual final error wrap owner")}
     reject:=func(r typedIROrdinaryImmutableErrorWrap,x typedIRErrorWrappingSite,c *typedIRSelectedTextErrorCalls){t.Helper();if r.rejoin(s,x,c)==nil{t.Fatal("copied error wrap receipt acquired authority")};copied++}
     bad:=*receipt;bad.argument=0;reject(bad,site,ctors)
     bad=*receipt;bad.value=0;reject(bad,site,ctors)
     x:=site;x.wrapped++;reject(*receipt,x,ctors)
     root:=*receipt.root;root.externalStartup=nil;bad=*receipt;bad.root=&root;reject(bad,site,ctors)
     root=*receipt.root;root.init.symbol=0;bad=*receipt;bad.root=&root;reject(bad,site,ctors)
     c:=*ctors;c.constructor=nil;reject(*receipt,site,&c)
    }
    if count!=row.want||copied!=row.want*6{t.Fatal("different actual ordinary error wrapping census",count,copied)}
    if err=emitTypedIR(p,q);err!=nil||len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("actual ordinary source-only emission",err)}
    t.Logf("EXACT_ORDINARY_IMMUTABLE_ERROR_WRAP_SOURCE case=%s layout=%s wraps=%d copied=%d",row.name,layout,count,copied)
   })
  }
 })}
}


// Preserve actual benign ordinary immutable error data construction,
// identity, unwrapping and Error text in both production naming layouts.
func TestTypedIROrdinaryImmutableErrorWrapProductionParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalStockFmt:true,
  source:map[string]string{"go.mod":`module example.org/ordinary-immutable-wrap-parity

go 1.26.3
`,"main.go":`package main
import ("errors";"fmt";"example.org/ordinary-immutable-wrap-parity/kind")
func main(){
 a,b:=kind.WithNumber(7),kind.WithNumber(7)
 c:=kind.WithSecond()
 d:=fmt.Errorf("outer: %w",kind.First)
 println("identity",kind.First==kind.First,kind.First!=kind.Second,a!=b,a!=kind.First)
 println("first",a.Error())
 println("second",c.Error())
 println("qualified",d.Error())
 println("unwrap",errors.Unwrap(a)==kind.First,errors.Unwrap(c)==kind.Second,errors.Unwrap(d)==kind.First,errors.Unwrap(kind.First)==nil)
 println("fresh",c!=kind.Second,d!=kind.First)
}
`,"kind/kind.go":`package kind
import ("errors";"fmt")
var First=errors.New("first")
var Second=errors.New("second")
func WithNumber(n int) error {return fmt.Errorf("number %d: %w",n,First)}
func WithSecond() error {return fmt.Errorf("second: %w",Second)}
`},
  aliases:map[string]string{"example.org/ordinary-immutable-wrap-parity":"ordinary_immutable_wrap_parity","example.org/ordinary-immutable-wrap-parity/kind":"kind"},
  packages:map[string]string{"main.go":"example.org/ordinary-immutable-wrap-parity","kind/kind.go":"example.org/ordinary-immutable-wrap-parity/kind"},
  expectedStderr:`identity true true true true
first number 7: first
second second: second
qualified outer: first
unwrap true true true true
fresh true true
`,expectedExit:0,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    kind:=string(readFile(dir,"src/go/kind/kind.rs"));main:=string(readFile(dir,"src/go/main.rs"))
    if strings.Count(kind,"crate::go_interface_std::new_text_error(")!=2||strings.Count(kind,"crate::go_interface_std::formatted_error(")!=2||
      strings.Count(main,"crate::go_interface_std::formatted_error(")!=1||strings.Count(main,"crate::go_interface_std::unwrap_error(")!=4{t.Fatal("different actual ordinary immutable global error source",dir)}
   }
  },
 })
}

// This ordinary-only provisional and finalized receipt must not create
// a fixed import-only capsule observer, even when copied independently.
func TestTypedIRImportOnlyOrdinaryImmutableErrorWrapMustBeInactive(t *testing.T){
 p:=&IRProgram{}
 q:=&typedIRInterfacePlanner{program:p}
 s:=&preparedTypedIRStock{program:p,owner:q};q.stock=s
 owners,err:=typedIRImportOnlyKnownProviders(p,q)
 if err!=nil||len(owners)!=2||owners[0].owner!=q||owners[1].owner!=s{t.Fatal("different fixed inactive ordinary immutable wrap census",err)}
 reject:=func(){
  owners,err:=typedIRImportOnlyKnownProviders(p,q)
  if err==nil||owners!=nil||!strings.Contains(err.Error(),"actual ordinary immutable error wrap proof is outside dependency capsule scope"){t.Fatal("ordinary immutable error receipt acquired capsule scope",err)}
 }
 q.ordinaryErrorWraps=map[typedIRFmtSite]*typedIROrdinaryImmutableErrorWrap{}
 reject() // even a provisional allocated-empty map is not inert
 q.ordinaryErrorWraps[typedIRFmtSite{}]=&typedIROrdinaryImmutableErrorWrap{}
 reject()
 q.ordinaryErrorWraps=nil
 w:=&preparedTypedIRErrorWrapping{stock:s};s.errorWrapping=w
 owners,err=typedIRImportOnlyKnownProviders(p,q)
 if err!=nil||len(owners)!=3||owners[0].owner!=q||owners[1].owner!=s||owners[2].owner!=w{t.Fatal("different existing inert error-wrapping capsule census",err)}
 w.ordinaryConstructors=&typedIRSelectedTextErrorCalls{}
 reject() // copied finalized nested receipt without the planner map
 w.ordinaryConstructors=nil
 w.sites=[]typedIRErrorWrappingSite{{ordinaryWrap:&typedIROrdinaryImmutableErrorWrap{}}}
 reject() // copied site independently of either other receipt
 w.sites=nil
 owners,err=typedIRImportOnlyKnownProviders(p,q)
 if err!=nil||len(owners)!=3||owners[2].owner!=w{t.Fatal("different restored inactive error wrapping census",err)}
 t.Log("EXACT_IMPORT_ONLY_ORDINARY_IMMUTABLE_ERROR_WRAP_REFUSED copied4 no_runtime")
}
