package compiler

import (
    "fmt"
    "regexp"
    "reflect"
    "strings"
    "testing"
)

const typedIRNeutralMapNativeMain=`package main
import "example.test/base"
func main(){base.NeutralMapProbe()}
`
const typedIRNeutralMapUintNative=`package base
import "fmt"
func NeutralMapProbe(){
    req:=Request{Key:7,Other:3};dst:=&Destination{Count:5}
    f,e:=(*Directory)(nil).Find(req,true,dst)
    fmt.Printf("uint/nil %t %t %s %d\n",f,e==badDirectory,e.Error(),dst.Count)
    d:=&Directory{}
    f,e1:=d.Find(req,true,dst);_,e2:=d.Find(req,false,dst)
    x:=e1.(*missing)
    fmt.Printf("uint/missing %t %d %t %t %t %t %s %d\n",f,x.key,x.snapshot,e1!=e2,e1!=badDirectory,e1.Error()==e2.Error(),e1.Error(),dst.Count)
    d.routes=make(map[uint64]*Endpoint);alias:=d.routes;alias[7]=nil
    f,e=d.Find(req,true,dst);_,e2=d.Find(req,true,dst)
    fmt.Printf("uint/present-nil %t %s %t %d\n",f,e.Error(),e!=e2,dst.Count)
    alias[7]=&Endpoint{}
    f,e=d.Find(req,true,dst);first:=dst.Count
    g,e2:=d.Find(req,false,dst)
    fmt.Printf("uint/present %t %t %d %t %t %d\n",f,e==nil,first,g,e2==nil,dst.Count)
    delete(alias,7);f,e=d.Find(req,true,dst);x=e.(*missing)
    fmt.Printf("uint/alias-missing %t %d %t %d\n",f,x.key,e!=e1,dst.Count)
}
`
const typedIRNeutralMapStringNative=`package base
import "fmt"
func NeutralMapProbe(){
    f,e:=(*Directory)(nil).Find("hit",true)
    fmt.Printf("str/nil %t %t %s\n",f,e==nilDirectory,e.Error())
    d:=&Directory{};key:=string([]byte{0,255})
    f,e1:=d.Find(key,true);_,e2:=d.Find(key,false);x:=e1.(*fault)
    fmt.Printf("str/missing %t %x %t %t %t %t %s\n",f,[]byte(x.key),x.active,e1!=e2,e1!=nilDirectory,e1.Error()==e2.Error(),e1.Error())
    d.routes=make(map[string]*Endpoint);alias:=d.routes;alias["hit"]=nil
    f,e=d.Find("hit",true);_,e2=d.Find("hit",true)
    fmt.Printf("str/present-nil %t %s %t\n",f,e.Error(),e!=e2)
    alias["hit"]=&Endpoint{}
    f,e=d.Find("hit",true);g,e2:=d.Find("hit",false)
    fmt.Printf("str/present %t %t %t %t\n",f,e==nil,g,e2==nil)
    delete(alias,"hit");f,e=d.Find("hit",true);x=e.(*fault)
    fmt.Printf("str/alias-missing %t %x %t\n",f,[]byte(x.key),e!=e1)
}
`
const typedIRNeutralMapUintExpected=`uint/nil false true bad directory 5
uint/missing false 7 true true true true missing 5
uint/present-nil false nil endpoint true 5
uint/present true true 8 false true 11
uint/alias-missing false 7 true 11
`
const typedIRNeutralMapStringExpected=`str/nil false true nil directory
str/missing false 00ff true true true true missing
str/present-nil false nil endpoint true
str/present true true false true
str/alias-missing false 686974 true
`

