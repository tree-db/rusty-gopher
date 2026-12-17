#[path = "../../ported/stock/reserve.rs"]
mod f_04e60168fff415dc;
#[path = "../../ported/stock/stock.rs"]
mod f_d5538eee048ea841;
pub use f_d5538eee048ea841::{g_New, g_bin};
#[cfg(test)]
#[path = "../../ported/stock/stock_test.rs"]
mod f_36d2abe67644c3de;
