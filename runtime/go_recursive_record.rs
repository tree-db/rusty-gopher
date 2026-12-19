// Same-type recursive record edges must not own their own roots: Rc<Field>
// would leak self-rings and doubly linked cycles. Share a thread-local,
// per-concrete-type arena while externally held handles exist.
use std::any::{Any, TypeId};
use std::cell::RefCell;
use std::collections::HashMap;
use std::fmt;
use std::rc::{Rc, Weak};

type RootTable = HashMap<TypeId, Weak<dyn Any>>;
thread_local! {
    static ROOTS: RefCell<RootTable> = RefCell::new(HashMap::new());
}

struct Arena<T> { records: RefCell<Vec<Rc<RefCell<T>>>> }

fn arena<T: 'static>() -> Rc<Arena<T>> {
    ROOTS.with(|table| {
        let mut table = table.borrow_mut();
        let id = TypeId::of::<T>();
        if let Some(found) = table.get(&id).and_then(Weak::upgrade) {
            return found.downcast::<Arena<T>>().expect("typed Go arena");
        }
        let next = Rc::new(Arena::<T>{records:RefCell::new(Vec::new())});
        let erased: Rc<dyn Any> = next.clone();
        table.insert(id, Rc::downgrade(&erased));
        next
    })
}

pub struct Edge<T> { link: Option<(Weak<Arena<T>>,usize)> }
impl<T> Clone for Edge<T> { fn clone(&self) -> Self { Self{link:self.link.clone()} } }
impl<T> Default for Edge<T> { fn default() -> Self { Self{link:None} } }
impl<T> fmt::Debug for Edge<T> {
    fn fmt(&self,f:&mut fmt::Formatter<'_>)->fmt::Result{
        f.debug_tuple("Edge").field(&self.link.as_ref().map(|(_,i)|i)).finish()
    }
}
impl<T> PartialEq for Edge<T> {
    fn eq(&self, other:&Self) -> bool {
        match (&self.link,&other.link) {
            (None,None)=>true,
            (Some((a,i)),Some((b,j)))=>Weak::ptr_eq(a,b)&&i==j,
            _=>false,
        }
    }
}

pub struct RecursivePtr<T> { link: Option<(Rc<Arena<T>>,usize)> }
impl<T> Default for RecursivePtr<T> { fn default()->Self{Self{link:None}} }
impl<T> Clone for RecursivePtr<T> { fn clone(&self)->Self{Self{link:self.link.clone()}} }
impl<T> fmt::Debug for RecursivePtr<T> {
    fn fmt(&self,f:&mut fmt::Formatter<'_>)->fmt::Result{
        f.debug_tuple("RecursivePtr").field(&self.link.as_ref().map(|(_,i)|i)).finish()
    }
}
impl<T> PartialEq for RecursivePtr<T>{
    fn eq(&self,other:&Self)->bool{
        match (&self.link,&other.link) {
            (None,None)=>true,
            (Some((a,i)),Some((b,j)))=>Rc::ptr_eq(a,b)&&i==j,
            _=>false,
        }
    }
}
impl<T: 'static> RecursivePtr<T> {
    pub fn new_with(value: impl FnOnce()->T)->Self{
        // Pin the arena before evaluating recursive literal fields. If a
        // constructor-created child is a temporary, its edge cannot outlive
        // the parent's arena in the interval before this write.
        let a=arena::<T>();
        let value=value();
        let i={
            let mut nodes=a.records.borrow_mut();let i=nodes.len();
            nodes.push(Rc::new(RefCell::new(value)));i
        };
        Self{link:Some((a,i))}
    }
    pub fn is_nil(&self)->bool{self.link.is_none()}
    // For diagnostics only. Distinct live allocations have distinct
    // addresses; alias handles agree, and nil renders as a null pointer.
    // The source-language address is not a reproducible cross-process value.
    pub(crate) fn diagnostic_address(&self)->*const T{
        if self.is_nil(){std::ptr::null()}else{self.record().as_ptr().cast_const()}
    }
    fn record(&self)->Rc<RefCell<T>> {
        let (a,i)=self.link.as_ref().expect("nil Go recursive record pointer");
        a.records.borrow()[*i].clone()
    }
    pub fn with<U>(&self,f:impl FnOnce(&T)->U)->U{
        let record=self.record();let value=record.borrow();f(&value)
    }
    pub fn with_mut<U>(&self,f:impl FnOnce(&mut T)->U)->U{
        let record=self.record();let mut value=record.borrow_mut();f(&mut value)
    }
    pub(crate) fn to_edge(&self)->Edge<T>{
        Edge{link:self.link.as_ref().map(|(a,i)|(Rc::downgrade(a),*i))}
    }
    pub fn load_edge(&self,f:impl FnOnce(&T)->&Edge<T>)->Self{
        let (a,_)=self.link.as_ref().expect("nil Go recursive record pointer");
        let link=self.with(|value|f(value).link.clone()).map(|(edge,i)|{
            let owner=edge.upgrade().expect("expired Go recursive record edge");
            assert!(Rc::ptr_eq(a,&owner),"foreign Go recursive record edge");
            (owner,i)
        });
        Self{link}
    }
    pub fn update_edge(&self,f:impl FnOnce(&mut T)->&mut Edge<T>, target:Self) {
        // target Go value has already evaluated before the destination nil
        // check. Independent live allocations share this type arena.
        let (a,_)=self.link.as_ref().expect("nil Go recursive record pointer");
        if let Some((b,_))=&target.link { assert!(Rc::ptr_eq(a,b),"separate recursive pointer arenas"); }
        self.with_mut(|value| *f(value)=target.to_edge());
    }
}
