// Go math.Dim, with exactly one binary64 subtraction and the same ordered
// comparison. Do not use host max: it may select zero for a NaN operand.
// The API does not promise subtraction-generated NaN payloads.
pub(crate) fn dim(x: f64, y: f64) -> f64 {
    let difference = x - y;
    if difference <= 0.0 {
        0.0
    } else {
        difference
    }
}
