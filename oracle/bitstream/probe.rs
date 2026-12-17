use go2rust_output::{
    go_io::{self, BytesBuffer, GError, Reader, Writer},
    go_slice::Slice,
    PACKAGE::*,
};
use std::{cell::Cell, rc::Rc};
fn code(e: GError) -> String {
    let Some(e) = e else { return "-".into() };
    if Rc::ptr_eq(&e, &go_io::eof().unwrap()) {
        return "eof".into();
    }
    if Rc::ptr_eq(&e, &go_io::unexpected_eof().unwrap()) {
        return "short".into();
    }
    format!("other:{}", hex(e.bytes()))
}
fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|v| format!("{v:02x}")).collect()
}
fn shape(buf: &BytesBuffer) -> String {
    let v = buf.bytes();
    format!(
        "{}/{}/{}:{}",
        v.len(),
        v.cap(),
        v.is_nil(),
        hex(&v.to_vec())
    )
}
fn payload(n: usize, seed: usize) -> Slice<u8> {
    Slice::literal((0..n).map(|k| (k * 157 + seed * 23) as u8).collect())
}
fn last_byte() -> Reader {
    let used = Cell::new(false);
    Reader::from_fn(move |p| {
        if used.replace(true) {
            return (0, go_io::eof());
        }
        p.set(0, 0xb7);
        (1, go_io::eof())
    })
}
fn main() {
    let widths = [0, 1, 7, 8, 9, 13, 20, 31, 63, 64, 65, 87];
    for i in 0usize..256 {
        let buf = go_io::new_bytes_buffer(Slice::default());
        let w = g_NewWriter(buf.as_writer());
        if i % 7 == 0 {
            g_BitWriter::g_Resume(w.clone(), (i * 71) as u8, (1 + i % 5) as u8);
        }
        assert!(g_BitWriter::g_WriteBit(w.clone(), i & 1 == 0).is_none());
        assert!(g_BitWriter::g_WriteBits(
            w.clone(),
            (i as u64 + 1).wrapping_mul(0x9e3779b97f4a7c15),
            widths[i % widths.len()]
        )
        .is_none());
        assert!(g_BitWriter::g_WriteByte(w.clone(), (i * 47) as u8).is_none());
        assert!(g_BitWriter::g_WriteBit(w.clone(), i & 2 == 0).is_none());
        let (pending, rem) = g_BitWriter::g_Pending(w.clone());
        assert!(g_BitWriter::g_Flush(w.clone(), i & 4 == 0).is_none());
        let (p2, r2) = g_BitWriter::g_Pending(w);
        println!("W {i} {pending} {rem} {p2} {r2} {}", shape(&buf));
        let r = g_NewReader(go_io::new_bytes_reader(buf.bytes()).as_reader());
        let (x, e1) = g_BitReader::g_ReadBit(r.clone());
        let (y, e2) = g_BitReader::g_ReadBits(r.clone(), widths[(i + 3) % widths.len()]);
        let (z, e3) = g_BitReader::g_ReadByte(r.clone());
        let (u, e4) = g_BitReader::g_ReadBits(r.clone(), 64);
        let (v, e5) = g_BitReader::g_ReadBit(r);
        println!(
            "R {i} {x} {} {y} {} {z} {} {u} {} {v} {}",
            code(e1),
            code(e2),
            code(e3),
            code(e4),
            code(e5)
        );
    }
    for i in 0usize..192 {
        let x = go_io::new_bytes_buffer(Slice::default());
        let (first, take, second) = match i % 4 {
            1 => (64, 52, 17 + i % 4),
            2 => (65 + i, 65 + i, 2 * (65 + i) + 17),
            3 => (65 + i * 4, 8 + i, 128 + i * 7),
            _ => (i % 65, i % 13, 1 + i % 31),
        };
        let (n0, w0) = x.write(payload(first, i));
        let before = shape(&x);
        let v = x.bytes();
        if v.len() > 0 {
            v.set(0, v.get(0) ^ 0xff);
            v.set(v.len() as usize - 1, i as u8);
        }
        let dst = Slice::make(take, None);
        let (n1, e1) = x.read(dst.clone());
        let after_read = shape(&x);
        let (n2, w2) = x.write(payload(second, i + 1));
        let next = shape(&x);
        println!(
            "B {i} {n0} {} {before} {n1} {} {} {after_read} {n2} {} {next}",
            code(w0),
            code(e1),
            hex(&dst.to_vec()),
            code(w2)
        );
    }
    let absent = BytesBuffer::default();
    println!(
        "ZERO {} {} {:?}",
        shape(&BytesBuffer::new()),
        shape(&BytesBuffer::new()),
        std::str::from_utf8(absent.string().bytes()).unwrap()
    );
    let seed = Slice::literal(vec![8, 9, 10, 11]);
    let view = go_io::new_bytes_buffer(seed.view(Some(1), Some(3), None));
    view.bytes().set(0, 17);
    seed.set(2, 33);
    println!("SEED {} {}", hex(&seed.to_vec()), shape(&view));
    let r = g_NewReader(last_byte());
    let (x, e1) = g_BitReader::g_ReadByte(r.clone());
    let (y, e2) = g_BitReader::g_ReadByte(r.clone());
    g_BitReader::g_Reset(r.clone(), last_byte());
    let (z, e3) = g_BitReader::g_ReadBits(r, 9);
    println!("EOFPAIR {x} {} {y} {} {z} {}", code(e1), code(e2), code(e3));
    let used = Rc::new(Cell::new(0usize));
    let meter = used.clone();
    let w = g_NewWriter(Writer::from_fn(move |_| {
        meter.set(meter.get() + 1);
        (0, go_io::unexpected_eof())
    }));
    let e = g_BitWriter::g_WriteBits(w.clone(), 0xaa, 8);
    let (a, c) = g_BitWriter::g_Pending(w.clone());
    let good = go_io::new_bytes_buffer(Slice::default());
    g_BitWriter::g_Reset(w.clone(), good.as_writer());
    let e2 = g_BitWriter::g_WriteBits(w, 0x67, 8);
    println!(
        "REBIND {} {a} {c} {} {} {}",
        code(e),
        used.get(),
        code(e2),
        shape(&good)
    );
}
