#[cfg(test)] #[path="../../ported/unicode/utf8/example_test.rs"] mod f_88143e94a1b2ea9d;
#[cfg(test)] #[path="../../ported/unicode/utf8/utf8_test.rs"] mod f_fa34cb4bc9d73087;
#[cfg(test)] pub use f_fa34cb4bc9d73087::{g_Utf8Map,g_testStrings,g_runtimeRuneCount,g_invalidSequenceTests,g_runtimeDecodeRune,g_RuneCountTest,g_RuneLenTest,g_ValidTest,g_ValidRuneTest,g_runeSink,g_sizeSink,g_boolSink};
#[cfg(test)] pub(crate) use f_fa34cb4bc9d73087::{g_utf8map,g_surrogateMap,g_runecounttests,g_runelentests,_g_external_fixture_g_validTests as g_validTests,g_validrunetests,_g_external_string_g_ascii100000 as g_ascii100000,_g_external_string_g_longStringMostlyASCII as g_longStringMostlyASCII,_g_external_string_g_longStringJapanese as g_longStringJapanese};
