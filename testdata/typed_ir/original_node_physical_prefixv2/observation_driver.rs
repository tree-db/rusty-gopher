// Explicit observation driver for the actual generated original Node
// metadata, revision, and packed-pointer decoder. The selected inline
// view below is a hand observation adapter, not a claim that the entire
// original GetLeafValueViewWithRevision implementation is generated.
use crate::go_memory::Slice;
use crate::node_bridge;
use std::fmt::Write as _;
use std::io::Write as _;
use std::path::PathBuf;

fn hex(bytes: &[u8]) -> String {
    let mut text=String::with_capacity(bytes.len()*2);
    for b in bytes {write!(&mut text,"{b:02x}").expect("hex");}
    text
}
pub fn run() {
    node_bridge::initialize();
    let dir=PathBuf::from(std::env::var_os("RG_NODE_LEAF_DIR").expect("exact frozen leaf directory"));
    assert!(dir.is_absolute());
    let mut out=std::io::stderr().lock();
    let mut rows=0usize;
    for leaf in 0..4 {
        let raw=std::fs::read(dir.join(format!("leaf-{leaf}.bin"))).expect("exact frozen physical leaf bytes");
        assert_eq!(raw.len(),4096);
        assert_eq!(u16::from_le_bytes([raw[12],raw[13]]),0xf044);
        let data=Slice::literal(raw.clone());
        let node=node_bridge::fresh(data.clone());
        let page=node_bridge::page_id(node.clone());
        let count=node_bridge::count(node.clone());
        assert_ne!(count,0);
        for row in 0..count {
            let (flags,start,end,err)=node_bridge::meta(node.clone(),row);
            assert!(err.is_nil());
            assert!(0<=start&&start<=end&&end<=data.len());
            let (revision,err)=node_bridge::revision(node.clone(),row);
            assert!(err.is_nil());
            let (value,ptr)=if flags&2!=0 {
                (Slice::<u8>::default(),(0u64,0u32,0u32))
            } else if flags&1!=0 {
                assert_eq!(end-start,12);
                (Slice::<u8>::default(),node_bridge::packed(data.view(Some(start),Some(end),None)))
            } else {
                (data.view(Some(start),Some(end),None),(0u64,0u32,0u32))
            };
            let bytes=value.to_vec();
            writeln!(&mut out,"leaf={leaf} page={page} row={row} flags={flags} start={start} end={end} revision={revision} nil={} len={} value_hex={} offset={} length={} file_id={}",
                value.is_nil(),value.len(),hex(&bytes),ptr.0,ptr.1,ptr.2).expect("actual observation write");
            rows+=1;
        }
        assert_eq!(data.to_vec(),raw);
    }
    assert_eq!(rows,597);
}
