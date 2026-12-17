use go2rust_output::go_io::{self, ByteReader, BytesBuffer, BytesReader, GError};
use go2rust_output::go_slice::Slice;
use go2rust_output::go_std;
use go2rust_output::p_487ce9926e325353 as v;
use std::alloc::{GlobalAlloc,Layout,System};
use std::io::Read;
use std::panic::{catch_unwind,AssertUnwindSafe};
use std::rc::Rc;
use std::sync::atomic::{AtomicUsize,Ordering};
struct Count;
static ALLOCS:AtomicUsize=AtomicUsize::new(0);
unsafe impl GlobalAlloc for Count {
    unsafe fn alloc(&self,l:Layout)->*mut u8 {
        ALLOCS.fetch_add(1,Ordering::Relaxed);
        unsafe {System.alloc(l)}
    }
    unsafe fn realloc(&self,p:*mut u8,l:Layout,n:usize)->*mut u8 {
        ALLOCS.fetch_add(1,Ordering::Relaxed);
        unsafe {System.realloc(p,l,n)}
    }
    unsafe fn dealloc(&self,p:*mut u8,l:Layout){unsafe {System.dealloc(p,l)}}
}
#[global_allocator]
static A:Count=Count;
fn hex(v:&[u8])->String { v.iter().map(|b|format!("{b:02x}")).collect() }
fn code(e:GError)->String {
    let Some(e)=e else{return "-".into();};
    for (target,name) in [
        (go_io::eof(),"eof"),(go_io::unexpected_eof(),"partial"),
        (v::g_ErrOverflow.with(Clone::clone),"overflow"),
        (v::g_ErrUnderflow.with(Clone::clone),"underflow"),
        (v::g_ErrNotMinimal.with(Clone::clone),"nonminimal")
    ] {
        if Rc::ptr_eq(&e,&target.unwrap()) {return name.into();}
    }
    format!("error:{}",hex(e.bytes()))
}
fn tail(r:ByteReader)->usize {
    let mut n=0;
    while r.read_byte().1.is_none() { n+=1; }
    n
}

fn main(){
    std::panic::set_hook(Box::new(|_| {}));
    let mut raw=Vec::new();
    std::io::stdin().read_to_end(&mut raw).unwrap();
    let mut it=&raw[..];
    let mut i=0;
    while !it.is_empty() {
        let num=u64::from_le_bytes(it[..8].try_into().unwrap());
        let next=9+it[8] as usize;
        let b=Slice::literal(it[9..next].to_vec());
        it=&it[next..];
        let (n,m,e)=v::g_FromUvarint(b.clone());
        let br=go_io::new_bytes_buffer(b.clone()).as_byte_reader();
        let (brn,bre)=v::g_ReadUvarint(br.clone());
        let rr=go_io::new_bytes_reader(b.clone()).as_byte_reader();
        let (rrn,rre)=v::g_ReadUvarint(rr.clone());
        let (standard,sn)=go_std::uvarint(b.clone());
        let sr=go_io::new_bytes_reader(b).as_byte_reader();
        let (read,re)=go_io::read_uvarint(sr.clone());
        let placed=Slice::make(10,None);
        let p=v::g_PutUvarint(placed.clone(),num);
        println!("ROW {i} {} {} {} {n} {m} {} {brn} {} {} {rrn} {} {} {standard} {sn} {read} {} {}",
            v::g_UvarintSize(num),hex(&v::g_ToUvarint(num).to_vec()),hex(&placed.to_vec()[..p as usize]),
            code(e),code(bre),tail(br),code(rre),tail(rr),code(re),tail(sr));
        i+=1;
    }
    let data=Slice::literal(vec![0x81,0x01,0x02,0x07]);
    let b=go_io::new_bytes_buffer(data.clone());
    let (x,y)=(b.as_byte_reader(),b.as_byte_reader());
    data.set(1,3);
    let data=data.view(None,Some(1),None);
    let (n,e)=v::g_ReadUvarint(x.clone());
    let (next,ne)=y.read_byte();
    let (last,le)=b.read_byte();
    let (_,eof)=x.read_byte();
    println!("ROW alias {n} {} {next} {} {last} {} {} {}",code(e),code(ne),code(le),code(eof),data.len());
    println!("ROW nil {} {} {}",ByteReader::default().is_nil(),
        BytesBuffer::default().as_byte_reader().is_nil(),BytesReader::default().as_byte_reader().is_nil());
    let b=Slice::literal(vec![0xff,0xff,0xff,0xff,0xff,0xff,0xff,0xff,0xff,3]);
    let first=go_io::read_uvarint(go_io::new_bytes_reader(b.clone()).as_byte_reader()).1.unwrap();
    let second=go_io::read_uvarint(go_io::new_bytes_reader(b).as_byte_reader()).1.unwrap();
    let same_text=Rc::new(first.as_ref().clone());
    println!("ROW identity {} {}",Rc::ptr_eq(&first,&second),Rc::ptr_eq(&first,&same_text));
    let prefix=Slice::make(2,None);
    let panicked=catch_unwind(AssertUnwindSafe(||go_std::put_uvarint(prefix.clone(),1<<28))).is_err();
    println!("ROW short {} {panicked}",hex(&prefix.to_vec()));

    let body=Slice::literal(vec![1;65]);
    let fast=go_io::new_bytes_buffer(body).as_byte_reader();
    let (mut sum,e)=v::g_ReadUvarint(fast.clone());assert!(e.is_none());
    let before=ALLOCS.load(Ordering::Relaxed);
    for _ in 0..64 {
        let (n,e)=v::g_ReadUvarint(fast.clone());
        assert!(e.is_none());
        sum+=n;
    }
    let count=ALLOCS.load(Ordering::Relaxed)-before;
    println!("ALLOC Rust {count} total in 64 reads; sum {sum}");
}
