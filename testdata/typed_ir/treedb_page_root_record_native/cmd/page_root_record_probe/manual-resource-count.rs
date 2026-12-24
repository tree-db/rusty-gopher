//! Handwritten direct ordinary local readonly resource logical page count.
//! Same actual resource header; no independent file stat or hardcoded count.
use crate::go_native_readonly_resource::ResourceOutcome;

pub(crate) fn invoke(receiver: super::Receiver<'_>) -> super::Result {
    ResourceOutcome::from(receiver.logical_count())
}
