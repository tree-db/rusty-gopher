#[derive(Clone, Copy, Default)]
pub enum RootCutError { #[default] Nil, NonNil }
impl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }
pub trait RootCuts: 'static {
    fn cut_4(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;
}
