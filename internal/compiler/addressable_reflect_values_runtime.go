package compiler

// The operations below are only for the finite, addressable record ABI.
// Callers must install a complete same-owner proof, the real heap profile,
// and the fault contract before these become reachable. In particular this
// is not a shortcut for arbitrary reflect.Value dynamics or recover.
const addressableReflectValueRuntime = `
use crate::go_reflect_metadata as tags;

#[derive(Clone, Copy)]
pub(crate) enum Type {
    PtrRecord(tags::Record), Record(tags::Record),
    Bool, Int, String, PtrInt, Strings, Anys, StringMap, NilInterface,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub(crate) enum Fault {
    Invalid, WrongKind, FieldBounds, Unsettable, WrongType, NilMap,
}

impl From<Kind> for Type {
    fn from(k: Kind) -> Self {
        match k {
            Kind::Bool => Self::Bool, Kind::String => Self::String,
            Kind::IntPointer => Self::PtrInt, Kind::Strings => Self::Strings,
            Kind::Anys => Self::Anys, Kind::StringMap => Self::StringMap,
        }
    }
}
impl Type {
    // reflect.Kind is uint in the pinned Go/amd64 runtime. Pointer and
    // legacy Ptr are a single stock object value, not separate tags.
    pub(crate) fn kind(self) -> u64 {
        match self {
            Self::Bool => 1, Self::Int => 2, Self::NilInterface => 20,
            Self::StringMap => 21, Self::PtrInt | Self::PtrRecord(_) => 22,
            Self::Strings | Self::Anys => 23, Self::String => 24, Self::Record(_) => 25,
        }
    }
    pub(crate) fn elem(self) -> Result<Self, Fault> {
        match self {
            Self::PtrRecord(m) => Ok(Self::Record(m)),
            Self::PtrInt => Ok(Self::Int), Self::Strings | Self::StringMap => Ok(Self::String),
            Self::Anys => Ok(Self::NilInterface), _ => Err(Fault::WrongKind),
        }
    }
    pub(crate) fn num_field(self) -> Result<i64, Fault> {
        match self { Self::Record(m) => Ok(m.num_field()), _ => Err(Fault::WrongKind) }
    }
    pub(crate) fn field_tag(self, i: i64) -> Result<tags::Tag, Fault> {
        match self {
            Self::Record(m) if i >= 0 && i < m.num_field() => Ok(m.field(i)),
            Self::Record(_) => Err(Fault::FieldBounds),
            _ => Err(Fault::WrongKind),
        }
    }
}

#[derive(Clone, Default)]
pub(crate) enum Value {
    #[default] Invalid,
    RecordPointer(Record, tags::Record),
    Record(Record, tags::Record),
    Slot(Slot),
    IntCell(Ptr<i64>),
    Snapshot(Data),
    ZeroInterface,
}
impl Value {
    // Scalar ValueOf is used by the existing caller only with checked raw
    // Go strings. The string header is sampled once; it is not decoded.
    pub(crate) fn of_string(v: Str) -> Self { Self::Snapshot(Data::String(v)) }

    pub(crate) fn new_int(ty: Type) -> Result<Self, Fault> {
        if !matches!(ty, Type::Int) { return Err(Fault::WrongType); }
        Ok(Self::Snapshot(Data::IntPointer(Ptr::new(0))))
    }
    pub(crate) fn zero(ty: Type) -> Result<Self, Fault> {
        match ty {
            Type::String => Ok(Self::of_string(Str::default())),
            Type::NilInterface => Ok(Self::ZeroInterface),
            _ => Err(Fault::WrongType),
        }
    }
    pub(crate) fn make_map(ty: Type) -> Result<Self, Fault> {
        if !matches!(ty, Type::StringMap) { return Err(Fault::WrongType); }
        Ok(Self::Snapshot(Data::StringMap(Map::literal(Vec::new()))))
    }
    pub(crate) fn is_valid(&self) -> bool { !matches!(self, Self::Invalid) }
    pub(crate) fn kind(&self) -> u64 { self.typ().map_or(0, Type::kind) }
    pub(crate) fn typ(&self) -> Result<Type, Fault> {
        match self {
            Self::Invalid => Err(Fault::Invalid),
            Self::RecordPointer(_, m) => Ok(Type::PtrRecord(*m)),
            Self::Record(_, m) => Ok(Type::Record(*m)),
            // A settable field keeps its declared type even after its
            // current value/header has changed.
            Self::Slot(s) => Ok(s.kind().into()),
            Self::IntCell(_) => Ok(Type::Int),
            Self::Snapshot(d) => Ok(match d {
                Data::Bool(_) => Type::Bool, Data::String(_) => Type::String,
                Data::IntPointer(_) => Type::PtrInt, Data::Strings(_) => Type::Strings,
                Data::Anys(_) => Type::Anys, Data::StringMap(_) => Type::StringMap,
            }),
            Self::ZeroInterface => Ok(Type::NilInterface),
        }
    }
    pub(crate) fn elem(self) -> Result<Self, Fault> {
        match self {
            Self::RecordPointer(r, m) => Ok(Self::Record(r, m)),
            Self::ZeroInterface => Ok(Self::Invalid),
            x => match x.data()? {
                Data::IntPointer(p) if !p.is_nil() => Ok(Self::IntCell(p)),
                Data::IntPointer(_) => Ok(Self::Invalid),
                _ => Err(Fault::WrongKind),
            },
        }
    }
    pub(crate) fn field(self, i: i64) -> Result<Self, Fault> {
        match self {
            Self::Record(r, _) => r.field(i).map(Self::Slot).ok_or(Fault::FieldBounds),
            Self::Invalid => Err(Fault::Invalid),
            _ => Err(Fault::WrongKind),
        }
    }
    pub(crate) fn num_field(&self) -> Result<i64, Fault> {
        match self {
            Self::Record(r, _) => Ok(r.field_count()),
            Self::Invalid => Err(Fault::Invalid),
            _ => Err(Fault::WrongKind),
        }
    }
    fn data(self) -> Result<Data, Fault> {
        match self {
            Self::Slot(s) => Ok(s.read()), Self::Snapshot(d) => Ok(d),
            Self::Invalid => Err(Fault::Invalid), _ => Err(Fault::WrongKind),
        }
    }
    pub(crate) fn len(self) -> Result<i64, Fault> {
        match self.data()? {
            Data::Strings(s) => Ok(s.len()), Data::Anys(s) => Ok(s.len()),
            Data::String(s) => Ok(s.bytes().len() as i64), Data::StringMap(m) => Ok(m.len()),
            _ => Err(Fault::WrongKind),
        }
    }
    pub(crate) fn is_nil(self) -> Result<bool, Fault> {
        match self {
            Self::ZeroInterface => Ok(true),
            Self::RecordPointer(_, _) => Ok(false), // checked &local only
            x => match x.data()? {
                Data::IntPointer(p) => Ok(p.is_nil()), Data::Strings(s) => Ok(s.is_nil()),
                Data::Anys(s) => Ok(s.is_nil()), Data::StringMap(m) => Ok(m.is_nil()),
                _ => Err(Fault::WrongKind),
            },
        }
    }
    fn store(self, value: Data) -> Result<(), Fault> {
        match self {
            Self::Slot(s) => if s.write(value) { Ok(()) } else { Err(Fault::WrongType) },
            Self::Invalid => Err(Fault::Invalid),
            _ => Err(Fault::Unsettable),
        }
    }
    pub(crate) fn set(self, value: Self) -> Result<(), Fault> {
        // Snapshot the true RHS before borrowing storage to write. Source
        // and destination may be aliases for the same owner or same field.
        let data = value.data()?;
        self.store(data)
    }
    pub(crate) fn set_bool(self, v: bool) -> Result<(), Fault> { self.store(Data::Bool(v)) }
    pub(crate) fn set_string(self, v: Str) -> Result<(), Fault> { self.store(Data::String(v)) }
    pub(crate) fn set_int(self, v: i64) -> Result<(), Fault> {
        match self {
            Self::IntCell(p) => { p.with_mut(|x| *x = v); Ok(()) }
            Self::Invalid => Err(Fault::Invalid),
            _ => Err(Fault::Unsettable),
        }
    }
    pub(crate) fn set_map_index(self, index: Self, value: Self) -> Result<(), Fault> {
        let (Data::StringMap(map), Data::String(key), Data::String(val)) =
            (self.data()?, index.data()?, value.data()?)
        else { return Err(Fault::WrongType); };
        if map.is_nil() { return Err(Fault::NilMap); }
        map.put(key, val);
        Ok(())
    }
    pub(crate) fn append_one(self, value: Self) -> Result<Self, Fault> {
        // reflect.Append copies the header and then extends it. With one
        // element, growth happens only at len==cap, so its reflect_growslice
        // copy of the old capacity equals the ordinary append copy of len.
        // Without growth this writes the actual shared spare element, then
        // returns a fresh header; it never adjusts the owning field's len.
        // Only exact 16-byte pointer-scanning Go strings/interfaces here.
        match (self.data()?, value) {
            (Data::Strings(s), v) => {
                let Data::String(v) = v.data()? else { return Err(Fault::WrongType); };
                Ok(Self::Snapshot(Data::Strings(s.append_values(vec![v], 16, true))))
            }
            (Data::Anys(s), v) => {
                let any = match v {
                    Self::ZeroInterface => ScalarAny::Nil,
                    x => {
                        let Data::String(text) = x.data()? else { return Err(Fault::WrongType); };
                        ScalarAny::Str(text)
                    }
                };
                Ok(Self::Snapshot(Data::Anys(s.append_values(vec![any], 16, true))))
            }
            _ => Err(Fault::WrongKind),
        }
    }
}
`
