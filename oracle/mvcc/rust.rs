use go2rust_output::{PKG as m,go_slice::Slice,go_string::Str};
use std::rc::Rc;
type B=Slice<u8>;
type E=Option<Rc<Str>>;
fn lit(x:Vec<u8>)->B{Slice::literal(x)}
fn hex(b:&B)->String{ b.to_vec().iter().map(|k| format!("{k:02x}")).collect()}
fn errnum(e:E)->i64{
 let Some(p)=e else{return 0};
 if m::g_ErrZeroTimestamp.with(|v|Rc::ptr_eq(&p,v.as_ref().unwrap())){return 1}
 if m::g_ErrKeyTooLarge.with(|v|Rc::ptr_eq(&p,v.as_ref().unwrap())){return 2}
 if m::g_ErrWrongNamespace.with(|v|Rc::ptr_eq(&p,v.as_ref().unwrap())){return 3}
 if m::g_ErrMalformedKey.with(|v|Rc::ptr_eq(&p,v.as_ref().unwrap())){return 4}
 panic!("unrecognized error {}",String::from_utf8_lossy(p.bytes()));
}
fn out(pre:&str,b:B,e:E){println!("{pre} {} {} {} {} {}",b.is_nil(),b.len(),b.cap(),hex(&b),errnum(e));}
fn next(st:&mut u32)->u8{*st=st.wrapping_mul(1664525).wrapping_add(1013904223);(*st>>24) as u8}
fn check(k:B,i:u64){
 let ts=i|(1<<63);
 let(n,e)=m::g_EncodedLen(k.clone());println!("L {n} {}",errnum(e));
 let(p,e)=m::g_Encode(k.clone(),ts);out("P",p.clone(),e);
 let(b,e)=m::g_Append(lit(vec![8,9]),k.clone(),ts);out("A",b,e);
 let(b,e)=m::g_Append(lit(vec![8,9]),k.clone(),0);out("Z",b,e);
 for dst in [B::default(),lit(vec![7,6])]{
  let(b,t,e)=m::g_DecodeAppend(dst,p.clone());println!("T {t}");out("D",b,e);
 }
 let(b,t,e)=m::g_Decode(p.clone());println!("T {t}");out("D",b,e);
 let(lo,e)=m::g_AppendKeyVersionsLower(B::default(),k.clone());out("l",lo.clone(),e);
 let(hi,e)=m::g_AppendKeyVersionsUpper(B::default(),k.clone());out("h",hi.clone(),e);
 let(b,e)=m::g_AppendLogicalPrefixLower(B::default(),k.clone());out("a",b,e);
 let(b,e)=m::g_AppendLogicalPrefixUpper(B::default(),k);out("z",b,e);
 let mut x=vec![9];x.extend(p.to_vec());
 for q in [p.clone(),lo,hi.clone(),lit(x)]{
  let(a,ok)=m::g_VersionAffinityPrefix(q.clone());println!("F {} {ok} {}",m::g_InNamespace(q.clone()),hex(&a));
  let(b,ok)=m::g_VersionPrefix(q.clone());println!("V {ok} {}",hex(&b));
  let(c,ok)=m::g_ExactVersionRange(q,hi.clone());println!("X {ok} {}",hex(&c));
 }
 if !p.is_nil(){
  let(pre,ok)=m::g_VersionPrefix(p.clone());assert!(ok);
  pre.set(0,42);println!("S {}",p.get(0));
 }
}
fn main(){
 let mut g=142091u32;
 out("N",m::g_AppendNamespaceLower(lit(vec![3])),None);
 out("U",m::g_AppendNamespaceUpper(lit(vec![3])),None);
 for i in 0..1800{
  let k=(0..i%47).map(|_|{let b=next(&mut g);if b%5==0{0}else{b}}).collect();check(lit(k),i);
 }
 for n in [32758,32759,65517,65518,65519,65535,65536]{
  for fill in [0u8,255]{
   let(p,e)=m::g_Encode(lit(vec![fill;n]),1);println!("B {n} {fill} {} {}",p.len(),errnum(e));
  }
 }
 for i in 0..2240{
  let(q,_)=m::g_Encode(lit(vec![2,0,255,1]),1);
  let n=i%(q.len() as usize);
  let q=if i%2==0{q.view(None,Some(n),None)}else{q.set(n,next(&mut g));q};
  let(b,t,e)=m::g_DecodeAppend(lit(vec![3]),q);println!("M {t}");out("m",b,e);
 }
}
