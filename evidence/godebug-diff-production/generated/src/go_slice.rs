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

impl<T> Slice<T> {
    // The generated callback is one field assignment. No translated
    // computation or user callback runs under this mutable backing borrow.
    pub(crate) fn update_direct_field(&self, i: usize, update: impl FnOnce(&mut T)) {
        assert!(i < self.len, "slice index out of range");
        let mut elements = self.store.as_ref().unwrap().borrow_mut();
        update(&mut elements[self.off + i]);
    }
}

// The checked owner never exposes its outer header or spare capacity.
// Finish the source copy before taking even a short mutable backing borrow.
pub(crate) fn push_private_int_snapshot(dst: &mut Slice<Slice<i64>>, src: &Slice<i64>) {
    let copied = Slice::literal(src.to_vec());
    let mut rows = dst.store.as_ref().expect("proved fresh snapshot backing").borrow_mut();
    if dst.len == rows.len() {
        rows.push(copied);
    } else {
        rows[dst.len] = copied;
    }
    dst.len += 1;
    dst.cap = rows.len();
}

// Only used by statically known memory streams. Do not invoke a translated
// Go callback under this borrow of a slice's backing array.
impl Slice<u8> {
    pub(crate) fn with_bytes<R>(&self, f: impl FnOnce(&[u8]) -> R) -> R {
        if let Some(storage) = &self.store {
            f(&storage.borrow()[self.off..self.off + self.len])
        } else {
            f(&[])
        }
    }

    pub(crate) fn write_prefix(&self, src: &[u8]) -> i64 {
        let n = self.len.min(src.len());
        if n != 0 {
            self.store.as_ref().unwrap().borrow_mut()[self.off..self.off + n]
                .copy_from_slice(&src[..n]);
        }
        n as i64
    }
}
