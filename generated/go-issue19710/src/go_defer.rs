
#[cfg(not(panic = "unwind"))]
compile_error!("Go static defer requires Rust panic=unwind");

#[derive(Default)]
pub(crate) struct Defers(Vec<Box<dyn FnOnce()>>);
impl Defers {
    pub(crate) fn push(&mut self, action: impl FnOnce() + 'static) {
        self.0.push(Box::new(action));
    }
}
impl Drop for Defers {
    fn drop(&mut self) {
        while let Some(action) = self.0.pop() {
            action();
        }
    }
}
