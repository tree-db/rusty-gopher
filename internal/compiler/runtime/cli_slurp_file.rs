use crate::go_cli_files_input::FilePorts;
use crate::go_cli_input_choice::Factory;
use crate::go_cli_input_iter::InputIter;
use crate::go_closed_any::ScalarAny;
use crate::go_error::GoError;
use crate::go_io::Reader;
use crate::go_slice::Slice;
use crate::go_string::Str;

// Created after the two original factories and before the one Next.
// Close is the exact proved nonpanicking same-owner method, not a file
// destructor or a replacement assumption about the child.
struct DeferredClose(InputIter);

impl Drop for DeferredClose {
    fn drop(&mut self) {
        let _ = self.0.close();
    }
}

pub(crate) fn slurp_file(
    name: Str, make: Factory<Reader>, ports: FilePorts<Reader>,
) -> (ScalarAny, GoError) {
    let files = crate::go_cli_files_input::new_input(
        make, Slice::literal(vec![name]), Reader::default(), ports,
    );
    let iter = crate::go_cli_slurp_input::new_input(files);
    let deferred_close = DeferredClose(iter.clone());
    let (value, _) = iter.next();
    let result = match value {
        ScalarAny::Error(error) => (ScalarAny::Nil, Some(error)),
        value => (value, None),
    };
    // At return the selected pair already exists. The guard also runs
    // if Next unwinds; it always observes the same iterator allocation.
    drop(deferred_close);
    result
}
