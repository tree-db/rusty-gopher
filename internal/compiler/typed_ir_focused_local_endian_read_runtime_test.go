package compiler

import (
    "regexp"
    "strings"
    "testing"
)

const typedIRNeutralEndianReadNativeDriver=`package main
import ("example.test/base";"errors";"fmt")
func need(v bool){if !v{panic("different neutral endian-read observation")}}
func main(){
  bad:=base.NeutralReadCallerError();other:=errors.New("bad summary")
  for _,v:=range []struct{label string;f func([]byte,bool)([]byte,[]byte,error);tail []byte;zero []byte;big bool}{
    {"read_little32",func(d []byte,b bool)([]byte,[]byte,error){var flag uint8;if b{flag=4};return base.SplitLittle(d,flag)},[]byte{2,0,0,0},[]byte{0,0,0,0},false},
    {"read_big16",func(d []byte,b bool)([]byte,[]byte,error){var flag uint16;if b{flag=32};return base.SplitBig(d,flag)},[]byte{0,2},[]byte{0,0},true},
  } {
    p,e,err:=v.f(nil,false);need(p==nil&&e==nil&&err==nil)
    allocated:=make([]byte,0);p,e,err=v.f(allocated,false);need(p!=nil&&len(p)==0&&cap(p)==0&&e==nil&&err==nil)
    fmt.Println(v.label+"/bypass-nil-empty ok")
    all:=append([]byte{99,10,20,30,40},v.tail...);all=append(all,88)
    d:=all[1:len(all)-1:len(all)]
    p,e,err=v.f(d,false);need(err==nil&&e==nil&&len(p)==len(d)&&cap(p)==cap(d));p[0]=11;need(all[1]==11);all[1]=10
    fmt.Println(v.label+"/bypass-alias ok")
    p,e,err=v.f(d,true);need(err==nil&&len(p)==2&&len(e)==2&&cap(p)==cap(d)&&cap(e)==cap(d)-2&&p[0]==10&&p[1]==20&&e[0]==30&&e[1]==40)
    p[1]=21;e[1]=41;need(all[2]==21&&all[4]==41&&all[0]==99&&all[len(all)-1]==88)
    all[3]=31;need(e[0]==31&&p[:cap(p)][2]==31)
    fmt.Println(v.label+"/valid-offset-alias ok")
    p,e,err=v.f(d[:1],true);need(p==nil&&e==nil&&err==bad&&err!=other&&err.Error()==other.Error())
    fmt.Println(v.label+"/short-error-identity ok")
    badWidth:=append([]byte{10,20},v.tail...);if v.big{badWidth[2]=1}else{badWidth[3]=1}
    p,e,err=v.f(badWidth,true);need(p==nil&&e==nil&&err==bad&&err!=other)
    fmt.Println(v.label+"/wide-error-identity ok")
    p,e,err=v.f(v.zero,true)
    if v.big{need(err==nil&&p!=nil&&e!=nil&&len(p)==0&&len(e)==0&&cap(p)==2&&cap(e)==2)}else{need(p==nil&&e==nil&&err==bad&&err!=other)}
    fmt.Println(v.label+"/zero-width ok")
  }
}
`

const typedIRNeutralEndianReadRustDriver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
@EXTRA_RUNTIME@
mod fragment;
use go_memory::Slice;
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::rc::Rc;
type S=Slice<u8>;
type Marker=Rc<u8>;
const MARKER:TypeInfo=TypeInfo{key:TypeKey(0x52470111),name:"*base.neutralReadMarker",comparable:true};
const ERROR:MethodKey=MethodKey(0x52470112);
fn marker(value:Marker)->InterfaceValue{
 BoxBuilder::new(MARKER,value,&[ERROR]).method(ERROR,|_:&Marker,():()|b"bad summary".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b))).key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
