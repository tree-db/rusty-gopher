package compiler

import "strings"

// Only the checked live-file profile can make the OS overwrite the
// reusable byte storage directly. A Reader whose backing is opaque still
// receives its ordinary Go slice and retains the existing ABI.
func (c *Compiler) jsonV1LiveRefillRuntime(runtime []byte) []byte {
	if len(c.jsonV1StdinImports) == 0 {
		return runtime
	}
	src := string(runtime)
	src = replaceJSONV1Live(src, "    go_capacity: usize,\n    sticky: Option<End>,",
		"    go_capacity: usize,\n    fd_refill: Vec<u8>,\n    sticky: Option<End>,")
	src = replaceJSONV1Live(src, "            go_capacity: 0, sticky: None,",
		"            go_capacity: 0, fd_refill: Vec::new(), sticky: None,")
	const old = "let dst = Slice::<u8>::make(spare, None);\nlet (n, err) = self.reader.read(dst.clone());\n" +
		"assert!(n >= 0 && (n as usize) <= spare, \"proved ordinary Reader count\");\n" +
		"dst.with_values(|read| self.buffer.extend_from_slice(&read[..n as usize]));"
	var matched bool
	for _, indent := range []string{"            ", "        "} {
		block := "\n" + indent + strings.ReplaceAll(old, "\n", "\n"+indent)
		if strings.Contains(src, block) {
			if matched {
				fail("stdlib-profile", "ambiguous live JSON window refill")
			}
			src = replaceJSONV1Live(src, block, "\n"+indent+"let err = self.refill_confirmed_fd(spare);")
			matched = true
		}
	}
	if !matched {
		fail("stdlib-profile", "missing exact live JSON window refill")
	}
	src = replaceJSONV1Live(src, "    fn stop<T>(&mut self, end: End) -> Result<T, End> {",
		jsonV1FDRefillMethod+"    fn stop<T>(&mut self, end: End) -> Result<T, End> {")
	return []byte(src)
}

const jsonV1FDRefillMethod = `
    fn refill_confirmed_fd(&mut self, spare: usize) -> GError {
        if let Some(file) = self.reader.checked_os_file() {
            // Retain the initialized storage through short reads. The
            // logical Go refill window does not change with this allocation.
            if self.fd_refill.len() < spare {
                self.fd_refill.resize(spare, 0);
            }
            use crate::go_live_input_file::FileRead;
            return match file.read(&mut self.fd_refill[..spare]) {
                FileRead::Count(n) => {
                    assert!(n <= spare, "proved native Reader count");
                    self.buffer.extend_from_slice(&self.fd_refill[..n]);
                    None
                }
                FileRead::Eof => crate::go_io::eof(),
                FileRead::Error(err) => crate::go_error::new_os_path(err),
            };
        }
        let dst = Slice::<u8>::make(spare, None);
        let (n, err) = self.reader.read(dst.clone());
        assert!(n >= 0 && (n as usize) <= spare, "proved ordinary Reader count");
        dst.with_values(|read| self.buffer.extend_from_slice(&read[..n as usize]));
        err
    }

`
