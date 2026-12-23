// Restricted strings.Replacer runtime for checked constant single-byte keys.
// Derived from Go 1.26.3 strings/replace.go. See the Go BSD license.
use crate::go_string::Str;

#[derive(Clone, Copy)]
pub(crate) struct Replacer {
    rules: &'static [(u8, &'static [u8])],
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct ReplacementSize;

const GO_MAX_BYTE_ALLOC: usize = 1usize << 48; // Go Linux/amd64 maxAlloc

impl Replacer {
    pub(crate) const fn from_rules(rules: &'static [(u8, &'static [u8])]) -> Self {
        Self { rules }
    }

    fn first_replacement(&self, raw: u8) -> Option<&'static [u8]> {
        self.rules.iter().find(|&&(old, _)| old == raw).map(|&(_, new)| new)
    }

    pub(crate) fn replace(self, input: Str) -> Result<Str, ReplacementSize> {
        let raw = input.bytes();
        let byte_to_byte = self.rules.iter().all(|&(_, new)| new.len() == 1);
        let mut changed = false;
        let mut size = 0usize;
        for &b in raw {
            let hit = self.first_replacement(b);
            if let Some(new) = hit {
                changed |= !byte_to_byte || new[0] != b;
            }
            size = size.checked_add(hit.map_or(1, |new| new.len())).ok_or(ReplacementSize)?;
        }
        if !changed {
            return Ok(input);
        }
        if size > GO_MAX_BYTE_ALLOC {
            return Err(ReplacementSize);
        }
        let mut result = Vec::with_capacity(size);
        for &b in raw {
            if let Some(new) = self.first_replacement(b) {
                result.extend_from_slice(new);
            } else {
                result.push(b);
            }
        }
        Ok(Str::new(&result))
    }
}
