use go2rust_output::{go_slice::Slice,go_string::Str,p_103f5f79603940e2::{g_Diff,g_DiffChunks}};
use std::io::{self,BufRead,Write};
fn unhex(s:&str)->Vec<u8>{assert_eq!(0,s.len()%2);(0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect()}
fn hex(w:&mut String,b:&[u8]){use std::fmt::Write;for x in b{write!(w,"{x:02x}").unwrap()}}
fn slice(s:&[u8],fl:&str)->Slice<Str>{match fl{"0"=>Slice::default(),"1"=>Slice::literal(vec![]),"2"=>Slice::literal(s.split(|&x|x==b'\n').map(Str::new).collect()),_=>panic!("input flag")}}
fn record(w:&mut String,s:&Slice<Str>){if s.is_nil(){w.push('n')}else{w.push_str("s[");for x in s.to_vec(){hex(w,x.bytes());w.push(',')}w.push(']')}}
fn main()->io::Result<()>{
	let out=io::stdout();let mut out=io::BufWriter::new(out.lock());let mut w=String::new();
	for raw in io::stdin().lock().lines(){
		let raw=raw?;let p:Vec<_>=raw.split('|').collect();assert_eq!(p.len(),4);let a=unhex(p[0]);let b=unhex(p[1]);
		w.clear();hex(&mut w,g_Diff(Str::new(&a),Str::new(&b)).bytes());w.push('|');
		let chunks=g_DiffChunks(slice(&a,p[2]),slice(&b,p[3]));
		if chunks.is_nil(){w.push('n')}else{w.push_str("s[");for c in chunks.to_vec(){record(&mut w,&c.g_Added);record(&mut w,&c.g_Deleted);record(&mut w,&c.g_Equal);w.push(',')}w.push(']')};w.push('\n');out.write_all(w.as_bytes())?;
	}out.flush()
}
