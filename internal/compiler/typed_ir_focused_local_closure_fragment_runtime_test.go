package compiler

import (
    "fmt"
    "regexp"
    "strings"
    "testing"
)

// The exact existing neutral checked source remains unchanged. This
// fixture is the independent same-package native caller, not a new
// translated source function or an original TreeDB replay.
const typedIRNeutralClosureNativeCaller=`package base
import "fmt"
type neutralClosureMarker struct{n byte}
func (*neutralClosureMarker) Error() string{return "same text"}
func neutralClosureNeed(v bool){if !v{panic("different neutral closure observation")}}
func neutralClosureStorage()*FragmentOwner{
    a:=[]FragmentValue{{code:4,flags:[2]uint8{1,2}},{code:5,flags:[2]uint8{3,4}},{code:6,flags:[2]uint8{5,6}},{code:7,flags:[2]uint8{7,8}}}
    return &FragmentOwner{pad:77,entries:[]FragmentEntry{{tag:1,data:a[:3:4]},{tag:4,data:nil},{tag:7,data:a[3:3:4]},{tag:9,data:a[3:4:4]}},arena:a}
}
func RunNeutralClosure(){
    var nilOwner *FragmentOwner
    neutralClosureNeed(nilOwner.Find(1)==nil&&nilOwner.Pass(1,nil)==nil)
    empty:=&FragmentOwner{entries:make([]FragmentEntry,0)}
    neutralClosureNeed(empty.Find(1)==nil&&empty.Pass(1,nil)==nil)
    fmt.Println("closure/nil-empty-owner ok")
    o:=neutralClosureStorage()
    neutralClosureNeed(o.Find(3)==nil&&o.Pass(3,nil)==nil&&o.Find(4)==nil&&o.Pass(4,nil)==nil)
    z:=o.Find(7);neutralClosureNeed(z!=nil&&len(z)==0&&cap(z)==1&&o.Pass(7,nil)==nil)
    fmt.Println("closure/miss-nil-zero-view ok")
    d:=o.Find(1);neutralClosureNeed(len(d)==3&&cap(d)==4&&d[0].code==4&&d[2].flags==[2]uint8{5,6})
    d[1].code=55;neutralClosureNeed(o.arena[1].code==55&&o.entries[0].data[1].code==55)
    o.arena[0].code=44;neutralClosureNeed(d[0].code==44&&o.pad==77)
    fmt.Println("closure/find-return-alias ok")
    a,b:=&neutralClosureMarker{1},&neutralClosureMarker{2}
    var typedNil *neutralClosureMarker
    neutralClosureNeed(a!=b&&a.Error()==b.Error())
    for _,kind:=range []string{"all","error-first","error-second","typed-nil-second","sampled-old-descriptor"}{
        o=neutralClosureStorage();trace:=[]uint32{}
        err:=o.Pass(1,func(v FragmentValue)error{
            trace=append(trace,v.code);v.code=999;v.flags[0]=99
            switch kind{
            case "error-first":return a
            case "error-second":if len(trace)==2{return b}
            case "typed-nil-second":if len(trace)==2{return typedNil}
            case "sampled-old-descriptor":
                if len(trace)==1{o.arena[1].code=55;o.entries[0].data=[]FragmentValue{{code:90,flags:[2]uint8{9,0}}}}
            }
            return nil
        })
        wantErr:="nil"
        if err==a{wantErr="a"}else if err==b{wantErr="b"}else if err==typedNil{wantErr="typednil"}else if err!=nil{wantErr="other"}
        expectedCount:=3;expectedTrace:=[]uint32{4,5,6};expectedErr:="nil"
        switch kind{
        case "error-first":expectedCount=1;expectedErr="a"
        case "error-second":expectedCount=2;expectedErr="b"
        case "typed-nil-second":expectedCount=2;expectedErr="typednil"
        case "sampled-old-descriptor":expectedTrace[1]=55
        }
        neutralClosureNeed(len(trace)==expectedCount&&wantErr==expectedErr)
        for i:=range trace{neutralClosureNeed(trace[i]==expectedTrace[i])}
        neutralClosureNeed(o.arena[0].code==4&&o.arena[0].flags==[2]uint8{1,2}&&o.arena[1].flags==[2]uint8{3,4}&&o.arena[2].code==6&&o.arena[3].code==7&&o.pad==77)
        if kind=="sampled-old-descriptor"{neutralClosureNeed(o.arena[1].code==55&&len(o.entries[0].data)==1&&o.entries[0].data[0].code==90)}else{neutralClosureNeed(o.arena[1].code==5&&len(o.entries[0].data)==3&&o.entries[0].data[1].code==5)}
        fmt.Printf("closure/%s %s %v\n",kind,wantErr,trace)
    }
}
`
const typedIRNeutralClosureExpected="closure/nil-empty-owner ok\nclosure/miss-nil-zero-view ok\nclosure/find-return-alias ok\nclosure/all nil [4 5 6]\nclosure/error-first a [4]\nclosure/error-second b [4 5]\nclosure/typed-nil-second typednil [4 5]\nclosure/sampled-old-descriptor nil [4 55 6]\n"

