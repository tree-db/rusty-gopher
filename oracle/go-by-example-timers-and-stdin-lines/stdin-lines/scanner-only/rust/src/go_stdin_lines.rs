
// Default ScanLines and size bound derived from Go 1.26.3 bufio/scan.go.
// See LICENSE-Go. The only input is the dedicated readable stdin stream.
#[cfg(not(all(target_os="linux",target_arch="x86_64")))]
compile_error!("closed stock stdin ScanLines requires Linux x86_64");
use crate::go_string::Str;
use std::io::{BufRead, ErrorKind, StdinLock, Write};
const MAX_TOKEN: usize = 64 << 10;

pub(crate) struct Scanner {
    input: StdinLock<'static>,
    token: Vec<u8>,
    done: bool,
    error: Option<Str>,
}
impl Scanner {
    pub(crate) fn new() -> Self {
        Self { input: std::io::stdin().lock(), token: Vec::with_capacity(4096), done: false, error: None }
    }
    pub(crate) fn text(&self) -> Str { Str::new(&self.token) }
    pub(crate) fn error(&self) -> Option<Str> { self.error.clone() }
    fn drop_cr(&mut self) {
        if self.token.last() == Some(&b'\r') { self.token.pop(); }
    }
    fn finish(&mut self) -> bool {
        self.done = true;
        if self.token.is_empty() { return false; }
        self.drop_cr();
        true
    }
    pub(crate) fn scan(&mut self) -> bool {
        if self.done { return false; }
        self.token.clear();
        loop {
            let data = match self.input.fill_buf() {
                Ok(d) => d,
                Err(ref e) if e.kind() == ErrorKind::Interrupted => continue,
                Err(e) => {
                    let msg = format!("read /dev/stdin: {}", e);
                    self.error = Some(Str::new(msg.as_bytes()));
                    return self.finish();
                }
            };
            if data.is_empty() { return self.finish(); }
            let span = &data[..data.len().min(MAX_TOKEN - self.token.len())];
            if let Some(n) = span.iter().position(|&b| b == b'\n') {
                self.token.extend_from_slice(&span[..n]);
                self.input.consume(n + 1);
                self.drop_cr();
                return true;
            }
            let used = span.len();
            self.token.extend_from_slice(span);
            self.input.consume(used);
            if self.token.len() == MAX_TOKEN {
                self.done = true;
                self.error = Some(Str::new(b"bufio.Scanner: token too long"));
                return false;
            }
        }
    }
}

pub(crate) fn line(parts: &[Str]) {
    crate::go_string::line(parts);
    let _ = std::io::stdout().flush();
}
pub(crate) fn error_line(parts: &[Str]) {
    let mut err = std::io::stderr().lock();
    for (i, part) in parts.iter().enumerate() {
        if i != 0 { let _ = err.write_all(b" "); }
        let _ = err.write_all(part.bytes());
    }
    let _ = err.write_all(b"\n");
    let _ = err.flush();
}
