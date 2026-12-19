
#[cfg(not(all(target_os = "linux", target_arch = "x86_64", target_env = "gnu")))]
compile_error!("Go environment snapshot requires the qualified Linux x86_64 GNU target");

use std::{collections::BTreeMap, ffi::{c_char, CStr}};

extern "C" { static environ: *mut *mut c_char; }

pub(crate) struct Environment {
    records: Vec<Vec<u8>>,
    first: BTreeMap<Vec<u8>, usize>,
}

impl Environment {
    pub(crate) fn capture() -> Self {
        let mut result=Self {records:Vec::new(),first:BTreeMap::new()};
        // The generated command is closed and single-threaded. Copy the C
        // startup vector before any translated operation; never mutate it.
        // Only local translated os.* uses the resulting snapshot.
        unsafe {
            let mut cursor=environ;
            if cursor.is_null() {return result;}
            while !(*cursor).is_null() {
                let raw=CStr::from_ptr(*cursor).to_bytes();
                if !raw.is_empty() {
                    match raw.iter().position(|&b| b==b'=') {
                        Some(at) => {
                            let next=result.records.len();
                            if let std::collections::btree_map::Entry::Vacant(e)=result.first.entry(raw[..at].to_vec()) {
                                e.insert(next);
                                result.records.push(raw.to_vec());
                            }
                        },
                        None => result.records.push(raw.to_vec()),
                    }
                }
                cursor=cursor.add(1);
            }
        }
        result
    }

    pub(crate) fn set(&mut self, key:&[u8], val:&[u8]) {
        let mut raw=Vec::with_capacity(key.len()+1+val.len());
        raw.extend_from_slice(key); raw.push(b'='); raw.extend_from_slice(val);
        match self.first.get(key) {
            Some(&index)=>self.records[index]=raw,
            None=>{self.first.insert(key.to_vec(),self.records.len()); self.records.push(raw);}
        }
    }

    pub(crate) fn get(&self,key:&[u8])->&[u8] {
        if key.is_empty() {return b"";}
        self.first.get(key).map_or(b"", |&index| &self.records[index][key.len()+1..])
    }

    pub(crate) fn keys(&self)->impl Iterator<Item=&[u8]> {
        self.records.iter().map(|raw| {
            let end=raw.iter().position(|&b| b==b'=').unwrap_or(raw.len());
            &raw[..end]
        })
    }
}

impl Environment { pub(crate) fn into_records(self) -> Vec<Vec<u8>> { self.records } }
