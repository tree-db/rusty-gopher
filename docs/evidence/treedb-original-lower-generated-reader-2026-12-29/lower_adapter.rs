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
    static COUNTS:Cell<[usize;12]>=Cell::new([0;12]);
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
use crate::go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::rc::Rc;
type Marker=Option<Rc<u8>>;
const ERR_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x381ac091),name:"bounded canonical corruption marker",comparable:true};
const ERR_METHOD:MethodKey=MethodKey(0x381ac092);
fn marker()->InterfaceValue {
 BoxBuilder::new(ERR_TYPE,Some(Rc::new(1u8)),&[ERR_METHOD]).method(ERR_METHOD,|_:&Marker,():()|b"corrupt".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
#[derive(Clone,Default,Debug,PartialEq,Eq)]
struct Ledger{get16:u32,compare:u32,be64:u32,compose:u32,fallback:u32,live_err:u32,compose_be16:u32,compose_be32:u32,compose_be64:u32}
thread_local!{
 static BAD:InterfaceValue=marker();
 static ROOT_LEDGER:RefCell<Ledger>=RefCell::new(Ledger::default());
 static ROOT_TOTAL:RefCell<[u32;10]>=RefCell::new([0;10]);
}
fn bad()->InterfaceValue{BAD.with(Clone::clone)}

#[derive(Clone,Default,Debug,PartialEq,Eq)]
struct GenericLedger{get16:u32,shared_prefix:u32,live_error:u32}
thread_local!{
    static GENERIC_LEDGER:RefCell<GenericLedger>=RefCell::new(GenericLedger::default());
    static GENERIC_TOTAL:RefCell<[u32;4]>=RefCell::new([0;4]);
}
fn require_view_of(a:&Slice<u8>,b:&Slice<u8>){
    assert!(!a.is_nil()&&!b.is_nil()&&a.len()>=0&&a.cap()>=a.len()&&a.cap()<=b.cap());
    let start=b.cap()-a.cap();assert!(start<=b.len()&&start+a.len()<=b.len());
    assert_eq!(a.to_vec(),b.view(Some(start),Some(start+a.len()),None).to_vec());
    if a.len()>0{assert!(a.index_place(0).address().same(&b.index_place(start).address()));}
}
fn require_live_data_view(a:&Slice<u8>){
    LIVE.with(|slot|{
        let q=slot.borrow();let n=q.as_ref().expect("selected live Node").deref_place().load();
        require_view_of(a,&n.f_0_g_data);
    });
}
fn require_live_query_view(a:&Slice<u8>){
    QUERY.with(|slot|require_view_of(a,slot.borrow().as_ref().expect("active exact query")));
}
struct GenericCuts;
impl crate::block_generic_cut_abi::RootCuts for GenericCuts{
    fn cut_26(a:Slice<u8>,off:i64)->u16{
        require_data(&a);GENERIC_LEDGER.with(|x|x.borrow_mut().get16+=1);
        crate::node_get16_root::s_1_g_getUint16At(a,off)
    }
    fn cut_19(a:Slice<u8>,b:Slice<u8>)->i64{
        require_live_data_view(&a);require_live_query_view(&b);GENERIC_LEDGER.with(|x|x.borrow_mut().shared_prefix+=1);
        // Actual generated original sharedPrefixLen; the separately computed
        // expected prefix is an assertion, never the returned value.
        let old_a=(a.is_nil(),a.len(),a.cap(),a.to_vec());
        let old_b=(b.is_nil(),b.len(),b.cap(),b.to_vec());
        let want=old_a.3.iter().zip(old_b.3.iter()).take_while(|(x,y)|x==y).count() as i64;
        let got=crate::shared_prefix_root::s_2_g_sharedPrefixLen(a.clone(),b.clone());
        assert_eq!(got,want);
        assert_eq!((a.is_nil(),a.len(),a.cap(),a.to_vec()),old_a);
        assert_eq!((b.is_nil(),b.len(),b.cap(),b.to_vec()),old_b);
        require_live_data_view(&a);require_live_query_view(&b);
        got
    }
    fn read_error_25()->InterfaceValue{GENERIC_LEDGER.with(|x|x.borrow_mut().live_error+=1);bad()}
}
fn expected_generic_ledger(data:&Slice<u8>,count:u16,prefix:i64,start:u16,end:u16,target:&[u8])->(u16,bool,GenericLedger){
    KEYS.with(|all|{
        let keys=all.borrow();assert!(keys[usize::from(start)].as_slice()<target);
        let mut out=GenericLedger::default();
        if start+1>=end{return(end,false,out);}
        out.shared_prefix=1;
        for idx in start+1..end{
            out.get16+=if idx+1<count{2}else{1};
            let pref=usize::from(read16(data,prefix+2*i64::from(idx)));
            let prev=&keys[usize::from(idx-1)];assert!(pref<=prev.len());
            let matched=prev.iter().zip(target.iter()).take_while(|(a,b)|a==b).count();
            if pref<=matched{out.shared_prefix+=1;}
            let current=keys[usize::from(idx)].as_slice();
            if current>=target{return(idx,current==target,out);}
        }
        (end,false,out)
    })
}
struct ComposeCuts;
impl crate::go_root_observation_abi::RootCuts for ComposeCuts{
 fn cut_g_getUint16BEAt_47eb89f7e92d9960(a:Slice<u8>,off:i64)->u16{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().compose_be16+=1);crate::be16::s_1_g_getUint16BEAt(a,off)}
 fn cut_g_getUint32BEAt_27f39c5d07f6c73e(a:Slice<u8>,off:i64)->u32{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().compose_be32+=1);crate::be32::s_1_g_getUint32BEAt(a,off)}
 fn cut_g_getUint64BEAt_ae75635e0b1bcfda(a:Slice<u8>,off:i64)->u64{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().compose_be64+=1);crate::be64::s_1_g_getUint64BEAt(a,off)}
}

