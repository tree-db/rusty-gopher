//! Bounded local TreeDB read-only API implementation for V1 root records,
//! compact leaf-log-only root nodes, packed prefix-V2 leaves, dict0 codecs.
//! Real independent Open checks and actual selected root pointers; this
//! explicit handwritten adapter is not a transpiled original Go program.
//! Local filesystem namespace must remain stable under cooperating locks;
//! sampled relevant symlink/nonregular resources are refused.
use crate::go_native_local_inventory::{LocalDirectory,LocalEntryKind,LocalInventoryHandle,with_local_inventory_ref,new_local_inventory};
use crate::root_read::{Child,RootFault,decode_children};
use crate::root_v1::{V1Fault,parse_segment_id,select_checked};
use crate::vlog_read::{ReadPtr,read_owned_before,read_owned_value_before};
use crate::leaf_read::{LeafEntry,LeafValue,decode_leaf};
use std::{collections::{HashSet,BTreeMap},fs::{self,File,TryLockError},io::{self,Read},os::unix::{ffi::OsStrExt,fs::MetadataExt},path::{Path,PathBuf},sync::{Arc,Mutex,OnceLock}};

#[derive(Debug)]
pub(crate) enum ReaderError {
    Closed,Locked,RecoveryRequired,Unsupported(&'static str),InvalidFormat,StoreMismatch,
    Io(io::Error),Root(V1Fault),Layout(RootFault),Other(String),
}
impl From<io::Error> for ReaderError{fn from(e:io::Error)->Self{Self::Io(e)}}
type R<T>=Result<T,ReaderError>;
fn other(e:impl std::fmt::Debug)->ReaderError{ReaderError::Other(format!("{e:?}"))}

type FileIdentity=(u64,u64);
fn identity(m:&fs::Metadata)->FileIdentity{(m.dev(),m.ino())}
fn regular_open(path:&Path)->R<File>{
    let observed=fs::symlink_metadata(path)?;
    if !observed.is_file()||observed.file_type().is_symlink(){return Err(ReaderError::Unsupported("not a regular nonsymlink file"));}
    let f=File::open(path)?;let held=f.metadata()?;
    if !held.is_file()||identity(&held)!=identity(&observed){return Err(ReaderError::Unsupported("path changed during ordinary local open"));}
    Ok(f)
}
static PROCESS_LOCKS:OnceLock<Mutex<HashSet<FileIdentity>>>=OnceLock::new();
fn locks()->&'static Mutex<HashSet<FileIdentity>>{PROCESS_LOCKS.get_or_init(||Mutex::new(HashSet::new()))}
struct SharedLock{id:FileIdentity,file:Option<File>}
impl SharedLock{
    fn acquire(path:PathBuf)->R<Self>{
        let f=regular_open(&path)?;
        let id=identity(&f.metadata()?);
        let mut registry=locks().lock().map_err(other)?;
        if registry.contains(&id){return Err(ReaderError::Locked);}
        // Std File shared advisory lock on Linux, nonblocking like original.
        // Unsupported/missing lock is explicitly outside this adapter profile.
        f.try_lock_shared().map_err(|e|match e{TryLockError::WouldBlock=>ReaderError::Locked,TryLockError::Error(e)=>ReaderError::Io(e)})?;
        registry.insert(id);
        Ok(Self{id,file:Some(f)})
    }
    fn close(&mut self)->R<()>{
        let Some(f)=self.file.take()else{return Ok(());};
        let mut registry=locks().lock().map_err(other)?;
        let result=File::unlock(&f).map_err(ReaderError::Io);
        drop(f);registry.remove(&self.id);result
    }
}
impl Drop for SharedLock{fn drop(&mut self){let _=self.close();}}

pub(crate) struct OpenOptions {
    pub verify_checksums:bool,pub require_latest:bool,
    pub max_index_bytes:usize,pub max_record_bytes:usize,pub max_decoded_bytes:usize,pub max_key_bytes:usize,
}
impl Default for OpenOptions{
    fn default()->Self{Self{verify_checksums:true,require_latest:false,max_index_bytes:64*1024*1024,
        max_record_bytes:64*1024*1024,max_decoded_bytes:64*1024*1024,max_key_bytes:4096}}
}
fn read_bounded(mut f:&File,max:usize)->R<Vec<u8>>{
    let meta=f.metadata()?;
    if !meta.is_file(){return Err(ReaderError::Unsupported("not a regular file"));}
    let len=usize::try_from(meta.len()).map_err(other)?;
    if len>max{return Err(ReaderError::Unsupported("file exceeds configured owned read budget"));}
    let mut b=Vec::new();b.try_reserve_exact(len).map_err(other)?;
    f.by_ref().take(meta.len().checked_add(1).ok_or(ReaderError::InvalidFormat)?).read_to_end(&mut b)?;
    if b.len()!=len{return Err(ReaderError::InvalidFormat);}
    Ok(b)
}
fn resolve_index(dir:&Path)->R<(PathBuf,PathBuf)>{
    let base=fs::canonicalize(dir)?;
    let main=base.join("maindb");
    if fs::symlink_metadata(&main).is_ok_and(|m|m.file_type().is_symlink()){
        return Err(ReaderError::Unsupported("symlinked database directory"));
    }
    if fs::metadata(main.join("index.db")).is_ok_and(|m|m.is_file()){
        return Ok((main.join("index.db"),main));
    }
    let idx=base.join("index.db");
    if !fs::metadata(&idx)?.is_file(){return Err(ReaderError::InvalidFormat);}
    Ok((idx,base))
}
fn no_wal(dir:&Path,all_logs:bool)->R<()>{
    if fs::symlink_metadata(dir).is_ok_and(|m|m.file_type().is_symlink()){
        return Err(ReaderError::Unsupported("symlinked WAL directory"));
    }
    let list=match fs::read_dir(dir){Ok(l)=>l,Err(e) if e.kind()==io::ErrorKind::NotFound=>return Ok(()),Err(e)=>return Err(e.into())};
    for e in list{
        let e=e?;let kind=e.file_type()?;if kind.is_dir(){continue;}
        let n=e.file_name();let b=n.as_os_str().as_bytes();
        if !b.ends_with(b".log")||(!all_logs&&!b.starts_with(b"commit-")&&!b.starts_with(b"wal-")){continue;}
        if !kind.is_file(){return Err(ReaderError::Unsupported("nonregular WAL file"));}
        match e.metadata(){Ok(m)=>{if m.len()>0{return Err(ReaderError::RecoveryRequired);}},
            Err(e) if e.kind()==io::ErrorKind::NotFound=>{},Err(e)=>return Err(e.into())}
    }
    Ok(())
}
fn check_format(base:&Path,store:u64)->R<()>{
    let f=match regular_open(&base.join("format.json")){Ok(f)=>f,
        Err(ReaderError::Io(e)) if e.kind()==io::ErrorKind::NotFound=>return Ok(()),Err(e)=>return Err(e)};
    let b=read_bounded(&f,1<<20)?;
    if b.is_empty(){return Ok(());}
    let parsed:serde_json::Value=serde_json::from_slice(&b).map_err(other)?;
    if parsed.is_null(){return Ok(());}
    let obj=parsed.as_object().ok_or(ReaderError::InvalidFormat)?;
    let field=|name:&str|->R<Option<&serde_json::Value>>{
        let mut items=obj.iter().filter(|(k,_)|k.eq_ignore_ascii_case(name));
        let item=items.next().map(|(_,v)|v);
        if items.next().is_some(){return Err(ReaderError::Unsupported("ambiguous case-folded format key"));}
        Ok(item.filter(|v|!v.is_null()))
    };
    let version=match field("version")?{None=>0,Some(v)=>v.as_i64().ok_or(ReaderError::InvalidFormat)?};
    let id=match field("store_id")?{None=>0,Some(v)=>v.as_u64().ok_or(ReaderError::InvalidFormat)?};
    if id==0{return Ok(());}
    if version<5{return Err(ReaderError::InvalidFormat);}
    if store!=0&&id!=store{return Err(ReaderError::StoreMismatch);}
    Ok(())
}
fn scan_segments(owner:&LocalInventoryHandle<bool>,base:&Path,sub:&str)->R<()>{
    let dir=base.join(sub);
    match fs::symlink_metadata(&dir){
        Err(e) if e.kind()==io::ErrorKind::NotFound=>return Ok(()),
        Err(e)=>return Err(e.into()),Ok(m) if !m.is_dir()=>return Err(ReaderError::InvalidFormat),_=>{}
    }
    let d=LocalDirectory::from_canonical_path(dir.as_os_str().as_bytes().to_vec()).map_err(other)?;
    for entry in d.list_complete().map_err(other)?{
        let entry=entry.classify().map_err(other)?;
        if entry.kind()==LocalEntryKind::Directory{continue;}
        let Some(id)=parse_segment_id(entry.raw_name())else{continue;};
        // This owned local boundary only admits regular files. Foreign,
        // symlink/remote providers remain explicit unsupported profiles.
        if entry.kind()!=LocalEntryKind::Regular{return Err(ReaderError::Unsupported("nonregular value-log segment"));}
        let f=entry.open_regular().map_err(other)?;
        let compact=((id&0x7fff_ffff)>>23)==255&&sub=="leaf_vlog";
        with_local_inventory_ref(owner,|r|r.insert(id,f,compact)).map_err(other)?;
    }
    Ok(())
}

#[derive(Clone)]
enum RowValue{Inline(Vec<u8>),Pointer(ReadPtr),Tombstone}
#[derive(Clone)]
struct Row{key:Vec<u8>,value:RowValue}
/// Physical evidence for one checked compact-root leaf, not a synthetic
/// original Go LeafEntry or a portable page identity across snapshots.
#[derive(Clone,Copy,Debug)]
pub(crate) struct LeafLookupProvenance{
    pub(crate) child_index:usize,
    pub(crate) stored_leaf_pointer:ReadPtr,
    pub(crate) page_id:u64,
    pub(crate) page_checksum:u32,
    pub(crate) page_flags:u16,
    pub(crate) row_count:u16,
    pub(crate) checksum_checked:bool,
}
/// Only the actual flags projection is granted to source lowering. Found
/// includes tombstones; Missing is not an error-text or value-nil inference.
#[derive(Clone,Copy,Debug)]
pub(crate) enum EntryFlagsLookup{
    Missing{leaf:LeafLookupProvenance,insertion_slot:usize},
    Found{flags:u8,revision:u64,leaf:LeafLookupProvenance,row:usize},
}

// Exact original packed ValuePtr physical fields, widened exactly as the
// checked source decoder. This hand struct is not a fabricated Go record;
// the compiler bridge separately materializes the actual checked nominal type.
#[derive(Clone,Copy,Debug,PartialEq,Eq)]
pub(crate) struct RawOriginalValuePtr {
    pub(crate) offset:u64,
    pub(crate) length:u32,
    pub(crate) file_id:u32,
}
impl From<ReadPtr> for RawOriginalValuePtr {
    fn from(p:ReadPtr)->Self{Self{offset:p.offset,length:p.length,file_id:p.file_id}}
}
// Private one-use authority issued only by a successful selected-leaf
// lookup. It carries actual physical custody separately from Go ValuePtr.
// No caller may synthesize a witness from numeric pointer fields alone.
#[derive(Debug)]
pub(crate) struct SelectedPointerWitness {
    owner:Arc<()>,key:Vec<u8>,pointer:ReadPtr,leaf:LeafLookupProvenance,
    row:usize,revision:u64,maximum_value_bytes:usize,
}
// Raw selected-leaf outcome for the generated original GetAppend CFG.
// A pointer result does not read or materialize its user value here.
#[derive(Debug)]
pub(crate) enum LeafValueViewLookup {
    Missing{leaf:LeafLookupProvenance,insertion_slot:usize},
    Tombstone{flags:u8,revision:u64,leaf:LeafLookupProvenance,row:usize},
    Inline{bytes:Vec<u8>,flags:u8,revision:u64,appended_direct:bool,value_nil:bool,leaf:LeafLookupProvenance,row:usize},
    Pointer{value_ptr:RawOriginalValuePtr,flags:u8,revision:u64,leaf:LeafLookupProvenance,row:usize,witness:SelectedPointerWitness},
}

// Private post-validation projection. The caller has checked the selected
// root child, physical leaf and strictly ordered key interval. This takes no
// Reader or VLog owner and cannot fetch or materialize a user value.
fn project_checked_leaf_entry_flags(rows:&[LeafEntry<'_>],key:&[u8],leaf:LeafLookupProvenance)->EntryFlagsLookup{
    match rows.binary_search_by(|r|r.key.as_slice().cmp(key)){
        Ok(row)=>EntryFlagsLookup::Found{flags:rows[row].flags,revision:rows[row].revision,leaf,row},
        Err(insertion_slot)=>EntryFlagsLookup::Missing{leaf,insertion_slot},
    }
}
// Pure projection of already-validated selected leaf rows. The only
// memory copied here is selected inline bytes or the matched pointer key.
// No Reader/VLog owner is supplied, so this cannot fetch a pointer value.
fn project_checked_leaf_value_view(rows:&[LeafEntry<'_>],key:&[u8],leaf:LeafLookupProvenance,
    owner:&Arc<()>,maximum_value_bytes:usize)->R<LeafValueViewLookup>{
            match rows.binary_search_by(|r|r.key.as_slice().cmp(key)){
                Err(insertion_slot)=>Ok(LeafValueViewLookup::Missing{leaf,insertion_slot}),
                Ok(row)=>{
                    let entry=&rows[row];let flags=entry.flags;let revision=entry.revision;
                    match &entry.value{
                        LeafValue::Tombstone=>Ok(LeafValueViewLookup::Tombstone{flags,revision,leaf,row}),
                        LeafValue::Inline(value)=>{
                            if value.len()>maximum_value_bytes{return Err(ReaderError::Unsupported("inline selected value budget"));}
                            // The checked source invokes the lower lookup with
                            // appendDirect=true and literal nil destination.
                            // The compiler owns Go nil-spread/capacity, not Vec.
                            Ok(LeafValueViewLookup::Inline{bytes:value.to_vec(),flags,revision,
                                appended_direct:true,value_nil:value.is_empty(),leaf,row})
                        },
                        LeafValue::Pointer(pointer)=>{
                            let pointer=*pointer;let value_ptr=RawOriginalValuePtr::from(pointer);
                            let witness=SelectedPointerWitness{owner:Arc::clone(owner),
                                key:entry.key.clone(),pointer,leaf,row,revision,maximum_value_bytes};
                            Ok(LeafValueViewLookup::Pointer{value_ptr,flags,revision,leaf,row,witness})
                        },
                    }
                },
            }
}
pub(crate) struct Reader {
    lock:Option<SharedLock>,index_file:Option<File>,owner:LocalInventoryHandle<bool>,
    opts:OpenOptions,children:Vec<Child>,frontiers:BTreeMap<u32,u64>,closed:bool,
    selected_pointer_owner:Arc<()>,
    #[cfg(test)] read_trace:Mutex<Vec<ReadPtr>>,
}
impl Reader{
    pub(crate) fn open(dir:&Path,opts:OpenOptions)->R<Self>{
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
        check_format(&base,checked.selected.store)?;
        let children=decode_children(&index,checked.selected,opts.max_key_bytes).map_err(ReaderError::Layout)?;
        if children.first().is_none_or(|c|!c.key.is_empty()){
            return Err(ReaderError::Unsupported("compact internal root without first empty separator"));
        }
        if children.iter().any(|c|!checked.frontiers.contains_key(&c.pointer.file_id)
            ||((c.pointer.file_id&0x7fffffff)>>23)!=255){
            return Err(ReaderError::InvalidFormat);
        }
        Ok(Self{lock:Some(lock),index_file:Some(index_file),owner,opts,children,frontiers:checked.frontiers,closed:false,selected_pointer_owner:Arc::new(()),
            #[cfg(test)] read_trace:Mutex::new(Vec::new())})
    }
    fn check(&self)->R<()>{if self.closed{Err(ReaderError::Closed)}else{Ok(())}}
    fn read(&self,p:ReadPtr)->R<Vec<u8>>{
        self.check()?;
        #[cfg(test)] self.read_trace.lock().map_err(other)?.push(p);
        let max_rec=i64::try_from(self.opts.max_record_bytes).map_err(other)?;
        let frontier=*self.frontiers.get(&p.file_id).ok_or(ReaderError::InvalidFormat)?;
        read_owned_before(&self.owner,p,self.opts.verify_checksums,max_rec,i64::MAX as u64,
            self.opts.max_record_bytes,self.opts.max_decoded_bytes,frontier).map_err(other)
    }
    fn check_leaf_rows(&self,i:usize,rows:&[LeafEntry<'_>])->R<()>{
        let child=self.children.get(i).ok_or(ReaderError::InvalidFormat)?;
        let first=rows.first().ok_or(ReaderError::InvalidFormat)?;
        if first.key<child.key||self.children.get(i+1).is_some_and(|n|rows.last().unwrap().key>=n.key)
            ||rows.windows(2).any(|x|x[0].key>=x[1].key){return Err(ReaderError::InvalidFormat);}
        if rows.iter().any(|r|matches!(r.value,LeafValue::Inline(v) if v.len()>self.opts.max_decoded_bytes)
            ||matches!(r.value,LeafValue::Pointer(p) if !self.frontiers.contains_key(&p.file_id)
                ||((p.file_id&0x7fffffff)>>23)==255)){
            return Err(ReaderError::Unsupported("inline budget or stored value segment not in selected closure"));
        }
        Ok(())
    }
    fn load_leaf(&self,i:usize)->R<Vec<Row>>{
        let child=self.children.get(i).ok_or(ReaderError::InvalidFormat)?;
        let page=self.read(child.pointer)?;
        let (_,rows)=decode_leaf(&page,self.opts.verify_checksums,self.opts.max_key_bytes).map_err(other)?;
        self.check_leaf_rows(i,&rows)?;
        Ok(rows.into_iter().map(|r|Row{key:r.key,value:match r.value{
            LeafValue::Inline(v)=>RowValue::Inline(v.to_vec()),LeafValue::Pointer(p)=>RowValue::Pointer(p),LeafValue::Tombstone=>RowValue::Tombstone}}).collect())
    }
    /// Checked original leaf-entry Flags projection. Missing is emitted only
    /// after a successful search in the actual selected compact-root child.
    /// The decoded row's raw flags and revision are preserved; no value copy
    /// or user ValuePtr read is performed here.
    pub(crate) fn lookup_entry_flags(&self,key:&[u8])->R<EntryFlagsLookup>{
        self.with_checked_leaf_rows(key,|rows,leaf|Ok(project_checked_leaf_entry_flags(rows,key,leaf)))
    }
    // Same checked compact child and leaf interval as Has. The HRTB
    // prevents the selected leaf's borrowed inline data from escaping.
    fn with_checked_leaf_rows<T>(&self,key:&[u8],project:impl for<'a> FnOnce(&[LeafEntry<'a>],LeafLookupProvenance)->R<T>)->R<T>{
        self.check()?;
        let i=self.child_index(key);
        let child=self.children.get(i).ok_or(ReaderError::InvalidFormat)?;
        let page=self.read(child.pointer)?;
        let (header,rows)=decode_leaf(&page,self.opts.verify_checksums,self.opts.max_key_bytes).map_err(other)?;
        self.check_leaf_rows(i,&rows)?;
        let leaf=LeafLookupProvenance{child_index:i,stored_leaf_pointer:child.pointer,
            page_id:header.page_id,page_checksum:header.checksum,page_flags:header.flags,
            row_count:header.count,checksum_checked:self.opts.verify_checksums};
        project(&rows,leaf)
    }
    // The existing checked selected compact-leaf decode is shared with
    // Has/Get. In the pointer case only raw fields and the owned witness
    // leave the leaf closure; user value bytes are explicitly not fetched.
    pub(crate) fn lookup_leaf_value_view(&self,key:&[u8],maximum_value_bytes:usize)->R<LeafValueViewLookup>{
        if maximum_value_bytes==0||maximum_value_bytes>self.opts.max_decoded_bytes{
            return Err(ReaderError::Unsupported("explicit selected value budget"));
        }
        self.with_checked_leaf_rows(key,|rows,leaf|
            project_checked_leaf_value_view(rows,key,leaf,&self.selected_pointer_owner,maximum_value_bytes))
    }
    // The generated original pointer arm must forward the exact original
    // key, nominal ValuePtr and sole consumed witness from the same lookup.
    // This is not an arbitrary raw pointer API. Closed, mismatched owner,
    // key, pointer or bound fails before any selected value request.
    pub(crate) fn append_pointer_value_for_key_raw(&self,key:&[u8],value_ptr:RawOriginalValuePtr,
        witness:SelectedPointerWitness,maximum_value_bytes:usize)->R<Vec<u8>>{
        self.check()?;
        if maximum_value_bytes==0||maximum_value_bytes>self.opts.max_decoded_bytes
            ||maximum_value_bytes!=witness.maximum_value_bytes
            ||!Arc::ptr_eq(&self.selected_pointer_owner,&witness.owner)
            ||key!=witness.key.as_slice()||value_ptr!=RawOriginalValuePtr::from(witness.pointer){
            return Err(ReaderError::Unsupported("selected pointer witness mismatch"));
        }
        let child=self.children.get(witness.leaf.child_index).ok_or(ReaderError::InvalidFormat)?;
        if RawOriginalValuePtr::from(child.pointer)!=RawOriginalValuePtr::from(witness.leaf.stored_leaf_pointer)
            ||witness.leaf.child_index!=self.child_index(key)||witness.row>=usize::from(witness.leaf.row_count)
            ||witness.leaf.checksum_checked!=self.opts.verify_checksums{
            return Err(ReaderError::Unsupported("selected pointer leaf custody mismatch"));
        }
        // Revision is retained as actual selection evidence; source discards
        // that tuple slot. No synthetic revision comparison is claimed.
        let _actual_selected_revision=witness.revision;
        let bytes=self.read_bounded_selected_value(witness.pointer,maximum_value_bytes)?;
        if bytes.len()>maximum_value_bytes{return Err(ReaderError::Unsupported("decoded selected value budget"));}
        Ok(bytes)
    }
    fn read_bounded_selected_value(&self,p:ReadPtr,maximum_value_bytes:usize)->R<Vec<u8>>{
        self.check()?;
        #[cfg(test)] self.read_trace.lock().map_err(other)?.push(p);
        let max_rec=i64::try_from(self.opts.max_record_bytes).map_err(other)?;
        let frontier=*self.frontiers.get(&p.file_id).ok_or(ReaderError::InvalidFormat)?;
        read_owned_value_before(&self.owner,p,self.opts.verify_checksums,max_rec,i64::MAX as u64,
            self.opts.max_record_bytes,self.opts.max_decoded_bytes,frontier,maximum_value_bytes).map_err(other)
    }
    fn child_index(&self,key:&[u8])->usize{
        self.children.partition_point(|c|c.key.as_slice()<=key).saturating_sub(1)
    }
    fn value(&self,v:&RowValue)->R<Vec<u8>>{
        match v{RowValue::Inline(x)=>Ok(x.clone()),RowValue::Pointer(p)=>self.read(*p),
            RowValue::Tombstone=>Err(ReaderError::InvalidFormat)}
    }
    pub(crate) fn iterator(&self,start:Option<&[u8]>,end:Option<&[u8]>)->R<Iter<'_>>{
        Ok(Iter{reader:self,core:self.cursor_core(start,end,false)?})
    }
    pub(crate) fn reverse_iterator(&self,start:Option<&[u8]>,end:Option<&[u8]>)->R<Iter<'_>>{
        Ok(Iter{reader:self,core:self.cursor_core(start,end,true)?})
    }
    // A checked derived resource can own this state without a Rust Reader borrow.
    // It must supply the same live parent identity for every stateful operation.
    pub(crate) fn cursor_core(&self,start:Option<&[u8]>,end:Option<&[u8]>,reverse:bool)->R<CursorCore>{
        self.check()?;
        let first=start.map_or(0,|k|self.child_index(k));
        let last=end.map_or(self.children.len(),|k|self.children.partition_point(|c|c.key.as_slice()<k));
        let empty=first>=last||start.zip(end).is_some_and(|(s,e)|s>=e);
        let mut iter=CursorCore{start:start.map(<[u8]>::to_vec),end:end.map(<[u8]>::to_vec),
            first,last,next_child:if reverse{last}else{first},reverse,rows:Vec::new(),pos:0,current:None,
            closed:false,error:None,done:empty};
        iter.advance(self);Ok(iter)
    }
    pub(crate) fn close(&mut self)->R<()>{
        if self.closed{return Ok(());}
        self.closed=true;
        let a=with_local_inventory_ref(&self.owner,|r|r.retire()).map_err(other);
        drop(self.index_file.take());
        let b=self.lock.take().map(|mut l|l.close()).unwrap_or(Ok(()));
        self.children.clear();self.frontiers.clear();a.and(b)
    }
}
impl Drop for Reader{fn drop(&mut self){let _=self.close();}}

pub(crate) struct CursorCore{
    start:Option<Vec<u8>>,end:Option<Vec<u8>>,
    first:usize,last:usize,next_child:usize,reverse:bool,rows:Vec<Row>,pos:usize,
    current:Option<Row>,closed:bool,error:Option<ReaderError>,done:bool,
}
impl CursorCore{
    fn advance(&mut self,reader:&Reader){
        self.current=None;
        if self.closed||self.error.is_some()||self.done{return;}
        loop{
            if self.pos<self.rows.len(){
                let i=if self.reverse{self.rows.len()-1-self.pos}else{self.pos};
                self.pos+=1;let row=&self.rows[i];
                if matches!(row.value,RowValue::Tombstone){continue;}
                if self.start.as_ref().is_some_and(|s|&row.key<s)||self.end.as_ref().is_some_and(|e|&row.key>=e){continue;}
                self.current=Some(row.clone());return;
            }
            let i=if self.reverse{
                if self.next_child<=self.first{self.done=true;return;}
                self.next_child-=1;self.next_child
            }else{
                if self.next_child>=self.last{self.done=true;return;}
                let i=self.next_child;self.next_child+=1;i
            };
            match reader.load_leaf(i){Ok(rows)=>{self.rows=rows;self.pos=0;},Err(e)=>{self.error=Some(e);return;}}
        }
    }
    /// Source-backed bounded half-open-domain seek over the same selected
    /// compact root and physical leaf rows. A nil reverse target means the
    /// rightmost row below end, not an empty-byte key. The generated
    /// boundary still owns validity/nil-owner and borrowed-view policy.
    pub(crate) fn seek(&mut self,reader:&Reader,key:Option<&[u8]>)->R<()>{
        if self.closed{return Err(ReaderError::Closed);}
        if self.first>=self.last||self.start.as_ref().zip(self.end.as_ref()).is_some_and(|(a,b)|a>=b){
            return Ok(()); // Original emptyDomain explicitly leaves cursor unchanged.
        }
        reader.check()?;
        let target=if self.reverse{
            match key{
                None=>None,
                Some(k) if self.end.as_ref().is_some_and(|e|k>=e.as_slice())=>None,
                Some(k)=>Some(k.to_vec()),
            }
        }else{
            match (key,self.start.as_deref()){
                (None,s)=>s.map(<[u8]>::to_vec),
                (Some(k),Some(s)) if k<s=>Some(s.to_vec()),
                (Some(k),_)=>Some(k.to_vec()),
            }
        };
        self.current=None;self.rows.clear();self.pos=0;self.error=None;self.done=false;
        if self.reverse{
            if target.as_ref().zip(self.start.as_ref()).is_some_and(|(k,s)|k<s){
                self.done=true;return Ok(());
            }
            self.next_child=target.as_ref().map_or(self.last,|k|reader.child_index(k).saturating_add(1).min(self.last));
        }else{
            if target.as_ref().zip(self.end.as_ref()).is_some_and(|(k,e)|k>=e){
                self.done=true;return Ok(());
            }
            self.next_child=target.as_ref().map_or(self.first,|k|reader.child_index(k).max(self.first));
        }
        loop{
            self.advance(reader);
            let Some(row)=self.current.as_ref()else{return Ok(());};
            let satisfies=target.as_ref().is_none_or(|k|if self.reverse{&row.key<=k}else{&row.key>=k});
            if satisfies{return Ok(());}
        }
    }
    pub(crate) fn valid(&self)->bool{!self.closed&&self.error.is_none()&&self.current.is_some()}
    pub(crate) fn next(&mut self,reader:&Reader){self.advance(reader);}
    pub(crate) fn key(&self)->R<&[u8]>{self.current.as_ref().map(|r|r.key.as_slice()).ok_or(ReaderError::InvalidFormat)}
    pub(crate) fn key_copy(&self)->R<Vec<u8>>{Ok(self.key()?.to_vec())}
    pub(crate) fn value_copy(&self,reader:&Reader)->R<Vec<u8>>{
        reader.value(&self.current.as_ref().ok_or(ReaderError::InvalidFormat)?.value)
    }
    pub(crate) fn error(&self)->Option<&ReaderError>{self.error.as_ref()}
    pub(crate) fn close(&mut self)->R<()>{self.closed=true;self.rows.clear();self.current=None;Ok(())}
}

// Retains the original standalone borrowing facade. A generated opaque
// resource bridge uses CursorCore only inside its parent/child owner scopes.
pub(crate) struct Iter<'a>{reader:&'a Reader,core:CursorCore}
impl Iter<'_>{
    pub(crate) fn valid(&self)->bool{self.core.valid()}
    pub(crate) fn next(&mut self){self.core.next(self.reader)}
    pub(crate) fn key(&self)->R<&[u8]>{self.core.key()}
    pub(crate) fn key_copy(&self)->R<Vec<u8>>{self.core.key_copy()}
    pub(crate) fn value_copy(&self)->R<Vec<u8>>{self.core.value_copy(self.reader)}
    pub(crate) fn error(&self)->Option<&ReaderError>{self.core.error()}
    pub(crate) fn close(&mut self)->R<()>{self.core.close()}
}

