use super::{Arg0, Result0};

// User-maintained readonly implementation.
pub(super) fn invoke(data: Arg0<'_>) -> Result0 {
    let mut sum: u32 = 0;
    for i in 0..data.len() {
        let weight = (i as u32).wrapping_add(1);
        sum = sum.wrapping_add(weight.wrapping_mul(data.get(i) as u32));
    }
    sum
}
