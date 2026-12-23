use crate::go_closed_any::ScalarAny;
use crate::go_io::GError;
use crate::go_slice::Slice;
use crate::go_string::Str;

pub(crate) struct ModuleJSONPorts<L, M, F, D> {
    pub lookup: fn(&L, Str, M) -> (Str, GError),
    pub open: fn(Str) -> (F, GError),
    pub close: fn(&F),
    pub decoder: fn(&F) -> D,
    pub use_number: fn(&D),
    pub decode: fn(&D) -> (ScalarAny, GError),
    pub is_eof: fn(&GError) -> bool,
    pub seek_start: fn(&F) -> GError,
    pub read_all: fn(&F) -> (Slice<u8>, GError),
    pub append: fn(Slice<ScalarAny>, ScalarAny) -> Slice<ScalarAny>,
    pub parse_error: fn(Str, Str, GError) -> GError,
}

struct ModuleFileLease<F> {
    file: F,
    close: fn(&F),
}

impl<F> Drop for ModuleFileLease<F> {
    fn drop(&mut self) {
        // Go defer f.Close(); the approved real Close is nonpanicking
        // and its error result is discarded. No late reopen.
        (self.close)(&self.file);
    }
}

pub(crate) fn load<L, M, F, D>(
    loader: &L, name: Str, meta: M, p: ModuleJSONPorts<L,M,F,D>,
) -> (ScalarAny, GError) {
    let (path, err) = (p.lookup)(loader, name, meta);
    if err.is_some() {
        return (ScalarAny::Nil, err);
    }
    let (file, err) = (p.open)(path.clone());
    if err.is_some() {
        return (ScalarAny::Nil, err);
    }
    let lease = ModuleFileLease { file, close: p.close };
    // Unlike CLI Slurp, the original module loader returns a nonnil empty
    // []any even when Decode immediately reports EOF.
    let mut vals = Slice::literal(Vec::new());
    let dec = (p.decoder)(&lease.file);
    (p.use_number)(&dec);
    loop {
        let (v, err) = (p.decode)(&dec);
        if err.is_none() {
            vals = (p.append)(vals, v);
            continue;
        }
        if (p.is_eof)(&err) {
            break;
        }
        let failed_seek = (p.seek_start)(&lease.file);
        if failed_seek.is_some() {
            return (ScalarAny::Nil, failed_seek);
        }
        let (bytes, failed_read) = (p.read_all)(&lease.file);
        if failed_read.is_some() {
            return (ScalarAny::Nil, failed_read);
        }
        let contents = bytes.with_values(Str::new);
        return (ScalarAny::Nil, (p.parse_error)(path, contents, err));
    }
    (ScalarAny::Array(vals), None)
}
