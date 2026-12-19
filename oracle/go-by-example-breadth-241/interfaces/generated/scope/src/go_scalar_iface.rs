#[derive(Clone, Debug, Default)]
pub enum Closed_43160d3eb2ce52a6 {
    #[default] Nil,
    Record_0cf28bbad229ac19(crate::p_5902f3f65baa0ffc::g_alternate),
    Record_842e241625f66f80(crate::p_5902f3f65baa0ffc::g_outer),
}
impl Closed_43160d3eb2ce52a6 {
    pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) }
    pub fn g_Describe(&self) -> crate::go_string::Str {
        match self {
            Self::Nil => panic!("nil Go scalar interface"),
            Self::Record_0cf28bbad229ac19(v) => crate::p_5902f3f65baa0ffc::g_alternate::g_Describe(v.clone()),
            Self::Record_842e241625f66f80(v) => crate::p_5902f3f65baa0ffc::g_base::g_Describe(v.g_base.clone()),
        }
    }
    pub fn as_record_0cf28bbad229ac19(&self) -> (crate::p_5902f3f65baa0ffc::g_alternate, bool) { if let Self::Record_0cf28bbad229ac19(v) = self { return (v.clone(), true); } (Default::default(), false) }
    pub fn as_record_842e241625f66f80(&self) -> (crate::p_5902f3f65baa0ffc::g_outer, bool) { if let Self::Record_842e241625f66f80(v) = self { return (v.clone(), true); } (Default::default(), false) }
    pub fn append_record_fmt(&self, out: &mut Vec<u8>) { match self {
        Self::Nil => out.extend_from_slice(b"<nil>"),
        Self::Record_0cf28bbad229ac19(v) => { out.push(b'{'); out.extend_from_slice(v.g_label.bytes()); out.push(b'}'); },
        Self::Record_842e241625f66f80(v) => { out.push(b'{'); out.push(b'{'); out.extend_from_slice(v.g_base.g_num.to_string().as_bytes()); out.push(b' '); out.extend_from_slice(v.g_base.g_label.bytes()); out.push(b'}'); out.push(b' '); out.extend_from_slice(v.g_code.to_string().as_bytes()); out.push(b'}'); },
    } }
}
#[derive(Clone, Debug, Default)]
pub enum Closed_eaf370e683e19c7b {
    #[default] Nil,
    Record_842e241625f66f80(crate::p_5902f3f65baa0ffc::g_outer),
}
impl Closed_eaf370e683e19c7b {
    pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) }
    pub fn g_Describe(&self) -> crate::go_string::Str {
        match self {
            Self::Nil => panic!("nil Go scalar interface"),
            Self::Record_842e241625f66f80(v) => crate::p_5902f3f65baa0ffc::g_base::g_Describe(v.g_base.clone()),
        }
    }
}
