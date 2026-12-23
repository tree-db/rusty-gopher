// A filter instruction captures an entry address and the *caller scope*
// from the original two-word packet. Keep it separate from code.v and from
// the language's generally observable [2]int values.
#[derive(Clone, Copy)]
pub(crate) struct CallAddress([i64; 2]);

impl CallAddress {
    pub(crate) fn new(entry: i64, captured_scope: i64) -> Self {
        Self([entry, captured_scope])
    }

    pub(crate) fn words(self) -> [i64; 2] {
        self.0
    }
}

// V is the separately proved caller's actual data family. F is one private
// path-value slice *header*, and I is the selected retained Iter handle.
// Copying this enum clones original headers/handles, not their backing
// stores. None of these internal variants are automatic public Any tags.
#[derive(Clone)]
pub(crate) enum Cell<V, F, I> {
    Data(V),
    Address(CallAddress),
    Tail(F),
    Iterator(I),
}

impl<V: Default, F, I> Default for Cell<V, F, I> {
    fn default() -> Self {
        Self::Data(V::default())
    }
}

impl<V, F, I> Cell<V, F, I> {
    pub(crate) fn take_address(self) -> Result<CallAddress, Self> {
        match self {
            Self::Address(pc) => Ok(pc),
            other => Err(other),
        }
    }

    pub(crate) fn take_data(self) -> Result<V, Self> {
        match self {
            Self::Data(data) => Ok(data),
            other => Err(other),
        }
    }
}
