use crate::go_memory::{qualified_heap_capacity, Slice};

// The checked ordinary os.Args provider owns the original Go process
// descriptor, including its authenticated escaping append capacity. One
// sample shares the same backing across every actual generated load.
// The provider excludes Go statements and global descriptor writes.
#[cfg(unix)]
pub(crate) fn process_args(go_classes: &[usize]) -> Slice<Vec<u8>> {
    use std::os::unix::ffi::OsStringExt;
    std::thread_local! {
        static ARGS: std::cell::RefCell<Option<Slice<Vec<u8>>>> =
            const { std::cell::RefCell::new(None) };
    }
    ARGS.with(|cell| {
        let mut slot = cell.borrow_mut();
        if slot.is_none() {
            let raw = std::env::args_os().map(OsStringExt::into_vec).collect();
            let args = Slice::literal(Vec::new()).append_values(raw, |old, n| {
                qualified_heap_capacity(old, n, 16, true, go_classes)
            });
            *slot = Some(args);
        }
        slot.as_ref().expect("missing prepared process arguments").clone()
    })
}

