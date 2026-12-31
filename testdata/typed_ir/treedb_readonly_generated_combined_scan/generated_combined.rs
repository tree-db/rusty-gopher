//! Selected original combined-leaf state qualification adapter.
//! State is retained by the public range iterator; no Rust key reconstruction.
use crate::go_memory::{Ptr,Slice};
use crate::go_memory_types::{Record_8,Record_32,Record_60,Record_88};
use crate::leaf_read::LeafFault;
use sha2::{Digest,Sha256};
use std::{cell::{Cell,RefCell},fs::OpenOptions,io::{self,Write}};

#[derive(Clone)]
struct LivePage{reference:Record_32,raw:Vec<u8>,data:Slice<u8>,node:Ptr<Record_8>}
fn identity(a:&Record_32,b:&Record_32)->bool{
    // Boundary validation only; original state still executes its own
    // comparison. The bounded parent admits log children only.
    a.f_0_g_Kind==b.f_0_g_Kind&&a.f_1_g_Page==b.f_1_g_Page&&
    a.f_2_g_Log.f_0_g_FileID==b.f_2_g_Log.f_0_g_FileID&&
    a.f_2_g_Log.f_1_g_Offset==b.f_2_g_Log.f_1_g_Offset&&
    (a.f_2_g_Log.f_3_g_SubIndex&0xff)==(b.f_2_g_Log.f_3_g_SubIndex&0xff)
}
fn exact(a:&Record_32,b:&Record_32)->bool{
    identity(a,b)&&a.f_2_g_Log.f_3_g_SubIndex==b.f_2_g_Log.f_3_g_SubIndex&&a.f_2_g_Log.f_2_g_RecordLengthHint==b.f_2_g_Log.f_2_g_RecordLengthHint
}
fn view_eq(a:&Slice<u8>,b:&Slice<u8>)->bool{
    a.is_nil()==b.is_nil()&&a.len()==b.len()&&a.cap()==b.cap()&&
    a.to_vec()==b.to_vec()&&(a.len()==0||a.index_place(0).address().same(&b.index_place(0).address()))
}
#[derive(Default)]
struct PageReceipt{calls:usize,direct:usize,empty:usize,scratch:usize,growth:usize,reuse:usize,mutated_view_owned:usize}
thread_local!{
    static EVENTS:RefCell<Vec<String>>=const{RefCell::new(Vec::new())};
    static CONSTRUCT_ATTEMPTS:Cell<usize>=const{Cell::new(0)};
    static INIT_ATTEMPTS:Cell<usize>=const{Cell::new(0)};
}
pub(crate) fn attempt_counts()->(usize,usize){(CONSTRUCT_ATTEMPTS.with(Cell::get),INIT_ATTEMPTS.with(Cell::get))}
fn bump(counter:&'static std::thread::LocalKey<Cell<usize>>)->Result<(),LeafFault>{counter.with(|n|{n.set(n.get().checked_add(1).ok_or(LeafFault::GeneratedKey)?);Ok(())})}
fn event(s:String){EVENTS.with(|events|events.borrow_mut().push(s))}
pub(crate) struct GeneratedCombinedScan{
    state:Option<Ptr<Record_60>>,live:Option<LivePage>,id:Option<usize>,
    init_attempts:usize,page:PageReceipt,old_copy:Option<(Vec<u8>,Slice<u8>)>,
    #[cfg(test)] short_scratch_calls:usize,
}
impl GeneratedCombinedScan{
    pub(crate) fn lazy()->Self{Self{state:None,live:None,id:None,init_attempts:0,page:PageReceipt::default(),old_copy:None,#[cfg(test)] short_scratch_calls:0}}
    #[cfg(test)]
    pub(crate) fn attempts(&self)->usize{self.init_attempts}
    #[cfg(test)]
    pub(crate) fn short_scratch_calls(&self)->usize{self.short_scratch_calls}
    fn state(&self)->Result<Ptr<Record_60>,LeafFault>{self.state.clone().ok_or(LeafFault::GeneratedKey)}
    fn facts(&self)->Result<Record_88,LeafFault>{Ok(crate::ir_pkg_4_g_tree::s_281_g_QualificationCombinedStateFacts(self.state()?))}
    fn validate_ref(&self,reference:&Record_32,page:&[u8])->Result<bool,LeafFault>{
        if reference.f_0_g_Kind!=1||reference.f_1_g_Page!=0{return Err(LeafFault::GeneratedKey);}
        if let Some(old)=&self.live{
            if identity(&old.reference,reference){
                if !exact(&old.reference,reference)||old.raw.as_slice()!=page||old.data.to_vec().as_slice()!=page{return Err(LeafFault::GeneratedKey);}
                return Ok(true);
            }
        }
        Ok(false)
    }
    pub(crate) fn begin_page(&mut self,reference:Record_32,page:&[u8],count:usize)->Result<(Slice<u8>,Ptr<Record_8>),LeafFault>{
        // Before any generated constructor or init, fail on inconsistent
        // same-ref descriptor or backing. Keep the old backing alive across
        // actual generated new-ref initialization.
        if count==0||page.len()!=4096||self.page.calls!=0{return Err(LeafFault::GeneratedKey);}
        let same=self.validate_ref(&reference,page)?;
        if self.state.is_none(){
            bump(&CONSTRUCT_ATTEMPTS)?;
            let state=crate::ir_pkg_4_g_tree::s_166_g_QualificationNewCombinedState();
            if state.is_nil(){return Err(LeafFault::GeneratedKey);}
            let id=EVENTS.with(|events|events.borrow().len());
            self.state=Some(state);self.id=Some(id);
            if let Some((verify,tag))=crate::reader_driver::scan_context(){event(format!("state\t{id}\t{verify}\t{tag}"));}
            else{event(format!("state\t{id}\tunlabelled\tunlabelled"));}
        }
        let candidate=if same{
            self.live.clone().ok_or(LeafFault::GeneratedKey)?
        }else{
            let data=Slice::literal(page.to_vec());
            if data.is_nil()||data.len()!=4096||data.cap()!=4096{return Err(LeafFault::GeneratedKey);}
            let node=crate::ir_pkg_3_g_node::s_22_g_NewNode(data.clone());
            if node.is_nil(){return Err(LeafFault::GeneratedKey);}
            LivePage{reference,raw:page.to_vec(),data,node}
        };
        self.init_attempts=self.init_attempts.checked_add(1).ok_or(LeafFault::GeneratedKey)?;
        bump(&INIT_ATTEMPTS)?;
        let (ok,error)=crate::ir_pkg_4_g_tree::s_284_g_QualificationInitCombinedState(self.state()?,candidate.reference.clone(),candidate.node.clone());
        let f=self.facts()?;
        if !ok||!error.is_nil()||!f.f_0_g_Valid||usize::from(f.f_4_g_Count)!=count||!view_eq(&f.f_9_g_Data,&candidate.data)||(!same&&f.f_1_g_KeyValid){return Err(LeafFault::GeneratedKey);}
        self.live=Some(candidate.clone());
        event(format!("init\t{}\t{}\t{}\t{}\t{}\t{}\t{count}\t{same}",self.id.ok_or(LeafFault::GeneratedKey)?,format!("{:x}",Sha256::digest(page)),candidate.reference.f_2_g_Log.f_0_g_FileID,candidate.reference.f_2_g_Log.f_1_g_Offset,candidate.reference.f_2_g_Log.f_2_g_RecordLengthHint,candidate.reference.f_2_g_Log.f_3_g_SubIndex));
        Ok((candidate.data,candidate.node))
    }
    pub(crate) fn key_flags(&mut self,index:usize,len:usize,direct_offset:Option<usize>,raw_flags:u8)->Result<(Vec<u8>,u8),LeafFault>{
        if index!=self.page.calls{return Err(LeafFault::GeneratedKey);}
        let old=self.facts()?;
        let ix=u16::try_from(index).map_err(|_|LeafFault::GeneratedKey)?;
        let (key,flags,error)=crate::ir_pkg_4_g_tree::s_294_g_QualificationCombinedKeyFlags(self.state()?,ix);
        let f=self.facts()?;
        let live=self.live.as_ref().ok_or(LeafFault::GeneratedKey)?;
        let n=i64::try_from(len).map_err(|_|LeafFault::GeneratedKey)?;
        if !error.is_nil()||key.is_nil()||key.len()!=n||key.cap()<n||flags!=raw_flags||
            !f.f_0_g_Valid||!f.f_1_g_KeyValid||f.f_3_g_Index!=ix||f.f_5_g_KeyLen!=n||f.f_6_g_KeyCap!=key.cap()||
            !view_eq(&f.f_11_g_CurrentKey,&key)||!view_eq(&f.f_9_g_Data,&live.data){return Err(LeafFault::GeneratedKey);}
        if let Some(off)=direct_offset{
            if f.f_2_g_KeyInScratch{return Err(LeafFault::GeneratedKey);}
            if len>0{
                let p=i64::try_from(off).map_err(|_|LeafFault::GeneratedKey)?;
                if p<0||p.checked_add(n).is_none_or(|end|end>live.data.len())||
                    !key.index_place(0).address().same(&live.data.index_place(p).address()){
                    return Err(LeafFault::GeneratedKey);
                }
                self.page.direct+=1;
            }else{self.page.empty+=1;}
        }else{
            // Facts exports the full-capacity scratch backing separately
            // from its live logical length. Compare the live subview to
            // the actual generated key; keep the full backing for reuse.
            if !f.f_2_g_KeyInScratch||f.f_7_g_ScratchLen!=n||f.f_8_g_ScratchCap<n||
                f.f_10_g_Scratch.len()!=f.f_8_g_ScratchCap||f.f_10_g_Scratch.cap()!=f.f_8_g_ScratchCap{return Err(LeafFault::GeneratedKey);}
            let live_scratch=f.f_10_g_Scratch.view(Some(0),Some(n),None);
            if !view_eq(&live_scratch,&key){return Err(LeafFault::GeneratedKey);}
            #[cfg(test)]
            if n<f.f_8_g_ScratchCap{self.short_scratch_calls=self.short_scratch_calls.checked_add(1).ok_or(LeafFault::GeneratedKey)?;}
            self.page.scratch+=1;
            if f.f_8_g_ScratchCap>old.f_8_g_ScratchCap{self.page.growth+=1;}
            if old.f_10_g_Scratch.len()>0&&f.f_10_g_Scratch.len()>0&&
                old.f_10_g_Scratch.index_place(0).address().same(&f.f_10_g_Scratch.index_place(0).address())&&old.f_2_g_KeyInScratch{self.page.reuse+=1;}
        }
        if let Some((previous,prior_view))=&self.old_copy{
            // This is a prior generated-view mutation witness, not the
            // independent public row ownership check in leaf_read.
            if prior_view.to_vec()!=*previous{self.page.mutated_view_owned+=1;}
        }
        let owned=key.to_vec();
        if owned.len()!=len{return Err(LeafFault::GeneratedKey);}
        self.old_copy=Some((owned.clone(),key));
        self.page.calls+=1;
        Ok((owned,flags))
    }
    pub(crate) fn finish_page(&mut self,page:&[u8],count:usize)->Result<(),LeafFault>{
        let live=self.live.as_ref().ok_or(LeafFault::GeneratedKey)?;
        if self.page.calls!=count||live.raw.as_slice()!=page||live.data.to_vec().as_slice()!=page||self.page.direct+self.page.empty+self.page.scratch!=count{return Err(LeafFault::GeneratedKey);}
        let r=std::mem::take(&mut self.page);
        event(format!("page\t{}\t{}\t{count}\t{}\t{}\t{}\t{}\t{}\t{}",self.id.ok_or(LeafFault::GeneratedKey)?,format!("{:x}",Sha256::digest(page)),r.direct,r.scratch,r.growth,r.reuse,r.mutated_view_owned,r.empty));
        Ok(())
    }
}
pub(crate) fn write_scan_ledger()->io::Result<()>{
    let path=std::env::var_os("RG_COMBINED_SCAN_LEDGER").ok_or_else(||io::Error::new(io::ErrorKind::InvalidInput,"missing private scan ledger destination"))?;
    let mut out=OpenOptions::new().write(true).create_new(true).open(path)?;
    writeln!(out,"RG_GENERATED_COMBINED_RANGE_V1")?;
    let (construct,init)=attempt_counts();writeln!(out,"attempts\t{construct}\t{init}")?;
    EVENTS.with(|events|{for line in events.borrow().iter(){writeln!(out,"{line}")?;}Ok::<(),io::Error>(())})?;
    out.sync_all()
}
