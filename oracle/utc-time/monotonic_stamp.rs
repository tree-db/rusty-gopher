// Test-only fixture for the generated Stamp module. Pinned stock Go
// 1.26.3 time.Time.Before/After/Equal/Sub use monotonic readings only
// when both operands have them. No wall clock or sleeping in this test.
#[cfg(test)]
mod utc_time_control {
    use super::{Stamp, B};

    #[test]
    fn comparison_sub_use_both_monotonic_stamps_only() {
        let early_mono_late_wall = Stamp::checked(9 * B, Some(100));
        let late_mono_early_wall = Stamp::checked(8 * B + 1, Some(500));
        let same_mono_different_wall = Stamp::checked(10 * B, Some(100));
        let late_wall_only = Stamp::checked(9 * B, None);
        let early_wall_only = Stamp::checked(8 * B + 1, None);

        for (lhs, rhs, delta) in [
            (late_mono_early_wall, early_mono_late_wall, 400),
            (early_mono_late_wall, same_mono_different_wall, 0),
            (late_mono_early_wall, late_wall_only, -999_999_999),
            (early_wall_only, early_mono_late_wall, -999_999_999),
            (early_mono_late_wall, late_wall_only, 0),
        ] {
            assert_eq!((lhs.before(rhs), lhs.after(rhs), lhs.equal(rhs), lhs.sub(rhs)),
                       (delta < 0, delta > 0, delta == 0, delta));
            assert_eq!((rhs.before(lhs), rhs.after(lhs), rhs.equal(lhs), rhs.sub(lhs)),
                       (delta > 0, delta < 0, delta == 0, -delta));
        }
    }
}
