#[derive(Clone, Copy, Default)]
pub enum RootCutError { #[default] Nil, NonNil }
impl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }
pub trait RootCuts: 'static {
    fn cut_4(receiver: crate::go_memory::Ptr<crate::go_memory_types::Record_9>) -> u16;
}
