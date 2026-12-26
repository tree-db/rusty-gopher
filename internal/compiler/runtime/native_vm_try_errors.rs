// The nominal pointer variants retain the actual original generated
// record objects, not a parallel Rc payload layout. Pointer equality
// uses the existing generic Ptr slot identity. The three Go dynamic
// tags stay distinct, even for a typed-nil pointer.
use crate::go_closed_any::ScalarAny as VMTryScalar;

pub(crate) fn new_vm_value_exit(value: VMTryScalar, code: i64) -> Value {
    Value::VMExit(crate::go_ptr::Ptr::new(@exit_type@ { @value_field@: value, @code_field@: code }))
}

pub(crate) fn new_vm_halt(value: VMTryScalar, code: i64) -> Value {
    Value::VMHalt(crate::go_ptr::Ptr::new(@halt_type@ { @value_field@: value, @code_field@: code }))
}

pub(crate) fn new_vm_try_end(cause: GoError) -> GoError {
    Some(Value::VMTryEnd(crate::go_ptr::Ptr::new(@end_type@ { @cause_field@: cause })))
}

// A typed-nil Halt pointer still gives ok=true. A mismatched dynamic
// type gives the zero pointer and false, never an error string.
pub(crate) fn vm_as_halt(err: &GoError) -> (crate::go_ptr::Ptr<@halt_type@>, bool) {
    match err {
        Some(Value::VMHalt(v)) => (v.clone(), true),
        _ => (Default::default(), false),
    }
}

pub(crate) fn vm_halt_payload(v: crate::go_ptr::Ptr<@halt_type@>) -> VMTryScalar {
    @halt_type@::@halt_value@(v)
}

pub(crate) fn vm_halt_as_error(v: crate::go_ptr::Ptr<@halt_type@>) -> GoError {
    Some(Value::VMHalt(v))
}

pub(crate) fn vm_exit_status(err: &GoError) -> Option<i64> {
    match err {
        Some(Value::VMExit(v)) => Some(@exit_type@::@exit_code@(v.clone())),
        Some(Value::VMHalt(v)) => Some(@halt_type@::@halt_code@(v.clone())),
        _ => None,
    }
}

pub(crate) fn vm_try_end_cause(err: &GoError) -> Option<GoError> {
    match err {
        Some(Value::VMTryEnd(v)) => Some(v.with(|r| r.@cause_field@.clone())),
        _ => None,
    }
}

pub(crate) fn vm_try_should_escape(err: &GoError) -> bool {
    matches!(err, Some(Value::VMBreak(_) | Value::VMHalt(_)))
}

// Membership never invokes the method. The caller first performs the
// original discarded stack pop, then calls the real Value observer on
// the same pointer. Halt is bypassed by the earlier mixed case.
pub(crate) fn vm_has_error_value(err: &GoError) -> bool {
    matches!(err, Some(Value::VMExit(_) | Value::VMHalt(_)))
}

pub(crate) fn vm_error_value(err: &GoError) -> Option<VMTryScalar> {
    match err {
        Some(Value::VMExit(v)) => Some(@exit_type@::@exit_value@(v.clone())),
        Some(Value::VMHalt(v)) => Some(@halt_type@::@halt_value@(v.clone())),
        _ => None,
    }
}
