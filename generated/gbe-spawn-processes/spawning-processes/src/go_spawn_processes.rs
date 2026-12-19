use crate::go_env_command::Environment;
use crate::go_exec_replace::{command_environment, errno_text, execve, find, go_panic};
use std::{
    ffi::{c_char, c_int, c_ulong, CString, OsStr},
    io::{self, Read, Write},
    os::unix::{ffi::OsStrExt, process::{CommandExt, ExitStatusExt}},
    process::{Child, Command, ExitStatus, Stdio},
    ptr,
};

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

fn unsupported_profile(why: &[u8]) -> ! {
    let mut w = io::stderr().lock();
    let _ = w.write_all(b"unsupported process-spawn profile: ");
    let _ = w.write_all(why);
    let _ = w.write_all(b"\n");
    std::process::exit(125)
}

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

pub(crate) enum Failure {
    Lookup(Vec<u8>),
    Exit(ExitStatus),
    Other(Vec<u8>),
}

impl Failure {
    pub(crate) fn is_lookup(&self) -> bool { matches!(self, Self::Lookup(_)) }
    pub(crate) fn is_exit(&self) -> bool { matches!(self, Self::Exit(_)) }

    pub(crate) fn exit_code(&self) -> i32 {
        match self {
            Self::Exit(s) => s.code().unwrap_or(-1),
            _ => unreachable!("checked ExitError branch"),
        }
    }
    pub(crate) fn text(&self) -> Vec<u8> {
        match self {
            Self::Lookup(s) | Self::Other(s) => s.clone(),
            Self::Exit(s) => {
                if let Some(code) = s.code() { return format!("exit status {code}").into_bytes(); }
                let sig = s.signal().unwrap_or(0);
                let extra = if s.core_dumped() { " (core dumped)" } else { "" };
                format!("signal: {}{extra}", signal_text(sig)).into_bytes()
            }
        }
    }
}

pub(crate) fn panic_error(err: &Failure) -> ! { go_panic(b"", &err.text()) }

pub(crate) fn print_line(parts: &[&[u8]]) {
    let result = (|| -> io::Result<()> {
        let mut w = io::stdout().lock();
        for (i, p) in parts.iter().enumerate() {
            if i != 0 { w.write_all(b" ")?; }
            w.write_all(p)?;
        }
        w.write_all(b"\n")?;
        w.flush()
    })();
    if result.as_ref().is_err_and(|e| e.kind() == io::ErrorKind::BrokenPipe) {
        stdout_broken_pipe();
    }
}

struct ExecVector {
    _strings: Vec<CString>,
    pointers: Vec<*const c_char>,
}

impl ExecVector {
    fn from_bytes<'a>(items: impl Iterator<Item = &'a [u8]>) -> io::Result<Self> {
        let strings = items.map(CString::new).collect::<Result<Vec<_>, _>>()
            .map_err(|_| io::Error::from_raw_os_error(22))?;
        let pointers = strings.iter().map(|s| s.as_ptr()).chain(std::iter::once(ptr::null())).collect();
        Ok(Self { _strings: strings, pointers })
    }
    fn as_ptr(&self) -> *const *const c_char { self.pointers.as_ptr() }
}

fn discard_stderr(mut stderr: impl Read) -> io::Result<()> {
    let mut scratch = [0u8; 8192];
    loop {
        match stderr.read(&mut scratch) {
            Ok(0) => return Ok(()),
            Ok(_) => {}
            Err(ref e) if e.kind() == io::ErrorKind::Interrupted => {}
            Err(e) => return Err(e),
        }
    }
}

fn copier_error(e: io::Error) -> Failure {
    Failure::Other([b"read |0: ".as_slice(), &errno_text(e.raw_os_error().unwrap_or(5))].concat())
}

// Match Cmd.Wait: a failed wait or a nonzero exit wins over copying errors.
fn select_output_failure(status: io::Result<ExitStatus>, copy_error: Option<Failure>) -> Option<Failure> {
    match status {
        Err(e) => Some(Failure::Other(errno_text(e.raw_os_error().unwrap_or(5)))),
        Ok(s) if !s.success() => Some(Failure::Exit(s)),
        Ok(_) => copy_error,
    }
}

#[cfg(test)]
mod output_failure_tests {
    use super::*;

    fn synthetic_copy_error() -> Option<Failure> {
        Some(copier_error(io::Error::from_raw_os_error(5)))
    }

    #[test]
    fn wait_failure_wins_over_copier_failure() {
        let err = select_output_failure(Err(io::Error::from_raw_os_error(9)), synthetic_copy_error())
            .expect("failed wait must return an error");
        assert!(!err.is_exit() && !err.is_lookup());
        assert_eq!(err.text().as_slice(), b"bad file descriptor");
    }

    #[test]
    fn nonzero_exit_wins_over_copier_failure() {
        let err = select_output_failure(Ok(ExitStatus::from_raw(23 << 8)), synthetic_copy_error())
            .expect("nonzero exit must return an error");
        assert!(err.is_exit() && !err.is_lookup());
        assert_eq!(err.exit_code(), 23);
        assert_eq!(err.text().as_slice(), b"exit status 23");
    }

