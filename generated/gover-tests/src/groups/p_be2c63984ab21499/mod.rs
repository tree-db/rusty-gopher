#[path = "../../ported/internal/gover/gover.rs"]
mod f_8c2683038bd93886;
pub use f_8c2683038bd93886::{
    g_CmpInt, g_Compare, g_DecInt, g_IsLang, g_IsValid, g_Lang, g_Max, g_Parse, g_Version, g_cutInt,
};
#[cfg(test)]
#[path = "../../ported/internal/gover/gover_test.rs"]
mod f_1324e42ee1e28b81;
#[cfg(test)]
pub(crate) use f_1324e42ee1e28b81::{
    _g_rec_00aed1d878673b69783c3b6f876a9b4cc77abcc92f43c32daa1d8302d67fb3dc,
    _g_rec_6a0d142b9356e8dc9c3b4945761e295238dc9f0253d408832ffad2a08a862980,
    _g_rec_7982815854fd8492dddeaed3040f04ef8d357f8f41acaaa8e8f26a997c91877e,
    _g_rec_ac1aedc5e851acd9db2e0bc173aa8e2631581f42e45ca982a231cf636782b306,
    _g_spec_29940eb292e03ac9b469ec62f19f152c8e778ccd73e53a64031f639814f2331a,
    _g_spec_7811a5e54060a330b20aa4ef83735b2903ce0b233fdf8ea320096972605840db,
    _g_spec_bdbf9f1843f40c4679e6b0f73b706c8a2f0b8abfc7138093a9eca8137bfae7cc,
    _g_spec_c7134f5a9d07361604004d1256facccff68e2fa59331f0997dca653c70013a60, g_compareTests,
    g_isLangTests, g_isValidTests, g_langTests, g_parseTests,
};
