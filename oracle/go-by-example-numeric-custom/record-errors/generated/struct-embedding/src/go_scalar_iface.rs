#[derive(Clone, Debug, Default)]
pub enum Closed_00800b86591883bb {
    #[default] Nil,
    Record_bdf81a7d8a725404(crate::p_6c0c5b3b3e0c117c::g_container),
}
impl Closed_00800b86591883bb {
    pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) }
    pub fn g_describe(&self) -> crate::go_string::Str {
        match self {
            Self::Nil => panic!("nil Go scalar interface"),
            Self::Record_bdf81a7d8a725404(v) => crate::p_6c0c5b3b3e0c117c::g_base::g_describe(v.g_base.clone()),
        }
    }
}
