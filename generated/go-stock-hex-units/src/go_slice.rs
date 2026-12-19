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

const GO_CLASSES: &[usize] = &[0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352, 384, 416, 448, 480, 512, 576, 640, 704, 768, 896, 1024, 1152, 1280, 1408, 1536, 1792, 2048, 2304, 2688, 3072, 3200, 3456, 4096, 4864, 5376, 6144, 6528, 6784, 6912, 8192, 9472, 9728, 10240, 10880, 12288, 13568, 14336, 16384, 18432, 19072, 20480, 21760, 24576, 27264, 28672, 32768];

impl<T: Clone + Default> Slice<T> {
    pub fn append_slice(mut self,tail:Self,width:usize,scan:bool)->Self {
        if tail.len==0 { return self; }
        let new_len=self.len.checked_add(tail.len).expect("append length overflow");
        let src=tail.store.as_ref().unwrap();
        if new_len>self.cap {
            // Growth has a distinct destination even when tail views self.
            let cap=go_heap_cap(new_len,self.cap,width,scan);
            let mut dst=vec![T::default();cap];
            if self.len>0 {
                dst[..self.len].clone_from_slice(&self.store.as_ref().unwrap().borrow()[self.off..self.off+self.len]);
            }
            dst[self.len..new_len].clone_from_slice(&src.borrow()[tail.off..tail.off+tail.len]);
            return Self {store:Some(Rc::new(RefCell::new(dst))),off:0,len:new_len,cap};
        }
        let dst=self.store.as_ref().unwrap();
        if Rc::ptr_eq(dst,src) {
            let added=src.borrow()[tail.off..tail.off+tail.len].to_vec();
            dst.borrow_mut()[self.off+self.len..self.off+new_len].clone_from_slice(&added);
        } else {
            let view=src.borrow();
            dst.borrow_mut()[self.off+self.len..self.off+new_len].clone_from_slice(&view[tail.off..tail.off+tail.len]);
        }
        self.len=new_len;
        self
    }
    pub fn append_values(mut self,values:Vec<T>,width:usize,scan:bool)->Self {
        if values.is_empty() { return self; }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        if new_len <= self.cap {
            self.store.as_ref().unwrap().borrow_mut()[self.off+self.len..self.off+new_len].clone_from_slice(&values);
            self.len = new_len;
            return self;
        }
        let cap = go_heap_cap(new_len,self.cap,width,scan);
        let mut dst=vec![T::default();cap];
        if self.len > 0 {
            dst[..self.len].clone_from_slice(&self.store.as_ref().unwrap().borrow()[self.off..self.off+self.len]);
        }
        dst[self.len..new_len].clone_from_slice(&values);
        Self {store:Some(Rc::new(RefCell::new(dst))),off:0,len:new_len,cap}
    }
}

fn go_heap_cap(len:usize, old:usize, width:usize, scan:bool)->usize {
    let doubled=old.saturating_mul(2);
    let mut cap=old;
    if len>doubled {
        cap=len;
    } else if old<256 {
        cap=doubled;
    } else {
        while cap<len {
            cap=cap.checked_add(cap.saturating_add(768)/4).expect("append cap overflow");
        }
    }
    let requested=cap.checked_mul(width).expect("append allocation overflow");
    let rounded=if requested<=32760 {
        let header=if scan && requested>512 {8} else {0};
        let total=requested+header;
        GO_CLASSES[GO_CLASSES.partition_point(|&x| x<total)] - header
    } else {
        requested.checked_add(8191).expect("append allocation overflow") & !8191
    };
    rounded/width
}

impl<T: Clone + Default> Slice<T> {
    pub fn grow(self, n:i64, width:usize, scan:bool) -> Self {
        let extra = usize::try_from(n).expect("cannot be negative");
        if extra <= self.cap - self.len { return self; }

        // Go/amd64's runtime rejects unrepresentable requests before the
        // allocator. This is not a promise about real machine OOM.
        const GO_MAX_ALLOC: u64 = 1 << 48;
        let max = GO_MAX_ALLOC / width as u64;
        let desired = self.len.checked_add(extra)
            .filter(|&v| v as u64 <= max).expect("growslice: len out of range");
        let cap = go_heap_cap(desired, self.cap, width, scan);
        assert!(cap as u64 <= max, "growslice: len out of range");
        let mut dst = Vec::new();
        dst.try_reserve_exact(cap).expect("growslice: allocation failed");
        // Grow appends to s[:cap(s)] and then restores the old length;
        // values beyond len are copied too, not overwritten with zeros.
        if self.cap != 0 {
            dst.extend_from_slice(&self.store.as_ref().unwrap().borrow()[self.off..self.off+self.cap]);
        }
        dst.resize(cap, T::default());
        Self { store:Some(Rc::new(RefCell::new(dst))), off:0, len:self.len, cap }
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

impl Slice<u8> {
    pub(crate) fn rounded_empty_bytes(n: usize) -> Self {
        Self::make(0, Some(go_heap_cap(n, 0, 1, false)))
    }
}

// The Go Buffer grows via append(nil, make([]byte, n)...). This is the
// heap-rounded capacity, not Vec's own growth policy.
impl Slice<u8> {
    pub(crate) fn buffer_heap_storage(n: usize) -> Self {
        Self::make(n, Some(go_heap_cap(n, 0, 1, false)))
    }
}
