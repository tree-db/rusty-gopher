// Appended only to go_io's opted-in, type-checked ordinary Linux live
// file view. The old Reader callback behavior remains the first field.
impl Reader {
    pub(crate) fn from_live_input(file: crate::go_live_input_file::LiveInputFile) -> Self {
        let live = file.clone();
        Self(Some(std::rc::Rc::new(move |dst: Slice<u8>| {
            let len = usize::try_from(dst.len()).expect("Go Reader window length");
            let mut scratch = vec![0u8; len];
            match live.read(&mut scratch) {
                crate::go_live_input_file::FileRead::Count(n) => {
                    assert!(n <= len, "native read returned more than its window");
                    for (i, b) in scratch.into_iter().take(n).enumerate() {
                        dst.set(i, b);
                    }
                    (n as i64, None)
                }
                crate::go_live_input_file::FileRead::Eof => (0, eof()),
                crate::go_live_input_file::FileRead::Error(err) => (0, crate::go_error::new_os_path(err)),
            }
        })), Some(file))
    }

    pub(crate) fn checked_os_file(&self) -> Option<crate::go_live_input_file::LiveInputFile> {
        // Nominal proof: one real *os.File is retained across projections.
        // A different Reader implementation is not deemed a File simply
        // because its reads happen to match the same byte sequence.
        self.1.clone()
    }
}
