// Numerical replica for the exact external test comparator, not an
// ordinary retained math provider. The actual scoped comparator treats
// NaNs as one class and checks the sign only for equal non-NaN values.
pub(crate) fn portable_for_alike(x: f64, y: f64, z: f64) -> f64 {
    if x == 0.0 || y == 0.0 || !x.is_finite() || !y.is_finite() {
        // Keep the separately evaluated product and sum: a signed zero
        // product added to the opposite signed zero is positive zero.
        let product = x * y;
        return product + z;
    }
    if z == 0.0 {
        return x * y;
    }
    if !z.is_finite() {
        return z;
    }
    crate::go_native_mod_fma::fma(x, y, z)
}
