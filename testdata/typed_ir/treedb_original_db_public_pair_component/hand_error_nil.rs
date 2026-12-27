
// Independent non-Go bool observation; no original error value is conveyed.
pub(crate) fn observe_error_nil(_:&Database,c:&Cursor)->Outcome<bool,RootRole>{
    cursor_result(c.core.observe_error_nil())
}
