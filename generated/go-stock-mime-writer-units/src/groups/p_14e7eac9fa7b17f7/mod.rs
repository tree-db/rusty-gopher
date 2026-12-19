#[path="../../ported/mime/quotedprintable/reader.rs"] mod f_6227101ae77472b4;
pub use f_6227101ae77472b4::{g_Reader,g_NewReader,g_fromHex,g_readHexByte,g_isQPDiscardWhitespace,g_lwspChar};
pub(crate) use f_6227101ae77472b4::{g_crlf,g_lf,g_softSuffix};
#[path="../../ported/mime/quotedprintable/writer.rs"] mod f_2b4232f159e4c7de;
pub use f_2b4232f159e4c7de::{g_lineMaxLen,g_Writer,g_NewWriter,g_isWhitespace};
#[cfg(test)] #[path="../../ported/mime/quotedprintable/writer_test.rs"] mod f_ea38ba70796db503;
#[cfg(test)] pub(crate) use f_ea38ba70796db503::{g_testWriter,g_testMsg};
