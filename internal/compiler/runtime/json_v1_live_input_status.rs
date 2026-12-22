// Appended in the Go-error module only after its typed JSON v1 or Linux
// PathError variant is requested. Both carriers have stable Go pointer
// identity. The existing EOF and ErrUnexpectedEOF remain their canonical
// io singletons, not synthesized messages.
pub(crate) fn new_os_path(e: crate::go_live_input_file::FilePathError) -> GoError {
    Some(Value::OsPath(OsPath(std::rc::Rc::new(e))))
}

#[derive(Clone, Debug)]
pub(crate) struct OsPath(std::rc::Rc<crate::go_live_input_file::FilePathError>);

impl OsPath {
    fn same(&self, other: &Self) -> bool {
        std::rc::Rc::ptr_eq(&self.0, &other.0)
    }

    fn display(&self) -> crate::go_string::Str {
        use crate::go_live_input_file::Cause;
        let err = &self.0;
        let mut text = err.operation.to_vec();
        text.push(b' ');
        text.extend_from_slice(err.path.bytes());
        text.extend_from_slice(b": ");
        match err.cause {
            Cause::Closed => text.extend_from_slice(b"file already closed"),
            Cause::System(n) => {
                if let Some(message) = GO_AMD64_ERRNO_TABLE.iter().find_map(
                    |(number, message)| (*number == n).then_some(*message)
                ) {
                    text.extend_from_slice(message.as_bytes());
                } else {
                    text.extend_from_slice(format!("errno {}", n).as_bytes());
                }
            }
        }
        crate::go_string::Str::new(&text)
    }
}

pub(crate) fn new_json_syntax(e: crate::go_json_v1_stream::SyntaxError) -> GoError {
    Some(Value::JsonV1Syntax(e))
}

pub(crate) fn as_json_v1_syntax(e: &GoError) -> (Option<crate::go_json_v1_stream::SyntaxError>, bool) {
    match e {
        Some(Value::JsonV1Syntax(e)) => (Some(e.clone()), true),
        _ => (None, false),
    }
}
