//! Explicit host bridge to the actual freshly generated original Node and
//! GetLeafKeyFlagsView. The qualifier fills only the three checked ABI
//! placeholders from the exact emitted package and physical declarations.
//! No key reconstruction, storage I/O, error synthesis, or fallback here.
use crate::go_memory::{Ptr,Slice};
use crate::go_memory_types::Record_8;
use crate::leaf_read::{LeafEntry,LeafFault};
use crate::vlog_read::ReadPtr;
use sha2::{Digest,Sha256};
use std::{cell::RefCell,collections::BTreeMap,fs::OpenOptions,io::{self,Write}};

thread_local! {
    // Private execution ledger, grouped by actual full-page digest and
    // count. No user values or keys in the output. Successful page
    // completion records each actual generated call once.
    static LEDGER:RefCell<BTreeMap<(String,usize),[u64;14]>>=RefCell::new(BTreeMap::new());
}

pub(crate) struct GeneratedPageKeys {
    data:Slice<u8>,
    node:Ptr<Record_8>,
    calls:usize,
    combined:usize,
    direct:usize,
    value_meta:usize,
    revisions:usize,
    packed:usize,
    nonzero_revisions:usize,
    searches:usize,
    search_hits:usize,
    search_misses:usize,
    search_at_end:usize,
}
impl GeneratedPageKeys {
    pub(crate) fn new(page:&[u8])->Result<Self,LeafFault>{
        let data=Slice::literal(page.to_vec());
        let n=i64::try_from(page.len()).map_err(|_|LeafFault::GeneratedKey)?;
        if data.is_nil()||data.len()!=n||data.cap()!=n{return Err(LeafFault::GeneratedKey);}
        let node=crate::ir_pkg_3_g_node::s_22_g_NewNode(data.clone());
        if node.is_nil(){return Err(LeafFault::GeneratedKey);}
        Self::from_checked_page(data,node,page)
    }
    pub(crate) fn from_checked_page(data:Slice<u8>,node:Ptr<Record_8>,page:&[u8])->Result<Self,LeafFault>{
        if node.is_nil()||data.is_nil()||data.to_vec().as_slice()!=page{return Err(LeafFault::GeneratedKey);}
        Ok(Self{data,node,calls:0,combined:0,direct:0,value_meta:0,revisions:0,packed:0,nonzero_revisions:0,searches:0,search_hits:0,search_misses:0,search_at_end:0})
    }
    pub(crate) fn record_combined_key(&mut self,index:usize,direct:bool)->Result<(),LeafFault>{
        if self.calls!=0||self.combined!=index{return Err(LeafFault::GeneratedKey);}
        self.combined=self.combined.checked_add(1).ok_or(LeafFault::GeneratedKey)?;
        if direct{self.direct=self.direct.checked_add(1).ok_or(LeafFault::GeneratedKey)?;}
        Ok(())
    }
    pub(crate) fn key_flags(&mut self,index:usize,key_len:usize,
        direct_offset:Option<usize>,raw_flags:u8)->Result<(Vec<u8>,u8),LeafFault>{
        if self.combined!=0||index!=self.calls{return Err(LeafFault::GeneratedKey);}
        let ix=u16::try_from(index).map_err(|_|LeafFault::GeneratedKey)?;
        let (key,flags,error)=crate::ir_pkg_3_g_node::s_25_g_GetLeafKeyFlagsView(self.node.clone(),ix);
        self.calls=self.calls.checked_add(1).ok_or(LeafFault::GeneratedKey)?;
        if !error.is_nil()||key.is_nil()||key.len()!=i64::try_from(key_len).map_err(|_|LeafFault::GeneratedKey)?
            ||flags!=raw_flags{return Err(LeafFault::GeneratedKey);}
        // Only known direct nonempty page views are required to alias the
        // exact imported Go page. Reconstructed scratch views are not
        // retained across a subsequent generated call.
        if let Some(off)=direct_offset {
            if key_len>0 {
                if off>=usize::try_from(self.data.len()).map_err(|_|LeafFault::GeneratedKey)?||
                    !key.index_place(0).address().same(&self.data.index_place(i64::try_from(off).map_err(|_|LeafFault::GeneratedKey)?).address()){
                    return Err(LeafFault::GeneratedKey);
                }
                self.direct=self.direct.checked_add(1).ok_or(LeafFault::GeneratedKey)?;
            }
        }
        let owned=key.to_vec(); // visible key snapshot before next scratch mutation
        if owned.len()!=key_len{return Err(LeafFault::GeneratedKey);}
        Ok((owned,flags))
    }
    pub(crate) fn value_parts(&mut self,index:usize,raw_flags:u8,raw_start:usize,raw_end:usize)
        ->Result<(usize,usize,u64,Option<ReadPtr>),LeafFault>{
        if index!=self.value_meta||index!=self.revisions||self.calls.checked_add(self.combined).ok_or(LeafFault::GeneratedKey)?!=index.checked_add(1).ok_or(LeafFault::GeneratedKey)?{
            return Err(LeafFault::GeneratedKey);
        }
        let ix=u16::try_from(index).map_err(|_|LeafFault::GeneratedKey)?;
        let (flags,start,end,error)=crate::ir_pkg_3_g_node::s_42_g_ObserveValueMeta(self.node.clone(),ix);
        self.value_meta=self.value_meta.checked_add(1).ok_or(LeafFault::GeneratedKey)?;
        if !error.is_nil()||flags!=raw_flags{return Err(LeafFault::GeneratedKey);}
        let at=usize::try_from(start).map_err(|_|LeafFault::GeneratedKey)?;
        let stop=usize::try_from(end).map_err(|_|LeafFault::GeneratedKey)?;
        if at!=raw_start||stop!=raw_end||stop<at||end>self.data.len(){return Err(LeafFault::GeneratedKey);}
        let (revision,error)=crate::ir_pkg_3_g_node::s_49_g_ObserveValueRevision(self.node.clone(),ix);
        self.revisions=self.revisions.checked_add(1).ok_or(LeafFault::GeneratedKey)?;
        if !error.is_nil(){return Err(LeafFault::GeneratedKey);}
        if revision!=0{self.nonzero_revisions=self.nonzero_revisions.checked_add(1).ok_or(LeafFault::GeneratedKey)?;}
        // This real bounded profile has packed pointers only. The checked
        // original decoder reads the same imported Go page via its exact
        // view, never a host-reconstructed pointer or unqualified fallback.
        let pointer=if flags&2==0 && flags&1!=0{
            if stop-at!=12{return Err(LeafFault::GeneratedKey);}
            let bytes=self.data.view(Some(start),Some(end),None);
            if bytes.len()!=12 || !bytes.index_place(0).address().same(&self.data.index_place(start).address()){
                return Err(LeafFault::GeneratedKey);
            }
            let value=crate::ir_pkg_2_g_page::s_54_g_DecodePackedValuePtr(bytes);
            self.packed=self.packed.checked_add(1).ok_or(LeafFault::GeneratedKey)?;
            Some(ReadPtr{offset:value.f_0_g_Offset,length:value.f_1_g_Length,file_id:value.f_2_g_FileID})
        }else{None};
        Ok((at,stop,revision,pointer))
    }
    pub(crate) fn search(&mut self,target:&[u8],rows:&[LeafEntry<'_>])->Result<(usize,bool),LeafFault>{
        if self.searches!=0||self.combined!=0||self.calls!=rows.len()||self.value_meta!=rows.len()||self.revisions!=rows.len()
            ||rows.is_empty()||rows.windows(2).any(|p|p[0].key>=p[1].key){
            return Err(LeafFault::GeneratedKey);
        }
        let input=Slice::literal(target.to_vec());
        let (index,found,error)=crate::ir_pkg_3_g_node::s_144_g_ObserveLeafSearch(self.node.clone(),input.clone());
        self.searches=self.searches.checked_add(1).ok_or(LeafFault::GeneratedKey)?;
        let ix=usize::from(index);
        if !error.is_nil()||input.to_vec().as_slice()!=target||ix>rows.len(){
            return Err(LeafFault::GeneratedKey);
        }
        // On a checked strictly sorted roster, the two adjacent
        // inequalities establish the unique lower bound independently.
        // Never compute or substitute a handwritten search answer.
        if (ix>0&&rows[ix-1].key.as_slice()>=target)
            ||(ix<rows.len()&&rows[ix].key.as_slice()<target)
            ||found!=(ix<rows.len()&&rows[ix].key.as_slice()==target){
            return Err(LeafFault::GeneratedKey);
        }
        if found{self.search_hits+=1;}else{self.search_misses+=1;}
        if ix==rows.len(){self.search_at_end+=1;}
        Ok((ix,found))
    }
    pub(crate) fn finish(self,page:&[u8],count:usize,expected_packed:usize,expected_search:usize)->Result<(),LeafFault>{
        if self.calls.checked_add(self.combined)!=Some(count)||(self.calls!=0&&self.combined!=0)||self.value_meta!=count||self.revisions!=count||self.packed!=expected_packed||expected_packed>count||self.nonzero_revisions>count||self.searches!=expected_search||expected_search>1||self.search_hits+self.search_misses!=self.searches||self.search_at_end>self.search_misses||self.data.to_vec().as_slice()!=page{return Err(LeafFault::GeneratedKey);}
        let digest=format!("{:x}",Sha256::digest(page));
        LEDGER.with(|ledger|{
            let mut all=ledger.borrow_mut();
            let row=all.entry((digest,count)).or_insert([0,0,0,0,0,0,0,0,0,0,0,0,0,0]);
            row[0]=row[0].checked_add(1).ok_or(LeafFault::GeneratedKey)?;
            row[1]=row[1].checked_add(u64::try_from(self.calls).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[2]=row[2].checked_add(u64::try_from(self.direct).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[3]=row[3].checked_add(u64::try_from(self.value_meta).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[4]=row[4].checked_add(u64::try_from(self.revisions).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[5]=row[5].checked_add(u64::try_from(self.packed).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[6]=row[6].checked_add(u64::try_from(expected_packed).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[7]=row[7].checked_add(u64::try_from(self.nonzero_revisions).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[8]=row[8].checked_add(u64::try_from(self.searches).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[9]=row[9].checked_add(u64::try_from(expected_search).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[10]=row[10].checked_add(u64::try_from(self.search_hits).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[11]=row[11].checked_add(u64::try_from(self.search_misses).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[12]=row[12].checked_add(u64::try_from(self.search_at_end).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            row[13]=row[13].checked_add(u64::try_from(self.combined).map_err(|_|LeafFault::GeneratedKey)?).ok_or(LeafFault::GeneratedKey)?;
            Ok(())
        })
    }
}

/// Called only after the existing host reader command returns success.
/// The exact native stdout/stderr remains independent of this private
/// evidence. The verifier supplies a fresh owner-only destination.
pub(crate) fn write_ledger()->io::Result<()>{
    let path=std::env::var_os("RG_KEYFLAGS_LEDGER").ok_or_else(||io::Error::new(io::ErrorKind::InvalidInput,"missing private generated key ledger destination"))?;
    let mut out=OpenOptions::new().write(true).create_new(true).open(path)?;
    writeln!(out,"RG_GENERATED_KEYFLAGS_VALUES_SEARCH_V4\tpage_sha256\tpage_count\tpage_reads\tgenerated_calls\tdirect_alias_rows\tvalue_meta_calls\trevision_calls\tpacked_pointer_calls\texpected_packed_pointer_calls\tnonzero_revision_rows\tsearch_calls\texpected_search_calls\tsearch_hits\tsearch_misses\tsearch_at_end\tcombined_calls")?;
    LEDGER.with(|ledger|{
        for ((digest,count),row) in ledger.borrow().iter(){
            writeln!(out,"page\t{digest}\t{count}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}",row[0],row[1],row[2],row[3],row[4],row[5],row[6],row[7],row[8],row[9],row[10],row[11],row[12],row[13])?;
        }
        Ok::<(),io::Error>(())
    })?;
    out.sync_all()
}
