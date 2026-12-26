pub(super) fn invoke(value: super::Arg0) -> super::Result0 {
    let magnitude = if value < 0 { value.wrapping_neg() } else { value };
    magnitude.wrapping_add(3)
}
