
// Distinct fixture-only raw leaf extraction. This is appended to the
// reviewed prior reader module in a derived test crate, not its shipped
// source. No public Reader/Open/Get/Has/iterator/application or prior
// test is entered. The existing verified root and owned leaf codecs are
// invoked only for the exact four compact selected child records.
pub(crate) fn prepare_exact_node_leaf_fixture(dir:&Path,out:&Path)->R<()>{
    use sha2::{Digest,Sha256};
    use std::io::Write;
    let (idx,base)=resolve_index(dir)?;
    let _lock=SharedLock::acquire(base.join("LOCK"))?;
    no_wal(&base.join("wal"),false)?;
    no_wal(&base.join("collection_wal"),true)?;
    no_wal(&base,false)?;
    let index_file=regular_open(&idx)?;
    let index=read_bounded(&index_file,64*1024*1024)?;
    let owner=new_local_inventory::<bool>();
    // Inventory opens segment handles for root frontier metadata only.
    // No user-value record is requested.
    scan_segments(&owner,&base,"value_vlog")?;
    scan_segments(&owner,&base,"leaf_vlog")?;
    let checked=select_checked(&index,&owner,false).map_err(ReaderError::Root)?;
    check_format(&base,checked.selected.store)?;
    let children=decode_children(&index,checked.selected,4096).map_err(ReaderError::Layout)?;
    if children.len()!=4||children.first().is_none_or(|c|!c.key.is_empty()){
        return Err(ReaderError::Unsupported("exact four compact raw leaf fixture children"));
    }
    let mut seen=HashSet::new();
    let mut seen_offsets=HashSet::new();
    let mut count=0usize;
    for (i,child) in children.iter().enumerate(){
        let p=child.pointer;
        if ((p.file_id&0x7fff_ffff)>>23)!=255||!seen.insert((p.offset,p.length,p.file_id)){
            return Err(ReaderError::Unsupported("distinct selected compact leaf records"));
        }
        let frontier=*checked.frontiers.get(&p.file_id).ok_or(ReaderError::InvalidFormat)?;
        let raw=read_owned_before(&owner,p,true,64*1024*1024,i64::MAX as u64,64*1024*1024,4096,frontier).map_err(other)?;
        if raw.len()!=4096{return Err(ReaderError::InvalidFormat);}
        let (header,rows)=decode_leaf(&raw,true,4096).map_err(other)?;
        // Leaf-log pages intentionally have PageID zero; physical identity
        // is the stored record pointer, not the decoded page's PageID.
        // These four exact headers are the previously qualified physical
        // leaf record observations, now reached by the actual selected root.
        let record_offset=p.offset.checked_sub(4).ok_or(ReaderError::InvalidFormat)?;
        let (expected_count,expected_crc)=match record_offset{
            0=>(160u16,0x2deab519u32),3590=>(160,0x7b1bf428),6668=>(159,0x56970588),9727=>(118,0xc047c327),
            _=>return Err(ReaderError::InvalidFormat)
        };
        if header.page_id!=0||header.flags!=0xf044||header.count!=expected_count||header.checksum!=expected_crc||!seen_offsets.insert(record_offset)
            ||rows.len()!=usize::from(header.count)||rows.len()!=[160usize,160,159,118][i]{
            return Err(ReaderError::InvalidFormat);
        }
        let first=rows.first().ok_or(ReaderError::InvalidFormat)?;
        if first.key<child.key||children.get(i+1).is_some_and(|n|rows.last().unwrap().key>=n.key)
            ||rows.windows(2).any(|x|x[0].key>=x[1].key){
            return Err(ReaderError::InvalidFormat);
        }
        if rows.iter().any(|r|matches!(r.value,LeafValue::Pointer(p) if !checked.frontiers.contains_key(&p.file_id)||((p.file_id&0x7fff_ffff)>>23)==255)){
            return Err(ReaderError::InvalidFormat);
        }
        count+=rows.len();
        let path=out.join(format!("leaf-{i}.bin"));
        let mut file=fs::OpenOptions::new().write(true).create_new(true).open(path)?;
        file.write_all(&raw)?;
        file.sync_all()?;
        println!("leaf={} page={} flags={:04x} count={} page_checksum={} offset={} length={} file_id={} bytes={} sha256={:x}",
            i,header.page_id,header.flags,header.count,header.checksum,p.offset,p.length,p.file_id,raw.len(),Sha256::digest(&raw));
    }
    if count!=597{return Err(ReaderError::InvalidFormat);}
    Ok(())
}
