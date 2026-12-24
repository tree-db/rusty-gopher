use super::Result0;

pub(super) fn invoke() -> Result0 {
    cfg!(target_endian = "little")
}
