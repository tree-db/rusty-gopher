use crate::go_string::Str;
use std::rc::Rc;

// Text errors keep allocation identity. A named int64 error keeps the
// original dynamic type and payload inline, with no heap allocation or
// evaluation of Error() during construction, copying, or comparison.
#[derive(Clone, Debug)]
pub enum Value {
    Text(Rc<Str>),
    Wrapped(Rc<WrappedError>),
    Int { id: u32, value: i64 },
    RecordError_732abb40131e3228(crate::go_ptr::Ptr<crate::p_ca4005dfe926b5ab::g_issue>),
}
pub type GoError = Option<Value>;

impl Value {
    pub fn fmt_text(&self) -> Str { match self {
            Self::RecordError_732abb40131e3228(p) if p.is_nil() => Str::new(b"<nil>"),
            _ => self.text(),
        }
    }
    pub fn text(&self) -> Str {
        match self {
            Self::Text(s) => s.as_ref().clone(),
            Self::RecordError_732abb40131e3228(p) => crate::p_ca4005dfe926b5ab::g_issue::g_Error(p.clone()),
            Self::Wrapped(s) => s.text.clone(),
            Self::Int {id, value} => render(*id, *value),
        }
    }

    pub fn int_payload(&self) -> Option<(&'static str, i64)> {
        match self {
            Self::Int {id, value} => Some((type_tag(*id), *value)),
            Self::Wrapped(_) | Self::Text(_) | Self::RecordError_732abb40131e3228(_) => None,
        }
    }

    pub fn same(&self, other: &Self) -> bool {
        match (self, other) {
            (Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),
            (Self::RecordError_732abb40131e3228(l), Self::RecordError_732abb40131e3228(r)) => l.same_scalar_slot(r),
            (Self::Wrapped(l), Self::Wrapped(r)) => Rc::ptr_eq(l, r),
            (Self::Int {id:l, value:x}, Self::Int {id:r, value:y}) => l == r && x == y,
            _ => false,
        }
    }
}

pub fn new_text(value: Str) -> GoError {
    Some(Value::Text(Rc::new(value)))
}

pub(crate) fn new_int(id: u32, value: i64) -> GoError {
    Some(Value::Int {id, value})
}

pub fn error_text(err: &GoError) -> Str {
    match err {
        Some(v) => v.fmt_text(),
        None => Str::new(b"<nil>"),
    }
}

pub fn error_eq(left: &GoError, right: &GoError) -> bool {
    match (left, right) {
        (None, None) => true,
        (Some(l), Some(r)) => l.same(r),
        _ => false,
    }
}

pub(crate) fn as_int(err: &GoError, tag: u32) -> Option<i64> {
    match err {
        Some(Value::Int {id, value}) if *id == tag => Some(*value),
        _ => None,
    }
}

pub struct WrappedError {
    text: Str,
    cause: GoError,
}

impl std::fmt::Debug for WrappedError {
    fn fmt(&self, fmt: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        fmt.debug_struct("WrappedError").field("text", &self.text).finish_non_exhaustive()
    }
}

// Deep immutable chains must not recurse through Rust's destructor stack.
// Stop at a shared node: another error still owns and can unwrap it.
impl Drop for WrappedError {
    fn drop(&mut self) {
        let mut cause = self.cause.take();
        while let Some(Value::Wrapped(w)) = cause {
            match Rc::try_unwrap(w) {
                Ok(mut owned) => cause = owned.cause.take(),
                Err(_) => break,
            }
        }
    }
}

pub fn new_wrap(text: Str, cause: GoError) -> GoError {
    Some(Value::Wrapped(Rc::new(WrappedError { text, cause })))
}

pub fn unwrap_error(err: &GoError) -> GoError {
    match err {
        Some(Value::Wrapped(w)) => w.cause.clone(),
        _ => None,
    }
}

pub fn is_error(mut err: &GoError, target: &GoError) -> bool {
    let Some(target) = target else { return err.is_none(); };
    while let Some(candidate) = err {
        if candidate.same(target) { return true; }
        match candidate {
            Value::Wrapped(w) => err = &w.cause,
            _ => return false,
        }
    }
    false
}

pub(crate) fn as_RecordError_732abb40131e3228(mut err: &GoError) -> (crate::go_ptr::Ptr<crate::p_ca4005dfe926b5ab::g_issue>, bool) {
    while let Some(v) = err {
        match v {
            Value::RecordError_732abb40131e3228(p) => return (p.clone(), true),
            Value::Wrapped(w) => err = &w.cause,
            _ => break,
        }
    }
    (Default::default(), false)
}
fn render(id: u32, value: i64) -> Str {
match id {
_ => unreachable!("unknown Go error tag"),
}
}
fn type_tag(id: u32) -> &'static str {
match id {
_ => unreachable!("unknown Go error tag"),
}
}
