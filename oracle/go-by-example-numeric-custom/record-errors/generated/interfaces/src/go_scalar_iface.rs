#[derive(Clone, Debug, Default)]
pub enum Closed_64f81599c40b60a3 {
    #[default] Nil,
    Record_407d361691faa9fb(crate::p_019ee67c752df1a5::g_circle),
    Record_eaa85ee70b78ae3a(crate::p_019ee67c752df1a5::g_rect),
}
impl Closed_64f81599c40b60a3 {
    pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) }
    pub fn g_area(&self) -> f64 {
        match self {
            Self::Nil => panic!("nil Go scalar interface"),
            Self::Record_407d361691faa9fb(v) => crate::p_019ee67c752df1a5::g_circle::g_area(v.clone()),
            Self::Record_eaa85ee70b78ae3a(v) => crate::p_019ee67c752df1a5::g_rect::g_area(v.clone()),
        }
    }
    pub fn g_perim(&self) -> f64 {
        match self {
            Self::Nil => panic!("nil Go scalar interface"),
            Self::Record_407d361691faa9fb(v) => crate::p_019ee67c752df1a5::g_circle::g_perim(v.clone()),
            Self::Record_eaa85ee70b78ae3a(v) => crate::p_019ee67c752df1a5::g_rect::g_perim(v.clone()),
        }
    }
    pub fn as_record_407d361691faa9fb(&self) -> (crate::p_019ee67c752df1a5::g_circle, bool) { if let Self::Record_407d361691faa9fb(v) = self { return (v.clone(), true); } (Default::default(), false) }
    pub fn append_record_fmt(&self, out: &mut Vec<u8>) { match self {
        Self::Nil => out.extend_from_slice(b"<nil>"),
        Self::Record_407d361691faa9fb(v) => { out.push(b'{'); crate::go_string::append_go_shortest_f64(out, v.g_radius); out.push(b'}'); },
        Self::Record_eaa85ee70b78ae3a(v) => { out.push(b'{'); crate::go_string::append_go_shortest_f64(out, v.g_width); out.push(b' '); crate::go_string::append_go_shortest_f64(out, v.g_height); out.push(b'}'); },
    } }
}