#[cfg(test)]
mod public_reader_tests{
    use super::*;
    struct TestDir(PathBuf);
    impl TestDir{
        fn new(tag:&str)->Self{
            let p=std::env::temp_dir().join(format!("rg-public-reader-{}-{tag}",std::process::id()));
            fs::create_dir(&p).unwrap();Self(p)
        }
    }
    impl Drop for TestDir{fn drop(&mut self){let _=fs::remove_dir_all(&self.0);}}

    // Neutral checked-row projection controls only; not a stored database
    // fixture or original-source/ABI proof. No filesystem/VLog owner exists.
    #[test]fn entry_flags_projection_never_reads_values_and_distinguishes_missing(){
        let leaf_ptr=ReadPtr{offset:91,length:23,file_id:7};
        let leaf=LeafLookupProvenance{child_index:3,stored_leaf_pointer:leaf_ptr,
            page_id:21,page_checksum:108,page_flags:0xf044,row_count:5,checksum_checked:true};
        let unreachable_value=ReadPtr{offset:u64::MAX,length:u32::MAX,file_id:99};
        let rows=[
            LeafEntry{key:b"a".to_vec(),value:LeafValue::Inline(&[]),flags:0,revision:9},
            LeafEntry{key:b"c".to_vec(),value:LeafValue::Pointer(unreachable_value),flags:1,revision:11},
            LeafEntry{key:b"f".to_vec(),value:LeafValue::Tombstone,flags:2,revision:17},
            LeafEntry{key:b"h".to_vec(),value:LeafValue::Tombstone,flags:3,revision:19},
            LeafEntry{key:b"k".to_vec(),value:LeafValue::Inline(b"x"),flags:0,revision:22},
        ];
        let assert_provenance=|p:LeafLookupProvenance|{
            assert_eq!(p.child_index,3);assert_eq!(p.stored_leaf_pointer.offset,91);
            assert_eq!(p.stored_leaf_pointer.length,23);assert_eq!(p.stored_leaf_pointer.file_id,7);
            assert_eq!((p.page_id,p.page_checksum,p.page_flags,p.row_count,p.checksum_checked),(21,108,0xf044,5,true));
        };
        for (key,want_flags,want_revision,want_row) in [
            (&b"a"[..],0,9,0),(&b"c"[..],1,11,1),(&b"f"[..],2,17,2),(&b"h"[..],3,19,3),(&b"k"[..],0,22,4),
        ]{
            match project_checked_leaf_entry_flags(&rows,key,leaf){
                EntryFlagsLookup::Found{flags,revision,leaf,row}=>{
                    assert_eq!((flags,revision,row),(want_flags,want_revision,want_row));assert_provenance(leaf);
                }
                EntryFlagsLookup::Missing{..}=>panic!("present row collapsed to missing"),
            }
        }
        for (key,want_slot) in [(&b""[..],0),(&b"b"[..],1),(&b"d"[..],2),(&b"g"[..],3),(&b"j"[..],4),(&b"z"[..],5)]{
            match project_checked_leaf_entry_flags(&rows,key,leaf){
                EntryFlagsLookup::Missing{leaf,insertion_slot}=>{
                    assert_eq!(insertion_slot,want_slot);assert_provenance(leaf);
                }
                EntryFlagsLookup::Found{..}=>panic!("missing row fabricated as present"),
            }
        }
    }

    // New physical user-root provider observation, not a rerun of the old
    // native program or Rust observer. The host supplies a frozen DB copy only
    // and checks its exact file bytes before/after this named ignored test.
    #[test]
    #[ignore = "requires the exact externally frozen original DB fixture"]
    fn actual_entry_flags_lookup_reads_only_selected_leaf_record(){
        let path=std::env::var_os("RG_PROJECTED_HAS_FIXTURE_DB").expect("exact frozen DB path required");
        for verify_checksums in [false,true]{
            let mut reader=Reader::open(Path::new(&path),OpenOptions{verify_checksums,..OpenOptions::default()})
                .expect("actual admitted frozen DB");
            // Expected categories come from the pinned original writer's
            // threshold/key cases and Delete calls, not prior raw row pins.
            // Actual physical observation must agree or this test fails.
            for (key,expected_flags) in [
                (&b"alpha/0000"[..],Some(0u8)),(&b"alpha/0001"[..],Some(1)),
                (&b"alpha/0002"[..],Some(1)),(&b"alpha/0003"[..],Some(0)),
                (&b"alpha/0005"[..],None),(&b"alpha/9999"[..],None),(&b""[..],None),
                (&b"beta/0042"[..],None),
            ]{
                reader.read_trace.lock().unwrap().clear();
                let observed=reader.lookup_entry_flags(key).expect("checked live or missing row");
                let reads=std::mem::take(&mut*reader.read_trace.lock().unwrap());
                assert_eq!(reads.len(),1,"lookup must issue exactly one owned leaf record read");
                let read=reads[0];
                assert_eq!((read.file_id&0x7fffffff)>>23,255,"lookup must not read a user value segment");
                let leaf=match observed{
                    EntryFlagsLookup::Found{flags,revision,leaf,row}=>{
                        assert_eq!(expected_flags,Some(flags&3));
                        assert!(row<usize::from(leaf.row_count));
                        println!("lookup_flags checksum={} key={:?} flags={} revision={} row={} page={} child={}",
                            verify_checksums,key,flags,revision,row,leaf.page_id,leaf.child_index);
                        leaf
                    }
                    EntryFlagsLookup::Missing{leaf,insertion_slot}=>{
                        assert_eq!(expected_flags,None);
                        assert!(insertion_slot<=usize::from(leaf.row_count));
                        println!("lookup_missing checksum={} key={:?} slot={} page={} child={}",
                            verify_checksums,key,insertion_slot,leaf.page_id,leaf.child_index);
                        leaf
                    }
                };
                assert_eq!((read.offset,read.length,read.file_id),
                    (leaf.stored_leaf_pointer.offset,leaf.stored_leaf_pointer.length,leaf.stored_leaf_pointer.file_id));
                assert_eq!(leaf.checksum_checked,verify_checksums);
                assert_eq!(leaf.page_flags,0xf044);
            }
            reader.close().expect("close frozen DB owner");
            reader.read_trace.lock().unwrap().clear();
            assert!(matches!(reader.lookup_entry_flags(b"alpha/0000"),Err(ReaderError::Closed)));
            assert!(reader.read_trace.lock().unwrap().is_empty(),"retired reader must not request a leaf or value read");
        }
    }
    // Neutral post-validation source-shape control only: no actual storage
    // owner or VLog reader is supplied, and raw tombstone flags stay present.
    #[test]fn selected_leaf_view_projection_preserves_raw_six_slot_roles(){
        let owner=Arc::new(());let leaf=LeafLookupProvenance{child_index:3,
            stored_leaf_pointer:ReadPtr{offset:91,length:23,file_id:7},page_id:21,page_checksum:108,
            page_flags:0xf044,row_count:5,checksum_checked:true};
        let pointer=ReadPtr{offset:0x12345678,length:0x40000055,file_id:0x80000001};
        let rows=[
            LeafEntry{key:b"a".to_vec(),value:LeafValue::Inline(&[]),flags:8,revision:9},
            LeafEntry{key:b"c".to_vec(),value:LeafValue::Pointer(pointer),flags:1,revision:11},
            LeafEntry{key:b"f".to_vec(),value:LeafValue::Tombstone,flags:2,revision:17},
            LeafEntry{key:b"h".to_vec(),value:LeafValue::Tombstone,flags:3,revision:19},
            LeafEntry{key:b"k".to_vec(),value:LeafValue::Inline(b"xy"),flags:0,revision:22},
        ];
        let get=|k:&[u8],max|project_checked_leaf_value_view(&rows,k,leaf,&owner,max);
        match get(b"a",1).unwrap(){
            LeafValueViewLookup::Inline{bytes,flags,revision,appended_direct,value_nil,row,..}=>
                assert!(bytes.is_empty()&&flags==8&&revision==9&&appended_direct&&value_nil&&row==0),
            _=>panic!("different selected empty inline tuple role"),
        }
        match get(b"k",2).unwrap(){
            LeafValueViewLookup::Inline{bytes,flags,revision,appended_direct,value_nil,row,..}=>
                assert!(bytes.as_slice()==b"xy"&&flags==0&&revision==22&&appended_direct&&!value_nil&&row==4),
            _=>panic!("different selected live inline tuple role"),
        }
        assert!(matches!(get(b"k",1),Err(ReaderError::Unsupported(_))));
        for (key,flags,revision,row) in [(&b"f"[..],2,17,2),(&b"h"[..],3,19,3)]{
            match get(key,1).unwrap(){
                LeafValueViewLookup::Tombstone{flags:f,revision:r,row:i,..}=>assert_eq!((f,r,i),(flags,revision,row)),
                _=>panic!("stored raw tombstone collapsed to missing/pointer"),
            }
        }
        match get(b"c",1).unwrap(){
            LeafValueViewLookup::Pointer{value_ptr,flags,revision,row,witness,..}=>{
                assert_eq!(value_ptr,RawOriginalValuePtr{offset:0x12345678,length:0x40000055,file_id:0x80000001});
                assert_eq!((flags,revision,row),(1,11,1));
                assert!(Arc::ptr_eq(&owner,&witness.owner));assert_eq!(witness.key.as_slice(),b"c");
                assert_eq!(RawOriginalValuePtr::from(witness.pointer),value_ptr);assert_eq!(witness.maximum_value_bytes,1);
            },
            _=>panic!("different selected packed pointer fields"),
        }
        assert!(matches!(get(b"b",1).unwrap(),LeafValueViewLookup::Missing{insertion_slot:1,..}));
    }
    // New distinct actual physical pointer-split qualification. The host
    // supplies only the frozen DB and externally compares raw value digests;
    // never rerun the old Has/Get provider tests or original app for this.
    #[test]
    #[ignore = "requires exact externally frozen original DB fixture"]
    fn actual_leaf_view_and_selected_pointer_witness_reads_are_separate(){
        use sha2::{Digest,Sha256};
        let path=std::env::var_os("RG_PROJECTED_GETAPPEND_FIXTURE_DB").expect("exact frozen DB");
        let max=65536;let tuple=|p:ReadPtr|(p.offset,p.length,p.file_id);
        for verify_checksums in [false,true]{
            let mut reader=Reader::open(Path::new(&path),OpenOptions{verify_checksums,..OpenOptions::default()}).expect("actual admitted frozen DB");
            for (key,want) in [(b"alpha/0000".as_slice(),"inline"),(b"alpha/0001".as_slice(),"pointer"),
                (b"alpha/0002".as_slice(),"pointer"),(b"alpha/0003".as_slice(),"empty"),(b"alpha/0005".as_slice(),"missing")]{
                reader.read_trace.lock().unwrap().clear();
                let row=reader.lookup_leaf_value_view(key,max).expect("checked actual selected leaf view");
                let leaf_reads=std::mem::take(&mut *reader.read_trace.lock().unwrap());
                assert_eq!(leaf_reads.len(),1,"selected lookup must not read user value");
                assert_eq!((leaf_reads[0].file_id&0x7fff_ffff)>>23,255);
                let key_hex=key.iter().map(|x|format!("{:02x}",x)).collect::<String>();
                match row{
                    LeafValueViewLookup::Inline{bytes,flags,revision,appended_direct,value_nil,leaf,row}=>{
                        assert_eq!((flags&3,appended_direct,value_nil),(0,true,bytes.is_empty()));
                        assert_eq!(want,if bytes.is_empty(){"empty"}else{"inline"});
                        assert_eq!(tuple(leaf_reads[0]),tuple(leaf.stored_leaf_pointer));
                        println!("lookup_view checksum={} key_hex={} kind={} flags={} revision={} row={} page={} len={} sha256={:x} leaf_reads=1 value_reads=0",
                            verify_checksums,key_hex,want,flags,revision,row,leaf.page_id,bytes.len(),Sha256::digest(&bytes));
                    }
                    LeafValueViewLookup::Pointer{value_ptr,flags,revision,leaf,row,witness}=>{
                        assert_eq!((want,flags&3),("pointer",1));assert_eq!(tuple(leaf_reads[0]),tuple(leaf.stored_leaf_pointer));
                        assert_eq!(value_ptr,RawOriginalValuePtr::from(witness.pointer));
                        let bytes=reader.append_pointer_value_for_key_raw(key,value_ptr,witness,max).expect("exact one selected pointer value read");
                        let reads=std::mem::take(&mut *reader.read_trace.lock().unwrap());
                        assert_eq!(reads.len(),1);assert_eq!(RawOriginalValuePtr::from(reads[0]),value_ptr);
                        assert_ne!((reads[0].file_id&0x7fff_ffff)>>23,255);
                        println!("lookup_view checksum={} key_hex={} kind=pointer flags={} revision={} row={} page={} len={} sha256={:x} leaf_reads=1 value_reads=1 offset={} length={} file_id={}",
                            verify_checksums,key_hex,flags,revision,row,leaf.page_id,bytes.len(),Sha256::digest(&bytes),
                            value_ptr.offset,value_ptr.length,value_ptr.file_id);
                    }
                    LeafValueViewLookup::Missing{leaf,insertion_slot}=>{
                        assert_eq!(want,"missing");assert!(insertion_slot<=usize::from(leaf.row_count));
                        assert_eq!(tuple(leaf_reads[0]),tuple(leaf.stored_leaf_pointer));
                        println!("lookup_view_missing checksum={} key_hex={} page={} leaf_reads=1 value_reads=0",verify_checksums,key_hex,leaf.page_id);
                    }
                    LeafValueViewLookup::Tombstone{..}=>panic!("no actual stored tombstone established on this frozen public user root"),
                }
                assert!(reader.read_trace.lock().unwrap().is_empty());
            }
            let key=b"alpha/0001";
            let get=|r:&Reader|match r.lookup_leaf_value_view(key,max).unwrap(){
                LeafValueViewLookup::Pointer{value_ptr,witness,..}=>(value_ptr,witness),
                _=>panic!("expected actual selected physical pointer"),
            };
            for role in ["wrong-key","wrong-pointer","wrong-budget"]{
                let (ptr,witness)=get(&reader);reader.read_trace.lock().unwrap().clear();
                let result=match role{
                    "wrong-key"=>reader.append_pointer_value_for_key_raw(b"alpha/0002",ptr,witness,max),
                    "wrong-pointer"=>reader.append_pointer_value_for_key_raw(key,RawOriginalValuePtr{offset:ptr.offset.wrapping_add(1),..ptr},witness,max),
                    _=>reader.append_pointer_value_for_key_raw(key,ptr,witness,max-1),
                };
                assert!(matches!(result,Err(ReaderError::Unsupported(_))));
                assert!(reader.read_trace.lock().unwrap().is_empty(),"invalid witness must refuse before value record request");
                println!("lookup_witness_refused checksum={} role={} value_reads=0",verify_checksums,role);
            }
            let (ptr_closed,w_closed)=get(&reader);let (ptr_foreign,w_foreign)=get(&reader);
            reader.close().unwrap();reader.read_trace.lock().unwrap().clear();
            assert!(matches!(reader.append_pointer_value_for_key_raw(key,ptr_closed,w_closed,max),Err(ReaderError::Closed)));
            assert!(reader.read_trace.lock().unwrap().is_empty());
            println!("lookup_witness_refused checksum={} role=closed value_reads=0",verify_checksums);
            // Same frozen physical root reopened under a different logical
            // Reader identity still cannot consume the previous witness.
            let mut other=Reader::open(Path::new(&path),OpenOptions{verify_checksums,..OpenOptions::default()}).expect("independent same frozen DB owner after close");
            assert!(matches!(other.append_pointer_value_for_key_raw(key,ptr_foreign,w_foreign,max),Err(ReaderError::Unsupported(_))));
            assert!(other.read_trace.lock().unwrap().is_empty());
            println!("lookup_witness_refused checksum={} role=foreign-owner value_reads=0",verify_checksums);
            other.close().unwrap();
        }
    }
    #[test]fn actual_shared_lock_and_process_registry(){
        let d=TestDir::new("lock");let path=d.0.join("LOCK");fs::write(&path,b"pid=7\n").unwrap();
        let external=File::open(&path).unwrap();File::try_lock(&external).unwrap();
        assert!(matches!(SharedLock::acquire(path.clone()),Err(ReaderError::Locked)));
        File::unlock(&external).unwrap();
        let mut lock=SharedLock::acquire(path.clone()).unwrap();
        assert!(matches!(SharedLock::acquire(path.clone()),Err(ReaderError::Locked)));
        let alias=d.0.join("same-inode");fs::hard_link(&path,&alias).unwrap();
        assert!(matches!(SharedLock::acquire(alias),Err(ReaderError::Locked)));
        assert!(matches!(File::try_lock(&external),Err(TryLockError::WouldBlock)));
        lock.close().unwrap();File::try_lock(&external).unwrap();File::unlock(&external).unwrap();
        assert_eq!(fs::read(path).unwrap(),b"pid=7\n");
    }
    #[test]fn format_and_wal_checks(){
        let d=TestDir::new("format");
        fs::write(d.0.join("format.json"),br#"{"version":5,"store_id":123,"other":{} }"#).unwrap();
        assert!(check_format(&d.0,123).is_ok());
        assert!(matches!(check_format(&d.0,124),Err(ReaderError::StoreMismatch)));
        fs::write(d.0.join("format.json"),br#"{"version":4,"store_id":123}"#).unwrap();
        assert!(matches!(check_format(&d.0,123),Err(ReaderError::InvalidFormat)));
        fs::write(d.0.join("format.json"),b"not JSON").unwrap();assert!(check_format(&d.0,123).is_err());
        fs::write(d.0.join("wal-a.log"),b"").unwrap();assert!(no_wal(&d.0,false).is_ok());
        fs::write(d.0.join("wal-a.log"),b"record").unwrap();
        assert!(matches!(no_wal(&d.0,false),Err(ReaderError::RecoveryRequired)));
    }
}
