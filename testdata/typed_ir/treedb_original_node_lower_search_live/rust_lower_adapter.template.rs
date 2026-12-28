// Fresh original lower search witness on one independently decoded actual leaf.
// The binary loop root and metadata body are generated. Only explicit
// selected caller primitives and final selected block scan are handwritten.
use crate::go_memory::{Ptr,Slice};
use crate::go_memory_types::Record_9 as Node;
use crate::go_root_cut_abi::{RootCutError,RootCuts};
use sha2::{Digest,Sha256};
use std::cell::{Cell,RefCell};

thread_local!{
    static LIVE:RefCell<Option<Ptr<Node>>>=RefCell::new(None);
    static KEYS:RefCell<Vec<Vec<u8>>>=RefCell::new(Vec::new());
    static QUERY:RefCell<Option<Slice<u8>>>=RefCell::new(None);
    static COUNTS:Cell<[usize;10]>=Cell::new([0;10]);
}
fn add(i:usize){COUNTS.with(|c|{let mut q=c.get();q[i]+=1;c.set(q)})}
fn read16(data:&Slice<u8>,offset:i64)->u16{
    assert!(offset>=0&&offset.checked_add(1).unwrap()<data.len());
    u16::from_le_bytes([data.get(offset),data.get(offset+1)])
}
fn require_live(receiver:&Ptr<Node>){
    LIVE.with(|slot|{let q=slot.borrow();assert!(receiver.same(q.as_ref().expect("selected live Node")));});
}
fn require_data(data:&Slice<u8>){
    LIVE.with(|slot|{
        let q=slot.borrow();let state=q.as_ref().expect("selected live Node").deref_place().load();
        let actual=state.f_0_g_data;
        assert!(!data.is_nil()&&data.len()>0&&data.len()==actual.len()&&data.cap()==actual.cap());
        assert!(data.index_place(0).address().same(&actual.index_place(0).address()));
        assert_eq!(data.to_vec(),actual.to_vec());
    });
}
fn require_query(key:&Slice<u8>){
    QUERY.with(|q|{
        let state=q.borrow();let actual=state.as_ref().expect("actual active caller query");
        assert_eq!((key.is_nil(),key.len(),key.cap(),key.to_vec()),(actual.is_nil(),actual.len(),actual.cap(),actual.to_vec()));
        if key.len()>0{assert!(key.index_place(0).address().same(&actual.index_place(0).address()));}
    });
}
fn require_restart_key(key:&Slice<u8>){
    assert!(!key.is_nil()&&key.len()>0);
    LIVE.with(|slot|{
        let state=slot.borrow();let q=state.as_ref().expect("selected live Node").deref_place().load();
        let data=q.f_0_g_data;let count=q.f_1_g_count;assert_eq!(count,160);
        let mut matches=0;
        for index in (0..count).step_by(16){
            let start=i64::from(read16(&data,16+i64::from(index)*2));
            let end=i64::from(read16(&data,16+i64::from(index+1)*2));
            assert!(q.f_18_g_leafColPrefixKeysBlobBase<=start&&start<end&&end<=data.len());
            if key.index_place(0).address().same(&data.index_place(start).address()){
                assert_eq!(key.len(),end-start);assert_eq!(key.cap(),data.cap()-start);
                assert_eq!(key.to_vec(),data.view(Some(start),Some(end),None).to_vec());matches+=1;
            }
        }
        assert_eq!(matches,1);
    });
}
struct MetaCuts;
impl crate::metadata_cut_abi::RootCuts for MetaCuts{
    fn @META_COUNT@(receiver:Ptr<Node>)->u16{
        add(5);require_live(&receiver);receiver.deref_place().load().f_1_g_count
    }
    fn @META_REVISIONS@(receiver:Ptr<Node>)->bool{
        add(6);require_live(&receiver);let q=receiver.deref_place().load();
        q.f_2_g_ptype==4&&read16(&q.f_0_g_data,12)&0x40!=0
    }
    fn @META_GET16@(data:Slice<u8>,offset:i64)->u16{
        add(7);require_data(&data);read16(&data,offset)
    }
    fn @META_ERROR@()->RootCutError{add(8);RootCutError::NonNil}
}
struct LowerCuts;
impl RootCuts for LowerCuts{
    fn cut_8(receiver:Ptr<Node>)->RootCutError{
        add(0);require_live(&receiver);crate::metadata_root::@META_ROOT@::<MetaCuts>(receiver)
    }
    fn cut_11(receiver:Ptr<Node>)->u16{
        add(1);require_live(&receiver);receiver.deref_place().load().f_1_g_count
    }
    fn cut_28(data:Slice<u8>,offset:i64)->u16{
        add(2);require_data(&data);read16(&data,offset)
    }
    fn cut_34(left:Slice<u8>,right:Slice<u8>)->i64{
        add(3);require_restart_key(&left);require_query(&right);
        // The selected leaf-key comparator is explicit. The driver must
        // instantiate only the admitted generated source or visibly hand
        // owned lexicographic scope, never silently claim generation.
        @COMPARE_BODY@
    }
    fn cut_19(receiver:Ptr<Node>,data:Slice<u8>,count:u16,keys_blob_base:i64,prefix_start:i64,start:u16,end:u16,key:Slice<u8>)->(u16,bool,RootCutError){
        add(4);require_live(&receiver);require_data(&data);require_query(&key);
        let q=receiver.deref_place().load();
        assert_eq!(count,q.f_1_g_count);assert_eq!(count,160);
        assert!(q.f_11_g_leafColPrefixMetaValid&&q.f_12_g_leafColPrefixMetaCount==count);
        assert_eq!(keys_blob_base,q.f_18_g_leafColPrefixKeysBlobBase);
        assert_eq!(prefix_start,q.f_15_g_leafColPrefixPrefixStart);
        assert!(start<count&&start%16==0&&end==count.min(start+16));
        let query=key.to_vec();
        KEYS.with(|all|{
            let keys=all.borrow();assert_eq!(keys.len(),usize::from(count));
            // Independent global sorted-key oracle checks the generated
            // interval; the returned index/found is then derived ONLY
            // from that selected block, not from the global oracle.
            let at=keys.partition_point(|k|k.as_slice()<query.as_slice());
            let global_found=keys.get(at).is_some_and(|k|k.as_slice()==query.as_slice());
            let wanted_start=if at==0{0}else if global_found{at/16*16}else{(at-1)/16*16};
            assert_eq!(usize::from(start),wanted_start);
            let selected=&keys[usize::from(start)..usize::from(end)];
            let local=selected.partition_point(|k|k.as_slice()<query.as_slice());
            let found=selected.get(local).is_some_and(|k|k.as_slice()==query.as_slice());
            let answer=usize::from(start)+local;
            assert_eq!(answer,at);
            // When the next restart is the exact target, independently
            // validated interval selection must have chosen its block.
            assert_eq!(found,global_found);
            (u16::try_from(answer).expect("bounded selected index"),found,RootCutError::Nil)
        })
    }
    fn read_error_16()->RootCutError{add(9);RootCutError::NonNil}
}
fn hex(data:&[u8])->String{data.iter().map(|v|format!("{:02x}",v)).collect::<Vec<_>>().join("")}
pub fn run(reader:&crate::reader::Reader){
    let (file,offset,hint,sub,raw)=reader.next_witness_first_leaf().expect("authenticated independently selected first leaf");
    let (header,entries)=crate::leaf_read::decode_leaf(&raw,true,65536).expect("authenticated selected prefix-V2 leaf");
    assert_eq!(header.flags,0xf044);assert_eq!(header.count,160);
    assert_eq!(entries.len(),160);assert!(entries.windows(2).all(|w|w[0].key<w[1].key));
    for (i,e) in entries.iter().enumerate(){assert_eq!(e.flags&2,0);assert_eq!(e.key.as_slice(),format!("alpha/{:04}",i+1).as_bytes());}
    KEYS.with(|all|{assert!(all.borrow().is_empty());*all.borrow_mut()=entries.into_iter().map(|e|e.key).collect();});
    eprintln!("ref=1/0/{}/{}/{}/{}",file,offset,hint,sub);
    let before=Sha256::digest(&raw);let data=Slice::literal(raw);
    assert_eq!(data.len(),data.cap());assert!(!data.is_nil());
    assert_eq!(read16(&data,12),0xf044);assert_eq!(read16(&data,14),160);
    let n=Ptr::new(Node{f_0_g_data:data.clone(),f_1_g_count:160,f_2_g_ptype:4,..Node::default()});
    LIVE.with(|slot|{assert!(slot.borrow().is_none());*slot.borrow_mut()=Some(n.clone());});
    eprintln!("page count=160 flags=f044 data={}/{}/{}/{:x}",data.is_nil(),data.len(),data.cap(),before);
    let targets:Vec<(&str,Slice<u8>,u16,bool)>=vec![
        ("nil",Slice::default(),0,false),("empty",Slice::make(0,0),0,false),("before",Slice::literal(b"alpha/0000".to_vec()),0,false),
        ("first",Slice::literal(b"alpha/0001".to_vec()),0,true),("pre-restart",Slice::literal(b"alpha/0016".to_vec()),15,true),
        ("restart",Slice::literal(b"alpha/0017".to_vec()),16,true),("interior",Slice::literal(b"alpha/0078".to_vec()),77,true),
        ("binary-miss",Slice::literal(b"alpha/0080\x00".to_vec()),80,false),("restart-2",Slice::literal(b"alpha/0081".to_vec()),80,true),
        ("near-end",Slice::literal(b"alpha/0159".to_vec()),158,true),("last",Slice::literal(b"alpha/0160".to_vec()),159,true),
        ("after",Slice::literal(b"alpha/0161".to_vec()),160,false),("other-prefix",Slice::literal(b"beta/0000".to_vec()),160,false),
        ("high-byte",Slice::literal(vec![255]),160,false)];
    let valdir=16+2*160;let flags=valdir+2*160;let prefix=flags+160;let rev=prefix+2*160;let end=rev+8*160;
    let keybase=i64::from(read16(&data,16));
    for (i,(label,key,want_index,want_found)) in targets.into_iter().enumerate(){
        COUNTS.with(|c|c.set([0;10]));
        QUERY.with(|slot|{assert!(slot.borrow().is_none());*slot.borrow_mut()=Some(key.clone());});
        let (index,found,err)=crate::root::s_1_g_searchLeafColumnarPrefixV2::<LowerCuts>(n.clone(),key.clone());
        QUERY.with(|slot|assert!(slot.borrow_mut().take().is_some()));
        let q=n.deref_place().load();require_data(&q.f_0_g_data);
        let unchanged=Sha256::digest(&q.f_0_g_data.to_vec())==before&&q.f_0_g_data.len()==data.len()&&q.f_0_g_data.cap()==data.cap()&&
            q.f_0_g_data.index_place(0).address().same(&data.index_place(0).address());
        assert_eq!((index,found,err.is_nil()),(want_index,want_found,true));assert!(unchanged);
        assert_eq!(q.f_11_g_leafColPrefixMetaValid,true);assert_eq!(q.f_12_g_leafColPrefixMetaCount,160);
        assert_eq!((q.f_13_g_leafColPrefixValDirStart,q.f_14_g_leafColPrefixFlagsStart,q.f_15_g_leafColPrefixPrefixStart,
            q.f_16_g_leafColPrefixRevisionStart,q.f_17_g_leafColPrefixHeaderEnd,q.f_18_g_leafColPrefixKeysBlobBase),(valdir,flags,prefix,rev,end,keybase));
        COUNTS.with(|c|{let v=c.get();assert_eq!((v[0],v[1],v[4],v[5],v[8],v[9]),(1,1,1,1,0,0));assert!(v[3]>=3&&v[3]<=4);assert_eq!(v[2],3*v[3]);
            assert_eq!((v[6],v[7]),if i==0{(1,1)}else{(0,0)});});
        eprintln!("{} key={}/{}/{} result={}/{}/{} cache={}/{}/{}/{}/{}/{}/{}/{} unchanged={}",label,key.is_nil(),key.len(),hex(&key.to_vec()),
            index,found,err.is_nil(),q.f_11_g_leafColPrefixMetaValid,q.f_12_g_leafColPrefixMetaCount,q.f_13_g_leafColPrefixValDirStart,
            q.f_14_g_leafColPrefixFlagsStart,q.f_15_g_leafColPrefixPrefixStart,q.f_16_g_leafColPrefixRevisionStart,q.f_17_g_leafColPrefixHeaderEnd,
            q.f_18_g_leafColPrefixKeysBlobBase,unchanged);
    }
    LIVE.with(|slot|assert!(slot.borrow_mut().take().is_some()));
    KEYS.with(|all|all.borrow_mut().clear());
}
