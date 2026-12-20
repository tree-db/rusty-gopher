use crate::go_slice::Slice;
use std::{marker::PhantomData, rc::Rc};

mod private { pub trait Seal {} }
pub trait PushSeq: private::Seal {
    type Item;
    fn drive(&self, emit: &mut impl FnMut(Self::Item) -> bool);
    fn is_nil(&self) -> bool { false }
}

#[derive(Clone)]
struct Values<T>(Slice<T>);
impl<T> private::Seal for Values<T> {}
impl<T: Clone + Default> PushSeq for Values<T> {
    type Item = T;
    fn drive(&self, emit: &mut impl FnMut(T) -> bool) {
        for i in 0..self.0.len() {
            let value = self.0.get(i as usize);
            if !emit(value) { return; }
        }
    }
}
pub fn values<T: Clone + Default>(input: Slice<T>) -> impl PushSeq<Item=T> + Clone {
    Values(input)
}

pub struct Nil<T>(PhantomData<fn() -> T>);
impl<T> Clone for Nil<T> { fn clone(&self) -> Self { Self::new() } }
impl<T> Nil<T> { pub fn new() -> Self { Self(PhantomData) } }
impl<T> private::Seal for Nil<T> {}
impl<T> PushSeq for Nil<T> {
    type Item = T;
    fn drive(&self, _: &mut impl FnMut(T) -> bool) { panic!("call of nil sequence"); }
    fn is_nil(&self) -> bool { true }
}

struct Map<S,F,U>(S, Option<Rc<F>>, PhantomData<fn() -> U>);
impl<S: Clone,F,U> Clone for Map<S,F,U> {
    fn clone(&self) -> Self { Self(self.0.clone(), self.1.clone(), PhantomData) }
}
impl<S,F,U> private::Seal for Map<S,F,U> {}
impl<S: PushSeq,F: Fn(S::Item) -> U,U> PushSeq for Map<S,F,U> {
    type Item = U;
    fn drive(&self, emit: &mut impl FnMut(U) -> bool) {
        self.0.drive(&mut |value| emit(self.1.as_ref().expect("call of nil mapper")(value)));
    }
}
pub(crate) fn map<S: PushSeq + Clone,F: Fn(S::Item) -> U,U>(
    input: S, mapper: Option<F>
) -> impl PushSeq<Item=U> + Clone {
    Map(input, mapper.map(Rc::new), PhantomData)
}

struct Filter<S,F>(S, Option<Rc<F>>);
impl<S: Clone,F> Clone for Filter<S,F> {
    fn clone(&self) -> Self { Self(self.0.clone(), self.1.clone()) }
}
impl<S,F> private::Seal for Filter<S,F> {}
impl<S: PushSeq,F: Fn(S::Item) -> bool> PushSeq for Filter<S,F>
where S::Item: Clone {
    type Item = S::Item;
    fn drive(&self, emit: &mut impl FnMut(Self::Item) -> bool) {
        self.0.drive(&mut |value| {
            if self.1.as_ref().expect("call of nil predicate")(value.clone()) { emit(value) } else { true }
        });
    }
}
pub(crate) fn filter<S: PushSeq + Clone,F: Fn(S::Item) -> bool>(
    input: S, predicate: Option<F>
) -> impl PushSeq<Item=S::Item> + Clone
where S::Item: Clone {
    Filter(input, predicate.map(Rc::new))
}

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

pub(crate) fn map_slice<T: Clone + Default,V: Clone + Default,F: Fn(T) -> V>(input: Slice<T>, mapper: Option<F>) -> Slice<V> {
    let len = input.len();
    // Go makes a non-nil output with capacity cap(input), even for nil
    // or empty input. Exactly len outputs will be written, so no growth
    // or observable intermediate header is required.
    let dst = Slice::make(len as usize, Some(input.cap() as usize));
    let mut i = 0;
    values(input).drive(&mut |value| {
        dst.set(i, mapper.as_ref().expect("call of nil mapper")(value));
        i += 1;
        true
    });
    dst
}

pub(crate) fn format_codepoint(v: i64) -> crate::go_string::Str {
    let code = u32::try_from(v as u64).ok().and_then(char::from_u32).unwrap_or('\u{fffd}');
    let mut bytes = [0;4];
    crate::go_string::Str::new(code.encode_utf8(&mut bytes).as_bytes())
}
