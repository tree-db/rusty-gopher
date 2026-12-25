// Checked ordinary Go complex scalar values for the pinned Go 1.26.3
// Linux/amd64 profile. This runtime does not grant Go dynamic interface,
// map key, shared-thread, aggregate, native or manual ownership scope.
// Division follows the Go runtime's robust Smith algorithm and exceptional
// value corrections; see Go 1.26.3 src/runtime/complex.go (BSD-style
// Go Authors license, included in the generated crate as LICENSE-Go).

#![allow(dead_code)]

#[derive(Clone, Copy, Default, PartialEq)]
pub struct C64 {
    pub re: f32,
    pub im: f32,
}
#[derive(Clone, Copy, Default, PartialEq)]
pub struct C128 {
    pub re: f64,
    pub im: f64,
}

fn formatted_complex(real: Vec<u8>, imag: Vec<u8>) -> Vec<u8> {
    let mut out = Vec::with_capacity(real.len() + imag.len() + 4);
    out.push(b'(');
    out.extend(real);
    if !matches!(imag.first(), Some(&b'+') | Some(&b'-')) {
        out.push(b'+');
    }
    out.extend(imag);
    out.extend_from_slice(b"i)");
    out
}

impl C64 {
    pub fn new(re: f32, im: f32) -> Self { Self { re, im } }
    pub fn add(self, b: Self) -> Self { Self::new(self.re + b.re, self.im + b.im) }
    pub fn sub(self, b: Self) -> Self { Self::new(self.re - b.re, self.im - b.im) }
    pub fn neg(self) -> Self { Self::new(-self.re, -self.im) }
    pub fn widen(self) -> C128 { C128::new(self.re as f64, self.im as f64) }
    // Go's checked complex64 multiplication computes in float64 and then
    // narrows the two results separately, not four float32 products.
    pub fn mul(self, b: Self) -> Self { self.widen().mul(b.widen()).narrow() }
    pub fn div(self, b: Self) -> Self { self.widen().div(b.widen()).narrow() }
    pub fn print_bytes(self) -> Vec<u8> {
        formatted_complex(crate::go_fmt_scalar::shortest_f32(&self.re),
                          crate::go_fmt_scalar::shortest_f32(&self.im))
    }
}
fn inf_to_signed_unit(n: f64) -> f64 {
    (if n.is_infinite() { 1.0_f64 } else { 0.0_f64 }).copysign(n)
}
impl C128 {
    pub fn new(re: f64, im: f64) -> Self { Self { re, im } }
    pub fn add(self, b: Self) -> Self { Self::new(self.re + b.re, self.im + b.im) }
    pub fn sub(self, b: Self) -> Self { Self::new(self.re - b.re, self.im - b.im) }
    pub fn neg(self) -> Self { Self::new(-self.re, -self.im) }
    pub fn narrow(self) -> C64 { C64::new(self.re as f32, self.im as f32) }
    pub fn mul(self, b: Self) -> Self {
        let r1 = self.re * b.re;
        let r2 = self.im * b.im;
        let i1 = self.re * b.im;
        let i2 = self.im * b.re;
        Self::new(r1 - r2, i1 + i2)
    }
    pub fn div(self, b: Self) -> Self {
        let (mut re, mut im) = if b.re.abs() >= b.im.abs() {
            let ratio = b.im / b.re;
            let d = b.re + ratio * b.im;
            ((self.re + self.im * ratio) / d, (self.im - self.re * ratio) / d)
        } else {
            let ratio = b.re / b.im;
            let d = b.im + ratio * b.re;
            ((self.re * ratio + self.im) / d, (self.im * ratio - self.re) / d)
        };
        if re.is_nan() && im.is_nan() {
            let (a, x, c, y) = (self.re, self.im, b.re, b.im);
            if c == 0.0 && y == 0.0 && (!a.is_nan() || !x.is_nan()) {
                let inf = f64::INFINITY.copysign(c);
                re = inf * a;
                im = inf * x;
            } else if (a.is_infinite() || x.is_infinite()) && c.is_finite() && y.is_finite() {
                let a = inf_to_signed_unit(a);
                let x = inf_to_signed_unit(x);
                re = f64::INFINITY * (a * c + x * y);
                im = f64::INFINITY * (x * c - a * y);
            } else if (c.is_infinite() || y.is_infinite()) && a.is_finite() && x.is_finite() {
                let c = inf_to_signed_unit(c);
                let y = inf_to_signed_unit(y);
                re = 0.0 * (a * c + x * y);
                im = 0.0 * (x * c - a * y);
            }
        }
        Self::new(re, im)
    }
    pub fn print_bytes(self) -> Vec<u8> {
        formatted_complex(crate::go_fmt_scalar::shortest_f64(&self.re),
                          crate::go_fmt_scalar::shortest_f64(&self.im))
    }
}
