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
