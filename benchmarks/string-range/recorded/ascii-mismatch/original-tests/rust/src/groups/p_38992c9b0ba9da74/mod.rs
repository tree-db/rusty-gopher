#[path="../../ported/tests/testcases.rs"] mod f_493f39b15043a5ae;
pub use f_493f39b15043a5ae::{g_levenshteincase,g_soundexcase,g_hammingcase,g_jarocase};
pub(crate) use f_493f39b15043a5ae::{_g_readonly_pointer_table_g___jaro_cases as g___jaro_cases,_g_readonly_pointer_table_g___jaro_winkler_cases as g___jaro_winkler_cases};
#[cfg(test)] #[path="../../ported/tests/hamming_test.rs"] mod f_b84a0021c9ac810b;
#[cfg(test)] #[path="../../ported/tests/jaro-winkler_test.rs"] mod f_3b2f0ffac2b46e91;
#[cfg(test)] #[path="../../ported/tests/jaro_test.rs"] mod f_2058749ed64b61ee;
#[cfg(test)] #[path="../../ported/tests/soundex_test.rs"] mod f_1030b485588c47c2;
#[cfg(test)] #[path="../../ported/tests/ukkonen_test.rs"] mod f_1bf1b5ec720c4d24;
#[cfg(test)] #[path="../../ported/tests/wagner-fischer_test.rs"] mod f_811e383c11ec8bcc;
