use go2rust_output::{PKG as sw, go_ptr::Ptr,go_slice::Slice,go_string::Str};
use std::rc::Rc;
fn hex(a:&[u8])->String {a.iter().map(|b|format!("{b:02x}")).collect()}
fn status(e:Option<Rc<Str>>)->String {e.map(|s|hex(s.bytes())).unwrap_or_else(||"nil".into())}
fn main(){
 use sw::g_WriteSeeker as W;
 let w=Ptr::new(W::default());
 let(n,e)=W::g_Write(w.clone(),Slice::default());println!("zero {n} {} {}",status(e),W::g_BytesWritten(w.clone()).is_nil());
 let(n,e)=W::g_Write(w.clone(),Slice::literal(vec![1,2]));let now=W::g_BytesWritten(w.clone());println!("start {n} {} {} {}",status(e),hex(&now.to_vec()),now.cap());
 let keep=W::g_BytesWritten(w.clone());W::g_Seek(w.clone(),1,0);W::g_Write(w.clone(),Slice::literal(vec![9]));println!("overlap {} {}",hex(&keep.to_vec()),hex(&W::g_BytesWritten(w.clone()).to_vec()));
 W::g_Seek(w.clone(),1,0);let p=Slice::literal(vec![0xcc;3]);let(n,e)=W::g_Read(w.clone(),p.clone());println!("short {n} {} {}",status(e),hex(&p.to_vec()));
 let(n,e)=W::g_Read(w.clone(),p.clone());println!("eof {n} {} {}",status(e),hex(&p.to_vec()));
 W::g_Write(w.clone(),Slice::literal(vec![0x5a;513]));keep.set(0,0x44);let now=W::g_BytesWritten(w.clone());println!("grow {} {} {} {}",hex(&keep.to_vec()),hex(&now.to_vec()[..3]),now.len(),now.cap());
 for mode in -1..=4 {for delta in [-600,-1,0,1,511,514,515,600] {W::g_Seek(w.clone(),3,0);let(next,e)=W::g_Seek(w.clone(),delta,mode);let(current,_)=W::g_Seek(w.clone(),0,1);println!("seek {mode} {delta} {next} {current} {}",status(e));}}
}
