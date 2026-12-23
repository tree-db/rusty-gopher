use crate::go_string::Str;
use std::sync::Arc;

// The pinned Go March-based epoch. Reuse the stock epoch offset rather
// than using a signed Unix epoch at representation boundaries.
const UNIX_TO_ABSOLUTE: u64 = 9223372028741760000;
const ABSOLUTE_YEARS: u64 = 292277022400;
const DAY_SECONDS: u64 = 86_400;

// The checked carrier never admits external Location objects or monotonic
// clock readings. Canonical UTC, explicitly pinned UTC-local and fixed
// locations are different Go identities even when their display matches.
#[derive(Clone, Debug)]
enum LocationIdentity {
    Utc,
    LocalWithUtcRule,
    FixedCachedHour(i64),
    FixedFresh(Arc<()>),
}

#[derive(Clone, Debug)]
pub(crate) struct Location {
    name: Str,
    offset: i64,
    id: LocationIdentity,
}

impl Location {
    pub(crate) fn utc() -> Self {
        Self { name: Str::new(b"UTC"), offset: 0, id: LocationIdentity::Utc }
    }

    // Only the explicit stock-wall profile may use this. An out-of-profile
    // process cannot silently pretend that its ambient Local is UTC.
    pub(crate) fn pinned_local_utc() -> Self {
        static LOCAL_PROFILE: std::sync::OnceLock<()> = std::sync::OnceLock::new();
        LOCAL_PROFILE.get_or_init(|| {
            assert_eq!(std::env::var_os("TZ").as_deref(), Some(std::ffi::OsStr::new("UTC")),
                       "the closed wall-calendar profile requires TZ=UTC");
        });
        Self { name: Str::new(b"UTC"), offset: 0, id: LocationIdentity::LocalWithUtcRule }
    }

    pub(crate) fn fixed(name: Str, offset: i64) -> Self {
        let hour = offset / 3600;
        let id = if name.bytes().is_empty() && (-12..=14).contains(&hour) && hour * 3600 == offset {
            LocationIdentity::FixedCachedHour(hour)
        } else {
            LocationIdentity::FixedFresh(Arc::new(()))
        };
        Self { name, offset, id }
    }

    fn same(&self, rhs: &Self) -> bool {
        use LocationIdentity::*;
        match (&self.id, &rhs.id) {
            (Utc, Utc) | (LocalWithUtcRule, LocalWithUtcRule) => true,
            (FixedCachedHour(a), FixedCachedHour(b)) => a == b,
            (FixedFresh(a), FixedFresh(b)) => Arc::ptr_eq(a, b),
            _ => false,
        }
    }

    fn is_canonical_utc(&self) -> bool {
        matches!(&self.id, LocationIdentity::Utc)
    }
}

#[derive(Clone, Debug)]
pub(crate) struct Wall {
    seconds: i64,
    nanos: i64,
    location: Location,
}

impl Default for Wall {
    fn default() -> Self {
        Self::new(-62_135_596_800, 0, Location::utc())
    }
}

impl Wall {
    fn new(seconds: i64, nanos: i64, location: Location) -> Self {
        Self { seconds, nanos, location }
    }

    // Keep the existing typed literal tables' exact call interface. A
    // fixed fixture constructor remains its own Go location allocation.
    pub(crate) fn from_parts(parts: [i64; 7], name: Str, offset: i64, canonical_utc: bool) -> Self {
        let location = if canonical_utc { Location::utc() } else { Location::fixed(name, offset) };
        Self::date_in(parts, location)
    }

    pub(crate) fn date_in(parts: [i64; 7], location: Location) -> Self {
        let [year, month, day, hour, minute, second, nanos] = parts;
        let (year, month) = normalize(year, month.wrapping_sub(1), 12);
        let (second, nanos) = normalize(second, nanos, 1_000_000_000);
        let (minute, second) = normalize(minute, second, 60);
        let (hour, minute) = normalize(hour, minute, 60);
        let (day, hour) = normalize(day, hour, 24);
        let month = month as u64 + 1;
        let jan_feb = if month < 3 { 1_u64 } else { 0_u64 };
        let adjusted_year = (year as u64).wrapping_sub(jan_feb).wrapping_add(ABSOLUTE_YEARS);
        let month = month + 12 * jan_feb;
        let year_day = (979 * month - 2919) >> 5;
        let century_days = 146_097_u64.wrapping_mul(adjusted_year / 100) / 4;
        let year_days = 1461 * (adjusted_year % 100) / 4;
        let days = century_days
            .wrapping_add(year_days)
            .wrapping_add(year_day)
            .wrapping_add(day.wrapping_sub(1) as u64);
        let seconds = days.wrapping_mul(DAY_SECONDS)
            .wrapping_add((hour * 3600 + minute * 60 + second) as u64)
            .wrapping_sub(UNIX_TO_ABSOLUTE)
            .wrapping_sub(location.offset as u64);
        Self::new(seconds as i64, nanos, location)
    }

