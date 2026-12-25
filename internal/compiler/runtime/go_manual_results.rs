//! Explicit manual result descriptors for a checked fresh-owned byte
//! result and the canonical text-error family. These types do not
//! select a Go declaration, establish a source/alias proof, or admit a
//! provider. Only the generated, separately checked ABI bridge may
//! convert these hand-owned descriptors into ordinary Go carriers.

#![forbid(unsafe_code)]

use crate::go_interface::{InterfaceValue, MethodKey, TypeKey};
use crate::go_interface_std::new_text_error;
use crate::go_memory::Slice;

/// A handwritten implementation can decline to represent a condition
/// outside its checked contract. This is not the Go error result, and
/// the generated bridge must not turn it into nil or a fabricated error.
/// No Go panic/recover or foreign host-fault parity follows from this.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum ManualResultFault {
    InvalidByteGeometry,
    InvalidErrorMethod,
    InvalidSourceErrorRoot,
    OutsideCheckedContract(&'static str),
}

/// A nil header, or one independently owned, fully initialized byte
/// allocation. The hand ABI intentionally has no borrowed Slice/Place,
/// shared backing token or inferred Rust Vec capacity.
pub(crate) struct FreshBytes(Option<FreshBacking>);

struct FreshBacking {
    bytes: Vec<u8>,
    len: i64,
    cap: i64,
}

impl FreshBytes {
    pub(crate) fn nil() -> Self {
        Self(None)
    }

    /// Every byte in 'bytes' belongs to the newly returned allocation,
    /// including all bytes outside the visible length up to Go cap.
    /// Host allocation capacity remains unobservable.
    pub(crate) fn from_backing(
        bytes: Vec<u8>,
        visible_len: i64,
    ) -> Result<Self, ManualResultFault> {
        let cap = i64::try_from(bytes.len())
            .map_err(|_| ManualResultFault::InvalidByteGeometry)?;
        if visible_len < 0 || visible_len > cap {
            return Err(ManualResultFault::InvalidByteGeometry);
        }
        Ok(Self(Some(FreshBacking { bytes, len: visible_len, cap })))
    }

    /// Generated ABI bridge only: consume the allocation once. The
    /// normal Slice runtime now owns exactly one live backing and its
    /// descriptor; later ordinary Go header copies share that backing.
    /// A zero-length nonnil allocation is not the nil header.
    pub(crate) fn into_slice(self) -> Slice<u8> {
        match self.0 {
            None => Slice::default(),
            Some(backing) => {
                let owner = Slice::literal(backing.bytes);
                owner.view(Some(0), Some(backing.len), Some(backing.cap))
            }
        }
    }
}

/// The generated bridge supplies R, a closed set of actual proved
/// source singleton roles, possibly an uninhabited enum. This is not an
/// arbitrary Error implementation or an InterfaceValue result. In
/// particular no host Display/string matching or chain traversal maps
/// a foreign error to a Go sentinel.
pub(crate) enum CheckedError<R> {
    Nil,
    FreshText(Vec<u8>),
    SourceRoot(R),
}

impl<R> CheckedError<R> {
    /// Generated ABI bridge only. Source ownership and exact root-slot
    /// selection must have been proved before code generation; this
    /// runtime check does not establish source singleton provenance.
    /// 'resolve_root' must load the pre-existing canonical source root,
    /// not construct a new error with the same message.
    pub(crate) fn into_interface(
        self,
        error_method: MethodKey,
        resolve_root: impl FnOnce(R) -> InterfaceValue,
    ) -> Result<InterfaceValue, ManualResultFault> {
        if error_method.0 == 0 {
            return Err(ManualResultFault::InvalidErrorMethod);
        }
        match self {
            Self::Nil => Ok(InterfaceValue::nil()),
            Self::FreshText(message) => Ok(new_text_error(message, error_method)),
            Self::SourceRoot(role) => {
                let value = resolve_root(role);
                match value.dynamic_type() {
                    Some(info)
                        if info.key == TypeKey::NATIVE_ERROR_STRING
                            && info.comparable
                            && value.bind_method::<(), Vec<u8>>(error_method).is_ok() =>
                    {
                        Ok(value)
                    }
                    _ => Err(ManualResultFault::InvalidSourceErrorRoot),
                }
            }
        }
    }
}

// These are pure contract units over the existing carriers. They do
// not constitute original Go source, codec or host fault qualification.
#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn nil_empty_and_initialized_tail() {
        let nil = FreshBytes::nil().into_slice();
        let empty = FreshBytes::from_backing(Vec::new(), 0).unwrap().into_slice();
        assert!(nil.is_nil());
        assert!(!empty.is_nil());
        assert_eq!((nil.len(), nil.cap()), (0, 0));
        assert_eq!((empty.len(), empty.cap()), (0, 0));

        let mut backing = Vec::with_capacity(64);
        backing.extend([1u8, 2, 3, 4]);
        let slice = FreshBytes::from_backing(backing, 2).unwrap().into_slice();
        assert_eq!((slice.len(), slice.cap()), (2, 4));
        let tail = slice.view(Some(0), Some(4), Some(4));
        assert_eq!(tail.get(3), 4);
        let alias = slice.clone();
        tail.set(0, 9);
        assert_eq!(alias.get(0), 9);

        let other = FreshBytes::from_backing(vec![1, 2, 3, 4], 2).unwrap().into_slice();
        assert_eq!(other.get(0), 1);
        assert_eq!(slice.get(0), 9);
    }

    #[test]
    fn checked_error_identity() {
        enum Root { Sample }
        let key = MethodKey(1);
        let root = new_text_error(b"same text".to_vec(), key);
        let none = CheckedError::<Root>::Nil.into_interface(key, |_| unreachable!()).unwrap();
        let fresh_a = CheckedError::<Root>::FreshText(b"same text".to_vec())
            .into_interface(key, |_| unreachable!()).unwrap();
        let fresh_b = CheckedError::<Root>::FreshText(b"same text".to_vec())
            .into_interface(key, |_| unreachable!()).unwrap();
        let source_a = CheckedError::SourceRoot(Root::Sample)
            .into_interface(key, |r| match r { Root::Sample => root.clone() }).unwrap();
        let source_b = CheckedError::SourceRoot(Root::Sample)
            .into_interface(key, |r| match r { Root::Sample => root.clone() }).unwrap();
        assert!(none.is_nil());
        assert_eq!(fresh_a.go_equal(&fresh_b), Ok(false));
        assert_eq!(fresh_a.go_equal(&fresh_a.clone()), Ok(true));
        assert_eq!(fresh_a.go_equal(&source_a), Ok(false));
        assert_eq!(source_a.go_equal(&source_b), Ok(true));
        assert_eq!(source_b.bind_method::<(), Vec<u8>>(key).unwrap().call(()), b"same text");
    }
}
