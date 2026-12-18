use go2rust_output::{MODULE::{g_Buffer as B,g_NewBuffer},go_slice::Slice};
use std::io::{self,BufWriter,Write};
fn main(){let mut out=BufWriter::new(io::stdout().lock());
for size in 1..=19 {for cursor in 0..size{for start in 0..=size{for n in 0..=size-start{
 let seed=Slice::literal((0..size).map(|i|(i*17+size) as u8).collect());
 let(b,e)=g_NewBuffer(size as i64);assert!(e.is_none());B::g_Write(b.clone(),seed.clone());
 let alias=B::g_Bytes(b.clone());B::g_Write(b.clone(),seed.view(Some(size-cursor),None,None));
 let(count,err)=B::g_Write(b.clone(),alias.view(Some(start),Some(start+n),None));assert!(err.is_none());
 write!(out,"{size}/{cursor}/{start}/{n} {count} {} ",B::g_TotalWritten(b.clone())).unwrap();
 for v in alias.to_vec(){write!(out,"{v:02x}").unwrap()}write!(out," ").unwrap();
 for v in B::g_Bytes(b).to_vec(){write!(out,"{v:02x}").unwrap()} writeln!(out).unwrap();
}}}}}
