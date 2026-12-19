
#[cfg(not(all(target_os="linux",target_arch="x86_64")))]
compile_error!("closed process argv requires Linux x86_64");
use std::os::unix::ffi::OsStringExt;
use crate::{go_slice::Slice,go_string::Str};
thread_local! {
    static ARGS: Slice<Str> = Slice::literal(std::env::args_os().map(|s|Str::new(&s.into_vec())).collect());
}
pub(crate) fn args() -> Slice<Str> { ARGS.with(Clone::clone) }
