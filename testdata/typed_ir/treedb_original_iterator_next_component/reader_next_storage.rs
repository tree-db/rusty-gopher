    // Private checked storage input. No iterator advancement or source
    // state is synthesized here; the caller derives the descriptor from
    // the actual first authenticated stored leaf bytes and physical ref.
    pub(crate) fn next_witness_first_leaf(&self)->R<(u32,u64,u32,u16,Vec<u8>)>{
        let child=self.children.first().ok_or(ReaderError::InvalidFormat)?;
        if self.children.len()!=4 || !child.key.is_empty() || child.pointer.offset!=4 {
            return Err(ReaderError::Unsupported("different first-leaf witness scope"));
        }
        let raw=self.read(child.pointer)?;
        let (_,rows)=decode_leaf(&raw,self.opts.verify_checksums,self.opts.max_key_bytes).map_err(other)?;
        self.check_leaf_rows(0,&rows)?;
        if rows.len()!=160 || rows[0].key.as_slice()!=b"alpha/0000" ||
            rows[1].key.as_slice()!=b"alpha/0001" || rows[2].key.as_slice()!=b"alpha/0002"{
            return Err(ReaderError::Unsupported("different actual first leaf key range"));
        }
        Ok((child.pointer.file_id,child.pointer.offset,child.raw_hint,child.sub_index,raw))
    }