const typedIRNeutralMapRustCommon=`#![allow(dead_code,unused_mut,unused_variables,non_snake_case,non_camel_case_types)]
mod root;
mod go_root_cut_abi;
mod go_memory_types;
@RUNTIME_MODULES@
use go_memory::Ptr;
use go_map::{Map,concrete_key_ops};
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use go_interface_std::new_text_error;
use go_root_cut_abi::RootCuts;
type Directory=go_memory_types::@DIRECTORY@;
type Endpoint=go_memory_types::@ENDPOINT@;
type Fault=go_memory_types::@FAULT@;
const ERROR:MethodKey=MethodKey(0x52470101);
const FAULT_KEY:TypeKey=TypeKey(0x52470102);
const FAULT_INFO:TypeInfo=TypeInfo{key:FAULT_KEY,name:"@FAULT_TYPE_NAME@",comparable:true};
thread_local!{static BAD:InterfaceValue=new_text_error(b"bad directory".to_vec(),ERROR);}
fn bad()->InterfaceValue{BAD.with(Clone::clone)}
fn box_fault(v:Ptr<Fault>)->InterfaceValue{
 BoxBuilder::new(FAULT_INFO,v,&[ERROR]).method(ERROR,|_:&Ptr<Fault>,():()|b"missing".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(a.same(b))).key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
fn fault(e:&InterfaceValue)->Fault{e.assert_concrete::<Ptr<Fault>>(FAULT_KEY).unwrap().deref_place().load()}
fn distinct(a:&InterfaceValue,b:&InterfaceValue)->bool{!a.go_equal(b).unwrap()}
fn text(e:&InterfaceValue)->String{String::from_utf8(e.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(())).unwrap()}
fn nil_endpoint()->InterfaceValue{new_text_error(b"nil endpoint".to_vec(),ERROR)}
struct Cuts;
`

const typedIRNeutralMapUintRust=`type Request=go_memory_types::@REQUEST@;
type Destination=go_memory_types::@DESTINATION@;
impl RootCuts for Cuts{
 fn @READ_ERROR@()->InterfaceValue{bad()}
 fn @BOX_ERROR@(record:Ptr<Fault>)->InterfaceValue{box_fault(record)}
 fn @CUT@(receiver:Ptr<Endpoint>,req:Request,verify:bool,dst:Ptr<Destination>)->(bool,InterfaceValue){
  if receiver.is_nil(){return (false,nil_endpoint());}
  if !dst.is_nil(){let p=dst.deref_place();let mut data=p.load();data.f_0_g_Count+=req.f_1_g_Other as i64;p.store(data);}
  (verify,InterfaceValue::nil())
 }
}
fn find(d:Ptr<Directory>,req:Request,verify:bool,dst:Ptr<Destination>)->(bool,InterfaceValue){root::@ROOT@::<Cuts>(d,req,verify,dst)}
fn count(dst:&Ptr<Destination>)->i64{dst.deref_place().load().f_0_g_Count}
fn main(){
 let req=Request{f_0_g_Key:7,f_1_g_Other:3};
 let dst=Ptr::new(Destination{f_0_g_Count:5});
 let(f,e)=find(Ptr::default(),req.clone(),true,dst.clone());
 println!("uint/nil {} {} {} {}",f,e.go_equal(&bad()).unwrap(),text(&e),count(&dst));
 let d=Ptr::new(Directory{f_1_g_routes:Map::default()});
 let(f,e1)=find(d.clone(),req.clone(),true,dst.clone());
 let(_,e2)=find(d.clone(),req.clone(),false,dst.clone());let x=fault(&e1);
 println!("uint/missing {} {} {} {} {} {} {} {}",f,x.f_0_g_key,x.f_1_g_snapshot,distinct(&e1,&e2),distinct(&e1,&bad()),text(&e1)==text(&e2),text(&e1),count(&dst));
 let alias=Map::<u64,Ptr<Endpoint>>::make(0);let p=d.deref_place();let mut record=p.load();record.f_1_g_routes=alias.clone();p.store(record);
 alias.put(7,Ptr::default(),&concrete_key_ops());
 let(f,e)=find(d.clone(),req.clone(),true,dst.clone());let(_,e2)=find(d.clone(),req.clone(),true,dst.clone());
 println!("uint/present-nil {} {} {} {}",f,text(&e),distinct(&e,&e2),count(&dst));
 alias.put(7,Ptr::new(Endpoint::default()),&concrete_key_ops());
 let(f,e)=find(d.clone(),req.clone(),true,dst.clone());let first=count(&dst);
 let(g,e2)=find(d.clone(),req.clone(),false,dst.clone());
 println!("uint/present {} {} {} {} {} {}",f,e.is_nil(),first,g,e2.is_nil(),count(&dst));
 alias.delete(&7,&concrete_key_ops());let(f,e)=find(d,req,true,dst.clone());let x=fault(&e);
 println!("uint/alias-missing {} {} {} {}",f,x.f_0_g_key,distinct(&e,&e1),count(&dst));
}
`

