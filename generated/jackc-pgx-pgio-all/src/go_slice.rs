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

#[derive(Debug)]
pub struct SliceArrayBounds {
    pub len: usize,
    pub array_len: usize,
}

impl std::fmt::Display for SliceArrayBounds {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "runtime error: cannot convert slice with length {} to array or pointer to array with length {}", self.len, self.array_len)
    }
}
impl std::error::Error for SliceArrayBounds {}

impl Slice<u8> {
    pub(crate) fn store_fixed_byte_array<const N: usize>(&self, value: [u8; N]) {
        // The lowering passes only positive fixed widths up to 64. Check
        // the saved length, never capacity; no writes on failure.
        if self.len < N {
            std::panic::panic_any(SliceArrayBounds {len: self.len, array_len: N});
        }
        let mut bytes = self.store.as_ref().unwrap().borrow_mut();
        bytes[self.off..self.off+N].copy_from_slice(&value);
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
    pub fn append_values(self,values:Vec<T>,width:usize,scan:bool)->Self {
        self.append_borrowed_values(&values,width,scan)
    }
    #[inline(always)]
    pub(crate) fn append_borrowed_values(mut self,values:&[T],width:usize,scan:bool)->Self {
        if values.is_empty() { return self; }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        if new_len <= self.cap {
            self.store.as_ref().unwrap().borrow_mut()[self.off+self.len..self.off+new_len].clone_from_slice(&values);
            self.len = new_len;
            return self;
        }
        self.grow_borrowed_values(values,width,scan,new_len)
    }
    #[inline(never)]
    fn grow_borrowed_values(self,values:&[T],width:usize,scan:bool,new_len:usize)->Self {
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

impl Slice<u8> {
    #[inline(always)]
    pub(crate) fn append_terminal_bytes(mut self, values: &[u8]) -> Self {
        if values.is_empty() { return self; }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        if new_len <= self.cap {
            self.store.as_ref().unwrap().borrow_mut()[self.off+self.len..self.off+new_len].copy_from_slice(values);
            self.len = new_len;
            return self;
        }
        self.grow_terminal_bytes(values, new_len)
    }

    #[inline(never)]
    fn grow_terminal_bytes(mut self, values: &[u8], new_len: usize) -> Self {
        if self.off == 0 {
            if let Some(cell) = self.store.as_mut().and_then(Rc::get_mut) {
                let dst = cell.get_mut();
                if dst.len() == self.cap {
                    // The last header owns the full backing. Keep exactly
                    // Go's visible rounded capacity regardless of Vec's
                    // allocation details; do not retain old spare values.
                    let cap = go_heap_cap(new_len, self.cap, 1, false);
                    dst.truncate(self.len);
                    dst.reserve_exact(cap - self.len);
                    dst.resize(cap, 0);
                    dst[self.len..new_len].copy_from_slice(values);
                    self.len = new_len;
                    self.cap = cap;
                    return self;
                }
            }
        }
        self.grow_borrowed_values(values, 1, false, new_len)
    }
}
