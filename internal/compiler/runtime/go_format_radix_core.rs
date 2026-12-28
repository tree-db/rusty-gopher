//! Pure checked stock strconv.FormatInt/FormatUint radix core.
//! Valid radices 2..36 only, following the pinned Go1.26.3
//! internal/strconv integer-formatting digit/sign contract.
//! Invalid or unproved source radices are refused before emission;
//! this private helper grants no Go panic/unwind behavior.

fn radix(mut n: u64, base: u8) -> Vec<u8> {
    assert!((2..=36).contains(&base), "checked stock radix");
    let alphabet = b"0123456789abcdefghijklmnopqrstuvwxyz";
    let base = u64::from(base);
    let mut storage = [0u8; 64];
    let mut first = storage.len();
    loop {
        first -= 1;
        storage[first] = alphabet[(n % base) as usize];
        n /= base;
        if n == 0 {
            break;
        }
    }
    storage[first..].to_vec()
}

pub(crate) fn format_uint(value: u64, base: u8) -> Vec<u8> {
    radix(value, base)
}

pub(crate) fn format_int(value: i64, base: u8) -> Vec<u8> {
    let raw = value as u64;
    let magnitude = if value < 0 { raw.wrapping_neg() } else { raw };
    let mut digits = radix(magnitude, base);
    if value < 0 {
        digits.insert(0, b'-');
    }
    digits
}
