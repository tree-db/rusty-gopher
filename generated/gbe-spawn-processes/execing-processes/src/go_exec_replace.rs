// Closed Linux/AMD64 command replacement: current process, no shell or host-Go callback.
#[cfg(not(all(target_os="linux",target_arch="x86_64",target_env="gnu")))]
compile_error!("process replacement requires Linux GNU x86_64");
use crate::go_env_command::Environment;
use std::{ffi::{c_char,c_int,c_long,CString,OsStr},io::{self,Write},os::unix::ffi::OsStrExt,
           path::{Component,Path,PathBuf},ptr};

extern "C" {
    pub(crate) fn execve(path:*const c_char,argv:*const *const c_char,env:*const *const c_char)->c_int;
    fn syscall(n:c_long,...)->c_long;
    fn signal(sig:c_int, handler:usize)->usize;
}
fn unsupported(msg:&[u8])->! {
    let mut e=io::stderr().lock(); let _=e.write_all(b"unsupported process-replacement profile: ");
    let _=e.write_all(msg); let _=e.write_all(b"\n"); std::process::exit(125)
}
pub(crate) fn go_panic(prefix:&[u8], msg:&[u8])->! {
    let mut e=io::stderr().lock(); let _=e.write_all(b"panic: ");
    for &b in prefix.iter().chain(msg) { let _=e.write_all(&[b]); if b==b'\n'{let _=e.write_all(b"\t");} }
    let _=e.write_all(b"\n"); std::process::exit(2)
}
// Match filepath.Join's lexical cleaning; a PATH component containing ".."
// is cleaned even when the removed component is a symlink or does not exist.
fn candidate(dir:&[u8],file:&[u8])->PathBuf {
    let mut cleaned=PathBuf::new();
    for c in Path::new(OsStr::from_bytes(dir)).components() {
        match c {
            Component::RootDir=>cleaned.push("/"),
            Component::ParentDir => {
                if cleaned.file_name().is_some(){cleaned.pop();}
                else if !cleaned.is_absolute(){cleaned.push("..");}
            }
            Component::Normal(v)=>cleaned.push(v),
            Component::CurDir=>(),
            Component::Prefix(_)=>unreachable!(),
        }
    }
    cleaned.push(OsStr::from_bytes(file)); cleaned
}
pub(crate) fn find(file:&[u8], env:&Environment)->Result<CString,&'static [u8]> {
    let search=env.get(b"PATH");
    if !search.is_empty() {
        for dir in search.split(|&b| b==b':') {
            let path=candidate(dir,file);
            let Ok(meta)=std::fs::metadata(&path) else {continue};
            if meta.is_dir(){continue}
            let Ok(cpath)=CString::new(path.as_os_str().as_bytes()) else {continue};
            // Go first tries faccessat2(AT_FDCWD, name, X_OK, AT_EACCESS).
            // The qualified profile requires this syscall; don't substitute a
            // guessed access decision if the kernel/host policy lacks it.
            let status=unsafe{syscall(439,-100 as c_int,cpath.as_ptr(),1 as c_int,0x200 as c_int)};
            if status!=0 {
                match io::Error::last_os_error().raw_os_error() {
                    Some(38|1)=>unsupported(b"effective-access syscall unavailable"),
                    _=>continue,
                }
            }
            if !path.is_absolute(){
                return Err(b"cannot run executable found relative to current directory")
            }
            return Ok(cpath)
        }
    }
    Err(b"executable file not found in $PATH")
}
pub(crate) fn command_environment()->Environment {
    let env=Environment::capture();
    if env.get(b"GODEBUG").split(|&b|b==b',').any(|v|v.starts_with(b"execerrdot=")){
        unsupported(b"GODEBUG execerrdot override")
    }
    env
}
pub(crate) fn replace(name:&[u8],error_prefix:&[u8],argv:&[&[u8]])->! {
    let env=command_environment();
    let file=find(name,&env).unwrap_or_else(|why|go_panic(error_prefix,why));
    // Preserve argv[0], non-UTF-8 bytes, duplicate-key Go policy, environment
    // order, descriptors, cwd and PID. Unlike execvp/CommandExt::exec there
    // is no ENOEXEC retry through /bin/sh.
    let args:Vec<CString>=argv.iter().map(|a|CString::new(*a).unwrap_or_else(|_|go_panic(b"",b"invalid argument"))).collect();
    let vars:Vec<CString>=env.into_records().into_iter().map(|r|CString::new(r).expect("C environ has no embedded NUL")).collect();
    let pointers=|v:&[CString]| v.iter().map(|s|s.as_ptr()).chain(std::iter::once(ptr::null())).collect::<Vec<_>>();
    let av=pointers(&args); let ev=pointers(&vars);
    // Rust starts with SIGPIPE ignored. Go's own SIGPIPE handler is reset by
    // exec to the default action. Preserve Go's behavior in the new image.
    unsafe {
        if signal(13,0)==usize::MAX {unsupported(b"SIGPIPE reset failed")}
        execve(file.as_ptr(),av.as_ptr(),ev.as_ptr());
    }
    let err=io::Error::last_os_error().raw_os_error().unwrap_or(5);
    go_panic(b"",&errno_text(err))
}

