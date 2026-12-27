
// Candidate-only separate lower snapshot. The checked derived read owns
// one live cursor and its original parent; no closed or nonnil-error state
// is admitted by this component.
impl CursorCore {
    pub(crate) fn valid_observations(&self) -> R<(bool, bool)> {
        if self.closed { return Err(ReaderError::Unsupported("closed iterator observation outside profile")); }
        let present = self.current.is_some();
        let error_nil = self.error.is_none();
        if !error_nil { return Err(ReaderError::Unsupported("nonnil iterator error identity unproved")); }
        Ok((present, error_nil))
    }
}
