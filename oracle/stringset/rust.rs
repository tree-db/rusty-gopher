use go2rust_output::{SET as set,go_ptr::Ptr,go_slice::Slice,go_string::Str};
fn hex(b:&[u8])->String{b.iter().map(|c|format!("{c:02x}")).collect()}
fn render(s:set::g_Set){
 let p=Ptr::new(s.clone());
 println!("S {} {} {} {}",set::g_Set::g_Len(p.clone()),s.g_Index.len(),s.g_Index.cap(),hex(s.g_Data.bytes()));
 for j in 0..set::g_Set::g_Len(p.clone()){
  let k=set::g_Set::g_Elem(p.clone(),j);
  println!("E {} {}",hex(k.bytes()),set::g_Search(p.clone(),k));
 }
}
fn main(){
 let vocab=[&b""[..],b"A",b"aa",b"banana",b"moon","∫".as_bytes(),"🐈".as_bytes(),b"\xff"];
 for mask in 0..256 {
  let b=set::g_NewBuilder();let mut snap=set::g_Set::default();
  for(j,s) in vocab.iter().enumerate(){
   if j==4{snap=set::g_Builder::g_Set(b.clone());}
   if mask&(1<<j)!=0{let x=Str::new(s);set::g_Builder::g_Add(b.clone(),Slice::literal(vec![x.clone(),x]));}
  }
  for(j,s) in vocab.iter().enumerate(){
   let x=Str::new(s);
   if mask&(1<<j)!=0{set::g_Builder::g_Add(b.clone(),Slice::literal(vec![x.clone()]));}
   println!("I {j} {}",set::g_Builder::g_Index(b.clone(),x));
  }
  let current=set::g_Builder::g_Set(b);render(snap);render(current.clone());
  println!("M {}",set::g_Search(Ptr::new(current),Str::new(b"not there")));
 }
 let b=set::g_NewBuilder();set::g_Builder::g_Add(b.clone(),Slice::literal(vec![Str::new(&vec![b'x';65535])]));
 let s=set::g_Builder::g_Set(b.clone());println!("B {} {} {}",set::g_Set::g_Len(Ptr::new(s.clone())),s.g_Data.len(),s.g_Index.get(1));
 std::panic::set_hook(Box::new(|_|{}));
 let result=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||set::g_Builder::g_Add(b,Slice::literal(vec![Str::new(b"y")]))));
 println!("P {}",result.is_err());
}
