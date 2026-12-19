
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

pub(crate) struct ScopedRecordSlot<'a,T>(&'a RefCell<T>);
impl<T> Clone for ScopedRecordSlot<'_,T>{fn clone(&self)->Self{Self(self.0)}}
impl<'a,T> ScopedRecordSlot<'a,T>{
 pub(crate) fn new(place:&'a RefCell<T>)->Self{Self(place)}
 pub(crate) fn with<R>(&self,f:impl FnOnce(&T)->R)->R{f(&self.0.borrow())}
 pub(crate) fn with_mut<R>(&self,f:impl FnOnce(&mut T)->R)->R{f(&mut self.0.borrow_mut())}
}
