// Authored bounded function-level File I/O adapter, not generated File code.
// Selected sealed read-only local fixture only. The generated split and decoder
// are injected at their stable typed function boundary. No crypto provider.
use std::fs::File;
use std::io;
use std::os::fd::AsRawFd;
use std::os::unix::fs::FileExt;
use std::path::Path;
use std::ffi::c_void;
use std::cell::RefCell;
use crate::summary_abi::{Ptr,Slice,Summary,InterfaceValue};

const MAX_FILE:usize=65536;
const HEADER:usize=20;
const FRAME:usize=12;
const CRC_PREFIX:u64=4;
const GROUPED:u32=0x40000000;
const GROUPED_HINT:u32=0x007fffff;
const FRAME_SUMMARY:u8=4;
const FRAME_ENCRYPTED:u8=2;
const PROT_READ:i32=1;
const MAP_PRIVATE:i32=2;

unsafe extern "C"{
    fn mmap(addr:*mut c_void,len:usize,prot:i32,flags:i32,fd:i32,offset:i64)->*mut c_void;
    fn munmap(addr:*mut c_void,len:usize)->i32;
}
struct ReadMap{ptr:*mut c_void,len:usize}
impl ReadMap{
    fn new(file:&File,len:usize)->io::Result<Self>{
        if len==0||len>MAX_FILE{return Err(io::Error::other("unqualified mapping extent"))}
        // Linux amd64 bounded read-only private mapping of this exact owned
        // immutable fixture file. No writes, remaps or independently reopened fd.
        let ptr=unsafe{mmap(std::ptr::null_mut(),len,PROT_READ,MAP_PRIVATE,file.as_raw_fd(),0)};
        if ptr as isize == -1{return Err(io::Error::last_os_error())}
        if ptr.is_null(){let _=unsafe{munmap(ptr,len)};return Err(io::Error::other("unqualified null mapping address"))}
        Ok(Self{ptr,len})
    }
    fn bytes(&self)->&[u8]{unsafe{std::slice::from_raw_parts(self.ptr.cast(),self.len)}}
}
impl Drop for ReadMap{fn drop(&mut self){assert_eq!(unsafe{munmap(self.ptr,self.len)},0)}}
pub struct OwnedReadFile{map:Option<ReadMap>,file:File,len:usize,requests:RefCell<Vec<(usize,usize)>>}
impl OwnedReadFile{
    pub fn open(path:&Path,mapped:bool)->io::Result<Self>{
        let file=File::open(path)?;let meta=file.metadata()?;
        if !meta.file_type().is_file()||meta.len()>MAX_FILE as u64{return Err(io::Error::other("unqualified readonly File fixture"))}
        let len=meta.len() as usize;let map=if mapped{Some(ReadMap::new(&file,len)?)}else{None};
        Ok(Self{map,file,len,requests:RefCell::new(Vec::new())})
    }
    pub fn positional_requests(&self)->Vec<(usize,usize)>{self.requests.borrow().clone()}
    fn map_range(&self,lo:usize,hi:usize)->Option<&[u8]>{
        if lo>hi||hi>self.len{return None}
        self.map.as_ref()?.bytes().get(lo..hi)
    }
    fn read_at(&self,at:usize,count:usize)->Result<Vec<u8>,HandFault>{
        if count>MAX_FILE||at.checked_add(count).is_none(){return Err(HandFault::OutsideScope)}
        // Exact original positional reads. A short actual read is EOF; do
        // not manufacture bytes or reopen the file.
        self.requests.borrow_mut().push((at,count));
        let mut out=vec![0;count];let mut i=0;
        while i<count{
            match self.file.read_at(&mut out[i..],(at+i) as u64){
                Ok(0)=>return Err(HandFault::Eof),
                Ok(n)=>i+=n,
                Err(e) if e.kind()==io::ErrorKind::Interrupted=>continue,
                Err(_)=>return Err(HandFault::OutsideScope),
            }
        }
        Ok(out)
    }
}
#[derive(Clone,Copy)]pub struct ConstructedPointer{pub offset:u64,pub length:u32}
#[derive(Clone,Copy)]pub enum HandFault{Corrupt,Eof,OutsideScope}
pub trait SummaryCodec{
    fn corrupt(&self)->InterfaceValue;
    fn eof(&self)->InterfaceValue;
    fn new_error(&self,text:&[u8])->InterfaceValue;
    fn split(&self,body:Slice<u8>,prefix:i64,flags:u8)->(Slice<u8>,Slice<u8>,InterfaceValue);
    fn decode(&self,k:u8,plain:Slice<u8>,dst:Ptr<Summary>)->InterfaceValue;
}
pub struct ReadObservation{pub found:bool,pub error:InterfaceValue,pub mmap_hits:u64}
fn done(found:bool,error:InterfaceValue,mmap_hits:u64)->ReadObservation{ReadObservation{found,error,mmap_hits}}
fn fail(c:&impl SummaryCodec,why:HandFault)->ReadObservation{
    match why{HandFault::Corrupt=>done(false,c.corrupt(),0),HandFault::Eof=>done(false,c.eof(),0),HandFault::OutsideScope=>panic!("outside selected sealed original File fixture scope")}
}
fn header(h:&[u8],hint:usize)->Result<Option<usize>,HandFault>{
    if h.len()!=HEADER||h[4]!=1{return Err(HandFault::Corrupt)}
    if h[5]&1==0{return Ok(None)}
    let n=u32::from_le_bytes(h[16..20].try_into().unwrap()) as usize;
    // Larger sizes are deliberately outside this exact bounded evidence
    // profile, not a general original MaxRecordSize implementation.
    if n>MAX_FILE-HEADER{return Err(HandFault::OutsideScope)}
    if hint!=0&&hint!=HEADER-4+n{return Err(HandFault::Corrupt)}
    if n<FRAME{return Err(HandFault::Corrupt)}
    Ok(Some(n))
}
fn frame(f:&[u8])->Result<Option<(u8,u8,usize)>,HandFault>{
    if f.len()<FRAME||f[0]!=1||f[2]==0{return Err(HandFault::Corrupt)}
    let (flags,k)=(f[1],f[2]);
    if flags&FRAME_SUMMARY==0{return Ok(None)}
    // Explicitly no encryption path or crypto provider grant.
    // Only supported original unencrypted summary records enter decoding.
    if flags&FRAME_ENCRYPTED!=0{return Err(HandFault::OutsideScope)}
    let prefix=FRAME+usize::from(k)*8+(usize::from(k)+1)*4;
    Ok(Some((flags,k,prefix)))
}
fn decode(c:&impl SummaryCodec,k:u8,env:Slice<u8>,dst:Ptr<Summary>,hits:u64)->ReadObservation{
    let err=c.decode(k,env,dst);done(err.is_nil(),err,hits)
}
pub fn read_summary(c:&impl SummaryCodec,file:Option<&OwnedReadFile>,ptr:ConstructedPointer,_verify_crc:bool,dst:Ptr<Summary>)->ReadObservation{
    // Exact original API intentionally ignores verifyCRC here. The
    // generated decoder checks the inner summary CRC; no outer CRC grant.
    let file=match file{Some(f)=>f,None=>return done(false,c.new_error(b"valuelog: nil file"),0)};
    if ptr.length&GROUPED==0||ptr.offset<CRC_PREFIX{return done(false,InterfaceValue::default(),0)}
    let start=match usize::try_from(ptr.offset-CRC_PREFIX){Ok(v)=>v,Err(_)=>panic!("outside selected pointer extent")};
    let hint=(ptr.length&GROUPED_HINT) as usize;
    let header_end=start.checked_add(HEADER).expect("outside selected pointer extent");
    // Original hinted mmap initial range or header-only if hint omitted.
    // This proof fixture is immutable; no refresh/barrier or remap authority.
    let initial_end=if hint==0{header_end}else{std::cmp::max(header_end, start.checked_add(4+hint).expect("outside selected pointer extent"))};
    if file.map_range(start,initial_end).is_some(){
        let h=file.map_range(start,header_end).unwrap();
        let n=match header(h,hint){Ok(Some(n))=>n,Ok(None)=>return done(false,InterfaceValue::default(),0),Err(e)=>return fail(c,e)};
        let end=header_end.checked_add(n).expect("outside selected pointer extent");
        if let Some(body)=file.map_range(header_end,end){
            let (flags,k,prefix)=match frame(body){Ok(Some(v))=>v,Ok(None)=>return done(false,InterfaceValue::default(),0),Err(e)=>return fail(c,e)};
            if prefix>body.len(){return fail(c,HandFault::Corrupt)}
            // The original mmap path calls precisely split(root) rather
            // than handwritten strip/delimiter arithmetic. Copy bytes into
            // the admitted Go slice runtime at this explicit I/O boundary;
            // do not claim a zero-copy mmap-backed Go descriptor.
            let (_payload,env,err)=c.split(Slice::literal(body.to_vec()),prefix as i64,flags);
            if !err.is_nil(){return done(false,err,0)}
            return decode(c,k,env,dst,1)
        }
    }
    // Original ReadAt lane first samples record + frame header from the
    // same owned fd, then reads the delimiter, then exactly the envelope.
    let hdr=match file.read_at(start,HEADER+FRAME){Ok(v)=>v,Err(e)=>return fail(c,e)};
    let n=match header(&hdr[..HEADER],hint){Ok(Some(n))=>n,Ok(None)=>return done(false,InterfaceValue::default(),0),Err(e)=>return fail(c,e)};
    let (_flags,k,prefix)=match frame(&hdr[HEADER..]){Ok(Some(v))=>v,Ok(None)=>return done(false,InterfaceValue::default(),0),Err(e)=>return fail(c,e)};
    if prefix+4>n{return fail(c,HandFault::Corrupt)}
    let end=header_end.checked_add(n).expect("outside selected pointer extent");
    let delimiter=match file.read_at(end-4,4){Ok(v)=>v,Err(e)=>return fail(c,e)};
    let width=u32::from_le_bytes(delimiter.try_into().unwrap()) as usize;
    if width==0||width.checked_add(4).map_or(true,|v|v>n-prefix){return fail(c,HandFault::Corrupt)}
    let env=match file.read_at(end-4-width,width){Ok(v)=>v,Err(e)=>return fail(c,e)};
    decode(c,k,Slice::literal(env),dst,0)
}