fn require_data_or_query(x:&Slice<u8>){
    assert!(x.len()>0);
    let is_page=LIVE.with(|slot|{
        let state=slot.borrow();let q=state.as_ref().expect("selected live Node").deref_place().load();
        x.index_place(0).address().same(&q.f_0_g_data.index_place(0).address())
    });
    if is_page{require_data(x)}else{require_query(x)}
}
struct BlockCuts;
impl crate::block_meta_cut_abi::RootCuts for BlockCuts{
    fn read_error_17()->InterfaceValue{ROOT_LEDGER.with(|x|x.borrow_mut().live_err+=1);bad()}
    fn cut_21(a:Slice<u8>,off:i64)->u16{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().get16+=1);crate::node_get16_root::s_1_g_getUint16At(a,off)}
    fn cut_29(a:Slice<u8>,b:Slice<u8>)->i64{require_restart_key(&a);require_query(&b);ROOT_LEDGER.with(|x|x.borrow_mut().compare+=1);crate::leaf_compare_root::s_1_g_compareLeafKey(a,b)}
    fn cut_35(a:Slice<u8>,off:i64)->u64{require_data_or_query(&a);ROOT_LEDGER.with(|x|x.borrow_mut().be64+=1);crate::be64::s_1_g_getUint64BEAt(a,off)}
    fn cut_51(prev:u64,a:Slice<u8>,off:i64,suffix:i64)->u64{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().compose+=1);crate::compose_root::s_1_g_composePrefixVirtualKeyU64At::<ComposeCuts>(prev,a,off,suffix)}
    fn cut_52(n:Ptr<Node>,a:Slice<u8>,count:u16,base:i64,prefix:i64,start:u16,end:u16,restart_dir:i64,restart:Slice<u8>,restart_end:i64,target:Slice<u8>)->(u16,bool,InterfaceValue){
        require_live(&n);require_data(&a);require_restart_key(&restart);require_query(&target);
        let q=n.deref_place().load();assert_eq!(count,q.f_1_g_count);
        assert_eq!(base,q.f_18_g_leafColPrefixKeysBlobBase);assert_eq!(prefix,q.f_15_g_leafColPrefixPrefixStart);
        assert_eq!(restart_dir,16+2*i64::from(start));assert_eq!(restart_end,i64::from(read16(&a,restart_dir+2)));
        assert!(restart.index_place(0).address().same(&a.index_place(i64::from(read16(&a,restart_dir))).address()));
        assert!(start<count&&start%16==0&&end==count.min(start+16));
        ROOT_LEDGER.with(|x|x.borrow_mut().fallback+=1);
        let (want_index,want_found,expected)=expected_generic_ledger(&a,count,prefix,start,end,&target.to_vec());
        GENERIC_LEDGER.with(|x|*x.borrow_mut()=GenericLedger::default());
        let (index,found,error)=crate::block_generic_root::s_1_g_searchLeafColumnarPrefixV2BlockGeneric::<GenericCuts>(n,a,count,base,prefix,start,end,restart_dir,restart,restart_end,target);
        assert!(error.is_nil());assert_eq!((index,found),(want_index,want_found));
        GENERIC_LEDGER.with(|slot|{
            let got=slot.borrow();assert_eq!(*got,expected);
            GENERIC_TOTAL.with(|total|{
                let mut row=total.borrow_mut();
                for (slot,v) in row.iter_mut().zip([1,got.get16,got.shared_prefix,got.live_error]){*slot+=v;}
            });
        });
        (index,found,error)
    }
}
// Independent cut-ledger oracle: count valid physical directory/prefix
// traversals against the separately decoded sorted keys, not generated SSA.
fn expected_block_ledger(data:&Slice<u8>,count:u16,prefix:i64,start:u16,end:u16,key:&[u8])->Ledger{
    let mut out=Ledger{get16:3,compare:1,..Ledger::default()};
    KEYS.with(|all|{
        let keys=all.borrow();
        let restart=&keys[usize::from(start)];
        if restart.as_slice()>=key{return out;}
        let common=match restart.len().checked_sub(8){Some(x)=>x,None=>{out.fallback=1;return out;}};
        if restart.len()!=key.len()||restart[..common]!=key[..common]{out.fallback=1;return out;}
        out.be64=2;
        for idx in start+1..end {
            out.get16+=if idx+1<count{2}else{1};
            let lo=i64::from(read16(data,16+2*i64::from(idx)));
            let hi=if idx+1<count{i64::from(read16(data,16+2*i64::from(idx+1)))}else{data.len()};
            let prefix_len=usize::from(read16(data,prefix+2*i64::from(idx)));
            let suffix=usize::try_from(hi-lo).expect("valid decoded physical interval");
            let rel=prefix_len.checked_sub(common);
            if rel.map_or(true,|n|n>8||suffix!=8-n){out.fallback=1;return out;}
            out.compose+=1;
            if [2,3,6,7].contains(&suffix){out.compose_be16+=1;}
            if [4,5,6,7].contains(&suffix){out.compose_be32+=1;}
            if suffix>=8{out.compose_be64+=1;}
            if keys[usize::from(idx)].as_slice()>=key{return out;}
        }
        out
    })
}

