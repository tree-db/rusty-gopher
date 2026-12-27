
// Separate live bound bytes only: no Go capacity is inferred from Vec.
impl CursorCore {
    pub(crate) fn observe_retained_domain_bytes(&self)->R<(Option<Vec<u8>>,Option<Vec<u8>>)>{
        if self.closed { return Err(ReaderError::Unsupported("closed retained bounds outside profile")); }
        Ok((self.start.clone(),self.end.clone()))
    }
}
