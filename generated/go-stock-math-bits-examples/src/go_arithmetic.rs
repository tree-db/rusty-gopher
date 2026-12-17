#[cfg(not(all(target_arch = "x86_64", target_os = "linux")))]
compile_error!("The stock Go arithmetic panic profile requires x86_64 Linux");
#[cfg(not(panic = "unwind"))]
compile_error!("Stock Go arithmetic panic classification requires Rust panic=unwind");

/// The two runtime.errorString arithmetic payloads in the pinned Go profile.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[non_exhaustive]
pub enum ArithmeticPanic {
    DivideByZero,
    Overflow,
}

impl ArithmeticPanic {
    pub const fn go_type_name(self) -> &'static str { "runtime.errorString" }
    pub const fn go_message(self) -> &'static str {
        match self {
            Self::DivideByZero => "runtime error: integer divide by zero",
            Self::Overflow => "runtime error: integer overflow",
        }
    }
}
impl std::fmt::Display for ArithmeticPanic {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(self.go_message())
    }
}
impl std::error::Error for ArithmeticPanic {}

pub(crate) fn raise(value: ArithmeticPanic) -> ! {
    // A recovered Go panic does not invoke a Rust panic hook or print before
    // its caller decides what to do. Keep the structured payload on unwind.
    std::panic::resume_unwind(Box::new(value))
}
