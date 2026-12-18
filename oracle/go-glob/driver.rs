use go2rust_output::go_string::Str;
use std::io::{self, BufRead, BufWriter, Write};

fn dec(s:&str)->Str {
    let b:Vec<u8>=(0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect();
    Str::new(&b)
}
fn main(){
    short_circuit();
    let mut out=BufWriter::new(io::stdout().lock());
    for row in io::stdin().lock().lines(){
        let row=row.unwrap();
        let c:Vec<_>=row.split('\t').collect();
        assert_eq!(c.len(),3);
        if c[0]!=MODE { continue; }
        emit(&mut out, dec(c[1]), dec(c[2]));
    }
}
