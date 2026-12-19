#[path="../../ported/util/runes/runes.rs"] mod f_3d41f368817e8c69;
pub use f_3d41f368817e8c69::{g_Index,g_LastIndex,g_IndexAny,g_Contains,g_Max,g_Min,g_IndexRune,g_IndexLastRune,g_Equal,g_HasPrefix,g_HasSuffix};
#[cfg(test)] #[path="../../ported/util/runes/runes_test.rs"] mod f_d30f490bded17ae3;
#[cfg(test)] pub use f_d30f490bded17ae3::{g_indexTest,g_equalTest,g_newIndexTest,g_newEqualTest,g_dots};
#[cfg(test)] pub(crate) use f_d30f490bded17ae3::{_g_rune_ctor_table_g_indexTests as g_indexTests,_g_rune_ctor_table_g_lastIndexTests as g_lastIndexTests,_g_rune_ctor_table_g_indexAnyTests as g_indexAnyTests,g_runIndexTests,_g_rune_ctor_table_g_equalTests as g_equalTests};