struct LeafRevisionCuts;
impl crate::leaf_revisions_cut_abi::RootCuts for LeafRevisionCuts{
    fn cut_4(receiver:Ptr<Node>)->u16{
        add(10);require_live(&receiver);crate::node_rawflags_root::s_1_g_rawFlags::<RawFlagsCuts>(receiver)
    }
}
struct RawFlagsCuts;
impl crate::rawflags_cut_abi::RootCuts for RawFlagsCuts{
    fn cut_4(data:Slice<u8>,offset:i64)->u16{
        add(11);require_data(&data);assert_eq!(offset,12);crate::node_get16_root::s_1_g_getUint16At(data,offset)
    }
}
struct MetaCuts;
impl crate::metadata_cut_abi::RootCuts for MetaCuts{
    fn cut_5(receiver:Ptr<Node>)->u16{
        add(5);require_live(&receiver);crate::node_count_root::s_1_g_Count(receiver)
    }
    fn cut_13(receiver:Ptr<Node>)->bool{
        add(6);require_live(&receiver);crate::node_leaf_revisions_root::s_1_g_leafEntryRevisions::<LeafRevisionCuts>(receiver)
    }
    fn cut_16(data:Slice<u8>,offset:i64)->u16{
        add(7);require_data(&data);crate::node_get16_root::s_1_g_getUint16At(data,offset)
    }
    fn read_error_14()->RootCutError{add(8);RootCutError::NonNil}
}
struct LowerCuts;
impl RootCuts for LowerCuts{
    fn cut_8(receiver:Ptr<Node>)->RootCutError{
        add(0);require_live(&receiver);crate::metadata_root::s_1_g_leafColumnarPrefixV2EnsureMeta::<MetaCuts>(receiver)
    }
    fn cut_11(receiver:Ptr<Node>)->u16{
        add(1);require_live(&receiver);crate::node_count_root::s_1_g_Count(receiver)
    }
    fn cut_28(data:Slice<u8>,offset:i64)->u16{
        add(2);require_data(&data);crate::node_get16_root::s_1_g_getUint16At(data,offset)
    }
    fn cut_34(left:Slice<u8>,right:Slice<u8>)->i64{
        add(3);require_restart_key(&left);require_query(&right);
        // The selected leaf-key comparator is explicit. The driver must
        // instantiate only the admitted generated source or visibly hand
        // owned lexicographic scope, never silently claim generation.
        crate::leaf_compare_root::s_1_g_compareLeafKey(left,right)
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
        let expected=KEYS.with(|all|{
            let keys=all.borrow();assert_eq!(keys.len(),usize::from(count));
            // Independent global sorted-key oracle checks the generated
            // interval and validates the independently decoded answer.
            // The actual returned answer comes only from generated code.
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
            (u16::try_from(answer).expect("bounded selected index"),found)
        });
        let expected_ledger=expected_block_ledger(&data,count,prefix_start,start,end,&query);
        ROOT_LEDGER.with(|x|*x.borrow_mut()=Ledger::default());
        let (index,found,error)=crate::block_meta_root::s_1_g_searchLeafColumnarPrefixV2BlockWithMeta::<BlockCuts>(receiver,data,count,keys_blob_base,prefix_start,start,end,key);
        assert!(error.is_nil());assert_eq!((index,found),expected);
        ROOT_LEDGER.with(|x|{
            let got=x.borrow();assert_eq!(*got,expected_ledger);
            ROOT_TOTAL.with(|total|{
                let mut t=total.borrow_mut();let values=[1,got.get16,got.compare,got.be64,got.compose,got.fallback,got.live_err,got.compose_be16,got.compose_be32,got.compose_be64];
                for (slot,value) in t.iter_mut().zip(values){*slot+=value;}
            });
        });
        (index,found,RootCutError::Nil)
    }
    fn read_error_16()->RootCutError{add(9);RootCutError::NonNil}
}
fn hex(data:&[u8])->String{data.iter().map(|v|format!("{:02x}",v)).collect::<Vec<_>>().join("")}
pub fn run(reader:&crate::reader::Reader){
    let (file,offset,hint,sub,raw)=reader.next_witness_first_leaf().expect("authenticated independently selected first leaf");
    let (header,entries)=crate::leaf_read::decode_leaf(&raw,true,65536).expect("authenticated selected prefix-V2 leaf");
    assert_eq!(header.flags,0xf044);assert_eq!(header.count,160);
    assert_eq!(entries.len(),160);assert!(entries.windows(2).all(|w|w[0].key<w[1].key));
    // Independently decode the physical selected key roster; the
    // previous guessed contiguous alpha/i+1 pattern was wrong. The
    // retained native diagnostic's actual keyed digest is compared in
    // the complete transcript, never used as a Rust input answer.
    let mut roster=Vec::new();
    for e in &entries{
        assert!(!e.key.is_empty());
        roster.extend_from_slice(format!("{}:",e.key.len()).as_bytes());roster.extend_from_slice(e.key.as_slice());
    }
    let roster_pin=Sha256::digest(&roster);
    let first_key=hex(&entries.first().unwrap().key);let last_key=hex(&entries.last().unwrap().key);
    KEYS.with(|all|{assert!(all.borrow().is_empty());*all.borrow_mut()=entries.into_iter().map(|e|e.key).collect();});
    eprintln!("ref=1/0/{}/{}/{}/{}",file,offset,hint,sub);
    let before=Sha256::digest(&raw);let original_bytes=raw.clone();let data=Slice::literal(raw);
    assert_eq!(data.len(),data.cap());assert!(!data.is_nil());
    assert_eq!(read16(&data,12),0xf044);assert_eq!(read16(&data,14),160);
    let n=Ptr::new(Node{f_0_g_data:data.clone(),f_1_g_count:160,f_2_g_ptype:4,..Node::default()});
    LIVE.with(|slot|{assert!(slot.borrow().is_none());*slot.borrow_mut()=Some(n.clone());});
    eprintln!("page count=160 flags=f044 data={}/{}/{}/{:x} key-roster={:x} first={} last={}",data.is_nil(),data.len(),data.cap(),before,roster_pin,first_key,last_key);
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
    let (mut prior_bad,mut decoded_bad,mut data_bad,mut errors)=(0usize,0usize,0usize,0usize);
    for (i,(label,key,prior_index,prior_found)) in targets.into_iter().enumerate(){
        let query=key.to_vec();
        let (want_index,want_found,prev,next)=KEYS.with(|all|{
            let keys=all.borrow();let idx=keys.partition_point(|k|k.as_slice()<query.as_slice());
            let found=keys.get(idx).is_some_and(|k|k.as_slice()==query.as_slice());
            let prev=if idx>0{hex(&keys[idx-1])}else{String::new()};
            let next=keys.get(idx).map(|k|hex(k)).unwrap_or_default();
            (u16::try_from(idx).expect("bounded physical selected key count"),found,prev,next)
        });
        eprintln!("begin {} key={}/{}/{} prior={}/{} decoded={}/{} neighbors={}/{}",label,key.is_nil(),key.len(),hex(&query),
            prior_index,prior_found,want_index,want_found,prev,next);
        COUNTS.with(|c|c.set([0;12]));
        QUERY.with(|slot|{assert!(slot.borrow().is_none());*slot.borrow_mut()=Some(key.clone());});
        let (index,found,err)=crate::root::s_1_g_searchLeafColumnarPrefixV2::<LowerCuts>(n.clone(),key.clone());
        QUERY.with(|slot|assert!(slot.borrow_mut().take().is_some()));
        let q=n.deref_place().load();let observed=q.f_0_g_data.clone();
        let nil_ok=!observed.is_nil();let len_ok=observed.len()==data.len();let cap_ok=observed.cap()==data.cap();
        let hash_ok=Sha256::digest(&observed.to_vec())==before;let byte_ok=observed.to_vec()==original_bytes;
        let alias_ok=observed.len()>0&&observed.index_place(0).address().same(&data.index_place(0).address());
        let unchanged=nil_ok&&len_ok&&cap_ok&&hash_ok&&byte_ok&&alias_ok;
        let prior_match=(index,found,err.is_nil())==(prior_index,prior_found,true);
        let decoded_match=(index,found,err.is_nil())==(want_index,want_found,true);
        if !prior_match{prior_bad+=1;}if !decoded_match{decoded_bad+=1;}if !unchanged{data_bad+=1;}if !err.is_nil(){errors+=1;}
        eprintln!("actual {} index={} found={} error_nil={} error=\"{}\" data_checks={}/{}/{}/{}/{}/{} prior_match={} decoded_match={} cache={}/{}/{}/{}/{}/{}/{}/{}",
            label,index,found,err.is_nil(),if err.is_nil(){""}else{"nonNil hand error carrier"},nil_ok,len_ok,cap_ok,hash_ok,byte_ok,alias_ok,
            prior_match,decoded_match,q.f_11_g_leafColPrefixMetaValid,q.f_12_g_leafColPrefixMetaCount,q.f_13_g_leafColPrefixValDirStart,
            q.f_14_g_leafColPrefixFlagsStart,q.f_15_g_leafColPrefixPrefixStart,q.f_16_g_leafColPrefixRevisionStart,
            q.f_17_g_leafColPrefixHeaderEnd,q.f_18_g_leafColPrefixKeysBlobBase);
        assert!(decoded_match&&unchanged);
        assert_eq!(q.f_11_g_leafColPrefixMetaValid,true);assert_eq!(q.f_12_g_leafColPrefixMetaCount,160);
        assert_eq!((q.f_13_g_leafColPrefixValDirStart,q.f_14_g_leafColPrefixFlagsStart,q.f_15_g_leafColPrefixPrefixStart,
            q.f_16_g_leafColPrefixRevisionStart,q.f_17_g_leafColPrefixHeaderEnd,q.f_18_g_leafColPrefixKeysBlobBase),(valdir,flags,prefix,rev,end,keybase));
        COUNTS.with(|c|{let v=c.get();assert_eq!((v[0],v[1],v[4],v[5],v[8],v[9]),(1,1,1,1,0,0));assert!(v[3]>=3&&v[3]<=4);assert_eq!(v[2],3*v[3]);
            assert_eq!((v[6],v[7]),if i==0{(1,1)}else{(0,0)});assert_eq!((v[10],v[11]),if i==0{(1,1)}else{(0,0)});});
    }
    eprintln!("summary rows=14 prior_mismatch={} decoded_mismatch={} data_mismatch={} errors={}",prior_bad,decoded_bad,data_bad,errors);
    assert_eq!((prior_bad,decoded_bad,data_bad,errors),(2,0,0,0));
    LIVE.with(|slot|assert!(slot.borrow_mut().take().is_some()));
    KEYS.with(|all|all.borrow_mut().clear());
    // Owner-only compact counters in the isolated Rust TMPDIR; the
    // driver reads and removes this file immediately after each mode.
    use std::io::Write;
    use std::os::unix::fs::OpenOptionsExt;
    let ledger=std::path::Path::new(&std::env::var_os("TMPDIR").expect("private TMPDIR")).join("block-meta-counters.txt");
    let mut f=std::fs::OpenOptions::new().write(true).create_new(true).mode(0o600).open(ledger).expect("fresh private ledger");
    ROOT_TOTAL.with(|total|{
        GENERIC_TOTAL.with(|extra|{
            let mut all=total.borrow().to_vec();all.extend_from_slice(&*extra.borrow());
            writeln!(f,"{:?}",all).expect("compact ledger write");
        });
    });
}
