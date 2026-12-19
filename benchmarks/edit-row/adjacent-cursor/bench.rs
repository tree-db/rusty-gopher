#[cfg(feature="count-alloc")]
mod count {
    use std::alloc::{GlobalAlloc,Layout,System};
    use std::sync::atomic::{AtomicU64,Ordering::Relaxed};
    struct Count;static N:AtomicU64=AtomicU64::new(0);
    #[global_allocator] static A:Count=Count;
    unsafe impl GlobalAlloc for Count {
        unsafe fn alloc(&self,l:Layout)->*mut u8{N.fetch_add(1,Relaxed);unsafe{System.alloc(l)}}
        unsafe fn alloc_zeroed(&self,l:Layout)->*mut u8{N.fetch_add(1,Relaxed);unsafe{System.alloc_zeroed(l)}}
        unsafe fn realloc(&self,p:*mut u8,l:Layout,n:usize)->*mut u8{N.fetch_add(1,Relaxed);unsafe{System.realloc(p,l,n)}}
        unsafe fn dealloc(&self,p:*mut u8,l:Layout){unsafe{System.dealloc(p,l)}}
    }
    pub fn get()->u64{N.load(Relaxed)}
}
#[cfg(feature="count-alloc")]use count::get;
#[cfg(not(feature="count-alloc"))]fn get()->u64{0}
use go2rust_output::{go_string::Str,p_b707bc3aa38e3aaf::g_ComputeDistance};
use std::{env,fs,hint::black_box,time::Instant};
fn decode(h:&str)->Str{if h=="-"{return Str::new(&[])};Str::new(&(0..h.len()).step_by(2).map(|i|u8::from_str_radix(&h[i..i+2],16).unwrap()).collect::<Vec<_>>())}
fn main(){
 let a:Vec<_>=env::args().collect();let buf=fs::read_to_string(&a[1]).unwrap();let n=a[2].parse::<usize>().unwrap();
 let pairs:Vec<_>=buf.lines().map(|l|{let(x,y)=l.split_once(' ').unwrap();(decode(x),decode(y))}).collect();
 if a[3]=="check"{for (x,y) in &pairs{println!("{} {}",g_ComputeDistance(x.clone(),y.clone()),g_ComputeDistance(y.clone(),x.clone()));}return;}
 let _=g_ComputeDistance(pairs[0].0.clone(),pairs[0].1.clone());
 let pre=get();let start=Instant::now();let mut sum=0u64;
 for i in 0..n{let(x,y)=&pairs[i%pairs.len()];sum+=g_ComputeDistance(black_box(x.clone()),black_box(y.clone()))as u64}
 let time=start.elapsed().as_nanos();let count=get()-pre;
 println!("{} {}",if cfg!(feature="count-alloc"){count as u128}else{time},black_box(sum));
}
