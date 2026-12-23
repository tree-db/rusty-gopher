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
	const statusMarker = "        assert_eq!(reads.get(), 0);\n    }\n}"
	src = replaceJSONV1Live(src, statusMarker, "        assert_eq!(reads.get(), 0);\n"+jsonV1FDStatusMetadata+"    }\n}")
	return []byte(src)
}

const jsonV1FDRefillMethod = `
    fn confirmed_fd_path(err: crate::go_live_input_file::FilePathError) -> GError {
        crate::go_error::new_os_path(err)
    }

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
                FileRead::Error(err) => Self::confirmed_fd_path(err),
            };
        }
        let dst = Slice::<u8>::make(spare, None);
        let (n, err) = self.reader.read(dst.clone());
        assert!(n >= 0 && (n as usize) <= spare, "proved ordinary Reader count");
        dst.with_values(|read| self.buffer.extend_from_slice(&read[..n as usize]));
        err
    }

`

const jsonV1FDStatusMetadata = `
        // Map ordinary typed metadata through the exact direct refill
        // converter. No descriptor or kernel read is invoked here.
        let path = FrameReader::confirmed_fd_path(crate::go_live_input_file::FilePathError {
            operation: b"read",
            path: Str::new(b"/dev/stdin"),
            cause: crate::go_live_input_file::Cause::System(5),
        });
        assert!(matches!(path.as_ref(), Some(crate::go_error::Value::OsPath(_))));
        assert!(!crate::go_io::is_eof(&path));
        assert_eq!(crate::go_error::error_text(&path).bytes(), b"read /dev/stdin: input/output error");
        let _: Result<(), End> = reader.stop(End::Io(path.clone()));
        for _ in 0..2 {
            let Err(End::Io(next)) = reader.next(crate::go_io::is_eof) else {
                panic!("sticky typed OS metadata was lost");
            };
            assert!(crate::go_error::error_eq(&path, &next));
        }
        assert_eq!(reads.get(), 0);
`