    #[test]
    fn successful_wait_reports_only_the_copier_failure() {
        let status = ExitStatus::from_raw(0);
        let err = select_output_failure(Ok(status), synthetic_copy_error())
            .expect("successful wait must forward the copier failure");
        assert!(!err.is_exit() && !err.is_lookup());
        assert_eq!(err.text().as_slice(), b"read |0: input/output error");
        assert!(select_output_failure(Ok(status), None).is_none());
    }
}

// The raw pointers refer into immutable CString heap allocations owned by
// the same vector. Its pointees do not move and nobody mutates them. Only
// the executing child reads the pointers after synchronous fork.
unsafe impl Send for ExecVector {}
unsafe impl Sync for ExecVector {}

pub(crate) struct CheckedCommand {
    file: Result<CString, Failure>,
    argv: &'static [&'static [u8]],
    env: Environment,
}

pub(crate) enum PipeOrder {
    StdinFirst,
    StdoutFirst,
}

fn unavailable_pipe() -> ! {
    go_panic(b"", b"runtime error: invalid memory address or nil pointer dereference")
}

fn reserve_go_poll_descriptors() -> (io::PipeReader, io::PipeWriter) {
    // Stock Go registers the first successful Pipe with its runtime epoll
    // and wake descriptor. Reserve that fd budget with two CLOEXEC ends.
    // Unlike the actual command pipes this budget is not given to the child.
    io::pipe().unwrap_or_else(|_| unsupported_profile(b"insufficient Go pipe-poller descriptor headroom"))
}

impl CheckedCommand {
    pub(crate) fn new(name: &[u8], prefix: &[u8], argv: &'static [&'static [u8]]) -> Self {
        let env = command_environment();
        // Go Command does the lookup at construction, not after its pipes open.
        let file = find(name, &env)
            .map_err(|msg| Failure::Lookup([prefix, msg].concat()));
        Self { file, argv, env }
    }

    fn start(self, stdin: Stdio, stdout: Stdio, stderr: Stdio) -> Result<Child, Failure> {
        let file = self.file?;
        let native = |op: &[u8], e: io::Error| {
            Failure::Other([op, b" ", file.as_bytes(), b": ", &errno_text(e.raw_os_error().unwrap_or(5))].concat())
        };
        let records = self.env.into_records();
        let args = ExecVector::from_bytes(self.argv.iter().copied()).map_err(|e| native(b"fork/exec",e))?;
        let vars = ExecVector::from_bytes(records.iter().map(Vec::as_slice)).map_err(|e| native(b"fork/exec",e))?;
        let mut cmd = Command::new(OsStr::from_bytes(file.as_bytes()));
        cmd.stdin(stdin).stdout(stdout).stderr(stderr);
        let child_file = file.clone();
        // std owns the fork, descriptors, error reporting pipe and child PID.
        // This hook either succeeds at direct execve or returns its errno:
        // it never falls through to libc's execvp and shell fallback. The
        // hook only reads prepared immutable storage, calls execve, and
        // returns the captured errno. No allocation, lock, or I/O in the hook.
        unsafe {
            cmd.pre_exec(move || {
                execve(child_file.as_ptr(), args.as_ptr(), vars.as_ptr());
                Err(io::Error::last_os_error())
            });
        }
        cmd.spawn().map_err(|e| native(b"fork/exec",e))
    }

    pub(crate) fn output(self) -> (Vec<u8>, Option<Failure>) {
        let mut child = match self.start(Stdio::null(), Stdio::piped(), Stdio::piped()) {
            Ok(child) => child,
            Err(e) => return (Vec::new(), Some(e)),
        };
        // Go's Output drains stderr into a bounded prefix/suffix saver.
        // This subset cannot read ExitError.Stderr, so discard its contents
        // but keep a real pipe and drain it independently of stdout.
        let (report, errors) = std::sync::mpsc::sync_channel(2);
        let stdout_reader = child.stdout.take().and_then(|mut stdout| {
            let tx = report.clone();
            match std::thread::Builder::new().spawn(move || {
                let mut bytes = Vec::new();
                if let Err(e) = stdout.read_to_end(&mut bytes) {
                    let _ = tx.send(copier_error(e));
                }
                bytes
            }) {
                Ok(thread) => Some(thread),
                Err(e) => {
                    // The unscheduled closure drops its stdout handle.
                    let _ = report.send(Failure::Other(errno_text(e.raw_os_error().unwrap_or(5))));
                    None
                }
            }
        });
        let stderr_drainer = child.stderr.take().and_then(|stderr| {
            let tx = report.clone();
            match std::thread::Builder::new().spawn(move || {
                if let Err(e) = discard_stderr(stderr) { let _ = tx.send(copier_error(e)); }
            }) {
                Ok(thread) => Some(thread),
                Err(e) => {
                    // The unscheduled closure drops its stderr handle.
                    let _ = report.send(Failure::Other(errno_text(e.raw_os_error().unwrap_or(5))));
                    None
                }
            }
        });
        // Go Wait reaps the direct child before waiting for its pipe
        // copiers. Its descendants may still be writing to either pipe
        // and can even depend on the direct child's completed wait.
        let status = child.wait();
        let (stdout, stdout_join_failed) = match stdout_reader.map(|thread| thread.join()) {
            Some(Ok(bytes)) => (bytes, false),
            Some(Err(_)) => (Vec::new(), true),
            None => (Vec::new(), false),
        };
        let stderr_join_failed = stderr_drainer.is_some_and(|thread| thread.join().is_err());
        let copy_error = errors.try_recv().ok().or_else(|| {
            (stdout_join_failed || stderr_join_failed)
                .then(|| Failure::Other(b"output copy thread failed".to_vec()))
        });
        (stdout, select_output_failure(status, copy_error))
    }

    pub(crate) fn pipe_input_output(self, input: &[u8], order: PipeOrder) -> Vec<u8> {
        // Go allocates both handles in source order even if lookup failed.
        // Allocate and own the two actual pipes separately from Start, so a
        // missing interface is not mistaken for a successfully allocated
        // handle that Go's failed Start closes.
        let first = io::pipe().ok();
        let poll_budget = first.as_ref().map(|_| reserve_go_poll_descriptors());
        let second = io::pipe().ok();
        let _poll_budget = poll_budget.or_else(|| second.as_ref().map(|_| reserve_go_poll_descriptors()));
        let (stdin, stdout) = match order {
            PipeOrder::StdinFirst => (first, second),
            PipeOrder::StdoutFirst => (second, first),
        };
        let (child_stdin, parent_stdin) = match stdin {
            Some((reader, writer)) => (Stdio::from(reader), Some(writer)),
            None => (Stdio::null(), None),
        };
        let (child_stdout, parent_stdout) = match stdout {
            Some((reader, writer)) => (Stdio::from(writer), Some(reader)),
            None => (Stdio::null(), None),
        };
        let Ok(mut child) = self.start(child_stdin, child_stdout, Stdio::null()) else {
            if parent_stdin.is_none() || parent_stdout.is_none() { unavailable_pipe(); }
            // Start failed with both interfaces present. Go closes their
            // endpoints; the source ignores all further I/O/Wait errors.
            return Vec::new();
        };
        let Some(mut writer) = parent_stdin else { unavailable_pipe(); };
        let _ = writer.write_all(input);
        drop(writer);
        let Some(mut reader) = parent_stdout else { unavailable_pipe(); };
        let mut bytes = Vec::new();
        let _ = reader.read_to_end(&mut bytes);
        let _ = child.wait();
        bytes
    }
}

