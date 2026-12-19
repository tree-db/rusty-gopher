use go2rust_output::{go_string::Str,p_7b99c911cde9e636::g_ParseDuration};
use std::{env,hint::black_box,time::Instant};
#[cfg(feature="count")]
mod obs {
 use std::{alloc::{GlobalAlloc,Layout,System},sync::atomic::{AtomicU64,Ordering::Relaxed}};
 struct Ob;#[global_allocator]static A:Ob=Ob;static N:AtomicU64=AtomicU64::new(0);static B:AtomicU64=AtomicU64::new(0);
 unsafe impl GlobalAlloc for Ob{
  unsafe fn alloc(&self,l:Layout)->*mut u8 {let p=unsafe{System.alloc(l)};if !p.is_null(){N.fetch_add(1,Relaxed);B.fetch_add(l.size() as u64,Relaxed);}p}
  unsafe fn alloc_zeroed(&self,l:Layout)->*mut u8 {let p=unsafe{System.alloc_zeroed(l)};if !p.is_null(){N.fetch_add(1,Relaxed);B.fetch_add(l.size() as u64,Relaxed);}p}
  unsafe fn realloc(&self,p:*mut u8,l:Layout,n:usize)->*mut u8 {let p=unsafe{System.realloc(p,l,n)};if !p.is_null(){N.fetch_add(1,Relaxed);B.fetch_add(n as u64,Relaxed);}p}
  unsafe fn dealloc(&self,p:*mut u8,l:Layout){unsafe{System.dealloc(p,l)}}
 }
 pub fn read()->(u64,u64){(N.load(Relaxed),B.load(Relaxed))}
}
#[cfg(not(feature="count"))]mod obs{pub fn read()->(u64,u64){(0,0)}}
fn input(key:&str)->Str{
 let b = match key {"zero"=>b"0".to_vec(),"short"=>b"250ms".to_vec(),"micro"=>"1µs2μs".as_bytes().to_vec(),
 "negative"=>b"-1.5h".to_vec(),"components"=>b"1h2m3.004005006s".to_vec(),"repeat4"=>b"1ns".repeat(4),
 "repeat32"=>b"1ns".repeat(32),"repeat256"=>b"1ns".repeat(256),"malformed"=>b"1\xff".to_vec(),_=>panic!("unknown tape")};
 Str::new(&b)
}
#[inline(never)]fn sample(raw:&Str)->(u64,u64){let (a,b)=g_ParseDuration(black_box(raw.clone()));(a as u64,b.is_some() as u64)}
fn main(){
 let args:Vec<_>=env::args().collect();assert_eq!(args.len(),4);
 let (mode,key)=(&args[1][..],&args[2][..]);let n:u64=args[3].parse().unwrap();assert!(n>0);
 let raw=input(key);
 for _ in 0..100 {black_box(sample(&raw));}
 let before=obs::read();let start=Instant::now();let mut sink=0u64;
 for _ in 0..n {let (a,b)=sample(&raw);sink=sink.wrapping_mul(31).wrapping_add(a).wrapping_add(b<<61);}
 let elapsed=start.elapsed().as_nanos();
 let after=obs::read();
 match mode { "alloc"=>println!("{} {} {}",after.0-before.0,after.1-before.1,black_box(sink)),
 "time"=>println!("{} {}",elapsed,black_box(sink)), "check"=>{let(a,b)=sample(&raw);println!("{} {}",a,b)}, _=>panic!("bad mode") }
}
