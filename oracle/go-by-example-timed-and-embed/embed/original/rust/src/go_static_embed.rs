pub(crate) fn raw_print(x: &[u8]) { use std::io::Write as _; let _ = std::io::stderr().lock().write_all(x); }
pub(crate) static ASSET_0: &[u8] = &[49,50,51,10,];
pub(crate) static ASSET_1: &[u8] = &[52,53,54,10,];
pub(crate) static ASSET_2: &[u8] = &[104,101,108,108,111,32,103,111,10,];
