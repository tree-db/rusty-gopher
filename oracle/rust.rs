use go2rust_output::{go_slice::Slice, go_std, go_string::Str};
use std::io::{BufRead, Write};
fn main() {
    let stdout=std::io::stdout().lock();
    let mut w=std::io::BufWriter::new(stdout);
    for line in std::io::stdin().lock().lines(){
        let line=line.unwrap();
        assert_eq!(line.len()%2,0);
        let b=(0..line.len()).step_by(2).map(|i|u8::from_str_radix(&line[i..i+2],16).unwrap()).collect::<Vec<_>>();
        let src=Slice::literal(b.clone());
        let s=Str::new(&b);
        let (n,err)=go_std::parse_uint16_hex(s.clone());
        assert_eq!(go_std::parse_uint16_hex_bytes(&b), (n,err.clone()));
        write!(w,"{} {} {} {} ",go_std::valid_json(src.clone()),go2rust_output::PKG::g_Valid(src.clone()),go_std::valid_utf8(src),n).unwrap();
        if let Some(e)=err {for k in e.bytes(){write!(w,"{k:02x}").unwrap();}}
        write!(w,":").unwrap();
        for (i,r) in s.char_indices(){write!(w," {i}={r}").unwrap();}
        writeln!(w).unwrap();
    }
}