    // The admitted Unix(...).UTC() and Unix(...).In(UTC) operations
    // immediately replace Local and cannot observe a local lookup.
    pub(crate) fn from_unix_utc(seconds: i64, nanos: i64) -> Self {
        let (seconds, nanos) = normalize(seconds, nanos, 1_000_000_000);
        Self::new(seconds, nanos, Location::utc())
    }

    pub(crate) fn in_location(self, location: Location) -> Self {
        Self::new(self.seconds, self.nanos, location)
    }

    pub(crate) fn location(&self) -> Location { self.location.clone() }

    pub(crate) fn add_date(&self, years: i64, months: i64, days: i64) -> Self {
        let (year, month, day) = self.date();
        let (hour, min, sec) = self.clock();
        Self::date_in([year.wrapping_add(years), month.wrapping_add(months),
                       day.wrapping_add(days), hour, min, sec, self.nanos],
                      self.location())
    }

    fn absolute_wall_seconds(&self) -> u64 {
        (self.seconds as u64).wrapping_add(self.location.offset as u64).wrapping_add(UNIX_TO_ABSOLUTE)
    }

    fn local_days(&self) -> i64 {
        (self.absolute_wall_seconds() / DAY_SECONDS) as i64 - (UNIX_TO_ABSOLUTE / DAY_SECONDS) as i64
    }

    pub(crate) fn date(&self) -> (i64, i64, i64) {
        civil(self.local_days())
    }

    pub(crate) fn clock(&self) -> (i64, i64, i64) {
        let v = (self.absolute_wall_seconds() % DAY_SECONDS) as i64;
        (v / 3600, v % 3600 / 60, v % 60)
    }

    pub(crate) fn zone(&self) -> (Str, i64) {
        (self.location.name.clone(), self.location.offset)
    }

    pub(crate) fn unix(&self) -> i64 { self.seconds }
    pub(crate) fn unix_nano(&self) -> i64 {
        self.seconds.wrapping_mul(1_000_000_000).wrapping_add(self.nanos)
    }

    pub(crate) fn go_text(&self) -> Str {
        let (year, month, day) = self.date();
        let (hour, minute, second) = self.clock();
        calendar_text([year, month, day, hour, minute, second], self.nanos,
                      self.location.offset, self.location.name.bytes())
    }
    pub(crate) fn nanosecond(&self) -> i64 { self.nanos }
    pub(crate) fn year(&self) -> i64 { self.date().0 }
    pub(crate) fn month(&self) -> i64 { self.date().1 }
    pub(crate) fn day(&self) -> i64 { self.date().2 }
    pub(crate) fn hour(&self) -> i64 { self.clock().0 }
    pub(crate) fn minute(&self) -> i64 { self.clock().1 }
    pub(crate) fn second(&self) -> i64 { self.clock().2 }
    pub(crate) fn weekday(&self) -> i64 { (self.local_days() + 4).rem_euclid(7) }

    pub(crate) fn year_day(&self) -> i64 {
        self.local_days() - days_from_civil(self.year(), 1, 1) + 1
    }

    pub(crate) fn iso_week(&self) -> (i64, i64) {
        let day = self.local_days();
        let monday_index = (day + 3).rem_euclid(7);
        let thursday = day + (3 - monday_index);
        let year = civil(thursday).0;
        let jan4 = days_from_civil(year, 1, 4);
        let first_monday = jan4 - (jan4 + 3).rem_euclid(7);
        (year, (day - first_monday).div_euclid(7) + 1)
    }

    pub(crate) fn equal(&self, rhs: &Self) -> bool {
        self.seconds == rhs.seconds && self.nanos == rhs.nanos
    }

    // Go Date and Unix return nonmonotonic values here. For these
    // origins Go's representational equality also compares location identity.
    pub(crate) fn same_repr(&self, rhs: &Self) -> bool {
        self.equal(rhs) && self.location.same(&rhs.location)
    }

    pub(crate) fn is_zero(&self) -> bool {
        self.seconds == -62_135_596_800 && self.nanos == 0
    }

    // Not a general Go equality implementation. A Go Time literal has
    // nil location and no monotonic reading; FixedZone("UTC",0) can
    // have the same instant and presentation without this identity.
    pub(crate) fn is_plain_zero(&self) -> bool {
        self.location.is_canonical_utc() && self.is_zero()
    }
}

