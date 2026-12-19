// Scoped stock-Go-compatible byte buffer. The translated I/O interfaces
// transfer a Go slice, not a Rust Read/Write result: n > 0 and err != nil
// can occur together, and each slice view retains shared backing storage.
use crate::go_io::{GError, ReadResult, Reader, WriteResult, Writer, short_write};
use crate::go_slice::Slice;
use crate::go_string::Str;
use std::cell::RefCell;
use std::rc::Rc;

thread_local! {
    static BUFFER_FULL: Rc<Str> = Rc::new(Str::new(b"bufio: buffer full"));
    static NO_PROGRESS: Rc<Str> = Rc::new(Str::new(b"multiple Read calls return no data or error"));
}
pub fn buffer_full() -> GError { BUFFER_FULL.with(|x| Some(x.clone())) }
fn no_progress() -> GError { NO_PROGRESS.with(|x| Some(x.clone())) }

fn view(s:&Slice<u8>,lo:usize,hi:usize)->Slice<u8>{
    s.view(Some(lo),Some(hi),None)
}
fn tail(s:&Slice<u8>,lo:usize)->Slice<u8>{
    s.view(Some(lo),None,None)
}
fn count(n:i64,capacity:usize,action:&'static str)->usize{
    let n=usize::try_from(n).unwrap_or_else(|_|panic!("bufio: negative {action} count"));
    assert!(n <= capacity,"bufio: oversized {action} count");
    n
}

