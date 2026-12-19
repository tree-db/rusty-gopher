#[path="../../ported/encoding/hex/hex.rs"] mod f_a89b6c9a9d08a68f;
pub use f_a89b6c9a9d08a68f::{g_EncodedLen,g_Encode,g_AppendEncode,g_ErrLength,g_InvalidByteError,_g_scalar_496e76616c6964427974654572726f72_4572726f72,g_DecodedLen,g_Decode,g_AppendDecode,g_EncodeToString,g_DecodeString,g_Dump,g_bufferSize,g_encoder,g_NewEncoder,g_decoder,g_NewDecoder,g_Dumper,g_dumper,g_toChar};
#[cfg(test)] #[path="../../ported/encoding/hex/hex_test.rs"] mod f_3b7a0e5a202ec6b3;
#[cfg(test)] pub use f_3b7a0e5a202ec6b3::{g_encDecTest,g_sink};
#[cfg(test)] pub(crate) use f_3b7a0e5a202ec6b3::{_g_test_byte_table_g_encDecTests as g_encDecTests,_g_test_error_table_g_errTests as g_errTests,g_expectedHexDump};
