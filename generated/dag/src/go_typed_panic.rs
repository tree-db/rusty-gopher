#[cfg(not(panic = "unwind"))]
compile_error!("Go typed recovery requires Rust panic=unwind");

use crate::go_string::Str;
use std::any::Any;

// The Rust unwinder owns the byte string, not the generated single-thread
// Go String handle (which is Rc and intentionally not Send).
#[derive(Debug)]
pub struct NamedStringPanic {
    id: u32,
    pub name: &'static str,
    pub bytes: Vec<u8>,
}

pub(crate) fn panic_named_str(id: u32, name: &'static str, value: Str) -> ! {
    std::panic::resume_unwind(Box::new(NamedStringPanic {
        id,
        name,
        bytes: value.bytes().to_vec(),
    }))
}

pub(crate) fn recover_named_str(payload: &(dyn Any + Send), id: u32) -> Option<Str> {
    let value = payload.downcast_ref::<NamedStringPanic>()?;
    (value.id == id).then(|| Str::new(&value.bytes))
}

#[cfg(test)]
pub(crate) fn run_test(f: impl FnOnce()) {
    if let Err(payload) = std::panic::catch_unwind(std::panic::AssertUnwindSafe(f)) {
        // Only the terminal test boundary reports a named panic. A
        // matching recover remains quiet, and child test contexts can
        // propagate the original payload without printing it twice.
        if let Some(value) = payload.downcast_ref::<NamedStringPanic>() {
            use std::io::Write as _;
            let mut out = std::io::stderr().lock();
            let _ = write!(out, "Go panic ({}): ", value.name);
            let _ = out.write_all(&value.bytes);
            let _ = out.write_all(b"\n");
        }
        std::panic::resume_unwind(payload);
    }
}
