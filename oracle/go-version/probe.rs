use go2rust_output::go_std::{strings_cut, strings_has_prefix};
use go2rust_output::go_string::Str;
use go2rust_output::p_646541c920033670::{g_Compare, g_IsValid, g_Lang};
use std::io::{Read, Write};

fn read<'a>(it: &mut &'a [u8]) -> Option<&'a [u8]> {
    if it.is_empty() { return None; }
    let n = u16::from_le_bytes([it[0],it[1]]) as usize;
    let (field, tail) = it[2..].split_at(n);
    *it = tail;
    Some(field)
}

fn write(out: &mut impl Write, value: &Str) {
    out.write_all(&u16::try_from(value.len()).unwrap().to_le_bytes()).unwrap();
    out.write_all(value.bytes()).unwrap();
}

fn main() {
    let mut rows = Vec::new();
    std::io::stdin().read_to_end(&mut rows).unwrap();
    let mut it = rows.as_slice();
    let mut out = std::io::BufWriter::new(std::io::stdout().lock());
    while let Some(a) = read(&mut it) {
        let a = Str::new(a);
        let b = Str::new(read(&mut it).expect("missing right operand"));
        let sep = Str::new(read(&mut it).expect("missing separator"));
        let (left, right, found) = strings_cut(a.clone(), sep.clone());
        let flags = (g_Compare(a.clone(), b.clone())+1) as u8
            | (u8::from(g_IsValid(a.clone())) << 2)
            | (u8::from(found) << 3)
            | (u8::from(strings_has_prefix(b, sep)) << 4);
        out.write_all(&[flags]).unwrap();
        write(&mut out, &g_Lang(a));
        write(&mut out, &left);
        write(&mut out, &right);
    }
    out.flush().unwrap();
}
