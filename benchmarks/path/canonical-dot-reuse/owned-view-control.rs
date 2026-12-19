use go2rust_output::{go_string::Str, p_a0af9f865bf637e6::g_Clean};
fn main() {
    let dot=Str::new(b".");
    let root=Str::new(b"\xff.\0");
    let view=root.view(Some(1),Some(2));
    let one=g_Clean(dot.clone());
    let clipped=g_Clean(view.clone());
    assert_eq!(one.bytes(),b"."); assert_eq!(clipped.bytes(),b".");
    assert_eq!(format!("{:?}", clipped),format!("{:?}", Str::new(b".")));
    assert_eq!(root.bytes(),b"\xff.\0"); assert_eq!(view.bytes(),b".");
    assert_eq!((one+&Str::new(b"tail")).bytes(),b".tail");
    assert_eq!(dot.bytes(),b".");
    for dirty in [b"".as_slice(),b"./",b"a/..",b"././",b"a\0/../."] {
        assert_eq!(g_Clean(Str::new(dirty)).bytes(),b".");
    }
    assert_eq!(g_Clean(Str::new(b"\xff/./a")).bytes(),b"\xff/a");
    println!("owned/offset dot, dirty and raw fallback, and alias visibility pass");
}
