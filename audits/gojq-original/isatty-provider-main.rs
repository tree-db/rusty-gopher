#[path = "isatty-provider-file.rs"]
mod provider;

fn main() -> std::io::Result<()> {
    use std::os::fd::AsFd;

    let stdout = std::io::stdout();
    let lease = std::fs::File::from(stdout.as_fd().try_clone_to_owned()?);
    eprintln!("{} {}", provider::is_terminal(&lease), provider::is_cygwin_terminal(&lease));
    Ok(())
}
