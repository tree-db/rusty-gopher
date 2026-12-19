
mod sealed { pub trait Seal {} }
pub trait Comparable: Clone + sealed::Seal {
    fn go_zero() -> Self;
    fn go_eq(&self, other: &Self) -> bool;
}
pub trait Ordered: Comparable {
    fn go_lt(&self, other: &Self) -> bool;
    fn go_gt(&self, other: &Self) -> bool { other.go_lt(self) }
}
macro_rules! ordered {
    ($($t:ty),*) => { $(impl sealed::Seal for $t {}
    impl Comparable for $t {
        fn go_zero() -> Self { Self::default() }
        fn go_eq(&self, other: &Self) -> bool { self == other }
    }
    impl Ordered for $t { fn go_lt(&self, other: &Self) -> bool { self < other } })* }
}
ordered!(i8,i16,i32,i64,u8,u16,u32,u64,f32,f64);
impl sealed::Seal for bool {}
impl Comparable for bool {
    fn go_zero() -> Self { false }
    fn go_eq(&self, other: &Self) -> bool { self == other }
}
impl sealed::Seal for crate::go_string::Str {}
impl Comparable for crate::go_string::Str {
    fn go_zero() -> Self { Self::default() }
    fn go_eq(&self, other: &Self) -> bool { self.bytes() == other.bytes() }
}
impl Ordered for crate::go_string::Str {
    fn go_lt(&self, other: &Self) -> bool { self.bytes() < other.bytes() }
}
// A named Go scalar remains distinguishable without opening the operator
// implementation to arbitrary downstream code. Tag never participates.
pub struct Named<Tag, T>(T, std::marker::PhantomData<fn() -> Tag>);
impl<Tag, T> Named<Tag, T> {
    pub fn new(value: T) -> Self { Self(value, std::marker::PhantomData) }
    pub fn into_raw(self) -> T { self.0 }
}
impl<Tag, T: Comparable> Clone for Named<Tag, T> {
    fn clone(&self) -> Self { Self::new(self.0.clone()) }
}
impl<Tag, T: Comparable> sealed::Seal for Named<Tag, T> {}
impl<Tag, T: Comparable> Comparable for Named<Tag, T> {
    fn go_zero() -> Self { Self::new(T::go_zero()) }
    fn go_eq(&self, other: &Self) -> bool { self.0.go_eq(&other.0) }
}
impl<Tag, T: Ordered> Ordered for Named<Tag, T> {
    fn go_lt(&self, other: &Self) -> bool { self.0.go_lt(&other.0) }
}
