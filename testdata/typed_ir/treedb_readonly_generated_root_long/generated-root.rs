//! Qualification-only bridge for actual generated original indexed compact
//! internal-root entry and its original LogRecordRef.ValuePtr method.
//! No host key reconstruction, pointer fallback or storage I/O.
use crate::go_memory::{Ptr,Slice};
use crate::go_memory_types::Record_8;
use crate::root_read::RootFault;
use crate::vlog_read::ReadPtr;
use sha2::{Digest,Sha256};
use std::{cell::{Cell,RefCell},collections::BTreeMap,fs::OpenOptions,io::{self,Write}};

#[derive(Clone,Debug,PartialEq,Eq)]
pub(crate) struct RootObservedRow{
    pub key:Vec<u8>,pub kind:u8,pub page:u64,pub file:u32,pub offset:u64,
    pub raw_hint:u32,pub sub_index:u16,pub ptr_file:u32,pub ptr_offset:u64,pub ptr_length:u32,
}
impl RootObservedRow{
    pub(crate) fn accepted_pointer(&self)->ReadPtr{
        ReadPtr{file_id:self.ptr_file,offset:self.ptr_offset,length:self.ptr_length}
    }
}
#[derive(Clone,Debug,PartialEq,Eq)]
struct RootReceipt{opens:u64,rows:Vec<RootObservedRow>,entry_calls:u64,ptr_calls:u64}
thread_local!{
    static ROOT_ATTEMPTS:Cell<u64>=const {Cell::new(0)};
    static ROOT_LEDGER:RefCell<BTreeMap<(String,usize),RootReceipt>>=RefCell::new(BTreeMap::new());
}
pub(crate) struct GeneratedRootRows{
    data:Slice<u8>,node:Ptr<Record_8>,entries:usize,pointers:usize,rows:Vec<RootObservedRow>,
}
impl GeneratedRootRows{
    pub(crate) fn new(page:&[u8])->Result<Self,RootFault>{
        ROOT_ATTEMPTS.with(|n|{n.set(n.get().checked_add(1).ok_or(RootFault::Corrupt)?);Ok::<(),RootFault>(())})?;
        let data=Slice::literal(page.to_vec());
        let n=i64::try_from(page.len()).map_err(|_|RootFault::Corrupt)?;
        if data.is_nil()||data.len()!=n||data.cap()!=n{return Err(RootFault::Corrupt);}
        let node=crate::ir_pkg_3_g_node::s_21_g_NewNode(data.clone());
        if node.is_nil(){return Err(RootFault::Corrupt);}
        Ok(Self{data,node,entries:0,pointers:0,rows:Vec::new()})
    }
    pub(crate) fn observe(&mut self,index:usize,key_len:usize)->Result<RootObservedRow,RootFault>{
        if index!=self.entries||index!=self.pointers{return Err(RootFault::Corrupt);}
        let ix=u16::try_from(index).map_err(|_|RootFault::Corrupt)?;
        let (key,ref_,error)=crate::ir_pkg_3_g_node::s_59_g_ObserveInternalRootEntry(self.node.clone(),ix);
        self.entries=self.entries.checked_add(1).ok_or(RootFault::Corrupt)?;
        // The first authentic empty separator can be nil: the old
        // source starts with nil scratch and append(empty) leaves it nil.
        // Every nonempty returned key must be a real Go slice.
        if !error.is_nil()||key.len()!=i64::try_from(key_len).map_err(|_|RootFault::Corrupt)?
            ||(key_len!=0&&key.is_nil())||ref_.f_0_g_Kind!=1||ref_.f_1_g_Page!=0{return Err(RootFault::Corrupt);}
        let owned=key.to_vec();
        if owned.len()!=key_len{return Err(RootFault::Corrupt);}
        let log=ref_.f_2_g_Log;
        let ptr=crate::ir_pkg_3_g_node::s_65_g_ObserveRootValuePtr(log.clone());
        self.pointers=self.pointers.checked_add(1).ok_or(RootFault::Corrupt)?;
        Ok(RootObservedRow{key:owned,kind:ref_.f_0_g_Kind,page:ref_.f_1_g_Page,
            file:log.f_0_g_FileID,offset:log.f_1_g_Offset,raw_hint:log.f_2_g_RecordLengthHint,sub_index:log.f_3_g_SubIndex,
            ptr_file:ptr.f_2_g_FileID,ptr_offset:ptr.f_0_g_Offset,ptr_length:ptr.f_1_g_Length})
    }
    // Record only host-validated generated rows, exact order.
    pub(crate) fn accept(&mut self,row:RootObservedRow)->Result<(),RootFault>{
        if self.rows.len().checked_add(1)!=Some(self.entries)||self.pointers!=self.entries{return Err(RootFault::Corrupt);}
        self.rows.push(row);Ok(())
    }
    pub(crate) fn finish(self,page:&[u8],count:usize)->Result<(),RootFault>{
        if self.entries!=count||self.pointers!=count||self.rows.len()!=count||self.data.to_vec().as_slice()!=page{return Err(RootFault::Corrupt);}
        let digest=format!("{:x}",Sha256::digest(page));let n=u64::try_from(count).map_err(|_|RootFault::Corrupt)?;
        ROOT_LEDGER.with(|l|{
            let mut m=l.borrow_mut();
            let rec=m.entry((digest,count)).or_insert_with(||RootReceipt{opens:0,rows:self.rows.clone(),entry_calls:0,ptr_calls:0});
            if rec.rows!=self.rows{return Err(RootFault::Corrupt);}
            rec.opens=rec.opens.checked_add(1).ok_or(RootFault::Corrupt)?;
            rec.entry_calls=rec.entry_calls.checked_add(n).ok_or(RootFault::Corrupt)?;
            rec.ptr_calls=rec.ptr_calls.checked_add(n).ok_or(RootFault::Corrupt)?;
            Ok(())
        })
    }
}
pub(crate) fn construction_attempts()->u64{ROOT_ATTEMPTS.with(Cell::get)}
fn hex(b:&[u8])->String{
    const DIGITS:&[u8;16]=b"0123456789abcdef";
    let mut out=String::with_capacity(b.len()*2);
    for &x in b{out.push(DIGITS[(x>>4) as usize] as char);out.push(DIGITS[(x&15) as usize] as char);}
    out
}
// Qualification-private synthetic root transcript; do not publish raw
// reader dataset, key rows or this ledger. Public artifact is aggregate only.
pub(crate) fn write_root_ledger()->io::Result<()>{
    let path=std::env::var_os("RG_ROOT_LEDGER").ok_or_else(||io::Error::new(io::ErrorKind::InvalidInput,"missing private root ledger destination"))?;
    let mut out=OpenOptions::new().write(true).create_new(true).open(path)?;
    writeln!(out,"RG_GENERATED_ROOT_ROWS_V1")?;
    writeln!(out,"attempts\t{}",construction_attempts())?;
    ROOT_LEDGER.with(|l|{
        for ((digest,count),r) in l.borrow().iter(){
            writeln!(out,"root\t{digest}\t{count}\t{}\t{}\t{}",r.opens,r.entry_calls,r.ptr_calls)?;
            for (i,row) in r.rows.iter().enumerate(){
                writeln!(out,"row\t{digest}\t{i}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}",
                    hex(&row.key),row.kind,row.page,row.file,row.offset,row.raw_hint,row.sub_index,row.ptr_file,row.ptr_offset,row.ptr_length)?;
            }
        }
        Ok(())
    })
}
