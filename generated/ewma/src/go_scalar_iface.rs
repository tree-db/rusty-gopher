#[derive(Clone, Debug, Default)]
pub enum Closed_8541e509104b939d {
    #[default] Nil,
    V_30fdfd4c6dbb434b(crate::go_ptr::Ptr<crate::p_49067af3dd7fadaf::g_VariableEWMA>),
    V_a5b4e9a21c180ea9(crate::go_ptr::Ptr<crate::p_49067af3dd7fadaf::g_SimpleEWMA>),
}
impl Closed_8541e509104b939d {
    pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) }
    pub fn g_Add(&self, a0: f64) {
        match self {
            Self::Nil => panic!("nil Go scalar interface"),
            Self::V_30fdfd4c6dbb434b(p) => crate::p_49067af3dd7fadaf::g_VariableEWMA::g_Add(p.clone(), a0),
            Self::V_a5b4e9a21c180ea9(p) => crate::p_49067af3dd7fadaf::g_SimpleEWMA::g_Add(p.clone(), a0),
        }
    }
    pub fn g_Set(&self, a0: f64) {
        match self {
            Self::Nil => panic!("nil Go scalar interface"),
            Self::V_30fdfd4c6dbb434b(p) => crate::p_49067af3dd7fadaf::g_VariableEWMA::g_Set(p.clone(), a0),
            Self::V_a5b4e9a21c180ea9(p) => crate::p_49067af3dd7fadaf::g_SimpleEWMA::g_Set(p.clone(), a0),
        }
    }
    pub fn g_Value(&self) -> f64 {
        match self {
            Self::Nil => panic!("nil Go scalar interface"),
            Self::V_30fdfd4c6dbb434b(p) => crate::p_49067af3dd7fadaf::g_VariableEWMA::g_Value(p.clone()),
            Self::V_a5b4e9a21c180ea9(p) => crate::p_49067af3dd7fadaf::g_SimpleEWMA::g_Value(p.clone()),
        }
    }
}
