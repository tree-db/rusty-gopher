use go2rust_output::{GROUP::{g_Read, g_Integers},go_slice::Slice};
fn main(){
    for le in [true,false] {
        for bits in [0u64,1<<63,1,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000042,0xfff0123456789abc] {
            let mut src=vec![0xf0,0,0,0,0,0,0,0,0,0xcc,0x3b,0x98,0xf7];
            src[1..9].copy_from_slice(&if le {bits.to_le_bytes()} else {bits.to_be_bytes()});
            let raw=Slice::literal(src);
            for n in 0..=11 {
                let (v,e1,s,e2,next,e3)=g_Read(raw.clone(),n,le,f64::from_bits(0x7ff80000feedbadc));
                let hex=raw.to_vec().iter().map(|b|format!("{b:02x}")).collect::<String>();
                println!("{le} {bits:x} {n} {:016x} {e1} {s:04x} {e2} {next:02x} {e3} {hex}",v.to_bits());
            }
        }
        let src=Slice::literal((0..30).map(|i|(0xa5+i*11) as u8).collect());
        for n in 0..=30 {
            let (a,b,c,d,e,f,g,h)=g_Integers(src.view(None,Some(n),None),le);
            println!("ints {le} {n} {a} {b} {c} {d} {e} {f} {g} {h}");
        }
    }
}
