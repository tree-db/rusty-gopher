use super::RootValue;

pub(super) fn initialize() -> RootValue {
    crate::go_memory::Array(std::array::from_fn(|i| ((i + 1) * 17) as u32))
}