fn f(d:S,b:bool,bad:&InterfaceValue)->(S,S,InterfaceValue){fragment::@SYMBOL@(d,if b{@FLAG@}else{0},bad.clone())}
fn main(){
 let bad=marker(Rc::new(1));let other=marker(Rc::new(1));assert!(!bad.go_equal(&other).unwrap());
 let (p,e,err)=f(S::default(),false,&bad);assert!(p.is_nil()&&e.is_nil()&&err.is_nil());
 let (p,e,err)=f(S::literal(vec![]),false,&bad);assert!(!p.is_nil()&&p.len()==0&&p.cap()==0&&e.is_nil()&&err.is_nil());
 println!("@LABEL@/bypass-nil-empty ok");
 let mut raw=vec![99,10,20,30,40];raw.extend_from_slice(&[@TAIL@]);raw.push(88);let all=S::literal(raw);
 let d=all.view(Some(1),Some(all.len()-1),Some(all.len()));
 let (p,e,err)=f(d.clone(),false,&bad);assert!(err.is_nil()&&e.is_nil()&&p.len()==d.len()&&p.cap()==d.cap());p.set(0,11);assert!(all.get(1)==11);all.set(1,10);
 println!("@LABEL@/bypass-alias ok");
 let (p,e,err)=f(d.clone(),true,&bad);assert!(err.is_nil()&&p.len()==2&&e.len()==2&&p.cap()==d.cap()&&e.cap()==d.cap()-2&&p.get(0)==10&&p.get(1)==20&&e.get(0)==30&&e.get(1)==40);
 p.set(1,21);e.set(1,41);assert!(all.get(2)==21&&all.get(4)==41&&all.get(0)==99&&all.get(all.len()-1)==88);all.set(3,31);assert!(e.get(0)==31&&p.view(None,Some(p.cap()),None).get(2)==31);
 println!("@LABEL@/valid-offset-alias ok");
 let (p,e,err)=f(d.view(None,Some(1),None),true,&bad);assert!(p.is_nil()&&e.is_nil()&&err.go_equal(&bad).unwrap()&&!err.go_equal(&other).unwrap());
 println!("@LABEL@/short-error-identity ok");
 let mut raw=vec![10,20];raw.extend_from_slice(&[@TAIL@]);raw[@WIDE_INDEX@]=1;
 let (p,e,err)=f(S::literal(raw),true,&bad);assert!(p.is_nil()&&e.is_nil()&&err.go_equal(&bad).unwrap()&&!err.go_equal(&other).unwrap());
 println!("@LABEL@/wide-error-identity ok");
 let (p,e,err)=f(S::literal(vec![@ZERO@]),true,&bad);
 if @BIG@{assert!(err.is_nil()&&!p.is_nil()&&!e.is_nil()&&p.len()==0&&e.len()==0&&p.cap()==2&&e.cap()==2)}
 else{assert!(p.is_nil()&&e.is_nil()&&err.go_equal(&bad).unwrap()&&!err.go_equal(&other).unwrap())}
 println!("@LABEL@/zero-width ok");
}
`

func typedIRPrepareNeutralEndianReadRuntime(t *testing.T,workspace,companion,source string)*typedIRNeutralFragmentRuntime{
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,workspace,"neutral-endian-read-runtime")
    if q==nil{return nil}
    // Retain exact original neutral declaration bodies and globals; the
    // additional accessor exposes the checked singleton only to the caller.
    labels:=[]string{"read_little32","read_big16"}
    expected:=map[string]string{}
    for _,label:=range labels{
        for _,row:=range []string{"bypass-nil-empty","bypass-alias","valid-offset-alias","short-error-identity","wide-error-identity","zero-width"}{
            expected[label]+=label+"/"+row+" ok\n"
        }
    }
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "endian_read_globals.go":[]byte(companion),
        "endian_read_descriptor.go":[]byte(source),
        "neutral_read_caller.go":[]byte("package base\nfunc NeutralReadCallerError() error{return broken}\n"),
        "cmd/neutral/main.go":[]byte(typedIRNeutralEndianReadNativeDriver),
    },nil,labels,expected)
    return q
}

func(q *typedIRNeutralFragmentRuntime)runEndianRead(t *testing.T,label string,r *typedIRFocusedLocalEndianReadFragmentReceipt,big bool){
    t.Helper()
    if r==nil||r.StartupAuthority||r.ApplicationAuthority||r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
        !regexp.MustCompile("^s_[0-9]+_g_[A-Za-z0-9_]+$").MatchString(r.RustSymbol)||!regexp.MustCompile("^Record_[0-9]+$").MatchString(r.StockReceiverRustRecord){
        t.Fatal("different exact neutral read source receipt")
    }
    empty:="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+r.StockReceiverRustRecord+" {\n}\n"
    if r.TypesRust!=empty{t.Fatal("different exact independent empty endian record")}
    files:=map[string][]byte{"fragment.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust)}
    required:=map[string]bool{"go_memory.rs":false,"go_callable.rs":false,"go_interface.rs":false,"go_interface_std.rs":false,"go_fmt_scalar.rs":false}
    extra:=""
    if len(r.RuntimeAssets)!=len(r.RuntimeSources){t.Fatal("different complete runtime source roster")}
    for i,row:=range r.RuntimeAssets{
        x:=r.RuntimeSources[i];raw:=[]byte(x.Source)
        if x.Path!=row.Path||x.SHA256!=row.SHA256||externalSHA(raw)!=row.SHA256||len(raw)==0||files[row.Path]!=nil{t.Fatal("different actual runtime asset")}
        if _,ok:=required[row.Path];ok{required[row.Path]=true}else if row.Path=="typed_ir_runtime.rs"{extra="mod typed_ir_runtime;"}else{t.Fatal("unknown actual runtime asset")}
        files[row.Path]=raw
    }
    for name,ok:=range required{if !ok{t.Fatal("missing required runtime asset",name)}}
    flag,tail,wide,zero,mode:="4u8","2,0,0,0","3","0,0,0,0","false"
    if big{flag,tail,wide,zero,mode="32u16","0,2","2","0,0","true"}
    driver:=strings.NewReplacer("@EXTRA_RUNTIME@",extra,"@SYMBOL@",r.RustSymbol,"@FLAG@",flag,"@TAIL@",tail,"@WIDE_INDEX@",wide,"@ZERO@",zero,"@BIG@",mode,"@LABEL@",label).Replace(typedIRNeutralEndianReadRustDriver)
    if strings.Contains(driver,"@"){t.Fatal("unresolved neutral endian read driver ABI")}
    files["main.rs"]=[]byte(driver)
    q.runFragment(t,label,files)
}
