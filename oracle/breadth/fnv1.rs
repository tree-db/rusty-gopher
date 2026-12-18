use std::io::{self, BufRead};
use go2rust_output::{go_slice::Slice,go_string::Str, p_96d81fcafc0cb075::*};
fn main() {
 for ln in io::stdin().lock().lines() {
  let ln=ln.unwrap(); let mut a=ln.split('\t'); let x=a.next().unwrap().parse::<u64>().unwrap();
  let y=a.next().unwrap().parse::<u64>().unwrap(); let h=a.next().unwrap();
  assert!(a.next().is_none()); let b=(0..h.len()).step_by(2).map(|i|u8::from_str_radix(&h[i..i+2],16).unwrap()).collect::<Vec<_>>();
  let rs=Str::new(&b); let rb=Slice::literal(b);
  println!("{} {} {} {} {} {} {} {} {} {} {} {} {} {}",g_Init64,g_HashString64(rs.clone()),g_HashBytes64(rb.clone()),g_HashUint64(x),g_AddString64(y,rs.clone()),g_AddBytes64(y,rb.clone()),g_AddUint64(y,x),g_Init32,g_HashString32(rs.clone()),g_HashBytes32(rb.clone()),g_HashUint32(x as u32),g_AddString32(y as u32,rs),g_AddBytes32(y as u32,rb),g_AddUint32(y as u32,x as u32));
 }
}
