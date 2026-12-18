#[path="../../ported/rdv.rs"] mod f_07ef71e283a36415;
pub use f_07ef71e283a36415::{g_Rendezvous,g_Hasher,g_New,g_xorshiftMult64};
#[cfg(test)] #[path="../../ported/rdv_test.rs"] mod f_8b4bc603726873c8;
#[cfg(test)] pub use f_8b4bc603726873c8::{g_hashString};
