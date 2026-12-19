use go2rust_output::{p_a0af9f865bf637e6::g_Clean,go_string::Str};
use std::{env,fs,hint::black_box,time::Instant};
#[cfg(feature="count-alloc")]
mod count {
 use std::{alloc::{GlobalAlloc,Layout,System},sync::atomic::{AtomicU64,Ordering::Relaxed}};
 struct Observer; static N:AtomicU64=AtomicU64::new(0); static BYTES:AtomicU64=AtomicU64::new(0);
 #[global_allocator] static A:Observer=Observer;
 unsafe impl GlobalAlloc for Observer{
  unsafe fn alloc(&self,l:Layout)->*mut u8{N.fetch_add(1,Relaxed);BYTES.fetch_add(l.size() as u64,Relaxed);unsafe{System.alloc(l)}}
  unsafe fn alloc_zeroed(&self,l:Layout)->*mut u8{N.fetch_add(1,Relaxed);BYTES.fetch_add(l.size() as u64,Relaxed);unsafe{System.alloc_zeroed(l)}}
  unsafe fn realloc(&self,p:*mut u8,l:Layout,n:usize)->*mut u8{N.fetch_add(1,Relaxed);BYTES.fetch_add(n as u64,Relaxed);unsafe{System.realloc(p,l,n)}}
  unsafe fn dealloc(&self,p:*mut u8,l:Layout){unsafe{System.dealloc(p,l)}}
 }
 pub fn get()->u64{N.load(Relaxed)}
 pub fn bytes()->u64{BYTES.load(Relaxed)}
}
#[cfg(feature="count-alloc")] use count::{get,bytes};
#[cfg(not(feature="count-alloc"))] fn get()->u64{0}
#[cfg(not(feature="count-alloc"))] fn bytes()->u64{0}
fn decode(s:&str)->Str{
 if s=="-"{return Str::new(b"")}
 Str::new(&(0..s.len()).step_by(2).map(|x|u8::from_str_radix(&s[x..x+2],16).unwrap()).collect::<Vec<_>>())
}
fn output(s:&Str)->String{
 if s.len()==0{return "-".to_owned()}
 s.bytes().iter().map(|x|format!("{x:02x}")).collect()
}
#[cfg(feature="literal")]
fn literal_control(){
 let s=Str::from_static(b"a\xffb");
 let alias=s.clone();
 let view=s.view(Some(1),None);
 assert_eq!((s+&Str::new(b"-tail")).bytes(),b"a\xffb-tail");
 assert_eq!(alias.bytes(),b"a\xffb");
 assert_eq!((view+&Str::new(b"!")).bytes(),b"\xffb!");
 assert_eq!(alias.bytes(),b"a\xffb");
 assert_eq!(format!("{:?}",alias), "Str([97, 255, 98], 0, 3)");
 assert_eq!(Str::default().bytes(),b"");
 let owned=Str::new(b"abc");
 let alias=owned.clone();
 assert_eq!((owned+&Str::new(b"def")).bytes(),b"abcdef");
 assert_eq!(alias.bytes(),b"abc");
 let owned=Str::new(b"xyz");
 assert_eq!((owned+&Str::from_static(b"!")).bytes(),b"xyz!");
 println!("static and owned string aliases, substring, concat, default and invalid byte controls pass");
}
fn main(){
 let a:Vec<_>=env::args().collect();
 #[cfg(feature="literal")]
 if a.len()==2 && a[1]=="alias-control"{literal_control();return}
 let cases:Vec<_>=fs::read_to_string(&a[1]).unwrap().lines().map(decode).collect();
 let mode=&a[2];
 if mode=="check" {for x in &cases{println!("{}",output(&g_Clean(x.clone())))};return;}
 if mode=="alloc-rows" {
    assert!(cfg!(feature="count-alloc"));
    let h=Str::new(b"canonical-held");
    let before=get(); let before_bytes=bytes();
    for _ in 0..100{let _=black_box(h.clone());}
    assert_eq!(get()-before,0,"observer/control clone");
    assert_eq!(bytes()-before_bytes,0,"observer/control clone bytes");
    let before=get(); let before_bytes=bytes();
    for _ in 0..100{let _=black_box(vec![1u8;13]);}
    assert_eq!(get()-before,100,"observer/control allocation");
    assert_eq!(bytes()-before_bytes,1300,"observer/control allocation bytes");
    for x in &cases {
        let _=black_box(g_Clean(x.clone()));
        let pre=get(); let pre_bytes=bytes();
        for _ in 0..100 {let _=black_box(g_Clean(black_box(x.clone())));}
        let events=get()-pre;
        let nbytes=bytes()-pre_bytes; println!("{} {} {}",output(x),events,nbytes);
    }
    return;
 }
 let n=a[3].parse::<usize>().unwrap();
 for x in &cases {let _=black_box(g_Clean(x.clone()));}
 let mut sum=0u64;
 let pre=get(); let pre_bytes=bytes(); let clock=Instant::now();
 for j in 0..n{
    let x=g_Clean(black_box(cases[j%cases.len()].clone()));
    let b=x.bytes();
    sum+=b.len() as u64;
    if !b.is_empty(){sum+=b[0] as u64+b[b.len()-1] as u64;}
    let _=black_box(x);
 }
 let ns=clock.elapsed().as_nanos();
 let events=get()-pre;
 if mode=="alloc"{assert!(cfg!(feature="count-alloc"));let nbytes=bytes()-pre_bytes;println!("{} {} {}",events,nbytes,black_box(sum));}
 else {assert!(!cfg!(feature="count-alloc"));println!("{} {}",ns,black_box(sum));}
}