const typedIRNeutralMapStringRust=`impl RootCuts for Cuts{
 fn @READ_ERROR@()->InterfaceValue{bad()}
 fn @BOX_ERROR@(record:Ptr<Fault>)->InterfaceValue{box_fault(record)}
 fn @CUT@(receiver:Ptr<Endpoint>,key:Vec<u8>,verify:bool)->(bool,InterfaceValue){
  if receiver.is_nil(){return(false,nil_endpoint());}
  (verify&&key.as_slice()==b"hit",InterfaceValue::nil())
 }
}
fn find(d:Ptr<Directory>,key:Vec<u8>,verify:bool)->(bool,InterfaceValue){root::@ROOT@::<Cuts>(d,key,verify)}
fn hex(data:&[u8])->String{data.iter().map(|x|format!("{:02x}",x)).collect()}
fn main(){
 let(f,e)=find(Ptr::default(),b"hit".to_vec(),true);
 println!("str/nil {} {} {}",f,e.go_equal(&bad()).unwrap(),text(&e));
 let d=Ptr::new(Directory{f_1_g_routes:Map::default()});let key=vec![0,255];
 let(f,e1)=find(d.clone(),key.clone(),true);let(_,e2)=find(d.clone(),key,false);let x=fault(&e1);
 println!("str/missing {} {} {} {} {} {} {}",f,hex(&x.f_0_g_key),x.f_1_g_active,distinct(&e1,&e2),distinct(&e1,&bad()),text(&e1)==text(&e2),text(&e1));
 let alias=Map::<Vec<u8>,Ptr<Endpoint>>::make(0);let p=d.deref_place();let mut data=p.load();data.f_1_g_routes=alias.clone();p.store(data);
 alias.put(b"hit".to_vec(),Ptr::default(),&concrete_key_ops());
 let(f,e)=find(d.clone(),b"hit".to_vec(),true);let(_,e2)=find(d.clone(),b"hit".to_vec(),true);
 println!("str/present-nil {} {} {}",f,text(&e),distinct(&e,&e2));
 alias.put(b"hit".to_vec(),Ptr::new(Endpoint::default()),&concrete_key_ops());
 let(f,e)=find(d.clone(),b"hit".to_vec(),true);let(g,e2)=find(d.clone(),b"hit".to_vec(),false);
 println!("str/present {} {} {} {}",f,e.is_nil(),g,e2.is_nil());
 alias.delete(&b"hit".to_vec(),&concrete_key_ops());let(f,e)=find(d,b"hit".to_vec(),true);let x=fault(&e);
 println!("str/alias-missing {} {} {}",f,hex(&x.f_0_g_key),distinct(&e,&e1));
}
`

