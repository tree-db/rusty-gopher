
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

impl Ptr<i64> {
    pub(crate) fn append_stdout_address(&self, out: &mut Vec<u8>) {
        if let Some(slot) = self.0.as_ref() {
            use std::io::Write as _;
            let _ = write!(out, "{:p}", slot.as_ptr());
        } else {
            out.extend_from_slice(b"<nil>");
        }
    }
}
