//! Ordinary canonical standard logger, not an arbitrary Logger or Writer.
//! The checked source owner permits actual zero-header scalar output only
//! under the existing valid blocking inherited stderr process profile.
use std::cell::RefCell;
use crate::go_fmt_scalar::{render, Piece, ScalarFormatFault};
use crate::go_interface::InterfaceValue;
use crate::go_interface_std::FormatKeys;

struct StandardLogger { prefix: Vec<u8>, flags: i32 }
thread_local! {
    static STANDARD: RefCell<Option<StandardLogger>> = const { RefCell::new(None) };
}
pub(crate) fn initialize() {
    STANDARD.with(|cell| {
        let mut state=cell.borrow_mut();
        assert!(state.is_none(), "duplicate checked standard logger startup");
        // Canonical initial std logger has empty prefix and Ldate|Ltime.
        // The ordinary source proof requires an actual SetFlags(0)
        // before every observable write; do not invent zero startup.
        *state=Some(StandardLogger{prefix:Vec::new(),flags:3});
    });
}
pub(crate) fn set_flags(actual:i64) {
    assert_eq!(actual,0,"checked deterministic standard logger flags");
    STANDARD.with(|cell|cell.borrow_mut().as_mut().expect("missing checked logger startup").flags=actual as i32);
}
pub(crate) fn set_prefix(actual:Vec<u8>) {
    STANDARD.with(|cell|cell.borrow_mut().as_mut().expect("missing checked logger startup").prefix=actual);
}
pub(crate) fn write_discard(args:&[InterfaceValue],pieces:&[Piece],keys:FormatKeys)->Result<(),ScalarFormatFault>{
    use std::io::Write;
    // Capture the actual prefix/header independently of scalar formatting.
    // No logger state borrow survives formatter or inherited host writes.
    let mut bytes=STANDARD.with(|cell|{
        let state=cell.borrow();
        let logger=state.as_ref().expect("missing checked logger startup");
        assert_eq!(logger.flags,0,"checked deterministic standard logger header");
        logger.prefix.clone()
    });
    bytes.extend_from_slice(&render(args,pieces,keys)?);
    if bytes.last().copied()!=Some(b'\n') { bytes.push(b'\n'); }
    // Canonical selected wrappers discard I/O count and error. This is
    // the same valid blocking inherited stderr host profile as the
    // existing ordinary direct stream owner; no arbitrary writer token.
    let mut out=std::io::stderr().lock();
    let _=out.write_all(&bytes);
    let _=out.flush();
    Ok(())
}
