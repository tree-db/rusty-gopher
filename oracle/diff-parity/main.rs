use go2rust_output::{go_ptr::Ptr,go_slice::Slice,go_string::Str,p_5193a2ce79d71369 as diff,p_3800e674f102c76a as txtar};
use std::{fmt::Write,io::{self,BufRead}};
fn decode(s:&str)->Slice<u8>{
 if s=="-"{return Slice::default()}
 assert_eq!(s.len()%2,0);
 Slice::literal((0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect())
}
fn hex(a:&[u8])->String{
 let mut s=String::new();for b in a{write!(&mut s,"{b:02x}").unwrap()}s
}
fn h(a:&Slice<u8>)->String{if a.is_nil(){"-".into()}else{hex(&a.to_vec())}}
fn snapshot(a:&Ptr<txtar::g_Archive>)->String{
 let v=a.with(Clone::clone);
 let mut s=format!("{};{};{}",h(&v.g_Comment),v.g_Files.is_nil(),v.g_Files.len());
 for f in v.g_Files.to_vec(){write!(&mut s,";{}:{}",hex(f.g_Name.bytes()),h(&f.g_Data)).unwrap()}
 write!(&mut s,";{}",h(&txtar::g_Format(a.clone()))).unwrap();s
}
fn main(){
 for (i,row) in io::stdin().lock().lines().enumerate(){
  let row=row.unwrap();
  let f:Vec<_>=row.split('\t').collect();
  let a=decode(f[1]);
  if f[0]=="d"{
   println!("{i}\td\t{}",h(&diff::g_Diff(Str::new(b"old\0"),a,Str::new(b"new\xc3\xa9\xff"),decode(f[2]))));
  }else{
   let p=txtar::g_Parse(a.clone());
   let b=snapshot(&p);
   for j in (4..a.len() as usize).step_by(5){a.set(j,a.get(j)^0x5a);}
   println!("{i}\tt\t{b}\t{}\t{}",snapshot(&p),h(&a));
  }
 }
}
