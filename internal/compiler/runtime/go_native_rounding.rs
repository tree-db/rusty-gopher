// Integer rounding of Go binary64 values on the selected Linux/amd64 profile.
// A signed zero is kept as sign bits, not recreated through a host integer
// conversion. The exact finite operation agrees with both of Go's selected
// paths (SSE4.1 and the ordinary fallback). This module does not make an
// arbitrary input NaN a separately authorized bit-observation producer.
const SIGN: u64 = 1 << 63;
const BIAS: u64 = 1023;
const ONE: u64 = BIAS << 52;
const HALF: u64 = (BIAS - 1) << 52;

#[derive(Clone, Copy)]
enum Rule {
    Ceiling,
    Truncate,
    HalfAway,
    HalfEven,
}

fn integer_round(value: f64, rule: Rule) -> f64 {
    let raw = value.to_bits();
    let mag = raw & !SIGN;
    let sign = raw & SIGN;
    let exponent = mag >> 52;

    // The magnitude is an exact integer, infinity, or NaN.
    if exponent >= BIAS + 52 {
        return value;
    }
    if mag < ONE {
        let increment = match rule {
            Rule::Ceiling => sign == 0 && mag != 0,
            Rule::Truncate => false,
            Rule::HalfAway => mag >= HALF,
            Rule::HalfEven => mag > HALF,
        };
        return f64::from_bits(sign | (if increment { ONE } else { 0 }));
    }

    let shift = (BIAS + 52 - exponent) as u32;
    let step = 1u64 << shift;
    let tail = mag & (step - 1);
    let whole = mag & !(step - 1);
    if tail == 0 {
        return value;
    }
    let half = step >> 1;
    // When |x| is in [1, 2), the low whole bit is the hidden 1.
    // At smaller shifts the same position is explicit in the mantissa.
    let odd = shift == 52 || whole & step != 0;
    let increment = match rule {
        Rule::Ceiling => sign == 0,
        Rule::Truncate => false,
        Rule::HalfAway => tail >= half,
        Rule::HalfEven => tail > half || (tail == half && odd),
    };
    let rounded = whole + (if increment { step } else { 0 });
    f64::from_bits(sign | rounded)
}

pub(crate) fn ceil(value: f64) -> f64 {
    integer_round(value, Rule::Ceiling)
}

pub(crate) fn trunc(value: f64) -> f64 {
    integer_round(value, Rule::Truncate)
}

pub(crate) fn round(value: f64) -> f64 {
    integer_round(value, Rule::HalfAway)
}

pub(crate) fn round_to_even(value: f64) -> f64 {
    integer_round(value, Rule::HalfEven)
}
