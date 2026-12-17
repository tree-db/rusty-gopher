#[path = "../../ported/internal/coverage/slicereader/slicereader.rs"]
mod f_bad6ef2d5b7b46e2;
pub use f_bad6ef2d5b7b46e2::{g_NewReader, g_Reader, g_toString};
#[cfg(test)]
#[path = "../../ported/internal/coverage/slicereader/slr_test.rs"]
mod f_16ed5a6c20046d0c;
#[cfg(test)]
pub use f_16ed5a6c20046d0c::g_appendUleb128;
