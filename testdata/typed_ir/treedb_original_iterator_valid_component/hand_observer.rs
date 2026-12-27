
// The existing hand boolean method is not called by this candidate.
// Separately sample the two scalar observations for the generated method.
pub(crate) fn valid_observations(_:&Database,c:&Cursor)->Outcome<(bool,bool),RootRole>{
    cursor_result(c.core.valid_observations())
}
