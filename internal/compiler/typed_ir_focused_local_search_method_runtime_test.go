package compiler

// Maintained neutral runtime qualification of the two exact positive
// private BinarySearch method receipts. The CLI itself remains source
// report-only. The actual returned Rust and all demanded layout/runtime
// bytes compile in isolated crates; no original TreeDB source, old
// workload, ordinary emitted application or selected startup executes.
import(
    "bytes"
    "context"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "regexp"
    "strings"
    "testing"
    "time"
)

const typedIRNeutralSearchNativeDriver=`package main
import (
 "fmt"
 "example.test/base"
 "example.test/base/record"
)
type caseRow struct{name string; mode int; target uint32; keys []uint32; want bool}
var rows=[]caseRow{
 {"nil-receiver",-1,0,nil,false},{"nil-receiver-map",-1,5,[]uint32{5},false},
 {"nil-ids",0,5,nil,false},{"allocated-empty-ids",1,0,nil,false},
 {"wildcard",2,0,nil,true},{"index-zero-nonzero",2,5,nil,true},{"middle-hit",2,8,nil,true},
 {"last-hit",2,4294967295,nil,true},{"search-miss",2,7,nil,false},
 {"empty-map-wildcard",2,0,[]uint32{},false},{"empty-map-single-hit",2,5,[]uint32{},false},
 {"map-overrides-miss",2,7,[]uint32{8},true},{"map-overrides-hit",2,5,[]uint32{7},false},
 {"map-index-zero-hit",2,7,[]uint32{5},true},{"map-cap-tail-miss",2,5,[]uint32{90},false},
 {"map-multiple-hit",2,0,[]uint32{0,4294967295},true},{"map-multiple-miss",2,4294967295,[]uint32{0,7},false},
}
func snapshot(h *base.SearchTable,keys map[uint32]struct{}) string {
 out:="nil"
 if h!=nil {out=fmt.Sprintf("%t|%t:%d:%d:%v|%t:%d:%d:%v",h.Flag,h.IDs==nil,len(h.IDs),cap(h.IDs),h.IDs[:cap(h.IDs)],h.Other==nil,len(h.Other),cap(h.Other),h.Other[:cap(h.Other)])}
 out+=fmt.Sprintf("|%t:%d",keys==nil,len(keys))
 for _,k:=range []uint32{0,5,7,8,90,91,4294967295}{_,ok:=keys[k];out+=fmt.Sprintf(":%t",ok)}
 return out
}
func main(){
 for _,label:=range []string{"valid","explicit"} {
  for _,row:=range rows{
   var h *base.SearchTable
   if row.mode>=0 { h=&base.SearchTable{Flag:true,Other:[]record.Item{{Key:9,Weight:7}}};switch row.mode{
    case 1:h.IDs=[]uint32{}
    case 2:back:=[]uint32{5,8,4294967295,90,91};h.IDs=back[:3:5]
   }}
   var keys map[uint32]struct{}
   if row.keys!=nil{keys=make(map[uint32]struct{});for _,k:=range row.keys{keys[k]=struct{}{}}}
   before:=snapshot(h,keys)
   var got bool
   if label=="valid"{got=h.Contains(row.target,keys)}else{got=h.Explicit(row.target,keys)}
   unchanged:=before==snapshot(h,keys)
   if got!=row.want||!unchanged{panic("different neutral expected native result or caller custody: "+row.name)}
   fmt.Printf("%s/%s %t %t\n",label,row.name,got,unchanged)
  }
 }
}
`
const typedIRNeutralSearchRustDriver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_map;
@EXTRA_RUNTIME@
mod method;
use go_memory::{Ptr,Slice};
use go_map::{Map,concrete_key_ops};
use go_memory_types::{@TABLE@ as Table,@ITEM@ as Item,@EMPTY@ as Empty};
type Keys=Map<u32,Empty>;
struct Row {name:&'static str,mode:i32,target:u32,keys:Option<&'static [u32]>,want:bool}
fn snapshot(h:&Ptr<Table>,keys:&Keys)->String{
 let mut out=String::from("nil");
 if !h.is_nil(){
  let q=h.deref_place().load();
  out=format!("{}|{}:{}:{}:",q.f_0_g_Flag,q.f_1_g_IDs.is_nil(),q.f_1_g_IDs.len(),q.f_1_g_IDs.cap());
  let a=q.f_1_g_IDs.view(None,Some(q.f_1_g_IDs.cap()),None);
  for i in 0..a.len(){out+=&format!(",{}",a.get(i));}
  out+=&format!("|{}:{}:{}:",q.f_2_g_Other.is_nil(),q.f_2_g_Other.len(),q.f_2_g_Other.cap());
  let b=q.f_2_g_Other.view(None,Some(q.f_2_g_Other.cap()),None);
  for i in 0..b.len(){let v=b.get(i);out+=&format!(",{}:{}",v.f_0_g_Key,v.f_1_g_Weight);}
 }
 out+=&format!("|{}:{}",keys.is_nil(),keys.len());
 for k in [0,5,7,8,90,91,4294967295]{out+=&format!(":{}",keys.lookup(&k,&concrete_key_ops()).1);}
 out
}
fn main(){
 let rows=[
 Row{name:"nil-receiver",mode:-1,target:0,keys:None,want:false},
 Row{name:"nil-receiver-map",mode:-1,target:5,keys:Some(&[5]),want:false},
 Row{name:"nil-ids",mode:0,target:5,keys:None,want:false},
 Row{name:"allocated-empty-ids",mode:1,target:0,keys:None,want:false},
 Row{name:"wildcard",mode:2,target:0,keys:None,want:true},
 Row{name:"index-zero-nonzero",mode:2,target:5,keys:None,want:true},
 Row{name:"middle-hit",mode:2,target:8,keys:None,want:true},
 Row{name:"last-hit",mode:2,target:4294967295,keys:None,want:true},
 Row{name:"search-miss",mode:2,target:7,keys:None,want:false},
 Row{name:"empty-map-wildcard",mode:2,target:0,keys:Some(&[]),want:false},
 Row{name:"empty-map-single-hit",mode:2,target:5,keys:Some(&[]),want:false},
 Row{name:"map-overrides-miss",mode:2,target:7,keys:Some(&[8]),want:true},
 Row{name:"map-overrides-hit",mode:2,target:5,keys:Some(&[7]),want:false},
 Row{name:"map-index-zero-hit",mode:2,target:7,keys:Some(&[5]),want:true},
 Row{name:"map-cap-tail-miss",mode:2,target:5,keys:Some(&[90]),want:false},
 Row{name:"map-multiple-hit",mode:2,target:0,keys:Some(&[0,4294967295]),want:true},
 Row{name:"map-multiple-miss",mode:2,target:4294967295,keys:Some(&[0,7]),want:false},
 ];
 for row in rows {
  let h=if row.mode<0{Ptr::default()}else{
   let ids=match row.mode{1=>Slice::literal(vec![]),2=>Slice::literal(vec![5,8,4294967295,90,91]).view(None,Some(3),Some(5)),_=>Slice::default()};
   Ptr::new(Table{f_0_g_Flag:true,f_1_g_IDs:ids,f_2_g_Other:Slice::literal(vec![Item{f_0_g_Key:9,f_1_g_Weight:7}])})
  };
  let keys=if let Some(input)=row.keys{let m=Keys::make(0);for k in input{m.put(*k,Empty::default(),&concrete_key_ops());}m}else{Keys::default()};
  let before=snapshot(&h,&keys);
  let got=method::@SYMBOL@(h.clone(),row.target,keys.clone());
  let unchanged=before==snapshot(&h,&keys);
  assert!(got==row.want&&unchanged,"different neutral expected result/caller custody: {}",row.name);
  println!("@LABEL@/{} {} {}",row.name,got,unchanged);
 }
}
`
var typedIRNeutralSearchExpected=map[string]string{
    "valid":"valid/nil-receiver false true\nvalid/nil-receiver-map false true\nvalid/nil-ids false true\nvalid/allocated-empty-ids false true\nvalid/wildcard true true\nvalid/index-zero-nonzero true true\nvalid/middle-hit true true\nvalid/last-hit true true\nvalid/search-miss false true\nvalid/empty-map-wildcard false true\nvalid/empty-map-single-hit false true\nvalid/map-overrides-miss true true\nvalid/map-overrides-hit false true\nvalid/map-index-zero-hit true true\nvalid/map-cap-tail-miss false true\nvalid/map-multiple-hit true true\nvalid/map-multiple-miss false true\n",
    "explicit":"explicit/nil-receiver false true\nexplicit/nil-receiver-map false true\nexplicit/nil-ids false true\nexplicit/allocated-empty-ids false true\nexplicit/wildcard true true\nexplicit/index-zero-nonzero true true\nexplicit/middle-hit true true\nexplicit/last-hit true true\nexplicit/search-miss false true\nexplicit/empty-map-wildcard false true\nexplicit/empty-map-single-hit false true\nexplicit/map-overrides-miss true true\nexplicit/map-overrides-hit false true\nexplicit/map-index-zero-hit true true\nexplicit/map-cap-tail-miss false true\nexplicit/map-multiple-hit true true\nexplicit/map-multiple-miss false true\n",
}

type typedIRNeutralSearchRuntime struct{
    root,rustc,cc string
    rustEnv []string
    nativeRows map[string][]byte
    nativeRoot,nativeBinary,nativePin,private string
    nativeFiles map[string][]byte
    linkTools,linkPins map[string]string
}

func typedIRNeutralSearchEnv(overrides map[string]string)[]string{
    env:=[]string{}
    for _,row:=range os.Environ(){
        key,_,ok:=strings.Cut(row,"=")
        if !ok{continue}
        if _,changed:=overrides[key];!changed{env=append(env,row)}
    }
    for key,value:=range overrides{env=append(env,key+"="+value)}
    return env
}
type typedIRNeutralSearchOutput struct{buffer bytes.Buffer}
func(b *typedIRNeutralSearchOutput)Write(p []byte)(int,error){
    if len(p)>(2<<20)-b.buffer.Len(){return 0,fmt.Errorf("bounded neutral tool stream exceeded")}
    return b.buffer.Write(p)
}
func(b *typedIRNeutralSearchOutput)Len()int{return b.buffer.Len()}
func(b *typedIRNeutralSearchOutput)Bytes()[]byte{return b.buffer.Bytes()}
func typedIRNeutralSearchTool(t *testing.T,dir string,env []string,argv ...string)([]byte,[]byte,error){
    t.Helper()
    ctx,cancel:=context.WithTimeout(context.Background(),180*time.Second);defer cancel()
    cmd:=exec.CommandContext(ctx,argv[0],argv[1:]...);cmd.Dir=dir;cmd.Env=env;cmd.WaitDelay=5*time.Second
    var stdout,stderr typedIRNeutralSearchOutput
    cmd.Stdout,cmd.Stderr=&stdout,&stderr
    err:=cmd.Run()
    if stdout.Len()>2<<20||stderr.Len()>2<<20{t.Fatal("different bounded neutral tool output")}
    return stdout.Bytes(),stderr.Bytes(),err
}
func typedIRNeutralSearchWrite(t *testing.T,root string,files map[string][]byte){
    t.Helper()
    for rel,raw:=range files{
        path:=filepath.Join(root,rel)
        if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
        file,err:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{t.Fatal(err)}
        _,err=file.Write(raw);closeErr:=file.Close();if err!=nil||closeErr!=nil{t.Fatal(err,closeErr)}
    }
}
func typedIRNeutralSearchCustody(t *testing.T,root string,files map[string][]byte){
    t.Helper()
    for rel,want:=range files{
        p:=filepath.Join(root,rel)
        stat,err:=os.Lstat(p)
        if err!=nil||!stat.Mode().IsRegular()||stat.Size()!=int64(len(want)){t.Fatalf("different exact neutral source file %s",rel)}
        raw,err:=os.ReadFile(p)
        if err!=nil||!bytes.Equal(raw,want){t.Fatalf("different exact neutral source bytes %s",rel)}
    }
}
func typedIRNeutralSearchBinary(t *testing.T,path string)string{
    t.Helper()
    info,err:=os.Lstat(path)
    if err!=nil||!info.Mode().IsRegular()||info.Size()<=0||info.Size()>128<<20{t.Fatalf("different exact isolated executable %s",path)}
    raw,err:=os.ReadFile(path);if err!=nil||int64(len(raw))!=info.Size(){t.Fatal("different actual executable bytes")}
    return externalSHA(raw)
}

func typedIRPrepareNeutralSearchRuntime(t *testing.T,workspace,moduleSource,itemSource string)*typedIRNeutralSearchRuntime{
    t.Helper()
    unavailable:=func(reason string)*typedIRNeutralSearchRuntime{
        if os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_SEARCH_RUST")=="1"{t.Fatal(reason)}
        t.Log("neutral generated runtime qualification unavailable: "+reason)
        return nil // checked source/report assertions still run locally
    }
    rustc,err:=exec.LookPath("rustc")
    if err!=nil{return unavailable("missing actual rustc")}
    if rustup,e:=exec.LookPath("rustup");e==nil{
        selected,stderr,err:=typedIRNeutralSearchTool(t,workspace,os.Environ(),rustup,"which","rustc")
        if err!=nil||len(stderr)!=0{return unavailable("missing actual selected Rust toolchain")}
        rustc=strings.TrimSpace(string(selected))
    }
    rustc,err=filepath.EvalSymlinks(rustc)
    if err!=nil||!filepath.IsAbs(rustc){return unavailable("different physical Rust compiler")}
    root:=filepath.Join(workspace,"neutral-search-runtime")
    if err=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
    private:=filepath.Join(root,"linker-tools")
    if err=os.Mkdir(private,0700);err!=nil{t.Fatal(err)}
    tools,pins:=map[string]string{},map[string]string{}
    for _,name:=range []string{"cc","ld","as","gcc","ar","nm","ranlib","strip","objcopy"}{
        actual,e:=exec.LookPath(name)
        if e!=nil{if name=="cc"||name=="ld"||name=="as"{return unavailable("missing exact linker tool "+name)};continue}
        actual,e=filepath.EvalSymlinks(actual)
        if e!=nil||!filepath.IsAbs(actual){return unavailable("different physical linker tool "+name)}
        if e=os.Symlink(actual,filepath.Join(private,name));e!=nil{t.Fatal(e)}
        tools[name]=actual;pins[name]=typedIRNeutralSearchBinary(t,actual)
    }
    if _,err=os.Lstat(filepath.Join(private,"go"));!os.IsNotExist(err){t.Fatal("different exact Go-free linker PATH")}
    rustEnv:=typedIRNeutralSearchEnv(map[string]string{"PATH":private,"LC_ALL":"C","TZ":"UTC"})
    version,stderr,err:=typedIRNeutralSearchTool(t,root,rustEnv,rustc,"--version")
    if err!=nil||len(stderr)!=0||!bytes.HasPrefix(version,[]byte("rustc 1.93.1 ")){
        return unavailable("requires actual pinned Rust 1.93.1")
    }
    // Both exact selected neutral source methods are native-compiled
    // together once under the ordinary pinned Go SDK. Only these
    // isolated neutral method calls execute, never the archive wrapper.
    native:=filepath.Join(root,"native-source")
    if err=os.Mkdir(native,0700);err!=nil{t.Fatal(err)}
    files:=map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "fragment_search_method.go":[]byte(moduleSource),
        "record/value.go":[]byte(itemSource),
        "cmd/neutral/main.go":[]byte(typedIRNeutralSearchNativeDriver),
    }
    typedIRNeutralSearchWrite(t,native,files)
    goTool,err:=exec.LookPath("go");if err!=nil{t.Fatal(err)}
    goEnv:=typedIRNeutralSearchEnv(map[string]string{"GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GOFLAGS":"",
        "GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0",
        "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOTELEMETRY":"off","LC_ALL":"C","TZ":"UTC"})
    binary:=filepath.Join(root,"native")
    stdout,stderr,err:=typedIRNeutralSearchTool(t,native,goEnv,goTool,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"./cmd/neutral")
    if err!=nil{t.Fatalf("isolated neutral native build: %v\n%s\n%s",err,stdout,stderr)}
    pin:=typedIRNeutralSearchBinary(t,binary)
    stdout,stderr,err=typedIRNeutralSearchTool(t,root,goEnv,binary)
    expected:=typedIRNeutralSearchExpected["valid"]+typedIRNeutralSearchExpected["explicit"]
    if err!=nil||len(stderr)!=0||string(stdout)!=expected{t.Fatalf("different one actual isolated neutral native oracle: %v\n%s\n%s",err,stdout,stderr)}
    typedIRNeutralSearchCustody(t,native,files)
    if typedIRNeutralSearchBinary(t,binary)!=pin{t.Fatal("different native executable custody")}
    rows:=map[string][]byte{"valid":bytes.Clone(stdout[:len(typedIRNeutralSearchExpected["valid"])]),
        "explicit":bytes.Clone(stdout[len(typedIRNeutralSearchExpected["valid"]):])}
    t.Logf("actual isolated neutral native: 34 rows, %d bytes, SHA %s",len(stdout),externalSHA(stdout))
    return &typedIRNeutralSearchRuntime{root:root,rustc:rustc,cc:tools["cc"],rustEnv:rustEnv,nativeRows:rows,
        nativeRoot:native,nativeBinary:binary,nativePin:pin,nativeFiles:files,private:private,linkTools:tools,linkPins:pins}
}

func typedIRNeutralSearchABI(t *testing.T,r *typedIRFocusedLocalSearchMethodFragmentReceipt)(table,item,empty string){
    t.Helper()
    if r==nil||r.StartupAuthority||r.ApplicationAuthority||r.RustSHA256!=externalSHA([]byte(r.Rust))||
        r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||len(r.Records)<3||len(r.Records)>16{
        t.Fatal("different complete actual neutral private fragment receipt")
    }
    // Independently reconstruct the complete actual generated nominal
    // types. The driver does not substitute a projected receiver.
    for _,row:=range r.Records{
        if row.Type==0||row.RustName!=fmt.Sprintf("Record_%d",row.Type){t.Fatal("different actual neutral record identity")}
        switch row.GoType{
        case "example.test/base.SearchTable":
            if table!=""||row.GoOwner!="example.test/base"{t.Fatal("different actual nominal search receiver")}
            table=row.RustName
        case "example.test/base/record.Item":
            if item!=""||row.GoOwner!="example.test/base/record"{t.Fatal("different actual nominal nested item")}
            item=row.RustName
        case "struct{}":
            if empty!=""||row.GoOwner!=""||len(row.Fields)!=0{t.Fatal("different actual checked empty map value")}
            empty=row.RustName
        }
    }
    if table==""||item==""||empty==""{t.Fatal("missing exact generated receiver/item/map record")}
    slice:=func(ty string)string{return "crate::go_memory::Slice<"+ty+">"}
    rec:=func(name string)string{return "crate::go_memory_types::"+name}
    type field struct{name,goType,rust string}
    tableFields:=[]field{{"Flag","bool","bool"},{"IDs","[]uint32",slice("u32")},{"Other","[]example.test/base/record.Item",slice(rec(item))}}
    itemFields:=[]field{{"Key","uint32","u32"},{"Weight","uint16","u16"}}
    var complete strings.Builder
    seen:=map[string]bool{}
    for _,row:=range r.Records{
        if seen[row.RustName]{t.Fatal("duplicate actual generated record")}
        seen[row.RustName]=true
        if row.RustName!=table&&row.RustName!=item&&row.RustName!=empty&&
            (row.GoOwner!=""||!strings.HasPrefix(row.GoType,"struct{")){t.Fatal("unexpected additional nominal runtime record")}
        var fields []field
        if row.RustName==table||len(row.Fields)==3&&row.Fields[0].GoName=="Flag"{fields=tableFields
        }else if row.RustName==item||len(row.Fields)==2&&row.Fields[0].GoName=="Key"{fields=itemFields
        }else if row.RustName!=empty{t.Fatal("unexpected actual neutral record layout")}
        if len(row.Fields)!=len(fields){t.Fatal("different full actual neutral record fields")}
        var b strings.Builder
        fmt.Fprintf(&b,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",row.RustName)
        for ordinal,want:=range fields{
            got:=row.Fields[ordinal]
            name:=fmt.Sprintf("f_%d_g_%s",ordinal,want.name)
            if got.Ordinal!=ordinal||got.GoName!=want.name||got.GoType!=want.goType||got.RustName!=name||got.RustType!=want.rust{
                t.Fatal("different independently expected neutral field ABI")
            }
            fmt.Fprintf(&b,"    pub %s: %s,\n",name,want.rust)
        }
        b.WriteString("}\n");if externalSHA([]byte(b.String()))!=row.RustSHA256{t.Fatal("different actual generated record bytes")}
        complete.WriteString(b.String());complete.WriteByte('\n')
    }
    if complete.String()!=r.TypesRust{t.Fatal("different complete returned type module")}
    recv:="crate::go_memory::Ptr<"+rec(table)+">";keys:="crate::go_map::Map<u32, "+rec(empty)+">"
    if r.Receiver.RustType!=recv||len(r.Params)!=2||r.Params[0].RustType!="u32"||r.Params[1].RustType!=keys||
        len(r.Results)!=1||r.Results[0].RustType!="bool"||!regexp.MustCompile("^s_[0-9]+_g_[A-Za-z0-9_]+$").MatchString(r.RustSymbol){
        t.Fatal("different independently expected real emitted neutral method ABI")
    }
    local:="mut [A-Za-z_][A-Za-z0-9_]*: "
    sig:="^pub fn "+regexp.QuoteMeta(r.RustSymbol)+"\\("+local+regexp.QuoteMeta(recv)+", "+local+"u32, "+local+regexp.QuoteMeta(keys)+"\\) -> bool \\{$"
    first,_,_:=strings.Cut(r.Rust,"\n")
    if !regexp.MustCompile(sig).MatchString(first){t.Fatalf("different actual emitted method signature: %s",first)}
    return
}

func(q *typedIRNeutralSearchRuntime)run(t *testing.T,label string,r *typedIRFocusedLocalSearchMethodFragmentReceipt){
    t.Helper()
    if q==nil||q.nativeRows[label]==nil{t.Fatal("missing exact native positive case oracle")}
    typedIRNeutralSearchCustody(t,q.nativeRoot,q.nativeFiles)
    if typedIRNeutralSearchBinary(t,q.nativeBinary)!=q.nativePin{t.Fatal("different retained one native oracle executable")}
    table,item,empty:=typedIRNeutralSearchABI(t,r)
    root:=filepath.Join(q.root,label)
    if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
    files:=map[string][]byte{"method.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust)}
    actual:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_map.rs":[]byte(genericMapRuntime)}
    extra:=""
    if strings.Contains(r.Rust,"crate::typed_ir_runtime::"){actual["typed_ir_runtime.rs"]=[]byte(typedIRRustRuntime);extra="mod typed_ir_runtime;"}
    if len(r.RuntimeAssets)!=len(actual){t.Fatal("different exact neutral runtime asset roster")}
    for _,row:=range r.RuntimeAssets{
        raw,ok:=actual[row.Path]
        if !ok||externalSHA(raw)!=row.SHA256||files[row.Path]!=nil{t.Fatal("different actual returned runtime asset bytes")}
        files[row.Path]=raw
    }
    driver:=strings.NewReplacer("@EXTRA_RUNTIME@",extra,"@TABLE@",table,"@ITEM@",item,"@EMPTY@",empty,
        "@SYMBOL@",r.RustSymbol,"@LABEL@",label).Replace(typedIRNeutralSearchRustDriver)
    if strings.Contains(driver,"@"){t.Fatal("unresolved neutral caller ABI")}
    files["main.rs"]=[]byte(driver)
    typedIRNeutralSearchWrite(t,root,files)
    for _,profile:=range []struct{name,opt string}{{"debug","0"},{"release","3"}}{
        binary:=filepath.Join(root,profile.name)
        stdout,stderr,err:=typedIRNeutralSearchTool(t,root,q.rustEnv,q.rustc,"--edition=2021","-C","opt-level="+profile.opt,
            "-C","linker="+q.cc,"-o",binary,filepath.Join(root,"main.rs"))
        if err!=nil{t.Fatalf("actual neutral generated %s Rust build: %v\n%s\n%s",profile.name,err,stdout,stderr)}
        pin:=typedIRNeutralSearchBinary(t,binary)
        stdout,stderr,err=typedIRNeutralSearchTool(t,root,q.rustEnv,binary)
        if err!=nil||len(stderr)!=0||!bytes.Equal(stdout,q.nativeRows[label]){t.Fatalf("different actual %s emitted neutral %s run: %v\n%s\n%s",label,profile.name,err,stdout,stderr)}
        typedIRNeutralSearchCustody(t,root,files)
        if typedIRNeutralSearchBinary(t,binary)!=pin{t.Fatal("different actual Rust executable custody")}
        for name,path:=range q.linkTools{
            actual,err:=filepath.EvalSymlinks(filepath.Join(q.private,name))
            if err!=nil||actual!=path||typedIRNeutralSearchBinary(t,path)!=q.linkPins[name]{t.Fatal("different actual private linker tool custody",name)}
        }
        if _,err:=os.Lstat(filepath.Join(q.private,"go"));!os.IsNotExist(err){t.Fatal("unexpected Go in private Rust PATH")}
        t.Logf("actual generated neutral %s %s parity: 17 rows, %d bytes SHA %s",label,profile.name,len(stdout),externalSHA(stdout))
    }
}
