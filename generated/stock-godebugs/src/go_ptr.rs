
use std::cell::RefCell;
use std::rc::Rc;
type TableRow<T> = (Rc<RefCell<Vec<T>>>, usize);
#[derive(Debug)] pub struct Ptr<T>(Option<Rc<RefCell<T>>>, Option<TableRow<T>>);
impl<T> Clone for Ptr<T>{fn clone(&self)->Self{Self(self.0.clone(),self.1.clone())}}
impl<T> Default for Ptr<T>{fn default()->Self{Self(None,None)}}
impl<T> Ptr<T>{
 pub fn new(value:T)->Self{Self(Some(Rc::new(RefCell::new(value))),None)}
 pub(crate) fn from_table_row(store: Rc<RefCell<Vec<T>>>, index:usize)->Self{
     Self(None,Some((store,index)))
 }
 pub fn is_nil(&self)->bool{self.0.is_none() && self.1.is_none()}
 pub fn with<R>(&self,f:impl FnOnce(&T)->R)->R{
     if let Some((store,index))=&self.1 { return f(&store.borrow()[*index]); }
     f(&self.0.as_ref().expect("nil Go pointer").borrow())
 }
 pub fn with_mut<R>(&self,f:impl FnOnce(&mut T)->R)->R{
     if let Some((store,index))=&self.1 { return f(&mut store.borrow_mut()[*index]); }
     f(&mut self.0.as_ref().expect("nil Go pointer").borrow_mut())
 }
}
