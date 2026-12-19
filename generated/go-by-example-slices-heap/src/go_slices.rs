use crate::go_slice::Slice;

pub fn equal<T: Clone + Default + PartialEq>(left: Slice<T>, right: Slice<T>) -> bool {
    left.with_values(|l| right.with_values(|r| l == r))
}
