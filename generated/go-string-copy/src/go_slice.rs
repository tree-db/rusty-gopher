use std::cell::RefCell;
use std::rc::Rc;

#[derive(Clone, Debug)]
pub struct Slice<T> {
    store: Option<Rc<RefCell<Vec<T>>>>,
    off: usize,
    len: usize,
    cap: usize,
}

impl<T> Default for Slice<T> {
    fn default() -> Self {
        Self { store: None, off: 0, len: 0, cap: 0 }
    }
}

impl<T: Clone + Default> Slice<T> {
    pub fn literal(data: Vec<T>) -> Self {
        let n = data.len();
        Self {store: Some(Rc::new(RefCell::new(data))),off:0,len:n,cap:n}
    }
    pub fn make(len: usize, cap: Option<usize>) -> Self {
        let cap = cap.unwrap_or(len);
        assert!(len <= cap, "slice length exceeds capacity");
        Self {store:Some(Rc::new(RefCell::new(vec![T::default();cap]))), off:0,len,cap}
    }
    pub fn to_vec(&self) -> Vec<T> {
        match &self.store { Some(s) => s.borrow()[self.off..self.off+self.len].to_vec(), None => Vec::new() }
    }
    #[allow(dead_code)]
    pub(crate) fn with_values<R>(&self,f:impl FnOnce(&[T])->R)->R {
        match &self.store {
            Some(s) => f(&s.borrow()[self.off..self.off+self.len]),
            None => f(&[]),
        }
    }
    pub fn is_nil(&self)->bool { self.store.is_none() }
    pub fn len(&self)->i64 { self.len as i64 }
    pub fn cap(&self)->i64 { self.cap as i64 }
    pub fn get(&self,i:usize)->T {
        assert!(i<self.len, "slice index out of range");
        self.store.as_ref().unwrap().borrow()[self.off+i].clone()
    }
    pub fn set(&self,i:usize,value:T) {
        assert!(i<self.len, "slice index out of range");
        self.store.as_ref().unwrap().borrow_mut()[self.off+i]=value;
    }
    pub fn view(&self,lo:Option<usize>,hi:Option<usize>,max:Option<usize>)->Self {
        let lo=lo.unwrap_or(0);
        let hi=hi.unwrap_or(self.len);
        let max=max.unwrap_or(self.cap);
        assert!(lo <= hi && hi <= max && max <= self.cap, "slice bounds out of range");
        Self {store:self.store.clone(),off:self.off+lo,len:hi-lo,cap:max-lo}
    }
    pub fn copy_from(&self,other:Self)->i64 {
        let n=self.len.min(other.len);
        if n==0 { return 0; }
        let dst=self.store.as_ref().unwrap();
        let src=other.store.as_ref().unwrap();
        if Rc::ptr_eq(dst,src) {
            // An overlapping Go copy has memmove semantics. Preserve the
            // snapshot and release its read borrow before mutating the store.
            let vals=src.borrow()[other.off..other.off+n].to_vec();
            dst.borrow_mut()[self.off..self.off+n].clone_from_slice(&vals);
        } else {
            let vals=src.borrow();
            dst.borrow_mut()[self.off..self.off+n].clone_from_slice(&vals[other.off..other.off+n]);
        }
        n as i64
    }
}

impl Slice<u8> {
    pub fn copy_string_bytes(&self, source: &[u8]) -> i64 {
        let count = self.len.min(source.len());
        if count == 0 { return 0; }
        let mut dst = self.store.as_ref().unwrap().borrow_mut();
        dst[self.off..self.off+count].copy_from_slice(&source[..count]);
        count as i64
    }
}

// A struct's addressable fixed array field has one backing allocation.
// Slicing only clones its header. Go value copies use Clone or value().
#[derive(Debug)]
pub struct ArrayField<T,const N:usize>(Slice<T>);
impl<T:Clone+Default,const N:usize> Default for ArrayField<T,N> {
 fn default()->Self {Self(Slice::make(N,None))}
}
impl<T:Clone+Default,const N:usize> Clone for ArrayField<T,N> {
 fn clone(&self)->Self {Self(Slice::literal(self.0.to_vec()))}
}
impl<T:Clone+Default+PartialEq,const N:usize> PartialEq for ArrayField<T,N> {
 fn eq(&self, other:&Self)->bool {
  *self.0.store.as_ref().unwrap().borrow()==*other.0.store.as_ref().unwrap().borrow()
 }
}
impl<T:Clone+Default+Eq,const N:usize> Eq for ArrayField<T,N> {}
impl<T:Clone+Default,const N:usize> ArrayField<T,N> {
 pub fn from_array(array:[T;N])->Self {Self(Slice::literal(Vec::from(array)))}
 pub fn shared_view(&self)->Slice<T> {self.0.clone()}
 pub fn value(&self)->[T;N] {
  let store=self.0.store.as_ref().unwrap().borrow();
  std::array::from_fn(|i|store[i].clone())
 }
 pub fn replace(&self,array:[T;N]) {
  let mut store=self.0.store.as_ref().unwrap().borrow_mut();
  for (slot,val) in store.iter_mut().zip(array) {*slot=val;}
 }
}