func typedIRQualifyNeutralSelectedMapFragment(t *testing.T,work,source string,scalar,scalarOnlyEndpoint bool,local *typedIRArchiveRootCutIRReport){
    t.Helper()
    r:=local.Fragment
    if r==nil||r.Status!="fragment_rendered"||r.Failure!=""||r.SelectedMapErrorABI==nil||r.ErrorNilnessOnly||!r.FullRootControl||
        r.FullGoLayout||r.CutImplementationAuthority||r.ApplicationAuthority||r.ExplicitUnsupportedPanicEdges!=0||len(r.Writes)!=0||
        r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust))||
        !reflect.DeepEqual(&r.SelectedMapErrorABI.Source,local.MapLookup)||!r.SelectedMapErrorABI.CallerOwned||!r.SelectedMapErrorABI.PerSiteRead||
        !r.SelectedMapErrorABI.NeedsIndependentBoxImplementation||r.SelectedMapErrorABI.CallerReadName!="read_caller_error"||r.SelectedMapErrorABI.BoxRecordName!="box_checked_error_record"{
        t.Fatalf("different exact selected map canonical error/ordinary fragment proof: %+v",r)
    }
    // Reconstruct the actual projection independently from the neutral
    // checked source, not from guessed transient Rust type identifiers.
    roles:=map[string]string{}
    wantRecords:=5;if scalar{wantRecords=3}
    if len(r.Records)!=wantRecords||len(r.Cuts)!=1{t.Fatalf("different narrow selected map record/cut roster: %+v",r.Records)}
    for _,row:=range r.Records{
        if row.Type==0||row.RustName!=fmt.Sprintf("Record_%d",row.Type)||roles[row.GoType]!=""||row.GoFile==""||row.GoSHA256==""||row.DeclarationSHA256==""{t.Fatal("different actual projected Go record source")}
        roles[row.GoType]=row.RustName
    }
    directory,endpoint:=roles["example.test/base.Directory"],roles["example.test/base.Endpoint"]
    faultGo:="example.test/base.missing";if scalar{faultGo="example.test/base.fault"}
    fault:=roles[faultGo];request,dest:=roles["example.test/base.Request"],roles["example.test/base.Destination"]
    if directory==""||endpoint==""||fault==""||(!scalar&&(request==""||dest=="")){t.Fatal("missing actual checked map nominal roles")}
    rec:=func(s string)string{return "crate::go_memory_types::"+s}
    ptr:=func(s string)string{return "crate::go_memory::Ptr<"+rec(s)+">"}
    keyGo,keyRust:="uint64","u64";if scalar{keyGo,keyRust="string","Vec<u8>"}
    mapGo:="map["+keyGo+"]*example.test/base.Endpoint"
    mapRust:="crate::go_map::Map<"+keyRust+", "+ptr(endpoint)+">"
    errorRust:="crate::go_interface::InterfaceValue"
    type field struct{name,goType,rust,disposition string}
    omitted:=func(n,g string)field{return field{n,g,"","omitted_nonobserved"}}
    full:=func(n,g,rt string)field{return field{n,g,rt,"complete_checked_data"}}
    directoryFields:=[]field{omitted("internal","func()"),{"routes",mapGo,mapRust,"root_projected"},omitted("other",mapGo)}
    endpointFields:=[]field{omitted("opaque","chan int"),omitted("irrelevant","func()")}
    faultFields:=[]field{full("key",keyGo,keyRust),full("snapshot","bool","bool")}
    if scalar{
        directoryFields=[]field{omitted("unobserved","func()"),{"routes",mapGo,mapRust,"root_projected"},omitted("more",mapGo)}
        endpointFields=[]field{omitted("unobserved","chan int")}
        if scalarOnlyEndpoint{endpointFields=[]field{omitted("unobserved","int"),omitted("other","bool")}}
        faultFields=[]field{full("key",keyGo,keyRust),full("active","bool","bool")}
    }
    var reconstructed strings.Builder
    for _,row:=range r.Records{
        var want []field;disposition:="complete_checked_data_record"
        switch row.GoType{
        case "example.test/base.Directory":want=directoryFields;disposition="root_field_projection"
        case "example.test/base.Endpoint":want=endpointFields;disposition="opaque_cut_only"
        case faultGo:want=faultFields
        case "example.test/base.Request":if scalar{t.Fatal("different scalar map demanded record")};want=[]field{full("Key","uint64","u64"),full("Other","uint64","u64")}
        case "example.test/base.Destination":if scalar{t.Fatal("different scalar map demanded destination")};want=[]field{full("Count","int","i64")}
        default:t.Fatal("unproved map demanded record",row.GoType)
        }
        if row.Disposition!=disposition||len(row.Fields)!=len(want){t.Fatalf("different exact map record disposition/field roster %+v",row)}
        var one strings.Builder
        fmt.Fprintf(&one,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",row.RustName)
        for j,f:=range row.Fields{
            w:=want[j]
            if f.Ordinal!=j||f.GoName!=w.name||f.GoType!=w.goType||f.Disposition!=w.disposition||f.RustType!=w.rust{t.Fatalf("different exact map record field %+v",f)}
            if w.rust==""{if f.RustName!=""{t.Fatal("unobserved map field acquired Rust layout")};continue}
            if f.RustName!=fmt.Sprintf("f_%d_g_%s",j,w.name){t.Fatal("different actual map field ordinal name")}
            fmt.Fprintf(&one,"    pub %s: %s,\n",f.RustName,f.RustType)
        }
        one.WriteString("}\n")
        if externalSHA([]byte(one.String()))!=row.RustSHA256{t.Fatal("different exact map record bytes")}
        reconstructed.WriteString(one.String());reconstructed.WriteByte('\n')
    }
    if reconstructed.String()!=r.TypesRust{t.Fatal("different reconstructed actual map projection")}
    expectedParams:=[]typedIRFocusedMethodFragmentABI{{GoType:"example.test/base.Request",RustType:rec(request)},{GoType:"bool",RustType:"bool"},{GoType:"*example.test/base.Destination",RustType:ptr(dest)}}
    if scalar{expectedParams=[]typedIRFocusedMethodFragmentABI{{GoType:"string",RustType:keyRust},{GoType:"bool",RustType:"bool"}}}
    expectedResults:=[]typedIRFocusedMethodFragmentABI{{GoType:"bool",RustType:"bool"},{GoType:"error",RustType:errorRust}}
    cut:=r.Cuts[0];wantName:="cut_selected_"+externalSHA([]byte("go.method/v1:example.test/base#Endpoint.Read"))[:16]
    if r.Receiver!=(typedIRFocusedMethodFragmentABI{GoType:"*example.test/base.Directory",RustType:ptr(directory)})||
        !reflect.DeepEqual(r.Params,expectedParams)||!reflect.DeepEqual(r.Results,expectedResults)||cut.Receiver==nil||
        *cut.Receiver!=(typedIRFocusedMethodFragmentABI{GoType:"*example.test/base.Endpoint",RustType:ptr(endpoint)})||
        !reflect.DeepEqual(cut.Params,expectedParams)||!reflect.DeepEqual(cut.Results,expectedResults)||cut.RustName!=wantName||cut.Calls!=1||
        !cut.NeedsIndependentImplementation||cut.Declaration.ID!="go.method/v1:example.test/base#Endpoint.Read"||
        r.SelectedMapErrorABI.CallerError!=expectedResults[1]||
        r.SelectedMapErrorABI.ConcreteRecord!=(typedIRFocusedMethodFragmentABI{GoType:"*"+faultGo,RustType:ptr(fault)}){
        t.Fatal("different exact selected map/canonical error/caller cut ABI")
    }
    args:=[]string{"receiver: "+ptr(endpoint)};signature:=[]string{"mut [A-Za-z0-9_]+: "+regexp.QuoteMeta(ptr(directory))}
    for j,a:=range expectedParams{args=append(args,fmt.Sprintf("arg_%d: %s",j,a.RustType));signature=append(signature,"mut [A-Za-z0-9_]+: "+regexp.QuoteMeta(a.RustType))}
    trait:=fmt.Sprintf("pub trait RootCuts: 'static {\n    fn read_caller_error() -> %s;\n    fn box_checked_error_record(record: %s) -> %s;\n    fn %s(%s) -> (bool, %s);\n}\n",errorRust,ptr(fault),errorRust,wantName,strings.Join(args,", "),errorRust)
    first:=strings.SplitN(r.Rust,"\n",2)[0]
    sigPattern:="^pub fn "+regexp.QuoteMeta(r.RustSymbol)+"<Cut: crate::go_root_cut_abi::RootCuts>\\("+strings.Join(signature,", ")+"\\) -> "+regexp.QuoteMeta("(bool, "+errorRust+")")+" \\{$"
    if r.CutTraitRust!=trait||!regexp.MustCompile(sigPattern).MatchString(first){t.Fatalf("different actual selected map emitted signature: %s",first)}
    code,e:=typedIRRustCodeOnly(r.Rust);if e!=nil{t.Fatal(e)}
    for _,token:=range []string{".lookup(","Cut::read_caller_error(","Cut::box_checked_error_record(","Cut::"+wantName+"("}{
        if strings.Count(code,token)!=1{t.Fatalf("different actual selected map generated code site %s",token)}
    }
    files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
    hashes:=map[string]string{}
    for _,a:=range r.RuntimeAssets{if hashes[a.Path]!=""{t.Fatal("duplicate actual map runtime asset")};hashes[a.Path]=a.SHA256}
    modules:=[]string{};seen:=map[string]bool{}
    for _,a:=range r.SelectedMapRuntimeSources{
        switch a.Path{case "go_memory.rs","go_map.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs","typed_ir_runtime.rs":default:t.Fatal("unproved map runtime module")}
        if seen[a.Path]||a.SHA256!=hashes[a.Path]||externalSHA([]byte(a.Source))!=a.SHA256||len(a.Source)==0{t.Fatal("different exact selected map runtime source")}
        seen[a.Path]=true;files[a.Path]=[]byte(a.Source);modules=append(modules,"mod "+strings.TrimSuffix(a.Path,".rs")+";")
    }
    if len(seen)!=len(hashes){t.Fatal("different exact selected map runtime asset set")}
    for _,n:=range []string{"go_memory.rs","go_map.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if !seen[n]{t.Fatal("missing exact selected map runtime",n)}}
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"selected-map-runtime");if q==nil{return}
    native,expected,driver:=typedIRNeutralMapUintNative,typedIRNeutralMapUintExpected,typedIRNeutralMapRustCommon+typedIRNeutralMapUintRust
    label:="uint-map";if scalar{native,expected,driver=typedIRNeutralMapStringNative,typedIRNeutralMapStringExpected,typedIRNeutralMapRustCommon+typedIRNeutralMapStringRust;label="str-map"}
    q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"base.go":[]byte(source),"probe.go":[]byte(native),"cmd/neutral/main.go":[]byte(typedIRNeutralMapNativeMain)},nil,[]string{label},map[string]string{label:expected})
    replacer:=strings.NewReplacer("@RUNTIME_MODULES@",strings.Join(modules,"\n"),"@DIRECTORY@",directory,"@ENDPOINT@",endpoint,"@FAULT@",fault,
        "@REQUEST@",request,"@DESTINATION@",dest,"@FAULT_TYPE_NAME@","*base."+strings.TrimPrefix(faultGo,"example.test/base."),"@ROOT@",r.RustSymbol,"@CUT@",wantName,"@READ_ERROR@",r.SelectedMapErrorABI.CallerReadName,"@BOX_ERROR@",r.SelectedMapErrorABI.BoxRecordName)
    driver=replacer.Replace(driver)
    if scalar{driver=strings.Replace(driver,"bad directory","nil directory",1)}
    files["main.rs"]=[]byte(driver)
    q.runFragment(t,label,files)
}
