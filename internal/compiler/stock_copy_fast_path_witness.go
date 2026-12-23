package compiler

import "strings"

const stockCopyFastPathWitnessFeature = "stock-copy-fast-path-witness"

func (c *Compiler) stockCopyFastPathWitnessAvailable() bool {
	p := c.stockExternalUnit
	return p != nil && p.copyUnit != nil &&
		(p.copyUnit.mode == stockCopyReadFrom || p.copyUnit.mode == stockCopyWriteTo)
}

func (c *Compiler) emitStockCopyFastPathWitnessCargo() {
	if c.stockCopyFastPathWitnessAvailable() {
		c.files["Cargo.toml"] = append(c.files["Cargo.toml"], "\n[features]\n"+stockCopyFastPathWitnessFeature+" = []\n"...)
	}
}

// Generated only for the two stock private-buffer fast-path selections.
// The authored witness feature observes the real endpoint operation; the
// ReadFrom/WriteTo adapter bodies are untouched and default builds have
// neither observers nor the additional authored Rust test.
func stockCopyFastPathObservableBuffer(source string) string {
	const gate = "        #[cfg(all(test, feature = \"stock-copy-fast-path-witness\"))]\n"
	for _, item := range []struct {
		begin string
		end string
		kind, header string
	}{
		{"    pub fn read(&self, dst: Slice<u8>) -> ReadResult {\n", "    pub fn write(&self, src: Slice<u8>)", "b'r'", "dst"},
		{"    pub fn write(&self, src: Slice<u8>) -> WriteResult {\n", "    pub fn string(&self)", "b'w'", "src"},
	} {
		if strings.Count(source, item.begin) != 1 {
			fail("stdlib-profile", "stock Copy endpoint witness cannot locate the exact private Buffer method")
		}
		begin := strings.Index(source, item.begin) + len(item.begin)
		end := strings.Index(source[begin:], item.end)
		if end < 0 {
			fail("stdlib-profile", "stock Copy endpoint witness cannot locate the private Buffer method end")
		}
		body := source[begin:begin+end]
		const start = "        self.0.with_mut(|b| {\n"
		const tail = "        })\n    }\n\n"
		if !strings.HasPrefix(body, start) || !strings.HasSuffix(body, tail) {
			fail("stdlib-profile", "stock Copy endpoint witness sees a different private Buffer method body")
		}
		pre := gate + "        let requested = " + item.header + ".len();\n"
		core := "        let result = " + strings.TrimPrefix(strings.TrimSuffix(body, tail), "        ") + "        });\n"
		post := gate + "        stock_copy_fast_path_witness::observe(" + item.kind + ", requested, &result);\n" +
			"        result\n    }\n\n"
		source = source[:begin] + pre + core + post + source[begin+end:]
	}
	return source + stockCopyFastPathWitnessRuntime
}

const stockCopyFastPathWitnessRuntime = `
#[cfg(all(test, feature = "stock-copy-fast-path-witness"))]
mod stock_copy_fast_path_witness {
    use super::*;

    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    struct Event {
        requested: i64,
        n: i64,
        status: u8,
    }

    std::thread_local! {
        static TRACE: std::cell::RefCell<Option<(u8, Vec<Event>)>> = const {
            std::cell::RefCell::new(None)
        };
    }

    pub(super) fn observe(kind: u8, requested: i64, result: &(i64, GError)) {
        TRACE.with(|trace| {
            if let Some((mask, events)) = trace.borrow_mut().as_mut() {
                if *mask == kind {
                    assert!(events.len() < 8, "nonfinite private Copy trace");
                    events.push(Event {
                        requested,
                        n: result.0,
                        status: if result.1.is_none() { 0 } else if is_eof(&result.1) { 1 } else { 2 },
                    });
                }
            }
        });
    }

    fn observe_only<T>(kind: u8, run: impl FnOnce() -> T) -> (T, Vec<Event>) {
        TRACE.with(|trace| assert!(trace.borrow_mut().replace((kind, Vec::new())).is_none()));
        let outcome = run();
        let (_, events) = TRACE.with(|trace| trace.borrow_mut().take().unwrap());
        (outcome, events)
    }

    fn discard_prefix(buffer: &BytesBuffer) {
        let p = Slice::make(4, None);
        let (n, status) = buffer.read(p.clone());
        assert!(n == 4 && status.is_none());
        p.with_bytes(|view| assert_eq!(view, b"skip"));
    }

    fn check_empty_and_reuse(src: &BytesBuffer, alias: &BytesBuffer) {
        assert!(alias.string().bytes().is_empty());
        let (n, err) = alias.read(Slice::make(1, None));
        assert!(n == 0 && is_eof(&err));
        let (n, err) = src.write_copy_text(Str::new(b"again"));
        assert!(n == 5 && err.is_none());
        assert_eq!(alias.string().bytes(), b"again");
    }

    #[test]
    fn authored_fast_path_observations() {
        let src = BytesBuffer::new();
        let src_alias = src.clone();
        let dst = BytesBuffer::new();
        let dst_alias = dst.clone();
        src.write_copy_text(Str::new(b"skipnext-data!"));
        discard_prefix(&src);
        let ((n, err), reads) = observe_only(b'r', || dst.read_from_private_copy_source(&src));
        assert!(n == 10 && err.is_none());
        assert_eq!(dst_alias.string().bytes(), b"next-data!");
        assert_eq!(reads.len(), 2);
        assert_eq!([(reads[0].n, reads[0].status), (reads[1].n, reads[1].status)], [(10, 0), (0, 1)]);
        // No allocator-capacity comparison. Both stock spare windows must
        // be at least MinRead and strictly smaller than ordinary Copy's
        // 32 KiB request on this small, fresh destination.
        assert!(reads.iter().all(|e| 512 <= e.requested && e.requested < 32 * 1024));
        check_empty_and_reuse(&src, &src_alias);
        println!("copy-observation/read-from 10 nil 2 small:10:nil small:0:eof drained,reused");
        println!("copy-requests/read-from {} {}", reads[0].requested, reads[1].requested);

        let src = BytesBuffer::new();
        let src_alias = src.clone();
        let dst = BytesBuffer::new();
        let dst_alias = dst.clone();
        let data = vec![b'z'; 32 * 1024 + 17];
        src.write_copy_text(Str::new(b"skip"));
        src.write_copy_text(Str::new(&data));
        dst.write_copy_text(Str::new(b"prior:"));
        discard_prefix(&src);
        let ((n, err), writes) = observe_only(b'w', || src.write_to_private_copy_dest(&dst));
        assert!(n == data.len() as i64 && err.is_none());
        assert_eq!(writes, [Event { requested: 32785, n: 32785, status: 0 }]);
        let output = dst_alias.string();
        assert_eq!(&output.bytes()[..6], b"prior:");
        assert_eq!(&output.bytes()[6..], data.as_slice());
        check_empty_and_reuse(&src, &src_alias);
        println!("copy-observation/write-to 32785 nil 1 large:32785:nil drained,reused");
        println!("copy-requests/write-to {}", writes[0].requested);
    }
}
`
