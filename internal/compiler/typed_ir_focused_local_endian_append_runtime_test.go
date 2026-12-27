package compiler

import (
    "fmt"
    "regexp"
    "strings"
    "testing"
)

// The shared neutral-fragment driver infrastructure does the single native
// build/run and independent Go-free Rust debug/release runs. This file supplies
// only the byte-slice fixture, fixed independent transcripts, and exact ABI.
const typedIRNeutralEndianNativeDriver=`package main
import ("example.test/base";"fmt")
type setup struct { dst,tail,arena,tArena []byte }
func cases(id int) setup {
  switch id {
  case 0: return setup{}
  case 1: a:=make([]byte,0,0);return setup{dst:a,tail:make([]byte,0,0),arena:a}
  case 3: a:=[]byte{1,2,3,4,5,6,7,8}; t:=[]byte{9};return setup{dst:a[1:3:8],tail:t,arena:a,tArena:t}
  case 4: a:=[]byte{1,2,3,4,5,6}; t:=[]byte{9,10};return setup{dst:a[1:3:5],tail:t,arena:a,tArena:t}
  case 5: a:=[]byte{1,2,3,4}; t:=[]byte{9,10};return setup{dst:a[0:3:4],tail:t,arena:a,tArena:t}
  case 7: a:=[]byte{1,2,3,4,5,6,7,8,9,10,11,12};return setup{dst:a[1:4:12],tail:a[3:7:12],arena:a,tArena:a}
  case 10: t:=make([]byte,300);for i:=range t { t[i]=byte(i*19+3) };return setup{tail:t,tArena:t}
  default: panic("unknown case")
  }
}
func bytes(s []byte) string {if s==nil{return "nil"}; if len(s)==0{return "empty"};return fmt.Sprintf("%x",s)}
func desc(s []byte) string {return fmt.Sprintf("%t,%d,%d,%s",s==nil,len(s),cap(s),bytes(s))}
func main(){
 for _,variant:=range []struct{label string;fn func([]byte,[]byte)[]byte}{
  {"heap_little32",base.JoinBytes},{"heap_big16",base.Big16},{"heap_clean",base.JoinBytes},
 }{
  for _,id:=range []int{0,1,3,4,5,7,10} {
    c:=cases(id); out:=variant.fn(c.dst,c.tail)
    before:=desc(out); beforeA:=desc(c.arena);beforeT:=desc(c.tArena)
    if cap(out)>0 {out[:cap(out)][0]=0xe1}
    afterA:=desc(c.arena);afterT:=desc(c.tArena)
    if len(c.arena)>0 {c.arena[len(c.arena)-1]=0xe2}
    fmt.Printf("%s|%d|%s|%s|%s|%s|%s|%s|%s\n",variant.label,id,before,beforeA,beforeT,afterA,afterT,desc(out),bytes(out[:cap(out)]))
  }
 }
}
`
const typedIRNeutralEndianRustDriver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod fragment;
use go_memory::Slice;
type S=Slice<u8>;
struct Setup{dst:S,tail:S,arena:S,t_arena:S}
fn lit(v:Vec<u8>)->S{S::literal(v)}
fn cases(id:u8)->Setup{
    let nil=||S::default();
    match id{
        0=>Setup{dst:nil(),tail:nil(),arena:nil(),t_arena:nil()},
        1=>{let a=lit(vec![]);Setup{dst:a.clone(),tail:lit(vec![]),arena:a,t_arena:nil()}},
        3=>{let a=lit(vec![1,2,3,4,5,6,7,8]);let t=lit(vec![9]);Setup{dst:a.view(Some(1),Some(3),Some(8)),tail:t.clone(),arena:a,t_arena:t}},
        4=>{let a=lit(vec![1,2,3,4,5,6]);let t=lit(vec![9,10]);Setup{dst:a.view(Some(1),Some(3),Some(5)),tail:t.clone(),arena:a,t_arena:t}},
        5=>{let a=lit(vec![1,2,3,4]);let t=lit(vec![9,10]);Setup{dst:a.view(Some(0),Some(3),Some(4)),tail:t.clone(),arena:a,t_arena:t}},
        7=>{let a=lit(vec![1,2,3,4,5,6,7,8,9,10,11,12]);Setup{dst:a.view(Some(1),Some(4),Some(12)),
               tail:a.view(Some(3),Some(7),Some(12)),arena:a.clone(),t_arena:a}},
        10=>{let t=lit((0u32..300).map(|i|(i*19+3) as u8).collect());Setup{dst:nil(),tail:t.clone(),arena:nil(),t_arena:t}},
        _=>panic!("unknown case")
    }
}
fn bytes(s:&S)->String{
    if s.is_nil(){return "nil".to_string()}
    if s.len()==0{return "empty".to_string()}
    (0..s.len()).map(|i|format!("{:02x}",s.get(i))).collect::<Vec<_>>().join("")
}
fn desc(s:&S)->String{format!("{},{},{},{}",s.is_nil(),s.len(),s.cap(),bytes(s))}
fn main(){
    for id in [0u8,1,3,4,5,7,10]{
        let c=cases(id);let out=fragment::@ROOT_SYMBOL@(c.dst,c.tail);
        let before=desc(&out);let before_a=desc(&c.arena);let before_t=desc(&c.t_arena);
        if out.cap()>0{out.view(None,Some(out.cap()),None).set(0,0xe1);}
        let after_a=desc(&c.arena);let after_t=desc(&c.t_arena);
        if c.arena.len()>0{c.arena.set(c.arena.len()-1,0xe2);}
        println!("@LABEL@|{}|{}|{}|{}|{}|{}|{}|{}",id,before,before_a,before_t,after_a,after_t,desc(&out),bytes(&out.view(None,Some(out.cap()),None)));
    }
}
`
const typedIRNeutralEndianLittleExpected=`0|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|nil
1|false,0,0,empty|false,0,0,empty|true,0,0,nil|false,0,0,empty|true,0,0,nil|false,0,0,empty|empty
3|false,7,7,02030901000000|false,8,8,0102030901000000|false,1,1,09|false,8,8,01e1030901000000|false,1,1,09|false,7,7,e10309010000e2|e10309010000e2
4|false,8,8,0203090a02000000|false,6,6,010203090a06|false,2,2,090a|false,6,6,010203090a06|false,2,2,090a|false,8,8,e103090a02000000|e103090a02000000
5|false,9,16,010203090a02000000|false,4,4,01020304|false,2,2,090a|false,4,4,01020304|false,2,2,090a|false,9,16,e10203090a02000000|e10203090a0200000000000000000000
7|false,11,11,0203040405060704000000|false,12,12,010203040405060704000000|false,12,12,010203040405060704000000|false,12,12,01e103040405060704000000|false,12,12,01e103040405060704000000|false,11,11,e1030404050607040000e2|e1030404050607040000e2
10|false,304,320,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e21342c010000|true,0,0,nil|false,300,300,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134|true,0,0,nil|false,300,300,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134|false,304,320,e116293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e21342c010000|e116293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e21342c01000000000000000000000000000000000000
`
const typedIRNeutralEndianBigExpected=`0|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|nil
1|false,0,0,empty|false,0,0,empty|true,0,0,nil|false,0,0,empty|true,0,0,nil|false,0,0,empty|empty
3|false,5,7,0203090001|false,8,8,0102030900010708|false,1,1,09|false,8,8,01e1030900010708|false,1,1,09|false,5,7,e103090001|e10309000107e2
4|false,6,8,0203090a0002|false,6,6,010203090a06|false,2,2,090a|false,6,6,010203090a06|false,2,2,090a|false,6,8,e103090a0002|e103090a00020000
5|false,7,8,010203090a0002|false,4,4,01020304|false,2,2,090a|false,4,4,01020304|false,2,2,090a|false,7,8,e10203090a0002|e10203090a000200
7|false,9,11,020304040506070004|false,12,12,010203040405060700040b0c|false,12,12,010203040405060700040b0c|false,12,12,01e103040405060700040b0c|false,12,12,01e103040405060700040b0c|false,9,11,e10304040506070004|e103040405060700040be2
10|false,302,320,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134012c|true,0,0,nil|false,300,300,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134|true,0,0,nil|false,300,300,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134|false,302,320,e116293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134012c|e116293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134012c000000000000000000000000000000000000
`

func typedIRNeutralEndianExpected(label,rows string)string{
    var b strings.Builder
    for _,row:=range strings.Split(strings.TrimSuffix(rows,"\n"),"\n"){
        fmt.Fprintln(&b,label+"|"+row)
    }
    return b.String()
}

func typedIRPrepareNeutralEndianRuntime(t *testing.T,workspace,positive,big string)*typedIRNeutralFragmentRuntime{
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,workspace,"neutral-endian-runtime")
    if q==nil{return nil}
    // Same exact checked positive bodies/constant declarations. The clean
    // observation has the same JoinBytes body, with only the unrelated
    // source-fence directive absent; no selected wrapper is executed.
    source:="package base\nimport \"encoding/binary\"\nconst Extent = 4\nconst SmallExtent = 2\n"+positive+big
    labels:=[]string{"heap_little32","heap_big16","heap_clean"}
    expected:=map[string]string{
        labels[0]:typedIRNeutralEndianExpected(labels[0],typedIRNeutralEndianLittleExpected),
        labels[1]:typedIRNeutralEndianExpected(labels[1],typedIRNeutralEndianBigExpected),
        labels[2]:typedIRNeutralEndianExpected(labels[2],typedIRNeutralEndianLittleExpected),
    }
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "fragment_endian_append.go":[]byte(source),
        "cmd/neutral/main.go":[]byte(typedIRNeutralEndianNativeDriver),
    },[]string{heapBuildFlag},labels,expected)
    return q
}

func(q *typedIRNeutralFragmentRuntime)runEndian(t *testing.T,label string,r *typedIRFocusedLocalEndianAppendFragmentReceipt,width int64,owner string){
    t.Helper()
    if r==nil||r.StartupAuthority||r.ApplicationAuthority||r.HeapProfile!=heapMode||
        r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
        !regexp.MustCompile("^s_[0-9]+_g_[A-Za-z0-9_]+$").MatchString(r.RustSymbol)||
        !regexp.MustCompile("^Record_[0-9]+$").MatchString(r.StockReceiverRustRecord){
        t.Fatal("different exact neutral heap fragment receipt")
    }
    abi:="crate::go_memory::Slice<u8>"
    local:="mut [A-Za-z_][A-Za-z0-9_]*: "
    sig:="^pub fn "+regexp.QuoteMeta(r.RustSymbol)+"\\("+local+regexp.QuoteMeta(abi)+", "+local+regexp.QuoteMeta(abi)+"\\) -> "+regexp.QuoteMeta(abi)+" \\{$"
    first,_,_:=strings.Cut(r.Rust,"\n")
    empty:="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+r.StockReceiverRustRecord+" {\n}\n"
    if !regexp.MustCompile(sig).MatchString(first)||r.TypesRust!=empty{
        t.Fatal("different independently expected complete byte-slice/empty stock ABI")
    }
    direction:=map[string]string{"LittleEndian":"le","BigEndian":"be"}[owner]
    if direction==""||(width!=2&&width!=4)||
        strings.Count(r.Rust,".append_slice(")!=2||strings.Count(r.Rust,"crate::go_memory::qualified_heap_capacity")!=2||
        strings.Count(r.Rust,".to_"+direction+"_bytes()")!=1||
        !strings.Contains(r.Rust,fmt.Sprintf(".get(%d)",width-1))||
        !strings.Contains(r.Rust,"args.0.set(i as i64, byte)"){
        t.Fatal("different independently expected existing endian and heap renderer")
    }
    files:=map[string][]byte{"fragment.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust)}
    actual:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime()}
    if len(r.RuntimeAssets)!=len(actual){t.Fatal("different exact neutral heap runtime asset roster")}
    for _,row:=range r.RuntimeAssets{
        raw,ok:=actual[row.Path]
        if !ok||externalSHA(raw)!=row.SHA256||files[row.Path]!=nil{t.Fatal("different actual returned heap runtime asset bytes")}
        files[row.Path]=raw
    }
    driver:=strings.NewReplacer("@ROOT_SYMBOL@",r.RustSymbol,"@LABEL@",label).Replace(typedIRNeutralEndianRustDriver)
    if strings.Contains(driver,"@"){t.Fatal("unresolved neutral heap ABI")}
    files["main.rs"]=[]byte(driver)
    q.runFragment(t,label,files)
}
