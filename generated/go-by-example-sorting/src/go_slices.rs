use crate::go_slice::Slice;

fn ordered_f64_less(a: &f64, b: &f64) -> bool {
    a < b || (a.is_nan() && !b.is_nan())
}

pub fn is_sorted<T: Ord + Clone + Default>(data: Slice<T>) -> bool {
    data.with_values(|values| values.windows(2).rev().all(|x| x[0] <= x[1]))
}
pub fn is_sorted_f64(data: Slice<f64>) -> bool {
    data.with_values(|values| values.windows(2).rev().all(|x| !ordered_f64_less(&x[1], &x[0])))
}
