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

fn append_plain_slice<T: Clone + Default>(out: &mut Vec<u8>, value: &Slice<T>, mut append: impl FnMut(&mut Vec<u8>, &T)) {
    out.push(b'[');
    value.with_values(|items| {
        for (i, item) in items.iter().enumerate() {
            if i != 0 { out.push(b' '); }
            append(out, item);
        }
    });
    out.push(b']');
}
pub(crate) fn append_print_scalar(out: &mut Vec<u8>, value: impl std::fmt::Display) {
    use std::io::Write as _;
    write!(out, "{}", value).unwrap();
}
pub(crate) fn append_print_ints(out: &mut Vec<u8>, value: &Slice<i64>) {
    append_plain_slice(out, value, |out, item| append_print_scalar(out, item));
}
pub(crate) fn append_print_strings(out: &mut Vec<u8>, value: &Slice<crate::go_string::Str>) {
    append_plain_slice(out, value, |out, item| out.extend_from_slice(item.bytes()));
}
pub(crate) fn write_plain_slice_stdout(bytes: &[u8]) {
    use std::io::Write as _;
    let _ = std::io::stdout().lock().write_all(bytes);
}

// No user callbacks run under these read borrows. The outer storage
// holds slice headers and cannot alias a backing allocation of i64;
// repeated or overlapping inner windows remain shared and live.
pub(crate) fn append_print_ragged_ints(out: &mut Vec<u8>, value: &Slice<Slice<i64>>) {
    append_plain_slice(out, value, append_print_ints);
}

impl Slice<crate::go_string::Str> {
    pub(crate) fn append_private_strings(mut self, tail: Vec<crate::go_string::Str>) -> Self {
        if tail.is_empty() { return self; }
        debug_assert_eq!(self.off, 0);
        let new_len = self.len.checked_add(tail.len()).expect("append length overflow");
        if let Some(store) = &self.store {
            let mut items = store.borrow_mut();
            // Before this append there is no Go-visible backing alias;
            // after it no admitted expression can observe spare capacity.
            items.truncate(self.len);
            items.extend(tail);
            self.len = new_len;
            self.cap = new_len;
        } else {
            return Self::literal(tail);
        }
        self
    }
}
