#[cfg(not(panic = "unwind"))]
compile_error!("Go typed recovery requires Rust panic=unwind");

use crate::go_string::Str;
use std::any::Any;

// The Rust unwinder owns the byte string, not the generated single-thread
// Go String handle (which is Rc and intentionally not Send).
#[derive(Debug)]
pub struct NamedStringPanic {
    id:u32,
    pub name: &'static str,
    pub bytes:Vec<u8>,
}

pub(crate) fn panic_named_str(id:u32, name:&'static str, value:Str)->! {
    std::panic::resume_unwind(Box::new(NamedStringPanic{id,name,bytes:value.bytes().to_vec()}))
}

pub(crate) fn recover_named_str(payload:&(dyn Any+Send), id:u32)->Option<Str> {
    let value=payload.downcast_ref::<NamedStringPanic>()?;
    (value.id==id).then(||Str::new(&value.bytes))
}

pub(crate) struct BuiltinStringPanic {
    pub(crate) bytes: Vec<u8>,
}

pub(crate) fn panic_builtin_str(value: Str) -> ! {
    std::panic::resume_unwind(Box::new(BuiltinStringPanic { bytes: value.bytes().to_vec() }))
}
