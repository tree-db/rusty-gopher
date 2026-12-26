
// Separate test-only component authority. Supplied fields are physical
// publication/root identity, never expected lookup flags or results.
#[cfg(test)]
#[derive(Debug,Clone,Copy)]
pub(crate) struct AuxiliaryRootAuthority{
    pub auxiliary:u64,pub user:u64,pub system:u64,pub sequence:u64,pub total_pages:u64,
    pub physical_root_sha256:[u8;32],
}
#[cfg(test)]
impl Reader{
    pub(crate) fn open_auxiliary_component(dir:&Path,opts:OpenOptions,authority:AuxiliaryRootAuthority)->R<Self>{
        use sha2::{Digest,Sha256};
        let (idx,base)=resolve_index(dir)?;
        let lock=SharedLock::acquire(base.join("LOCK"))?;
        no_wal(&base.join("wal"),false)?;
        no_wal(&base.join("collection_wal"),true)?;
        no_wal(&base,false)?;
        let index_file=regular_open(&idx)?;
        let index=read_bounded(&index_file,opts.max_index_bytes)?;
        let owner=new_local_inventory::<bool>();
        scan_segments(&owner,&base,"value_vlog")?;scan_segments(&owner,&base,"leaf_vlog")?;
        let checked=select_checked(&index,&owner,opts.require_latest).map_err(ReaderError::Root)?;
        let selected=checked.selected;
        if selected.user!=authority.user||selected.system!=authority.system||selected.proof.seq!=authority.sequence||
            selected.proof.total!=authority.total_pages||authority.auxiliary<2||authority.auxiliary>=selected.proof.total||
            authority.auxiliary==selected.user||authority.auxiliary==selected.system{
            return Err(ReaderError::InvalidFormat);
        }
        check_format(&base,selected.store)?;
        let root_page=crate::root_read::page(&index,authority.auxiliary).map_err(ReaderError::Layout)?;
        let actual:[u8;32]=Sha256::digest(root_page).into();
        if actual!=authority.physical_root_sha256{return Err(ReaderError::InvalidFormat);}
        let children=crate::root_read::decode_bound_auxiliary_children(&index,selected,authority.auxiliary,opts.max_key_bytes)
            .map_err(ReaderError::Layout)?;
        if children.len()<2||children.first().is_none_or(|c|!c.key.is_empty()){
            return Err(ReaderError::Unsupported("auxiliary compact multi-child root without first empty separator"));
        }
        if children.iter().any(|c|!checked.frontiers.contains_key(&c.pointer.file_id)
            ||((c.pointer.file_id&0x7fffffff)>>23)!=255){return Err(ReaderError::InvalidFormat);}
        Ok(Self{lock:Some(lock),index_file:Some(index_file),owner,opts,children,frontiers:checked.frontiers,closed:false,
            read_trace:Mutex::new(Vec::new()),auxiliary_completed_reads:Mutex::new(Vec::new())})
    }
    pub(crate) fn auxiliary_take_reads(&self)->(Vec<ReadPtr>,Vec<(ReadPtr,[u8;32])>){
        (std::mem::take(&mut *self.read_trace.lock().expect("test read trace")),
         std::mem::take(&mut *self.auxiliary_completed_reads.lock().expect("test completed read trace")))
    }
}
