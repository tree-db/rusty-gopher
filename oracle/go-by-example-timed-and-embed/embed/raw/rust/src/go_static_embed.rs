pub(crate) fn raw_print(x: &[u8]) { use std::io::Write as _; let _ = std::io::stderr().lock().write_all(x); }
pub(crate) static ASSET_0: &[u8] = &[0,255,65,10,];
pub(crate) static ASSET_1: &[u8] = &[66,128,0,];
