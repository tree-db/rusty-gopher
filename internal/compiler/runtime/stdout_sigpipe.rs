// The shared exec module constrains this crate to Linux x86_64 GNU.
const SIGPIPE: c_int = 13;
const SIG_UNBLOCK: c_int = 1;
const SIG_DFL: usize = 0;
const SIG_ERR: usize = usize::MAX;
#[repr(C)]
struct SigSet([c_ulong; 16]); // Linux GNU sigset_t
extern "C" {
    fn signal(sig: c_int, handler: usize) -> usize;
    fn raise(sig: c_int) -> c_int;
    fn sigemptyset(set: *mut SigSet) -> c_int;
    fn sigaddset(set: *mut SigSet, sig: c_int) -> c_int;
    fn pthread_sigmask(how: c_int, set: *const SigSet, old: *mut SigSet) -> c_int;
}

// rustygopher:stdout-sigpipe-split
fn stdout_broken_pipe() -> ! {
    // A terminal stdout error is different from an EPIPE writing a child
    // stdin pipe: Go raises the actual signal only on standard output/error.
    // This grammar cannot call os/signal. Stock Go replaces inherited
    // SIG_IGN with its handler for SIGPIPE. Move to the default action here
    // to exit by the same signal, not during ordinary pipe writes.
    unsafe {
        let mut mask = SigSet([0; 16]);
        if sigemptyset(&mut mask) == 0 && sigaddset(&mut mask, SIGPIPE) == 0
            && pthread_sigmask(SIG_UNBLOCK, &mask, ptr::null_mut()) == 0
            && signal(SIGPIPE, SIG_DFL) != SIG_ERR
        {
            let _ = raise(SIGPIPE);
        }
    }
    // Same last resort as Go runtime.dieFromSignal if delivery fails.
    std::process::exit(2)
}

