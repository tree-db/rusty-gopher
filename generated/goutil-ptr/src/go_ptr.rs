
use std::cell::RefCell;
use std::rc::Rc;
#[derive(Debug)] pub struct Ptr<T>(Option<Rc<RefCell<T>>>);
impl<T> Clone for Ptr<T>{fn clone(&self)->Self{Self(self.0.clone())}}
impl<T> Default for Ptr<T>{fn default()->Self{Self(None)}}
impl<T> Ptr<T>{
 pub fn new(value:T)->Self{Self(Some(Rc::new(RefCell::new(value))))}
 pub fn is_nil(&self)->bool{self.0.is_none()}
 pub fn with<R>(&self,f:impl FnOnce(&T)->R)->R{f(&self.0.as_ref().expect("nil Go pointer").borrow())}
 pub fn with_mut<R>(&self,f:impl FnOnce(&mut T)->R)->R{f(&mut self.0.as_ref().expect("nil Go pointer").borrow_mut())}
}

mod scalar_address_sealed {
    pub trait Sealed {}
    impl Sealed for bool {}
    impl Sealed for i8 {}
    impl Sealed for i16 {}
    impl Sealed for i32 {}
    impl Sealed for i64 {}
    impl Sealed for u8 {}
    impl Sealed for u16 {}
    impl Sealed for u32 {}
    impl Sealed for u64 {}
    impl Sealed for f64 {}
    impl Sealed for crate::go_string::Str {}
}
pub trait ScalarAddressValue: scalar_address_sealed::Sealed {}
impl<T: scalar_address_sealed::Sealed> ScalarAddressValue for T {}

impl<T> Ptr<T> {
    #[cfg(test)]
    pub(crate) fn scalar_diagnostic_address(&self) -> Option<usize> {
        self.0.as_ref().map(|storage| storage.as_ptr() as usize)
    }
}
