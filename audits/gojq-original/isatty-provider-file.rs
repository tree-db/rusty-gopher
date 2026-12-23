// Separate replay of the same safe File::is_terminal predicate already present
// in GoJQ's prepared inherited-output Writer. Not an emitted runtime module.
#[cfg(all(target_os = "linux", target_arch = "x86_64", target_env = "gnu"))]
pub(crate) fn is_terminal(file: &std::fs::File) -> bool {
    use std::io::IsTerminal;
    file.is_terminal()
}

// The authenticated Go module's selected POSIX body returns false.
// The separate authored caller provides the actual direct descriptor lease.
#[cfg(all(target_os = "linux", target_arch = "x86_64", target_env = "gnu"))]
pub(crate) fn is_cygwin_terminal(_file: &std::fs::File) -> bool {
    false
}
