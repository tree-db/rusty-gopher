
// Only admitted Go layouts, never the size of the Rust representation.
mod layout {
    pub trait Seal {}
    impl Seal for i64 {}
    impl Seal for crate::go_string::Str {}
}
pub trait CollectElement: Clone + Default + layout::Seal {
    const WIDTH: usize;
    const SCAN: bool;
}
impl CollectElement for i64 {
    const WIDTH: usize = 8;
    const SCAN: bool = false;
}
impl CollectElement for crate::go_string::Str {
    const WIDTH: usize = 16;
    const SCAN: bool = true;
}
pub fn collect<S: PushSeq>(seq: &S) -> Slice<S::Item>
where S::Item: CollectElement {
    let mut out = Some(Slice::default());
    seq.drive(&mut |item| {
        let previous = out.take().unwrap();
        out = Some(previous.append_borrowed_values(
            std::slice::from_ref(&item), <S::Item as CollectElement>::WIDTH, <S::Item as CollectElement>::SCAN));
        true
    });
    out.unwrap()
}
