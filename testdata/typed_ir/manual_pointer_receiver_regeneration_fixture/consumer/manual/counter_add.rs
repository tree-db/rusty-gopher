pub(super) fn invoke(receiver: super::Receiver<'_>, delta: super::Arg0) -> super::Result0 {
    if receiver.is_nil() {
        return delta.wrapping_add(1);
    }
    let mut current = receiver.load();
    current.f_0_g_Base = current.f_0_g_Base.wrapping_add(delta.wrapping_mul(current.f_1_g_Step));
    let result = current.f_0_g_Base;
    receiver.store(current);
    result
}