struct ReadState { inner: Reader, buf: Slice<u8>, r:usize, w:usize, err:GError }
#[derive(Clone,Default)]
pub struct BufferedReader(Option<Rc<RefCell<ReadState>>>);
impl BufferedReader {
    pub fn new(r:Reader)->Self {Self::new_size(r,4096)}
    pub fn new_size(r:Reader,size:i64)->Self {
        if let Some(old)=r.identity::<Self>() {
            if old.size() >= size { return old.clone(); }
        }
        let size=size.max(16) as usize;
        Self(Some(Rc::new(RefCell::new(ReadState{inner:r,buf:Slice::make(size,None),r:0,w:0,err:None}))))
    }
    pub fn is_nil(&self)->bool{self.0.is_none()}
    pub fn same_handle(&self,other:&Self)->bool{
        match (&self.0,&other.0){
            (None,None)=>true,
            (Some(a),Some(b))=>Rc::ptr_eq(a,b),
            _=>false,
        }
    }
    pub fn buffered(&self)->i64{
        let q=self.0.as_ref().expect("nil *bufio.Reader").borrow();(q.w-q.r) as i64
    }
    pub fn size(&self)->i64{
        self.0.as_ref().expect("nil *bufio.Reader").borrow().buf.len()
    }
    pub fn read(&self,p:Slice<u8>)->ReadResult {
        let state=self.0.as_ref().expect("nil *bufio.Reader");
        let request=p.len() as usize;
        let plan={
            let mut q=state.borrow_mut();
            if request==0{return (0,if q.r<q.w {None} else {q.err.take()})}
            if q.r!=q.w {None} else {
                if q.err.is_some(){return (0,q.err.take())}
                let direct=request>=q.buf.len() as usize;
                let dst=if direct{p.clone()}else{q.r=0;q.w=0;q.buf.clone()};
                Some((q.inner.clone(),dst,direct))
            }
        };
        if let Some((inner,dst,direct))=plan{
            let len=dst.len() as usize;
            let (n,e)=inner.read(dst);
            let n=count(n,len,"read");
            if direct{return(n as i64,e)}
            let mut q=state.borrow_mut();
            q.w+=n;q.err=e;
            if n==0{return(0,q.err.take())}
        }
        let mut q=state.borrow_mut();
        let n=p.copy_from(view(&q.buf,q.r,q.w));q.r+=n as usize;(n,None)
    }
    pub fn read_byte(&self)->(u8,GError){
        let state=self.0.as_ref().expect("nil *bufio.Reader");
        loop {
            {
                let mut q=state.borrow_mut();
                if q.r!=q.w {let x=q.buf.get(q.r);q.r+=1;return (x,None)}
                if q.err.is_some(){return (0,q.err.take())}
            }
            self.fill();
        }
    }
    pub fn read_slice(&self,delim:u8)->(Slice<u8>,GError){
        let state=self.0.as_ref().expect("nil *bufio.Reader");
        let mut searched=0;
        loop{
            {
                let mut q=state.borrow_mut();
                let next=view(&q.buf,q.r+searched,q.w).with_values(|v|v.iter().position(|&b|b==delim));
                if let Some(n)=next {
                    let end=q.r+searched+n+1;
                    let part=view(&q.buf,q.r,end);q.r=end;return (part,None)
                }
                if q.err.is_some(){
                    let part=view(&q.buf,q.r,q.w);q.r=q.w;return (part,q.err.take())
                }
                if q.w-q.r==q.buf.len() as usize{
                    q.r=q.w;return(q.buf.clone(),buffer_full())
                }
                searched=q.w-q.r;
            }
            self.fill();
        }
    }
    fn fill(&self) {
        let state=self.0.as_ref().expect("nil *bufio.Reader");
        {
            let mut q=state.borrow_mut();
            if q.r>0{
                q.buf.copy_from(view(&q.buf,q.r,q.w));q.w-=q.r;q.r=0;
            }
            assert!(q.w<q.buf.len() as usize,"bufio: tried to fill full buffer");
        }
        for _ in 0..100{
            let (inner,dst)={let q=state.borrow();(q.inner.clone(),tail(&q.buf,q.w))};
            let len=dst.len() as usize;
            let (n,e)=inner.read(dst);
            let mut q=state.borrow_mut();
            q.w+=count(n,len,"read");
            if e.is_some(){q.err=e;return}
            if n!=0{return}
        }
        state.borrow_mut().err=no_progress();
    }
    pub fn as_reader(&self)->Reader{
        let owned=self.clone();Reader::from_fn(move|buf|owned.read(buf)).with_identity(self.clone())
    }
}
struct WriteState { inner:Writer, buf:Slice<u8>, n:usize, err:GError }
#[derive(Clone,Default)]
pub struct BufferedWriter(Option<Rc<RefCell<WriteState>>>);
impl BufferedWriter {
    pub fn new(w:Writer)->Self{Self::new_size(w,4096)}
    pub fn new_size(w:Writer,size:i64)->Self{
        if let Some(old)=w.identity::<Self>() {
            if old.size() >= size { return old.clone(); }
        }
        let size=if size<=0{4096}else{size as usize};
        Self(Some(Rc::new(RefCell::new(WriteState{inner:w,buf:Slice::make(size,None),n:0,err:None}))))
    }
    pub fn is_nil(&self)->bool{self.0.is_none()}
    pub fn same_handle(&self,other:&Self)->bool{
        match (&self.0,&other.0){
            (None,None)=>true,
            (Some(a),Some(b))=>Rc::ptr_eq(a,b),
            _=>false,
        }
    }
    pub fn buffered(&self)->i64{self.0.as_ref().expect("nil *bufio.Writer").borrow().n as i64}
    pub fn size(&self)->i64{self.0.as_ref().expect("nil *bufio.Writer").borrow().buf.len()}
    pub fn available(&self)->i64{self.size()-self.buffered()}
    pub fn flush(&self)->GError {
        let state=self.0.as_ref().expect("nil *bufio.Writer");
        let (inner,data)={
            let q=state.borrow();
            if q.err.is_some(){return q.err.clone()}
            if q.n==0{return None}
            (q.inner.clone(),view(&q.buf,0,q.n))
        };
        let len=data.len() as usize;
        let (n,mut err)=inner.write(data);
        let n=count(n,len,"write");
        let mut q=state.borrow_mut();
        if n<q.n&&err.is_none(){err=short_write()}
        if err.is_some(){
            if n>0&&n<q.n{q.buf.copy_from(view(&q.buf,n,q.n));}
            q.n-=n;q.err=err.clone();return err
        }
        q.n=0;None
    }
    pub fn write(&self,mut p:Slice<u8>)->WriteResult {
        let state=self.0.as_ref().expect("nil *bufio.Writer");
        let mut total=0usize;
        loop {
            let direct={
                let mut q=state.borrow_mut();
                if q.err.is_some(){return(total as i64,q.err.clone())}
                if p.len() as usize <= q.available() {
                    let n=tail(&q.buf,q.n).copy_from(p) as usize;q.n+=n;
                    return ((total+n) as i64,None)
                }
                if q.n==0 {Ok(q.inner.clone())} else {
                    let n=tail(&q.buf,q.n).copy_from(p.clone()) as usize;q.n+=n;Err(n)
                }
            };
            let took=match direct {
                Ok(inner)=>{let(n,e)=inner.write(p.clone());state.borrow_mut().err=e;count(n,p.len() as usize,"write")},
                Err(n)=>{self.flush();n},
            };
            total+=took;p=tail(&p,took);
        }
    }
    pub fn write_byte(&self,x:u8)->GError {
        let state=self.0.as_ref().expect("nil *bufio.Writer");
        let need_flush={
            let q=state.borrow();
            if q.err.is_some(){return q.err.clone()}
            q.available()==0
        };
        if need_flush{let e=self.flush();if e.is_some(){return e}}
        let mut q=state.borrow_mut();
        q.buf.set(q.n,x);q.n+=1;None
    }
    pub fn as_writer(&self)->Writer{
        let owned=self.clone();Writer::from_fn(move|buf|owned.write(buf)).with_identity(self.clone())
    }
}
impl WriteState {
    fn available(&self)->usize{ self.buf.len() as usize-self.n }
}

impl BufferedReader {
    pub fn as_byte_reader(&self) -> crate::go_io::ByteReader {
        crate::go_io::ByteReader::Buffered(self.clone())
    }
}