const typedIRNeutralClosureRustDriver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
@EXTRA_MODULE@
mod @MODULE@;
use go_memory::{Ptr,Slice,Array};
use go_callable::Func;
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use go_memory_types::{@OWNER@ as Owner,@ENTRY@ as Entry,@VALUE@ as Value};
use std::{cell::RefCell,rc::Rc};
type Callback=Func<(Value,),InterfaceValue>;
type Marker=Option<Rc<u8>>;
const MARKER:TypeInfo=TypeInfo{key:TypeKey(0x52470011),name:"*base.neutralClosureMarker",comparable:true};
const ERROR:MethodKey=MethodKey(0x52470012);
fn marker(value:Marker)->InterfaceValue{
 BoxBuilder::new(MARKER,value,&[ERROR]).method(ERROR,|_:&Marker,():()|b"same text".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
fn code(err:&InterfaceValue,a:&InterfaceValue,b:&InterfaceValue,t:&InterfaceValue)->&'static str{
 if err.is_nil(){"nil"}else if err.go_equal(a).unwrap(){"a"}else if err.go_equal(b).unwrap(){"b"}else if err.go_equal(t).unwrap(){"typednil"}else{"other"}
}
fn value(code:u32,a:u8,b:u8)->Value{Value{@CODE@:code,@FLAGS@:Array([a,b])}}
fn entry(tag:u8,data:Slice<Value>)->Entry{Entry{@TAG@:tag,@DATA@:data}}
fn storage()->Ptr<Owner>{
 let a=Slice::literal(vec![value(4,1,2),value(5,3,4),value(6,5,6),value(7,7,8)]);
 Ptr::new(Owner{@PAD@:77,@ENTRIES@:Slice::literal(vec![entry(1,a.view(None,Some(3),Some(4))),entry(4,Slice::default()),
 entry(7,a.view(Some(3),Some(3),Some(4))),entry(9,a.view(Some(3),Some(4),Some(4)))]),@ARENA@:a})
}
fn find(o:Ptr<Owner>,key:u8)->Slice<Value>{@MODULE@::@CHILD@(o,key)}
fn pass(o:Ptr<Owner>,key:u8,cb:Callback)->InterfaceValue{@MODULE@::@ROOT@(o,key,cb)}
fn main(){
 let nil=Ptr::<Owner>::default();assert!(find(nil.clone(),1).is_nil()&&pass(nil,1,Callback::default()).is_nil());
 let mut empty=Owner::default();empty.@ENTRIES@=Slice::literal(vec![]);let empty=Ptr::new(empty);
 assert!(find(empty.clone(),1).is_nil()&&pass(empty,1,Callback::default()).is_nil());
 println!("closure/nil-empty-owner ok");
 let o=storage();assert!(find(o.clone(),3).is_nil()&&pass(o.clone(),3,Callback::default()).is_nil()&&find(o.clone(),4).is_nil()&&pass(o.clone(),4,Callback::default()).is_nil());
 let z=find(o.clone(),7);assert!(!z.is_nil()&&z.len()==0&&z.cap()==1&&pass(o.clone(),7,Callback::default()).is_nil());
 println!("closure/miss-nil-zero-view ok");
 let d=find(o.clone(),1);let q=o.deref_place().load();
 assert!(d.len()==3&&d.cap()==4&&d.get(0).@CODE@==4&&d.get(2).@FLAGS@.0==[5,6]);
 let mut v=d.get(1);v.@CODE@=55;d.set(1,v);assert!(q.@ARENA@.get(1).@CODE@==55&&q.@ENTRIES@.get(0).@DATA@.get(1).@CODE@==55);
 let mut v=q.@ARENA@.get(0);v.@CODE@=44;q.@ARENA@.set(0,v);assert!(d.get(0).@CODE@==44&&q.@PAD@==77);
 println!("closure/find-return-alias ok");
 let a=marker(Some(Rc::new(1)));let b=marker(Some(Rc::new(2)));let t=marker(None);
 assert!(!a.go_equal(&b).unwrap()&&a.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(())==b.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(()));
 for kind in ["all","error-first","error-second","typed-nil-second","sampled-old-descriptor"]{
  let o=storage();let trace=Rc::new(RefCell::new(Vec::<u32>::new()));let captured=trace.clone();let co=o.clone();let ca=a.clone();let cb=b.clone();let ct=t.clone();
  let cbk=Callback::new(move |(mut v,)|{
   let mut trace=captured.borrow_mut();trace.push(v.@CODE@);let n=trace.len();drop(trace);
   v.@CODE@=999;v.@FLAGS@.0[0]=99;
   match kind{
    "error-first"=>return ca.clone(),
    "error-second" if n==2=>return cb.clone(),
    "typed-nil-second" if n==2=>return ct.clone(),
    "sampled-old-descriptor" if n==1=>{
     let q=co.deref_place().load();let mut v=q.@ARENA@.get(1);v.@CODE@=55;q.@ARENA@.set(1,v);
     let mut e=q.@ENTRIES@.get(0);e.@DATA@=Slice::literal(vec![value(90,9,0)]);q.@ENTRIES@.set(0,e);
    }
    _=>{}
   }
   InterfaceValue::nil()
  });
  let err=pass(o.clone(),1,cbk);let trace=trace.borrow();let got=code(&err,&a,&b,&t);
  let (want,expected):(&str,&[u32])=match kind{"error-first"=>("a",&[4]),"error-second"=>("b",&[4,5]),"typed-nil-second"=>("typednil",&[4,5]),"sampled-old-descriptor"=>("nil",&[4,55,6]),_=>("nil",&[4,5,6])};
  assert!(got==want&&trace.as_slice()==expected);
  let q=o.deref_place().load();
  assert!(q.@ARENA@.get(0).@CODE@==4&&q.@ARENA@.get(0).@FLAGS@.0==[1,2]&&q.@ARENA@.get(1).@FLAGS@.0==[3,4]&&q.@ARENA@.get(2).@CODE@==6&&q.@ARENA@.get(3).@CODE@==7&&q.@PAD@==77);
  if kind=="sampled-old-descriptor"{assert!(q.@ARENA@.get(1).@CODE@==55&&q.@ENTRIES@.get(0).@DATA@.len()==1&&q.@ENTRIES@.get(0).@DATA@.get(0).@CODE@==90);}else{assert!(q.@ARENA@.get(1).@CODE@==5&&q.@ENTRIES@.get(0).@DATA@.len()==3&&q.@ENTRIES@.get(0).@DATA@.get(1).@CODE@==5);}
  println!("closure/{} {} [{}]",kind,got,trace.iter().map(|x|x.to_string()).collect::<Vec<_>>().join(" "));
 }
}
`

func typedIRNeutralClosureRuntimeABI(t *testing.T,r *typedIRFocusedLocalClosureFragmentReceipt)[]string{
    t.Helper()
    if r==nil||r.StartupAuthority||r.ApplicationAuthority||r.DynamicTargetResolved||r.NilCallbackExecutionQualified||!r.CallerOwnedCallbackABI||
        r.Root.RustSHA256!=externalSHA([]byte(r.Root.Rust))||r.Child.RustSHA256!=externalSHA([]byte(r.Child.Rust))||
        r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||!regexp.MustCompile("^ir_pkg_[0-9]+_g_[A-Za-z0-9_]+$").MatchString(r.PackageModule){
        t.Fatal("different actual two-method neutral caller receipt")
    }
    names:=map[string]string{}
    prefix:="example.test/base."
    for _,row:=range r.Records{
        if row.Type==0||row.RustName!=fmt.Sprintf("Record_%d",row.Type){t.Fatal("different actual closure record ID")}
        if row.GoOwner=="example.test/base"&&strings.HasPrefix(row.GoType,prefix){
            key:=strings.TrimPrefix(row.GoType,prefix)
            if names[key]!=""{t.Fatal("duplicate exact named closure record")}
            names[key]=row.RustName
        }
    }
    if len(names)!=3||names["FragmentOwner"]==""||names["FragmentEntry"]==""||names["FragmentValue"]==""{t.Fatal("different actual neutral closure nominal roster")}
    rec:=func(name string)string{return "crate::go_memory_types::"+name}
    slice:=func(ty string)string{return "crate::go_memory::Slice<"+ty+">"}
    type field struct{name,goType,rust string}
    shapes:=map[string][]field{
        "FragmentOwner":{{"pad","uint8","u8"},{"entries","[]"+prefix+"FragmentEntry",slice(rec(names["FragmentEntry"]))},{"arena","[]"+prefix+"FragmentValue",slice(rec(names["FragmentValue"]))}},
        "FragmentEntry":{{"tag","uint8","u8"},{"data","[]"+prefix+"FragmentValue",slice(rec(names["FragmentValue"]))}},
        "FragmentValue":{{"code","uint32","u32"},{"flags","[2]uint8","crate::go_memory::Array<u8, 2>"}},
    }
    seen:=map[string]bool{};counts:=map[string]int{};var complete strings.Builder
    replacements:=[]string{"@MODULE@",r.PackageModule,"@ROOT@",r.Root.RustSymbol,"@CHILD@",r.Child.RustSymbol,
        "@OWNER@",names["FragmentOwner"],"@ENTRY@",names["FragmentEntry"],"@VALUE@",names["FragmentValue"]}
    for _,row:=range r.Records{
        if seen[row.RustName]||len(row.Fields)==0{t.Fatal("different actual closure record roster")}
        seen[row.RustName]=true;shape:=""
        for key,fields:=range shapes{
            if len(row.Fields)==len(fields)&&row.Fields[0].GoName==fields[0].name{
                if shape!=""{t.Fatal("ambiguous actual closure record layout")};shape=key
            }
        }
        if shape==""||(row.GoOwner!=""&&(row.GoOwner!="example.test/base"||row.GoType!=prefix+shape||row.RustName!=names[shape]))||
            (row.GoOwner==""&&!strings.HasPrefix(row.GoType,"struct{")){t.Fatal("different actual closure record layout")}
        counts[shape]++
        var b strings.Builder
        fmt.Fprintf(&b,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",row.RustName)
        for ordinal,want:=range shapes[shape]{
            got:=row.Fields[ordinal];name:=fmt.Sprintf("f_%d_g_%s",ordinal,want.name)
            if got.Ordinal!=ordinal||got.GoName!=want.name||got.GoType!=want.goType||got.RustName!=name||got.RustType!=want.rust{
                t.Fatalf("different actual neutral closure field ABI: %+v want %+v",got,want)}
            fmt.Fprintf(&b,"    pub %s: %s,\n",name,want.rust)
            if row.RustName==names[shape]{replacements=append(replacements,"@"+strings.ToUpper(want.name)+"@",name)}
        }
        b.WriteString("}\n");if externalSHA([]byte(b.String()))!=row.RustSHA256{t.Fatal("different exact closure record source hash")}
        complete.WriteString(b.String());complete.WriteByte('\n')
    }
    for name:=range shapes{if counts[name]!=2{t.Fatal("different exact closure nominal/underlying record roster",name,counts[name])}}
    if complete.String()!=r.TypesRust{t.Fatal("different entire actual closure type module")}
    recv:="crate::go_memory::Ptr<"+rec(names["FragmentOwner"])+">"
    callback:="crate::go_callable::Func<("+rec(names["FragmentValue"])+",), crate::go_interface::InterfaceValue>"
    result:="crate::go_interface::InterfaceValue";view:=slice(rec(names["FragmentValue"]))
    if r.Root.Receiver.GoType!="*"+prefix+"FragmentOwner"||r.Root.Receiver.RustType!=recv||r.Child.Receiver!=r.Root.Receiver||
        len(r.Root.Params)!=2||r.Root.Params[0].RustType!="u8"||r.Root.Params[1].RustType!=callback||len(r.Root.Results)!=1||r.Root.Results[0].RustType!=result||
        len(r.Child.Params)!=1||r.Child.Params[0]!=r.Root.Params[0]||len(r.Child.Results)!=1||r.Child.Results[0].RustType!=view{
        t.Fatal("different independent neutral callback/error/returned-view ABI")
    }
    local:="mut [A-Za-z_][A-Za-z_0-9]*: "
    for _,m:=range []struct{body typedIRFocusedClosureFragmentBody;params,ret string}{{r.Root,local+"u8, "+local+regexp.QuoteMeta(callback),result},{r.Child,local+"u8",view}}{
        if !regexp.MustCompile("^s_[0-9]+_g_[A-Za-z0-9_]+$").MatchString(m.body.RustSymbol){t.Fatal("different actual closure method symbol")}
        first,_,_:=strings.Cut(m.body.Rust,"\n")
        signature:="^pub fn "+regexp.QuoteMeta(m.body.RustSymbol)+"\\("+local+regexp.QuoteMeta(recv)+", "+m.params+"\\) -> "+regexp.QuoteMeta(m.ret)+" \\{$"
        if !regexp.MustCompile(signature).MatchString(first){t.Fatalf("different exact actual closure emitted method ABI %s",first)}
    }
    return replacements
}

func typedIRRunNeutralClosureRuntime(t *testing.T,workspace,source string,r *typedIRFocusedLocalClosureFragmentReceipt){
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,workspace,"neutral-closure-runtime")
    if q==nil{return}
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "method_closure_fragment.go":[]byte(source),
        "neutral_closure_caller.go":[]byte(typedIRNeutralClosureNativeCaller),
        "cmd/neutral/main.go":[]byte("package main\nimport \"example.test/base\"\nfunc main(){base.RunNeutralClosure()}\n"),
    },nil,[]string{"closure"},map[string]string{"closure":typedIRNeutralClosureExpected})
    replacements:=typedIRNeutralClosureRuntimeABI(t,r)
    files:=map[string][]byte{r.PackageModule+".rs":[]byte(r.Root.Rust+"\n"+r.Child.Rust),"go_memory_types.rs":[]byte(r.TypesRust)}
    required:=map[string]bool{"go_memory.rs":true,"go_callable.rs":true,"go_interface.rs":true,"go_interface_std.rs":true,"go_fmt_scalar.rs":true}
    seen:=map[string]bool{};extra:=""
    if len(r.RuntimeAssets)!=len(r.RuntimeSources){t.Fatal("different exact closure runtime asset/source roster")}
    for i,row:=range r.RuntimeSources{
        if row.Path!=r.RuntimeAssets[i].Path||row.SHA256!=r.RuntimeAssets[i].SHA256||externalSHA([]byte(row.Source))!=row.SHA256||
            files[row.Path]!=nil||seen[row.Path]||(!required[row.Path]&&row.Path!="typed_ir_runtime.rs"){t.Fatal("different exact returned runtime source")}
        if row.Path=="typed_ir_runtime.rs"{if row.Source!=typedIRRustRuntime{t.Fatal("different actual typed runtime")};extra="mod typed_ir_runtime;"}
        seen[row.Path]=true;files[row.Path]=[]byte(row.Source)
    }
    for path:=range required{if !seen[path]{t.Fatal("missing actual closure runtime asset",path)}}
    replacements=append(replacements,"@EXTRA_MODULE@",extra)
    driver:=strings.NewReplacer(replacements...).Replace(typedIRNeutralClosureRustDriver)
    if strings.Contains(driver,"@"){t.Fatal("unresolved neutral closure runtime ABI")}
    files["main.rs"]=[]byte(driver)
    q.runFragment(t,"closure",files)
}
