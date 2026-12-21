// This method is emitted only with typed proofs for the stock in-memory
// endpoints. Keep Go's fill, flush, and ReaderFrom delegation distinct.
impl BufferedWriter {
    pub(crate) fn read_from_string(&self, reader: crate::go_io::StringReader) -> WriteResult {
        use crate::go_io::{BytesBuffer, eof};

        let state = self.0.as_ref().expect("nil *bufio.Writer");
        if let Some(err) = state.borrow().err.clone() {
            return (0, Some(err));
        }
        let mut total = 0i64;
        loop {
            if self.available() == 0 {
                if let Some(err) = self.flush() {
                    return (total, Some(err));
                }
            }
            let dst = {
                let q = state.borrow();
                if q.n == 0 {
                    let inner = q.inner.identity::<BytesBuffer>()
                        .expect("native ReadFrom requires a proved bytes.Buffer").clone();
                    drop(q);
                    return (total + inner.append_from_string_reader(&reader), None);
                }
                tail(&q.buf, q.n)
            };
            let window = dst.len() as usize;
            let (mut read, mut err) = reader.read(dst.clone());
            for _ in 1..100 {
                if read != 0 || err.is_some() {
                    break;
                }
                (read, err) = reader.read(dst.clone());
            }
            if read == 0 && err.is_none() {
                return (total, no_progress());
            }
            let read = count(read, window, "read");
            state.borrow_mut().n += read;
            total += read as i64;
            if err.is_some() {
                let normal_eof = err.as_ref().zip(eof().as_ref())
                    .is_some_and(|(got, wanted)| Rc::ptr_eq(got, wanted));
                return (total, if normal_eof {
                    if self.available() == 0 { self.flush() } else { None }
                } else { err });
            }
        }
    }
}