pub(crate) fn errno_text(x: i32) -> Vec<u8> { match x {
1 => b"operation not permitted".to_vec(),
2 => b"no such file or directory".to_vec(),
3 => b"no such process".to_vec(),
4 => b"interrupted system call".to_vec(),
5 => b"input/output error".to_vec(),
6 => b"no such device or address".to_vec(),
7 => b"argument list too long".to_vec(),
8 => b"exec format error".to_vec(),
9 => b"bad file descriptor".to_vec(),
10 => b"no child processes".to_vec(),
11 => b"resource temporarily unavailable".to_vec(),
12 => b"cannot allocate memory".to_vec(),
13 => b"permission denied".to_vec(),
14 => b"bad address".to_vec(),
15 => b"block device required".to_vec(),
16 => b"device or resource busy".to_vec(),
17 => b"file exists".to_vec(),
18 => b"invalid cross-device link".to_vec(),
19 => b"no such device".to_vec(),
20 => b"not a directory".to_vec(),
21 => b"is a directory".to_vec(),
22 => b"invalid argument".to_vec(),
23 => b"too many open files in system".to_vec(),
24 => b"too many open files".to_vec(),
25 => b"inappropriate ioctl for device".to_vec(),
26 => b"text file busy".to_vec(),
27 => b"file too large".to_vec(),
28 => b"no space left on device".to_vec(),
29 => b"illegal seek".to_vec(),
30 => b"read-only file system".to_vec(),
31 => b"too many links".to_vec(),
32 => b"broken pipe".to_vec(),
33 => b"numerical argument out of domain".to_vec(),
34 => b"numerical result out of range".to_vec(),
35 => b"resource deadlock avoided".to_vec(),
36 => b"file name too long".to_vec(),
37 => b"no locks available".to_vec(),
38 => b"function not implemented".to_vec(),
39 => b"directory not empty".to_vec(),
40 => b"too many levels of symbolic links".to_vec(),
41 => b"errno 41".to_vec(),
42 => b"no message of desired type".to_vec(),
43 => b"identifier removed".to_vec(),
44 => b"channel number out of range".to_vec(),
45 => b"level 2 not synchronized".to_vec(),
46 => b"level 3 halted".to_vec(),
47 => b"level 3 reset".to_vec(),
48 => b"link number out of range".to_vec(),
49 => b"protocol driver not attached".to_vec(),
50 => b"no CSI structure available".to_vec(),
51 => b"level 2 halted".to_vec(),
52 => b"invalid exchange".to_vec(),
53 => b"invalid request descriptor".to_vec(),
54 => b"exchange full".to_vec(),
55 => b"no anode".to_vec(),
56 => b"invalid request code".to_vec(),
57 => b"invalid slot".to_vec(),
58 => b"errno 58".to_vec(),
59 => b"bad font file format".to_vec(),
60 => b"device not a stream".to_vec(),
61 => b"no data available".to_vec(),
62 => b"timer expired".to_vec(),
63 => b"out of streams resources".to_vec(),
64 => b"machine is not on the network".to_vec(),
65 => b"package not installed".to_vec(),
66 => b"object is remote".to_vec(),
67 => b"link has been severed".to_vec(),
68 => b"advertise error".to_vec(),
69 => b"srmount error".to_vec(),
70 => b"communication error on send".to_vec(),
71 => b"protocol error".to_vec(),
72 => b"multihop attempted".to_vec(),
73 => b"RFS specific error".to_vec(),
74 => b"bad message".to_vec(),
75 => b"value too large for defined data type".to_vec(),
76 => b"name not unique on network".to_vec(),
77 => b"file descriptor in bad state".to_vec(),
78 => b"remote address changed".to_vec(),
79 => b"can not access a needed shared library".to_vec(),
80 => b"accessing a corrupted shared library".to_vec(),
81 => b".lib section in a.out corrupted".to_vec(),
82 => b"attempting to link in too many shared libraries".to_vec(),
83 => b"cannot exec a shared library directly".to_vec(),
84 => b"invalid or incomplete multibyte or wide character".to_vec(),
85 => b"interrupted system call should be restarted".to_vec(),
86 => b"streams pipe error".to_vec(),
87 => b"too many users".to_vec(),
88 => b"socket operation on non-socket".to_vec(),
89 => b"destination address required".to_vec(),
90 => b"message too long".to_vec(),
91 => b"protocol wrong type for socket".to_vec(),
92 => b"protocol not available".to_vec(),
93 => b"protocol not supported".to_vec(),
94 => b"socket type not supported".to_vec(),
95 => b"operation not supported".to_vec(),
96 => b"protocol family not supported".to_vec(),
97 => b"address family not supported by protocol".to_vec(),
98 => b"address already in use".to_vec(),
99 => b"cannot assign requested address".to_vec(),
100 => b"network is down".to_vec(),
101 => b"network is unreachable".to_vec(),
102 => b"network dropped connection on reset".to_vec(),
103 => b"software caused connection abort".to_vec(),
104 => b"connection reset by peer".to_vec(),
105 => b"no buffer space available".to_vec(),
106 => b"transport endpoint is already connected".to_vec(),
107 => b"transport endpoint is not connected".to_vec(),
108 => b"cannot send after transport endpoint shutdown".to_vec(),
109 => b"too many references: cannot splice".to_vec(),
110 => b"connection timed out".to_vec(),
111 => b"connection refused".to_vec(),
112 => b"host is down".to_vec(),
113 => b"no route to host".to_vec(),
114 => b"operation already in progress".to_vec(),
115 => b"operation now in progress".to_vec(),
116 => b"stale file handle".to_vec(),
117 => b"structure needs cleaning".to_vec(),
118 => b"not a XENIX named type file".to_vec(),
119 => b"no XENIX semaphores available".to_vec(),
120 => b"is a named type file".to_vec(),
121 => b"remote I/O error".to_vec(),
122 => b"disk quota exceeded".to_vec(),
123 => b"no medium found".to_vec(),
124 => b"wrong medium type".to_vec(),
125 => b"operation canceled".to_vec(),
126 => b"required key not available".to_vec(),
127 => b"key has expired".to_vec(),
128 => b"key has been revoked".to_vec(),
129 => b"key was rejected by service".to_vec(),
130 => b"owner died".to_vec(),
131 => b"state not recoverable".to_vec(),
132 => b"operation not possible due to RF-kill".to_vec(),
133 => b"errno 133".to_vec(),
_ => format!("errno {}", x).into_bytes(),
} }
