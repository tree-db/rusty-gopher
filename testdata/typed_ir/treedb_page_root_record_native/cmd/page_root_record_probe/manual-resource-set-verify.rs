//! Handwritten direct ordinary local readonly resource verify-state operation.
//! The selected original SetVerifyOnRead stores the flag. Its companion
//! propagation is unrepresented only under actual no-companion proof.
use crate::go_native_readonly_resource::ResourceOutcome;

pub(crate) fn invoke(receiver: super::Receiver<'_>, a0: super::Arg0) -> super::Result {
    let value: bool = a0;
    ResourceOutcome::from(receiver.set_verify_on_read(value))
}