// Authenticate parse.go/format.go in the compiler before calling this
// dedicated stock "MST" layout. No other Time layouts are implied. The
// caller must preserve error handling and avoid asserting a ParseError
// concrete type from this closed text projection.
pub(crate) fn parse_zone_mst(value: &Str, location: Location) -> (Wall, Option<Str>) {
    let bytes = value.bytes();
    let n = if bytes.starts_with(b"UTC") { Some(3) } else { mst_prefix(bytes) };
    let Some(n) = n else {
        return (Wall::default(), Some(zone_parse_error(bytes, None)));
    };
    if n != bytes.len() {
        return (Wall::default(), Some(zone_parse_error(bytes, Some(n))));
    }

    let parts = [0, 1, 1, 0, 0, 0, 0];
    if bytes == b"UTC" {
        return (Wall::date_in(parts, Location::utc()), None);
    }
    if !location.name.bytes().is_empty() && bytes == location.name.bytes() {
        return (Wall::date_in(parts, location), None);
    }
    let offset = if bytes.len() > 3 && bytes.starts_with(b"GMT") {
        let sign = if bytes[3] == b'-' { -1 } else { 1 };
        let hours = bytes[4..].iter().fold(0_i64, |n, d| n * 10 + i64::from(*d - b'0'));
        sign * hours * 3600
    } else {
        0
    };
    // Stock unknown zones attach the fixed offset to the UTC instant,
    // not to a freshly reinterpreted civil input.
    let t = Wall::date_in(parts, Location::utc());
    (t.in_location(Location::fixed(value.clone(), offset)), None)
}

fn signed_offset_prefix(bytes: &[u8]) -> usize {
    if !matches!(bytes.first().copied(), Some(b'+' | b'-')) {
        return 0;
    }
    let mut n = 0_i64;
    let mut seen = 0;
    for &d in &bytes[1..] {
        if !d.is_ascii_digit() {
            break;
        }
        n = n * 10 + i64::from(d - b'0');
        if n > 23 {
            return 0;
        }
        seen += 1;
    }
    if seen == 0 { 0 } else { seen + 1 }
}

fn mst_prefix(bytes: &[u8]) -> Option<usize> {
    if bytes.len() < 3 {
        return None;
    }
    if bytes.starts_with(b"ChST") || bytes.starts_with(b"MeST") {
        return Some(4);
    }
    if bytes.starts_with(b"GMT") {
        return Some(3 + signed_offset_prefix(&bytes[3..]));
    }
    if matches!(bytes[0], b'+' | b'-') {
        let n = signed_offset_prefix(bytes);
        return if n == 0 { None } else { Some(n) };
    }
    let n = bytes.iter().take(6).take_while(|b| b.is_ascii_uppercase()).count();
    match n {
        3 => Some(3),
        4 if bytes[3] == b'T' || bytes.starts_with(b"WITA") => Some(4),
        5 if bytes[4] == b'T' => Some(5),
        _ => None,
    }
}

fn quote_time_parse(out: &mut Vec<u8>, bytes: &[u8]) {
    const HEX: &[u8; 16] = b"0123456789abcdef";
    out.push(b'"');
    for &b in bytes {
        if !(32..128).contains(&b) {
            out.extend_from_slice(b"\\x");
            out.push(HEX[(b >> 4) as usize]);
            out.push(HEX[(b & 15) as usize]);
        } else {
            if matches!(b, b'"' | b'\\') {
                out.push(b'\\');
            }
            out.push(b);
        }
    }
    out.push(b'"');
}

fn zone_parse_error(value: &[u8], valid_prefix: Option<usize>) -> Str {
    let mut out = b"parsing time ".to_vec();
    quote_time_parse(&mut out, value);
    if let Some(n) = valid_prefix {
        out.extend_from_slice(b": extra text: ");
        quote_time_parse(&mut out, &value[n..]);
    } else {
        out.extend_from_slice(b" as \"MST\": cannot parse ");
        quote_time_parse(&mut out, value);
        out.extend_from_slice(b" as \"MST\"");
    }
    Str::new(&out)
}

fn calendar_text(civil: [i64; 6], nanos: i64, seconds_east: i64, name: &[u8]) -> Str {
    let [year, month, day, hour, minute, second] = civil;
    let sign = if year < 0 { "-" } else { "" };
    let year = year.unsigned_abs();
    let mut out = format!("{sign}{year:04}-{month:02}-{day:02} {hour:02}:{minute:02}:{second:02}").into_bytes();
    if nanos != 0 {
        let digits = format!("{nanos:09}");
        out.push(b'.');
        out.extend_from_slice(digits.trim_end_matches('0').as_bytes());
    }
    let minutes_east = seconds_east / 60;
    let offset_sign = if minutes_east < 0 { '-' } else { '+' };
    let absolute_minutes = minutes_east.unsigned_abs();
    let numeric = format!("{offset_sign}{:02}{:02}", absolute_minutes / 60, absolute_minutes % 60);
    out.push(b' ');
    out.extend_from_slice(numeric.as_bytes());
    out.push(b' ');
    out.extend_from_slice(if name.is_empty() { numeric.as_bytes() } else { name });
    Str::new(&out)
}

fn normalize(hi: i64, lo: i64, base: i64) -> (i64, i64) {
    (hi.wrapping_add(lo.div_euclid(base)), lo.rem_euclid(base))
}

fn days_from_civil(y: i64, m: i64, d: i64) -> i64 {
    let y = y - if m <= 2 { 1 } else { 0 };
    let era = y.div_euclid(400);
    let yoe = y - era * 400;
    let mp = m + if m > 2 { -3 } else { 9 };
    let doy = (153 * mp + 2) / 5 + d - 1;
    era * 146_097 + 365 * yoe + yoe / 4 - yoe / 100 + doy - 719_468
}
