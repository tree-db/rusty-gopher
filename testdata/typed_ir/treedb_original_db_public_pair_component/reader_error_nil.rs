
// Separate source-authenticated nilness observation, not an error identity.
impl CursorCore {
    pub(crate) fn observe_error_nil(&self) -> R<bool> {
        if self.closed { return Err(ReaderError::Unsupported("closed iterator observation outside profile")); }
        Ok(self.error.is_none())
    }
}
