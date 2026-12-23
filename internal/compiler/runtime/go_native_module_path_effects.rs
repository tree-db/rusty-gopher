// Linux module-loader effects used only at checked nil/error-guarded inputs.
// The component walker is adapted from Go 1.26.3 path/filepath/symlink.go
// (Copyright 2012 The Go Authors; see GO-MODULE-PATH-LICENSE.txt).
#[cfg(not(all(target_os = "linux", target_arch = "x86_64")))]
compile_error!("native module path effects require the pinned linux/amd64 profile");

use crate::go_string::Str;
use std::ffi::OsStr;
use std::{fs, io};
use std::os::unix::ffi::OsStrExt;
use std::path::Path;

pub(crate) fn home() -> Option<Str> {
    let env = std::env::var_os("HOME")?;
    let bytes = env.as_os_str().as_bytes();
    if bytes.is_empty() { None } else { Some(Str::new(bytes)) }
}

// Go linux Readlink and Lstat both ignore EINTR.
fn retry_eintr<T>(mut op: impl FnMut() -> io::Result<T>) -> io::Result<T> {
    loop {
        match op() {
            Err(e) if e.raw_os_error() == Some(4) => continue,
            result => return result,
        }
    }
}

pub(crate) fn executable() -> Option<Str> {
    let exe = retry_eintr(|| fs::read_link("/proc/self/exe")).ok()?;
    let bytes = exe.as_os_str().as_bytes();
    Some(Str::new(bytes.strip_suffix(b" (deleted)").unwrap_or(bytes)))
}

fn raw_path(bytes: &[u8]) -> &Path {
    Path::new(OsStr::from_bytes(bytes))
}

fn last_separator_after_root(dest: &[u8], boundary: usize) -> Option<usize> {
    dest.get(boundary..)?.iter().rposition(|&b| b == b'/').map(|i| boundary + i)
}

pub(crate) fn eval_symlinks(value: Str) -> Option<Str> {
    let mut pending = value.bytes().to_vec();
    let mut root = if pending.first() == Some(&b'/') { 1usize } else { 0 };
    let mut dest = pending[..root].to_vec();
    let mut end = root;
    let mut links = 0u16;
    while end < pending.len() {
        let mut start = end;
        while pending.get(start) == Some(&b'/') { start += 1; }
        end = start;
        while pending.get(end).is_some_and(|&x| x != b'/') { end += 1; }
        let part = &pending[start..end];
        if part.is_empty() { break; }
        if part == b"." { continue; }
        if part == b".." {
            match last_separator_after_root(&dest, root) {
                Some(i) if &dest[i + 1..] != b".." => dest.truncate(i),
                _ => {
                    if dest.len() > root { dest.push(b'/'); }
                    dest.extend_from_slice(b"..");
                }
            }
            continue;
        }
        if !dest.is_empty() && dest.last() != Some(&b'/') { dest.push(b'/'); }
        dest.extend_from_slice(part);

        let ft = retry_eintr(|| fs::symlink_metadata(raw_path(&dest))).ok()?.file_type();
        if !ft.is_symlink() {
            if !ft.is_dir() && end < pending.len() { return None; }
            continue;
        }

        links += 1;
        if links > 255 { return None; }
        let target = retry_eintr(|| fs::read_link(raw_path(&dest))).ok()?;
        let target = target.as_os_str().as_bytes();
        let mut remaining = target.to_vec();
        remaining.extend_from_slice(&pending[end..]);
        if target.first() == Some(&b'/') {
            root = 1;
            dest.clear();
            dest.push(b'/');
            end = 1;
        } else {
            let previous = last_separator_after_root(&dest, root).unwrap_or(root);
            dest.truncate(previous);
            end = 0;
        }
        pending = remaining;
    }

    // Go finishes with Clean, not another filesystem operation. Join one
    // nonempty operand uses that exact byte Clean; Clean("") is "." rather
    // than the empty value returned by an all-empty Join.
    Some(if dest.is_empty() { Str::new(b".") } else { crate::go_lexical_paths::join(&[Str::new(&dest)]) })
}
