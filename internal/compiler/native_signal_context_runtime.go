package compiler

const nativeSignalContextRuntime = `
use std::{
    ffi::{c_int, c_ulong},
    io::{self, Write},
};

const SIG_BLOCK: c_int = 0;
const SIG_SETMASK: c_int = 2;
const SIGINT: c_int = 2;
const SIGTERM: c_int = 15;

// This module is target-gated, not an unconditional cross-platform ABI.
// glibc __sigset_t is 1024 bits in unsigned-long words on x86-64 LP64.
#[repr(C)]
struct SignalSet {
    words: [c_ulong; 16],
}
const _: [(); 128] = [(); std::mem::size_of::<SignalSet>()];
const _: [(); 8] = [(); std::mem::align_of::<SignalSet>()];

unsafe extern "C" {
    fn sigemptyset(set: *mut SignalSet) -> c_int;
    fn sigaddset(set: *mut SignalSet, signum: c_int) -> c_int;
    fn pthread_sigmask(how: c_int, set: *const SignalSet, oldset: *mut SignalSet) -> c_int;
    fn sigwait(set: *const SignalSet, signum: *mut c_int) -> c_int;
}

fn fail(reason: &str) -> ! {
    let _ = io::stdout().flush();
    let mut stderr = io::stderr().lock();
    let _ = writeln!(stderr, "unsupported native signal cancellation: {reason}");
    let _ = stderr.flush();
    std::process::exit(2)
}

pub(crate) struct Wait {
    mask: SignalSet,
    saved: SignalSet,
}

impl Wait {
    pub(crate) fn subscribe(signals: &[c_int]) -> Self {
        let mut mask = SignalSet { words: [0; 16] };
        let mut saved = SignalSet { words: [0; 16] };
        // SAFETY: mask/saved are live ABI-sized, aligned signal sets. This
        // closed generated command is single-threaded and masks only the
        // two supported stock signals; there is no async callback.
        unsafe {
            if sigemptyset(&mut mask) != 0 { fail("could not initialize signal set"); }
            for &s in signals {
                if !matches!(s, SIGINT | SIGTERM) || sigaddset(&mut mask, s) != 0 {
                    fail("could not register the proved signal");
                }
            }
            if pthread_sigmask(SIG_BLOCK, &mask, &mut saved) != 0 {
                fail("could not block the proved signal set");
            }
        }
        Self { mask, saved }
    }

    pub(crate) fn receive(&self) -> &'static [u8] {
        let mut received: c_int = 0;
        // SAFETY: the validated set lives through an ordinary synchronous
        // call; received is an aligned out slot. The selected signals
        // remain blocked on this sole command thread.
        if unsafe { sigwait(&self.mask, &mut received) } != 0 {
            fail("could not wait for the proved signal");
        }
        match received {
            SIGINT => b"interrupt signal received",
            SIGTERM => b"terminated signal received",
            _ => fail("received a signal outside the proved set"),
        }
    }

    pub(crate) fn restore(self) {
        // SAFETY: saved was initialized by successful pthread_sigmask on
        // this same thread. In the one-signal profile no second qualifying
        // pending signal can be exposed by restoring the inherited mask.
        if unsafe { pthread_sigmask(SIG_SETMASK, &self.saved, std::ptr::null_mut()) } != 0 {
            fail("could not restore the inherited mask");
        }
    }
}

pub(crate) fn line(bytes: &[u8]) {
    let mut stdout = io::stdout().lock();
    let _ = stdout.write_all(bytes);
    let _ = stdout.write_all(b"\n");
    let _ = stdout.flush();
}
`
