//! Handwritten ordinary successful readonly resource retirement. The original
//! Close has more physical/cache/failure semantics; the selected fixed
//! immutable/no-companion/no-grower/no-retained-owner/no-postclose-observer
//! proof is mandatory. Real File/backing ownership retired by the kernel;
//! arbitrary unmap/OS close error and cleanup-failure parity not represented.
use crate::go_native_readonly_resource::ResourceOutcome;

pub(crate) fn invoke(receiver: super::Receiver<'_>) -> super::Result {
    ResourceOutcome::from(receiver.retire())
}