fn signal_text(x: i32) -> String { match x {
1 => "hangup".into(),
2 => "interrupt".into(),
3 => "quit".into(),
4 => "illegal instruction".into(),
5 => "trace/breakpoint trap".into(),
6 => "aborted".into(),
7 => "bus error".into(),
8 => "floating point exception".into(),
9 => "killed".into(),
10 => "user defined signal 1".into(),
11 => "segmentation fault".into(),
12 => "user defined signal 2".into(),
13 => "broken pipe".into(),
14 => "alarm clock".into(),
15 => "terminated".into(),
16 => "stack fault".into(),
17 => "child exited".into(),
18 => "continued".into(),
19 => "stopped (signal)".into(),
20 => "stopped".into(),
21 => "stopped (tty input)".into(),
22 => "stopped (tty output)".into(),
23 => "urgent I/O condition".into(),
24 => "CPU time limit exceeded".into(),
25 => "file size limit exceeded".into(),
26 => "virtual timer expired".into(),
27 => "profiling timer expired".into(),
28 => "window changed".into(),
29 => "I/O possible".into(),
30 => "power failure".into(),
31 => "bad system call".into(),
32 => "signal 32".into(),
33 => "signal 33".into(),
34 => "signal 34".into(),
35 => "signal 35".into(),
36 => "signal 36".into(),
37 => "signal 37".into(),
38 => "signal 38".into(),
39 => "signal 39".into(),
40 => "signal 40".into(),
41 => "signal 41".into(),
42 => "signal 42".into(),
43 => "signal 43".into(),
44 => "signal 44".into(),
45 => "signal 45".into(),
46 => "signal 46".into(),
47 => "signal 47".into(),
48 => "signal 48".into(),
49 => "signal 49".into(),
50 => "signal 50".into(),
51 => "signal 51".into(),
52 => "signal 52".into(),
53 => "signal 53".into(),
54 => "signal 54".into(),
55 => "signal 55".into(),
56 => "signal 56".into(),
57 => "signal 57".into(),
58 => "signal 58".into(),
59 => "signal 59".into(),
60 => "signal 60".into(),
61 => "signal 61".into(),
62 => "signal 62".into(),
63 => "signal 63".into(),
64 => "signal 64".into(),
_ => format!("signal {}", x),
} }
