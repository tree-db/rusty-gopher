// Go 1.26.3 strings.Replacer value and write scheduling semantics.
// See the Go BSD notice. Requires byte strings, not Rust UTF-8 strings.
// The planner must still prove the constructor and concrete Writer owners.
use crate::go_string::Str;
use std::collections::BTreeMap;

const GO_MAX_BYTES: usize = 1usize << 48;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub(crate) enum ReplacerLimit {
    OddArguments,
    AllocationLength,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub(crate) enum WriteKind {
    String,
    Bytes,
}

struct TrieNode {
    edges: BTreeMap<u8, usize>,
    first: Option<usize>,
}

impl TrieNode {
    fn new() -> Self {
        Self { edges: BTreeMap::new(), first: None }
    }
}

struct Trie {
    nodes: Vec<TrieNode>,
    values: Vec<Str>,
}

impl Trie {
    fn from_pairs(oldnew: &[Str]) -> Self {
        let mut out = Self { nodes: vec![TrieNode::new()], values: Vec::new() };
        for row in oldnew.chunks_exact(2) {
            let mut at = 0;
            for byte in row[0].bytes() {
                let next = match out.nodes[at].edges.get(byte) {
                    Some(&next) => next,
                    None => {
                        let next = out.nodes.len();
                        out.nodes.push(TrieNode::new());
                        out.nodes[at].edges.insert(*byte, next);
                        next
                    }
                };
                at = next;
            }
            // The earliest supplied key always wins, independent of its
            // length, whether another prefix also matches, or duplicates.
            if out.nodes[at].first.is_none() {
                out.nodes[at].first = Some(out.values.len());
            }
            // Keep ordering indices even for a duplicate. Clone the Go
            // immutable header; never retain the caller's mutable rule slice.
            out.values.push(row[1].clone());
        }
        out
    }

    fn lookup(&self, input: &[u8], ignore_empty: bool) -> Option<(usize, &[u8])> {
        let mut at = 0;
        let mut priority = if ignore_empty { None } else { self.nodes[0].first.map(|p| (p, 0)) };
        for (n, b) in input.iter().enumerate() {
            let Some(&child) = self.nodes[at].edges.get(b) else { break };
            at = child;
            if let Some(candidate) = self.nodes[at].first {
                if priority.is_none_or(|(first, _)| candidate < first) {
                    priority = Some((candidate, n + 1));
                }
            }
        }
        priority.map(|(first, consumed)| (consumed, self.values[first].bytes()))
    }
}

enum Rules {
    OneByte(Box<[u8; 256]>),
    ByteString(Box<[Option<Str>; 256]>),
    SingleKey { old: Str, new: Str },
    General(Trie),
}

pub(crate) struct GeneralReplacer {
    rules: Rules,
}

impl GeneralReplacer {
    pub(crate) fn from_pairs(oldnew: &[Str]) -> Result<Self, ReplacerLimit> {
        if !oldnew.len().is_multiple_of(2) {
            return Err(ReplacerLimit::OddArguments);
        }
        let rules = if oldnew.len() == 2 && oldnew[0].bytes().len() > 1 {
            Rules::SingleKey { old: oldnew[0].clone(), new: oldnew[1].clone() }
        } else if oldnew.chunks_exact(2).any(|row| row[0].bytes().len() != 1) {
            Rules::General(Trie::from_pairs(oldnew))
        } else if oldnew.chunks_exact(2).all(|row| row[1].bytes().len() == 1) {
            let mut table = Box::new(std::array::from_fn(|i| i as u8));
            for row in oldnew.chunks_exact(2).rev() {
                table[row[0].bytes()[0] as usize] = row[1].bytes()[0];
            }
            Rules::OneByte(table)
        } else {
            let mut table = Box::new(std::array::from_fn(|_| None));
            for row in oldnew.chunks_exact(2).rev() {
                table[row[0].bytes()[0] as usize] = Some(row[1].clone());
            }
            Rules::ByteString(table)
        };
        Ok(Self { rules })
    }

    // These are the original logical string-versus-byte writer calls, not
    // merely slices of a final fabricated string. A stopped visitor cannot
    // consume another input byte or invoke another write.
    fn visit(&self, source: &[u8], mut emit: impl FnMut(WriteKind, &[u8]) -> bool) -> bool {
        let mut matched = false;
        match &self.rules {
            Rules::OneByte(_) | Rules::ByteString(_) => {
                let mut tail = 0;
                for (i, &b) in source.iter().enumerate() {
                    let replacement = match &self.rules {
                        Rules::OneByte(table) if table[usize::from(b)] != b =>
                            Some(&table[usize::from(b)..=usize::from(b)]),
                        Rules::ByteString(table) => table[usize::from(b)].as_ref().map(Str::bytes),
                        _ => None,
                    };
                    if let Some(replacement) = replacement {
                        matched = true;
                        if tail != i && !emit(WriteKind::String, &source[tail..i]) {
                            return matched;
                        }
                        tail = i + 1;
                        if !emit(WriteKind::Bytes, replacement) {
                            return matched;
                        }
                    }
                }
                if tail != source.len() {
                    emit(WriteKind::String, &source[tail..]);
                }
            }
            Rules::SingleKey { old, new } => {
                let old = old.bytes();
                let mut tail = 0;
                while let Some(offset) = source[tail..].windows(old.len()).position(|b| b == old) {
                    let i = tail + offset;
                    matched = true;
                    if !emit(WriteKind::String, &source[tail..i]) ||
                        !emit(WriteKind::String, new.bytes()) {
                        return matched;
                    }
                    tail = i + old.len();
                }
                // The pinned single-pattern branch actually writes the
                // final string once, including when it is empty.
                emit(WriteKind::String, &source[tail..]);
            }
            Rules::General(trie) => {
                let mut tail = 0;
                let mut i = 0;
                let mut previous_empty = false;
                while i <= source.len() {
                    let got = trie.lookup(&source[i..], previous_empty);
                    previous_empty = matches!(got, Some((0, _)));
                    if let Some((consumed, replacement)) = got {
                        matched = true;
                        if !emit(WriteKind::String, &source[tail..i]) ||
                            !emit(WriteKind::String, replacement) {
                            return matched;
                        }
                        i += consumed;
                        tail = i;
                    } else {
                        // Unlike strings.Replace with an empty single old
                        // operand, Replacer advances one byte, not one rune.
                        if i == source.len() { break }
                        i += 1;
                    }
                }
                if tail != source.len() {
                    emit(WriteKind::String, &source[tail..]);
                }
            }
        }
        matched
    }

    pub(crate) fn replace(&self, source: Str) -> Result<Str, ReplacerLimit> {
        let mut out = Vec::new();
        let mut complete = true;
        let matched = self.visit(source.bytes(), |_, chunk| {
            if out.len().checked_add(chunk.len()).is_none_or(|n| n > GO_MAX_BYTES) {
                complete = false;
                return false;
            }
            out.extend_from_slice(chunk);
            true
        });
        if !complete {
            return Err(ReplacerLimit::AllocationLength);
        }
        if !matched && !matches!(&self.rules, Rules::General(_)) {
            return Ok(source);
        }
        Ok(Str::from_vec(out))
    }

    pub(crate) fn write_string<E>(
        &self,
        source: &Str,
        mut write: impl FnMut(WriteKind, &[u8]) -> (i64, Option<E>),
    ) -> (i64, Option<E>) {
        let mut n = 0i64;
        let mut failure = None;
        self.visit(source.bytes(), |kind, part| {
            let (written, error) = write(kind, part);
            n = n.wrapping_add(written);
            failure = error;
            failure.is_none()
        });
        (n, failure)
    }
}

// The closed original test copies pointer values into a record table.
// Copy the same immutable compiled rules, not the allocation they own.
#[derive(Clone, Default)]
pub(crate) struct ReplacerHandle(Option<std::rc::Rc<GeneralReplacer>>);

impl ReplacerHandle {
    pub(crate) fn new(pairs: &[Str]) -> Result<Self, ReplacerLimit> {
        GeneralReplacer::from_pairs(pairs).map(|r| Self(Some(std::rc::Rc::new(r))))
    }

    pub(crate) fn replace(&self, source: Str) -> Result<Str, ReplacerLimit> {
        self.0.as_ref().expect("proved nonnil stock Replacer").replace(source)
    }

    pub(crate) fn write_string<E>(
        &self,
        source: &Str,
        write: impl FnMut(WriteKind, &[u8]) -> (i64, Option<E>),
    ) -> (i64, Option<E>) {
        self.0.as_ref().expect("proved nonnil stock Replacer").write_string(source, write)
    }
}

// Internal generated record diagnostics only; this is not a Go Stringer
// binding, and the closed runtime role never formats the pointer.
impl std::fmt::Debug for ReplacerHandle {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(if self.0.is_some() { "ReplacerHandle" } else { "ReplacerHandle(nil)" })
    }
}
