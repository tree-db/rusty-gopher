#[path = "../../ported/encoding/ascii85/ascii85.rs"]
mod f_22e44287981fd8cb;
pub use f_22e44287981fd8cb::{
    _g_scalar_436f7272757074496e7075744572726f72_4572726f72, g_CorruptInputError, g_Decode,
    g_Encode, g_MaxEncodedLen, g_NewDecoder, g_NewEncoder, g_decoder, g_encoder,
};
#[cfg(test)]
#[path = "../../ported/encoding/ascii85/ascii85_test.rs"]
mod f_186297852400a7eb;
#[cfg(test)]
pub(crate) use f_186297852400a7eb::{g_bigtest, g_pairs, g_testEqual};
#[cfg(test)]
pub use f_186297852400a7eb::{g_strip85, g_testpair};
