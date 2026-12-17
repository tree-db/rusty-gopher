use go2rust_output::{TAG as tag,go_string::Str,go_slice::Slice};
fn hex(b: &[u8]) -> String { b.iter().map(|k| format!("{k:02x}")).collect() }
fn main() {
 let s=Str::new(b"AAA0AAA1AAB0ABA0aaa0xxxx\xff\xff\xff\xff");
 for i in 0..7 { println!("E {}",hex(tag::_g_scalar_496e646578_456c656d(s.clone(),i).bytes())); }
 for a in 0..255u8 {
   for k in [vec![],vec![a],vec![a,b'A'],vec![b'A',b'A',a],vec![b'A',b'A',b'A',a]] {
     let k=Slice::literal(k);
     let idx=tag::_g_scalar_496e646578_496e646578(s.clone(),k.clone());
     let next=if idx>=0 {tag::_g_scalar_496e646578_4e657874(s.clone(),k.clone(),idx)}else{-1};
     println!("I {idx} {next} {}",tag::g_Compare(Str::new(b"AAB0"),k));
   }
 }
 for i in 0..=255u8 {for j in 0..=255u8 {
   let b=Slice::literal(vec![i,j,b'z']);
   let ok=tag::g_FixCase(Str::new(b"AaA"),b.clone());
   println!("F {ok} {}",hex(&b.to_vec()));
 }}
}
